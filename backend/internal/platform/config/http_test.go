package config

import (
	"reflect"
	"testing"
)

func validHTTP() HTTP {
	return HTTP{
		Addr:           ":8080",
		MaxUploadBytes: 2 * 1024 * 1024,
	}
}

func TestHTTP_Validate(t *testing.T) {
	tests := []struct {
		name    string
		config  func(*HTTP)
		wantErr bool
	}{
		{
			name: "valid config",
			config: func(h *HTTP) {
			},
			wantErr: false,
		},
		{
			name: "empty address",
			config: func(h *HTTP) {
				h.Addr = ""
			},
			wantErr: true,
		},
		{
			name: "whitespace address",
			config: func(h *HTTP) {
				h.Addr = "   "
			},
			wantErr: true,
		},
		{
			name: "zero max upload bytes",
			config: func(h *HTTP) {
				h.MaxUploadBytes = 0
			},
			wantErr: true,
		},
		{
			name: "negative max upload bytes",
			config: func(h *HTTP) {
				h.MaxUploadBytes = -1
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg := validHTTP()
			tt.config(&cfg)
			err := cfg.Validate()

			if (err != nil) != tt.wantErr {
				t.Fatalf("Validate() error = %v, wantErr = %v", err, tt.wantErr)
			}
		})
	}
}

func TestLoadHTTP_Defaults(t *testing.T) {
	t.Setenv("HTTP_ADDR", "")
	t.Setenv("MAX_UPLOAD_BYTES", "")

	t.Setenv("TRUSTED_PROXIES", "")
	got := loadHTTP()

	want := HTTP{
		Addr:           ":8080",
		MaxUploadBytes: 2 * 1024 * 1024,
	}

	if !reflect.DeepEqual(got, want) {
		t.Fatalf("loadHTTP() = %+v, want %+v", got, want)
	}
}

func TestLoadHTTP_FromEnvironment(t *testing.T) {
	t.Setenv("HTTP_ADDR", ":9090")
	t.Setenv("MAX_UPLOAD_BYTES", "5242880")
	t.Setenv("TRUSTED_PROXIES", "10.0.0.0/8, 192.168.0.0/16")

	got := loadHTTP()

	want := HTTP{
		Addr:           ":9090",
		MaxUploadBytes: 5 * 1024 * 1024,
		TrustedProxies: []string{"10.0.0.0/8", "192.168.0.0/16"},
	}

	if !reflect.DeepEqual(got, want) {
		t.Fatalf("loadHTTP() = %+v, want %+v", got, want)
	}
}
