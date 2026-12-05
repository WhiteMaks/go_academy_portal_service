package model

import (
	"encoding/json"
	"fmt"
	"strings"
	"time"
)

// TimeOnly is clock time (HH:MM:SS) in JSON for schedule rules.
type TimeOnly struct {
	time.Time
}

func (t TimeOnly) MarshalJSON() ([]byte, error) {
	if t.Time.IsZero() {
		return []byte("null"), nil
	}
	return json.Marshal(t.Time.Format("15:04:05"))
}

func (t *TimeOnly) UnmarshalJSON(data []byte) error {
	if string(data) == "null" {
		t.Time = time.Time{}
		return nil
	}
	var raw string
	if err := json.Unmarshal(data, &raw); err != nil {
		return err
	}
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return fmt.Errorf("time is required")
	}
	layouts := []string{"15:04:05", "15:04"}
	var parsed time.Time
	var err error
	for _, layout := range layouts {
		parsed, err = time.Parse(layout, raw)
		if err == nil {
			t.Time = time.Date(0, 1, 1, parsed.Hour(), parsed.Minute(), parsed.Second(), 0, time.UTC)
			return nil
		}
	}
	return fmt.Errorf("invalid time format")
}

// scheduleTimePgAnchor avoids year-0000 timestamps when lib/pq binds to PostgreSQL TIME.
var scheduleTimePgAnchor = time.Date(2000, 1, 1, 0, 0, 0, 0, time.UTC)

func TimeOnlyToPgTime(t TimeOnly) time.Time {
	if t.Time.IsZero() {
		return time.Time{}
	}
	return time.Date(
		scheduleTimePgAnchor.Year(),
		scheduleTimePgAnchor.Month(),
		scheduleTimePgAnchor.Day(),
		t.Time.Hour(),
		t.Time.Minute(),
		t.Time.Second(),
		0,
		time.UTC,
	)
}

func PgTimeToTimeOnly(t time.Time) TimeOnly {
	return TimeOnly{Time: time.Date(0, 1, 1, t.Hour(), t.Minute(), t.Second(), 0, time.UTC)}
}
