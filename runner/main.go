package main

import (
	"context"
	"errors"
	"flag"
	"log"
	"net/http"
	"os"
	"os/signal"

	funcmanager "github.com/alebaldissera/functions-orchestrator/runner/func-manager"
	"github.com/alebaldissera/functions-orchestrator/runner/handler"
	otel_setup "github.com/alebaldissera/functions-orchestrator/runner/otel-setup"
)

func run(noDocker bool) error {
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
	dockerClient := funcmanager.Init(noDocker)
	defer dockerClient.Close()

	// srv := &http.Server{
	// 	Addr:        ":8080",
	// 	BaseContext: func(_ net.Listener) context.Context { return ctx },
	// 	// ReadTimeout:  time.Second,
	// 	// WriteTimeout: 10 * time.Second,
	// 	Handler: newHTTPHandler(),
	// }
	srvErr := make(chan error, 1)
	go func() {

		http.HandleFunc("/events/{name}", handler.HandleFunctionEvents)
		http.HandleFunc("POST /functions/{name}/invoke", handler.HandleInvokeFunction)
		http.HandleFunc("POST /invocations/{id}/result", handler.HandleFunctionResponse)

		srvErr <- http.ListenAndServe(":8080", nil)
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

	noDocker := flag.Bool("noDocker", false, "Run with a test function without docker")
	// address := flag.String("address", "127.0.0.1", "Set the IP that functions will use to connect to the runner")
	flag.Parse()

	if err := run(*noDocker); err != nil {
		log.Fatalln(err)
	}
}
