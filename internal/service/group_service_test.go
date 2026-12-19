package service

import (
	"context"
	"database/sql"
	"testing"
	"time"

	"github.com/WhiteMaks/go_academy_portal_service/autogenerate/database"
	"github.com/WhiteMaks/go_academy_portal_service/internal/model"
	"github.com/lib/pq"
	"github.com/stretchr/testify/require"
)

func enrichedGroupRow(id int64) database.GetGroupV1Row {
	now := time.Now().UTC()
	return database.GetGroupV1Row{
		ID:                     id,
		Name:                   "Дзюдо 10–12",
		HallID:                 2,
		SpecializationID:       1,
		SpecializationName:     "Дзюдо",
		SpecializationArchived: false,
		ActivityStatus:         database.RootGroupActivityStatusActive,
		CreatedAt:              now,
		UpdatedAt:              now,
		CoachIds:               []int64{1},
		CoachLastNames:         []string{"Ivanov"},
		CoachFirstNames:        []string{"Ivan"},
		CoachActivityStatuses:  []database.RootCoachActivityStatus{database.RootCoachActivityStatusActive},
		HallName:               "Зал 1",
		HallActivityStatus:     database.RootHallActivityStatusActive,
	}
}

var (
	groupRuleStart = model.TimeOnly{Time: time.Date(0, 1, 1, 10, 0, 0, 0, time.UTC)}
	groupRuleEnd   = model.TimeOnly{Time: time.Date(0, 1, 1, 11, 0, 0, 0, time.UTC)}
)

func TestZipGroupCoaches_TwoEmbeds(t *testing.T) {
	coaches := zipGroupCoaches(
		[]int64{1, 2},
		[]string{"A", "B"},
		[]string{"C", "D"},
		[]string{"", "Patr"},
		[]database.RootCoachActivityStatus{database.RootCoachActivityStatusActive, database.RootCoachActivityStatusInactive},
	)
	require.Len(t, coaches, 2)
	require.Equal(t, "inactive", coaches[1].ActivityStatus)
	require.NotNil(t, coaches[1].Patronymic)
}

func TestGroupService_CreateGroupV1_Success(t *testing.T) {
	groupID := int64(5)
	mock := &mockGroupRepository{
		createGroupV1Func: func(ctx context.Context, params database.CreateGroupV1Params) (database.RootGroup, error) {
			require.Equal(t, "Дзюдо 10–12", params.PName)
			require.Equal(t, []int64{1}, params.PCoachIds)
			require.Equal(t, int64(2), params.PHallID)
			return database.RootGroup{ID: groupID}, nil
		},
		getGroupV1Func: func(ctx context.Context, id int64) (database.GetGroupV1Row, error) {
			require.Equal(t, groupID, id)
			return enrichedGroupRow(id), nil
		},
	}

	svc := NewGroupService(mock, nil)
	response, err := svc.CreateGroupV1(context.Background(), model.PostGroupV1Request{
		Name:             "Дзюдо 10–12",
		CoachIDs:         []int64{1},
		HallID:           2,
		SpecializationID: 1,
	})

	require.NoError(t, err)
	require.Equal(t, groupID, response.ID)
	require.Equal(t, "active", response.ActivityStatus)
}

func TestGroupService_CreateGroupV1_NameConflict(t *testing.T) {
	mock := &mockGroupRepository{
		createGroupV1Func: func(ctx context.Context, params database.CreateGroupV1Params) (database.RootGroup, error) {
			return database.RootGroup{}, &pq.Error{Code: database.PgErrUniqueViolation, Message: "duplicate group name"}
		},
	}

	svc := NewGroupService(mock, nil)
	_, err := svc.CreateGroupV1(context.Background(), model.PostGroupV1Request{
		Name:             "Дубль",
		CoachIDs:         []int64{1},
		HallID:           2,
		SpecializationID: 1,
	})

	require.ErrorIs(t, err, ErrGroupNameConflict)
}

func TestGroupService_CreateGroupV1_ValidationEmptyName(t *testing.T) {
	svc := NewGroupService(&mockGroupRepository{}, nil)
	_, err := svc.CreateGroupV1(context.Background(), model.PostGroupV1Request{
		Name:             "   ",
		CoachIDs:         []int64{1},
		HallID:           2,
		SpecializationID: 1,
	})
	require.ErrorIs(t, err, ErrGroupValidation)
}

func TestGroupService_UpdateGroupV1_CannotActivateInactiveHall(t *testing.T) {
	mock := &mockGroupRepository{
		updateGroupV1Func: func(ctx context.Context, params database.UpdateGroupV1Params) (database.RootGroup, error) {
			return database.RootGroup{}, &pq.Error{
				Code:    database.PgErrInvalidParameterValue,
				Message: "cannot activate group while hall is inactive",
			}
		},
	}

	svc := NewGroupService(mock, nil)
	_, err := svc.UpdateGroupV1(context.Background(), 1, model.PutGroupV1Request{
		Name:             "Группа",
		CoachIDs:         []int64{1},
		SpecializationID: 1,
		ActivityStatus:   "active",
	})

	require.ErrorIs(t, err, ErrGroupCannotActivateInactiveHall)
}

func TestGroupService_AddGroupMemberV1_Duplicate(t *testing.T) {
	mock := &mockGroupRepository{
		addGroupMemberV1Func: func(ctx context.Context, params database.AddGroupMemberV1Params) (database.RootGroupMember, error) {
			return database.RootGroupMember{}, &pq.Error{
				Code:    database.PgErrUniqueViolation,
				Message: "athlete already in group",
			}
		},
	}

	svc := NewGroupService(mock, nil)
	err := svc.AddGroupMemberV1(context.Background(), 1, model.PostGroupMemberV1Request{AthleteID: 99})

	require.ErrorIs(t, err, ErrGroupMemberAlreadyExists)
}

func TestGroupService_CreateGroupScheduleRuleV1_WeeklyMissingDays(t *testing.T) {
	svc := NewGroupService(&mockGroupRepository{}, nil)
	_, err := svc.CreateGroupScheduleRuleV1(context.Background(), 1, model.PostGroupScheduleRuleV1Request{
		Recurrence: "weekly",
		StartTime:  groupRuleStart,
		EndTime:    groupRuleEnd,
	})

	require.ErrorIs(t, err, ErrGroupScheduleRuleValidation)
}

func TestGroupService_CreateGroupScheduleRuleV1_WeeklySuccess(t *testing.T) {
	now := time.Now().UTC()
	mock := &mockGroupRepository{
		createGroupScheduleRuleV1Func: func(ctx context.Context, params database.CreateGroupScheduleRuleV1Params) (database.RootGroupScheduleRule, error) {
			require.Equal(t, "weekly", params.PRecurrence)
			require.Equal(t, []int32{1, 3}, params.PDaysOfWeek)
			return database.RootGroupScheduleRule{
				ID:         7,
				GroupID:    params.PGroupID,
				Recurrence: database.RootGroupScheduleRecurrenceWeekly,
				StartTime:  groupRuleStart.Time,
				EndTime:    groupRuleEnd.Time,
				DaysOfWeek: []int32{1, 3},
				CreatedAt:  now,
				UpdatedAt:  now,
			}, nil
		},
	}

	svc := NewGroupService(mock, nil)
	response, err := svc.CreateGroupScheduleRuleV1(context.Background(), 1, model.PostGroupScheduleRuleV1Request{
		Recurrence: "weekly",
		DaysOfWeek: []int{1, 3},
		StartTime:  groupRuleStart,
		EndTime:    groupRuleEnd,
	})

	require.NoError(t, err)
	require.Equal(t, int64(7), response.ID)
	require.Equal(t, []int{1, 3}, response.DaysOfWeek)
}

func TestGroupService_GetGroupsV1_InvalidLimit(t *testing.T) {
	svc := NewGroupService(&mockGroupRepository{}, nil)
	_, err := svc.GetGroupsV1(context.Background(), model.GetGroupsV1Query{Limit: 25})
	require.ErrorIs(t, err, ErrGroupListQuery)
}

func TestGroupService_GetGroupV1_NotFound(t *testing.T) {
	svc := NewGroupService(&mockGroupRepository{
		getGroupV1Func: func(ctx context.Context, id int64) (database.GetGroupV1Row, error) {
			return database.GetGroupV1Row{}, &pq.Error{Code: database.PgErrNoDataFound, Message: "group x"}
		},
	}, &mockPaymentRepository{})
	_, err := svc.GetGroupV1(context.Background(), 99)
	require.ErrorIs(t, err, ErrGroupNotFound)
}

func TestGroupService_GetGroupV1_Success(t *testing.T) {
	mock := &mockGroupRepository{
		getGroupV1Func: func(ctx context.Context, id int64) (database.GetGroupV1Row, error) {
			return enrichedGroupRow(id), nil
		},
	}
	svc := NewGroupService(mock, nil)
	resp, err := svc.GetGroupV1(context.Background(), 42)
	require.NoError(t, err)
	require.Equal(t, int64(42), resp.ID)
	require.Equal(t, "Дзюдо 10–12", resp.Name)
}

func TestGroupService_UpdateGroupV1_Success(t *testing.T) {
	mock := &mockGroupRepository{
		updateGroupV1Func: func(ctx context.Context, params database.UpdateGroupV1Params) (database.RootGroup, error) {
			require.Equal(t, int64(1), params.PID)
			return database.RootGroup{ID: params.PID}, nil
		},
		getGroupV1Func: func(ctx context.Context, id int64) (database.GetGroupV1Row, error) {
			return enrichedGroupRow(id), nil
		},
	}
	svc := NewGroupService(mock, nil)
	resp, err := svc.UpdateGroupV1(context.Background(), 1, model.PutGroupV1Request{
		Name:             "Группа",
		CoachIDs:         []int64{1},
		SpecializationID: 1,
		ActivityStatus:   "active",
	})
	require.NoError(t, err)
	require.Equal(t, int64(1), resp.ID)
}

func TestGroupService_GetGroupMembersV1_Success(t *testing.T) {
	joined := time.Now().UTC()
	birth := time.Date(2012, 5, 1, 0, 0, 0, 0, time.UTC)
	phone := "+79001234567"
	mock := &mockGroupRepository{
		getGroupMembersV1Func: func(ctx context.Context, groupID int64) ([]database.GetGroupMembersV1Row, error) {
			return []database.GetGroupMembersV1Row{
				{
					AthleteID:       7,
					LastName:        "Petrov",
					FirstName:       "Petr",
					Phone:           phone,
					ActivityStatus:  database.RootAthleteActivityStatusActive,
					BirthDate:       birth,
					MemberCreatedAt: joined,
				},
			}, nil
		},
	}
	svc := NewGroupService(mock, nil)
	resp, err := svc.GetGroupMembersV1(context.Background(), 1)
	require.NoError(t, err)
	require.Len(t, resp.Members, 1)
	require.Equal(t, int64(7), resp.Members[0].AthleteID)
	require.NotNil(t, resp.Members[0].Phone)
	require.Equal(t, phone, *resp.Members[0].Phone)
}

func TestGroupService_GetGroupMemberCandidatesV1_EmptyQ_DefaultLimit5AndTotal(t *testing.T) {
	var listLimit int32
	mock := &mockGroupRepository{
		getGroupMemberCandidatesV1Func: func(ctx context.Context, params database.GetGroupMemberCandidatesV1Params) ([]database.RootAthlete, error) {
			require.Equal(t, int64(3), params.PGroupID)
			require.True(t, params.PLimit.Valid)
			listLimit = params.PLimit.Int32
			return []database.RootAthlete{{ID: 10, LastName: "A", FirstName: "B", ActivityStatus: database.RootAthleteActivityStatusActive}}, nil
		},
		countGroupMemberCandidatesV1Func: func(ctx context.Context, groupID int64, q sql.NullString) (int64, error) {
			require.Equal(t, int64(3), groupID)
			require.False(t, q.Valid)
			return 12, nil
		},
	}
	svc := NewGroupService(mock, nil)
	resp, err := svc.GetGroupMemberCandidatesV1(context.Background(), 3, model.GetGroupMemberCandidatesV1Query{})
	require.NoError(t, err)
	require.Equal(t, int32(model.GroupMemberCandidatesRecentDefaultLimit), listLimit)
	require.Equal(t, model.GroupMemberCandidatesRecentDefaultLimit, resp.Limit)
	require.Equal(t, int64(12), resp.Total)
	require.Len(t, resp.Athletes, 1)
}

func TestGroupService_GetGroupMemberCandidatesV1_WithQ_DefaultLimit20(t *testing.T) {
	var listLimit int32
	mock := &mockGroupRepository{
		getGroupMemberCandidatesV1Func: func(ctx context.Context, params database.GetGroupMemberCandidatesV1Params) ([]database.RootAthlete, error) {
			require.True(t, params.PQ.Valid)
			require.Equal(t, "ivan", params.PQ.String)
			listLimit = params.PLimit.Int32
			return nil, nil
		},
		countGroupMemberCandidatesV1Func: func(ctx context.Context, groupID int64, q sql.NullString) (int64, error) {
			require.True(t, q.Valid)
			return 0, nil
		},
	}
	svc := NewGroupService(mock, nil)
	resp, err := svc.GetGroupMemberCandidatesV1(context.Background(), 1, model.GetGroupMemberCandidatesV1Query{Q: "ivan"})
	require.NoError(t, err)
	require.Equal(t, int32(model.AthletesListDefaultLimit), listLimit)
	require.Equal(t, model.AthletesListDefaultLimit, resp.Limit)
}

func TestGroupService_GetGroupMemberCandidatesV1_InvalidQuery(t *testing.T) {
	svc := NewGroupService(&mockGroupRepository{}, nil)
	_, err := svc.GetGroupMemberCandidatesV1(context.Background(), 1, model.GetGroupMemberCandidatesV1Query{Limit: model.AthletesListMaxLimit + 1})
	require.ErrorIs(t, err, ErrAthleteListQuery)
}

func TestGroupService_GetGroupMembersV1_MemberWithoutPhone(t *testing.T) {
	joined := time.Now().UTC()
	birth := time.Date(2012, 5, 1, 0, 0, 0, 0, time.UTC)
	mock := &mockGroupRepository{
		getGroupMembersV1Func: func(ctx context.Context, groupID int64) ([]database.GetGroupMembersV1Row, error) {
			return []database.GetGroupMembersV1Row{{
				AthleteID:       8,
				LastName:        "Kozlov",
				FirstName:       "Egor",
				ActivityStatus:  database.RootAthleteActivityStatusActive,
				BirthDate:       birth,
				MemberCreatedAt: joined,
			}}, nil
		},
	}
	resp, err := NewGroupService(mock, nil).GetGroupMembersV1(context.Background(), 1)
	require.NoError(t, err)
	require.Len(t, resp.Members, 1)
	require.Nil(t, resp.Members[0].Phone)
}

func TestGroupService_RemoveGroupMemberV1_Success(t *testing.T) {
	mock := &mockGroupRepository{
		removeGroupMemberV1Func: func(ctx context.Context, params database.RemoveGroupMemberV1Params) error {
			require.Equal(t, int64(1), params.PGroupID)
			require.Equal(t, int64(9), params.PAthleteID)
			return nil
		},
	}
	svc := NewGroupService(mock, nil)
	require.NoError(t, svc.RemoveGroupMemberV1(context.Background(), 1, 9))
}

func TestGroupService_DeleteGroupScheduleRuleV1_Success(t *testing.T) {
	mock := &mockGroupRepository{
		deleteGroupScheduleRuleV1Func: func(ctx context.Context, params database.DeleteGroupScheduleRuleV1Params) error {
			require.Equal(t, int64(1), params.PGroupID)
			require.Equal(t, int64(11), params.PRuleID)
			return nil
		},
	}
	svc := NewGroupService(mock, nil)
	require.NoError(t, svc.DeleteGroupScheduleRuleV1(context.Background(), 1, 11))
}

func TestGroupService_GetGroupScheduleRulesV1_Success(t *testing.T) {
	now := time.Now().UTC()
	mock := &mockGroupRepository{
		getGroupScheduleRulesV1Func: func(ctx context.Context, groupID int64) ([]database.RootGroupScheduleRule, error) {
			return []database.RootGroupScheduleRule{
				{ID: 3, GroupID: groupID, Recurrence: database.RootGroupScheduleRecurrenceWeekly, StartTime: groupRuleStart.Time, EndTime: groupRuleEnd.Time, CreatedAt: now, UpdatedAt: now},
			}, nil
		},
	}
	svc := NewGroupService(mock, nil)
	resp, err := svc.GetGroupScheduleRulesV1(context.Background(), 1)
	require.NoError(t, err)
	require.Len(t, resp.Rules, 1)
	require.Equal(t, int64(3), resp.Rules[0].ID)
}

func TestGroupService_GetGroupAttendanceV1_Validation(t *testing.T) {
	svc := NewGroupService(&mockGroupRepository{}, nil)
	_, err := svc.GetGroupAttendanceV1(context.Background(), 1, model.GetGroupAttendanceV1Query{SessionID: 0})
	require.ErrorIs(t, err, ErrGroupAttendanceValidation)
}

func TestGroupService_GetGroupAttendanceV1_WrongGroup(t *testing.T) {
	mock := &mockGroupRepository{
		getTrainingSessionV1Func: func(ctx context.Context, sessionID int64) (database.GetTrainingSessionV1Row, error) {
			return database.GetTrainingSessionV1Row{ID: sessionID, GroupID: 99}, nil
		},
	}
	svc := NewGroupService(mock, nil)
	_, err := svc.GetGroupAttendanceV1(context.Background(), 1, model.GetGroupAttendanceV1Query{SessionID: 5})
	require.ErrorIs(t, err, ErrGroupAttendanceValidation)
}

func TestGroupService_PutGroupAttendanceV1_Success(t *testing.T) {
	now := time.Now().UTC()
	sessionID := int64(100)
	groupID := int64(1)
	mock := &mockGroupRepository{
		getTrainingSessionV1Func: func(ctx context.Context, id int64) (database.GetTrainingSessionV1Row, error) {
			return database.GetTrainingSessionV1Row{
				ID:             sessionID,
				GroupID:        groupID,
				OccurrenceDate: now,
				StartTime:      groupRuleStart.Time,
				EndTime:        groupRuleEnd.Time,
			}, nil
		},
		upsertGroupAttendanceV1Func: func(ctx context.Context, params database.UpsertGroupAttendanceV1Params) ([]database.UpsertGroupAttendanceV1Row, error) {
			require.Equal(t, groupID, params.PGroupID)
			require.Equal(t, sessionID, params.PSessionID)
			return []database.UpsertGroupAttendanceV1Row{
				{ItemType: "mark", AthleteID: 5, Status: "present", UpdatedAt: now},
			}, nil
		},
	}
	svc := NewGroupService(mock, nil)
	resp, err := svc.PutGroupAttendanceV1(context.Background(), groupID, model.PutGroupAttendanceV1Request{
		SessionID: sessionID,
		Marks:     []model.AttendanceMarkV1{{AthleteID: 5, Status: "present"}},
	})
	require.NoError(t, err)
	require.Equal(t, sessionID, resp.SessionID)
	require.Len(t, resp.Marks, 1)
}

func TestGroupService_PutGroupAttendanceV1_LoadsPaymentAlerts(t *testing.T) {
	now := time.Now().UTC()
	sessionID := int64(100)
	groupID := int64(1)
	mock := &mockGroupRepository{
		getTrainingSessionV1Func: func(ctx context.Context, id int64) (database.GetTrainingSessionV1Row, error) {
			return database.GetTrainingSessionV1Row{
				ID: sessionID, GroupID: groupID, OccurrenceDate: now,
				StartTime: groupRuleStart.Time, EndTime: groupRuleEnd.Time,
			}, nil
		},
		upsertGroupAttendanceV1Func: func(ctx context.Context, params database.UpsertGroupAttendanceV1Params) ([]database.UpsertGroupAttendanceV1Row, error) {
			return []database.UpsertGroupAttendanceV1Row{
				{ItemType: "mark", AthleteID: 7, Status: "present", UpdatedAt: now},
			}, nil
		},
		getGroupMembersV1Func: func(ctx context.Context, gid int64) ([]database.GetGroupMembersV1Row, error) {
			return []database.GetGroupMembersV1Row{{AthleteID: 7}}, nil
		},
	}
	paymentMock := &mockPaymentRepository{
		getAthletePaymentAlertsV1Func: func(ctx context.Context, athleteIDs []int64) ([]database.GetAthletePaymentAlertsV1Row, error) {
			return []database.GetAthletePaymentAlertsV1Row{{AthleteID: 7, Code: "debt", Label: "Долг"}}, nil
		},
	}
	svc := NewGroupService(mock, paymentMock)
	resp, err := svc.PutGroupAttendanceV1(context.Background(), groupID, model.PutGroupAttendanceV1Request{
		SessionID: sessionID,
		Marks:     []model.AttendanceMarkV1{{AthleteID: 7, Status: "present"}},
	})
	require.NoError(t, err)
	require.Len(t, resp.PaymentAlerts, 1)
}

func TestGroupService_PutGroupAttendanceV1_InvalidStatus(t *testing.T) {
	svc := NewGroupService(&mockGroupRepository{}, nil)
	_, err := svc.PutGroupAttendanceV1(context.Background(), 1, model.PutGroupAttendanceV1Request{
		SessionID: 1,
		Marks:     []model.AttendanceMarkV1{{AthleteID: 1, Status: "unknown"}},
	})
	require.ErrorIs(t, err, ErrGroupAttendanceValidation)
}

func TestGroupService_PutGroupAttendanceV1_ValidationAndErrors(t *testing.T) {
	svc := NewGroupService(&mockGroupRepository{}, nil)
	_, err := svc.PutGroupAttendanceV1(context.Background(), 1, model.PutGroupAttendanceV1Request{SessionID: 0})
	require.ErrorIs(t, err, ErrGroupAttendanceValidation)

	_, err = svc.PutGroupAttendanceV1(context.Background(), 1, model.PutGroupAttendanceV1Request{
		SessionID: 1,
		Marks:     []model.AttendanceMarkV1{{AthleteID: 0, Status: "present"}},
	})
	require.ErrorIs(t, err, ErrGroupAttendanceValidation)

	mock := &mockGroupRepository{
		getTrainingSessionV1Func: func(ctx context.Context, id int64) (database.GetTrainingSessionV1Row, error) {
			return database.GetTrainingSessionV1Row{}, context.Canceled
		},
	}
	svc = NewGroupService(mock, nil)
	_, err = svc.PutGroupAttendanceV1(context.Background(), 1, model.PutGroupAttendanceV1Request{
		SessionID: 1,
		Marks:     []model.AttendanceMarkV1{{AthleteID: 1, Status: "present"}},
	})
	require.Error(t, err)

	mock = &mockGroupRepository{
		getTrainingSessionV1Func: func(ctx context.Context, id int64) (database.GetTrainingSessionV1Row, error) {
			return database.GetTrainingSessionV1Row{ID: id, GroupID: 99}, nil
		},
	}
	svc = NewGroupService(mock, nil)
	_, err = svc.PutGroupAttendanceV1(context.Background(), 1, model.PutGroupAttendanceV1Request{
		SessionID: 1,
		Marks:     []model.AttendanceMarkV1{{AthleteID: 1, Status: "present"}},
	})
	require.ErrorIs(t, err, ErrGroupAttendanceValidation)
}

func groupListRow(id int64) database.GetGroupsV1Row {
	now := time.Now().UTC()
	return database.GetGroupsV1Row{
		ID:                     id,
		Name:                   "Группа",
		HallID:                 2,
		CoachIds:               []int64{1},
		CoachLastNames:         []string{"Ivanov"},
		CoachFirstNames:        []string{"Ivan"},
		CoachActivityStatuses:  []database.RootCoachActivityStatus{database.RootCoachActivityStatusActive},
		SpecializationID:       1,
		SpecializationName:     "Дзюдо",
		SpecializationArchived: false,
		AgeLabel:               "10–12",
		ActivityStatus:         database.RootGroupActivityStatusActive,
		CreatedAt:              now,
		UpdatedAt:              now,
		MembersCount:           5,
		ScheduleSummary:        "Пн 10:00",
		HallName:               "Зал 1",
		HallActivityStatus:     database.RootHallActivityStatusActive,
		BranchID:               int64(3),
		BranchName:             "Центр",
	}
}

func TestGroupService_GetGroupsV1_Success(t *testing.T) {
	coachID := int64(7)
	active := "active"
	mock := &mockGroupRepository{
		getGroupsV1Func: func(ctx context.Context, params database.GetGroupsV1Params) ([]database.GetGroupsV1Row, error) {
			require.True(t, params.PCoachID.Valid)
			require.Equal(t, coachID, params.PCoachID.Int64)
			require.True(t, params.PActivityStatus.Valid)
			return []database.GetGroupsV1Row{groupListRow(1)}, nil
		},
		countGroupsV1Func: func(ctx context.Context, params database.CountGroupsV1Params) (int64, error) {
			return 1, nil
		},
	}
	svc := NewGroupService(mock, nil)
	resp, err := svc.GetGroupsV1(context.Background(), model.GetGroupsV1Query{
		Q: " дз ", CoachID: &coachID, ActivityStatus: &active,
	})
	require.NoError(t, err)
	require.Len(t, resp.Groups, 1)
	require.Equal(t, int64(1), resp.Total)
	require.Equal(t, int64(5), resp.Groups[0].MembersCount)
}

func TestGroupService_UpdateGroupScheduleRuleV1_Success(t *testing.T) {
	now := time.Now().UTC()
	mock := &mockGroupRepository{
		updateGroupScheduleRuleV1Func: func(ctx context.Context, params database.UpdateGroupScheduleRuleV1Params) (database.RootGroupScheduleRule, error) {
			require.Equal(t, int64(2), params.PRuleID)
			return database.RootGroupScheduleRule{
				ID: 2, GroupID: params.PGroupID, Recurrence: database.RootGroupScheduleRecurrenceWeekly,
				StartTime: groupRuleStart.Time, EndTime: groupRuleEnd.Time,
				DaysOfWeek: []int32{2}, CreatedAt: now, UpdatedAt: now,
			}, nil
		},
	}
	svc := NewGroupService(mock, nil)
	resp, err := svc.UpdateGroupScheduleRuleV1(context.Background(), 1, 2, model.PutGroupScheduleRuleV1Request{
		Recurrence: "weekly",
		DaysOfWeek: []int{2},
		StartTime:  groupRuleStart,
		EndTime:    groupRuleEnd,
	})
	require.NoError(t, err)
	require.Equal(t, int64(2), resp.ID)
}

func TestGroupService_GetGroupAttendanceV1_WithMarksAndAlerts(t *testing.T) {
	now := time.Now().UTC()
	groupID := int64(1)
	sessionID := int64(50)
	mock := &mockGroupRepository{
		getTrainingSessionV1Func: func(ctx context.Context, id int64) (database.GetTrainingSessionV1Row, error) {
			return database.GetTrainingSessionV1Row{
				ID: sessionID, GroupID: groupID, OccurrenceDate: now,
				StartTime: groupRuleStart.Time, EndTime: groupRuleEnd.Time,
			}, nil
		},
		getGroupAttendanceV1Func: func(ctx context.Context, params database.GetGroupAttendanceV1Params) ([]database.GetGroupAttendanceV1Row, error) {
			return []database.GetGroupAttendanceV1Row{
				{AthleteID: 3, Status: database.RootAttendanceStatusPresent, UpdatedAt: now},
			}, nil
		},
		getGroupMembersV1Func: func(ctx context.Context, gid int64) ([]database.GetGroupMembersV1Row, error) {
			return []database.GetGroupMembersV1Row{{AthleteID: 3}}, nil
		},
	}
	paymentMock := &mockPaymentRepository{
		getAthletePaymentAlertsV1Func: func(ctx context.Context, athleteIDs []int64) ([]database.GetAthletePaymentAlertsV1Row, error) {
			require.Equal(t, []int64{3}, athleteIDs)
			return []database.GetAthletePaymentAlertsV1Row{
				{AthleteID: 3, Code: "debt", Label: "Долг"},
			}, nil
		},
	}
	svc := NewGroupService(mock, paymentMock)
	resp, err := svc.GetGroupAttendanceV1(context.Background(), groupID, model.GetGroupAttendanceV1Query{SessionID: sessionID})
	require.NoError(t, err)
	require.Len(t, resp.Marks, 1)
	require.Len(t, resp.PaymentAlerts, 1)
}

func TestClassifyGroupError(t *testing.T) {
	require.ErrorIs(t, classifyGroupError(context.Background(), &pq.Error{Code: database.PgErrNoDataFound, Message: "schedule rule missing"}), ErrGroupScheduleRuleNotFound)
	require.ErrorIs(t, classifyGroupError(context.Background(), &pq.Error{Code: database.PgErrUniqueViolation, Message: "already in group"}), ErrGroupMemberAlreadyExists)
	require.ErrorIs(t, classifyGroupError(context.Background(), &pq.Error{Code: database.PgErrInvalidParameterValue, Message: "invalid limit"}), ErrGroupListQuery)
	require.ErrorIs(t, classifyGroupError(context.Background(), &pq.Error{Code: database.PgErrNoDataFound, Message: "coach missing"}), ErrCoachNotFound)
	require.ErrorIs(t, classifyGroupError(context.Background(), &pq.Error{Code: database.PgErrInvalidParameterValue, Message: "athlete is not in group for attendance"}), ErrGroupAttendanceAthleteNotInGroup)
	require.ErrorIs(t, classifyGroupError(context.Background(), &pq.Error{Code: database.PgErrDatetimeFieldOverflow}), ErrGroupScheduleRuleValidation)
}

func TestGroupService_GetGroupsV1_MapsInterfaceFields(t *testing.T) {
	archived := time.Now().UTC()
	mock := &mockGroupRepository{
		getGroupsV1Func: func(ctx context.Context, params database.GetGroupsV1Params) ([]database.GetGroupsV1Row, error) {
			row := groupListRow(2)
			row.SpecializationName = []byte("Дзюдо")
			row.AgeLabel = []byte("10-12")
			row.Note = "заметка"
			row.ScheduleSummary = []byte("Вт 18:00")
			row.CoachPatronymics = pq.StringArray{"Иванович"}
			row.BranchID = "3"
			row.BranchName = []byte("Центр")
			row.ArchivedAt = archived
			return []database.GetGroupsV1Row{row}, nil
		},
		countGroupsV1Func: func(ctx context.Context, params database.CountGroupsV1Params) (int64, error) {
			return 1, nil
		},
	}
	svc := NewGroupService(mock, nil)
	resp, err := svc.GetGroupsV1(context.Background(), model.GetGroupsV1Query{Limit: 10})
	require.NoError(t, err)
	require.Len(t, resp.Groups, 1)
	g := resp.Groups[0]
	require.Equal(t, "Дзюдо", g.SpecializationName)
	require.NotNil(t, g.AgeLabel)
	require.NotNil(t, g.Hall.BranchID)
	require.Equal(t, int64(3), *g.Hall.BranchID)
	require.NotNil(t, g.Coaches[0].Patronymic)
	require.NotNil(t, g.ArchivedAt)
}

func TestGroupService_CreateGroupScheduleRuleV1_OnceSuccess(t *testing.T) {
	once := model.DateOnly{Time: time.Date(2026, 5, 10, 0, 0, 0, 0, time.UTC)}
	note := "разовое"
	mock := &mockGroupRepository{
		createGroupScheduleRuleV1Func: func(ctx context.Context, params database.CreateGroupScheduleRuleV1Params) (database.RootGroupScheduleRule, error) {
			require.Equal(t, "once", params.PRecurrence)
			require.True(t, params.POnceDate.Valid)
			return database.RootGroupScheduleRule{
				ID: 9, GroupID: 1, Recurrence: database.RootGroupScheduleRecurrenceOnce,
				StartTime: groupRuleStart.Time, EndTime: groupRuleEnd.Time,
				OnceDate:  sql.NullTime{Time: once.Time, Valid: true},
				Note:      sql.NullString{String: note, Valid: true},
				CreatedAt: time.Now().UTC(), UpdatedAt: time.Now().UTC(),
			}, nil
		},
	}
	svc := NewGroupService(mock, nil)
	resp, err := svc.CreateGroupScheduleRuleV1(context.Background(), 1, model.PostGroupScheduleRuleV1Request{
		Recurrence: "once",
		OnceDate:   &once,
		StartTime:  groupRuleStart,
		EndTime:    groupRuleEnd,
		Note:       &note,
	})
	require.NoError(t, err)
	require.NotNil(t, resp.OnceDate)
	require.NotNil(t, resp.Note)
}

func TestGroupService_CreateGroupScheduleRuleV1_InvalidRecurrence(t *testing.T) {
	svc := NewGroupService(&mockGroupRepository{}, nil)
	_, err := svc.CreateGroupScheduleRuleV1(context.Background(), 1, model.PostGroupScheduleRuleV1Request{
		Recurrence: "monthly",
		StartTime:  groupRuleStart,
		EndTime:    groupRuleEnd,
	})
	require.ErrorIs(t, err, ErrGroupScheduleRuleValidation)
}
