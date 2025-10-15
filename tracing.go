package telemetry

import (
	"context"

	"github.com/hivemindd/kit/env"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/exporters/otlp/otlptrace/otlptracehttp"
	"go.opentelemetry.io/otel/sdk/resource"
	tracesdk "go.opentelemetry.io/otel/sdk/trace"
	semconv "go.opentelemetry.io/otel/semconv/v1.4.0"
	"go.uber.org/zap"
)

// initTracer initializes OpenTelemetry tracing with OTLP HTTP exporter
func InitTracer(serviceName string, otlpEndpoint string, logger *zap.Logger) (*tracesdk.TracerProvider, func()) {
	// Check if OTLP endpoint is provided
	if otlpEndpoint == "" {
		logger.Warn("OTLP endpoint not configured, OpenTelemetry tracing will be disabled",
			zap.String("service", serviceName),
			zap.String("env_var", "OTLP_TRACES_ENDPOINT"))
		return nil, func() {} // Return nil tracer provider and no-op shutdown function
	}

	// Create OTLP HTTP exporter
	exp, err := otlptracehttp.New(context.Background(),
		otlptracehttp.WithEndpoint(otlpEndpoint),
		otlptracehttp.WithInsecure(), // Use this for HTTP endpoints
	)
	if err != nil {
		logger.Fatal("Failed to create OTLP exporter", zap.Error(err))
	}

	// Create resource
	res, err := resource.New(context.Background(),
		resource.WithAttributes(
			semconv.ServiceNameKey.String(serviceName),
			semconv.ServiceVersionKey.String("1.0.0"),
			semconv.DeploymentEnvironmentKey.String(string(env.Get())),
		),
	)
	if err != nil {
		logger.Fatal("Failed to create resource", zap.Error(err))
	}

	// Create tracer provider
	tp := tracesdk.NewTracerProvider(
		tracesdk.WithBatcher(exp),
		tracesdk.WithResource(res),
	)
	otel.SetTracerProvider(tp)

	logger.Info("OpenTelemetry tracing initialized with OTLP",
		zap.String("service", serviceName),
		zap.String("otlp_endpoint", otlpEndpoint),
		zap.String("environment", string(env.Get())))

	return tp, func() {
		if err := tp.Shutdown(context.Background()); err != nil {
			logger.Error("Failed to shutdown tracer provider", zap.Error(err))
		}
	}
}
