package service

import (
	"context"
	"database/sql"
	"errors"
	"strconv"
	"strings"
	"time"

	"github.com/WhiteMaks/go_academy_portal_service/autogenerate/database"
	"github.com/WhiteMaks/go_academy_portal_service/internal/model"
	"github.com/WhiteMaks/go_academy_portal_service/internal/repository"
	"github.com/lib/pq"
)

var (
	ErrPaymentValidation = errors.New("payment validation failed")
	ErrPaymentConflict   = errors.New("payment conflict")
	ErrPaymentNotFound   = errors.New("payment resource not found")
)

type PaymentService interface {
	GetPaymentsOverviewV1(ctx context.Context, query model.GetPaymentsOverviewV1Query) (model.GetPaymentsOverviewV1Response, error)
	RecordPaymentV1(ctx context.Context, request model.PostPaymentRecordV1Request) (model.PaymentRecordV1Response, error)
	GetAthleteBillingProfileV1(ctx context.Context, athleteID int64) (model.AthleteBillingProfileV1Response, error)
	PatchAthleteBillingProfileV1(ctx context.Context, athleteID int64, request model.PatchAthleteBillingProfileV1Request) (model.AthleteBillingProfileV1Response, error)
	GetGroupPricingV1(ctx context.Context, groupID int64) (model.GroupPricingV1Response, error)
	PutGroupPricingV1(ctx context.Context, groupID int64, request model.PutGroupPricingV1Request) (model.GroupPricingV1Response, error)
	GetAthleteBillingV1(ctx context.Context, athleteID int64, query model.GetAthleteBillingV1Query) (model.GetAthleteBillingV1Response, error)
	GetAthleteFamilyContextV1(ctx context.Context, athleteID int64, months int32) (model.AthleteFamilyContextV1Response, error)
	CancelLatestAthletePaymentV1(ctx context.Context, athleteID int64) (model.CancelLatestAthletePaymentV1Response, error)
}

type paymentService struct {
	paymentRepository repository.PaymentRepository
}

func NewPaymentService(paymentRepository repository.PaymentRepository) PaymentService {
	return &paymentService{paymentRepository: paymentRepository}
}

func (s *paymentService) GetPaymentsOverviewV1(ctx context.Context, query model.GetPaymentsOverviewV1Query) (model.GetPaymentsOverviewV1Response, error) {
	ctx = WithOperation(ctx, "payment", "GetPaymentsOverviewV1")
	params := database.GetPaymentsOverviewV1Params{
		PIncludeInactive: query.IncludeInactive,
	}
	q := strings.TrimSpace(query.Q)
	if q != "" {
		params.PQ = sql.NullString{String: q, Valid: true}
	}
	mode := strings.TrimSpace(query.BillingMode)
	if mode != "" {
		params.PBillingMode = database.NullRootBillingMode{
			RootBillingMode: database.RootBillingMode(mode),
			Valid:           true,
		}
	}

	rows, err := s.paymentRepository.GetPaymentsOverviewV1(ctx, params)
	if err != nil {
		return model.GetPaymentsOverviewV1Response{}, classifyPaymentError(ctx, err)
	}

	resp := model.GetPaymentsOverviewV1Response{
		InDebt:      make([]model.PaymentOverviewAthleteV1, 0),
		SessionsLow: make([]model.PaymentOverviewAthleteV1, 0),
		NoSessions:  make([]model.PaymentOverviewAthleteV1, 0),
	}
	for _, row := range rows {
		item := mapPaymentOverviewRow(row)
		switch row.Segment {
		case "in_debt":
			resp.InDebt = append(resp.InDebt, item)
		case "no_sessions":
			resp.NoSessions = append(resp.NoSessions, item)
		default:
			resp.SessionsLow = append(resp.SessionsLow, item)
		}
	}
	return resp, nil
}

func (s *paymentService) GetAthleteBillingV1(ctx context.Context, athleteID int64, query model.GetAthleteBillingV1Query) (model.GetAthleteBillingV1Response, error) {
	ctx = WithOperation(ctx, "payment", "GetAthleteBillingV1")
	limit := query.PaymentLimit
	if limit <= 0 {
		limit = 20
	}

	summary, err := s.paymentRepository.GetAthleteBillingV1(ctx, athleteID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return model.GetAthleteBillingV1Response{}, ErrAthleteNotFound
		}
		return model.GetAthleteBillingV1Response{}, classifyPaymentError(ctx, err)
	}

	subRows, err := s.paymentRepository.ListActiveAthleteSubscriptionsV1(ctx, athleteID)
	if err != nil {
		return model.GetAthleteBillingV1Response{}, classifyPaymentError(ctx, err)
	}

	paymentRows, err := s.paymentRepository.ListAthletePaymentRecordsTailV1(ctx, database.ListAthletePaymentRecordsTailV1Params{
		PAthleteID: athleteID,
		PLimit:     limit,
	})
	if err != nil {
		return model.GetAthleteBillingV1Response{}, classifyPaymentError(ctx, err)
	}

	timelineRows, err := s.paymentRepository.ListAthleteBillingTimelineV1(ctx, database.ListAthleteBillingTimelineV1Params{
		PAthleteID: athleteID,
		PLimit:     limit,
	})
	if err != nil {
		return model.GetAthleteBillingV1Response{}, classifyPaymentError(ctx, err)
	}

	resp := model.GetAthleteBillingV1Response{
		AthleteID:         summary.AthleteID,
		SessionsRemaining: summary.SessionsRemaining,
		Subscriptions:     make([]model.AthleteSubscriptionV1, 0, len(subRows)),
		PaymentRecords:    make([]model.AthletePaymentRecordV1, 0, len(paymentRows)),
		Activity:          make([]model.AthleteBillingActivityV1, 0, len(timelineRows)),
	}
	for _, row := range subRows {
		sub := mapAthleteSubscriptionRow(row)
		if sub.PaymentRecordID != nil && *sub.PaymentRecordID > 0 {
			isPool, poolErr := s.paymentRepository.IsFamilyPoolPaymentRecordV1(ctx, *sub.PaymentRecordID)
			if poolErr != nil {
				return model.GetAthleteBillingV1Response{}, classifyPaymentError(ctx, poolErr)
			}
			sub.IsFamilyPool = isPool
		}
		resp.Subscriptions = append(resp.Subscriptions, sub)
	}
	for _, row := range paymentRows {
		resp.PaymentRecords = append(resp.PaymentRecords, mapAthletePaymentRecordRow(row))
	}
	for _, row := range timelineRows {
		resp.Activity = append(resp.Activity, mapAthleteBillingActivityRow(row))
	}
	return resp, nil
}

func (s *paymentService) RecordPaymentV1(ctx context.Context, request model.PostPaymentRecordV1Request) (model.PaymentRecordV1Response, error) {
	ctx = WithOperation(ctx, "payment", "RecordPaymentV1")
	if strings.TrimSpace(request.Method) == "" {
		return model.PaymentRecordV1Response{}, ErrPaymentValidation
	}
	if request.PaidAt.Time.IsZero() {
		return model.PaymentRecordV1Response{}, ErrPaymentValidation
	}
	if request.Kind == "sessions_purchase" && (request.SessionsCount == nil || *request.SessionsCount <= 0) {
		return model.PaymentRecordV1Response{}, ErrPaymentValidation
	}
	if request.Kind == "adjustment" && (request.SessionsCount == nil || *request.SessionsCount == 0) {
		return model.PaymentRecordV1Response{}, ErrPaymentValidation
	}
	if request.Kind != "adjustment" && request.AmountCents <= 0 {
		return model.PaymentRecordV1Response{}, ErrPaymentValidation
	}

	params := database.RecordPaymentV1Params{
		PAthleteID:   request.AthleteID,
		PKind:        database.RootPaymentKind(request.Kind),
		PAmountCents: request.AmountCents,
		PPaidAt:      dateOnlyToTime(request.PaidAt),
		PMethod:      database.RootPaymentMethod(request.Method),
	}
	if request.MonthsCount != nil {
		params.PMonthsCount = sql.NullInt32{Int32: *request.MonthsCount, Valid: true}
	}
	if request.SessionsCount != nil {
		params.PSessionsCount = sql.NullInt32{Int32: *request.SessionsCount, Valid: true}
	}
	if request.Note != nil {
		note := strings.TrimSpace(*request.Note)
		if note != "" {
			params.PNote = sql.NullString{String: note, Valid: true}
		}
	}

	row, err := s.paymentRepository.RecordPaymentV1(ctx, params)
	if err != nil {
		return model.PaymentRecordV1Response{}, classifyPaymentError(ctx, err)
	}
	return mapPaymentRecordRow(row), nil
}

func (s *paymentService) CancelLatestAthletePaymentV1(ctx context.Context, athleteID int64) (model.CancelLatestAthletePaymentV1Response, error) {
	ctx = WithOperation(ctx, "payment", "CancelLatestAthletePaymentV1")
	if athleteID <= 0 {
		return model.CancelLatestAthletePaymentV1Response{}, ErrPaymentValidation
	}
	row, err := s.paymentRepository.CancelLatestAthletePaymentV1(ctx, athleteID)
	if err != nil {
		return model.CancelLatestAthletePaymentV1Response{}, classifyCancelLatestPaymentError(ctx, err)
	}
	return model.CancelLatestAthletePaymentV1Response{
		AthleteID:         row.AthleteID,
		SessionsRemaining: row.SessionsRemaining,
		Cancelled: model.CancelLatestAthletePaymentCancelledV1{
			PaymentID:     row.CancelledPaymentID,
			Kind:          string(row.CancelledKind),
			SessionsDelta: row.SessionsDelta,
			OccurredAt:    row.OccurredAt,
		},
	}, nil
}

func (s *paymentService) GetAthleteFamilyContextV1(ctx context.Context, athleteID int64, months int32) (model.AthleteFamilyContextV1Response, error) {
	ctx = WithOperation(ctx, "payment", "GetAthleteFamilyContextV1")
	if months <= 0 {
		months = 1
	}
	row, err := s.paymentRepository.GetAthleteFamilyContextV1(ctx, athleteID)
	if err != nil {
		return model.AthleteFamilyContextV1Response{}, classifyPaymentError(ctx, err)
	}
	resolve, err := s.paymentRepository.ResolveFamilyMemberIdsV1(ctx, athleteID)
	if err != nil {
		return model.AthleteFamilyContextV1Response{}, classifyPaymentError(ctx, err)
	}
	resp := model.AthleteFamilyContextV1Response{
		MemberIDs:           row.MemberIds,
		MemberCount:         row.MemberCount,
		FamilyTariffActive:  row.FamilyTariffActive,
		MonthlyPreviewCents: row.MonthlyPreviewCents,
		MonthsCount:         months,
		MonthlyDefaultCents: resolve.MonthlyDefaultCents,
		FamilyDiscountCents: resolve.FamilyDiscountCents,
		SessionsPerMonth:    resolve.SessionsPerMonth,
	}
	if row.FamilyTariffActive {
		due, computeErr := s.paymentRepository.ComputeFamilyMonthlyDueCentsV1(ctx, athleteID, months)
		if computeErr == nil {
			resp.MonthlyDueCents = due
		}
	}
	if resolve.MemberCount > 0 && resolve.SessionsPerMonth > 0 {
		resp.SessionsEachMember = resolve.MemberCount * resolve.SessionsPerMonth * months
	}
	return resp, nil
}

func (s *paymentService) GetAthleteBillingProfileV1(ctx context.Context, athleteID int64) (model.AthleteBillingProfileV1Response, error) {
	ctx = WithOperation(ctx, "payment", "GetAthleteBillingProfileV1")
	row, err := s.paymentRepository.GetAthleteBillingProfileV1(ctx, athleteID)
	if err != nil {
		return model.AthleteBillingProfileV1Response{}, classifyPaymentError(ctx, err)
	}
	resp := mapAthleteBillingProfileRow(row)
	resp, err = s.enrichBillingProfileGroupOptions(ctx, athleteID, resp)
	if err != nil {
		return model.AthleteBillingProfileV1Response{}, classifyPaymentError(ctx, err)
	}
	return resp, nil
}

func (s *paymentService) PatchAthleteBillingProfileV1(ctx context.Context, athleteID int64, request model.PatchAthleteBillingProfileV1Request) (model.AthleteBillingProfileV1Response, error) {
	ctx = WithOperation(ctx, "payment", "PatchAthleteBillingProfileV1")
	params := database.UpsertAthleteBillingProfileV1Params{
		PAthleteID:             athleteID,
		PBillingMode:           database.RootBillingMode(request.BillingMode),
		PTariffOverride:        database.RootTariffOverride(request.TariffOverride),
		PIsExempt:              request.IsExempt,
		PRoundTariffToHundreds: request.RoundTariffToHundreds,
	}
	if request.PricingGroupID != nil {
		params.PPricingGroupID = sql.NullInt64{Int64: *request.PricingGroupID, Valid: true}
	}
	if request.MonthlyAmountCents != nil {
		params.PMonthlyAmountCents = sql.NullInt64{Int64: *request.MonthlyAmountCents, Valid: true}
	}
	if request.SessionAmountCents != nil {
		params.PSessionAmountCents = sql.NullInt64{Int64: *request.SessionAmountCents, Valid: true}
	}
	if request.GroupPriceMultiplier != nil {
		params.PGroupPriceMultiplier = sql.NullString{
			String: strconv.FormatFloat(*request.GroupPriceMultiplier, 'f', -1, 64),
			Valid:  true,
		}
	}

	row, err := s.paymentRepository.UpsertAthleteBillingProfileV1(ctx, params)
	if err != nil {
		return model.AthleteBillingProfileV1Response{}, classifyPaymentError(ctx, err)
	}
	resp := mapUpsertAthleteBillingProfileRow(row)
	resp, err = s.enrichBillingProfileGroupOptions(ctx, athleteID, resp)
	if err != nil {
		return model.AthleteBillingProfileV1Response{}, classifyPaymentError(ctx, err)
	}
	return resp, nil
}

func (s *paymentService) enrichBillingProfileGroupOptions(
	ctx context.Context,
	athleteID int64,
	resp model.AthleteBillingProfileV1Response,
) (model.AthleteBillingProfileV1Response, error) {
	rows, err := s.paymentRepository.ListAthleteMemberGroupsV1(ctx, athleteID)
	if err != nil {
		return model.AthleteBillingProfileV1Response{}, err
	}
	resp.PricingGroupOptions = make([]model.AthletePricingGroupOptionV1, 0, len(rows))
	for _, row := range rows {
		resp.PricingGroupOptions = append(resp.PricingGroupOptions, model.AthletePricingGroupOptionV1{
			ID:   row.ID,
			Name: row.Name,
		})
	}
	return resp, nil
}

func (s *paymentService) GetGroupPricingV1(ctx context.Context, groupID int64) (model.GroupPricingV1Response, error) {
	ctx = WithOperation(ctx, "payment", "GetGroupPricingV1")
	row, err := s.paymentRepository.GetGroupPricingV1(ctx, groupID)
	if err != nil {
		return model.GroupPricingV1Response{}, classifyPaymentError(ctx, err)
	}
	return mapGroupPricingRow(row), nil
}

func (s *paymentService) PutGroupPricingV1(ctx context.Context, groupID int64, request model.PutGroupPricingV1Request) (model.GroupPricingV1Response, error) {
	ctx = WithOperation(ctx, "payment", "PutGroupPricingV1")
	params := database.SetGroupPricingV1Params{
		PGroupID:             groupID,
		PMonthlyDefaultCents: request.MonthlyDefaultCents,
		PSessionDefaultCents: request.SessionDefaultCents,
		PSessionsPerMonth:    request.SessionsPerMonth,
		PFamilyDiscountCents: *request.FamilyDiscountCents,
	}
	if request.EffectiveFrom != nil && !request.EffectiveFrom.Time.IsZero() {
		params.PEffectiveFrom = sql.NullTime{Time: dateOnlyToTime(*request.EffectiveFrom), Valid: true}
	}

	row, err := s.paymentRepository.SetGroupPricingV1(ctx, params)
	if err != nil {
		return model.GroupPricingV1Response{}, classifyPaymentError(ctx, err)
	}
	return mapSetGroupPricingRow(row), nil
}

func normalizeBillingMode(mode string) string {
	if mode == "session_package" {
		return "single_session"
	}
	return mode
}

func mapPaymentOverviewRow(row database.GetPaymentsOverviewV1Row) model.PaymentOverviewAthleteV1 {
	item := model.PaymentOverviewAthleteV1{
		AthleteID:          row.AthleteID,
		LastName:           row.LastName,
		FirstName:          row.FirstName,
		BillingMode:        normalizeBillingMode(string(row.BillingMode)),
		SessionsRemaining:  row.SessionsRemaining,
		ActiveBatchesCount: row.ActiveBatchesCount,
		ActivityStatus:     string(row.ActivityStatus),
	}
	if row.ActiveBatchesCount > 0 && row.HeadSessionsTotal > 0 {
		t := string(row.HeadSubscriptionType)
		item.HeadSubscriptionType = &t
		rem := row.HeadSessionsRemaining
		total := row.HeadSessionsTotal
		item.HeadSessionsRemaining = &rem
		item.HeadSessionsTotal = &total
	}
	if strings.TrimSpace(row.Patronymic) != "" {
		p := row.Patronymic
		item.Patronymic = &p
	}
	if row.PricingGroupID > 0 {
		id := row.PricingGroupID
		item.PricingGroupID = &id
	}
	if strings.TrimSpace(row.PricingGroupName) != "" {
		n := row.PricingGroupName
		item.PricingGroupName = &n
	}
	return item
}

func mapAthleteBillingActivityRow(row database.ListAthleteBillingTimelineV1Row) model.AthleteBillingActivityV1 {
	act := model.AthleteBillingActivityV1{
		OccurredAt: row.OccurredAt,
		Type:       row.EntryType,
	}
	switch row.EntryType {
	case "payment":
		if row.PaymentID > 0 {
			id := row.PaymentID
			act.PaymentID = &id
		}
		act.Kind = row.PaymentKind
		if row.AmountCents >= 0 {
			amt := row.AmountCents
			act.AmountCents = &amt
		}
		if !row.PaidAt.IsZero() {
			d := model.DateOnly{Time: row.PaidAt}
			act.PaidAt = &d
		}
		if strings.TrimSpace(row.Method) != "" {
			act.Method = row.Method
		}
		if row.MonthsCount > 0 {
			v := row.MonthsCount
			act.MonthsCount = &v
		}
		if row.SessionsCount != 0 {
			v := row.SessionsCount
			act.SessionsCount = &v
		}
		if strings.TrimSpace(row.Note) != "" {
			n := row.Note
			act.Note = &n
		}
	case "session_debit":
		if row.ChargeID > 0 {
			id := row.ChargeID
			act.ChargeID = &id
		}
		if row.GroupID > 0 {
			id := row.GroupID
			act.GroupID = &id
		}
		if strings.TrimSpace(row.GroupName) != "" {
			n := row.GroupName
			act.GroupName = &n
		}
		if !row.SessionDate.IsZero() {
			d := model.DateOnly{Time: row.SessionDate}
			act.SessionDate = &d
		}
		if row.SessionsDelta != 0 {
			v := row.SessionsDelta
			act.SessionsDelta = &v
		}
		if row.ChargeAthleteID > 0 {
			id := row.ChargeAthleteID
			act.ChargeAthleteID = &id
		}
		if strings.TrimSpace(row.ChargeAthleteFullName) != "" {
			n := row.ChargeAthleteFullName
			act.ChargeAthleteFullName = &n
		}
		if row.AttendanceMarkAthleteID > 0 {
			id := row.AttendanceMarkAthleteID
			act.AttendanceMarkAthleteID = &id
		}
		if strings.TrimSpace(row.AttendanceMarkAthleteFullName) != "" {
			n := row.AttendanceMarkAthleteFullName
			act.AttendanceMarkAthleteFullName = &n
		}
		act.IsDebtCharge = row.IsDebtCharge
		bal := row.SessionsBalanceAfter
		act.SessionsBalanceAfter = &bal
	}
	if row.EntryType == "payment" {
		bal := row.SessionsBalanceAfter
		act.SessionsBalanceAfter = &bal
	}
	return act
}

func mapAthletePaymentRecordRow(row database.ListAthletePaymentRecordsTailV1Row) model.AthletePaymentRecordV1 {
	rec := model.AthletePaymentRecordV1{
		ID:          row.ID,
		Kind:        string(row.Kind),
		AmountCents: row.AmountCents,
		PaidAt:      model.DateOnly{Time: row.PaidAt},
		Method:      string(row.Method),
		CreatedAt:   row.CreatedAt,
	}
	if row.MonthsCount > 0 {
		v := row.MonthsCount
		rec.MonthsCount = &v
	}
	if row.SessionsCount != 0 {
		v := row.SessionsCount
		rec.SessionsCount = &v
	}
	if strings.TrimSpace(row.Note) != "" {
		n := row.Note
		rec.Note = &n
	}
	return rec
}

func mapAthleteSubscriptionRow(row database.ListActiveAthleteSubscriptionsV1Row) model.AthleteSubscriptionV1 {
	sub := model.AthleteSubscriptionV1{
		ID:               row.ID,
		SubscriptionType: string(row.SubscriptionType),
		Status:           string(row.Status),
		CreatedAt:        row.CreatedAt,
		UpdatedAt:        row.UpdatedAt,
	}
	if !row.ValidFrom.IsZero() {
		d := model.DateOnly{Time: row.ValidFrom}
		sub.ValidFrom = &d
	}
	if !row.ValidUntil.IsZero() {
		d := model.DateOnly{Time: row.ValidUntil}
		sub.ValidUntil = &d
	}
	if row.SessionsTotal > 0 {
		v := row.SessionsTotal
		sub.SessionsTotal = &v
	}
	if row.SessionsRemaining >= 0 && row.SessionsTotal > 0 {
		v := row.SessionsRemaining
		sub.SessionsRemaining = &v
	}
	if row.PaymentRecordID > 0 {
		id := row.PaymentRecordID
		sub.PaymentRecordID = &id
	}
	return sub
}

func mapPaymentRecordRow(row database.RecordPaymentV1Row) model.PaymentRecordV1Response {
	resp := model.PaymentRecordV1Response{
		ID:          row.ID,
		AthleteID:   row.AthleteID,
		Kind:        string(row.Kind),
		AmountCents: row.AmountCents,
		PaidAt:      model.DateOnly{Time: row.PaidAt},
		Method:      string(row.Method),
		CreatedAt:   row.CreatedAt,
	}
	if row.MonthsCount > 0 {
		v := row.MonthsCount
		resp.MonthsCount = &v
	}
	if row.SessionsCount > 0 {
		v := row.SessionsCount
		resp.SessionsCount = &v
	}
	if strings.TrimSpace(row.Note) != "" {
		n := row.Note
		resp.Note = &n
	}
	resp.SessionsRemainingAfter = row.SessionsRemainingAfter
	if row.SubscriptionID > 0 {
		id := row.SubscriptionID
		resp.SubscriptionID = &id
	}
	return resp
}

func mapAthleteBillingProfileRow(row database.GetAthleteBillingProfileV1Row) model.AthleteBillingProfileV1Response {
	return mapBillingProfileCommon(
		row.AthleteID,
		string(row.BillingMode),
		nullInt64FromZero(row.PricingGroupID),
		string(row.TariffOverride),
		nullInt64FromZero(row.MonthlyAmountCents),
		nullInt64FromZero(row.SessionAmountCents),
		row.IsExempt,
		nullStringFromEmpty(row.GroupPriceMultiplier),
		row.RoundTariffToHundreds,
		row.UpdatedAt,
	)
}

func mapUpsertAthleteBillingProfileRow(row database.UpsertAthleteBillingProfileV1Row) model.AthleteBillingProfileV1Response {
	return mapBillingProfileCommon(
		row.AthleteID,
		string(row.BillingMode),
		nullInt64FromZero(row.PricingGroupID),
		string(row.TariffOverride),
		nullInt64FromZero(row.MonthlyAmountCents),
		nullInt64FromZero(row.SessionAmountCents),
		row.IsExempt,
		nullStringFromEmpty(row.GroupPriceMultiplier),
		row.RoundTariffToHundreds,
		row.UpdatedAt,
	)
}

func nullInt64FromZero(v int64) sql.NullInt64 {
	if v <= 0 {
		return sql.NullInt64{}
	}
	return sql.NullInt64{Int64: v, Valid: true}
}

func nullStringFromEmpty(v string) sql.NullString {
	v = strings.TrimSpace(v)
	if v == "" {
		return sql.NullString{}
	}
	return sql.NullString{String: v, Valid: true}
}

func mapBillingProfileCommon(
	athleteID int64,
	billingMode string,
	pricingGroupID sql.NullInt64,
	tariffOverride string,
	monthlyCents sql.NullInt64,
	sessionCents sql.NullInt64,
	isExempt bool,
	multiplier sql.NullString,
	roundTariffToHundreds bool,
	updatedAt time.Time,
) model.AthleteBillingProfileV1Response {
	resp := model.AthleteBillingProfileV1Response{
		AthleteID:             athleteID,
		BillingMode:           normalizeBillingMode(billingMode),
		TariffOverride:        tariffOverride,
		IsExempt:              isExempt,
		RoundTariffToHundreds: roundTariffToHundreds,
		UpdatedAt:             updatedAt,
	}
	if pricingGroupID.Valid && pricingGroupID.Int64 > 0 {
		id := pricingGroupID.Int64
		resp.PricingGroupID = &id
	}
	if monthlyCents.Valid && monthlyCents.Int64 > 0 {
		v := monthlyCents.Int64
		resp.MonthlyAmountCents = &v
	}
	if sessionCents.Valid && sessionCents.Int64 > 0 {
		v := sessionCents.Int64
		resp.SessionAmountCents = &v
	}
	if multiplier.Valid && strings.TrimSpace(multiplier.String) != "" {
		if v, err := strconv.ParseFloat(multiplier.String, 64); err == nil {
			resp.GroupPriceMultiplier = &v
		}
	}
	return resp
}

func mapGroupPricingRow(row database.GetGroupPricingV1Row) model.GroupPricingV1Response {
	return mapGroupPricingCommon(
		row.GroupID, row.MonthlyDefaultCents, row.SessionDefaultCents, row.FamilyDiscountCents,
		row.SessionsPerMonth, row.EffectiveFrom, row.UpdatedAt,
	)
}

func mapSetGroupPricingRow(row database.SetGroupPricingV1Row) model.GroupPricingV1Response {
	return mapGroupPricingCommon(
		row.GroupID, row.MonthlyDefaultCents, row.SessionDefaultCents, row.FamilyDiscountCents,
		row.SessionsPerMonth, row.EffectiveFrom, row.UpdatedAt,
	)
}

func mapGroupPricingCommon(
	groupID, monthly, session, familyDiscount int64,
	sessionsPerMonth int32,
	effectiveFrom time.Time,
	updatedAt time.Time,
) model.GroupPricingV1Response {
	return model.GroupPricingV1Response{
		GroupID:             groupID,
		MonthlyDefaultCents: monthly,
		SessionDefaultCents: session,
		SessionsPerMonth:    sessionsPerMonth,
		FamilyDiscountCents: familyDiscount,
		EffectiveFrom:       model.DateOnly{Time: effectiveFrom},
		UpdatedAt:           updatedAt,
	}
}

func classifyPaymentError(ctx context.Context, err error) error {
	if err == nil {
		return nil
	}
	var pqErr *pq.Error
	if errors.As(err, &pqErr) {
		switch pqErr.Code {
		case database.PgErrNoDataFound:
			lower := strings.ToLower(pqErr.Message)
			if strings.Contains(lower, "athlete") {
				return ErrAthleteNotFound
			}
			if strings.Contains(lower, "group") {
				return ErrGroupNotFound
			}
			return ErrPaymentNotFound
		case database.PgErrInvalidParameterValue:
			return ErrPaymentValidation
		}
	}
	LogUnexpectedServiceError(ctx, "payment", err)
	return err
}

func classifyCancelLatestPaymentError(ctx context.Context, err error) error {
	if err == nil {
		return nil
	}
	var pqErr *pq.Error
	if errors.As(err, &pqErr) {
		switch pqErr.Code {
		case database.PgErrNoDataFound:
			return ErrAthleteNotFound
		case database.PgErrInvalidParameterValue:
			return ErrPaymentConflict
		}
	}
	LogUnexpectedServiceError(ctx, "payment", err)
	return err
}

func parseUpsertAttendanceRows(rows []database.UpsertGroupAttendanceV1Row) ([]model.AttendanceMarkResponseV1, []model.AttendanceWarningV1) {
	marks := make([]model.AttendanceMarkResponseV1, 0, len(rows))
	warnings := make([]model.AttendanceWarningV1, 0)
	seenWarn := make(map[int64]struct{})
	for _, row := range rows {
		switch row.ItemType {
		case "warning":
			if _, ok := seenWarn[row.AthleteID]; ok {
				continue
			}
			seenWarn[row.AthleteID] = struct{}{}
			w := model.AttendanceWarningV1{
				AthleteID: row.AthleteID,
				Code:      row.WarningCode,
				Message:   row.WarningMessage,
			}
			v := row.ProjectedRemaining
			w.ProjectedRemaining = &v
			warnings = append(warnings, w)
		default:
			if strings.TrimSpace(row.Status) == "" {
				continue
			}
			marks = append(marks, mapAttendanceMarkRow(row.AthleteID, database.RootAttendanceStatus(row.Status), row.UpdatedAt))
		}
	}
	return marks, warnings
}

func mapGroupAttendanceSessionResponseWithWarnings(
	session database.GetTrainingSessionV1Row,
	marks []model.AttendanceMarkResponseV1,
	warnings []model.AttendanceWarningV1,
) model.GetGroupAttendanceV1Response {
	resp := mapGroupAttendanceSessionResponse(session, marks)
	if len(warnings) > 0 {
		resp.Warnings = warnings
	}
	return resp
}
