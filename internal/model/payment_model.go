package model

import "time"

type GetPaymentsOverviewV1Query struct {
	Q               string `form:"q"`
	BillingMode     string `form:"billing_mode" binding:"omitempty,oneof=monthly single_session"`
	IncludeInactive bool   `form:"include_inactive"`
}

type PaymentOverviewAthleteV1 struct {
	AthleteID                int64     `json:"athlete_id"`
	LastName                 string    `json:"last_name"`
	FirstName                string    `json:"first_name"`
	Patronymic               *string   `json:"patronymic,omitempty"`
	PricingGroupID           *int64    `json:"pricing_group_id,omitempty"`
	PricingGroupName         *string   `json:"pricing_group_name,omitempty"`
	BillingMode              string    `json:"billing_mode"`
	BalanceCents             int64     `json:"balance_cents"`
	MonthlyValidUntil        *DateOnly `json:"monthly_valid_until,omitempty"`
	TrainingAccessWhenInDebt string    `json:"training_access_when_in_debt"`
	DaysUntilMonthlyEnd      *int32    `json:"days_until_monthly_end,omitempty"`
}

type GetPaymentsOverviewV1Response struct {
	NegativeBalance      []PaymentOverviewAthleteV1 `json:"negative_balance"`
	SubscriptionExpiring []PaymentOverviewAthleteV1 `json:"subscription_expiring"`
	NoCoverage           []PaymentOverviewAthleteV1 `json:"no_coverage"`
}

type PostPaymentRecordV1Request struct {
	AthleteID     int64    `json:"athlete_id" binding:"required,gt=0"`
	Kind          string   `json:"kind" binding:"required,oneof=monthly balance_top_up"`
	MonthsCount   *int32   `json:"months_count" binding:"omitempty,gt=0"`
	SessionsCount *int32   `json:"sessions_count" binding:"omitempty,gt=0"`
	AmountCents   int64    `json:"amount_cents" binding:"required,gt=0"`
	PaidAt        DateOnly `json:"paid_at" binding:"required"`
	Method        string   `json:"method" binding:"required,oneof=cash card transfer"`
	Note          *string  `json:"note"`
}

type PaymentRecordV1Response struct {
	ID                int64     `json:"id"`
	AthleteID         int64     `json:"athlete_id"`
	Kind              string    `json:"kind"`
	AmountCents       int64     `json:"amount_cents"`
	PaidAt            DateOnly  `json:"paid_at"`
	Method            string    `json:"method"`
	MonthsCount       *int32    `json:"months_count,omitempty"`
	SessionsCount     *int32    `json:"sessions_count,omitempty"`
	Note              *string   `json:"note,omitempty"`
	CreatedAt         time.Time `json:"created_at"`
	BalanceCentsAfter int64     `json:"balance_cents_after"`
	SubscriptionID    *int64    `json:"subscription_id,omitempty"`
}

type GetAthleteWalletV1Query struct {
	LedgerLimit int32 `form:"ledger_limit" binding:"omitempty,gte=1,lte=100"`
}

type WalletLedgerEntryV1 struct {
	ID                int64     `json:"id"`
	EntryKind         string    `json:"entry_kind"`
	AmountCents       int64     `json:"amount_cents"`
	BalanceAfterCents int64     `json:"balance_after_cents"`
	PaymentRecordID   *int64    `json:"payment_record_id,omitempty"`
	PaymentMethod     *string   `json:"payment_method,omitempty"`
	PaymentRecordKind *string   `json:"payment_record_kind,omitempty"`
	Note              *string   `json:"note,omitempty"`
	CreatedAt         time.Time `json:"created_at"`
}

type AthleteSubscriptionV1 struct {
	ID                int64     `json:"id"`
	SubscriptionType  string    `json:"subscription_type"`
	Status            string    `json:"status"`
	ValidFrom         *DateOnly `json:"valid_from,omitempty"`
	ValidUntil        *DateOnly `json:"valid_until,omitempty"`
	SessionsTotal     *int32    `json:"sessions_total,omitempty"`
	SessionsRemaining *int32    `json:"sessions_remaining,omitempty"`
	PaymentRecordID   *int64    `json:"payment_record_id,omitempty"`
	CreatedAt         time.Time `json:"created_at"`
	UpdatedAt         time.Time `json:"updated_at"`
}

type GetAthleteWalletV1Response struct {
	AthleteID        int64                   `json:"athlete_id"`
	BalanceCents     int64                   `json:"balance_cents"`
	LedgerTotalCount int64                   `json:"ledger_total_count"`
	Subscriptions    []AthleteSubscriptionV1 `json:"subscriptions"`
	Ledger           []WalletLedgerEntryV1   `json:"ledger"`
}

type AthletePricingGroupOptionV1 struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
}

type AthleteBillingProfileV1Response struct {
	AthleteID                int64                         `json:"athlete_id"`
	BillingMode              string                        `json:"billing_mode"`
	PricingGroupID           *int64                        `json:"pricing_group_id,omitempty"`
	TariffOverride           string                        `json:"tariff_override"`
	MonthlyAmountCents       *int64                        `json:"monthly_amount_cents,omitempty"`
	SessionAmountCents       *int64                        `json:"session_amount_cents,omitempty"`
	IsExempt                 bool                          `json:"is_exempt"`
	GroupPriceMultiplier     *float64                      `json:"group_price_multiplier,omitempty"`
	TrainingAccessWhenInDebt string                        `json:"training_access_when_in_debt"`
	PricingGroupOptions      []AthletePricingGroupOptionV1 `json:"pricing_group_options"`
	UpdatedAt                time.Time                     `json:"updated_at"`
}

type PatchAthleteBillingProfileV1Request struct {
	BillingMode              string   `json:"billing_mode" binding:"required,oneof=monthly single_session"`
	PricingGroupID           *int64   `json:"pricing_group_id" binding:"omitempty,gt=0"`
	TariffOverride           string   `json:"tariff_override" binding:"required,oneof=inherit_group exempt custom multiplier"`
	MonthlyAmountCents       *int64   `json:"monthly_amount_cents" binding:"omitempty,gte=0"`
	SessionAmountCents       *int64   `json:"session_amount_cents" binding:"omitempty,gte=0"`
	IsExempt                 bool     `json:"is_exempt"`
	GroupPriceMultiplier     *float64 `json:"group_price_multiplier" binding:"omitempty,gt=0"`
	TrainingAccessWhenInDebt string   `json:"training_access_when_in_debt" binding:"required,oneof=allow deny"`
}

type GroupPricingV1Response struct {
	GroupID             int64     `json:"group_id"`
	MonthlyDefaultCents int64     `json:"monthly_default_cents"`
	SessionDefaultCents int64     `json:"session_default_cents"`
	EffectiveFrom       DateOnly  `json:"effective_from"`
	UpdatedAt           time.Time `json:"updated_at"`
}

type PutGroupPricingV1Request struct {
	MonthlyDefaultCents int64     `json:"monthly_default_cents" binding:"gte=0"`
	SessionDefaultCents int64     `json:"session_default_cents" binding:"gte=0"`
	EffectiveFrom       *DateOnly `json:"effective_from"`
}

type AttendanceWarningV1 struct {
	AthleteID int64  `json:"athlete_id"`
	Code      string `json:"code"`
	Message   string `json:"message"`
}
