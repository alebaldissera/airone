package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"log/slog"
	"net/http"
	"os"
	"os/signal"

	"github.com/alebaldissera/airone/runner/config"
	funcmanager "github.com/alebaldissera/airone/runner/func-manager"
	"github.com/alebaldissera/airone/runner/handler"
	otel_setup "github.com/alebaldissera/airone/runner/otel-setup"
	"github.com/alebaldissera/airone/runner/statistics"
)

func run() error {
	// Handle SIGINT gracefully
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()

	// Setup OTLP
	otelShutdown, err := otel_setup.SetupOTelSDK(ctx)
	if err != nil {
		return err
	}
	defer func() {
		err = errors.Join(err, otelShutdown(context.Background()))
	}()

	// Init function manager
	dockerClient := funcmanager.Init()
	defer dockerClient.Close()

	go statistics.FeedbackPush()

	// srv := &http.Server{
	// 	Addr:        ":8080",
	// 	BaseContext: func(_ net.Listener) context.Context { return ctx },
	// 	// ReadTimeout:  time.Second,
	// 	// WriteTimeout: 10 * time.Second,
	// 	Handler: newHTTPHandler(),
	// }

	srvErr := make(chan error, 1)
	go func() {
		// Controller endpoints
		http.HandleFunc("POST /functions/invoke", handler.HandleInvokeFunction)

		// Function endpoint
		http.HandleFunc("/functions/{name}/{id}/events", handler.HandleFunctionEvents)
		http.HandleFunc("POST /invocations/{id}/result", handler.HandleFunctionResponse)
		http.HandleFunc("GET /statistics/generic", statistics.GetStatisticsHandler)

		httpBindAddress := fmt.Sprintf(":%d", config.Config().Port)
		slog.InfoContext(ctx, fmt.Sprintf("Binding http server to %s", httpBindAddress))
		srvErr <- http.ListenAndServe(httpBindAddress, nil)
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
	// err = srv.Shutdown(context.Background())
	return nil
}

// func newHTTPHandler() http.Handler {
// 	mux := http.NewServeMux()

// handleFunc := func(pattern string, handler func(http.ResponseWriter, *http.Request)) {
// 	otlpHandler := otelhttp.WithRouteTag(pattern, http.HandlerFunc(handler))
// 	mux.Handle(pattern, otlpHandler)
// }

// handleFunc("/events/{name}", handler.HandleFunctionEvents)
// handleFunc("POST /functions/{name}/invoke", handler.HandleInvokeFunction)
// handleFunc("POST /invocations/{id}/result", handler.HandleFunctionResponse)

// return otelhttp.NewHandler(mux, "/")
// 	return http.mux
// }

func main() {
	log.Println("Starting runner...")

	config.Init()

	if err := run(); err != nil {
		log.Fatalln(err)
	}
}
