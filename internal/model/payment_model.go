package model

import "time"

type GetPaymentsOverviewV1Query struct {
	Q               string `form:"q"`
	BillingMode     string `form:"billing_mode" binding:"omitempty,oneof=monthly single_session"`
	IncludeInactive bool   `form:"include_inactive"`
}

type PaymentOverviewAthleteV1 struct {
	AthleteID                int64   `json:"athlete_id"`
	LastName                 string  `json:"last_name"`
	FirstName                string  `json:"first_name"`
	Patronymic               *string `json:"patronymic,omitempty"`
	PricingGroupID           *int64  `json:"pricing_group_id,omitempty"`
	PricingGroupName         *string `json:"pricing_group_name,omitempty"`
	BillingMode              string  `json:"billing_mode"`
	SessionsRemaining        int32   `json:"sessions_remaining"`
	TrainingAccessWhenInDebt string  `json:"training_access_when_in_debt"`
	ActiveBatchesCount       int32   `json:"active_batches_count"`
	ActivityStatus           string  `json:"activity_status"`
	HeadSubscriptionType     *string `json:"head_subscription_type,omitempty"`
	HeadSessionsRemaining    *int32  `json:"head_sessions_remaining,omitempty"`
	HeadSessionsTotal        *int32  `json:"head_sessions_total,omitempty"`
}

type GetPaymentsOverviewV1Response struct {
	SessionsLow []PaymentOverviewAthleteV1 `json:"sessions_low"`
	NoSessions  []PaymentOverviewAthleteV1 `json:"no_sessions"`
}

type PostPaymentRecordV1Request struct {
	AthleteID     int64    `json:"athlete_id" binding:"required,gt=0"`
	Kind          string   `json:"kind" binding:"required,oneof=monthly sessions_purchase adjustment"`
	MonthsCount   *int32   `json:"months_count" binding:"omitempty,gt=0"`
	SessionsCount *int32   `json:"sessions_count" binding:"omitempty"`
	AmountCents   int64    `json:"amount_cents" binding:"gte=0"`
	PaidAt        DateOnly `json:"paid_at" binding:"required"`
	Method        string   `json:"method" binding:"required,oneof=cash card transfer"`
	Note          *string  `json:"note"`
}

type PaymentRecordV1Response struct {
	ID                     int64     `json:"id"`
	AthleteID              int64     `json:"athlete_id"`
	Kind                   string    `json:"kind"`
	AmountCents            int64     `json:"amount_cents"`
	PaidAt                 DateOnly  `json:"paid_at"`
	Method                 string    `json:"method"`
	MonthsCount            *int32    `json:"months_count,omitempty"`
	SessionsCount          *int32    `json:"sessions_count,omitempty"`
	Note                   *string   `json:"note,omitempty"`
	CreatedAt              time.Time `json:"created_at"`
	SessionsRemainingAfter int32     `json:"sessions_remaining_after"`
	SubscriptionID         *int64    `json:"subscription_id,omitempty"`
}

type GetAthleteBillingV1Query struct {
	PaymentLimit int32 `form:"payment_limit" binding:"omitempty,gte=1,lte=100"`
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
	IsFamilyPool      bool      `json:"is_family_pool"`
	CreatedAt         time.Time `json:"created_at"`
	UpdatedAt         time.Time `json:"updated_at"`
}

type AthletePaymentRecordV1 struct {
	ID            int64     `json:"id"`
	Kind          string    `json:"kind"`
	AmountCents   int64     `json:"amount_cents"`
	PaidAt        DateOnly  `json:"paid_at"`
	Method        string    `json:"method"`
	MonthsCount   *int32    `json:"months_count,omitempty"`
	SessionsCount *int32    `json:"sessions_count,omitempty"`
	Note          *string   `json:"note,omitempty"`
	CreatedAt     time.Time `json:"created_at"`
}

type AthleteBillingActivityV1 struct {
	OccurredAt                    time.Time `json:"occurred_at"`
	Type                          string    `json:"type"`
	PaymentID                     *int64    `json:"payment_id,omitempty"`
	Kind                          string    `json:"kind,omitempty"`
	AmountCents                   *int64    `json:"amount_cents,omitempty"`
	PaidAt                        *DateOnly `json:"paid_at,omitempty"`
	Method                        string    `json:"method,omitempty"`
	MonthsCount                   *int32    `json:"months_count,omitempty"`
	SessionsCount                 *int32    `json:"sessions_count,omitempty"`
	Note                          *string   `json:"note,omitempty"`
	ChargeID                      *int64    `json:"charge_id,omitempty"`
	GroupID                       *int64    `json:"group_id,omitempty"`
	GroupName                     *string   `json:"group_name,omitempty"`
	SessionDate                   *DateOnly `json:"session_date,omitempty"`
	SessionsDelta                 *int32    `json:"sessions_delta,omitempty"`
	ChargeAthleteID               *int64    `json:"charge_athlete_id,omitempty"`
	ChargeAthleteFullName         *string   `json:"charge_athlete_full_name,omitempty"`
	AttendanceMarkAthleteID       *int64    `json:"attendance_mark_athlete_id,omitempty"`
	AttendanceMarkAthleteFullName *string   `json:"attendance_mark_athlete_full_name,omitempty"`
}

type GetAthleteBillingV1Response struct {
	AthleteID         int64                      `json:"athlete_id"`
	SessionsRemaining int32                      `json:"sessions_remaining"`
	Subscriptions     []AthleteSubscriptionV1    `json:"subscriptions"`
	PaymentRecords    []AthletePaymentRecordV1   `json:"payment_records"`
	Activity          []AthleteBillingActivityV1 `json:"activity"`
}

type CancelLatestAthletePaymentCancelledV1 struct {
	PaymentID     int64     `json:"payment_id"`
	Kind          string    `json:"kind"`
	SessionsDelta int32     `json:"sessions_delta"`
	OccurredAt    time.Time `json:"occurred_at"`
}

type CancelLatestAthletePaymentV1Response struct {
	AthleteID         int64                                 `json:"athlete_id"`
	SessionsRemaining int32                                 `json:"sessions_remaining"`
	Cancelled         CancelLatestAthletePaymentCancelledV1 `json:"cancelled"`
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
	RoundTariffToHundreds    bool                          `json:"round_tariff_to_hundreds"`
	PricingGroupOptions      []AthletePricingGroupOptionV1 `json:"pricing_group_options"`
	UpdatedAt                time.Time                     `json:"updated_at"`
}

type AthleteFamilyContextV1Response struct {
	MemberIDs           []int64 `json:"member_ids"`
	MemberCount         int32   `json:"member_count"`
	FamilyTariffActive  bool    `json:"family_tariff_active"`
	MonthlyPreviewCents int64   `json:"monthly_preview_cents"`
	MonthsCount         int32   `json:"months_count"`
	MonthlyDueCents     int64   `json:"monthly_due_cents"`
	MonthlyDefaultCents int64   `json:"monthly_default_cents"`
	FamilyDiscountCents int64   `json:"family_discount_cents"`
	SessionsPerMonth    int32   `json:"sessions_per_month"`
	SessionsEachMember  int32   `json:"sessions_each_member"`
}

type PatchAthleteBillingProfileV1Request struct {
	BillingMode              string   `json:"billing_mode" binding:"required,oneof=monthly single_session"`
	PricingGroupID           *int64   `json:"pricing_group_id" binding:"omitempty,gt=0"`
	TariffOverride           string   `json:"tariff_override" binding:"required,oneof=inherit_group exempt custom multiplier family"`
	MonthlyAmountCents       *int64   `json:"monthly_amount_cents" binding:"omitempty,gte=0"`
	SessionAmountCents       *int64   `json:"session_amount_cents" binding:"omitempty,gte=0"`
	IsExempt                 bool     `json:"is_exempt"`
	GroupPriceMultiplier     *float64 `json:"group_price_multiplier" binding:"omitempty,gt=0"`
	TrainingAccessWhenInDebt string   `json:"training_access_when_in_debt" binding:"required,oneof=allow deny"`
	RoundTariffToHundreds    bool     `json:"round_tariff_to_hundreds"`
}

type GroupPricingV1Response struct {
	GroupID             int64     `json:"group_id"`
	MonthlyDefaultCents int64     `json:"monthly_default_cents"`
	SessionDefaultCents int64     `json:"session_default_cents"`
	SessionsPerMonth    int32     `json:"sessions_per_month"`
	FamilyDiscountCents int64     `json:"family_discount_cents"`
	EffectiveFrom       DateOnly  `json:"effective_from"`
	UpdatedAt           time.Time `json:"updated_at"`
}

type PutGroupPricingV1Request struct {
	MonthlyDefaultCents int64     `json:"monthly_default_cents" binding:"gte=0"`
	SessionDefaultCents int64     `json:"session_default_cents" binding:"gte=0"`
	SessionsPerMonth    int32     `json:"sessions_per_month" binding:"required,gt=0"`
	FamilyDiscountCents *int64    `json:"family_discount_cents" binding:"required,gte=0"`
	EffectiveFrom       *DateOnly `json:"effective_from"`
}

type AttendanceWarningV1 struct {
	AthleteID int64  `json:"athlete_id"`
	Code      string `json:"code"`
	Message   string `json:"message"`
}
