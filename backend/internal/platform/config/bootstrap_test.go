package config

import "testing"

func validBootstrap() Bootstrap {
	return Bootstrap{
		DatabaseURL:   "postgres://localhost:5432/ragdesk",
		Session:       Secret("1234567890123456"),
		Token:         Secret("1234567890123456"),
		OrgSlug:       "ragdesk",
		OrgName:       "RagDesk",
		AdminEmail:    "admin@example.com",
		AdminPassword: Secret("password12345"),
	}
}

func TestBootstrap_Validate(t *testing.T) {
	tests := []struct {
		name    string
		modify  func(*Bootstrap)
		wantErr bool
	}{
		{
			name:    "valid config",
			modify:  func(b *Bootstrap) {},
			wantErr: false,
		},
		{
			name: "empty database url",
			modify: func(b *Bootstrap) {
				b.DatabaseURL = ""
			},
			wantErr: true,
		},
		{
			name: "whitespace database url",
			modify: func(b *Bootstrap) {
				b.DatabaseURL = "   "
			},
			wantErr: true,
		},
		{
			name: "empty session secret",
			modify: func(b *Bootstrap) {
				b.Session = Secret("")
			},
			wantErr: true,
		},
		{
			name: "session secret too short",
			modify: func(b *Bootstrap) {
				b.Session = Secret("123456789012345")
			},
			wantErr: true,
		},
		{
			name: "session secret at minimum length",
			modify: func(b *Bootstrap) {
				b.Session = Secret("1234567890123456")
			},
			wantErr: false,
		},
		{
			name: "empty bootstrap token",
			modify: func(b *Bootstrap) {
				b.Token = Secret("")
			},
			wantErr: true,
		},
		{
			name: "bootstrap token too short",
			modify: func(b *Bootstrap) {
				b.Token = Secret("123456789012345")
			},
			wantErr: true,
		},
		{
			name: "bootstrap token at minimum length",
			modify: func(b *Bootstrap) {
				b.Token = Secret("1234567890123456")
			},
			wantErr: false,
		},
		{
			name: "empty org slug",
			modify: func(b *Bootstrap) {
				b.OrgSlug = ""
			},
			wantErr: true,
		},
		{
			name: "whitespace org slug",
			modify: func(b *Bootstrap) {
				b.OrgSlug = "   "
			},
			wantErr: true,
		},
		{
			name: "org slug with uppercase letters",
			modify: func(b *Bootstrap) {
				b.OrgSlug = "RagDesk"
			},
			wantErr: true,
		},
		{
			name: "org slug with spaces",
			modify: func(b *Bootstrap) {
				b.OrgSlug = "rag desk"
			},
			wantErr: true,
		},
		{
			name: "org slug with leading hyphen",
			modify: func(b *Bootstrap) {
				b.OrgSlug = "-ragdesk"
			},
			wantErr: true,
		},
		{
			name: "org slug with trailing hyphen",
			modify: func(b *Bootstrap) {
				b.OrgSlug = "ragdesk-"
			},
			wantErr: true,
		},
		{
			name: "org slug with consecutive hyphens",
			modify: func(b *Bootstrap) {
				b.OrgSlug = "rag--desk"
			},
			wantErr: true,
		},
		{
			name: "numeric org slug",
			modify: func(b *Bootstrap) {
				b.OrgSlug = "12345"
			},
			wantErr: false,
		},
		{
			name: "hyphenated org slug",
			modify: func(b *Bootstrap) {
				b.OrgSlug = "rag-desk"
			},
			wantErr: false,
		},
		{
			name: "empty org name",
			modify: func(b *Bootstrap) {
				b.OrgName = ""
			},
			wantErr: true,
		},
		{
			name: "whitespace org name",
			modify: func(b *Bootstrap) {
				b.OrgName = "   "
			},
			wantErr: true,
		},
		{
			name: "empty admin email",
			modify: func(b *Bootstrap) {
				b.AdminEmail = ""
			},
			wantErr: true,
		},
		{
			name: "admin email without at sign",
			modify: func(b *Bootstrap) {
				b.AdminEmail = "admin.example.com"
			},
			wantErr: true,
		},
		{
			name: "admin email with whitespace around it",
			modify: func(b *Bootstrap) {
				b.AdminEmail = "  admin@example.com  "
			},
			wantErr: false,
		},
		{
			name: "empty admin password",
			modify: func(b *Bootstrap) {
				b.AdminPassword = Secret("")
			},
			wantErr: true,
		},
		{
			name: "admin password too short",
			modify: func(b *Bootstrap) {
				b.AdminPassword = Secret("12345678901")
			},
			wantErr: true,
		},
		{
			name: "admin password too short",
			modify: func(b *Bootstrap) {
				b.AdminPassword = Secret("12345678901")
			},
			wantErr: true,
		},
		{
			name: "admin password at minimum length",
			modify: func(b *Bootstrap) {
				b.AdminPassword = Secret("123456789012")
			},
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg := validBootstrap()
			tt.modify(&cfg)

			err := cfg.Validate()

			if (err != nil) != tt.wantErr {
				t.Fatalf("Validate() error = %v, wantErr = %v", err, tt.wantErr)
			}
		})
	}
}

func TestLoadBootstrap(t *testing.T) {
	t.Setenv("DATABASE_URL", "postgres://localhost:5432/ragdesk")
	t.Setenv("SESSION_SECRET", "1234567890123456")
	t.Setenv("BOOTSTRAP_TOKEN", "1234567890123456")
	t.Setenv("BOOTSTRAP_ORG_SLUG", "ragdesk")
	t.Setenv("BOOTSTRAP_ORG_NAME", "RagDesk")
	t.Setenv("BOOTSTRAP_ADMIN_EMAIL", "admin@example.com")
	t.Setenv("BOOTSTRAP_ADMIN_PASSWORD", "password12345")

	got, err := LoadBootstrap()
	if err != nil {
		t.Fatalf("LoadBootstrap() error = %v", err)
	}

	want := validBootstrap()

	if got != want {
		t.Fatalf("LoadBootstrap() = %+v, want %+v", got, want)
	}
}

func TestLoadBootstrap_ValidationError(t *testing.T) {
	t.Setenv("DATABASE_URL", "")
	t.Setenv("SESSION_SECRET", "1234567890123456")
	t.Setenv("BOOTSTRAP_TOKEN", "1234567890123456")
	t.Setenv("BOOTSTRAP_ORG_SLUG", "ragdesk")
	t.Setenv("BOOTSTRAP_ORG_NAME", "RagDesk")
	t.Setenv("BOOTSTRAP_ADMIN_EMAIL", "admin@example.com")
	t.Setenv("BOOTSTRAP_ADMIN_PASSWORD", "password12345")

	got, err := LoadBootstrap()

	if err == nil {
		t.Fatal("LoadBootstrap() error = nil, want error")
	}

	if got != (Bootstrap{}) {
		t.Fatalf("LoadBootstrap() config = %+v, want zero value", got)
	}
}
