package service

import (
	"context"

	"github.com/WhiteMaks/go_academy_portal_service/autogenerate/database"
	"github.com/WhiteMaks/go_academy_portal_service/internal/model"
	"github.com/WhiteMaks/go_academy_portal_service/internal/repository"
)

type DashboardService interface {
	GetDashboardBirthdaysV1(ctx context.Context, query model.GetDashboardBirthdaysV1Query) (model.GetDashboardBirthdaysV1Response, error)
}

type dashboardService struct {
	dashboardRepository repository.DashboardRepository
}

func NewDashboardService(dashboardRepository repository.DashboardRepository) DashboardService {
	return &dashboardService{dashboardRepository: dashboardRepository}
}

func (s *dashboardService) GetDashboardBirthdaysV1(ctx context.Context, query model.GetDashboardBirthdaysV1Query) (model.GetDashboardBirthdaysV1Response, error) {
	ctx = WithOperation(ctx, "dashboard", "GetDashboardBirthdaysV1")

	params, err := model.PrepareGetDashboardBirthdaysV1Params(query)
	if err != nil {
		return model.GetDashboardBirthdaysV1Response{}, err
	}

	anchor := dateOnlyToTime(params.AnchorDate)
	from := anchor.AddDate(0, 0, -params.WindowDays)
	to := anchor.AddDate(0, 0, params.WindowDays)

	rows, err := s.dashboardRepository.GetDashboardBirthdaysV1(ctx, database.GetDashboardBirthdaysV1Params{
		PAnchorDate: anchor,
		PWindowDays: int32(params.WindowDays),
	})
	if err != nil {
		return model.GetDashboardBirthdaysV1Response{}, err
	}

	items := make([]model.DashboardBirthdayItemV1, 0, len(rows))
	for _, row := range rows {
		items = append(items, mapDashboardBirthdayItemV1(row))
	}

	return model.GetDashboardBirthdaysV1Response{
		AnchorDate: params.AnchorDate,
		WindowDays: params.WindowDays,
		FromDate:   model.DateOnly{Time: from},
		ToDate:     model.DateOnly{Time: to},
		Items:      items,
	}, nil
}

func mapDashboardBirthdayItemV1(row database.GetDashboardBirthdaysV1Row) model.DashboardBirthdayItemV1 {
	item := model.DashboardBirthdayItemV1{
		PersonKind:     row.PersonKind,
		ID:             row.ID,
		LastName:       row.LastName,
		FirstName:      row.FirstName,
		BirthDate:      model.DateOnly{Time: row.BirthDate},
		OccurrenceDate: model.DateOnly{Time: row.OccurrenceDate},
		DayOffset:      int(row.DayOffset),
		TurningAge:     int(row.TurningAge),
	}
	item.Patronymic = interfaceToOptionalString(row.Patronymic)
	item.RelativeLabel = interfaceToOptionalString(row.RelativeLabel)
	return item
}
