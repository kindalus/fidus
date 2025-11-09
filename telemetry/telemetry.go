package telemetry

import (
	"context"
	"errors"
	"net/http"
	"os"
	"time"

	"go.opentelemetry.io/contrib/instrumentation/net/http/otelhttp"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/exporters/stdout/stdoutmetric"
	"go.opentelemetry.io/otel/exporters/stdout/stdouttrace"
	"go.opentelemetry.io/otel/metric"
	"go.opentelemetry.io/otel/propagation"
	sdkmetric "go.opentelemetry.io/otel/sdk/metric"
	"go.opentelemetry.io/otel/sdk/resource"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	semconv "go.opentelemetry.io/otel/semconv/v1.26.0"
	"go.opentelemetry.io/otel/trace"
)

// Instruments bundles the metric instruments used across the service.
type Instruments struct {
	RequestCount       metric.Int64Counter
	ValidationLatency  metric.Float64Histogram
	ValidationDuration metric.Float64Histogram
}

// Setup configures OpenTelemetry with stdout exporters so that traces and metrics
// are logged locally. It returns the created instruments along with a shutdown
// function that must be called on program exit.
func Setup(ctx context.Context, serviceName, serviceVersion string) (*Instruments, func(context.Context) error, error) {
	res, err := resource.New(
		ctx,
		resource.WithFromEnv(),
		resource.WithOS(),
		resource.WithProcess(),
		resource.WithHost(),
		resource.WithAttributes(
			semconv.ServiceName(serviceName),
			semconv.ServiceVersion(serviceVersion),
			attribute.String("telemetry.exporter", "stdout"),
		),
	)
	if err != nil {
		return nil, nil, err
	}

	traceExporter, err := stdouttrace.New(
		stdouttrace.WithPrettyPrint(),
		stdouttrace.WithWriter(os.Stdout),
	)
	if err != nil {
		return nil, nil, err
	}

	tracerProvider := sdktrace.NewTracerProvider(
		sdktrace.WithSampler(sdktrace.ParentBased(sdktrace.AlwaysSample())),
		sdktrace.WithBatcher(traceExporter),
		sdktrace.WithResource(res),
	)

	metricExporter, err := stdoutmetric.New(
		stdoutmetric.WithPrettyPrint(),
		stdoutmetric.WithWriter(os.Stdout),
	)
	if err != nil {
		return nil, nil, err
	}

	metricReader := sdkmetric.NewPeriodicReader(
		metricExporter,
		sdkmetric.WithInterval(10*time.Second),
	)

	meterProvider := sdkmetric.NewMeterProvider(
		sdkmetric.WithResource(res),
		sdkmetric.WithReader(metricReader),
	)

	otel.SetTracerProvider(tracerProvider)
	otel.SetTextMapPropagator(
		propagation.NewCompositeTextMapPropagator(
			propagation.TraceContext{},
			propagation.Baggage{},
		),
	)
	otel.SetMeterProvider(meterProvider)

	meter := meterProvider.Meter(serviceName)

	requestCount, err := meter.Int64Counter(
		"proofs.http.requests",
		metric.WithDescription("Total HTTP requests received"),
	)
	if err != nil {
		return nil, nil, err
	}

	validationLatency, err := meter.Float64Histogram(
		"proofs.validation.latency.seconds",
		metric.WithUnit("s"),
		metric.WithDescription("End-to-end validation latency per HTTP request"),
	)
	if err != nil {
		return nil, nil, err
	}

	validationDuration, err := meter.Float64Histogram(
		"proofs.validation.duration.seconds",
		metric.WithUnit("s"),
		metric.WithDescription("Time spent executing the validation pipeline"),
	)
	if err != nil {
		return nil, nil, err
	}

	instruments := &Instruments{
		RequestCount:       requestCount,
		ValidationLatency:  validationLatency,
		ValidationDuration: validationDuration,
	}

	shutdown := func(ctx context.Context) error {
		var errs []error
		if err := meterProvider.Shutdown(ctx); err != nil {
			errs = append(errs, err)
		}
		if err := tracerProvider.Shutdown(ctx); err != nil {
			errs = append(errs, err)
		}
		return errors.Join(errs...)
	}

	return instruments, shutdown, nil
}

// Tracer returns the service tracer to avoid recreating tracers in multiple places.
func Tracer() trace.Tracer {
	return otel.Tracer("proofs/validation")
}

// HTTPHandler wraps an http.Handler with otelhttp instrumentation.
// This helper keeps the otelhttp dependency localized to the telemetry package.
func HTTPHandler(handlerName string, h http.Handler) http.Handler {
	return otelhttp.NewHandler(h, handlerName)
}
