package repository

import (
	"context"
	"database/sql"
	"os"
	"testing"
	"time"

	"github.com/WhiteMaks/go_academy_portal_service/autogenerate/database"
)

type mockStore struct {
	database.Store
	createAdminV1Func                    func(ctx context.Context, arg database.CreateAdminV1Params) (database.RootUser, error)
	createUserV1Func                     func(ctx context.Context, params database.CreateUserV1Params) (database.RootUser, error)
	isAdminCreationAllowedV1Func         func(ctx context.Context) (sql.NullBool, error)
	getUserByUsernameV1Func              func(ctx context.Context, pUsername string) (database.RootUser, error)
	createAthleteV1Func                  func(ctx context.Context, params database.CreateAthleteV1Params) (database.RootAthlete, error)
	getAthletesV1Func                    func(ctx context.Context, params database.GetAthletesV1Params) ([]database.GetAthletesV1Row, error)
	countAthletesV1Func                  func(ctx context.Context, params database.CountAthletesV1Params) (int64, error)
	getAthleteV1Func                     func(ctx context.Context, id int64) (database.RootAthlete, error)
	updateAthleteV1Func                  func(ctx context.Context, params database.UpdateAthleteV1Params) (database.RootAthlete, error)
	createBranchV1Func                   func(ctx context.Context, params database.CreateBranchV1Params) (database.RootBranch, error)
	getBranchesV1Func                    func(ctx context.Context, params database.GetBranchesV1Params) ([]database.GetBranchesV1Row, error)
	countBranchesV1Func                  func(ctx context.Context, pQ sql.NullString) (int64, error)
	getBranchV1Func                      func(ctx context.Context, id int64) (database.RootBranch, error)
	updateBranchV1Func                   func(ctx context.Context, params database.UpdateBranchV1Params) (database.RootBranch, error)
	getCoachV1Func                       func(ctx context.Context, id int64) (database.GetCoachV1Row, error)
	countCoachesV1Func                   func(ctx context.Context, pQ sql.NullString) (int64, error)
	getHallV1Func                        func(ctx context.Context, id int64) (database.RootHall, error)
	getGroupPricingV1Func                func(ctx context.Context, groupID int64) (database.GetGroupPricingV1Row, error)
	recordPaymentV1Func                  func(ctx context.Context, params database.RecordPaymentV1Params) (database.RecordPaymentV1Row, error)
	getGroupV1Func                       func(ctx context.Context, id int64) (database.GetGroupV1Row, error)
	removeGroupMemberV1Func              func(ctx context.Context, params database.RemoveGroupMemberV1Params) error
	getScheduleFilterOptionsV1Func       func(ctx context.Context, includeInactiveGroups bool) (database.GetScheduleFilterOptionsV1Row, error)
	getSpecializationV1Func              func(ctx context.Context, id int64) (database.RootSpecialization, error)
	createSpecializationV1Func           func(ctx context.Context, name string) (database.RootSpecialization, error)
	getAttendanceSessionsSummaryV1Func   func(ctx context.Context, occurrenceDate time.Time) ([]database.GetAttendanceSessionsSummaryV1Row, error)
	getAthleteBillingProfileV1Func       func(ctx context.Context, athleteID int64) (database.GetAthleteBillingProfileV1Row, error)
	listAthleteMemberGroupsV1Func        func(ctx context.Context, athleteID int64) ([]database.ListAthleteMemberGroupsV1Row, error)
	listAthleteBillingTimelineV1Func     func(ctx context.Context, params database.ListAthleteBillingTimelineV1Params) ([]database.ListAthleteBillingTimelineV1Row, error)
	getGroupMemberCandidatesV1Func       func(ctx context.Context, params database.GetGroupMemberCandidatesV1Params) ([]database.RootAthlete, error)
	countGroupMemberCandidatesV1Func     func(ctx context.Context, params database.CountGroupMemberCandidatesV1Params) (int64, error)
	getAthleteBillingV1Func              func(ctx context.Context, athleteID int64) (database.GetAthleteBillingV1Row, error)
	listAthletePaymentRecordsTailV1Func  func(ctx context.Context, params database.ListAthletePaymentRecordsTailV1Params) ([]database.ListAthletePaymentRecordsTailV1Row, error)
	getGroupMembersV1Func                func(ctx context.Context, groupID int64) ([]database.GetGroupMembersV1Row, error)
	addGroupMemberV1Func                 func(ctx context.Context, params database.AddGroupMemberV1Params) (database.RootGroupMember, error)
	getGroupScheduleRulesV1Func          func(ctx context.Context, groupID int64) ([]database.RootGroupScheduleRule, error)
	createHallV1Func                     func(ctx context.Context, params database.CreateHallV1Params) (database.RootHall, error)
	getBranchHallsV1Func                 func(ctx context.Context, params database.GetBranchHallsV1Params) ([]database.GetBranchHallsV1Row, error)
	createCoachV1Func                    func(ctx context.Context, params database.CreateCoachV1Params) (database.RootCoach, error)
	getScheduleEventsV1Func              func(ctx context.Context, params database.GetScheduleEventsV1Params) ([]database.GetScheduleEventsV1Row, error)
	countGroupsV1Func                    func(ctx context.Context, params database.CountGroupsV1Params) (int64, error)
	setGroupPricingV1Func                func(ctx context.Context, params database.SetGroupPricingV1Params) (database.SetGroupPricingV1Row, error)
	countSpecializationsV1Func           func(ctx context.Context, params database.CountSpecializationsV1Params) (int64, error)
	getCoachesV1Func                     func(ctx context.Context, params database.GetCoachesV1Params) ([]database.GetCoachesV1Row, error)
	deleteGroupScheduleRuleV1Func        func(ctx context.Context, params database.DeleteGroupScheduleRuleV1Params) error
	getPaymentsOverviewV1Func            func(ctx context.Context, params database.GetPaymentsOverviewV1Params) ([]database.GetPaymentsOverviewV1Row, error)
	updateGroupV1Func                    func(ctx context.Context, params database.UpdateGroupV1Params) (database.RootGroup, error)
	countBranchHallsV1Func               func(ctx context.Context, params database.CountBranchHallsV1Params) (int64, error)
	updateCoachV1Func                    func(ctx context.Context, params database.UpdateCoachV1Params) (database.RootCoach, error)
	createGroupV1Func                    func(ctx context.Context, params database.CreateGroupV1Params) (database.RootGroup, error)
	getGroupsV1Func                      func(ctx context.Context, params database.GetGroupsV1Params) ([]database.GetGroupsV1Row, error)
	createGroupScheduleRuleV1Func        func(ctx context.Context, params database.CreateGroupScheduleRuleV1Params) (database.RootGroupScheduleRule, error)
	updateGroupScheduleRuleV1Func        func(ctx context.Context, params database.UpdateGroupScheduleRuleV1Params) (database.RootGroupScheduleRule, error)
	getGroupAttendanceV1Func             func(ctx context.Context, params database.GetGroupAttendanceV1Params) ([]database.GetGroupAttendanceV1Row, error)
	upsertGroupAttendanceV1Func          func(ctx context.Context, params database.UpsertGroupAttendanceV1Params) ([]database.UpsertGroupAttendanceV1Row, error)
	getTrainingSessionV1Func             func(ctx context.Context, sessionID int64) (database.GetTrainingSessionV1Row, error)
	updateHallV1Func                     func(ctx context.Context, params database.UpdateHallV1Params) (database.RootHall, error)
	upsertAthleteBillingProfileV1Func    func(ctx context.Context, params database.UpsertAthleteBillingProfileV1Params) (database.UpsertAthleteBillingProfileV1Row, error)
	getAthletePaymentAlertsV1Func        func(ctx context.Context, athleteIDs []int64) ([]database.GetAthletePaymentAlertsV1Row, error)
	listActiveAthleteSubscriptionsV1Func func(ctx context.Context, athleteID int64) ([]database.ListActiveAthleteSubscriptionsV1Row, error)
	getSpecializationsV1Func             func(ctx context.Context, params database.GetSpecializationsV1Params) ([]database.GetSpecializationsV1Row, error)
	updateSpecializationV1Func           func(ctx context.Context, params database.UpdateSpecializationV1Params) (database.RootSpecialization, error)
	getDashboardBirthdaysV1Func          func(ctx context.Context, params database.GetDashboardBirthdaysV1Params) ([]database.GetDashboardBirthdaysV1Row, error)
}

func (m *mockStore) GetDashboardBirthdaysV1(ctx context.Context, params database.GetDashboardBirthdaysV1Params) ([]database.GetDashboardBirthdaysV1Row, error) {
	if m.getDashboardBirthdaysV1Func != nil {
		return m.getDashboardBirthdaysV1Func(ctx, params)
	}
	return nil, nil
}

func (m *mockStore) CreateAdminV1(ctx context.Context, arg database.CreateAdminV1Params) (database.RootUser, error) {
	return m.createAdminV1Func(ctx, arg)
}

func (m *mockStore) CreateUserV1(ctx context.Context, params database.CreateUserV1Params) (database.RootUser, error) {
	return m.createUserV1Func(ctx, params)
}

func (m *mockStore) IsAdminCreationAllowedV1(ctx context.Context) (sql.NullBool, error) {
	return m.isAdminCreationAllowedV1Func(ctx)
}

func (m *mockStore) GetUserByUsernameV1(ctx context.Context, pUsername string) (database.RootUser, error) {
	return m.getUserByUsernameV1Func(ctx, pUsername)
}

func TestMain(m *testing.M) {
	os.Exit(m.Run())
}
