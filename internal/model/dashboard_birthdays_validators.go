package model

import (
	"errors"
	"time"

	"github.com/WhiteMaks/go_academy_portal_service/util"
)

var ErrDashboardBirthdaysQuery = errors.New("invalid dashboard birthdays query")

func PrepareGetDashboardBirthdaysV1Params(query GetDashboardBirthdaysV1Query) (GetDashboardBirthdaysV1Params, error) {
	windowDays := DashboardBirthdaysWindowDaysDefault
	if query.WindowDays != nil {
		windowDays = *query.WindowDays
		if windowDays < DashboardBirthdaysWindowDaysMin || windowDays > DashboardBirthdaysWindowDaysMax {
			return GetDashboardBirthdaysV1Params{}, ErrDashboardBirthdaysQuery
		}
	}

	anchor := query.AnchorDate
	if anchor.Time.IsZero() {
		now := time.Now().In(util.ClubLocation())
		anchor = DateOnly{Time: time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC)}
	}

	maxAnchor := time.Now().In(util.ClubLocation())
	maxAnchor = time.Date(maxAnchor.Year(), maxAnchor.Month(), maxAnchor.Day(), 0, 0, 0, 0, time.UTC).
		AddDate(0, 0, DashboardBirthdaysAnchorMaxDaysAhead)
	anchorDay := time.Date(anchor.Time.Year(), anchor.Time.Month(), anchor.Time.Day(), 0, 0, 0, 0, time.UTC)
	if anchorDay.After(maxAnchor) {
		return GetDashboardBirthdaysV1Params{}, ErrDashboardBirthdaysQuery
	}

	return GetDashboardBirthdaysV1Params{
		AnchorDate: anchor,
		WindowDays: windowDays,
	}, nil
}

func ValidateGetDashboardBirthdaysV1Query(query GetDashboardBirthdaysV1Query) error {
	_, err := PrepareGetDashboardBirthdaysV1Params(query)
	return err
}
