package config

import "testing"

func TestSecret_String(t *testing.T) {
	tests := []struct {
		name   string
		secret Secret
		want   string
	}{
		{
			name:   "non-empty secret",
			secret: Secret("my-secret"),
			want:   "[redacted]",
		},
		{
			name:   "empty secret",
			secret: Secret(""),
			want:   "[redacted]",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.secret.String(); got != tt.want {
				t.Errorf("Secret.String() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestSecret_Value(t *testing.T) {
	tests := []struct {
		name   string
		secret Secret
		want   string
	}{
		{
			name:   "non-empty secret",
			secret: Secret("my-secret"),
			want:   "my-secret",
		},
		{
			name:   "empty secret",
			secret: Secret(""),
			want:   "",
		},
		{
			name:   "preserves whitespace",
			secret: Secret("  my-secret  "),
			want:   "  my-secret  ",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.secret.Value(); got != tt.want {
				t.Errorf("Secret.Value() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestSecret_Set(t *testing.T) {
	tests := []struct {
		name   string
		secret Secret
		want   bool
	}{
		{
			name:   "non-empty secret",
			secret: Secret("my-secret"),
			want:   true,
		},
		{
			name:   "empty secret",
			secret: Secret(""),
			want:   false,
		},
		{
			name:   "whitespace only",
			secret: Secret("   "),
			want:   false,
		},
		{
			name:   "tabs and newlines only",
			secret: Secret("\t\n"),
			want:   false,
		},
		{
			name:   "leading and trailing whitespace",
			secret: Secret("  my-secret  "),
			want:   true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.secret.Set(); got != tt.want {
				t.Errorf("Secret.Set() = %v, want %v", got, tt.want)
			}
		})
	}
}
