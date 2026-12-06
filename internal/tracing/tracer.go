package tracing

import (
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/trace"
)

// Tracer returns the CLI tracer from the global tracer provider.
func Tracer() trace.Tracer {
	return otel.Tracer("strava-go")
}
