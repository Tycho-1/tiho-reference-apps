// Package telemetry initializes OpenTelemetry tracing for the app.
package telemetry

import (
	"context"
	"log"
	"os"
	"strings"
	"time"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/exporters/otlp/otlptrace/otlptracehttp"
	"go.opentelemetry.io/otel/sdk/resource"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	semconv "go.opentelemetry.io/otel/semconv/v1.26.0"
)

// InitTracer sets the global TracerProvider with an OTLP HTTP exporter when
// OTEL_EXPORTER_OTLP_ENDPOINT is set. Otherwise tracing stays a no-op provider.
// Returns a shutdown function to flush spans on exit.
func InitTracer() func() {
	ctx := context.Background()
	serviceName := os.Getenv("OTEL_SERVICE_NAME")
	if serviceName == "" {
		serviceName = "gowiki"
	}

	endpoint := strings.TrimSpace(os.Getenv("OTEL_EXPORTER_OTLP_ENDPOINT"))
	if endpoint == "" {
		log.Print("otel: OTEL_EXPORTER_OTLP_ENDPOINT unset, tracing no-op")
		tp := sdktrace.NewTracerProvider()
		otel.SetTracerProvider(tp)
		return func() {}
	}

	hostPort := endpoint
	if strings.HasPrefix(endpoint, "http://") {
		hostPort = strings.TrimPrefix(endpoint, "http://")
	} else if strings.HasPrefix(endpoint, "https://") {
		hostPort = strings.TrimPrefix(endpoint, "https://")
	}
	if idx := strings.Index(hostPort, "/"); idx >= 0 {
		hostPort = hostPort[:idx]
	}

	opts := []otlptracehttp.Option{
		otlptracehttp.WithEndpoint(hostPort),
	}
	if otlpInsecure(endpoint) {
		opts = append(opts, otlptracehttp.WithInsecure())
	}

	exp, err := otlptracehttp.New(ctx, opts...)
	if err != nil {
		log.Printf("otel: failed to create OTLP exporter: %v (tracing disabled)", err)
		tp := sdktrace.NewTracerProvider()
		otel.SetTracerProvider(tp)
		return func() {}
	}

	res, err := resource.Merge(
		resource.Default(),
		resource.NewWithAttributes(
			semconv.SchemaURL,
			semconv.ServiceName(serviceName),
		),
	)
	if err != nil {
		log.Printf("otel: resource merge: %v", err)
	}

	tp := sdktrace.NewTracerProvider(
		sdktrace.WithBatcher(exp),
		sdktrace.WithResource(res),
	)
	otel.SetTracerProvider(tp)
	log.Printf("otel: exporting traces to %s as %s", endpoint, serviceName)

	shutdown := func() {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if err := tp.Shutdown(ctx); err != nil {
			log.Printf("otel: tracer shutdown: %v", err)
		}
	}
	return shutdown
}

func otlpInsecure(endpoint string) bool {
	if strings.HasPrefix(endpoint, "https://") {
		return false
	}
	switch strings.ToLower(os.Getenv("OTEL_EXPORTER_OTLP_INSECURE")) {
	case "false", "0":
		return false
	default:
		return true
	}
}
