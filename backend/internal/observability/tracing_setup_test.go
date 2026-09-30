package observability

import (
	"strings"
	"testing"
)

func TestProductionSamplerDefault(t *testing.T) {
	t.Setenv("OTEL_TRACES_SAMPLER", "")

	sampler := productionSampler("production")
	if sampler == nil {
		t.Fatal("expected production sampler")
	}
	desc := sampler.Description()
	if !strings.Contains(desc, "ParentBased") || !strings.Contains(desc, "0.1") {
		t.Fatalf("description = %s, want parent-based ratio 0.1", desc)
	}
	if productionSampler("development") != nil {
		t.Fatal("non-production should leave sampling to the SDK")
	}

	t.Setenv("OTEL_TRACES_SAMPLER", "always_on")
	if productionSampler("production") != nil {
		t.Fatal("OTEL_TRACES_SAMPLER should leave sampling to the SDK")
	}
}

func TestTracerResourceCarriesServiceAndEnvironment(t *testing.T) {
	res, err := tracerResource(TraceOptions{ServiceName: "ragdesk-api", AppEnv: "production"})
	if err != nil {
		t.Fatal(err)
	}
	set := res.Set()
	name, ok := set.Value("service.name")
	if !ok || name.AsString() != "ragdesk-api" {
		t.Fatalf("service.name = %q ok=%v", name.AsString(), ok)
	}
	env, ok := set.Value("deployment.environment.name")
	if !ok || env.AsString() != "production" {
		t.Fatalf("deployment.environment.name = %q ok=%v", env.AsString(), ok)
	}
	if _, ok := set.Value("telemetry.sdk.name"); !ok {
		t.Fatal("expected resource.Default attributes")
	}
}
