package repository

import (
	"context"

	"github.com/WhiteMaks/go_academy_portal_service/autogenerate/database"
)

type ScheduleRepository interface {
	GetScheduleEventsV1(ctx context.Context, params database.GetScheduleEventsV1Params) ([]database.GetScheduleEventsV1Row, error)
	GetScheduleFilterOptionsV1(ctx context.Context, includeInactiveGroups bool) (database.GetScheduleFilterOptionsV1Row, error)
}

type scheduleRepository struct {
	store database.Store
}

func NewScheduleRepository(store database.Store) ScheduleRepository {
	return &scheduleRepository{store: store}
}

func (r *scheduleRepository) GetScheduleEventsV1(ctx context.Context, params database.GetScheduleEventsV1Params) ([]database.GetScheduleEventsV1Row, error) {
	return r.store.GetScheduleEventsV1(ctx, params)
}

func (r *scheduleRepository) GetScheduleFilterOptionsV1(ctx context.Context, includeInactiveGroups bool) (database.GetScheduleFilterOptionsV1Row, error) {
	return r.store.GetScheduleFilterOptionsV1(ctx, includeInactiveGroups)
}
