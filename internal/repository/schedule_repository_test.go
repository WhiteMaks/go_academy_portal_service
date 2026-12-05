package repository

import (
	"context"
	"errors"
	"testing"

	"github.com/WhiteMaks/go_academy_portal_service/autogenerate/database"
	"github.com/stretchr/testify/require"
)

func (m *mockStore) GetScheduleFilterOptionsV1(ctx context.Context, includeInactiveGroups bool) (database.GetScheduleFilterOptionsV1Row, error) {
	if m.getScheduleFilterOptionsV1Func != nil {
		return m.getScheduleFilterOptionsV1Func(ctx, includeInactiveGroups)
	}
	return database.GetScheduleFilterOptionsV1Row{}, nil
}

func TestScheduleRepository_GetScheduleFilterOptionsV1(t *testing.T) {
	mock := &mockStore{
		getScheduleFilterOptionsV1Func: func(ctx context.Context, includeInactiveGroups bool) (database.GetScheduleFilterOptionsV1Row, error) {
			require.True(t, includeInactiveGroups)
			return database.GetScheduleFilterOptionsV1Row{}, errors.New("db")
		},
	}
	_, err := NewScheduleRepository(mock).GetScheduleFilterOptionsV1(context.Background(), true)
	require.Error(t, err)
}

func (m *mockStore) GetScheduleEventsV1(ctx context.Context, params database.GetScheduleEventsV1Params) ([]database.GetScheduleEventsV1Row, error) {
	if m.getScheduleEventsV1Func != nil {
		return m.getScheduleEventsV1Func(ctx, params)
	}
	return nil, nil
}

func TestScheduleRepository_GetScheduleEventsV1(t *testing.T) {
	mock := &mockStore{
		getScheduleEventsV1Func: func(ctx context.Context, params database.GetScheduleEventsV1Params) ([]database.GetScheduleEventsV1Row, error) {
			return []database.GetScheduleEventsV1Row{{GroupID: 1}}, nil
		},
	}
	rows, err := NewScheduleRepository(mock).GetScheduleEventsV1(context.Background(), database.GetScheduleEventsV1Params{})
	require.NoError(t, err)
	require.Len(t, rows, 1)
}
