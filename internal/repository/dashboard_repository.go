package repository

import (
	"context"

	"github.com/WhiteMaks/go_academy_portal_service/autogenerate/database"
)

type DashboardRepository interface {
	GetDashboardBirthdaysV1(ctx context.Context, params database.GetDashboardBirthdaysV1Params) ([]database.GetDashboardBirthdaysV1Row, error)
}

type dashboardRepository struct {
	store database.Store
}

func NewDashboardRepository(store database.Store) DashboardRepository {
	return &dashboardRepository{store: store}
}

func (r *dashboardRepository) GetDashboardBirthdaysV1(ctx context.Context, params database.GetDashboardBirthdaysV1Params) ([]database.GetDashboardBirthdaysV1Row, error) {
	return r.store.GetDashboardBirthdaysV1(ctx, params)
}
