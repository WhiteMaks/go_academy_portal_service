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
	GetAthleteWalletV1(ctx context.Context, params database.GetAthleteWalletV1Params) (database.GetAthleteWalletV1Row, error)
	GetWalletLedgerTailV1(ctx context.Context, params database.GetWalletLedgerTailV1Params) ([]database.GetWalletLedgerTailV1Row, error)
	CountWalletLedgerEntriesV1(ctx context.Context, athleteID int64) (int64, error)
	ListActiveAthleteSubscriptionsV1(ctx context.Context, athleteID int64) ([]database.ListActiveAthleteSubscriptionsV1Row, error)
	ListAthleteMemberGroupsV1(ctx context.Context, athleteID int64) ([]database.ListAthleteMemberGroupsV1Row, error)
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

func (r *paymentRepository) GetAthleteWalletV1(ctx context.Context, params database.GetAthleteWalletV1Params) (database.GetAthleteWalletV1Row, error) {
	return r.store.GetAthleteWalletV1(ctx, params)
}

func (r *paymentRepository) GetWalletLedgerTailV1(ctx context.Context, params database.GetWalletLedgerTailV1Params) ([]database.GetWalletLedgerTailV1Row, error) {
	return r.store.GetWalletLedgerTailV1(ctx, params)
}

func (r *paymentRepository) CountWalletLedgerEntriesV1(ctx context.Context, athleteID int64) (int64, error) {
	return r.store.CountWalletLedgerEntriesV1(ctx, athleteID)
}

func (r *paymentRepository) ListActiveAthleteSubscriptionsV1(ctx context.Context, athleteID int64) ([]database.ListActiveAthleteSubscriptionsV1Row, error) {
	return r.store.ListActiveAthleteSubscriptionsV1(ctx, athleteID)
}

func (r *paymentRepository) ListAthleteMemberGroupsV1(ctx context.Context, athleteID int64) ([]database.ListAthleteMemberGroupsV1Row, error) {
	return r.store.ListAthleteMemberGroupsV1(ctx, athleteID)
}
