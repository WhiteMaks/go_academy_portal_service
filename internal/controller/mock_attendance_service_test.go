package controller

import (
	"context"

	"github.com/WhiteMaks/go_academy_portal_service/internal/model"
)

type mockAttendanceService struct {
	getAttendanceSessionsSummaryV1Func func(ctx context.Context, query model.GetAttendanceSessionsSummaryV1Query) ([]model.AttendanceSessionSummaryV1, error)
}

func (m *mockAttendanceService) GetAttendanceSessionsSummaryV1(ctx context.Context, query model.GetAttendanceSessionsSummaryV1Query) ([]model.AttendanceSessionSummaryV1, error) {
	if m.getAttendanceSessionsSummaryV1Func == nil {
		return nil, nil
	}
	return m.getAttendanceSessionsSummaryV1Func(ctx, query)
}
