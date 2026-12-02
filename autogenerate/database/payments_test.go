package database

import (
	"context"
	"database/sql"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestWalletV1_OverviewTopUpCharge(t *testing.T) {
	ctx := context.Background()
	suffix := randomTestSuffix()

	specID := testCreateSpecialization(t, ctx, "PaySpec "+suffix)
	coach, err := testQueries.CreateCoachV1(ctx, CreateCoachV1Params{
		PLastName:          "Pay",
		PFirstName:         suffix,
		PBirthDate:         time.Date(1985, 1, 1, 0, 0, 0, 0, time.UTC),
		PPhone:             uniqueTestPhoneE164("+7902"),
		PSpecializationIds: []int64{specID},
	})
	require.NoError(t, err)

	branch, err := testQueries.CreateBranchV1(ctx, CreateBranchV1Params{
		PName: "PayBr " + suffix, PAddress: "Addr", PNote: sql.NullString{},
	})
	require.NoError(t, err)

	hall, err := testQueries.CreateHallV1(ctx, CreateHallV1Params{
		PBranchID: branch.ID, PName: "Hall " + suffix, PSubtitle: sql.NullString{}, PNote: sql.NullString{},
	})
	require.NoError(t, err)

	group, err := testQueries.CreateGroupV1(ctx, CreateGroupV1Params{
		PName: "PayGroup " + suffix, PCoachID: coach.ID, PHallID: hall.ID,
		PSpecializationID: specID, PAgeLabel: sql.NullString{}, PNote: sql.NullString{},
	})
	require.NoError(t, err)

	_, err = testQueries.SetGroupPricingV1(ctx, SetGroupPricingV1Params{
		PGroupID: group.ID, PMonthlyDefaultCents: 350000, PSessionDefaultCents: 50000,
		PEffectiveFrom: sql.NullTime{Time: time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC), Valid: true},
	})
	require.NoError(t, err)

	athlete, err := testQueries.CreateAthleteV1(ctx, CreateAthleteV1Params{
		PLastName: "Wallet", PFirstName: suffix, PBirthDate: time.Date(2012, 5, 1, 0, 0, 0, 0, time.UTC),
		PPhone: uniqueTestPhoneE164("+7903"), PPatronymic: sql.NullString{},
	})
	require.NoError(t, err)

	_, err = testQueries.AddGroupMemberV1(ctx, AddGroupMemberV1Params{PGroupID: group.ID, PAthleteID: athlete.ID})
	require.NoError(t, err)

	paidAt := time.Date(2026, 11, 1, 0, 0, 0, 0, time.UTC)
	monthlyRow, err := testQueries.RecordPaymentV1(ctx, RecordPaymentV1Params{
		PAthleteID: athlete.ID, PKind: RootPaymentKindMonthly, PAmountCents: 350000,
		PPaidAt: paidAt, PMethod: RootPaymentMethodCash,
		PMonthsCount: sql.NullInt32{Int32: 1, Valid: true},
	})
	require.NoError(t, err)
	require.Equal(t, int64(0), monthlyRow.BalanceCentsAfter)
	require.Greater(t, monthlyRow.SubscriptionID, int64(0))

	wallet, err := testQueries.GetAthleteWalletV1(ctx, GetAthleteWalletV1Params{
		PAthleteID: athlete.ID, PLedgerLimit: 20,
	})
	require.NoError(t, err)
	require.Equal(t, int64(0), wallet.BalanceCents)

	subs, err := testQueries.ListActiveAthleteSubscriptionsV1(ctx, athlete.ID)
	require.NoError(t, err)
	require.Len(t, subs, 1)
	require.Equal(t, RootAthleteSubscriptionTypeMonthly, subs[0].SubscriptionType)

	topUp, err := testQueries.RecordPaymentV1(ctx, RecordPaymentV1Params{
		PAthleteID: athlete.ID, PKind: RootPaymentKindBalanceTopUp, PAmountCents: 50000,
		PPaidAt: time.Date(2026, 11, 1, 0, 0, 0, 0, time.UTC), PMethod: RootPaymentMethodCash,
		PSessionsCount: sql.NullInt32{Int32: 1, Valid: true},
	})
	require.NoError(t, err)
	require.Equal(t, int64(50000), topUp.BalanceCentsAfter)

	start := time.Date(2000, 1, 1, 19, 0, 0, 0, time.UTC)
	end := time.Date(2000, 1, 1, 20, 0, 0, 0, time.UTC)
	rule, err := testQueries.CreateGroupScheduleRuleV1(ctx, CreateGroupScheduleRuleV1Params{
		PGroupID: group.ID, PRecurrence: "weekly", POnceDate: sql.NullTime{}, PDaysOfWeek: []int32{3},
		PStartTime: start, PEndTime: end, PUntilDate: sql.NullTime{}, PNote: sql.NullString{},
	})
	require.NoError(t, err)

	sessionID, err := testQueries.EnsureTrainingSessionV1(ctx, EnsureTrainingSessionV1Params{
		PGroupID: group.ID, PRuleID: rule.ID,
		POccurrenceDate: time.Date(2026, 11, 25, 0, 0, 0, 0, time.UTC),
		PStartTime:      start,
	})
	require.NoError(t, err)

	rows, err := testQueries.UpsertGroupAttendanceV1(ctx, UpsertGroupAttendanceV1Params{
		PGroupID: group.ID, PSessionID: sessionID,
		PMarks: []string{formatAttendanceMarkComposite(athlete.ID, "present")},
	})
	require.NoError(t, err)
	require.NotEmpty(t, rows)

	wallet, err = testQueries.GetAthleteWalletV1(ctx, GetAthleteWalletV1Params{PAthleteID: athlete.ID, PLedgerLimit: 20})
	require.NoError(t, err)
	require.Equal(t, int64(50000), wallet.BalanceCents)

	overview, err := testQueries.GetPaymentsOverviewV1(ctx, GetPaymentsOverviewV1Params{PIncludeInactive: false})
	require.NoError(t, err)
	_ = overview
}

func TestWalletV1_MultiSessionBalanceTopUp(t *testing.T) {
	ctx := context.Background()
	suffix := randomTestSuffix()

	specID := testCreateSpecialization(t, ctx, "SessSpec "+suffix)
	coach, err := testQueries.CreateCoachV1(ctx, CreateCoachV1Params{
		PLastName: "Sess", PFirstName: suffix,
		PBirthDate: time.Date(1985, 1, 1, 0, 0, 0, 0, time.UTC),
		PPhone:     uniqueTestPhoneE164("+7912"), PSpecializationIds: []int64{specID},
	})
	require.NoError(t, err)

	branch, err := testQueries.CreateBranchV1(ctx, CreateBranchV1Params{
		PName: "SessBr " + suffix, PAddress: "Addr", PNote: sql.NullString{},
	})
	require.NoError(t, err)

	hall, err := testQueries.CreateHallV1(ctx, CreateHallV1Params{
		PBranchID: branch.ID, PName: "Hall " + suffix, PSubtitle: sql.NullString{}, PNote: sql.NullString{},
	})
	require.NoError(t, err)

	group, err := testQueries.CreateGroupV1(ctx, CreateGroupV1Params{
		PName: "SessGroup " + suffix, PCoachID: coach.ID, PHallID: hall.ID,
		PSpecializationID: specID, PAgeLabel: sql.NullString{}, PNote: sql.NullString{},
	})
	require.NoError(t, err)

	_, err = testQueries.SetGroupPricingV1(ctx, SetGroupPricingV1Params{
		PGroupID: group.ID, PMonthlyDefaultCents: 350000, PSessionDefaultCents: 50000,
		PEffectiveFrom: sql.NullTime{Time: time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC), Valid: true},
	})
	require.NoError(t, err)

	athlete, err := testQueries.CreateAthleteV1(ctx, CreateAthleteV1Params{
		PLastName: "Multi", PFirstName: suffix, PBirthDate: time.Date(2012, 5, 1, 0, 0, 0, 0, time.UTC),
		PPhone: uniqueTestPhoneE164("+7913"), PPatronymic: sql.NullString{},
	})
	require.NoError(t, err)

	_, err = testQueries.AddGroupMemberV1(ctx, AddGroupMemberV1Params{PGroupID: group.ID, PAthleteID: athlete.ID})
	require.NoError(t, err)

	paidAt := time.Date(2026, 11, 1, 0, 0, 0, 0, time.UTC)
	topUp, err := testQueries.RecordPaymentV1(ctx, RecordPaymentV1Params{
		PAthleteID: athlete.ID, PKind: RootPaymentKindBalanceTopUp, PAmountCents: 250000,
		PPaidAt: paidAt, PMethod: RootPaymentMethodCash,
		PSessionsCount: sql.NullInt32{Int32: 5, Valid: true},
	})
	require.NoError(t, err)
	require.Equal(t, int64(250000), topUp.BalanceCentsAfter)

	subs, err := testQueries.ListActiveAthleteSubscriptionsV1(ctx, athlete.ID)
	require.NoError(t, err)
	require.Empty(t, subs)
}
