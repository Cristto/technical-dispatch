package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os/signal"
	"syscall"
	"time"

	apptechnician "github.com/Cristto/technical-dispatch/internal/application/technician"
	appjob "github.com/Cristto/technical-dispatch/internal/application/job"
	"github.com/Cristto/technical-dispatch/internal/config"
	kafkaconn "github.com/Cristto/technical-dispatch/internal/infrastructure/kafka"
	postgresconn "github.com/Cristto/technical-dispatch/internal/infrastructure/postgres"
	sqlcdb "github.com/Cristto/technical-dispatch/internal/infrastructure/postgres/generated"
	httpadapter "github.com/Cristto/technical-dispatch/internal/interfaceadapters/controller/http"
	postgresadapter "github.com/Cristto/technical-dispatch/internal/interfaceadapters/persistence/postgres"
)

// main is the entry point of the application. It runs the run function and exits
// with a fatal error if something goes wrong.
func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

// run establishes connections to PostgreSQL and Kafka, then waits indefinitely
// until it receives a termination signal (SIGINT or SIGTERM). It returns an
// error if any step fails or if the context is cancelled for an unexpected reason.
func run() error {
	// Create a context that listens for interrupt signals (Ctrl+C or kill signal)
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	// Load configuration values from environment variables
	databaseURL, err := config.DatabaseURL()
	if err != nil {
		return err
	}
	kafkaBrokers, err := config.KafkaBrokers()
	if err != nil {
		return err
	}

	// Create a context with timeout for connection establishment
	connectCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	// Establish database connection with timeout. The defer ensures the connection
	// will be closed when run() returns, regardless of success or failure.
	dbPool, err := postgresconn.Connect(connectCtx, databaseURL)
	if err != nil {
		return err
	}
	defer dbPool.Close()

	queries := sqlcdb.New(dbPool)
	technicianRepository := postgresadapter.NewTechnicianRepository(queries)
	registerTechnician := apptechnician.NewRegisterTechnician(technicianRepository)
	updateTechnicianLocation := apptechnician.NewUpdateLocation(technicianRepository)
	updateTechnicianAvailability := apptechnician.NewUpdateAvailability(technicianRepository)
	listTechnicians := apptechnician.NewListTechnicians(technicianRepository)
	createJob := appjob.NewCreateJob(postgresadapter.NewJobRepository(queries))
	getJob := appjob.NewGetJob(postgresadapter.NewJobRepository(queries))
	listJobs := appjob.NewListJobs(postgresadapter.NewJobRepository(queries))
	cancelJob := appjob.NewCancelJob(postgresadapter.NewJobRepository(queries))
	startJob := appjob.NewStartJob(postgresadapter.NewJobRepository(queries))
	completeJob := appjob.NewCompleteJob(postgresadapter.NewJobRepository(queries))
	registerHandler := httpadapter.NewRegisterTechnicianHandler(registerTechnician)
	updateLocationHandler := httpadapter.NewUpdateTechnicianLocationHandler(updateTechnicianLocation)
	updateAvailabilityHandler := httpadapter.NewUpdateTechnicianAvailabilityHandler(updateTechnicianAvailability)
	listTechniciansHandler := httpadapter.NewListTechniciansHandler(listTechnicians)
	createJobHandler := httpadapter.NewCreateJobHandler(createJob)
	getJobHandler := httpadapter.NewGetJobHandler(getJob)
	listJobsHandler := httpadapter.NewListJobsHandler(listJobs)
	cancelJobHandler := httpadapter.NewCancelJobHandler(cancelJob)
	startJobHandler := httpadapter.NewStartJobHandler(startJob)
	completeJobHandler := httpadapter.NewCompleteJobHandler(completeJob)
	mux := http.NewServeMux()
	mux.Handle("POST /technicians", registerHandler)
	mux.Handle("PUT /technicians/{id}/location", updateLocationHandler)
	mux.Handle("PUT /technicians/{id}/availability", updateAvailabilityHandler)
	mux.Handle("GET /technicians", listTechniciansHandler)
	mux.Handle("POST /jobs", createJobHandler)
	mux.Handle("GET /jobs/{id}", getJobHandler)
	mux.Handle("GET /jobs", listJobsHandler)
	mux.Handle("DELETE /jobs/{id}", cancelJobHandler)
	mux.Handle("PATCH /jobs/{id}/start", startJobHandler)
	mux.Handle("PATCH /jobs/{id}/complete", completeJobHandler)

	server := &http.Server{Addr: ":8080", Handler: mux, ReadHeaderTimeout: 5 * time.Second}

	// Establish Kafka connection with timeout. Similar to the database connection,
	// this will be closed automatically on function exit.
	kafkaConn, err := kafkaconn.Connect(connectCtx, kafkaBrokers)
	if err != nil {
		return err
	}
	defer kafkaConn.Close()

	serverErrors := make(chan error, 1)
	go func() {
		serverErrors <- server.ListenAndServe()
	}()

	log.Println("HTTP server listening on :8080; PostgreSQL and Kafka connections established")

	select {
	case <-ctx.Done():
	case err := <-serverErrors:
		if !errors.Is(err, http.ErrServerClosed) {
			return fmt.Errorf("http server: %w", err)
		}
	}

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
