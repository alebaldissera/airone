package otel_setup

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/alebaldissera/airone/runner/config"
	"github.com/alebaldissera/airone/runner/constants"
	"go.opentelemetry.io/contrib/bridges/otelslog"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/exporters/otlp/otlplog/otlploghttp"
	"go.opentelemetry.io/otel/exporters/otlp/otlpmetric/otlpmetrichttp"
	"go.opentelemetry.io/otel/exporters/otlp/otlptrace/otlptracehttp"
	"go.opentelemetry.io/otel/log/global"
	"go.opentelemetry.io/otel/propagation"
	"go.opentelemetry.io/otel/sdk/log"
	"go.opentelemetry.io/otel/sdk/metric"
	"go.opentelemetry.io/otel/sdk/resource"
	"go.opentelemetry.io/otel/sdk/trace"
	semconv "go.opentelemetry.io/otel/semconv/v1.26.0"
)

// setupOTelSDK bootstraps the OpenTelemetry pipeline.
// If it does not return an error, make sure to call shutdown for proper cleanup.
func SetupOTelSDK(ctx context.Context) (func(context.Context) error, error) {
	var shutdownFuncs []func(context.Context) error
	var err error

	// shutdown calls cleanup functions registered via shutdownFuncs.
	// The errors from the calls are joined.
	// Each registered cleanup will be invoked once.
	shutdown := func(ctx context.Context) error {
		var err error
		for _, fn := range shutdownFuncs {
			err = errors.Join(err, fn(ctx))
		}
		shutdownFuncs = nil
		return err
	}

	// handleErr calls shutdown for cleanup and makes sure that all errors are returned.
	handleErr := func(inErr error) {
		err = errors.Join(inErr, shutdown(ctx))
	}

	// Set up propagator.
	prop := NewPropagator()
	otel.SetTextMapPropagator(prop)

	rs, _ := resource.New(
		context.Background(),
		resource.WithAttributes(
			semconv.ServiceNamespace(constants.OTEL_SERVICE_NAMESPACE),
			semconv.ServiceName(constants.OTEL_SERVICE_NAME),
			semconv.ServiceInstanceID(config.Config().InstanceId),
		))

	// Set up trace provider.
	tracerProvider, err := NewTracerProvider(rs)
	// Tracer = tracerProvider.Tracer("github.com/alebaldissera/functions-orchestrator/runner")
	if err != nil {
		handleErr(err)
		return shutdown, err
	}
	shutdownFuncs = append(shutdownFuncs, tracerProvider.Shutdown)
	otel.SetTracerProvider(tracerProvider)

	// Set up meter provider.
	meterProvider, err := NewMeterProvider(rs)
	if err != nil {
		handleErr(err)
		return shutdown, err
	}
	shutdownFuncs = append(shutdownFuncs, meterProvider.Shutdown)
	otel.SetMeterProvider(meterProvider)

	// Set up logger provider.
	loggerProvider, err := NewLoggerProvider(rs)
	if err != nil {
		handleErr(err)
		return shutdown, err
	}
	shutdownFuncs = append(shutdownFuncs, loggerProvider.Shutdown)
	global.SetLoggerProvider(loggerProvider)

	handler := otelslog.NewHandler(fmt.Sprintf("%s-%s-logger", constants.OTEL_SERVICE_NAMESPACE, constants.OTEL_SERVICE_NAME), otelslog.WithLoggerProvider(loggerProvider))
	logger := slog.New(handler)
	slog.SetDefault(logger)

	return shutdown, err
}

func NewPropagator() propagation.TextMapPropagator {
	return propagation.NewCompositeTextMapPropagator(
		propagation.TraceContext{},
		propagation.Baggage{},
	)
}

func NewTracerProvider(rs *resource.Resource) (*trace.TracerProvider, error) {
	// traceExporter, err := stdouttrace.New(
	// 	stdouttrace.WithPrettyPrint(),
	// )
	traceExporter, err := otlptracehttp.New(
		context.Background(),
		otlptracehttp.WithCompression(otlptracehttp.GzipCompression),
		otlptracehttp.WithEndpoint(config.Config().OtelEndpoint),
		otlptracehttp.WithInsecure(),
	)
	if err != nil {
		return nil, err
	}

	tracerProvider := trace.NewTracerProvider(
		trace.WithBatcher(traceExporter,
			// Default is 5s. Set to 1s for demonstrative purposes.
			trace.WithBatchTimeout(time.Second)),
		trace.WithResource(rs))
	return tracerProvider, nil
}

func NewMeterProvider(rs *resource.Resource) (*metric.MeterProvider, error) {
	// metricExporter, err := stdoutmetric.New()

	metricExporter, err := otlpmetrichttp.New(context.Background(),
		otlpmetrichttp.WithEndpoint(config.Config().OtelEndpoint),
		otlpmetrichttp.WithCompression(otlpmetrichttp.GzipCompression),
		otlpmetrichttp.WithInsecure(),
	)

	if err != nil {
		return nil, err
	}

	meterProvider := metric.NewMeterProvider(
		metric.WithReader(metric.NewPeriodicReader(metricExporter,
			// Default is 1m. Set to 3s for demonstrative purposes.
			metric.WithInterval(3*time.Second))),
		metric.WithResource(rs))
	return meterProvider, nil
}

func NewLoggerProvider(rs *resource.Resource) (*log.LoggerProvider, error) {
	// logExporter, err := stdoutlog.New()
	logExporter, err := otlploghttp.New(
		context.Background(),
		otlploghttp.WithCompression(otlploghttp.GzipCompression),
		otlploghttp.WithEndpoint(config.Config().OtelEndpoint),
		otlploghttp.WithInsecure(),
	)
	if err != nil {
		return nil, err
	}

	loggerProvider := log.NewLoggerProvider(
		log.WithProcessor(log.NewBatchProcessor(logExporter)),
		log.WithResource(rs),
	)

	return loggerProvider, nil
}
