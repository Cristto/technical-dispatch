package main

import (
	"context"
	"errors"
	"log"
	"os/signal"
	"syscall"
	"time"

	kafkaconn "github.com/Cristto/technical-dispatch/internal/application/ports/outbound/kafka"
	postgresconn "github.com/Cristto/technical-dispatch/internal/application/ports/outbound/postgres"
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
	db, err := postgresconn.Connect(connectCtx, databaseURL)
	if err != nil {
		return err
	}
	defer db.Close()

	// Establish Kafka connection with timeout. Similar to the database connection,
	// this will be closed automatically on function exit.
	kafkaConn, err := kafkaconn.Connect(connectCtx, kafkaBrokers)
	if err != nil {
		return err
	}
	defer kafkaConn.Close()

	log.Println("PostgreSQL and Kafka connections established")

	// Block indefinitely until the context is cancelled (signal received).
	// This keeps the application running as a long-lived service.
	<-ctx.Done()

	// Check if the context was cancelled for an unexpected reason (not just
	// from receiving SIGINT/SIGTERM). If so, return the error.
	if err := ctx.Err(); !errors.Is(err, context.Canceled) {
		return err
	}

	return nil
}
