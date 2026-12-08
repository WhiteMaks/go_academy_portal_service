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
	suffix := randomTestSuffix()
	phone := uniqueTestAthletePhoneE164("+7909")
	birthDate := time.Date(2017, 3, 15, 0, 0, 0, 0, time.UTC)
	lastName := "Searchov" + suffix
	firstName := "Sergey" + suffix

	created, err := testQueries.CreateAthleteV1(ctx, CreateAthleteV1Params{
		PLastName:   lastName,
		PFirstName:  firstName,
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

	for _, q := range []string{
		firstName + " " + lastName,
		lastName + " " + firstName,
	} {
		found, err := testQueries.GetAthletesV1(ctx, GetAthletesV1Params{
			PQ:      sql.NullString{String: q, Valid: true},
			PLimit:  sql.NullInt32{Int32: 20, Valid: true},
			POffset: sql.NullInt32{Valid: true},
		})
		require.NoError(t, err)
		var match bool
		for _, row := range found {
			if row.ID == created.ID {
				match = true
				break
			}
		}
		require.True(t, match, "search %q should include created athlete id=%d", q, created.ID)
	}

	miss, err := testQueries.GetAthletesV1(ctx, GetAthletesV1Params{
		PQ:      sql.NullString{String: lastName + " " + firstName + " Zzz", Valid: true},
		PLimit:  sql.NullInt32{Int32: 20, Valid: true},
		POffset: sql.NullInt32{Valid: true},
	})
	require.NoError(t, err)
	require.Empty(t, miss)

	patronymic := "Patronymic" + suffix
	withPatronymic, err := testQueries.CreateAthleteV1(ctx, CreateAthleteV1Params{
		PLastName:   lastName,
		PFirstName:  "Other" + suffix,
		PBirthDate:  time.Date(2010, 1, 1, 0, 0, 0, 0, time.UTC),
		PPhone:      uniqueTestAthletePhoneE164("+7904"),
		PPatronymic: sql.NullString{String: patronymic, Valid: true},
	})
	require.NoError(t, err)

	exact, err := testQueries.GetAthletesV1(ctx, GetAthletesV1Params{
		PQ:      sql.NullString{String: firstName + " " + lastName, Valid: true},
		PLimit:  sql.NullInt32{Int32: 20, Valid: true},
		POffset: sql.NullInt32{Valid: true},
	})
	require.NoError(t, err)
	require.Len(t, exact, 1)
	require.Equal(t, created.ID, exact[0].ID)

	similar, err := testQueries.GetAthletesV1(ctx, GetAthletesV1Params{
		PQ:      sql.NullString{String: "Other" + suffix + " " + patronymic, Valid: true},
		PLimit:  sql.NullInt32{Int32: 20, Valid: true},
		POffset: sql.NullInt32{Valid: true},
	})
	require.NoError(t, err)
	require.Len(t, similar, 1)
	require.Equal(t, withPatronymic.ID, similar[0].ID)
	require.NotEqual(t, created.ID, similar[0].ID)
}

func TestCreateAthleteV1_IdentityPassportAndGet(t *testing.T) {
	ctx := context.Background()
	birthDate := time.Date(2010, 6, 1, 0, 0, 0, 0, time.UTC)
	issuedOn := time.Date(2024, 1, 15, 0, 0, 0, 0, time.UTC)
	kind := "passport"
	series := "1234"
	number := "567890"
	issuedBy := "УМВД России по г. Саранску"
	unit := "130-001"

	created, err := testQueries.CreateAthleteV1(ctx, CreateAthleteV1Params{
		PLastName:             "Passportov",
		PFirstName:            "Petr",
		PBirthDate:            birthDate,
		PPhone:                uniqueTestAthletePhoneE164("+7910"),
		PIdentityDocumentKind: sql.NullString{String: kind, Valid: true},
		PIdentitySeries:       sql.NullString{String: series, Valid: true},
		PIdentityNumber:       sql.NullString{String: number, Valid: true},
		PIdentityIssuedOn:     sql.NullTime{Time: issuedOn, Valid: true},
		PIdentityIssuedBy:     sql.NullString{String: issuedBy, Valid: true},
		PIdentityUnitCode:     sql.NullString{String: unit, Valid: true},
	})
	require.NoError(t, err)
	require.True(t, created.IdentityDocumentKind.Valid)
	require.Equal(t, kind, created.IdentityDocumentKind.String)
	require.Equal(t, series, created.IdentitySeries.String)
	require.Equal(t, unit, created.IdentityUnitCode.String)

	fetched, err := testQueries.GetAthleteV1(ctx, created.ID)
	require.NoError(t, err)
	require.Equal(t, number, fetched.IdentityNumber.String)

	_, err = testQueries.CreateAthleteV1(ctx, CreateAthleteV1Params{
		PLastName:       "Partial",
		PFirstName:      "Doc",
		PBirthDate:      birthDate,
		PPhone:          uniqueTestAthletePhoneE164("+7911"),
		PIdentitySeries: sql.NullString{String: "1234", Valid: true},
	})
	require.Error(t, err)
	var pqErr *pq.Error
	require.ErrorAs(t, err, &pqErr)
	require.Equal(t, PgErrInvalidParameterValue, pqErr.Code)
}

func TestCreateAthleteV1_Parent2OnlyAndBothParents(t *testing.T) {
	ctx := context.Background()
	birthDate := time.Date(2015, 6, 1, 0, 0, 0, 0, time.UTC)
	parent2Birth := time.Date(1982, 4, 10, 0, 0, 0, 0, time.UTC)

	parent2Only, err := testQueries.CreateAthleteV1(ctx, CreateAthleteV1Params{
		PLastName:         "Kidov",
		PFirstName:        "Petr",
		PBirthDate:        birthDate,
		PPhone:            uniqueTestAthletePhoneE164("+7920"),
		PParent2LastName:  sql.NullString{String: "Ivanova", Valid: true},
		PParent2FirstName: sql.NullString{String: "Maria", Valid: true},
		PParent2BirthDate: sql.NullTime{Time: parent2Birth, Valid: true},
		PParent2Phone:     sql.NullString{String: "+79161234567", Valid: true},
	})
	require.NoError(t, err)
	require.False(t, parent2Only.ParentLastName.Valid)
	require.Equal(t, "Ivanova", parent2Only.Parent2LastName.String)

	both, err := testQueries.CreateAthleteV1(ctx, CreateAthleteV1Params{
		PLastName:         "Bothov",
		PFirstName:        "Denis",
		PBirthDate:        birthDate,
		PPhone:            uniqueTestAthletePhoneE164("+7921"),
		PParentLastName:   sql.NullString{String: "Bothov", Valid: true},
		PParentFirstName:  sql.NullString{String: "Oleg", Valid: true},
		PParentBirthDate:  sql.NullTime{Time: parent2Birth, Valid: true},
		PParentPhone:      sql.NullString{String: "+79161111111", Valid: true},
		PParent2LastName:  sql.NullString{String: "Bothova", Valid: true},
		PParent2FirstName: sql.NullString{String: "Anna", Valid: true},
		PParent2BirthDate: sql.NullTime{Time: parent2Birth, Valid: true},
		PParent2Phone:     sql.NullString{String: "+79162222222", Valid: true},
	})
	require.NoError(t, err)
	require.Equal(t, "+79161111111", both.ParentPhone.String)
	require.Equal(t, "+79162222222", both.Parent2Phone.String)

	fetched, err := testQueries.GetAthleteV1(ctx, both.ID)
	require.NoError(t, err)
	require.Equal(t, "Bothova", fetched.Parent2LastName.String)

	_, err = testQueries.CreateAthleteV1(ctx, CreateAthleteV1Params{
		PLastName:        "Partial",
		PFirstName:       "Two",
		PBirthDate:       birthDate,
		PPhone:           uniqueTestAthletePhoneE164("+7922"),
		PParent2LastName: sql.NullString{String: "OnlyLast", Valid: true},
	})
	require.Error(t, err)
	var pqErr *pq.Error
	require.ErrorAs(t, err, &pqErr)
	require.Equal(t, PgErrInvalidParameterValue, pqErr.Code)
}

func TestUpdateAthleteV1_Parent2ClearPreservesParent1(t *testing.T) {
	ctx := context.Background()
	birthDate := time.Date(2014, 1, 1, 0, 0, 0, 0, time.UTC)
	parentBirth := time.Date(1985, 2, 2, 0, 0, 0, 0, time.UTC)

	created, err := testQueries.CreateAthleteV1(ctx, CreateAthleteV1Params{
		PLastName:         "Keepov",
		PFirstName:        "Alex",
		PBirthDate:        birthDate,
		PPhone:            uniqueTestAthletePhoneE164("+7923"),
		PParentLastName:   sql.NullString{String: "Keepov", Valid: true},
		PParentFirstName:  sql.NullString{String: "Igor", Valid: true},
		PParentBirthDate:  sql.NullTime{Time: parentBirth, Valid: true},
		PParentPhone:      sql.NullString{String: "+79163333333", Valid: true},
		PParent2LastName:  sql.NullString{String: "Keepova", Valid: true},
		PParent2FirstName: sql.NullString{String: "Elena", Valid: true},
		PParent2BirthDate: sql.NullTime{Time: parentBirth, Valid: true},
		PParent2Phone:     sql.NullString{String: "+79164444444", Valid: true},
	})
	require.NoError(t, err)

	cleared, err := testQueries.UpdateAthleteV1(ctx, UpdateAthleteV1Params{
		PID:              created.ID,
		PLastName:        created.LastName,
		PFirstName:       created.FirstName,
		PBirthDate:       birthDate,
		PPhone:           created.Phone,
		PActivityStatus:  string(RootAthleteActivityStatusActive),
		PParentLastName:  created.ParentLastName,
		PParentFirstName: created.ParentFirstName,
		PParentBirthDate: created.ParentBirthDate,
		PParentPhone:     created.ParentPhone,
	})
	require.NoError(t, err)
	require.Equal(t, "+79163333333", cleared.ParentPhone.String)
	require.False(t, cleared.Parent2LastName.Valid)
	require.False(t, cleared.Parent2Phone.Valid)
}

func TestUpdateAthleteV1_IdentityClearAndBirthCertificate(t *testing.T) {
	ctx := context.Background()
	birthDate := time.Date(2012, 2, 2, 0, 0, 0, 0, time.UTC)
	created, err := testQueries.CreateAthleteV1(ctx, CreateAthleteV1Params{
		PLastName:  "Certov",
		PFirstName: "Anna",
		PBirthDate: birthDate,
		PPhone:     uniqueTestAthletePhoneE164("+7912"),
	})
	require.NoError(t, err)

	issuedOn := time.Date(2012, 3, 1, 0, 0, 0, 0, time.UTC)
	updated, err := testQueries.UpdateAthleteV1(ctx, UpdateAthleteV1Params{
		PID:                   created.ID,
		PLastName:             created.LastName,
		PFirstName:            created.FirstName,
		PBirthDate:            birthDate,
		PPhone:                created.Phone,
		PActivityStatus:       string(RootAthleteActivityStatusActive),
		PIdentityDocumentKind: sql.NullString{String: "birth_certificate", Valid: true},
		PIdentitySeries:       sql.NullString{String: "II-МЮ", Valid: true},
		PIdentityNumber:       sql.NullString{String: "123456", Valid: true},
		PIdentityIssuedOn:     sql.NullTime{Time: issuedOn, Valid: true},
		PIdentityIssuedBy:     sql.NullString{String: "ЗАГС г. Саранска", Valid: true},
	})
	require.NoError(t, err)
	require.Equal(t, "birth_certificate", updated.IdentityDocumentKind.String)
	require.False(t, updated.IdentityUnitCode.Valid)

	cleared, err := testQueries.UpdateAthleteV1(ctx, UpdateAthleteV1Params{
		PID:             created.ID,
		PLastName:       created.LastName,
		PFirstName:      created.FirstName,
		PBirthDate:      birthDate,
		PPhone:          created.Phone,
		PActivityStatus: string(RootAthleteActivityStatusActive),
	})
	require.NoError(t, err)
	require.False(t, cleared.IdentityDocumentKind.Valid)
}

func TestCreateAthleteV1_KyokushinQualificationGetUpdateClear(t *testing.T) {
	ctx := context.Background()
	birthDate := time.Date(2013, 5, 5, 0, 0, 0, 0, time.UTC)

	created, err := testQueries.CreateAthleteV1(ctx, CreateAthleteV1Params{
		PLastName:                   "Rankov",
		PFirstName:                  "Oleg",
		PBirthDate:                  birthDate,
		PPhone:                      uniqueTestAthletePhoneE164("+7931"),
		PKyokushinQualificationCode: sql.NullString{String: "kyu_6", Valid: true},
	})
	require.NoError(t, err)
	require.True(t, created.KyokushinQualificationCode.Valid)
	require.Equal(t, "kyu_6", created.KyokushinQualificationCode.String)

	got, err := testQueries.GetAthleteV1(ctx, created.ID)
	require.NoError(t, err)
	require.Equal(t, "kyu_6", got.KyokushinQualificationCode.String)

	_, err = testQueries.CreateAthleteV1(ctx, CreateAthleteV1Params{
		PLastName:                   "Bad",
		PFirstName:                  "Code",
		PBirthDate:                  birthDate,
		PPhone:                      uniqueTestAthletePhoneE164("+7932"),
		PKyokushinQualificationCode: sql.NullString{String: "invalid_code", Valid: true},
	})
	require.Error(t, err)
	var pqErr *pq.Error
	require.ErrorAs(t, err, &pqErr)
	require.Equal(t, PgErrCheckViolation, pqErr.Code)

	updated, err := testQueries.UpdateAthleteV1(ctx, UpdateAthleteV1Params{
		PID:                         created.ID,
		PLastName:                   created.LastName,
		PFirstName:                  created.FirstName,
		PBirthDate:                  birthDate,
		PPhone:                      created.Phone,
		PActivityStatus:             string(RootAthleteActivityStatusActive),
		PKyokushinQualificationCode: sql.NullString{String: "dan_1", Valid: true},
	})
	require.NoError(t, err)
	require.Equal(t, "dan_1", updated.KyokushinQualificationCode.String)

	cleared, err := testQueries.UpdateAthleteV1(ctx, UpdateAthleteV1Params{
		PID:             created.ID,
		PLastName:       created.LastName,
		PFirstName:      created.FirstName,
		PBirthDate:      birthDate,
		PPhone:          created.Phone,
		PActivityStatus: string(RootAthleteActivityStatusActive),
	})
	require.NoError(t, err)
	require.False(t, cleared.KyokushinQualificationCode.Valid)
}

func TestCreateAthleteV1_KyokushinQualificationOmittedNull(t *testing.T) {
	ctx := context.Background()
	birthDate := time.Date(2011, 1, 1, 0, 0, 0, 0, time.UTC)
	created, err := testQueries.CreateAthleteV1(ctx, CreateAthleteV1Params{
		PLastName:  "Empty",
		PFirstName: "Rank",
		PBirthDate: birthDate,
		PPhone:     uniqueTestAthletePhoneE164("+7933"),
	})
	require.NoError(t, err)
	require.False(t, created.KyokushinQualificationCode.Valid)
}

func TestCreateAthleteV1_WithoutPhone(t *testing.T) {
	ctx := context.Background()
	birthDate := time.Date(2016, 7, 7, 0, 0, 0, 0, time.UTC)

	created, err := testQueries.CreateAthleteV1(ctx, CreateAthleteV1Params{
		PLastName:  "EmptyPhone",
		PFirstName: "Kid",
		PBirthDate: birthDate,
		PPhone:     sql.NullString{},
	})
	require.NoError(t, err)
	require.False(t, created.Phone.Valid)

	second, err := testQueries.CreateAthleteV1(ctx, CreateAthleteV1Params{
		PLastName:  "AlsoEmpty",
		PFirstName: "Kid",
		PBirthDate: birthDate,
		PPhone:     sql.NullString{},
	})
	require.NoError(t, err)
	require.False(t, second.Phone.Valid)

	_, err = testQueries.CreateAthleteV1(ctx, CreateAthleteV1Params{
		PLastName:  "Bad",
		PFirstName: "Phone",
		PBirthDate: birthDate,
		PPhone:     testAthletePhone("not-e164"),
	})
	require.Error(t, err)
	var pqErr *pq.Error
	require.ErrorAs(t, err, &pqErr)
	require.Equal(t, PgErrInvalidParameterValue, pqErr.Code)
}

func TestUpdateAthleteV1_ClearAndSetPhone(t *testing.T) {
	ctx := context.Background()
	birthDate := time.Date(2014, 4, 4, 0, 0, 0, 0, time.UTC)
	phone := uniqueTestAthletePhoneE164("+7955")

	created, err := testQueries.CreateAthleteV1(ctx, CreateAthleteV1Params{
		PLastName:  "Phoneov",
		PFirstName: "Pavel",
		PBirthDate: birthDate,
		PPhone:     phone,
	})
	require.NoError(t, err)
	require.True(t, created.Phone.Valid)

	cleared, err := testQueries.UpdateAthleteV1(ctx, UpdateAthleteV1Params{
		PID:             created.ID,
		PLastName:       created.LastName,
		PFirstName:      created.FirstName,
		PBirthDate:      birthDate,
		PPhone:          sql.NullString{},
		PActivityStatus: string(RootAthleteActivityStatusActive),
	})
	require.NoError(t, err)
	require.False(t, cleared.Phone.Valid)

	reassigned := uniqueTestAthletePhoneE164("+7956")
	updated, err := testQueries.UpdateAthleteV1(ctx, UpdateAthleteV1Params{
		PID:             created.ID,
		PLastName:       created.LastName,
		PFirstName:      created.FirstName,
		PBirthDate:      birthDate,
		PPhone:          reassigned,
		PActivityStatus: string(RootAthleteActivityStatusActive),
	})
	require.NoError(t, err)
	require.Equal(t, reassigned.String, updated.Phone.String)
}
