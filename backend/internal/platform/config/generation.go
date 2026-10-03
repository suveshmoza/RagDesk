package config

import (
	"fmt"
	"strings"
)

type Generation struct {
	PromptVersion            string
	AnswerabilityMinCoverage float64
	AnswerabilityMinTopScore float64
	MaxTokens                int
}

func loadGeneration() Generation {
	return Generation{
		PromptVersion:            getenv("PROMPT_VERSION", "grounded-v1"),
		AnswerabilityMinCoverage: getenvFloat("ANSWERABILITY_MIN_COVERAGE", 0.15),
		AnswerabilityMinTopScore: getenvFloat("ANSWERABILITY_MIN_TOP_SCORE", 0.25),
		MaxTokens:                getenvInt("GENERATION_MAX_TOKENS", 1024),
	}
}

func (g Generation) Validate() error {
	if strings.TrimSpace(g.PromptVersion) == "" {
		return fmt.Errorf("PROMPT_VERSION must not be empty")
	}
	if g.AnswerabilityMinCoverage < 0 || g.AnswerabilityMinCoverage > 1 {
		return fmt.Errorf("ANSWERABILITY_MIN_COVERAGE must be between 0 and 1")
	}
	if g.AnswerabilityMinTopScore < 0 || g.AnswerabilityMinTopScore > 1 {
		return fmt.Errorf("ANSWERABILITY_MIN_TOP_SCORE must be between 0 and 1")
	}
	if g.MaxTokens <= 0 {
		return fmt.Errorf("GENERATION_MAX_TOKENS must be positive")
	}
	return nil
}
