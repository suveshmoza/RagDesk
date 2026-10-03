package config

import "testing"

func validProvider() Provider {
	return Provider{
		Vector: Vector{
			Name:              VectorPGVector,
			QdrantURL:         "http://localhost:6333",
			PineconeKey:       Secret("pinecone-key"),
			PineconeIndex:     "ragdesk",
			PineconeNamespace: "default",
			Dimension:         768,
		},
		Embedding: Model{
			Name:  EmbedOllama,
			Model: "nomic-embed-text",
		},
		LLM: Model{
			Name:  LLMOllama,
			Model: "llama3.2",
		},
		OllamaURL:    "http://localhost:11434",
		OpenAIURL:    "https://api.openai.com/v1",
		OpenAIKey:    Secret("openai-key"),
		AnthropicKey: Secret("anthropic-key"),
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
			name: "qdrant",
			modify: func(p *Provider) {
				p.Vector.Name = VectorQdrant
			},
			databaseURL: "",
			wantErr:     false,
		},
		{
			name: "qdrant requires url",
			modify: func(p *Provider) {
				p.Vector.Name = VectorQdrant
				p.Vector.QdrantURL = ""
			},
			databaseURL: "",
			wantErr:     true,
		},
		{
			name: "pinecone",
			modify: func(p *Provider) {
				p.Vector.Name = VectorPinecone
			},
			databaseURL: "",
			wantErr:     false,
		},
		{
			name: "pinecone requires api key",
			modify: func(p *Provider) {
				p.Vector.Name = VectorPinecone
				p.Vector.PineconeKey = Secret("")
			},
			databaseURL: "",
			wantErr:     true,
		},
		{
			name: "pinecone requires index",
			modify: func(p *Provider) {
				p.Vector.Name = VectorPinecone
				p.Vector.PineconeIndex = ""
			},
			databaseURL: "",
			wantErr:     true,
		},
		{
			name: "pinecone requires namespace",
			modify: func(p *Provider) {
				p.Vector.Name = VectorPinecone
				p.Vector.PineconeNamespace = ""
			},
			databaseURL: "",
			wantErr:     true,
		},
		{
			name: "pinecone requires positive dimension",
			modify: func(p *Provider) {
				p.Vector.Name = VectorPinecone
				p.Vector.Dimension = 0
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
		{
			name:    "ollama",
			modify:  func(p *Provider) {},
			wantErr: false,
		},
		{
			name: "ollama requires url",
			modify: func(p *Provider) {
				p.OllamaURL = ""
			},
			wantErr: true,
		},
		{
			name: "ollama requires model",
			modify: func(p *Provider) {
				p.Embedding.Model = ""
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
			name: "openai requires url",
			modify: func(p *Provider) {
				p.Embedding.Name = EmbedOpenAI
				p.OpenAIURL = ""
			},
			wantErr: true,
		},
		{
			name: "openai requires api key",
			modify: func(p *Provider) {
				p.Embedding.Name = EmbedOpenAI
				p.OpenAIKey = Secret("")
			},
			wantErr: true,
		},
		{
			name: "openai requires model",
			modify: func(p *Provider) {
				p.Embedding.Name = EmbedOpenAI
				p.Embedding.Model = ""
			},
			wantErr: true,
		},
		{
			name: "unknown embedding provider",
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
		{
			name:    "ollama",
			modify:  func(p *Provider) {},
			wantErr: false,
		},
		{
			name: "ollama requires url",
			modify: func(p *Provider) {
				p.OllamaURL = ""
			},
			wantErr: true,
		},
		{
			name: "ollama requires model",
			modify: func(p *Provider) {
				p.LLM.Model = ""
			},
			wantErr: true,
		},
		{
			name: "openai",
			modify: func(p *Provider) {
				p.LLM.Name = LLMOpenAI
			},
			wantErr: false,
		},
		{
			name: "openai requires url",
			modify: func(p *Provider) {
				p.LLM.Name = LLMOpenAI
				p.OpenAIURL = ""
			},
			wantErr: true,
		},
		{
			name: "openai requires api key",
			modify: func(p *Provider) {
				p.LLM.Name = LLMOpenAI
				p.OpenAIKey = Secret("")
			},
			wantErr: true,
		},
		{
			name: "openai requires model",
			modify: func(p *Provider) {
				p.LLM.Name = LLMOpenAI
				p.LLM.Model = ""
			},
			wantErr: true,
		},
		{
			name: "anthropic",
			modify: func(p *Provider) {
				p.LLM.Name = LLMAnthropic
			},
			wantErr: false,
		},
		{
			name: "anthropic requires api key",
			modify: func(p *Provider) {
				p.LLM.Name = LLMAnthropic
				p.AnthropicKey = Secret("")
			},
			wantErr: true,
		},
		{
			name: "anthropic requires model",
			modify: func(p *Provider) {
				p.LLM.Name = LLMAnthropic
				p.LLM.Model = ""
			},
			wantErr: true,
		},
		{
			name: "unknown llm provider",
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

func TestLoadProvider_Defaults(t *testing.T) {
	t.Setenv("VECTOR_PROVIDER", "")
	t.Setenv("QDRANT_URL", "")
	t.Setenv("PINECONE_API_KEY", "")
	t.Setenv("PINECONE_INDEX", "")
	t.Setenv("PINECONE_NAMESPACE", "")
	t.Setenv("EMBEDDING_DIMENSION", "")
	t.Setenv("EMBEDDING_PROVIDER", "")
	t.Setenv("EMBEDDING_MODEL", "")
	t.Setenv("LLM_PROVIDER", "")
	t.Setenv("LLM_MODEL", "")
	t.Setenv("OLLAMA_BASE_URL", "")
	t.Setenv("OPENAI_BASE_URL", "")
	t.Setenv("OPENAI_API_KEY", "")
	t.Setenv("ANTHROPIC_API_KEY", "")

	got := loadProvider()

	if got.Vector.Name != VectorPGVector {
		t.Errorf("Vector.Name = %q, want %q", got.Vector.Name, VectorPGVector)
	}

	if got.Vector.QdrantURL != "http://localhost:6333" {
		t.Errorf("Vector.QdrantURL = %q, want default", got.Vector.QdrantURL)
	}

	if got.Vector.PineconeNamespace != "default" {
		t.Errorf("PineconeNamespace = %q, want %q", got.Vector.PineconeNamespace, "default")
	}

	if got.Embedding.Name != EmbedOllama {
		t.Errorf("Embedding.Name = %q, want %q", got.Embedding.Name, EmbedOllama)
	}

	if got.Embedding.Model != "nomic-embed-text" {
		t.Errorf("Embedding.Model = %q, want %q", got.Embedding.Model, "nomic-embed-text")
	}

	if got.LLM.Name != LLMOllama {
		t.Errorf("LLM.Name = %q, want %q", got.LLM.Name, LLMOllama)
	}

	if got.LLM.Model != "llama3.2" {
		t.Errorf("LLM.Model = %q, want %q", got.LLM.Model, "llama3.2")
	}

	if got.OllamaURL != "http://localhost:11434" {
		t.Errorf("OllamaURL = %q, want default", got.OllamaURL)
	}

	if got.OpenAIURL != "https://api.openai.com/v1" {
		t.Errorf("OpenAIURL = %q, want default", got.OpenAIURL)
	}
}

func TestLoadProvider_FromEnvironment(t *testing.T) {
	t.Setenv("VECTOR_PROVIDER", "PINECONE")
	t.Setenv("PINECONE_API_KEY", "pinecone-key")
	t.Setenv("PINECONE_INDEX", "ragdesk")
	t.Setenv("PINECONE_NAMESPACE", "production")
	t.Setenv("EMBEDDING_DIMENSION", "1536")

	t.Setenv("EMBEDDING_PROVIDER", "OPENAI")
	t.Setenv("EMBEDDING_MODEL", "text-embedding-3-small")

	t.Setenv("LLM_PROVIDER", "ANTHROPIC")
	t.Setenv("LLM_MODEL", "claude-sonnet")
	t.Setenv("ANTHROPIC_API_KEY", "anthropic-key")

	t.Setenv("OPENAI_API_KEY", "openai-key")
	t.Setenv("OLLAMA_BASE_URL", "http://ollama:11434")
	t.Setenv("OPENAI_BASE_URL", "https://api.openai.com/v1")

	got := loadProvider()

	if got.Vector.Name != VectorPinecone {
		t.Errorf("Vector.Name = %q, want %q", got.Vector.Name, VectorPinecone)
	}

	if got.Vector.PineconeKey.Value() != "pinecone-key" {
		t.Errorf("PineconeKey = %q, want %q", got.Vector.PineconeKey.Value(), "pinecone-key")
	}

	if got.Vector.PineconeIndex != "ragdesk" {
		t.Errorf("PineconeIndex = %q, want %q", got.Vector.PineconeIndex, "ragdesk")
	}

	if got.Vector.Dimension != 1536 {
		t.Errorf("Dimension = %d, want 1536", got.Vector.Dimension)
	}

	if got.Embedding.Name != EmbedOpenAI {
		t.Errorf("Embedding.Name = %q, want %q", got.Embedding.Name, EmbedOpenAI)
	}

	if got.Embedding.Model != "text-embedding-3-small" {
		t.Errorf("Embedding.Model = %q, want %q", got.Embedding.Model, "text-embedding-3-small")
	}

	if got.LLM.Name != LLMAnthropic {
		t.Errorf("LLM.Name = %q, want %q", got.LLM.Name, LLMAnthropic)
	}

	if got.LLM.Model != "claude-sonnet" {
		t.Errorf("LLM.Model = %q, want %q", got.LLM.Model, "claude-sonnet")
	}
}
