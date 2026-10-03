package config

import "testing"

func TestDatabase_Validate(t *testing.T) {
	tests := []struct {
		name    string
		config  Database
		wantErr bool
	}{
		{
			name: "valid database url",
			config: Database{
				URL: "postgres://localhost:5432/ragdesk",
			},
			wantErr: false,
		},
		{
			name: "empty database url",
			config: Database{
				URL: "",
			},
			wantErr: true,
		},
		{
			name: "whitespace database url",
			config: Database{
				URL: "   ",
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.config.Validate()

			if (err != nil) != tt.wantErr {
				t.Fatalf("Validate() error = %v, wantErr = %v", err, tt.wantErr)
			}
		})
	}
}

func TestLoadDatabase(t *testing.T) {
	t.Setenv("DATABASE_URL", "postgres://localhost:5432/ragdesk")

	got := loadDatabase()

	want := Database{
		URL: "postgres://localhost:5432/ragdesk",
	}

	if got != want {
		t.Fatalf("loadDatabase() = %+v, want %+v", got, want)
	}
}

func TestLoadDatabase_Empty(t *testing.T) {
	t.Setenv("DATABASE_URL", "")

	got := loadDatabase()

	if got.URL != "" {
		t.Fatalf("loadDatabase().URL = %q, want empty", got.URL)
	}
}
