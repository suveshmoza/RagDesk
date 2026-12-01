package config

import "testing"

func validProvider() Provider {
	return Provider{
		Vector: Vector{
			Name:      VectorPGVector,
			Dimension: 768,
		},
		Embedding: Model{
			Name:  EmbedOllama,
			Model: "nomic-embed-text",
		},
		LLM: Model{
			Name:  LLMOllama,
			Model: "llama3.2",
		},
		OllamaURL: "http://localhost:11434",
		OpenAIURL: "https://api.openai.com/v1",
		OpenAIKey: Secret("openai-key"),
	}
}

func TestProvider_Validate_Vector(t *testing.T) {
	tests := []struct {
		name        string
		modify      func(*Provider)
		databaseURL string
		wantErr     bool
	}{
		{
			name:        "pgvector",
			modify:      func(p *Provider) {},
			databaseURL: "postgres://localhost/ragdesk",
			wantErr:     false,
		},
		{
			name: "pgvector requires database url",
			modify: func(p *Provider) {
				p.Vector.Name = VectorPGVector
			},
			databaseURL: "",
			wantErr:     true,
		},
		{
			name: "pgvector allows zero dimension",
			modify: func(p *Provider) {
				p.Vector.Dimension = 0
			},
			databaseURL: "postgres://localhost/ragdesk",
			wantErr:     false,
		},
		{
			name: "pgvector rejects non-768 dimension",
			modify: func(p *Provider) {
				p.Vector.Dimension = 1536
			},
			databaseURL: "postgres://localhost/ragdesk",
			wantErr:     true,
		},
		{
			name: "rejects deferred pinecone",
			modify: func(p *Provider) {
				p.Vector.Name = "pinecone"
			},
			databaseURL: "",
			wantErr:     true,
		},
		{
			name: "rejects deferred qdrant",
			modify: func(p *Provider) {
				p.Vector.Name = "qdrant"
			},
			databaseURL: "",
			wantErr:     true,
		},
		{
			name: "unknown vector provider",
			modify: func(p *Provider) {
				p.Vector.Name = "unknown"
			},
			databaseURL: "",
			wantErr:     true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg := validProvider()
			tt.modify(&cfg)
			err := cfg.Validate(tt.databaseURL)
			if (err != nil) != tt.wantErr {
				t.Fatalf("Validate() error = %v, wantErr = %v", err, tt.wantErr)
			}
		})
	}
}

func TestProvider_Validate_Embedding(t *testing.T) {
	tests := []struct {
		name    string
		modify  func(*Provider)
		wantErr bool
	}{
		{name: "ollama", modify: func(p *Provider) {}, wantErr: false},
		{
			name: "ollama requires url",
			modify: func(p *Provider) {
				p.OllamaURL = ""
			},
			wantErr: true,
		},
		{
			name: "openai",
			modify: func(p *Provider) {
				p.Embedding.Name = EmbedOpenAI
			},
			wantErr: false,
		},
		{
			name: "openai requires key",
			modify: func(p *Provider) {
				p.Embedding.Name = EmbedOpenAI
				p.OpenAIKey = Secret("")
			},
			wantErr: true,
		},
		{
			name: "unknown embedding",
			modify: func(p *Provider) {
				p.Embedding.Name = "unknown"
			},
			wantErr: true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg := validProvider()
			tt.modify(&cfg)
			err := cfg.Validate("postgres://localhost/ragdesk")
			if (err != nil) != tt.wantErr {
				t.Fatalf("Validate() error = %v, wantErr = %v", err, tt.wantErr)
			}
		})
	}
}

func TestProvider_Validate_LLM(t *testing.T) {
	tests := []struct {
		name    string
		modify  func(*Provider)
		wantErr bool
	}{
		{name: "ollama", modify: func(p *Provider) {}, wantErr: false},
		{
			name: "openai",
			modify: func(p *Provider) {
				p.LLM.Name = LLMOpenAI
			},
			wantErr: false,
		},
		{
			name: "rejects deferred anthropic",
			modify: func(p *Provider) {
				p.LLM.Name = "anthropic"
			},
			wantErr: true,
		},
		{
			name: "unknown llm",
			modify: func(p *Provider) {
				p.LLM.Name = "unknown"
			},
			wantErr: true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg := validProvider()
			tt.modify(&cfg)
			err := cfg.Validate("postgres://localhost/ragdesk")
			if (err != nil) != tt.wantErr {
				t.Fatalf("Validate() error = %v, wantErr = %v", err, tt.wantErr)
			}
		})
	}
}
