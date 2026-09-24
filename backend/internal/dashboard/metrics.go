package dashboard

// RateWithMinSample returns numerator/denominator and a rate only when the
// denominator meets minSample. Below that threshold rate is nil so UIs do not
// imply unsupported certainty from tiny samples.
func RateWithMinSample(numerator, denominator, minSample int64) (rate *float64, sufficient bool) {
	if minSample < 1 {
		minSample = 1
	}
	if denominator < minSample {
		return nil, false
	}
	if denominator == 0 {
		return nil, false
	}
	v := float64(numerator) / float64(denominator)
	return &v, true
}

// EstimateCostUSD multiplies token totals by USD-per-1M rates.
// Local/ollama profiles typically leave rates at 0.
func EstimateCostUSD(promptTokens, completionTokens int64, promptUSDPer1M, completionUSDPer1M float64) float64 {
	if promptTokens < 0 {
		promptTokens = 0
	}
	if completionTokens < 0 {
		completionTokens = 0
	}
	return (float64(promptTokens)/1_000_000)*promptUSDPer1M +
		(float64(completionTokens)/1_000_000)*completionUSDPer1M
}
