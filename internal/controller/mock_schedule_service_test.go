package controller

import (
	"context"

	"github.com/WhiteMaks/go_academy_portal_service/internal/model"
)

type mockScheduleService struct {
	getScheduleEventsV1Func        func(ctx context.Context, query model.GetScheduleEventsV1Query) (model.GetScheduleEventsV1Response, error)
	getScheduleFilterOptionsV1Func func(ctx context.Context, query model.GetScheduleFilterOptionsV1Query) (model.GetScheduleFilterOptionsV1Response, error)
}

func (m *mockScheduleService) GetScheduleEventsV1(ctx context.Context, query model.GetScheduleEventsV1Query) (model.GetScheduleEventsV1Response, error) {
	if m.getScheduleEventsV1Func != nil {
		return m.getScheduleEventsV1Func(ctx, query)
	}
	return model.GetScheduleEventsV1Response{}, nil
}

func (m *mockScheduleService) GetScheduleFilterOptionsV1(ctx context.Context, query model.GetScheduleFilterOptionsV1Query) (model.GetScheduleFilterOptionsV1Response, error) {
	if m.getScheduleFilterOptionsV1Func != nil {
		return m.getScheduleFilterOptionsV1Func(ctx, query)
	}
	return model.GetScheduleFilterOptionsV1Response{}, nil
}
