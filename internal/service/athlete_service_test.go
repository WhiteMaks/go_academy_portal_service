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

func dbAthletePhone(s string) sql.NullString {
	return sql.NullString{String: s, Valid: true}
}

func TestAthleteService_CreateAthleteV1_Success(t *testing.T) {
	athleteID := int64(42)
	record := database.RootAthlete{
		ID:             athleteID,
		LastName:       "Ivanov",
		FirstName:      "Ivan",
		BirthDate:      time.Date(2015, 3, 15, 0, 0, 0, 0, time.UTC),
		Phone:          dbAthletePhone("+79001234567"),
		ActivityStatus: database.RootAthleteActivityStatusActive,
		CreatedAt:      time.Now().UTC(),
		UpdatedAt:      time.Now().UTC(),
	}

	mock := &mockAthleteRepository{
		createAthleteV1Func: func(ctx context.Context, params database.CreateAthleteV1Params) (database.RootAthlete, error) {
			require.Equal(t, "Ivanov", params.PLastName)
			require.True(t, params.PPhone.Valid)
			require.Equal(t, "+79001234567", params.PPhone.String)
			return record, nil
		},
	}

	svc := NewAthleteService(mock)
	response, err := svc.CreateAthleteV1(context.Background(), model.PostAthleteV1Request{
		LastName:  "Ivanov",
		FirstName: "Ivan",
		BirthDate: model.DateOnly{Time: time.Date(2015, 3, 15, 0, 0, 0, 0, time.UTC)},
		Phone:     model.AthletePhone("+7 900 123-45-67"),
	})

	require.NoError(t, err)
	require.Equal(t, athleteID, response.ID)
	require.Equal(t, "active", response.ActivityStatus)
}

func TestAthleteService_CreateAthleteV1_PhoneConflict(t *testing.T) {
	mock := &mockAthleteRepository{
		createAthleteV1Func: func(ctx context.Context, params database.CreateAthleteV1Params) (database.RootAthlete, error) {
			return database.RootAthlete{}, &pq.Error{Code: database.PgErrUniqueViolation}
		},
	}

	svc := NewAthleteService(mock)
	_, err := svc.CreateAthleteV1(context.Background(), model.PostAthleteV1Request{
		LastName:  "Petrov",
		FirstName: "Petr",
		BirthDate: model.DateOnly{Time: time.Date(2010, 1, 1, 0, 0, 0, 0, time.UTC)},
		Phone:     model.AthletePhone("+79001112233"),
	})

	require.ErrorIs(t, err, ErrAthletePhoneConflict)
}

func TestAthleteService_CreateAthleteV1_ParentPartial(t *testing.T) {
	svc := NewAthleteService(&mockAthleteRepository{})
	parentLast := "Sidorov"
	_, err := svc.CreateAthleteV1(context.Background(), model.PostAthleteV1Request{
		LastName:       "Ivanov",
		FirstName:      "Ivan",
		BirthDate:      model.DateOnly{Time: time.Date(2015, 3, 15, 0, 0, 0, 0, time.UTC)},
		Phone:          model.AthletePhone("+79001234567"),
		ParentLastName: &parentLast,
	})

	require.ErrorIs(t, err, ErrAthleteParentPartial)
}

func TestAthleteService_CreateAthleteV1_Parent2Partial(t *testing.T) {
	svc := NewAthleteService(&mockAthleteRepository{})
	parent2Last := "Ivanova"
	_, err := svc.CreateAthleteV1(context.Background(), model.PostAthleteV1Request{
		LastName:        "Ivanov",
		FirstName:       "Ivan",
		BirthDate:       model.DateOnly{Time: time.Date(2015, 3, 15, 0, 0, 0, 0, time.UTC)},
		Phone:           model.AthletePhone("+79001234567"),
		Parent2LastName: &parent2Last,
	})

	require.ErrorIs(t, err, ErrAthleteParentPartial)
}

func TestAthleteService_CreateAthleteV1_Parent2OnlyMapsParams(t *testing.T) {
	parent2Last := "Ivanova"
	parent2First := "Maria"
	parent2Phone := "+79161234567"
	parent2Birth := model.DateOnly{Time: time.Date(1980, 5, 12, 0, 0, 0, 0, time.UTC)}

	mock := &mockAthleteRepository{
		createAthleteV1Func: func(ctx context.Context, params database.CreateAthleteV1Params) (database.RootAthlete, error) {
			require.True(t, params.PParent2LastName.Valid)
			require.Equal(t, parent2Last, params.PParent2LastName.String)
			require.True(t, params.PParent2FirstName.Valid)
			require.False(t, params.PParentLastName.Valid)
			return database.RootAthlete{
				ID:             1,
				LastName:       "Ivanov",
				FirstName:      "Ivan",
				BirthDate:      time.Date(2015, 3, 15, 0, 0, 0, 0, time.UTC),
				Phone:          dbAthletePhone("+79001234567"),
				ActivityStatus: database.RootAthleteActivityStatusActive,
				CreatedAt:      time.Now().UTC(),
				UpdatedAt:      time.Now().UTC(),
			}, nil
		},
	}
	svc := NewAthleteService(mock)
	_, err := svc.CreateAthleteV1(context.Background(), model.PostAthleteV1Request{
		LastName:         "Ivanov",
		FirstName:        "Ivan",
		BirthDate:        model.DateOnly{Time: time.Date(2015, 3, 15, 0, 0, 0, 0, time.UTC)},
		Phone:            model.AthletePhone("+79001234567"),
		Parent2LastName:  &parent2Last,
		Parent2FirstName: &parent2First,
		Parent2BirthDate: &parent2Birth,
		Parent2Phone:     &parent2Phone,
	})
	require.NoError(t, err)
}

func TestAthleteService_GetAthletesV1_WithQuery(t *testing.T) {
	record := sampleAthleteListRow()

	mock := &mockAthleteRepository{
		getAthletesV1Func: func(ctx context.Context, params database.GetAthletesV1Params) ([]database.GetAthletesV1Row, error) {
			require.True(t, params.PQ.Valid)
			require.Equal(t, "15.03", params.PQ.String)
			require.Equal(t, int32(model.AthletesListDefaultLimit), params.PLimit.Int32)
			require.False(t, params.PTariffOverride.Valid)
			return []database.GetAthletesV1Row{record}, nil
		},
		countAthletesV1Func: func(ctx context.Context, params database.CountAthletesV1Params) (int64, error) {
			require.True(t, params.PQ.Valid)
			require.Equal(t, "15.03", params.PQ.String)
			require.False(t, params.PTariffOverride.Valid)
			return 1, nil
		},
	}

	svc := NewAthleteService(mock)
	response, err := svc.GetAthletesV1(context.Background(), model.GetAthletesV1Query{Q: "15.03"})
	require.NoError(t, err)
	require.Equal(t, int64(1), response.Total)
	require.Len(t, response.Athletes, 1)
	require.Equal(t, model.AthletesListDefaultLimit, response.Limit)
}

func TestAthleteService_CreateAthleteV1_FutureBirthDate(t *testing.T) {
	svc := NewAthleteService(&mockAthleteRepository{})
	future := time.Now().UTC().AddDate(0, 0, 1)
	_, err := svc.CreateAthleteV1(context.Background(), model.PostAthleteV1Request{
		LastName:  "Ivanov",
		FirstName: "Ivan",
		BirthDate: model.DateOnly{Time: future},
		Phone:     model.AthletePhone("+79001234567"),
	})
	require.ErrorIs(t, err, ErrAthleteValidation)
}

func TestAthleteService_CreateAthleteV1_FieldTooLong(t *testing.T) {
	svc := NewAthleteService(&mockAthleteRepository{})
	long := strings.Repeat("x", model.AthleteNameMaxLen+1)
	_, err := svc.CreateAthleteV1(context.Background(), model.PostAthleteV1Request{
		LastName:  long,
		FirstName: "Ivan",
		BirthDate: model.DateOnly{Time: time.Date(2015, 3, 15, 0, 0, 0, 0, time.UTC)},
		Phone:     model.AthletePhone("+79001234567"),
	})
	require.ErrorIs(t, err, ErrAthleteValidation)
}

func TestAthleteService_GetAthletesV1_InvalidQuery(t *testing.T) {
	svc := NewAthleteService(&mockAthleteRepository{})
	_, err := svc.GetAthletesV1(context.Background(), model.GetAthletesV1Query{Limit: model.AthletesListMaxLimit + 1})
	require.ErrorIs(t, err, ErrAthleteListQuery)
}

func TestAthleteService_UpdateAthleteV1_Success(t *testing.T) {
	athleteID := int64(7)
	record := database.RootAthlete{
		ID:             athleteID,
		LastName:       "Petrov",
		FirstName:      "Petr",
		BirthDate:      time.Date(2012, 6, 1, 0, 0, 0, 0, time.UTC),
		Phone:          dbAthletePhone("+79001234567"),
		ActivityStatus: database.RootAthleteActivityStatusActive,
		CreatedAt:      time.Now().UTC(),
		UpdatedAt:      time.Now().UTC(),
	}

	mock := &mockAthleteRepository{
		updateAthleteV1Func: func(ctx context.Context, params database.UpdateAthleteV1Params) (database.RootAthlete, error) {
			require.Equal(t, athleteID, params.PID)
			require.Equal(t, "Petrov", params.PLastName)
			require.Equal(t, "active", params.PActivityStatus)
			return record, nil
		},
	}

	svc := NewAthleteService(mock)
	response, err := svc.UpdateAthleteV1(context.Background(), athleteID, model.PutAthleteV1Request{
		LastName:       "Petrov",
		FirstName:      "Petr",
		BirthDate:      model.DateOnly{Time: time.Date(2012, 6, 1, 0, 0, 0, 0, time.UTC)},
		Phone:          model.AthletePhone("+79001234567"),
		ActivityStatus: "active",
	})

	require.NoError(t, err)
	require.Equal(t, athleteID, response.ID)
	require.Equal(t, "active", response.ActivityStatus)
}

func TestAthleteService_UpdateAthleteV1_ActivityStatusInactive(t *testing.T) {
	athleteID := int64(7)
	record := database.RootAthlete{
		ID:             athleteID,
		LastName:       "Ivanov",
		FirstName:      "Ivan",
		BirthDate:      time.Date(2015, 3, 15, 0, 0, 0, 0, time.UTC),
		Phone:          dbAthletePhone("+79001234567"),
		ActivityStatus: database.RootAthleteActivityStatusInactive,
		CreatedAt:      time.Now().UTC(),
		UpdatedAt:      time.Now().UTC(),
	}

	mock := &mockAthleteRepository{
		updateAthleteV1Func: func(ctx context.Context, params database.UpdateAthleteV1Params) (database.RootAthlete, error) {
			require.Equal(t, "inactive", params.PActivityStatus)
			return record, nil
		},
	}

	svc := NewAthleteService(mock)
	response, err := svc.UpdateAthleteV1(context.Background(), athleteID, model.PutAthleteV1Request{
		LastName:       "Ivanov",
		FirstName:      "Ivan",
		BirthDate:      model.DateOnly{Time: time.Date(2015, 3, 15, 0, 0, 0, 0, time.UTC)},
		Phone:          model.AthletePhone("+79001234567"),
		ActivityStatus: "inactive",
	})

	require.NoError(t, err)
	require.Equal(t, "inactive", response.ActivityStatus)
}

func TestAthleteService_UpdateAthleteV1_NotFound(t *testing.T) {
	mock := &mockAthleteRepository{
		updateAthleteV1Func: func(ctx context.Context, params database.UpdateAthleteV1Params) (database.RootAthlete, error) {
			return database.RootAthlete{}, &pq.Error{Code: database.PgErrNoDataFound}
		},
	}

	svc := NewAthleteService(mock)
	_, err := svc.UpdateAthleteV1(context.Background(), 99, model.PutAthleteV1Request{
		LastName:       "Ivanov",
		FirstName:      "Ivan",
		BirthDate:      model.DateOnly{Time: time.Date(2015, 3, 15, 0, 0, 0, 0, time.UTC)},
		Phone:          model.AthletePhone("+79001234567"),
		ActivityStatus: "active",
	})

	require.ErrorIs(t, err, ErrAthleteNotFound)
}

func TestAthleteService_UpdateAthleteV1_PhoneConflict(t *testing.T) {
	mock := &mockAthleteRepository{
		updateAthleteV1Func: func(ctx context.Context, params database.UpdateAthleteV1Params) (database.RootAthlete, error) {
			return database.RootAthlete{}, &pq.Error{Code: database.PgErrUniqueViolation}
		},
	}

	svc := NewAthleteService(mock)
	_, err := svc.UpdateAthleteV1(context.Background(), 7, model.PutAthleteV1Request{
		LastName:       "Ivanov",
		FirstName:      "Ivan",
		BirthDate:      model.DateOnly{Time: time.Date(2015, 3, 15, 0, 0, 0, 0, time.UTC)},
		Phone:          model.AthletePhone("+79005554433"),
		ActivityStatus: "active",
	})

	require.ErrorIs(t, err, ErrAthletePhoneConflict)
}

func TestAthleteService_UpdateAthleteV1_ParentPartial(t *testing.T) {
	svc := NewAthleteService(&mockAthleteRepository{})
	parentLast := "Sidorov"
	_, err := svc.UpdateAthleteV1(context.Background(), 1, model.PutAthleteV1Request{
		LastName:       "Ivanov",
		FirstName:      "Ivan",
		BirthDate:      model.DateOnly{Time: time.Date(2015, 3, 15, 0, 0, 0, 0, time.UTC)},
		Phone:          model.AthletePhone("+79001234567"),
		ParentLastName: &parentLast,
		ActivityStatus: "active",
	})

	require.ErrorIs(t, err, ErrAthleteParentPartial)
}

func TestAthleteService_UpdateAthleteV1_Parent2Partial(t *testing.T) {
	svc := NewAthleteService(&mockAthleteRepository{})
	parent2Last := "Ivanova"
	_, err := svc.UpdateAthleteV1(context.Background(), 1, model.PutAthleteV1Request{
		LastName:        "Ivanov",
		FirstName:       "Ivan",
		BirthDate:       model.DateOnly{Time: time.Date(2015, 3, 15, 0, 0, 0, 0, time.UTC)},
		Phone:           model.AthletePhone("+79001234567"),
		Parent2LastName: &parent2Last,
		ActivityStatus:  "active",
	})

	require.ErrorIs(t, err, ErrAthleteParentPartial)
}

func TestAthleteService_GetAthletesV1_UsesMaxLimitWhenRequested(t *testing.T) {
	mock := &mockAthleteRepository{
		getAthletesV1Func: func(ctx context.Context, params database.GetAthletesV1Params) ([]database.GetAthletesV1Row, error) {
			require.Equal(t, int32(model.AthletesListMaxLimit), params.PLimit.Int32)
			return nil, nil
		},
		countAthletesV1Func: func(ctx context.Context, params database.CountAthletesV1Params) (int64, error) {
			return 0, nil
		},
	}
	svc := NewAthleteService(mock)
	response, err := svc.GetAthletesV1(context.Background(), model.GetAthletesV1Query{Limit: model.AthletesListMaxLimit})
	require.NoError(t, err)
	require.Equal(t, model.AthletesListMaxLimit, response.Limit)
}

func TestAthleteService_CreateAthleteV1_KyokushinQualification(t *testing.T) {
	code := "kyu_5"
	mock := &mockAthleteRepository{
		createAthleteV1Func: func(ctx context.Context, params database.CreateAthleteV1Params) (database.RootAthlete, error) {
			require.True(t, params.PKyokushinQualificationCode.Valid)
			require.Equal(t, "kyu_5", params.PKyokushinQualificationCode.String)
			return database.RootAthlete{
				ID: 1, LastName: "A", FirstName: "B",
				BirthDate: time.Date(2015, 1, 1, 0, 0, 0, 0, time.UTC),
				Phone:     dbAthletePhone("+79001234567"), ActivityStatus: database.RootAthleteActivityStatusActive,
				KyokushinQualificationCode: params.PKyokushinQualificationCode,
				CreatedAt:                  time.Now().UTC(), UpdatedAt: time.Now().UTC(),
			}, nil
		},
	}
	svc := NewAthleteService(mock)
	resp, err := svc.CreateAthleteV1(context.Background(), model.PostAthleteV1Request{
		LastName: "A", FirstName: "B",
		BirthDate: model.DateOnly{Time: time.Date(2015, 1, 1, 0, 0, 0, 0, time.UTC)},
		Phone:     model.AthletePhone("+79001234567"), KyokushinQualificationCode: &code,
	})
	require.NoError(t, err)
	require.NotNil(t, resp.KyokushinQualificationCode)
	require.Equal(t, "kyu_5", *resp.KyokushinQualificationCode)
}

func TestAthleteService_GetAthletesV1_IncludesKyokushinInList(t *testing.T) {
	row := sampleAthleteListRow()
	row.KyokushinQualificationCode = "dan_3"
	mock := &mockAthleteRepository{
		getAthletesV1Func: func(ctx context.Context, params database.GetAthletesV1Params) ([]database.GetAthletesV1Row, error) {
			return []database.GetAthletesV1Row{row}, nil
		},
		countAthletesV1Func: func(ctx context.Context, params database.CountAthletesV1Params) (int64, error) { return 1, nil },
	}
	svc := NewAthleteService(mock)
	resp, err := svc.GetAthletesV1(context.Background(), model.GetAthletesV1Query{})
	require.NoError(t, err)
	require.NotNil(t, resp.Athletes[0].KyokushinQualificationCode)
	require.Equal(t, "dan_3", *resp.Athletes[0].KyokushinQualificationCode)
}

func TestAthleteService_GetAthletesV1_TariffOverrideFilter(t *testing.T) {
	mock := &mockAthleteRepository{
		getAthletesV1Func: func(ctx context.Context, params database.GetAthletesV1Params) ([]database.GetAthletesV1Row, error) {
			require.True(t, params.PTariffOverride.Valid)
			require.Equal(t, database.RootTariffOverrideMultiplier, params.PTariffOverride.RootTariffOverride)
			return []database.GetAthletesV1Row{sampleAthleteListRow()}, nil
		},
		countAthletesV1Func: func(ctx context.Context, params database.CountAthletesV1Params) (int64, error) {
			require.True(t, params.PTariffOverride.Valid)
			require.Equal(t, database.RootTariffOverrideMultiplier, params.PTariffOverride.RootTariffOverride)
			return 1, nil
		},
	}
	svc := NewAthleteService(mock)
	resp, err := svc.GetAthletesV1(context.Background(), model.GetAthletesV1Query{TariffOverride: "multiplier"})
	require.NoError(t, err)
	require.Equal(t, int64(1), resp.Total)
	require.NotNil(t, resp.Athletes[0].BillingSummary)
	require.Equal(t, "Kids", resp.Athletes[0].BillingSummary.PricingGroupName)
	require.Equal(t, int64(450000), resp.Athletes[0].BillingSummary.UnitAmountCents)
}

func sampleAthleteListRow() database.GetAthletesV1Row {
	now := time.Now().UTC()
	return database.GetAthletesV1Row{
		ID:                    1,
		LastName:              "Ivanov",
		FirstName:             "Ivan",
		BirthDate:             time.Date(2015, 3, 15, 0, 0, 0, 0, time.UTC),
		Phone:                 "+79001234567",
		ActivityStatus:        database.RootAthleteActivityStatusActive,
		CreatedAt:             now,
		UpdatedAt:             now,
		BillingMode:           database.RootBillingModeMonthly,
		BillingModeNormalized: database.RootBillingModeMonthly,
		TariffOverride:        database.RootTariffOverrideInheritGroup,
		PricingGroupID:        12,
		PricingGroupName:      "Kids",
		UnitAmountCents:       450000,
		AmountLabel:           "per_month",
	}
}

func TestAthleteService_CreateAthleteV1_Parent1AndPassportIdentity(t *testing.T) {
	parentLast := "Sidorov"
	parentFirst := "Sergey"
	parentPhone := "+79161234567"
	parentBirth := model.DateOnly{Time: time.Date(1985, 2, 2, 0, 0, 0, 0, time.UTC)}
	kind := model.AthleteIdentityKindPassport
	series := "1234"
	number := "567890"
	unit := "123-456"
	issued := model.DateOnly{Time: time.Date(2016, 6, 1, 0, 0, 0, 0, time.UTC)}
	issuedBy := "ОВД"

	mock := &mockAthleteRepository{
		createAthleteV1Func: func(ctx context.Context, params database.CreateAthleteV1Params) (database.RootAthlete, error) {
			require.True(t, params.PParentLastName.Valid)
			require.True(t, params.PIdentityDocumentKind.Valid)
			require.Equal(t, model.AthleteIdentityKindPassport, params.PIdentityDocumentKind.String)
			require.True(t, params.PIdentityUnitCode.Valid)
			return database.RootAthlete{
				ID: 2, LastName: "Ivanov", FirstName: "Ivan",
				BirthDate: time.Date(2015, 1, 1, 0, 0, 0, 0, time.UTC), Phone: dbAthletePhone("+79001234567"),
				ActivityStatus: database.RootAthleteActivityStatusActive,
				CreatedAt:      time.Now().UTC(), UpdatedAt: time.Now().UTC(),
			}, nil
		},
	}
	svc := NewAthleteService(mock)
	_, err := svc.CreateAthleteV1(context.Background(), model.PostAthleteV1Request{
		LastName: "Ivanov", FirstName: "Ivan",
		BirthDate:      model.DateOnly{Time: time.Date(2015, 1, 1, 0, 0, 0, 0, time.UTC)},
		Phone:          model.AthletePhone("+79001234567"),
		ParentLastName: &parentLast, ParentFirstName: &parentFirst, ParentBirthDate: &parentBirth, ParentPhone: &parentPhone,
		IdentityDocumentKind: &kind, IdentitySeries: &series, IdentityNumber: &number,
		IdentityIssuedOn: &issued, IdentityIssuedBy: &issuedBy, IdentityUnitCode: &unit,
	})
	require.NoError(t, err)
}

func TestAthleteService_GetAthleteV1_MapsOptionalFields(t *testing.T) {
	now := time.Now().UTC()
	patronymic := "Ivanovich"
	parentPhone := "+79009998877"
	mock := &mockAthleteRepository{
		getAthleteV1Func: func(ctx context.Context, id int64) (database.RootAthlete, error) {
			return database.RootAthlete{
				ID: id, LastName: "Ivanov", FirstName: "Ivan",
				Patronymic: sql.NullString{String: patronymic, Valid: true},
				BirthDate:  time.Date(2014, 6, 1, 0, 0, 0, 0, time.UTC),
				Phone:      dbAthletePhone("+79001234567"), ActivityStatus: database.RootAthleteActivityStatusActive,
				ParentLastName:             sql.NullString{String: "Sidorov", Valid: true},
				ParentFirstName:            sql.NullString{String: "Sergey", Valid: true},
				ParentPhone:                sql.NullString{String: parentPhone, Valid: true},
				Note:                       sql.NullString{String: "note", Valid: true},
				IdentityDocumentKind:       sql.NullString{String: "passport", Valid: true},
				IdentitySeries:             sql.NullString{String: "1234", Valid: true},
				IdentityNumber:             sql.NullString{String: "567890", Valid: true},
				KyokushinQualificationCode: sql.NullString{String: "kyu_1", Valid: true},
				CreatedAt:                  now, UpdatedAt: now,
			}, nil
		},
	}
	svc := NewAthleteService(mock)
	resp, err := svc.GetAthleteV1(context.Background(), 11)
	require.NoError(t, err)
	require.NotNil(t, resp.Patronymic)
	require.NotNil(t, resp.ParentPhone)
	require.NotNil(t, resp.IdentityDocumentKind)
	require.NotNil(t, resp.KyokushinQualificationCode)
	require.Equal(t, "kyu_1", *resp.KyokushinQualificationCode)
}
