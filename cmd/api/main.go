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

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	databaseURL, err := config.DatabaseURL()
	if err != nil {
		return err
	}
	kafkaBrokers, err := config.KafkaBrokers()
	if err != nil {
		return err
	}

	connectCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	db, err := postgresconn.Connect(connectCtx, databaseURL)
	if err != nil {
		return err
	}
	defer db.Close()

	kafkaConn, err := kafkaconn.Connect(connectCtx, kafkaBrokers)
	if err != nil {
		return err
	}
	defer kafkaConn.Close()

	log.Println("PostgreSQL and Kafka connections established")
	<-ctx.Done()
	if err := ctx.Err(); !errors.Is(err, context.Canceled) {
		return err
	}
	return nil
}
