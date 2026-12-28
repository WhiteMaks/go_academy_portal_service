package service

import (
	"context"
	"database/sql"
	"errors"
	"testing"
	"time"

	"github.com/WhiteMaks/go_academy_portal_service/autogenerate/database"
	"github.com/WhiteMaks/go_academy_portal_service/internal/model"
	"github.com/lib/pq"
	"github.com/stretchr/testify/require"
)

func TestPaymentService_GetPaymentsOverviewV1_Segments(t *testing.T) {
	svc := NewPaymentService(&mockPaymentRepository{overviewRows: []database.GetPaymentsOverviewV1Row{
		{Segment: "sessions_low", AthleteID: 1, BillingMode: database.RootBillingModeMonthly},
		{Segment: "no_sessions", AthleteID: 2, BillingMode: database.RootBillingModeMonthly},
	}})
	resp, err := svc.GetPaymentsOverviewV1(context.Background(), model.GetPaymentsOverviewV1Query{})
	require.NoError(t, err)
	require.Len(t, resp.SessionsLow, 1)
	require.Len(t, resp.NoSessions, 1)
}

func TestPaymentService_GetPaymentsOverviewV1_NormalizesSessionPackage(t *testing.T) {
	svc := NewPaymentService(&mockPaymentRepository{overviewRows: []database.GetPaymentsOverviewV1Row{
		{Segment: "sessions_low", AthleteID: 4, BillingMode: database.RootBillingModeSessionPackage},
	}})
	resp, err := svc.GetPaymentsOverviewV1(context.Background(), model.GetPaymentsOverviewV1Query{})
	require.NoError(t, err)
	require.Len(t, resp.SessionsLow, 1)
	require.Equal(t, "single_session", resp.SessionsLow[0].BillingMode)
}

func TestPaymentService_GetPaymentsOverviewV1_PassesFilters(t *testing.T) {
	var captured database.GetPaymentsOverviewV1Params
	svc := NewPaymentService(&mockPaymentRepository{
		getPaymentsOverviewV1Func: func(ctx context.Context, params database.GetPaymentsOverviewV1Params) ([]database.GetPaymentsOverviewV1Row, error) {
			captured = params
			return nil, nil
		},
	})
	_, err := svc.GetPaymentsOverviewV1(context.Background(), model.GetPaymentsOverviewV1Query{
		Q:               "  ivan  ",
		BillingMode:     "monthly",
		IncludeInactive: true,
	})
	require.NoError(t, err)
	require.True(t, captured.PQ.Valid)
	require.Equal(t, "ivan", captured.PQ.String)
	require.True(t, captured.PBillingMode.Valid)
	require.Equal(t, database.RootBillingModeMonthly, captured.PBillingMode.RootBillingMode)
	require.True(t, captured.PIncludeInactive)
}

func TestPaymentService_RecordPaymentV1_Validation(t *testing.T) {
	svc := NewPaymentService(&mockPaymentRepository{})
	_, err := svc.RecordPaymentV1(context.Background(), model.PostPaymentRecordV1Request{
		AthleteID: 1, Kind: "monthly", AmountCents: 100, Method: "",
		PaidAt: model.DateOnly{Time: time.Date(2026, 1, 2, 0, 0, 0, 0, time.UTC)},
	})
	require.ErrorIs(t, err, ErrPaymentValidation)

	_, err = svc.RecordPaymentV1(context.Background(), model.PostPaymentRecordV1Request{
		AthleteID: 1, Kind: "monthly", AmountCents: 100, Method: "cash",
	})
	require.ErrorIs(t, err, ErrPaymentValidation)

	_, err = svc.RecordPaymentV1(context.Background(), model.PostPaymentRecordV1Request{
		AthleteID: 1, Kind: "monthly", AmountCents: 0, Method: "cash",
		PaidAt: model.DateOnly{Time: time.Date(2026, 1, 2, 0, 0, 0, 0, time.UTC)},
	})
	require.ErrorIs(t, err, ErrPaymentValidation)

	_, err = svc.RecordPaymentV1(context.Background(), model.PostPaymentRecordV1Request{
		AthleteID: 1, Kind: "sessions_purchase", AmountCents: 100, Method: "cash",
		PaidAt: model.DateOnly{Time: time.Date(2026, 1, 2, 0, 0, 0, 0, time.UTC)},
	})
	require.ErrorIs(t, err, ErrPaymentValidation)

	zero := int32(0)
	_, err = svc.RecordPaymentV1(context.Background(), model.PostPaymentRecordV1Request{
		AthleteID: 1, Kind: "adjustment", AmountCents: 0, Method: "cash", SessionsCount: &zero,
		PaidAt: model.DateOnly{Time: time.Date(2026, 1, 2, 0, 0, 0, 0, time.UTC)},
	})
	require.ErrorIs(t, err, ErrPaymentValidation)
}

func TestPaymentService_RecordPaymentV1_Success(t *testing.T) {
	paidAt := model.DateOnly{Time: time.Date(2026, 3, 1, 0, 0, 0, 0, time.UTC)}
	note := " paid "
	svc := NewPaymentService(&mockPaymentRepository{
		recordPaymentV1Func: func(ctx context.Context, params database.RecordPaymentV1Params) (database.RecordPaymentV1Row, error) {
			require.Equal(t, int64(10), params.PAthleteID)
			require.Equal(t, database.RootPaymentKindMonthly, params.PKind)
			require.Equal(t, int64(5000), params.PAmountCents)
			require.True(t, params.PNote.Valid)
			require.Equal(t, "paid", params.PNote.String)
			return database.RecordPaymentV1Row{
				ID:                     1,
				AthleteID:              10,
				Kind:                   database.RootPaymentKindMonthly,
				AmountCents:            5000,
				PaidAt:                 paidAt.Time,
				Method:                 database.RootPaymentMethodCash,
				SessionsRemainingAfter: 12,
				CreatedAt:              time.Now().UTC(),
			}, nil
		},
	})

	resp, err := svc.RecordPaymentV1(context.Background(), model.PostPaymentRecordV1Request{
		AthleteID: 10, Kind: "monthly", AmountCents: 5000, Method: "cash", PaidAt: paidAt, Note: &note,
	})
	require.NoError(t, err)
	require.Equal(t, int64(1), resp.ID)
	require.Equal(t, int32(12), resp.SessionsRemainingAfter)
}

func TestPaymentService_GetAthleteBillingV1_NotFound(t *testing.T) {
	svc := NewPaymentService(&mockPaymentRepository{
		getAthleteBillingV1Func: func(ctx context.Context, athleteID int64) (database.GetAthleteBillingV1Row, error) {
			return database.GetAthleteBillingV1Row{}, sql.ErrNoRows
		},
	})

	_, err := svc.GetAthleteBillingV1(context.Background(), 999, model.GetAthleteBillingV1Query{})
	require.ErrorIs(t, err, ErrAthleteNotFound)
}

func TestPaymentService_GetAthleteBillingV1_DefaultPaymentLimit(t *testing.T) {
	var paymentParams database.ListAthletePaymentRecordsTailV1Params
	now := time.Now().UTC()
	svc := NewPaymentService(&mockPaymentRepository{
		getAthleteBillingV1Func: func(ctx context.Context, athleteID int64) (database.GetAthleteBillingV1Row, error) {
			return database.GetAthleteBillingV1Row{AthleteID: 3, SessionsRemaining: 5}, nil
		},
		listAthletePaymentRecordsTailV1Func: func(ctx context.Context, params database.ListAthletePaymentRecordsTailV1Params) ([]database.ListAthletePaymentRecordsTailV1Row, error) {
			paymentParams = params
			return []database.ListAthletePaymentRecordsTailV1Row{
				{ID: 1, Kind: database.RootPaymentKindMonthly, AmountCents: 100, PaidAt: now, Method: database.RootPaymentMethodCash, CreatedAt: now},
			}, nil
		},
		listActiveAthleteSubscriptionsFunc: func(ctx context.Context, athleteID int64) ([]database.ListActiveAthleteSubscriptionsV1Row, error) {
			return []database.ListActiveAthleteSubscriptionsV1Row{
				{ID: 2, SubscriptionType: database.RootAthleteSubscriptionTypeMonthly, Status: database.RootAthleteSubscriptionStatusActive},
			}, nil
		},
	})

	resp, err := svc.GetAthleteBillingV1(context.Background(), 3, model.GetAthleteBillingV1Query{})
	require.NoError(t, err)
	require.Equal(t, int32(20), paymentParams.PLimit)
	require.Len(t, resp.PaymentRecords, 1)
	require.Len(t, resp.Subscriptions, 1)
	require.Equal(t, int32(5), resp.SessionsRemaining)
}

func TestPaymentService_GetAthleteBillingProfileV1_EnrichesGroupOptions(t *testing.T) {
	updated := time.Now().UTC()
	svc := NewPaymentService(&mockPaymentRepository{
		getAthleteBillingProfileV1Func: func(ctx context.Context, athleteID int64) (database.GetAthleteBillingProfileV1Row, error) {
			return database.GetAthleteBillingProfileV1Row{
				AthleteID:   athleteID,
				BillingMode: database.RootBillingModeMonthly,
				UpdatedAt:   updated,
			}, nil
		},
		listAthleteMemberGroupsV1Func: func(ctx context.Context, athleteID int64) ([]database.ListAthleteMemberGroupsV1Row, error) {
			return []database.ListAthleteMemberGroupsV1Row{
				{ID: 5, Name: "Judo"},
			}, nil
		},
	})

	resp, err := svc.GetAthleteBillingProfileV1(context.Background(), 1)
	require.NoError(t, err)
	require.Equal(t, int64(1), resp.AthleteID)
	require.Len(t, resp.PricingGroupOptions, 1)
	require.Equal(t, int64(5), resp.PricingGroupOptions[0].ID)
}

func TestPaymentService_PatchAthleteBillingProfileV1_Success(t *testing.T) {
	groupID := int64(8)
	monthly := int64(3000)
	mult := 1.5
	svc := NewPaymentService(&mockPaymentRepository{
		upsertAthleteBillingProfileV1Func: func(ctx context.Context, params database.UpsertAthleteBillingProfileV1Params) (database.UpsertAthleteBillingProfileV1Row, error) {
			require.Equal(t, int64(2), params.PAthleteID)
			require.True(t, params.PPricingGroupID.Valid)
			require.Equal(t, groupID, params.PPricingGroupID.Int64)
			require.True(t, params.PGroupPriceMultiplier.Valid)
			require.True(t, params.PRoundTariffToHundreds)
			return database.UpsertAthleteBillingProfileV1Row{
				AthleteID:             2,
				BillingMode:           params.PBillingMode,
				RoundTariffToHundreds: true,
				UpdatedAt:             time.Now().UTC(),
			}, nil
		},
	})

	resp, err := svc.PatchAthleteBillingProfileV1(context.Background(), 2, model.PatchAthleteBillingProfileV1Request{
		BillingMode:              "monthly",
		TariffOverride:           "inherit_group",
		PricingGroupID:           &groupID,
		MonthlyAmountCents:       &monthly,
		GroupPriceMultiplier:     &mult,
		TrainingAccessWhenInDebt: "deny",
		RoundTariffToHundreds:    true,
	})
	require.NoError(t, err)
	require.Equal(t, int64(2), resp.AthleteID)
	require.True(t, resp.RoundTariffToHundreds)
}

func TestPaymentService_GetGroupPricingV1_Success(t *testing.T) {
	effective := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	updated := time.Now().UTC()
	svc := NewPaymentService(&mockPaymentRepository{
		getGroupPricingV1Func: func(ctx context.Context, groupID int64) (database.GetGroupPricingV1Row, error) {
			return database.GetGroupPricingV1Row{
				GroupID:             9,
				MonthlyDefaultCents: 4000,
				SessionDefaultCents: 500,
				EffectiveFrom:       effective,
				UpdatedAt:           updated,
			}, nil
		},
	})

	resp, err := svc.GetGroupPricingV1(context.Background(), 9)
	require.NoError(t, err)
	require.Equal(t, int64(4000), resp.MonthlyDefaultCents)
}

func TestPaymentService_PutGroupPricingV1_Success(t *testing.T) {
	svc := NewPaymentService(&mockPaymentRepository{
		setGroupPricingV1Func: func(ctx context.Context, params database.SetGroupPricingV1Params) (database.SetGroupPricingV1Row, error) {
			require.Equal(t, int64(3), params.PGroupID)
			require.Equal(t, int64(1000), params.PMonthlyDefaultCents)
			return database.SetGroupPricingV1Row{GroupID: 3, MonthlyDefaultCents: 1000}, nil
		},
	})

	familyDiscount := int64(100_000)
	resp, err := svc.PutGroupPricingV1(context.Background(), 3, model.PutGroupPricingV1Request{
		MonthlyDefaultCents: 1000, SessionDefaultCents: 200, SessionsPerMonth: 12,
		FamilyDiscountCents: &familyDiscount,
	})
	require.NoError(t, err)
	require.Equal(t, int64(1000), resp.MonthlyDefaultCents)
}

func TestClassifyPaymentError(t *testing.T) {
	require.Nil(t, classifyPaymentError(context.Background(), nil))

	athleteErr := &pq.Error{Code: database.PgErrNoDataFound, Message: "athlete missing"}
	require.ErrorIs(t, classifyPaymentError(context.Background(), athleteErr), ErrAthleteNotFound)

	groupErr := &pq.Error{Code: database.PgErrNoDataFound, Message: "group missing"}
	require.ErrorIs(t, classifyPaymentError(context.Background(), groupErr), ErrGroupNotFound)

	otherNotFound := &pq.Error{Code: database.PgErrNoDataFound, Message: "wallet"}
	require.ErrorIs(t, classifyPaymentError(context.Background(), otherNotFound), ErrPaymentNotFound)

	validation := &pq.Error{Code: database.PgErrInvalidParameterValue, Message: "bad amount"}
	require.ErrorIs(t, classifyPaymentError(context.Background(), validation), ErrPaymentValidation)

	require.ErrorIs(t, classifyCancelLatestPaymentError(context.Background(), &pq.Error{Code: database.PgErrInvalidParameterValue}), ErrPaymentConflict)
	require.ErrorIs(t, classifyCancelLatestPaymentError(context.Background(), &pq.Error{Code: database.PgErrNoDataFound}), ErrAthleteNotFound)

	plain := errors.New("boom")
	require.ErrorIs(t, classifyPaymentError(context.Background(), plain), plain)
}

func TestMapGroupAttendanceSessionResponseWithWarnings(t *testing.T) {
	now := time.Now().UTC()
	session := database.GetTrainingSessionV1Row{
		ID: 9, GroupID: 1, OccurrenceDate: now,
	}
	warnings := []model.AttendanceWarningV1{{AthleteID: 2, Code: "debt", Message: "owe"}}
	resp := mapGroupAttendanceSessionResponseWithWarnings(session, nil, warnings)
	require.Equal(t, int64(9), resp.SessionID)
	require.Len(t, resp.Warnings, 1)

	empty := mapGroupAttendanceSessionResponseWithWarnings(session, nil, nil)
	require.Empty(t, empty.Warnings)
}

func TestParseUpsertAttendanceRows_MarksAndWarnings(t *testing.T) {
	now := time.Now().UTC()
	marks, warnings := parseUpsertAttendanceRows([]database.UpsertGroupAttendanceV1Row{
		{ItemType: "mark", AthleteID: 1, Status: "present", UpdatedAt: now},
		{ItemType: "warning", AthleteID: 2, WarningCode: "debt", WarningMessage: "owe"},
		{ItemType: "warning", AthleteID: 2, WarningCode: "debt", WarningMessage: "duplicate"},
		{ItemType: "mark", AthleteID: 3, Status: "  ", UpdatedAt: now},
	})
	require.Len(t, marks, 1)
	require.Equal(t, int64(1), marks[0].AthleteID)
	require.Len(t, warnings, 1)
	require.Equal(t, "debt", warnings[0].Code)
}
