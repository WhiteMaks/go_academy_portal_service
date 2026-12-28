package controller

import (
	"context"

	"github.com/WhiteMaks/go_academy_portal_service/internal/model"
)

type mockPaymentService struct {
	getPaymentsOverviewV1Func        func(ctx context.Context, query model.GetPaymentsOverviewV1Query) (model.GetPaymentsOverviewV1Response, error)
	recordPaymentV1Func              func(ctx context.Context, request model.PostPaymentRecordV1Request) (model.PaymentRecordV1Response, error)
	getAthleteBillingProfileV1Func   func(ctx context.Context, athleteID int64) (model.AthleteBillingProfileV1Response, error)
	getAthleteBillingProfileFunc     func(ctx context.Context, athleteID int64) (model.AthleteBillingProfileV1Response, error)
	patchAthleteBillingProfileV1Func func(ctx context.Context, athleteID int64, request model.PatchAthleteBillingProfileV1Request) (model.AthleteBillingProfileV1Response, error)
	patchAthleteBillingProfileFunc   func(ctx context.Context, athleteID int64, request model.PatchAthleteBillingProfileV1Request) (model.AthleteBillingProfileV1Response, error)
	getGroupPricingV1Func            func(ctx context.Context, groupID int64) (model.GroupPricingV1Response, error)
	putGroupPricingV1Func            func(ctx context.Context, groupID int64, request model.PutGroupPricingV1Request) (model.GroupPricingV1Response, error)
	getAthleteBillingV1Func          func(ctx context.Context, athleteID int64, query model.GetAthleteBillingV1Query) (model.GetAthleteBillingV1Response, error)
	getAthleteFamilyContextV1Func    func(ctx context.Context, athleteID int64, months int32) (model.AthleteFamilyContextV1Response, error)
	cancelLatestAthletePaymentV1Func func(ctx context.Context, athleteID int64) (model.CancelLatestAthletePaymentV1Response, error)
}

func (m *mockPaymentService) GetPaymentsOverviewV1(ctx context.Context, query model.GetPaymentsOverviewV1Query) (model.GetPaymentsOverviewV1Response, error) {
	if m.getPaymentsOverviewV1Func != nil {
		return m.getPaymentsOverviewV1Func(ctx, query)
	}
	return model.GetPaymentsOverviewV1Response{}, nil
}

func (m *mockPaymentService) RecordPaymentV1(ctx context.Context, request model.PostPaymentRecordV1Request) (model.PaymentRecordV1Response, error) {
	if m.recordPaymentV1Func != nil {
		return m.recordPaymentV1Func(ctx, request)
	}
	return model.PaymentRecordV1Response{}, nil
}

func (m *mockPaymentService) GetAthleteBillingProfileV1(ctx context.Context, athleteID int64) (model.AthleteBillingProfileV1Response, error) {
	if m.getAthleteBillingProfileV1Func != nil {
		return m.getAthleteBillingProfileV1Func(ctx, athleteID)
	}
	if m.getAthleteBillingProfileFunc != nil {
		return m.getAthleteBillingProfileFunc(ctx, athleteID)
	}
	return model.AthleteBillingProfileV1Response{AthleteID: athleteID}, nil
}

func (m *mockPaymentService) PatchAthleteBillingProfileV1(ctx context.Context, athleteID int64, request model.PatchAthleteBillingProfileV1Request) (model.AthleteBillingProfileV1Response, error) {
	if m.patchAthleteBillingProfileV1Func != nil {
		return m.patchAthleteBillingProfileV1Func(ctx, athleteID, request)
	}
	if m.patchAthleteBillingProfileFunc != nil {
		return m.patchAthleteBillingProfileFunc(ctx, athleteID, request)
	}
	return model.AthleteBillingProfileV1Response{AthleteID: athleteID}, nil
}

func (m *mockPaymentService) GetGroupPricingV1(ctx context.Context, groupID int64) (model.GroupPricingV1Response, error) {
	if m.getGroupPricingV1Func != nil {
		return m.getGroupPricingV1Func(ctx, groupID)
	}
	return model.GroupPricingV1Response{GroupID: groupID}, nil
}

func (m *mockPaymentService) PutGroupPricingV1(ctx context.Context, groupID int64, request model.PutGroupPricingV1Request) (model.GroupPricingV1Response, error) {
	if m.putGroupPricingV1Func != nil {
		return m.putGroupPricingV1Func(ctx, groupID, request)
	}
	return model.GroupPricingV1Response{GroupID: groupID}, nil
}

func (m *mockPaymentService) GetAthleteBillingV1(ctx context.Context, athleteID int64, query model.GetAthleteBillingV1Query) (model.GetAthleteBillingV1Response, error) {
	if m.getAthleteBillingV1Func != nil {
		return m.getAthleteBillingV1Func(ctx, athleteID, query)
	}
	return model.GetAthleteBillingV1Response{AthleteID: athleteID}, nil
}

func (m *mockPaymentService) GetAthleteFamilyContextV1(ctx context.Context, athleteID int64, months int32) (model.AthleteFamilyContextV1Response, error) {
	if m.getAthleteFamilyContextV1Func != nil {
		return m.getAthleteFamilyContextV1Func(ctx, athleteID, months)
	}
	return model.AthleteFamilyContextV1Response{}, nil
}

func (m *mockPaymentService) CancelLatestAthletePaymentV1(ctx context.Context, athleteID int64) (model.CancelLatestAthletePaymentV1Response, error) {
	if m.cancelLatestAthletePaymentV1Func != nil {
		return m.cancelLatestAthletePaymentV1Func(ctx, athleteID)
	}
	return model.CancelLatestAthletePaymentV1Response{AthleteID: athleteID}, nil
}
