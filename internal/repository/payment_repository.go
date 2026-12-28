package repository

import (
	"context"

	"github.com/WhiteMaks/go_academy_portal_service/autogenerate/database"
)

type PaymentRepository interface {
	GetPaymentsOverviewV1(ctx context.Context, params database.GetPaymentsOverviewV1Params) ([]database.GetPaymentsOverviewV1Row, error)
	RecordPaymentV1(ctx context.Context, params database.RecordPaymentV1Params) (database.RecordPaymentV1Row, error)
	GetAthleteBillingProfileV1(ctx context.Context, athleteID int64) (database.GetAthleteBillingProfileV1Row, error)
	UpsertAthleteBillingProfileV1(ctx context.Context, params database.UpsertAthleteBillingProfileV1Params) (database.UpsertAthleteBillingProfileV1Row, error)
	GetGroupPricingV1(ctx context.Context, groupID int64) (database.GetGroupPricingV1Row, error)
	SetGroupPricingV1(ctx context.Context, params database.SetGroupPricingV1Params) (database.SetGroupPricingV1Row, error)
	GetAthletePaymentAlertsV1(ctx context.Context, athleteIDs []int64) ([]database.GetAthletePaymentAlertsV1Row, error)
	GetAthleteBillingV1(ctx context.Context, athleteID int64) (database.GetAthleteBillingV1Row, error)
	ListAthletePaymentRecordsTailV1(ctx context.Context, params database.ListAthletePaymentRecordsTailV1Params) ([]database.ListAthletePaymentRecordsTailV1Row, error)
	ListActiveAthleteSubscriptionsV1(ctx context.Context, athleteID int64) ([]database.ListActiveAthleteSubscriptionsV1Row, error)
	ListAthleteBillingTimelineV1(ctx context.Context, params database.ListAthleteBillingTimelineV1Params) ([]database.ListAthleteBillingTimelineV1Row, error)
	ListAthleteMemberGroupsV1(ctx context.Context, athleteID int64) ([]database.ListAthleteMemberGroupsV1Row, error)
	GetAthleteFamilyContextV1(ctx context.Context, athleteID int64) (database.GetAthleteFamilyContextV1Row, error)
	ResolveFamilyMemberIdsV1(ctx context.Context, athleteID int64) (database.ResolveFamilyMemberIdsV1Row, error)
	ComputeFamilyMonthlyDueCentsV1(ctx context.Context, athleteID int64, months int32) (int64, error)
	IsFamilyPoolPaymentRecordV1(ctx context.Context, paymentRecordID int64) (bool, error)
	CancelLatestAthletePaymentV1(ctx context.Context, athleteID int64) (database.CancelLatestAthletePaymentV1Row, error)
}

type paymentRepository struct {
	store database.Store
}

func NewPaymentRepository(store database.Store) PaymentRepository {
	return &paymentRepository{store: store}
}

func (r *paymentRepository) GetPaymentsOverviewV1(ctx context.Context, params database.GetPaymentsOverviewV1Params) ([]database.GetPaymentsOverviewV1Row, error) {
	return r.store.GetPaymentsOverviewV1(ctx, params)
}

func (r *paymentRepository) RecordPaymentV1(ctx context.Context, params database.RecordPaymentV1Params) (database.RecordPaymentV1Row, error) {
	return r.store.RecordPaymentV1(ctx, params)
}

func (r *paymentRepository) GetAthleteBillingProfileV1(ctx context.Context, athleteID int64) (database.GetAthleteBillingProfileV1Row, error) {
	return r.store.GetAthleteBillingProfileV1(ctx, athleteID)
}

func (r *paymentRepository) UpsertAthleteBillingProfileV1(ctx context.Context, params database.UpsertAthleteBillingProfileV1Params) (database.UpsertAthleteBillingProfileV1Row, error) {
	return r.store.UpsertAthleteBillingProfileV1(ctx, params)
}

func (r *paymentRepository) GetGroupPricingV1(ctx context.Context, groupID int64) (database.GetGroupPricingV1Row, error) {
	return r.store.GetGroupPricingV1(ctx, groupID)
}

func (r *paymentRepository) SetGroupPricingV1(ctx context.Context, params database.SetGroupPricingV1Params) (database.SetGroupPricingV1Row, error) {
	return r.store.SetGroupPricingV1(ctx, params)
}

func (r *paymentRepository) GetAthletePaymentAlertsV1(ctx context.Context, athleteIDs []int64) ([]database.GetAthletePaymentAlertsV1Row, error) {
	return r.store.GetAthletePaymentAlertsV1(ctx, athleteIDs)
}

func (r *paymentRepository) GetAthleteBillingV1(ctx context.Context, athleteID int64) (database.GetAthleteBillingV1Row, error) {
	return r.store.GetAthleteBillingV1(ctx, athleteID)
}

func (r *paymentRepository) ListAthletePaymentRecordsTailV1(ctx context.Context, params database.ListAthletePaymentRecordsTailV1Params) ([]database.ListAthletePaymentRecordsTailV1Row, error) {
	return r.store.ListAthletePaymentRecordsTailV1(ctx, params)
}

func (r *paymentRepository) ListActiveAthleteSubscriptionsV1(ctx context.Context, athleteID int64) ([]database.ListActiveAthleteSubscriptionsV1Row, error) {
	return r.store.ListActiveAthleteSubscriptionsV1(ctx, athleteID)
}

func (r *paymentRepository) ListAthleteBillingTimelineV1(ctx context.Context, params database.ListAthleteBillingTimelineV1Params) ([]database.ListAthleteBillingTimelineV1Row, error) {
	return r.store.ListAthleteBillingTimelineV1(ctx, params)
}

func (r *paymentRepository) ListAthleteMemberGroupsV1(ctx context.Context, athleteID int64) ([]database.ListAthleteMemberGroupsV1Row, error) {
	return r.store.ListAthleteMemberGroupsV1(ctx, athleteID)
}

func (r *paymentRepository) GetAthleteFamilyContextV1(ctx context.Context, athleteID int64) (database.GetAthleteFamilyContextV1Row, error) {
	return r.store.GetAthleteFamilyContextV1(ctx, athleteID)
}

func (r *paymentRepository) ResolveFamilyMemberIdsV1(ctx context.Context, athleteID int64) (database.ResolveFamilyMemberIdsV1Row, error) {
	return r.store.ResolveFamilyMemberIdsV1(ctx, athleteID)
}

func (r *paymentRepository) ComputeFamilyMonthlyDueCentsV1(ctx context.Context, athleteID int64, months int32) (int64, error) {
	return r.store.ComputeFamilyMonthlyDueCentsV1(ctx, database.ComputeFamilyMonthlyDueCentsV1Params{
		PAthleteID: athleteID,
		PMonths:    months,
	})
}

func (r *paymentRepository) IsFamilyPoolPaymentRecordV1(ctx context.Context, paymentRecordID int64) (bool, error) {
	return r.store.IsFamilyPoolPaymentRecordV1(ctx, paymentRecordID)
}

func (r *paymentRepository) CancelLatestAthletePaymentV1(ctx context.Context, athleteID int64) (database.CancelLatestAthletePaymentV1Row, error) {
	return r.store.CancelLatestAthletePaymentV1(ctx, athleteID)
}
