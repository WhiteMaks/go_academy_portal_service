package service

import (
	"context"

	"github.com/WhiteMaks/go_academy_portal_service/internal/model"
	"github.com/WhiteMaks/go_academy_portal_service/internal/repository"
)

type AttendanceService interface {
	GetAttendanceSessionsSummaryV1(ctx context.Context, query model.GetAttendanceSessionsSummaryV1Query) ([]model.AttendanceSessionSummaryV1, error)
}

type attendanceService struct {
	attendanceRepository repository.AttendanceRepository
}

func NewAttendanceService(attendanceRepository repository.AttendanceRepository) AttendanceService {
	return &attendanceService{attendanceRepository: attendanceRepository}
}

func (s *attendanceService) GetAttendanceSessionsSummaryV1(ctx context.Context, query model.GetAttendanceSessionsSummaryV1Query) ([]model.AttendanceSessionSummaryV1, error) {
	ctx = WithOperation(ctx, "attendance", "GetAttendanceSessionsSummaryV1")
	if query.OccurrenceDate.Time.IsZero() {
		return nil, ErrGroupAttendanceValidation
	}

	rows, err := s.attendanceRepository.GetAttendanceSessionsSummaryV1(ctx, dateOnlyToTime(query.OccurrenceDate))
	if err != nil {
		return nil, classifyGroupError(ctx, err)
	}

	result := make([]model.AttendanceSessionSummaryV1, 0, len(rows))
	for _, row := range rows {
		result = append(result, model.AttendanceSessionSummaryV1{
			SessionID:      row.SessionID,
			GroupID:        row.GroupID,
			Title:          row.Title,
			HallName:       row.HallName,
			RuleID:         row.RuleID,
			OccurrenceDate: model.DateOnly{Time: row.OccurrenceDate},
			StartTime:      model.PgTimeToTimeOnly(row.StartTime),
			EndTime:        model.PgTimeToTimeOnly(row.EndTime),
			Present:        row.Present,
			Absent:         row.Absent,
			Sick:           row.Sick,
			Unmarked:       row.Unmarked,
			SessionPhase:   row.SessionPhase,
			Cancelled:      interfaceToBool(row.Cancelled),
		})
	}
	return result, nil
}
