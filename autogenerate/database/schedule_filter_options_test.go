package database

import (
	"context"
	"database/sql"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestGetScheduleFilterOptionsV1_ActiveOnlyAndIncludeInactive(t *testing.T) {
	ctx := context.Background()
	suffix := randomTestSuffix()
	specID := testCreateSpecialization(t, ctx, "SchedFil "+suffix)

	branch, err := testQueries.CreateBranchV1(ctx, CreateBranchV1Params{
		PName: "SF Br " + suffix, PAddress: "Addr " + suffix,
	})
	require.NoError(t, err)

	subtitle := "Sub " + suffix
	activeHall, err := testQueries.CreateHallV1(ctx, CreateHallV1Params{
		PBranchID: branch.ID,
		PName:     "SF Hall " + suffix,
		PSubtitle: sql.NullString{String: subtitle, Valid: true},
		PNote:     sql.NullString{},
	})
	require.NoError(t, err)

	inactiveHall, err := testQueries.CreateHallV1(ctx, CreateHallV1Params{
		PBranchID: branch.ID, PName: "SF Inact Hall " + suffix,
	})
	require.NoError(t, err)
	_, err = testQueries.UpdateHallV1(ctx, UpdateHallV1Params{
		PID: inactiveHall.ID, PName: inactiveHall.Name,
		PSubtitle: inactiveHall.Subtitle, PNote: inactiveHall.Note,
		PActivityStatus: "inactive",
	})
	require.NoError(t, err)

	patronymic := "Иванович"
	coach, err := testQueries.CreateCoachV1(ctx, CreateCoachV1Params{
		PLastName:          "SchedFil",
		PFirstName:         suffix,
		PBirthDate:         time.Date(1985, 3, 2, 0, 0, 0, 0, time.UTC),
		PPhone:             uniqueTestPhoneE164("+7904"),
		PPatronymic:        sql.NullString{String: patronymic, Valid: true},
		PSpecializationIds: []int64{specID},
		PNote:              sql.NullString{},
	})
	require.NoError(t, err)

	inactiveCoachPhone := uniqueTestPhoneE164("+7905")
	inactiveCoach, err := testQueries.CreateCoachV1(ctx, CreateCoachV1Params{
		PLastName:          "SchedFilInact",
		PFirstName:         suffix,
		PBirthDate:         time.Date(1986, 3, 2, 0, 0, 0, 0, time.UTC),
		PPhone:             inactiveCoachPhone,
		PSpecializationIds: []int64{specID},
	})
	require.NoError(t, err)
	_, err = testQueries.UpdateCoachV1(ctx, UpdateCoachV1Params{
		PID: inactiveCoach.ID, PLastName: inactiveCoach.LastName,
		PFirstName: inactiveCoach.FirstName, PPatronymic: inactiveCoach.Patronymic,
		PPhone: inactiveCoach.Phone, PSpecializationIds: []int64{specID},
		PNote: inactiveCoach.Note, PActivityStatus: "inactive",
		PBirthDate: inactiveCoach.BirthDate,
	})
	require.NoError(t, err)

	activeGroup, err := testQueries.CreateGroupV1(ctx, CreateGroupV1Params{
		PName: "SF Active G " + suffix, PCoachIds: []int64{coach.ID}, PHallID: activeHall.ID,
		PSpecializationID: specID,
	})
	require.NoError(t, err)
	inactiveGroup, err := testQueries.CreateGroupV1(ctx, CreateGroupV1Params{
		PName: "SF Inact G " + suffix, PCoachIds: []int64{coach.ID}, PHallID: activeHall.ID,
		PSpecializationID: specID,
	})
	require.NoError(t, err)
	_, err = testQueries.UpdateGroupV1(ctx, UpdateGroupV1Params{
		PID: inactiveGroup.ID, PName: inactiveGroup.Name,
		PCoachIds: []int64{coach.ID}, PSpecializationID: specID,
		PAgeLabel: inactiveGroup.AgeLabel, PNote: inactiveGroup.Note,
		PActivityStatus: "inactive",
	})
	require.NoError(t, err)
	_ = activeGroup

	activeOnly, err := testQueries.GetScheduleFilterOptionsV1(ctx, false)
	require.NoError(t, err)

	branches := mustUnmarshalFilterBranches(t, activeOnly.Branches)
	requireContainsBranch(t, branches, branch.ID, branch.Name)

	halls := mustUnmarshalFilterHalls(t, activeOnly.Halls)
	requireContainsHall(t, halls, activeHall.ID, branch.ID, branch.Name, subtitle)

	coaches := mustUnmarshalFilterCoaches(t, activeOnly.Coaches)
	requireContainsCoach(t, coaches, coach.ID, suffix, patronymic)
	requireNotContainsCoach(t, coaches, inactiveCoach.ID)

	groups := mustUnmarshalFilterGroups(t, activeOnly.Groups)
	requireContainsGroup(t, groups, activeGroup.ID, "active")
	requireNotContainsGroup(t, groups, inactiveGroup.ID)

	withInactive, err := testQueries.GetScheduleFilterOptionsV1(ctx, true)
	require.NoError(t, err)
	groupsWithInactive := mustUnmarshalFilterGroups(t, withInactive.Groups)
	requireContainsGroup(t, groupsWithInactive, activeGroup.ID, "active")
	requireContainsGroup(t, groupsWithInactive, inactiveGroup.ID, "inactive")
}
