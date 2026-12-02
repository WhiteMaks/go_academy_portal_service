package database

import (
	"context"
	"database/sql"
	"testing"
	"time"

	"github.com/lib/pq"
	"github.com/stretchr/testify/require"
)

func TestCreateAthleteV1_AndSearchByBirthDateFragment(t *testing.T) {
	ctx := context.Background()
	phone := "+7900" + time.Now().UTC().Format("150405")
	birthDate := time.Date(2017, 3, 15, 0, 0, 0, 0, time.UTC)

	created, err := testQueries.CreateAthleteV1(ctx, CreateAthleteV1Params{
		PLastName:   "Searchov",
		PFirstName:  "Sergey",
		PBirthDate:  birthDate,
		PPhone:      phone,
		PPatronymic: sql.NullString{},
		PNote:       sql.NullString{},
	})
	require.NoError(t, err)
	require.Equal(t, RootAthleteActivityStatusActive, created.ActivityStatus)
	require.NotZero(t, created.ID)

	duplicate, err := testQueries.CreateAthleteV1(ctx, CreateAthleteV1Params{
		PLastName:  "Other",
		PFirstName: "Athlete",
		PBirthDate: birthDate,
		PPhone:     phone,
	})
	require.Error(t, err)
	var pqErr *pq.Error
	require.ErrorAs(t, err, &pqErr)
	require.Equal(t, PgErrUniqueViolation, pqErr.Code)
	require.Empty(t, duplicate.ID)

	list, err := testQueries.GetAthletesV1(ctx, GetAthletesV1Params{
		PQ:      sql.NullString{String: "15.03", Valid: true},
		PLimit:  sql.NullInt32{Int32: 20, Valid: true},
		POffset: sql.NullInt32{Valid: true},
	})
	require.NoError(t, err)
	require.NotEmpty(t, list)

	for _, q := range []string{"Searchov Sergey", "Sergey Searchov", "Searchov"} {
		found, err := testQueries.GetAthletesV1(ctx, GetAthletesV1Params{
			PQ:      sql.NullString{String: q, Valid: true},
			PLimit:  sql.NullInt32{Int32: 20, Valid: true},
			POffset: sql.NullInt32{Valid: true},
		})
		require.NoError(t, err)
		require.Len(t, found, 1)
		require.Equal(t, created.ID, found[0].ID)
	}

	miss, err := testQueries.GetAthletesV1(ctx, GetAthletesV1Params{
		PQ:      sql.NullString{String: "Searchov Sergey Zzz", Valid: true},
		PLimit:  sql.NullInt32{Int32: 20, Valid: true},
		POffset: sql.NullInt32{Valid: true},
	})
	require.NoError(t, err)
	require.Empty(t, miss)

	patronymic := "Patronymic"
	withPatronymic, err := testQueries.CreateAthleteV1(ctx, CreateAthleteV1Params{
		PLastName:   "Searchov",
		PFirstName:  "Other",
		PBirthDate:  time.Date(2010, 1, 1, 0, 0, 0, 0, time.UTC),
		PPhone:      uniqueTestPhoneE164("+7904"),
		PPatronymic: sql.NullString{String: patronymic, Valid: true},
	})
	require.NoError(t, err)

	exact, err := testQueries.GetAthletesV1(ctx, GetAthletesV1Params{
		PQ:      sql.NullString{String: "Searchov Sergey Patronymic", Valid: true},
		PLimit:  sql.NullInt32{Int32: 20, Valid: true},
		POffset: sql.NullInt32{Valid: true},
	})
	require.NoError(t, err)
	require.Len(t, exact, 1)
	require.Equal(t, created.ID, exact[0].ID)

	similar, err := testQueries.GetAthletesV1(ctx, GetAthletesV1Params{
		PQ:      sql.NullString{String: "Searchov Other Patronymic", Valid: true},
		PLimit:  sql.NullInt32{Int32: 20, Valid: true},
		POffset: sql.NullInt32{Valid: true},
	})
	require.NoError(t, err)
	require.Len(t, similar, 1)
	require.Equal(t, withPatronymic.ID, similar[0].ID)
	require.NotEqual(t, created.ID, similar[0].ID)
}
