package service

import (
	"context"
	"database/sql"
	"errors"
	"strings"

	"github.com/WhiteMaks/go_academy_portal_service/autogenerate/database"
	"github.com/WhiteMaks/go_academy_portal_service/internal/model"
	"github.com/WhiteMaks/go_academy_portal_service/internal/repository"
	"github.com/lib/pq"
)

var ErrScheduleEventsQuery = errors.New("invalid schedule events query")

type ScheduleService interface {
	GetScheduleEventsV1(ctx context.Context, query model.GetScheduleEventsV1Query) (model.GetScheduleEventsV1Response, error)
}

type scheduleService struct {
	scheduleRepository repository.ScheduleRepository
}

func NewScheduleService(scheduleRepository repository.ScheduleRepository) ScheduleService {
	return &scheduleService{scheduleRepository: scheduleRepository}
}

func (s *scheduleService) GetScheduleEventsV1(ctx context.Context, query model.GetScheduleEventsV1Query) (model.GetScheduleEventsV1Response, error) {
	if err := model.ValidateGetScheduleEventsV1Query(query); err != nil {
		return model.GetScheduleEventsV1Response{}, ErrScheduleEventsQuery
	}

	from := dateOnlyToTime(query.From)
	to := dateOnlyToTime(query.To)

	params := database.GetScheduleEventsV1Params{
		PFrom: from,
		PTo:   to,
	}

	if query.BranchID != nil {
		params.PBranchID = sql.NullInt64{Int64: *query.BranchID, Valid: true}
	}
	if query.HallID != nil {
		params.PHallID = sql.NullInt64{Int64: *query.HallID, Valid: true}
	}
	if query.CoachID != nil {
		params.PCoachID = sql.NullInt64{Int64: *query.CoachID, Valid: true}
	}

	activityStatus := "active"
	if query.ActivityStatus != nil {
		activityStatus = strings.ToLower(strings.TrimSpace(*query.ActivityStatus))
	}
	params.PActivityStatus = sql.NullString{String: activityStatus, Valid: true}

	records, err := s.scheduleRepository.GetScheduleEventsV1(ctx, params)
	if err != nil {
		return model.GetScheduleEventsV1Response{}, classifyScheduleError(err)
	}

	events := make([]model.ScheduleEventV1Response, 0, len(records))
	for _, record := range records {
		events = append(events, mapScheduleEventRow(record))
	}

	return model.GetScheduleEventsV1Response{
		Events: events,
		From:   query.From,
		To:     query.To,
		Total:  len(events),
	}, nil
}

func mapScheduleEventRow(record database.GetScheduleEventsV1Row) model.ScheduleEventV1Response {
	return model.ScheduleEventV1Response{
		OccurrenceDate: model.DateOnly{Time: record.OccurrenceDate},
		StartTime:      model.PgTimeToTimeOnly(record.StartTime),
		EndTime:        model.PgTimeToTimeOnly(record.EndTime),
		GroupID:        record.GroupID,
		GroupName:      record.GroupName,
		RuleID:         record.RuleID,
		Recurrence:     string(record.Recurrence),
		Coach: model.ScheduleEventCoachEmbedV1{
			ID:         record.CoachID,
			LastName:   record.CoachLastName,
			FirstName:  record.CoachFirstName,
			Patronymic: interfaceToOptionalString(record.CoachPatronymic),
		},
		Hall: model.ScheduleEventHallEmbedV1{
			ID:         record.HallID,
			Name:       record.HallName,
			BranchID:   record.BranchID,
			BranchName: record.BranchName,
		},
		Note: interfaceToOptionalString(record.Note),
	}
}

func classifyScheduleError(err error) error {
	if err == nil {
		return nil
	}
	var pqErr *pq.Error
	if errors.As(err, &pqErr) {
		switch pqErr.Code {
		case database.PgErrInvalidParameterValue:
			return ErrScheduleEventsQuery
		}
	}
	return err
}
