package service

import (
	"context"
	"database/sql"
	"encoding/json"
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
	GetScheduleFilterOptionsV1(ctx context.Context, query model.GetScheduleFilterOptionsV1Query) (model.GetScheduleFilterOptionsV1Response, error)
}

type scheduleService struct {
	scheduleRepository repository.ScheduleRepository
}

func NewScheduleService(scheduleRepository repository.ScheduleRepository) ScheduleService {
	return &scheduleService{scheduleRepository: scheduleRepository}
}

func (s *scheduleService) GetScheduleEventsV1(ctx context.Context, query model.GetScheduleEventsV1Query) (model.GetScheduleEventsV1Response, error) {
	ctx = WithOperation(ctx, "schedule", "GetScheduleEventsV1")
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
		return model.GetScheduleEventsV1Response{}, classifyScheduleError(ctx, err)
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

func (s *scheduleService) GetScheduleFilterOptionsV1(ctx context.Context, query model.GetScheduleFilterOptionsV1Query) (model.GetScheduleFilterOptionsV1Response, error) {
	ctx = WithOperation(ctx, "schedule", "GetScheduleFilterOptionsV1")
	record, err := s.scheduleRepository.GetScheduleFilterOptionsV1(ctx, query.IncludeInactiveGroups)
	if err != nil {
		return model.GetScheduleFilterOptionsV1Response{}, err
	}

	branches, err := decodeScheduleFilterBranches(record.Branches)
	if err != nil {
		return model.GetScheduleFilterOptionsV1Response{}, err
	}
	halls, err := decodeScheduleFilterHalls(record.Halls)
	if err != nil {
		return model.GetScheduleFilterOptionsV1Response{}, err
	}
	coaches, err := decodeScheduleFilterCoaches(record.Coaches)
	if err != nil {
		return model.GetScheduleFilterOptionsV1Response{}, err
	}
	groups, err := decodeScheduleFilterGroups(record.Groups)
	if err != nil {
		return model.GetScheduleFilterOptionsV1Response{}, err
	}

	return model.GetScheduleFilterOptionsV1Response{
		Branches: branches,
		Halls:    halls,
		Coaches:  coaches,
		Groups:   groups,
	}, nil
}

func decodeScheduleFilterJSON(raw interface{}, dest interface{}) error {
	bytes, err := scheduleFilterJSONBytes(raw)
	if err != nil {
		return err
	}
	if len(bytes) == 0 {
		return nil
	}
	return json.Unmarshal(bytes, dest)
}

func scheduleFilterJSONBytes(raw interface{}) ([]byte, error) {
	switch value := raw.(type) {
	case nil:
		return nil, nil
	case []byte:
		return value, nil
	case string:
		return []byte(value), nil
	default:
		return nil, errors.New("unexpected schedule filter options json payload")
	}
}

type scheduleFilterBranchJSON struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
}

type scheduleFilterHallJSON struct {
	ID         int64   `json:"id"`
	BranchID   int64   `json:"branch_id"`
	Name       string  `json:"name"`
	Subtitle   *string `json:"subtitle"`
	BranchName string  `json:"branch_name"`
}

type scheduleFilterCoachJSON struct {
	ID         int64   `json:"id"`
	FirstName  string  `json:"first_name"`
	LastName   string  `json:"last_name"`
	Patronymic *string `json:"patronymic"`
}

type scheduleFilterGroupJSON struct {
	ID             int64  `json:"id"`
	Name           string `json:"name"`
	ActivityStatus string `json:"activity_status"`
}

func decodeScheduleFilterBranches(raw interface{}) ([]model.ScheduleFilterBranchOptionV1, error) {
	var rows []scheduleFilterBranchJSON
	if err := decodeScheduleFilterJSON(raw, &rows); err != nil {
		return nil, err
	}
	out := make([]model.ScheduleFilterBranchOptionV1, 0, len(rows))
	for _, row := range rows {
		out = append(out, model.ScheduleFilterBranchOptionV1{
			ID:   row.ID,
			Name: row.Name,
		})
	}
	return out, nil
}

func decodeScheduleFilterHalls(raw interface{}) ([]model.ScheduleFilterHallOptionV1, error) {
	var rows []scheduleFilterHallJSON
	if err := decodeScheduleFilterJSON(raw, &rows); err != nil {
		return nil, err
	}
	out := make([]model.ScheduleFilterHallOptionV1, 0, len(rows))
	for _, row := range rows {
		hall := model.ScheduleFilterHallOptionV1{
			ID:         row.ID,
			BranchID:   row.BranchID,
			Name:       row.Name,
			BranchName: row.BranchName,
		}
		if row.Subtitle != nil && strings.TrimSpace(*row.Subtitle) != "" {
			hall.Subtitle = row.Subtitle
		}
		out = append(out, hall)
	}
	return out, nil
}

func decodeScheduleFilterCoaches(raw interface{}) ([]model.ScheduleFilterCoachOptionV1, error) {
	var rows []scheduleFilterCoachJSON
	if err := decodeScheduleFilterJSON(raw, &rows); err != nil {
		return nil, err
	}
	out := make([]model.ScheduleFilterCoachOptionV1, 0, len(rows))
	for _, row := range rows {
		coach := model.ScheduleFilterCoachOptionV1{
			ID:        row.ID,
			FirstName: row.FirstName,
			LastName:  row.LastName,
		}
		if row.Patronymic != nil && strings.TrimSpace(*row.Patronymic) != "" {
			coach.Patronymic = row.Patronymic
		}
		out = append(out, coach)
	}
	return out, nil
}

func decodeScheduleFilterGroups(raw interface{}) ([]model.ScheduleFilterGroupOptionV1, error) {
	var rows []scheduleFilterGroupJSON
	if err := decodeScheduleFilterJSON(raw, &rows); err != nil {
		return nil, err
	}
	out := make([]model.ScheduleFilterGroupOptionV1, 0, len(rows))
	for _, row := range rows {
		out = append(out, model.ScheduleFilterGroupOptionV1{
			ID:             row.ID,
			Name:           row.Name,
			ActivityStatus: row.ActivityStatus,
		})
	}
	return out, nil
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
		Coaches: zipScheduleEventCoaches(
			record.CoachIds,
			groupCoachNamesFromDB(record.CoachLastNames),
			groupCoachNamesFromDB(record.CoachFirstNames),
			groupCoachNamesFromDB(record.CoachPatronymics),
		),
		Hall: model.ScheduleEventHallEmbedV1{
			ID:         record.HallID,
			Name:       record.HallName,
			BranchID:   record.BranchID,
			BranchName: record.BranchName,
		},
		Note: interfaceToOptionalString(record.Note),
	}
}

func zipScheduleEventCoaches(ids []int64, lastNames, firstNames, patronymics []string) []model.ScheduleEventCoachEmbedV1 {
	if len(ids) == 0 {
		return []model.ScheduleEventCoachEmbedV1{}
	}
	out := make([]model.ScheduleEventCoachEmbedV1, 0, len(ids))
	for i, id := range ids {
		embed := model.ScheduleEventCoachEmbedV1{ID: id}
		if i < len(lastNames) {
			embed.LastName = lastNames[i]
		}
		if i < len(firstNames) {
			embed.FirstName = firstNames[i]
		}
		if i < len(patronymics) {
			p := strings.TrimSpace(patronymics[i])
			if p != "" {
				embed.Patronymic = &p
			}
		}
		out = append(out, embed)
	}
	return out
}

func classifyScheduleError(ctx context.Context, err error) error {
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
	LogUnexpectedServiceError(ctx, "schedule", err)
	return err
}
