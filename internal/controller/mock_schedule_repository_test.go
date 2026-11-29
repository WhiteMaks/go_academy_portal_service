package controller

import (
	"context"

	"github.com/WhiteMaks/go_academy_portal_service/autogenerate/database"
)

type mockScheduleRepository struct {
	getScheduleEventsV1Func func(ctx context.Context, params database.GetScheduleEventsV1Params) ([]database.GetScheduleEventsV1Row, error)
}

func (m *mockScheduleRepository) GetScheduleEventsV1(ctx context.Context, params database.GetScheduleEventsV1Params) ([]database.GetScheduleEventsV1Row, error) {
	if m.getScheduleEventsV1Func != nil {
		return m.getScheduleEventsV1Func(ctx, params)
	}
	return nil, nil
}
