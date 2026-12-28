package service

import (
	"context"

	"github.com/WhiteMaks/go_academy_portal_service/autogenerate/database"
)

type mockPaymentRepository struct {
	overviewRows []database.GetPaymentsOverviewV1Row

	getPaymentsOverviewV1Func           func(ctx context.Context, params database.GetPaymentsOverviewV1Params) ([]database.GetPaymentsOverviewV1Row, error)
	recordPaymentV1Func                 func(ctx context.Context, params database.RecordPaymentV1Params) (database.RecordPaymentV1Row, error)
	getAthleteBillingProfileV1Func      func(ctx context.Context, athleteID int64) (database.GetAthleteBillingProfileV1Row, error)
	upsertAthleteBillingProfileV1Func   func(ctx context.Context, params database.UpsertAthleteBillingProfileV1Params) (database.UpsertAthleteBillingProfileV1Row, error)
	getGroupPricingV1Func               func(ctx context.Context, groupID int64) (database.GetGroupPricingV1Row, error)
	setGroupPricingV1Func               func(ctx context.Context, params database.SetGroupPricingV1Params) (database.SetGroupPricingV1Row, error)
	getAthletePaymentAlertsV1Func       func(ctx context.Context, athleteIDs []int64) ([]database.GetAthletePaymentAlertsV1Row, error)
	getAthleteBillingV1Func             func(ctx context.Context, athleteID int64) (database.GetAthleteBillingV1Row, error)
	listAthletePaymentRecordsTailV1Func func(ctx context.Context, params database.ListAthletePaymentRecordsTailV1Params) ([]database.ListAthletePaymentRecordsTailV1Row, error)
	listActiveAthleteSubscriptionsFunc  func(ctx context.Context, athleteID int64) ([]database.ListActiveAthleteSubscriptionsV1Row, error)
	listAthleteBillingTimelineV1Func    func(ctx context.Context, params database.ListAthleteBillingTimelineV1Params) ([]database.ListAthleteBillingTimelineV1Row, error)
	listAthleteMemberGroupsV1Func       func(ctx context.Context, athleteID int64) ([]database.ListAthleteMemberGroupsV1Row, error)
}

func (m *mockPaymentRepository) GetPaymentsOverviewV1(ctx context.Context, params database.GetPaymentsOverviewV1Params) ([]database.GetPaymentsOverviewV1Row, error) {
	if m.getPaymentsOverviewV1Func != nil {
		return m.getPaymentsOverviewV1Func(ctx, params)
	}
	return m.overviewRows, nil
}

func (m *mockPaymentRepository) RecordPaymentV1(ctx context.Context, params database.RecordPaymentV1Params) (database.RecordPaymentV1Row, error) {
	if m.recordPaymentV1Func != nil {
		return m.recordPaymentV1Func(ctx, params)
	}
	return database.RecordPaymentV1Row{}, nil
}

func (m *mockPaymentRepository) GetAthleteBillingProfileV1(ctx context.Context, athleteID int64) (database.GetAthleteBillingProfileV1Row, error) {
	if m.getAthleteBillingProfileV1Func != nil {
		return m.getAthleteBillingProfileV1Func(ctx, athleteID)
	}
	return database.GetAthleteBillingProfileV1Row{AthleteID: athleteID}, nil
}

func (m *mockPaymentRepository) UpsertAthleteBillingProfileV1(ctx context.Context, params database.UpsertAthleteBillingProfileV1Params) (database.UpsertAthleteBillingProfileV1Row, error) {
	if m.upsertAthleteBillingProfileV1Func != nil {
		return m.upsertAthleteBillingProfileV1Func(ctx, params)
	}
	return database.UpsertAthleteBillingProfileV1Row{AthleteID: params.PAthleteID}, nil
}

func (m *mockPaymentRepository) GetGroupPricingV1(ctx context.Context, groupID int64) (database.GetGroupPricingV1Row, error) {
	if m.getGroupPricingV1Func != nil {
		return m.getGroupPricingV1Func(ctx, groupID)
	}
	return database.GetGroupPricingV1Row{GroupID: groupID}, nil
}

func (m *mockPaymentRepository) SetGroupPricingV1(ctx context.Context, params database.SetGroupPricingV1Params) (database.SetGroupPricingV1Row, error) {
	if m.setGroupPricingV1Func != nil {
		return m.setGroupPricingV1Func(ctx, params)
	}
	return database.SetGroupPricingV1Row{GroupID: params.PGroupID}, nil
}

func (m *mockPaymentRepository) GetAthletePaymentAlertsV1(ctx context.Context, athleteIDs []int64) ([]database.GetAthletePaymentAlertsV1Row, error) {
	if m.getAthletePaymentAlertsV1Func != nil {
		return m.getAthletePaymentAlertsV1Func(ctx, athleteIDs)
	}
	return nil, nil
}

func (m *mockPaymentRepository) GetAthleteBillingV1(ctx context.Context, athleteID int64) (database.GetAthleteBillingV1Row, error) {
	if m.getAthleteBillingV1Func != nil {
		return m.getAthleteBillingV1Func(ctx, athleteID)
	}
	return database.GetAthleteBillingV1Row{AthleteID: athleteID}, nil
}

func (m *mockPaymentRepository) ListAthletePaymentRecordsTailV1(ctx context.Context, params database.ListAthletePaymentRecordsTailV1Params) ([]database.ListAthletePaymentRecordsTailV1Row, error) {
	if m.listAthletePaymentRecordsTailV1Func != nil {
		return m.listAthletePaymentRecordsTailV1Func(ctx, params)
	}
	return nil, nil
}

func (m *mockPaymentRepository) ListActiveAthleteSubscriptionsV1(ctx context.Context, athleteID int64) ([]database.ListActiveAthleteSubscriptionsV1Row, error) {
	if m.listActiveAthleteSubscriptionsFunc != nil {
		return m.listActiveAthleteSubscriptionsFunc(ctx, athleteID)
	}
	return nil, nil
}

func (m *mockPaymentRepository) ListAthleteBillingTimelineV1(ctx context.Context, params database.ListAthleteBillingTimelineV1Params) ([]database.ListAthleteBillingTimelineV1Row, error) {
	if m.listAthleteBillingTimelineV1Func != nil {
		return m.listAthleteBillingTimelineV1Func(ctx, params)
	}
	return nil, nil
}

func (m *mockPaymentRepository) ListAthleteMemberGroupsV1(ctx context.Context, athleteID int64) ([]database.ListAthleteMemberGroupsV1Row, error) {
	if m.listAthleteMemberGroupsV1Func != nil {
		return m.listAthleteMemberGroupsV1Func(ctx, athleteID)
	}
	return nil, nil
}

func (m *mockPaymentRepository) GetAthleteFamilyContextV1(ctx context.Context, athleteID int64) (database.GetAthleteFamilyContextV1Row, error) {
	return database.GetAthleteFamilyContextV1Row{}, nil
}

func (m *mockPaymentRepository) ResolveFamilyMemberIdsV1(ctx context.Context, athleteID int64) (database.ResolveFamilyMemberIdsV1Row, error) {
	return database.ResolveFamilyMemberIdsV1Row{}, nil
}

func (m *mockPaymentRepository) ComputeFamilyMonthlyDueCentsV1(ctx context.Context, athleteID int64, months int32) (int64, error) {
	return 0, nil
}

func (m *mockPaymentRepository) IsFamilyPoolPaymentRecordV1(ctx context.Context, paymentRecordID int64) (bool, error) {
	return false, nil
}

func (m *mockPaymentRepository) CancelLatestAthletePaymentV1(ctx context.Context, athleteID int64) (database.CancelLatestAthletePaymentV1Row, error) {
	return database.CancelLatestAthletePaymentV1Row{AthleteID: athleteID}, nil
}
