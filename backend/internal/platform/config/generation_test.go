package config

import "testing"

func validGeneration() Generation {
	return Generation{
		PromptVersion:            "grounded-v1",
		AnswerabilityMinCoverage: 0.15,
		AnswerabilityMinTopScore: 0.25,
		MaxTokens:                1024,
	}
}

func TestGeneration_Validate(t *testing.T) {
	tests := []struct {
		name    string
		modify  func(*Generation)
		wantErr bool
	}{
		{
			name:    "valid config",
			modify:  func(g *Generation) {},
			wantErr: false,
		},
		{
			name: "empty prompt version",
			modify: func(g *Generation) {
				g.PromptVersion = ""
			},
			wantErr: true,
		},
		{
			name: "whitespace prompt version",
			modify: func(g *Generation) {
				g.PromptVersion = "   "
			},
			wantErr: true,
		},
		{
			name: "zero coverage is valid",
			modify: func(g *Generation) {
				g.AnswerabilityMinCoverage = 0
			},
			wantErr: false,
		},
		{
			name: "one coverage is valid",
			modify: func(g *Generation) {
				g.AnswerabilityMinCoverage = 1
			},
			wantErr: false,
		},
		{
			name: "negative coverage",
			modify: func(g *Generation) {
				g.AnswerabilityMinCoverage = -0.1
			},
			wantErr: true,
		},
		{
			name: "coverage above one",
			modify: func(g *Generation) {
				g.AnswerabilityMinCoverage = 1.1
			},
			wantErr: true,
		},
		{
			name: "zero top score is valid",
			modify: func(g *Generation) {
				g.AnswerabilityMinTopScore = 0
			},
			wantErr: false,
		},
		{
			name: "one top score is valid",
			modify: func(g *Generation) {
				g.AnswerabilityMinTopScore = 1
			},
			wantErr: false,
		},
		{
			name: "negative top score",
			modify: func(g *Generation) {
				g.AnswerabilityMinTopScore = -0.1
			},
			wantErr: true,
		},
		{
			name: "top score above one",
			modify: func(g *Generation) {
				g.AnswerabilityMinTopScore = 1.1
			},
			wantErr: true,
		},
		{
			name: "zero max tokens",
			modify: func(g *Generation) {
				g.MaxTokens = 0
			},
			wantErr: true,
		},
		{
			name: "negative max tokens",
			modify: func(g *Generation) {
				g.MaxTokens = -1
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg := validGeneration()

			tt.modify(&cfg)

			err := cfg.Validate()

			if (err != nil) != tt.wantErr {
				t.Fatalf("Validate() error = %v, wantErr = %v", err, tt.wantErr)
			}
		})
	}
}

func TestLoadGeneration_Defaults(t *testing.T) {
	t.Setenv("PROMPT_VERSION", "")
	t.Setenv("ANSWERABILITY_MIN_COVERAGE", "")
	t.Setenv("ANSWERABILITY_MIN_TOP_SCORE", "")
	t.Setenv("GENERATION_MAX_TOKENS", "")

	got := loadGeneration()

	want := Generation{
		PromptVersion:            "grounded-v1",
		AnswerabilityMinCoverage: 0.15,
		AnswerabilityMinTopScore: 0.25,
		MaxTokens:                1024,
	}

	if got != want {
		t.Fatalf("loadGeneration() = %+v, want %+v", got, want)
	}
}

func TestLoadGeneration_FromEnvironment(t *testing.T) {
	t.Setenv("PROMPT_VERSION", "grounded-v2")
	t.Setenv("ANSWERABILITY_MIN_COVERAGE", "0.3")
	t.Setenv("ANSWERABILITY_MIN_TOP_SCORE", "0.5")
	t.Setenv("GENERATION_MAX_TOKENS", "2048")

	got := loadGeneration()

	want := Generation{
		PromptVersion:            "grounded-v2",
		AnswerabilityMinCoverage: 0.3,
		AnswerabilityMinTopScore: 0.5,
		MaxTokens:                2048,
	}

	if got != want {
		t.Fatalf("loadGeneration() = %+v, want %+v", got, want)
	}
}
