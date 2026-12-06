package service

import (
	"context"
	"database/sql"
	"strings"
	"testing"
	"time"

	"github.com/WhiteMaks/go_academy_portal_service/autogenerate/database"
	"github.com/WhiteMaks/go_academy_portal_service/internal/model"
	"github.com/lib/pq"
	"github.com/stretchr/testify/require"
)

var coachTestBirthDate = model.DateOnly{Time: time.Date(1990, 3, 15, 0, 0, 0, 0, time.UTC)}

func testCoachEnrichedRow(id int64, names ...string) database.GetCoachV1Row {
	now := time.Now().UTC()
	ids := make([]int64, len(names))
	for i := range names {
		ids[i] = int64(i + 1)
	}
	return database.GetCoachV1Row{
		ID:                  id,
		LastName:            "Sidorov",
		FirstName:           "Sergey",
		BirthDate:           coachTestBirthDate.Time,
		Phone:               "+79001234567",
		ActivityStatus:      database.RootCoachActivityStatusActive,
		CreatedAt:           now,
		UpdatedAt:           now,
		SpecializationIds:   ids,
		SpecializationNames: names,
	}
}

func TestCoachService_CreateCoachV1_Success(t *testing.T) {
	coachID := int64(42)
	specID := int64(3)

	mock := &mockCoachRepository{
		createCoachV1Func: func(ctx context.Context, params database.CreateCoachV1Params) (database.RootCoach, error) {
			require.Equal(t, "Sidorov", params.PLastName)
			require.Equal(t, "+79001234567", params.PPhone)
			require.Equal(t, []int64{specID}, params.PSpecializationIds)
			require.Equal(t, coachTestBirthDate.Time, params.PBirthDate)
			return database.RootCoach{ID: coachID}, nil
		},
		getCoachV1Func: func(ctx context.Context, id int64) (database.GetCoachV1Row, error) {
			row := testCoachEnrichedRow(coachID, "Дзюдо")
			row.SpecializationIds = []int64{specID}
			return row, nil
		},
	}

	svc := NewCoachService(mock)
	response, err := svc.CreateCoachV1(context.Background(), model.PostCoachV1Request{
		LastName:          "Sidorov",
		FirstName:         "Sergey",
		BirthDate:         coachTestBirthDate,
		Phone:             "+7 900 123-45-67",
		SpecializationIDs: []int64{specID},
	})

	require.NoError(t, err)
	require.Equal(t, coachID, response.ID)
	require.Equal(t, "active", response.ActivityStatus)
	require.Equal(t, []int64{specID}, response.SpecializationIDs)
}

func TestCoachService_CreateCoachV1_PhoneConflict(t *testing.T) {
	mock := &mockCoachRepository{
		createCoachV1Func: func(ctx context.Context, params database.CreateCoachV1Params) (database.RootCoach, error) {
			return database.RootCoach{}, &pq.Error{Code: database.PgErrUniqueViolation}
		},
	}

	svc := NewCoachService(mock)
	_, err := svc.CreateCoachV1(context.Background(), model.PostCoachV1Request{
		LastName:          "Petrov",
		FirstName:         "Petr",
		BirthDate:         coachTestBirthDate,
		Phone:             "+79001112233",
		SpecializationIDs: []int64{1},
	})

	require.ErrorIs(t, err, ErrCoachPhoneConflict)
}

func TestCoachService_GetCoachesV1_WithQuery(t *testing.T) {
	mock := &mockCoachRepository{
		getCoachesV1Func: func(ctx context.Context, params database.GetCoachesV1Params) ([]database.GetCoachesV1Row, error) {
			require.True(t, params.PQ.Valid)
			require.Equal(t, "Judo", params.PQ.String)
			row := testCoachEnrichedRow(1, "Judo")
			return []database.GetCoachesV1Row{{
				ID: row.ID, LastName: row.LastName, FirstName: row.FirstName, Patronymic: row.Patronymic,
				Phone: row.Phone, Note: row.Note, BirthDate: row.BirthDate, ActivityStatus: row.ActivityStatus,
				ArchivedAt: row.ArchivedAt, CreatedAt: row.CreatedAt, UpdatedAt: row.UpdatedAt,
				SpecializationIds: row.SpecializationIds, SpecializationNames: row.SpecializationNames,
			}}, nil
		},
		countCoachesV1Func: func(ctx context.Context, pQ sql.NullString) (int64, error) {
			return 1, nil
		},
	}

	svc := NewCoachService(mock)
	response, err := svc.GetCoachesV1(context.Background(), model.GetCoachesV1Query{Q: "Judo"})
	require.NoError(t, err)
	require.Equal(t, int64(1), response.Total)
	require.Len(t, response.Coaches, 1)
	require.Equal(t, "Judo", response.Coaches[0].Specializations[0].Name)
}

func TestCoachService_GetCoachV1_NotFound(t *testing.T) {
	mock := &mockCoachRepository{
		getCoachV1Func: func(ctx context.Context, id int64) (database.GetCoachV1Row, error) {
			return database.GetCoachV1Row{}, &pq.Error{Code: database.PgErrNoDataFound}
		},
	}

	svc := NewCoachService(mock)
	_, err := svc.GetCoachV1(context.Background(), 99)
	require.ErrorIs(t, err, ErrCoachNotFound)
}

func TestCoachService_UpdateCoachV1_ValidationError(t *testing.T) {
	svc := NewCoachService(&mockCoachRepository{})
	_, err := svc.UpdateCoachV1(context.Background(), 1, model.PutCoachV1Request{
		LastName:          " ",
		FirstName:         "Petr",
		BirthDate:         coachTestBirthDate,
		Phone:             "+79001234567",
		SpecializationIDs: []int64{1},
		ActivityStatus:    "active",
	})
	require.ErrorIs(t, err, ErrCoachValidation)
}

func TestCoachService_UpdateCoachV1_Success(t *testing.T) {
	coachID := int64(7)
	specID := int64(2)
	updatedBirth := time.Date(1988, 7, 20, 0, 0, 0, 0, time.UTC)

	mock := &mockCoachRepository{
		updateCoachV1Func: func(ctx context.Context, params database.UpdateCoachV1Params) (database.RootCoach, error) {
			require.Equal(t, coachID, params.PID)
			require.Equal(t, []int64{specID}, params.PSpecializationIds)
			return database.RootCoach{ID: coachID}, nil
		},
		getCoachV1Func: func(ctx context.Context, id int64) (database.GetCoachV1Row, error) {
			row := testCoachEnrichedRow(coachID, "Karate")
			row.BirthDate = updatedBirth
			return row, nil
		},
	}

	svc := NewCoachService(mock)
	response, err := svc.UpdateCoachV1(context.Background(), coachID, model.PutCoachV1Request{
		LastName:          "Petrov",
		FirstName:         "Petr",
		BirthDate:         model.DateOnly{Time: updatedBirth},
		Phone:             "+79001234567",
		SpecializationIDs: []int64{specID},
		ActivityStatus:    "active",
	})

	require.NoError(t, err)
	require.Equal(t, coachID, response.ID)
	require.Equal(t, model.DateOnly{Time: updatedBirth}, response.BirthDate)
}

func TestCoachService_CreateCoachV1_EmptySpecializationIDs(t *testing.T) {
	svc := NewCoachService(&mockCoachRepository{})
	_, err := svc.CreateCoachV1(context.Background(), model.PostCoachV1Request{
		LastName:          "Petrov",
		FirstName:         "Petr",
		BirthDate:         coachTestBirthDate,
		Phone:             "+79001234567",
		SpecializationIDs: []int64{},
	})
	require.ErrorIs(t, err, ErrCoachValidation)
}

func TestCoachService_CreateCoachV1_FieldTooLong(t *testing.T) {
	svc := NewCoachService(&mockCoachRepository{})
	long := strings.Repeat("x", model.CoachNameMaxLen+1)
	_, err := svc.CreateCoachV1(context.Background(), model.PostCoachV1Request{
		LastName:          long,
		FirstName:         "Ivan",
		BirthDate:         coachTestBirthDate,
		Phone:             "+79001234567",
		SpecializationIDs: []int64{1},
	})
	require.ErrorIs(t, err, ErrCoachValidation)
}

func TestCoachService_GetCoachesV1_InvalidQuery(t *testing.T) {
	svc := NewCoachService(&mockCoachRepository{})
	_, err := svc.GetCoachesV1(context.Background(), model.GetCoachesV1Query{Limit: model.CoachesListMaxLimit + 1})
	require.ErrorIs(t, err, ErrCoachListQuery)
}

func TestCoachService_CreateCoachV1_PassesKyokushinQualificationCode(t *testing.T) {
	code := "dan_2"
	coachID := int64(5)
	specID := int64(1)

	mock := &mockCoachRepository{
		createCoachV1Func: func(ctx context.Context, params database.CreateCoachV1Params) (database.RootCoach, error) {
			require.True(t, params.PKyokushinQualificationCode.Valid)
			require.Equal(t, "dan_2", params.PKyokushinQualificationCode.String)
			return database.RootCoach{ID: coachID}, nil
		},
		getCoachV1Func: func(ctx context.Context, id int64) (database.GetCoachV1Row, error) {
			row := testCoachEnrichedRow(coachID, "Karate")
			row.KyokushinQualificationCode = sql.NullString{String: "dan_2", Valid: true}
			return row, nil
		},
	}

	svc := NewCoachService(mock)
	response, err := svc.CreateCoachV1(context.Background(), model.PostCoachV1Request{
		LastName:                   "Ivanov",
		FirstName:                  "Ivan",
		BirthDate:                  coachTestBirthDate,
		Phone:                      "+79001234567",
		SpecializationIDs:          []int64{specID},
		KyokushinQualificationCode: &code,
	})
	require.NoError(t, err)
	require.NotNil(t, response.KyokushinQualificationCode)
	require.Equal(t, "dan_2", *response.KyokushinQualificationCode)
}

func TestCoachService_GetCoachesV1_IncludesKyokushinQualificationCode(t *testing.T) {
	mock := &mockCoachRepository{
		getCoachesV1Func: func(ctx context.Context, params database.GetCoachesV1Params) ([]database.GetCoachesV1Row, error) {
			return []database.GetCoachesV1Row{{
				ID: 1, LastName: "A", FirstName: "B", BirthDate: coachTestBirthDate.Time,
				Phone: "+79001112233", ActivityStatus: database.RootCoachActivityStatusActive, GroupsCount: 0,
				KyokushinQualificationCode: sql.NullString{String: "kyu_6", Valid: true},
			}}, nil
		},
		countCoachesV1Func: func(ctx context.Context, pQ sql.NullString) (int64, error) {
			return 1, nil
		},
	}

	svc := NewCoachService(mock)
	response, err := svc.GetCoachesV1(context.Background(), model.GetCoachesV1Query{})
	require.NoError(t, err)
	require.Len(t, response.Coaches, 1)
	require.NotNil(t, response.Coaches[0].KyokushinQualificationCode)
	require.Equal(t, "kyu_6", *response.Coaches[0].KyokushinQualificationCode)
}
