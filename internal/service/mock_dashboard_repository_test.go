package service

import (
	"context"

	"github.com/WhiteMaks/go_academy_portal_service/autogenerate/database"
)

type mockDashboardRepository struct {
	getDashboardBirthdaysV1Func func(ctx context.Context, params database.GetDashboardBirthdaysV1Params) ([]database.GetDashboardBirthdaysV1Row, error)
}

func (m *mockDashboardRepository) GetDashboardBirthdaysV1(ctx context.Context, params database.GetDashboardBirthdaysV1Params) ([]database.GetDashboardBirthdaysV1Row, error) {
	if m.getDashboardBirthdaysV1Func != nil {
		return m.getDashboardBirthdaysV1Func(ctx, params)
	}
	return nil, nil
}
