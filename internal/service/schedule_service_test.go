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

func TestScheduleService_GetScheduleFilterOptionsV1_IncludeInactive(t *testing.T) {
	svc := NewScheduleService(&mockScheduleRepository{
		getScheduleFilterOptionsV1Func: func(ctx context.Context, includeInactiveGroups bool) (database.GetScheduleFilterOptionsV1Row, error) {
			require.True(t, includeInactiveGroups)
			return database.GetScheduleFilterOptionsV1Row{}, nil
		},
	})
	_, err := svc.GetScheduleFilterOptionsV1(context.Background(), model.GetScheduleFilterOptionsV1Query{IncludeInactiveGroups: true})
	require.NoError(t, err)
}

func TestScheduleService_GetScheduleFilterOptionsV1_MapsPayload(t *testing.T) {
	suffix := "Fil"
	patron := "Петрович"
	subtitle := "бассейн"
	svc := NewScheduleService(&mockScheduleRepository{
		getScheduleFilterOptionsV1Func: func(ctx context.Context, includeInactiveGroups bool) (database.GetScheduleFilterOptionsV1Row, error) {
			require.False(t, includeInactiveGroups)
			return database.GetScheduleFilterOptionsV1Row{
				Branches: []byte(`[{"id":1,"name":"Центр"}]`),
				Halls:    []byte(`[{"id":2,"branch_id":1,"name":"Зал","subtitle":"` + subtitle + `","branch_name":"Центр"}]`),
				Coaches:  []byte(`[{"id":3,"first_name":"` + suffix + `","last_name":"Иванов","patronymic":"` + patron + `"}]`),
				Groups:   []byte(`[{"id":4,"name":"Группа","activity_status":"active"}]`),
			}, nil
		},
	})

	resp, err := svc.GetScheduleFilterOptionsV1(context.Background(), model.GetScheduleFilterOptionsV1Query{})
	require.NoError(t, err)
	require.Len(t, resp.Branches, 1)
	require.Equal(t, int64(1), resp.Branches[0].ID)
	require.Len(t, resp.Halls, 1)
	require.NotNil(t, resp.Halls[0].Subtitle)
	require.Equal(t, subtitle, *resp.Halls[0].Subtitle)
	require.Equal(t, "Центр", resp.Halls[0].BranchName)
	require.Len(t, resp.Coaches, 1)
	require.NotNil(t, resp.Coaches[0].Patronymic)
	require.Equal(t, patron, *resp.Coaches[0].Patronymic)
	require.Equal(t, "active", resp.Groups[0].ActivityStatus)
}

func TestScheduleService_GetScheduleEventsV1_InvalidRange(t *testing.T) {
	svc := NewScheduleService(&mockScheduleRepository{})
	_, err := svc.GetScheduleEventsV1(context.Background(), model.GetScheduleEventsV1Query{
		From: model.DateOnly{Time: time.Date(2026, 12, 2, 0, 0, 0, 0, time.UTC)},
		To:   model.DateOnly{Time: time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)},
	})
	require.ErrorIs(t, err, ErrScheduleEventsQuery)
}

func TestScheduleService_GetScheduleEventsV1_SpanTooLarge(t *testing.T) {
	svc := NewScheduleService(&mockScheduleRepository{})
	_, err := svc.GetScheduleEventsV1(context.Background(), model.GetScheduleEventsV1Query{
		From: model.DateOnly{Time: time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)},
		To:   model.DateOnly{Time: time.Date(2027, 1, 31, 0, 0, 0, 0, time.UTC)},
	})
	require.ErrorIs(t, err, ErrScheduleEventsQuery)
}

func TestScheduleService_GetScheduleEventsV1_DefaultActivityActive(t *testing.T) {
	var capturedStatus sql.NullString
	svc := NewScheduleService(&mockScheduleRepository{
		getScheduleEventsV1Func: func(ctx context.Context, params database.GetScheduleEventsV1Params) ([]database.GetScheduleEventsV1Row, error) {
			capturedStatus = params.PActivityStatus
			return []database.GetScheduleEventsV1Row{}, nil
		},
	})

	_, err := svc.GetScheduleEventsV1(context.Background(), model.GetScheduleEventsV1Query{
		From: model.DateOnly{Time: time.Date(2026, 11, 24, 0, 0, 0, 0, time.UTC)},
		To:   model.DateOnly{Time: time.Date(2026, 11, 30, 0, 0, 0, 0, time.UTC)},
	})
	require.NoError(t, err)
	require.True(t, capturedStatus.Valid)
	require.Equal(t, "active", capturedStatus.String)
}

func TestScheduleService_GetScheduleEventsV1_MapsEvent(t *testing.T) {
	occurrence := time.Date(2026, 11, 26, 0, 0, 0, 0, time.UTC)
	start := time.Date(2000, 1, 1, 17, 0, 0, 0, time.UTC)
	end := time.Date(2000, 1, 1, 18, 30, 0, 0, time.UTC)
	note := "note"

	svc := NewScheduleService(&mockScheduleRepository{
		getScheduleEventsV1Func: func(ctx context.Context, params database.GetScheduleEventsV1Params) ([]database.GetScheduleEventsV1Row, error) {
			return []database.GetScheduleEventsV1Row{
				{
					OccurrenceDate:  occurrence,
					StartTime:       start,
					EndTime:         end,
					GroupID:         12,
					GroupName:       "Кикбоксинг",
					RuleID:          3,
					Recurrence:      database.RootGroupScheduleRecurrenceWeekly,
					CoachIds:        []int64{1},
					CoachLastNames:  []string{"Иванов"},
					CoachFirstNames: []string{"Пётр"},
					HallID:          2,
					HallName:        "Зал №1",
					BranchID:        1,
					BranchName:      "Центр",
					Note:            note,
				},
			}, nil
		},
	})

	resp, err := svc.GetScheduleEventsV1(context.Background(), model.GetScheduleEventsV1Query{
		From: model.DateOnly{Time: time.Date(2026, 11, 24, 0, 0, 0, 0, time.UTC)},
		To:   model.DateOnly{Time: time.Date(2026, 11, 30, 0, 0, 0, 0, time.UTC)},
	})
	require.NoError(t, err)
	require.Equal(t, 1, resp.Total)
	require.Equal(t, "weekly", resp.Events[0].Recurrence)
	require.Equal(t, "17:00:00", resp.Events[0].StartTime.Time.Format("15:04:05"))
	require.NotNil(t, resp.Events[0].Note)
	require.Equal(t, note, *resp.Events[0].Note)
}

func TestScheduleService_GetScheduleFilterOptionsV1_StringJSON(t *testing.T) {
	svc := NewScheduleService(&mockScheduleRepository{
		getScheduleFilterOptionsV1Func: func(ctx context.Context, includeInactiveGroups bool) (database.GetScheduleFilterOptionsV1Row, error) {
			require.True(t, includeInactiveGroups)
			return database.GetScheduleFilterOptionsV1Row{
				Branches: `[{"id":1,"name":"Центр"}]`,
				Halls:    `[]`,
				Coaches:  `[]`,
				Groups:   `[]`,
			}, nil
		},
	})
	resp, err := svc.GetScheduleFilterOptionsV1(context.Background(), model.GetScheduleFilterOptionsV1Query{IncludeInactiveGroups: true})
	require.NoError(t, err)
	require.Len(t, resp.Branches, 1)
}

func TestScheduleService_GetScheduleFilterOptionsV1_BadJSON(t *testing.T) {
	svc := NewScheduleService(&mockScheduleRepository{
		getScheduleFilterOptionsV1Func: func(ctx context.Context, includeInactiveGroups bool) (database.GetScheduleFilterOptionsV1Row, error) {
			return database.GetScheduleFilterOptionsV1Row{Branches: []byte(`{`)}, nil
		},
	})
	_, err := svc.GetScheduleFilterOptionsV1(context.Background(), model.GetScheduleFilterOptionsV1Query{})
	require.Error(t, err)
}

func TestScheduleService_GetScheduleFilterOptionsV1_UnexpectedPayload(t *testing.T) {
	svc := NewScheduleService(&mockScheduleRepository{
		getScheduleFilterOptionsV1Func: func(ctx context.Context, includeInactiveGroups bool) (database.GetScheduleFilterOptionsV1Row, error) {
			return database.GetScheduleFilterOptionsV1Row{Branches: 42}, nil
		},
	})
	_, err := svc.GetScheduleFilterOptionsV1(context.Background(), model.GetScheduleFilterOptionsV1Query{})
	require.Error(t, err)
}

func TestScheduleService_GetScheduleEventsV1_RepoQueryError(t *testing.T) {
	svc := NewScheduleService(&mockScheduleRepository{
		getScheduleEventsV1Func: func(ctx context.Context, params database.GetScheduleEventsV1Params) ([]database.GetScheduleEventsV1Row, error) {
			return nil, &pq.Error{Code: database.PgErrInvalidParameterValue}
		},
	})
	_, err := svc.GetScheduleEventsV1(context.Background(), model.GetScheduleEventsV1Query{
		From: model.DateOnly{Time: time.Date(2026, 11, 24, 0, 0, 0, 0, time.UTC)},
		To:   model.DateOnly{Time: time.Date(2026, 11, 30, 0, 0, 0, 0, time.UTC)},
	})
	require.ErrorIs(t, err, ErrScheduleEventsQuery)
}

func TestScheduleService_GetScheduleEventsV1_PassesFilters(t *testing.T) {
	branchID := int64(1)
	hallID := int64(2)
	coachID := int64(3)
	inactive := "inactive"
	svc := NewScheduleService(&mockScheduleRepository{
		getScheduleEventsV1Func: func(ctx context.Context, params database.GetScheduleEventsV1Params) ([]database.GetScheduleEventsV1Row, error) {
			require.True(t, params.PBranchID.Valid)
			require.True(t, params.PHallID.Valid)
			require.True(t, params.PCoachID.Valid)
			require.Equal(t, "inactive", params.PActivityStatus.String)
			return nil, nil
		},
	})
	_, err := svc.GetScheduleEventsV1(context.Background(), model.GetScheduleEventsV1Query{
		From:           model.DateOnly{Time: time.Date(2026, 11, 24, 0, 0, 0, 0, time.UTC)},
		To:             model.DateOnly{Time: time.Date(2026, 11, 30, 0, 0, 0, 0, time.UTC)},
		BranchID:       &branchID,
		HallID:         &hallID,
		CoachID:        &coachID,
		ActivityStatus: &inactive,
	})
	require.NoError(t, err)
}

func TestScheduleService_GetScheduleEventsV1_MapsCoachPatronymicBytes(t *testing.T) {
	occurrence := time.Date(2026, 11, 26, 0, 0, 0, 0, time.UTC)
	svc := NewScheduleService(&mockScheduleRepository{
		getScheduleEventsV1Func: func(ctx context.Context, params database.GetScheduleEventsV1Params) ([]database.GetScheduleEventsV1Row, error) {
			return []database.GetScheduleEventsV1Row{{
				OccurrenceDate: occurrence,
				StartTime:      time.Date(2000, 1, 1, 10, 0, 0, 0, time.UTC),
				EndTime:        time.Date(2000, 1, 1, 11, 0, 0, 0, time.UTC),
				GroupID:        1, GroupName: "G", RuleID: 1,
				Recurrence: database.RootGroupScheduleRecurrenceWeekly,
				CoachIds:   []int64{1}, CoachLastNames: []string{"A"}, CoachFirstNames: []string{"B"},
				CoachPatronymics: pq.StringArray{"Петрович"},
				HallID:           1, HallName: "H", BranchID: 1, BranchName: "C",
			}}, nil
		},
	})
	resp, err := svc.GetScheduleEventsV1(context.Background(), model.GetScheduleEventsV1Query{
		From: model.DateOnly{Time: time.Date(2026, 11, 24, 0, 0, 0, 0, time.UTC)},
		To:   model.DateOnly{Time: time.Date(2026, 11, 30, 0, 0, 0, 0, time.UTC)},
	})
	require.NoError(t, err)
	require.NotNil(t, resp.Events[0].Coaches[0].Patronymic)
}

func TestClassifyScheduleError(t *testing.T) {
	require.Nil(t, classifyScheduleError(context.Background(), nil))
	require.ErrorIs(t, classifyScheduleError(context.Background(), &pq.Error{Code: database.PgErrInvalidParameterValue}), ErrScheduleEventsQuery)
}
