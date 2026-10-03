package config

import "testing"

func validObservability() Observability {
	return Observability{
		MetricsAddr: ":9091",
		ServiceName: "ragdesk",
	}
}

func TestObservability_Validate(t *testing.T) {
	tests := []struct {
		name    string
		config  func(*Observability)
		wantErr bool
	}{
		{
			name:    "valid config",
			config:  func(o *Observability) {},
			wantErr: false,
		},
		{
			name: "empty metrics address",
			config: func(o *Observability) {
				o.MetricsAddr = ""
			},
			wantErr: true,
		},
		{
			name: "whitespace metrics address",
			config: func(o *Observability) {
				o.MetricsAddr = "   "
			},
			wantErr: true,
		},
		{
			name: "empty service name",
			config: func(o *Observability) {
				o.ServiceName = ""
			},
			wantErr: true,
		},
		{
			name: "whitespace service name",
			config: func(o *Observability) {
				o.ServiceName = "   "
			},
			wantErr: true,
		},
		{
			name: "endpoint can be empty",
			config: func(o *Observability) {
				o.Endpoint = ""
			},
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg := validObservability()
			tt.config(&cfg)
			err := cfg.Validate()

			if (err != nil) != tt.wantErr {
				t.Fatalf("Validate() error = %v, wantErr = %v", err, tt.wantErr)
			}
		})
	}
}

func TestLoadObservability_Defaults(t *testing.T) {
	t.Setenv("METRICS_ADDR", "")
	t.Setenv("OTEL_SERVICE_NAME", "")
	t.Setenv("OTEL_EXPORTER_OTLP_ENDPOINT", "")

	got := loadObservability()

	if got.MetricsAddr != ":9091" {
		t.Errorf("MetricsAddr = %q, want %q", got.MetricsAddr, ":9091")
	}

	if got.ServiceName != "ragdesk" {
		t.Errorf("ServiceName = %q, want %q", got.ServiceName, "ragdesk")
	}

	if got.Endpoint != "" {
		t.Errorf("Endpoint = %q, want empty", got.Endpoint)
	}
}

func TestLoadObservability_FromEnvironment(t *testing.T) {
	t.Setenv("METRICS_ADDR", ":8080")
	t.Setenv("OTEL_SERVICE_NAME", "ragdesk-api")
	t.Setenv("OTEL_EXPORTER_OTLP_ENDPOINT", "http://localhost:4318")

	got := loadObservability()

	want := Observability{
		MetricsAddr: ":8080",
		ServiceName: "ragdesk-api",
		Endpoint:    "http://localhost:4318",
	}

	if got != want {
		t.Fatalf("loadObservability() = %+v, want %+v", got, want)
	}
}
