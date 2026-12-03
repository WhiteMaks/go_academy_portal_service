package database

import (
	"context"
	"database/sql"
	"testing"
	"time"

	"github.com/lib/pq"
	"github.com/stretchr/testify/require"
)

func TestCreateCoachV1_AndSearchByBirthDateFragment(t *testing.T) {
	ctx := context.Background()
	suffix := randomTestSuffix()
	phone := uniqueTestPhoneE164("+7905")
	birthDate := time.Date(1975, 3, 15, 0, 0, 0, 0, time.UTC)
	specID := testCreateSpecialization(t, ctx, "Swimming "+suffix)

	created, err := testQueries.CreateCoachV1(ctx, CreateCoachV1Params{
		PLastName:          "Searchov",
		PFirstName:         "Coach",
		PBirthDate:         birthDate,
		PPhone:             phone,
		PPatronymic:        sql.NullString{},
		PSpecializationIds: []int64{specID},
		PNote:              sql.NullString{},
	})
	require.NoError(t, err)
	require.Equal(t, RootCoachActivityStatusActive, created.ActivityStatus)
	require.Equal(t, birthDate.UTC(), created.BirthDate.UTC())
	require.NotZero(t, created.ID)

	duplicate, err := testQueries.CreateCoachV1(ctx, CreateCoachV1Params{
		PLastName:          "Other",
		PFirstName:         "Coach",
		PBirthDate:         birthDate,
		PPhone:             phone,
		PSpecializationIds: []int64{specID},
		PNote:              sql.NullString{},
	})
	require.Error(t, err)
	var pqErr *pq.Error
	require.ErrorAs(t, err, &pqErr)
	require.Equal(t, PgErrUniqueViolation, pqErr.Code)
	require.Empty(t, duplicate.ID)

	list, err := testQueries.GetCoachesV1(ctx, GetCoachesV1Params{
		PQ:      sql.NullString{String: "15.03", Valid: true},
		PLimit:  sql.NullInt32{Int32: 20, Valid: true},
		POffset: sql.NullInt32{Valid: true},
	})
	require.NoError(t, err)
	require.NotEmpty(t, list)
}

func TestCreateCoachV1_FutureBirthDateRejected(t *testing.T) {
	ctx := context.Background()
	suffix := randomTestSuffix()
	future := time.Now().UTC().AddDate(1, 0, 0)
	phone := uniqueTestPhoneE164("+7906")
	specID := testCreateSpecialization(t, ctx, "Judo "+suffix)

	_, err := testQueries.CreateCoachV1(ctx, CreateCoachV1Params{
		PLastName:          "Future",
		PFirstName:         "Coach",
		PBirthDate:         future,
		PPhone:             phone,
		PSpecializationIds: []int64{specID},
	})
	require.Error(t, err)
	var pqErr *pq.Error
	require.ErrorAs(t, err, &pqErr)
	require.Equal(t, PgErrInvalidParameterValue, pqErr.Code)
}

func TestGetCoachesV1_SpecializationNames(t *testing.T) {
	ctx := context.Background()
	list, err := testQueries.GetCoachesV1(ctx, GetCoachesV1Params{
		PLimit:  sql.NullInt32{Int32: 20, Valid: true},
		POffset: sql.NullInt32{Valid: true},
	})
	require.NoError(t, err)
	if len(list) == 0 {
		t.Skip("no coaches in database")
	}
	require.NotEmpty(t, list[0].SpecializationIds)
	require.NotEmpty(t, list[0].SpecializationNames)
}

func TestCreateCoachV1_EmptySpecializationIDs(t *testing.T) {
	ctx := context.Background()
	_, err := testQueries.CreateCoachV1(ctx, CreateCoachV1Params{
		PLastName:          "NoSpec",
		PFirstName:         "Coach",
		PBirthDate:         time.Date(1990, 1, 1, 0, 0, 0, 0, time.UTC),
		PPhone:             uniqueTestPhoneE164("+7907"),
		PSpecializationIds: []int64{},
	})
	require.Error(t, err)
}
