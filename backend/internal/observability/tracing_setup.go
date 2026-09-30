package observability

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"strings"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/exporters/otlp/otlptrace/otlptracehttp"
	"go.opentelemetry.io/otel/propagation"
	sdkresource "go.opentelemetry.io/otel/sdk/resource"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	semconv "go.opentelemetry.io/otel/semconv/v1.37.0"
)

// TraceOptions configures the process-wide tracer.
type TraceOptions struct {
	ServiceName string
	Endpoint    string
	AppEnv      string
	// Logger receives exporter errors. Nil leaves the SDK's default handler.
	Logger *slog.Logger
}

// Setup installs a W3C propagator and, when an OTLP endpoint is configured, an
// OTLP/HTTP exporter. The exporter URL comes from the standard
// OTEL_EXPORTER_OTLP_ENDPOINT and OTEL_EXPORTER_OTLP_TRACES_ENDPOINT variables
// so the SDK appends /v1/traces. An empty endpoint leaves the default no-op
// tracer in place. The returned shutdown function is always safe to call.
func Setup(ctx context.Context, opts TraceOptions) (func(context.Context) error, error) {
	otel.SetTextMapPropagator(propagation.TraceContext{})
	if opts.Logger != nil {
		otel.SetErrorHandler(slogErrorHandler{log: opts.Logger})
	}

	if !tracesEnabled(opts) {
		return func(context.Context) error { return nil }, nil
	}

	exp, err := otlptracehttp.New(ctx)
	if err != nil {
		return nil, fmt.Errorf("otlp exporter: %w", err)
	}

	res, err := tracerResource(opts)
	if err != nil {
		return nil, fmt.Errorf("trace resource: %w", err)
	}

	tpOpts := []sdktrace.TracerProviderOption{
		sdktrace.WithBatcher(redactingExporter{inner: exp}),
		sdktrace.WithResource(res),
	}
	if sampler := productionSampler(opts.AppEnv); sampler != nil {
		tpOpts = append(tpOpts, sdktrace.WithSampler(sampler))
	}

	tp := sdktrace.NewTracerProvider(tpOpts...)
	otel.SetTracerProvider(tp)
	return tp.Shutdown, nil
}

func tracesEnabled(opts TraceOptions) bool {
	if strings.TrimSpace(opts.Endpoint) != "" {
		return true
	}
	return strings.TrimSpace(os.Getenv("OTEL_EXPORTER_OTLP_TRACES_ENDPOINT")) != ""
}

// productionSampler returns the 10% parent-based sampler used when APP_ENV is
// production and OTEL_TRACES_SAMPLER is unset. Any other case returns nil so
// the SDK applies its own default or the sampler named in the environment.
func productionSampler(appEnv string) sdktrace.Sampler {
	if strings.TrimSpace(os.Getenv("OTEL_TRACES_SAMPLER")) != "" {
		return nil
	}
	if strings.EqualFold(strings.TrimSpace(appEnv), "production") {
		return sdktrace.ParentBased(sdktrace.TraceIDRatioBased(0.1))
	}
	return nil
}

func tracerResource(opts TraceOptions) (*sdkresource.Resource, error) {
	name := strings.TrimSpace(opts.ServiceName)
	if name == "" {
		name = "ragdesk"
	}
	explicit := sdkresource.NewWithAttributes(
		semconv.SchemaURL,
		semconv.ServiceName(name),
		semconv.DeploymentEnvironmentName(opts.AppEnv),
	)
	res, err := sdkresource.Merge(sdkresource.Default(), explicit)
	if err != nil && !errors.Is(err, sdkresource.ErrSchemaURLConflict) {
		return nil, err
	}
	return res, nil
}

type slogErrorHandler struct {
	log *slog.Logger
}

func (h slogErrorHandler) Handle(err error) {
	if h.log == nil || err == nil {
		return
	}
	h.log.Error("otel", "err", err)
}
