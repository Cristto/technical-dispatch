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

	httpadapter "github.com/Cristto/technical-dispatch/internal/adapters/inbound/http"
	postgresadapter "github.com/Cristto/technical-dispatch/internal/adapters/outbound/postgres"
	sqlcdb "github.com/Cristto/technical-dispatch/internal/adapters/outbound/postgres/generated"
	kafkaconn "github.com/Cristto/technical-dispatch/internal/application/ports/outbound/kafka"
	postgresconn "github.com/Cristto/technical-dispatch/internal/application/ports/outbound/postgres"
	apptechnician "github.com/Cristto/technical-dispatch/internal/application/usecase/technician"
	"github.com/Cristto/technical-dispatch/internal/config"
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

	// Establish Kafka connection with timeout. Similar to the database connection,
	// this will be closed automatically on function exit.
	kafkaConn, err := kafkaconn.Connect(connectCtx, kafkaBrokers)
	if err != nil {
		return err
	}
	defer kafkaConn.Close()

	queries := sqlcdb.New(dbPool)
	technicianRepository := postgresadapter.NewTechnicianRepository(queries)
	registerTechnician := apptechnician.NewRegisterTechnician(technicianRepository)
	updateTechnicianLocation := apptechnician.NewUpdateLocation(technicianRepository)
	updateTechnicianAvailability := apptechnician.NewUpdateAvailability(technicianRepository)
	listTechnicians := apptechnician.NewListTechnicians(technicianRepository)
	registerHandler := httpadapter.NewRegisterTechnicianHandler(registerTechnician)
	updateLocationHandler := httpadapter.NewUpdateTechnicianLocationHandler(updateTechnicianLocation)
	updateAvailabilityHandler := httpadapter.NewUpdateTechnicianAvailabilityHandler(updateTechnicianAvailability)
	listTechniciansHandler := httpadapter.NewListTechniciansHandler(listTechnicians)
	mux := http.NewServeMux()
	mux.Handle("POST /technicians", registerHandler)
	mux.Handle("PUT /technicians/{id}/location", updateLocationHandler)
	mux.Handle("PUT /technicians/{id}/availability", updateAvailabilityHandler)
	mux.Handle("GET /technicians", listTechniciansHandler)

	server := &http.Server{Addr: ":8080", Handler: mux, ReadHeaderTimeout: 5 * time.Second}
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
