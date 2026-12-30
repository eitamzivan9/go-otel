// Command go-otel is a minimal OpenTelemetry example.
// It exists so that `go mod vendor` captures the otel API, SDK and
// stdout exporter, making them buildable on an offline network.
package main

import (
	"context"
	"errors"
	"fmt"
	"os"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/exporters/stdout/stdouttrace"
	"go.opentelemetry.io/otel/sdk/resource"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	semconv "go.opentelemetry.io/otel/semconv/v1.45.0" // must match the schema version used by the SDK
)

// newTracerProvider builds a tracer provider that prints spans to stdout.
func newTracerProvider() (*sdktrace.TracerProvider, error) {
	exporter, err := stdouttrace.New(stdouttrace.WithPrettyPrint())
	if err != nil {
		return nil, fmt.Errorf("create stdout exporter: %w", err)
	}

	res, err := resource.Merge(
		resource.Default(),
		resource.NewWithAttributes(semconv.SchemaURL, semconv.ServiceName("go-otel")),
	)
	if err != nil {
		return nil, fmt.Errorf("create resource: %w", err)
	}

	return sdktrace.NewTracerProvider(
		sdktrace.WithBatcher(exporter),
		sdktrace.WithResource(res),
	), nil
}

func run(ctx context.Context) (err error) {
	tp, err := newTracerProvider()
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, tp.Shutdown(ctx)) }()
	otel.SetTracerProvider(tp)

	tracer := otel.Tracer("go-otel/example")
	_, span := tracer.Start(ctx, "hello")
	span.SetAttributes(attribute.String("greeting", "hello from the closed network"))
	span.End()
	return nil
}

func main() {
	if err := run(context.Background()); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}
