package dashboard

import (
	"fmt"
	"strings"
	"time"
)

const (
	DefaultRangeDays = 7
	MaxRangeDays     = 90
	DefaultMinSample = 10
)

// Range is a half-open [From, To) window in UTC instants, labeled with the
// operator-facing IANA timezone used to interpret date-only inputs and buckets.
type Range struct {
	From time.Time
	To   time.Time
	TZ   *time.Location
}

// ParseRange reads from/to/tz query values.
// Empty from/to defaults to the last DefaultRangeDays ending at "now" in tz.
// Date-only values (YYYY-MM-DD) are interpreted as local midnights in tz.
// RFC3339 timestamps are accepted as-is (converted to UTC for storage bounds).
func ParseRange(fromRaw, toRaw, tzRaw string, now time.Time, maxDays int) (Range, error) {
	if maxDays < 1 {
		maxDays = MaxRangeDays
	}
	tzName := strings.TrimSpace(tzRaw)
	if tzName == "" {
		tzName = "UTC"
	}
	loc, err := time.LoadLocation(tzName)
	if err != nil {
		return Range{}, fmt.Errorf("invalid timezone")
	}

	now = now.In(loc)
	var from, to time.Time

	switch {
	case strings.TrimSpace(fromRaw) == "" && strings.TrimSpace(toRaw) == "":
		to = now
		from = to.AddDate(0, 0, -DefaultRangeDays)
	default:
		from, err = parseBound(strings.TrimSpace(fromRaw), loc, false)
		if err != nil {
			return Range{}, fmt.Errorf("invalid from")
		}
		if strings.TrimSpace(toRaw) == "" {
			to = now
		} else {
			to, err = parseBound(strings.TrimSpace(toRaw), loc, true)
			if err != nil {
				return Range{}, fmt.Errorf("invalid to")
			}
		}
	}

	if !to.After(from) {
		return Range{}, fmt.Errorf("to must be after from")
	}
	if to.Sub(from) > time.Duration(maxDays)*24*time.Hour {
		return Range{}, fmt.Errorf("range exceeds maximum of %d days", maxDays)
	}

	return Range{From: from.UTC(), To: to.UTC(), TZ: loc}, nil
}

func parseBound(raw string, loc *time.Location, endOfDayExclusive bool) (time.Time, error) {
	if raw == "" {
		return time.Time{}, fmt.Errorf("empty")
	}
	if t, err := time.Parse(time.RFC3339, raw); err == nil {
		return t.UTC(), nil
	}
	if t, err := time.ParseInLocation("2006-01-02", raw, loc); err == nil {
		if endOfDayExclusive {
			return t.AddDate(0, 0, 1), nil
		}
		return t, nil
	}
	return time.Time{}, fmt.Errorf("unrecognized")
}
