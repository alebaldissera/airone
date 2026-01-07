package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"

	"github.com/alebaldissera/airone/controller/config"
	"github.com/alebaldissera/airone/controller/db/surrealdb"
	"github.com/alebaldissera/airone/controller/handlers"
	otel_setup "github.com/alebaldissera/airone/controller/otel-setup"
	"github.com/alebaldissera/airone/controller/workers"
)

func run() error {
	// Handle SIGINT gracefully
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()

	// // Setup OTLP
	otelShutdown, err := otel_setup.SetupOTelSDK(ctx)
	if err != nil {
		return err
	}
	defer func() {
		err = errors.Join(err, otelShutdown(ctx))
	}()

	surrealdb.Init(ctx)
	workers.Init()

	srvErr := make(chan error, 1)
	go func() {
		// http.HandleFunc("POST /runners", handlers.CreateRunner)
		// http.HandleFunc("GET /runners", handlers.ListRunners)
		// http.HandleFunc("DELETE /runners/{id}", handlers.RemoveRunner)

		http.HandleFunc("POST /runners/feedback", handlers.PushFeedbackHandler)

		http.HandleFunc("POST /functions/{name}/invoke", handlers.InvokeFunction)

		srvErr <- http.ListenAndServe(fmt.Sprintf(":%d", config.Config().Port), nil)
	}()

	// go workers.HealthCheckLoop(ctx)

	// Wait for interruption.
	select {
	case err = <-srvErr:
		// Error when starting HTTP server.
		return err
	case <-ctx.Done():
		// Wait for first CTRL+C.
		// Stop receiving signal notifications as soon as possible.
		stop()
	}

	// When Shutdown is called, ListenAndServe immediately returns ErrServerClosed.
	return nil
}

func main() {
	log.Println("Starting controller...")

	config.Init()

	if err := run(); err != nil {
		log.Fatalln(err)
	}
}
