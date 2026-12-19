package model

import "errors"

var (
	errInvalidDateRange  = errors.New("invalid date range")
	errDateRangeTooLarge = errors.New("date range too large")
)

func ValidateGetGroupTrainingSessionsV1Query(query GetGroupTrainingSessionsV1Query) error {
	if query.From.Time.IsZero() || query.To.Time.IsZero() {
		return errors.New("from and to are required")
	}
	from := dateOnlyUTC(query.From)
	to := dateOnlyUTC(query.To)
	if from.After(to) {
		return errInvalidDateRange
	}
	spanDays := int(to.Sub(from).Hours()/24) + 1
	if spanDays > GroupTrainingSessionsMaxSpanDays {
		return errDateRangeTooLarge
	}
	return nil
}
