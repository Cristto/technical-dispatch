package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"log/slog"
	"net/http"
	"os/signal"
	"syscall"
	"time"

	appassignment "github.com/Cristto/technical-dispatch/internal/application/assignment"
	appjob "github.com/Cristto/technical-dispatch/internal/application/job"
	apprecovery "github.com/Cristto/technical-dispatch/internal/application/recovery"
	apptechnician "github.com/Cristto/technical-dispatch/internal/application/technician"
	"github.com/Cristto/technical-dispatch/internal/config"
	kafkaconn "github.com/Cristto/technical-dispatch/internal/infrastructure/kafka"
	postgresconn "github.com/Cristto/technical-dispatch/internal/infrastructure/postgres"
	sqlcdb "github.com/Cristto/technical-dispatch/internal/infrastructure/postgres/generated"
	httpadapter "github.com/Cristto/technical-dispatch/internal/interfaceadapters/controller/http"
	kafkaadapter "github.com/Cristto/technical-dispatch/internal/interfaceadapters/controller/kafka"
	postgresadapter "github.com/Cristto/technical-dispatch/internal/interfaceadapters/persistence/postgres"
	"github.com/Cristto/technical-dispatch/internal/runtime/dispatcher"
	recoveryruntime "github.com/Cristto/technical-dispatch/internal/runtime/recovery"
)

// main is the entry point of the application. It runs the run function and exits
// with a fatal error if something goes wrong.
func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

// run builds the application's dependencies, starts the dispatcher and HTTP
// server, then waits for an operating-system termination signal or server error.
func run() error {
	// This context ends when the process receives Ctrl+C or SIGTERM. It controls
	// connection setup and the HTTP server lifecycle.
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	// Read the connection settings before initializing infrastructure.
	databaseURL, err := config.DatabaseURL()
	if err != nil {
		return err
	}
	kafkaBrokers, err := config.KafkaBrokers()
	if err != nil {
		return err
	}
	kafkaConsumerGroup, err := config.KafkaConsumerGroup()
	if err != nil {
		return err
	}
	technicianTopic, err := config.KafkaTechnicianTopic()
	if err != nil {
		return err
	}
	jobTopic, err := config.KafkaJobTopic()
	if err != nil {
		return err
	}

	// Bound startup time so connecting to an unavailable dependency cannot hang
	// application startup indefinitely.
	connectCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	// Connect to PostgreSQL. Its pool is closed when run returns, after the
	// dispatcher has had a chance to finish queued work during shutdown.
	dbPool, err := postgresconn.Connect(connectCtx, databaseURL)
	if err != nil {
		return err
	}
	defer dbPool.Close()

	// sqlc queries and repositories adapt PostgreSQL operations to application
	// contracts. UC03.1 uses this pool to execute its assignment transaction.
	queries := sqlcdb.New(dbPool)
	assignmentRepository := postgresadapter.NewAssignmentRepository(dbPool, queries)
	assignTechnicians := appassignment.NewAssignTechnicians(assignmentRepository)
	// Build UC03.2 around the existing UC03.1 use case. The worker count limits
	// concurrent assignments; queue size bounds waiting job IDs in memory.
	workerCount, queueSize, err := config.DispatcherSettings()
	if err != nil {
		return err
	}
	jobDispatcher, err := dispatcher.New(assignTechnicians, dispatcher.Config{Workers: workerCount, QueueSize: queueSize}, slog.Default())
	if err != nil {
		return err
	}
	if err := jobDispatcher.Start(context.Background()); err != nil {
		return err
	}
	// Stop accepting jobs and drain queued work before the deferred PostgreSQL
	// pool close runs.
	defer func() {
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if err := jobDispatcher.Shutdown(shutdownCtx); err != nil {
			log.Printf("dispatcher shutdown: %v", err)
		}
	}()

	// UC03.3 uses the same job repository as UC02 and the same dispatcher as job
	// creation. Its bounded keyset cursor rotates between scans to avoid starvation.
	jobRepository := postgresadapter.NewJobRepository(dbPool, queries)
	recoveryInterval, recoveryBatchSize, err := config.RecoverySettings()
	if err != nil {
		return err
	}
	recoverPendingJobs, err := apprecovery.NewRecoverPendingJobs(jobRepository, jobDispatcher, recoveryBatchSize)
	if err != nil {
		return err
	}
	recoveryScheduler, err := recoveryruntime.NewScheduler(
		recoverPendingJobs,
		recoveryruntime.Config{Interval: recoveryInterval},
		slog.Default(),
	)
	if err != nil {
		return err
	}
	if err := recoveryScheduler.Start(context.Background()); err != nil {
		return err
	}
	// Start performs its initial PostgreSQL scan immediately. On exit, stop scans
	// and availability notifications before closing the dispatcher's job queue.
	defer func() {
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if err := recoveryScheduler.Shutdown(shutdownCtx); err != nil {
			log.Printf("recovery scheduler shutdown: %v", err)
		}
	}()
	// Construct application use cases with their repository dependencies. The
	// HTTP layer calls these use cases and does not perform SQL operations itself.
	technicianRepository := postgresadapter.NewTechnicianRepository(dbPool, queries)
	markTechnicianUnavailable := apptechnician.NewMarkUnavailable(technicianRepository)
	technicianEventHandler := kafkaadapter.NewTechnicianUnavailableHandler(markTechnicianUnavailable)
	kafkaReader, err := kafkaconn.NewReader(kafkaBrokers, technicianTopic, kafkaConsumerGroup)
	if err != nil {
		return err
	}
	technicianEventConsumer := kafkaadapter.NewTechnicianUnavailableConsumer(kafkaReader, technicianEventHandler, slog.Default())
	submitJob := func(ctx context.Context, jobID string) (bool, error) {
		if err := jobDispatcher.Submit(ctx, jobID); err != nil {
			if errors.Is(err, dispatcher.ErrQueueFull) {
				return false, nil
			}
			return false, err
		}
		return true, nil
	}
	jobEventHandler := kafkaadapter.NewJobCreatedHandler(
		appjob.NewCreateJobFromEvent(jobRepository),
		submitJob,
		jobTopic,
	)
	jobKafkaReader, err := kafkaconn.NewReader(kafkaBrokers, jobTopic, kafkaConsumerGroup)
	if err != nil {
		_ = technicianEventConsumer.Close()
		return err
	}
	jobEventConsumer := kafkaadapter.NewJobCreatedConsumer(jobKafkaReader, jobEventHandler, slog.Default())
	// These UC01 use cases notify UC03.3 after successful persistence; the
	// scheduler coalesces those notifications into recovery scans.
	registerTechnician := apptechnician.NewRegisterTechnician(technicianRepository, recoveryScheduler)
	updateTechnicianLocation := apptechnician.NewUpdateLocation(technicianRepository)
	updateTechnicianAvailability := apptechnician.NewUpdateAvailability(technicianRepository, recoveryScheduler)
	listTechnicians := apptechnician.NewListTechnicians(technicianRepository)
	listAssignments := appassignment.NewListAssignments(assignmentRepository)
	createJob := appjob.NewCreateJob(jobRepository)
	getJob := appjob.NewGetJob(jobRepository)
	listJobs := appjob.NewListJobs(jobRepository)
	cancelJob := appjob.NewCancelJob(jobRepository)
	startJob := appjob.NewStartJob(jobRepository)
	// Completion releases reservations in PostgreSQL, then notifies UC03.3 after commit.
	completeJob := appjob.NewCompleteJob(jobRepository, recoveryScheduler)
	// Build HTTP handlers. CreateJobHandler also receives the dispatcher so it
	// can submit a job ID after CreateJob has persisted the job.
	registerHandler := httpadapter.NewRegisterTechnicianHandler(registerTechnician)
	updateLocationHandler := httpadapter.NewUpdateTechnicianLocationHandler(updateTechnicianLocation)
	updateAvailabilityHandler := httpadapter.NewUpdateTechnicianAvailabilityHandler(updateTechnicianAvailability)
	listTechniciansHandler := httpadapter.NewListTechniciansHandler(listTechnicians)
	listAssignmentsHandler := httpadapter.NewListAssignmentsHandler(listAssignments)
	createJobHandler := httpadapter.NewCreateJobHandler(createJob, jobDispatcher)
	getJobHandler := httpadapter.NewGetJobHandler(getJob)
	listJobsHandler := httpadapter.NewListJobsHandler(listJobs)
	cancelJobHandler := httpadapter.NewCancelJobHandler(cancelJob)
	startJobHandler := httpadapter.NewStartJobHandler(startJob)
	completeJobHandler := httpadapter.NewCompleteJobHandler(completeJob)
	// Map each HTTP method and path to its handler. POST /jobs persists a pending
	// job and then submits its ID for asynchronous assignment.
	mux := http.NewServeMux()
	mux.Handle("POST /technicians", registerHandler)
	mux.Handle("PUT /technicians/{id}/location", updateLocationHandler)
	mux.Handle("PUT /technicians/{id}/availability", updateAvailabilityHandler)
	mux.Handle("GET /technicians", listTechniciansHandler)
	mux.Handle("GET /assignments", listAssignmentsHandler)
	mux.Handle("POST /jobs", createJobHandler)
	mux.Handle("GET /jobs/{id}", getJobHandler)
	mux.Handle("GET /jobs", listJobsHandler)
	mux.Handle("DELETE /jobs/{id}", cancelJobHandler)
	mux.Handle("PATCH /jobs/{id}/start", startJobHandler)
	mux.Handle("PATCH /jobs/{id}/complete", completeJobHandler)

	// ReadHeaderTimeout limits how long a client can take to send request headers.
	server := &http.Server{Addr: ":8080", Handler: mux, ReadHeaderTimeout: 5 * time.Second}

	consumerCtx, stopConsumer := context.WithCancel(ctx)
	consumerDone := make(chan struct{})
	var consumerErr error
	jobConsumerDone := make(chan struct{})
	var jobConsumerErr error
	go func() {
		consumerErr = technicianEventConsumer.Run(consumerCtx)
		close(consumerDone)
	}()
	go func() {
		jobConsumerErr = jobEventConsumer.Run(consumerCtx)
		close(jobConsumerDone)
	}()
	defer func() {
		stopConsumer()
		if err := technicianEventConsumer.Close(); err != nil {
			log.Printf("Kafka technician consumer close: %v", err)
		}
		if err := jobEventConsumer.Close(); err != nil {
			log.Printf("Kafka job consumer close: %v", err)
		}
		select {
		case <-consumerDone:
		case <-time.After(5 * time.Second):
			log.Printf("Kafka technician consumer did not stop before timeout")
		}
		select {
		case <-jobConsumerDone:
		case <-time.After(5 * time.Second):
			log.Printf("Kafka job consumer did not stop before timeout")
		}
	}()

	// ListenAndServe runs in a goroutine so run can also wait for the termination
	// signal. The buffered channel lets the goroutine report its result without
	// blocking if run has already moved on to shutdown.
	serverErrors := make(chan error, 1)
	go func() {
		serverErrors <- server.ListenAndServe()
	}()

	log.Println("HTTP server listening on :8080; Kafka consumers started")

	// Keep serving until shutdown is requested or the HTTP server exits on error.
	select {
	case <-ctx.Done():
	case err := <-serverErrors:
		if !errors.Is(err, http.ErrServerClosed) {
			return fmt.Errorf("http server: %w", err)
		}
	case <-consumerDone:
		if ctx.Err() == nil {
			if consumerErr != nil {
				return fmt.Errorf("Kafka technician consumer: %w", consumerErr)
			}
			return errors.New("Kafka technician consumer stopped unexpectedly")
		}
	case <-jobConsumerDone:
		if ctx.Err() == nil {
			if jobConsumerErr != nil {
				return fmt.Errorf("Kafka job consumer: %w", jobConsumerErr)
			}
			return errors.New("Kafka job consumer stopped unexpectedly")
		}
	}

	// Stop accepting new HTTP requests and wait briefly for in-flight requests.
	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer shutdownCancel()
	if err := server.Shutdown(shutdownCtx); err != nil {
		return fmt.Errorf("http server shutdown: %w", err)
	}
	if err := ctx.Err(); err != nil && !errors.Is(err, context.Canceled) {
		return err
	}

	return nil
}
