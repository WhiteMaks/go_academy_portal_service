package controller

import (
	"context"

	"github.com/WhiteMaks/go_academy_portal_service/internal/model"
)

type mockDashboardService struct {
	getDashboardBirthdaysV1Func func(ctx context.Context, query model.GetDashboardBirthdaysV1Query) (model.GetDashboardBirthdaysV1Response, error)
}

func (m *mockDashboardService) GetDashboardBirthdaysV1(ctx context.Context, query model.GetDashboardBirthdaysV1Query) (model.GetDashboardBirthdaysV1Response, error) {
	if m.getDashboardBirthdaysV1Func != nil {
		return m.getDashboardBirthdaysV1Func(ctx, query)
	}
	return model.GetDashboardBirthdaysV1Response{}, nil
}
