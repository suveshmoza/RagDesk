package providers

// ResultLabel maps an error to a bounded label. Nil is "ok".
func ResultLabel(err error) string {
	if err == nil {
		return "ok"
	}
	switch KindOf(err) {
	case KindTimeout:
		return "timeout"
	case KindCancelled, KindCanceled:
		return "cancelled"
	case KindRateLimit:
		return "rate_limit"
	case KindAuth:
		return "auth"
	case KindInvalidRequest:
		return "invalid_request"
	case KindUnavailable:
		return "unavailable"
	case KindNotFound:
		return "not_found"
	default:
		return "error"
	}
}
