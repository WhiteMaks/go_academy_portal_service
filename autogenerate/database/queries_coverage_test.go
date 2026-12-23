package database

import (
	"context"
	"database/sql"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

// Покрытие sqlc-методов, которые не вызывались из других интеграционных тестов.
func TestQueriesCoverage_CountsGetByIDAndScheduleCRUD(t *testing.T) {
	ctx := context.Background()
	suffix := randomTestSuffix()

	specID := testCreateSpecialization(t, ctx, "Qcov "+suffix)
	phone := "+7900" + time.Now().UTC().Format("15040507")
	coach, err := testQueries.CreateCoachV1(ctx, CreateCoachV1Params{
		PLastName: "Qc", PFirstName: suffix,
		PBirthDate: time.Date(1985, 2, 2, 0, 0, 0, 0, time.UTC),
		PPhone:     phone, PSpecializationIds: []int64{specID},
	})
	require.NoError(t, err)

	branch, err := testQueries.CreateBranchV1(ctx, CreateBranchV1Params{
		PName: "QBr " + suffix, PAddress: "Addr " + suffix,
	})
	require.NoError(t, err)

	gotBranch, err := testQueries.GetBranchV1(ctx, branch.ID)
	require.NoError(t, err)
	require.Equal(t, branch.ID, gotBranch.ID)

	brCount, err := testQueries.CountBranchesV1(ctx, sql.NullString{String: suffix, Valid: true})
	require.NoError(t, err)
	require.GreaterOrEqual(t, brCount, int64(1))

	hall, err := testQueries.CreateHallV1(ctx, CreateHallV1Params{PBranchID: branch.ID, PName: "QHall " + suffix})
	require.NoError(t, err)

	hallCount, err := testQueries.CountBranchHallsV1(ctx, CountBranchHallsV1Params{PBranchID: branch.ID})
	require.NoError(t, err)
	require.GreaterOrEqual(t, hallCount, int64(1))

	group, err := testQueries.CreateGroupV1(ctx, CreateGroupV1Params{
		PName: "QG " + suffix, PCoachIds: []int64{coach.ID}, PHallID: hall.ID,
		PSpecializationID: specID,
	})
	require.NoError(t, err)

	start := time.Date(2000, 1, 1, 10, 0, 0, 0, time.UTC)
	end := time.Date(2000, 1, 1, 11, 0, 0, 0, time.UTC)
	rule, err := testQueries.CreateGroupScheduleRuleV1(ctx, CreateGroupScheduleRuleV1Params{
		PGroupID: group.ID, PRecurrence: "weekly", POnceDate: sql.NullTime{},
		PDaysOfWeek: []int32{2}, PStartTime: start, PEndTime: end,
		PUntilDate: sql.NullTime{}, PNote: sql.NullString{},
	})
	require.NoError(t, err)

	note := "updated note"
	occurrence := testTodayUTC()
	updatedRule, err := testQueries.UpdateGroupScheduleRuleV1(ctx, UpdateGroupScheduleRuleV1Params{
		PGroupID: group.ID, PRuleID: rule.ID, PRecurrence: "weekly",
		POnceDate: sql.NullTime{}, PDaysOfWeek: []int32{testISOWeekday(occurrence), 4},
		PStartTime: start, PEndTime: end, PUntilDate: sql.NullTime{},
		PNote: sql.NullString{String: note, Valid: true},
	})
	require.NoError(t, err)
	require.Equal(t, note, updatedRule.Note.String)
	require.Contains(t, updatedRule.DaysOfWeek, testISOWeekday(occurrence))

	sessionID, err := testQueries.EnsureTrainingSessionV1(ctx, EnsureTrainingSessionV1Params{
		PGroupID: group.ID, PRuleID: rule.ID, POccurrenceDate: occurrence, PStartTime: start,
	})
	require.NoError(t, err)

	sess, err := testQueries.GetTrainingSessionV1(ctx, sessionID)
	require.NoError(t, err)
	require.Equal(t, group.ID, sess.GroupID)
	require.Equal(t, rule.ID, sess.RuleID)

	ruleToDelete, err := testQueries.CreateGroupScheduleRuleV1(ctx, CreateGroupScheduleRuleV1Params{
		PGroupID: group.ID, PRecurrence: "once", POnceDate: sql.NullTime{Time: occurrence, Valid: true},
		PDaysOfWeek: []int32{}, PStartTime: start, PEndTime: end,
		PUntilDate: sql.NullTime{}, PNote: sql.NullString{},
	})
	require.NoError(t, err)
	err = testQueries.DeleteGroupScheduleRuleV1(ctx, DeleteGroupScheduleRuleV1Params{
		PGroupID: group.ID, PRuleID: ruleToDelete.ID,
	})
	require.NoError(t, err)
	rules, err := testQueries.GetGroupScheduleRulesV1(ctx, group.ID)
	require.NoError(t, err)
	require.Len(t, rules, 1)
	require.Equal(t, updatedRule.ID, rules[0].ID)
}

func TestQueriesCoverage_CountAthletesAndMemberGroups(t *testing.T) {
	ctx := context.Background()
	suffix := randomTestSuffix()

	athlete, err := testQueries.CreateAthleteV1(ctx, CreateAthleteV1Params{
		PLastName: "QMem", PFirstName: suffix,
		PBirthDate: time.Date(2010, 1, 1, 0, 0, 0, 0, time.UTC),
		PPhone:     uniqueTestAthletePhoneE164("+7960"),
	})
	require.NoError(t, err)

	cnt, err := testQueries.CountAthletesV1(ctx, CountAthletesV1Params{
		PQ: sql.NullString{String: suffix, Valid: true},
	})
	require.NoError(t, err)
	require.GreaterOrEqual(t, cnt, int64(1))

	_, groupA := setupPaymentTestAthlete(t, ctx, "qma"+suffix)
	_, groupB := setupPaymentTestAthlete(t, ctx, "qmb"+suffix)

	_, err = testQueries.AddGroupMemberV1(ctx, AddGroupMemberV1Params{PGroupID: groupA, PAthleteID: athlete.ID})
	require.NoError(t, err)
	_, err = testQueries.AddGroupMemberV1(ctx, AddGroupMemberV1Params{PGroupID: groupB, PAthleteID: athlete.ID})
	require.NoError(t, err)

	groups, err := testQueries.ListAthleteMemberGroupsV1(ctx, athlete.ID)
	require.NoError(t, err)
	require.GreaterOrEqual(t, len(groups), 2)
}

func TestQueriesCoverage_PaymentAlertsAndGroupMembers(t *testing.T) {
	ctx := context.Background()
	suffix := randomTestSuffix()
	athleteID, groupID := setupPaymentTestAthlete(t, ctx, "qalerts"+suffix)

	alerts, err := testQueries.GetAthletePaymentAlertsV1(ctx, []int64{athleteID})
	require.NoError(t, err)
	_ = alerts

	members, err := testQueries.GetGroupMembersV1(ctx, groupID)
	require.NoError(t, err)
	require.Len(t, members, 1)
	require.Equal(t, athleteID, members[0].AthleteID)
}

func TestQueriesCoverage_IsAdminCreationAllowed(t *testing.T) {
	ctx := context.Background()
	allowed, err := testQueries.IsAdminCreationAllowedV1(ctx)
	require.NoError(t, err)
	require.True(t, allowed.Valid)
}

func TestQueries_WithTxDelegatesToTransaction(t *testing.T) {
	ctx := context.Background()
	tx, err := testDatabase.BeginTx(ctx, nil)
	require.NoError(t, err)
	defer tx.Rollback()

	qtx := testQueries.WithTx(tx)
	spec, err := qtx.CreateSpecializationV1(ctx, "TxSpec "+randomTestSuffix())
	require.NoError(t, err)
	require.NotZero(t, spec.ID)
}
