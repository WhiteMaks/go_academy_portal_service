package database

import (
	"context"
	"database/sql"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestGetDashboardBirthdaysV1_ExcludesInactiveAndArchived(t *testing.T) {
	ctx := context.Background()
	suffix := randomTestSuffix()
	anchor := time.Date(2026, 6, 15, 0, 0, 0, 0, time.UTC)

	active, err := testQueries.CreateAthleteV1(ctx, CreateAthleteV1Params{
		PLastName: "Active" + suffix, PFirstName: "A", PBirthDate: time.Date(2012, 6, 15, 0, 0, 0, 0, time.UTC),
		PPhone: uniqueTestAthletePhoneE164("+7950"), PPatronymic: sql.NullString{},
	})
	require.NoError(t, err)

	inactive, err := testQueries.CreateAthleteV1(ctx, CreateAthleteV1Params{
		PLastName: "Inactive" + suffix, PFirstName: "I", PBirthDate: time.Date(2012, 6, 15, 0, 0, 0, 0, time.UTC),
		PPhone: uniqueTestAthletePhoneE164("+7951"), PPatronymic: sql.NullString{},
	})
	require.NoError(t, err)
	_, err = testQueries.UpdateAthleteV1(ctx, UpdateAthleteV1Params{
		PID: inactive.ID, PLastName: inactive.LastName, PFirstName: inactive.FirstName,
		PBirthDate: inactive.BirthDate, PPhone: inactive.Phone, PActivityStatus: "inactive",
	})
	require.NoError(t, err)

	archived, err := testQueries.CreateAthleteV1(ctx, CreateAthleteV1Params{
		PLastName: "Archived" + suffix, PFirstName: "X", PBirthDate: time.Date(2012, 6, 15, 0, 0, 0, 0, time.UTC),
		PPhone: uniqueTestAthletePhoneE164("+7952"), PPatronymic: sql.NullString{},
	})
	require.NoError(t, err)
	_, err = testDatabase.ExecContext(ctx, `UPDATE root.athletes SET archived_at = now() WHERE id = $1`, archived.ID)
	require.NoError(t, err)

	rows, err := testQueries.GetDashboardBirthdaysV1(ctx, GetDashboardBirthdaysV1Params{
		PAnchorDate: anchor,
		PWindowDays: 4,
	})
	require.NoError(t, err)

	var foundActive bool
	for _, row := range rows {
		require.NotEqual(t, inactive.ID, row.ID)
		require.NotEqual(t, archived.ID, row.ID)
		if row.ID == active.ID {
			foundActive = true
		}
	}
	require.True(t, foundActive)
}

func TestGetDashboardBirthdaysV1_Feb29InNonLeapYear(t *testing.T) {
	ctx := context.Background()
	suffix := randomTestSuffix()
	anchor := time.Date(2025, 2, 28, 0, 0, 0, 0, time.UTC)

	athlete, err := testQueries.CreateAthleteV1(ctx, CreateAthleteV1Params{
		PLastName: "Leap" + suffix, PFirstName: "Kid", PBirthDate: time.Date(2012, 2, 29, 0, 0, 0, 0, time.UTC),
		PPhone: uniqueTestAthletePhoneE164("+7953"), PPatronymic: sql.NullString{},
	})
	require.NoError(t, err)

	rows, err := testQueries.GetDashboardBirthdaysV1(ctx, GetDashboardBirthdaysV1Params{
		PAnchorDate: anchor,
		PWindowDays: 4,
	})
	require.NoError(t, err)

	var found bool
	for _, row := range rows {
		if row.ID != athlete.ID {
			continue
		}
		found = true
		require.Equal(t, anchor.Format("2006-01-02"), row.OccurrenceDate.Format("2006-01-02"))
		require.Equal(t, "today", row.RelativeLabel)
	}
	require.True(t, found)
}

func TestGetDashboardBirthdaysV1_YearBoundaryWindow(t *testing.T) {
	ctx := context.Background()
	suffix := randomTestSuffix()
	anchor := time.Date(2026, 12, 30, 0, 0, 0, 0, time.UTC)

	decAthlete, err := testQueries.CreateAthleteV1(ctx, CreateAthleteV1Params{
		PLastName: "Dec" + suffix, PFirstName: "A", PBirthDate: time.Date(2010, 12, 31, 0, 0, 0, 0, time.UTC),
		PPhone: uniqueTestAthletePhoneE164("+7954"), PPatronymic: sql.NullString{},
	})
	require.NoError(t, err)

	janAthlete, err := testQueries.CreateAthleteV1(ctx, CreateAthleteV1Params{
		PLastName: "Jan" + suffix, PFirstName: "B", PBirthDate: time.Date(2010, 1, 2, 0, 0, 0, 0, time.UTC),
		PPhone: uniqueTestAthletePhoneE164("+7955"), PPatronymic: sql.NullString{},
	})
	require.NoError(t, err)

	rows, err := testQueries.GetDashboardBirthdaysV1(ctx, GetDashboardBirthdaysV1Params{
		PAnchorDate: anchor,
		PWindowDays: 4,
	})
	require.NoError(t, err)

	foundDec := false
	foundJan := false
	for _, row := range rows {
		if row.ID == decAthlete.ID {
			foundDec = true
			require.Equal(t, "2026-12-31", row.OccurrenceDate.Format("2006-01-02"))
		}
		if row.ID == janAthlete.ID {
			foundJan = true
			require.Equal(t, "2027-01-02", row.OccurrenceDate.Format("2006-01-02"))
		}
	}
	require.True(t, foundDec)
	require.True(t, foundJan)
}

func TestGetDashboardBirthdaysV1_WindowDaysValidation(t *testing.T) {
	ctx := context.Background()
	anchor := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)

	_, err := testQueries.GetDashboardBirthdaysV1(ctx, GetDashboardBirthdaysV1Params{
		PAnchorDate: anchor,
		PWindowDays: 0,
	})
	require.Error(t, err)
}
