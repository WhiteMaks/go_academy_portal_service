package service

import (
	"database/sql"
	"testing"
	"time"

	"github.com/WhiteMaks/go_academy_portal_service/autogenerate/database"
	"github.com/WhiteMaks/go_academy_portal_service/internal/model"
	"github.com/stretchr/testify/require"
)

func TestMapAthleteRecordToResponse_AllOptionalFields(t *testing.T) {
	birth := time.Date(2010, 5, 1, 0, 0, 0, 0, time.UTC)
	parentBD := time.Date(1985, 3, 2, 0, 0, 0, 0, time.UTC)
	parent2BD := time.Date(1986, 4, 3, 0, 0, 0, 0, time.UTC)
	issued := time.Date(2020, 6, 1, 0, 0, 0, 0, time.UTC)
	archived := time.Date(2024, 1, 1, 12, 0, 0, 0, time.UTC)
	created := time.Date(2023, 1, 1, 0, 0, 0, 0, time.UTC)
	kyo := "1_dan"

	record := database.RootAthlete{
		ID:                         7,
		LastName:                   "Иванов",
		FirstName:                  "Пётр",
		BirthDate:                  birth,
		Phone:                      sql.NullString{String: "+79001234567", Valid: true},
		ActivityStatus:             database.RootAthleteActivityStatusActive,
		CreatedAt:                  created,
		UpdatedAt:                  created,
		Patronymic:                 sql.NullString{String: "Сергеевич", Valid: true},
		ParentLastName:             sql.NullString{String: "Иванова", Valid: true},
		ParentFirstName:            sql.NullString{String: "Мария", Valid: true},
		ParentPatronymic:           sql.NullString{String: "Ивановна", Valid: true},
		ParentBirthDate:            sql.NullTime{Time: parentBD, Valid: true},
		ParentPhone:                sql.NullString{String: "+79007654321", Valid: true},
		Parent2LastName:            sql.NullString{String: "Петров", Valid: true},
		Parent2FirstName:           sql.NullString{String: "Алексей", Valid: true},
		Parent2Patronymic:          sql.NullString{String: "Иванович", Valid: true},
		Parent2BirthDate:           sql.NullTime{Time: parent2BD, Valid: true},
		Parent2Phone:               sql.NullString{String: "+79001112233", Valid: true},
		Note:                       sql.NullString{String: "note", Valid: true},
		ArchivedAt:                 sql.NullTime{Time: archived, Valid: true},
		IdentityDocumentKind:       sql.NullString{String: model.AthleteIdentityKindPassport, Valid: true},
		IdentitySeries:             sql.NullString{String: "1234", Valid: true},
		IdentityNumber:             sql.NullString{String: "567890", Valid: true},
		IdentityIssuedOn:           sql.NullTime{Time: issued, Valid: true},
		IdentityIssuedBy:           sql.NullString{String: "ОВД", Valid: true},
		IdentityUnitCode:           sql.NullString{String: "123-456", Valid: true},
		KyokushinQualificationCode: sql.NullString{String: kyo, Valid: true},
	}

	got := mapAthleteRecordToResponse(record)
	require.Equal(t, int64(7), got.ID)
	require.NotNil(t, got.Patronymic)
	require.NotNil(t, got.ParentBirthDate)
	require.NotNil(t, got.Parent2Phone)
	require.NotNil(t, got.Note)
	require.NotNil(t, got.ArchivedAt)
	require.NotNil(t, got.IdentityDocumentKind)
	require.NotNil(t, got.IdentityUnitCode)
	require.NotNil(t, got.KyokushinQualificationCode)
	require.Equal(t, kyo, *got.KyokushinQualificationCode)

	list := mapAthleteRecordToListResponse(record)
	require.Nil(t, list.IdentityDocumentKind)
	require.Nil(t, list.Parent2LastName)
}

func TestMapAthleteRecordToResponse_NoIdentityKind(t *testing.T) {
	record := database.RootAthlete{
		LastName: "A", FirstName: "B",
		BirthDate: time.Date(2010, 1, 1, 0, 0, 0, 0, time.UTC),
		Phone:     sql.NullString{String: "+79001234567", Valid: true}, ActivityStatus: database.RootAthleteActivityStatusActive,
		IdentitySeries: sql.NullString{String: "x", Valid: true},
	}
	got := mapAthleteRecordToResponse(record)
	require.Nil(t, got.IdentityDocumentKind)
	require.Nil(t, got.IdentitySeries)
}
