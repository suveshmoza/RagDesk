package config

import "fmt"

type Dashboard struct {
	MinSample              int
	MaxRangeDays           int
	LowAnswerability       float64
	CostPromptUSDPer1M     float64
	CostCompletionUSDPer1M float64
}

func loadDashboard() Dashboard {
	return Dashboard{
		MinSample:              getenvInt("DASHBOARD_MIN_SAMPLE", 10),
		MaxRangeDays:           getenvInt("DASHBOARD_MAX_RANGE_DAYS", 90),
		LowAnswerability:       getenvFloat("DASHBOARD_LOW_ANSWERABILITY", 0.35),
		CostPromptUSDPer1M:     getenvFloat("DASHBOARD_COST_PROMPT_USD_PER_1M", 0),
		CostCompletionUSDPer1M: getenvFloat("DASHBOARD_COST_COMPLETION_USD_PER_1M", 0),
	}
}

func (d Dashboard) Validate() error {
	if d.MinSample < 1 {
		return fmt.Errorf("DASHBOARD_MIN_SAMPLE must be >= 1")
	}
	if d.MaxRangeDays < 1 || d.MaxRangeDays > 366 {
		return fmt.Errorf("DASHBOARD_MAX_RANGE_DAYS must be between 1 and 366")
	}
	if d.LowAnswerability < 0 || d.LowAnswerability > 1 {
		return fmt.Errorf("DASHBOARD_LOW_ANSWERABILITY must be between 0 and 1")
	}
	if d.CostPromptUSDPer1M < 0 || d.CostCompletionUSDPer1M < 0 {
		return fmt.Errorf("dashboard cost rates must be >= 0")
	}
	return nil
}
