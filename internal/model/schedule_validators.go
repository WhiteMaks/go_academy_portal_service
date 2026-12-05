package model

import (
	"errors"
	"strings"
	"time"
)

func ValidateGetScheduleEventsV1Query(query GetScheduleEventsV1Query) error {
	if query.From.Time.IsZero() || query.To.Time.IsZero() {
		return errors.New("from and to are required")
	}
	from := dateOnlyUTC(query.From)
	to := dateOnlyUTC(query.To)
	if from.After(to) {
		return errors.New("invalid date range")
	}
	span := int(to.Sub(from).Hours()/24) + 1
	if span > ScheduleEventsMaxSpanDays {
		return errors.New("date range too large")
	}
	if query.ActivityStatus != nil {
		status := strings.ToLower(strings.TrimSpace(*query.ActivityStatus))
		if status != "active" && status != "inactive" {
			return errors.New("invalid activity_status")
		}
	}
	return nil
}

func dateOnlyUTC(d DateOnly) time.Time {
	t := d.Time
	return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, time.UTC)
}
