// Package tracing provides OpenTelemetry tracing for the strava CLI.
package tracing

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"os"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/exporters/otlp/otlptrace/otlptracehttp"
	"go.opentelemetry.io/otel/exporters/stdout/stdouttrace"
	"go.opentelemetry.io/otel/sdk/resource"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	semconv "go.opentelemetry.io/otel/semconv/v1.40.0"
)

// Init configures tracing from environment variables and returns a shutdown function.
// If STRAVA_GO_TRACER_EXPORTER is unset or "none", initialization and shutdown are no-ops.
func Init(ctx context.Context, serviceName string) (func(context.Context) error, error) {
	exporterName := os.Getenv("STRAVA_GO_TRACER_EXPORTER")
	if exporterName == "" || exporterName == "none" {
		return func(context.Context) error { return nil }, nil
	}
	exp, err := newExporter(ctx, exporterName)
	if err != nil {
		return nil, err
	}

	tp := sdktrace.NewTracerProvider(
		sdktrace.WithBatcher(exp, sdktrace.WithBlocking()),
		sdktrace.WithSampler(sdktrace.AlwaysSample()),
		sdktrace.WithResource(newResource(serviceName)),
	)
	otel.SetTracerProvider(tp)
	otel.SetErrorHandler(otel.ErrorHandlerFunc(func(err error) {
		slog.Error("OpenTelemetry error", "err", err)
	}))
	return tp.Shutdown, nil
}

func newResource(serviceName string) *resource.Resource {
	return resource.NewWithAttributes(
		semconv.SchemaURL,
		semconv.ServiceName(serviceName),
	)
}

func newExporter(ctx context.Context, name string) (sdktrace.SpanExporter, error) {
	switch name {
	case "stdout":
		return stdouttrace.New(stdouttrace.WithWriter(os.Stderr))
	case "otlp":
		endpoint := os.Getenv("STRAVA_GO_OTLP_ENDPOINT")
		if endpoint == "" {
			return nil, errors.New("STRAVA_GO_OTLP_ENDPOINT is required when STRAVA_GO_TRACER_EXPORTER=otlp")
		}
		return otlptracehttp.New(ctx, otlptracehttp.WithEndpointURL(endpoint))
	default:
		return nil, fmt.Errorf("unknown STRAVA_GO_TRACER_EXPORTER: %q (none|stdout|otlp)", name)
	}
}
