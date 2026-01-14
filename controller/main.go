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
	functionbuild "github.com/alebaldissera/airone/controller/function-build"
	"github.com/alebaldissera/airone/controller/handlers"
	otel_setup "github.com/alebaldissera/airone/controller/otel-setup"
	"github.com/alebaldissera/airone/controller/workers"
)

func run() error {
	// Handle SIGINT gracefully
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()

	functionbuild.Init()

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

		http.HandleFunc("POST /runners/feedback", handlers.PushFeedbackHandler)

		http.HandleFunc("POST /functions/{name}/invoke", handlers.InvokeFunction)

		http.HandleFunc("POST /functions", handlers.CreateFunction)
		http.HandleFunc("PUT /functions/{name}/code", handlers.UpdateFunctionCode)
		http.HandleFunc("DELETE /functions/{name}", handlers.DeleteFunction)

		srvErr <- http.ListenAndServe(fmt.Sprintf(":%d", config.Config().Port), nil)
	}()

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
