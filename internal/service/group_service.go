package service

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/WhiteMaks/go_academy_portal_service/autogenerate/database"
	"github.com/WhiteMaks/go_academy_portal_service/internal/model"
	"github.com/WhiteMaks/go_academy_portal_service/internal/repository"
	"github.com/lib/pq"
)

var (
	ErrGroupValidation                  = errors.New("group validation failed")
	ErrGroupNotFound                    = errors.New("group not found")
	ErrGroupNameConflict                = errors.New("group with the same name already exists")
	ErrGroupListQuery                   = errors.New("invalid groups list query")
	ErrGroupCannotActivateInactiveHall  = errors.New("cannot activate group while hall is inactive")
	ErrGroupMemberAlreadyExists         = errors.New("athlete already in group")
	ErrGroupMemberNotFound              = errors.New("athlete is not in group")
	ErrGroupScheduleRuleNotFound        = errors.New("schedule rule not found")
	ErrGroupScheduleRuleValidation      = errors.New("schedule rule validation failed")
	ErrGroupAttendanceValidation        = errors.New("group attendance validation failed")
	ErrGroupAttendanceAthleteNotInGroup = errors.New("athlete is not in group")
	ErrGroupTrainingSessionsQuery       = errors.New("invalid group training sessions query")
	ErrPastSessionNotAllowed            = errors.New("past session not allowed")
	ErrSlotNotInSchedule                = errors.New("slot not in schedule")
	ErrSessionCancelled                 = errors.New("training session cancelled")
	ErrSessionNotCancelled              = errors.New("session is not cancelled")
)

type GroupService interface {
	CreateGroupV1(ctx context.Context, request model.PostGroupV1Request) (model.GroupV1Response, error)
	GetGroupsV1(ctx context.Context, query model.GetGroupsV1Query) (model.GetGroupsV1Response, error)
	GetGroupV1(ctx context.Context, id int64) (model.GroupV1Response, error)
	UpdateGroupV1(ctx context.Context, id int64, request model.PutGroupV1Request) (model.GroupV1Response, error)

	GetGroupMembersV1(ctx context.Context, groupID int64) (model.GetGroupMembersV1Response, error)
	GetGroupMemberCandidatesV1(ctx context.Context, groupID int64, query model.GetGroupMemberCandidatesV1Query) (model.GetAthletesV1Response, error)
	AddGroupMemberV1(ctx context.Context, groupID int64, request model.PostGroupMemberV1Request) error
	RemoveGroupMemberV1(ctx context.Context, groupID, athleteID int64) error

	CreateGroupScheduleRuleV1(ctx context.Context, groupID int64, request model.PostGroupScheduleRuleV1Request) (model.GroupScheduleRuleV1Response, error)
	GetGroupScheduleRulesV1(ctx context.Context, groupID int64) (model.GetGroupScheduleRulesV1Response, error)
	UpdateGroupScheduleRuleV1(ctx context.Context, groupID, ruleID int64, request model.PutGroupScheduleRuleV1Request) (model.GroupScheduleRuleV1Response, error)
	DeleteGroupScheduleRuleV1(ctx context.Context, groupID, ruleID int64) error

	GetGroupAttendanceV1(ctx context.Context, groupID int64, query model.GetGroupAttendanceV1Query) (model.GetGroupAttendanceV1Response, error)
	PutGroupAttendanceV1(ctx context.Context, groupID int64, request model.PutGroupAttendanceV1Request) (model.GetGroupAttendanceV1Response, error)

	GetGroupTrainingSessionsV1(ctx context.Context, groupID int64, query model.GetGroupTrainingSessionsV1Query) (model.GetGroupTrainingSessionsV1Response, error)
	CancelGroupTrainingSessionsV1(ctx context.Context, groupID int64, request model.PostGroupTrainingSessionsCancelV1Request) error
	RestoreGroupTrainingSessionsV1(ctx context.Context, groupID int64, request model.PostGroupTrainingSessionsRestoreV1Request) error
}

type groupService struct {
	groupRepository   repository.GroupRepository
	paymentRepository repository.PaymentRepository
}

func NewGroupService(groupRepository repository.GroupRepository, paymentRepository repository.PaymentRepository) GroupService {
	return &groupService{
		groupRepository:   groupRepository,
		paymentRepository: paymentRepository,
	}
}

func (s *groupService) CreateGroupV1(ctx context.Context, request model.PostGroupV1Request) (model.GroupV1Response, error) {
	ctx = WithOperation(ctx, "group", "CreateGroupV1")
	params, err := prepareCreateGroupV1Params(request)
	if err != nil {
		return model.GroupV1Response{}, err
	}

	created, err := s.groupRepository.CreateGroupV1(ctx, params)
	if err != nil {
		return model.GroupV1Response{}, classifyGroupError(ctx, err)
	}

	return s.GetGroupV1(ctx, created.ID)
}

func (s *groupService) GetGroupsV1(ctx context.Context, query model.GetGroupsV1Query) (model.GetGroupsV1Response, error) {
	ctx = WithOperation(ctx, "group", "GetGroupsV1")
	if err := model.ValidateGetGroupsV1Query(query); err != nil {
		return model.GetGroupsV1Response{}, ErrGroupListQuery
	}

	limit, offset := normalizeGroupsPagination(query.Limit, query.Offset)
	searchQuery := strings.TrimSpace(query.Q)

	listParams := database.GetGroupsV1Params{
		PLimit:  sqlNullInt32(limit),
		POffset: sqlNullInt32(offset),
	}
	countParams := database.CountGroupsV1Params{}

	if searchQuery != "" {
		q := sql.NullString{String: searchQuery, Valid: true}
		listParams.PQ = q
		countParams.PQ = q
	}
	if query.CoachID != nil {
		listParams.PCoachID = sql.NullInt64{Int64: *query.CoachID, Valid: true}
		countParams.PCoachID = listParams.PCoachID
	}
	if query.HallID != nil {
		listParams.PHallID = sql.NullInt64{Int64: *query.HallID, Valid: true}
		countParams.PHallID = listParams.PHallID
	}
	if query.SpecializationID != nil {
		listParams.PSpecializationID = sql.NullInt64{Int64: *query.SpecializationID, Valid: true}
		countParams.PSpecializationID = listParams.PSpecializationID
	}
	if query.ActivityStatus != nil {
		status := sql.NullString{String: strings.ToLower(strings.TrimSpace(*query.ActivityStatus)), Valid: true}
		listParams.PActivityStatus = status
		countParams.PActivityStatus = status
	}
	if query.Sort != nil {
		sort := strings.ToLower(strings.TrimSpace(*query.Sort))
		if sort != "" {
			listParams.PSort = sql.NullString{String: sort, Valid: true}
		}
	}

	records, err := s.groupRepository.GetGroupsV1(ctx, listParams)
	if err != nil {
		return model.GetGroupsV1Response{}, classifyGroupError(ctx, err)
	}

	total, err := s.groupRepository.CountGroupsV1(ctx, countParams)
	if err != nil {
		return model.GetGroupsV1Response{}, classifyGroupError(ctx, err)
	}

	groups := make([]model.GroupV1Response, 0, len(records))
	for _, record := range records {
		groups = append(groups, mapEnrichedGroupRowFromList(record))
	}

	return model.GetGroupsV1Response{
		Groups: groups,
		Total:  total,
		Limit:  limit,
		Offset: offset,
	}, nil
}

func (s *groupService) GetGroupV1(ctx context.Context, id int64) (model.GroupV1Response, error) {
	ctx = WithOperation(ctx, "group", "GetGroupV1")
	record, err := s.groupRepository.GetGroupV1(ctx, id)
	if err != nil {
		return model.GroupV1Response{}, classifyGroupError(ctx, err)
	}
	return mapEnrichedGroupRow(record), nil
}

func (s *groupService) UpdateGroupV1(ctx context.Context, id int64, request model.PutGroupV1Request) (model.GroupV1Response, error) {
	ctx = WithOperation(ctx, "group", "UpdateGroupV1")
	params, err := prepareUpdateGroupV1Params(id, request)
	if err != nil {
		return model.GroupV1Response{}, err
	}

	if _, err := s.groupRepository.UpdateGroupV1(ctx, params); err != nil {
		return model.GroupV1Response{}, classifyGroupError(ctx, err)
	}

	return s.GetGroupV1(ctx, id)
}

func (s *groupService) GetGroupMembersV1(ctx context.Context, groupID int64) (model.GetGroupMembersV1Response, error) {
	ctx = WithOperation(ctx, "group", "GetGroupMembersV1")
	records, err := s.groupRepository.GetGroupMembersV1(ctx, groupID)
	if err != nil {
		return model.GetGroupMembersV1Response{}, classifyGroupError(ctx, err)
	}

	members := make([]model.GroupMemberV1Response, 0, len(records))
	for _, record := range records {
		members = append(members, mapGroupMemberRow(record))
	}

	return model.GetGroupMembersV1Response{Members: members}, nil
}

func (s *groupService) GetGroupMemberCandidatesV1(ctx context.Context, groupID int64, query model.GetGroupMemberCandidatesV1Query) (model.GetAthletesV1Response, error) {
	ctx = WithOperation(ctx, "group", "GetGroupMemberCandidatesV1")
	if err := model.ValidateGetGroupMemberCandidatesV1Query(query); err != nil {
		return model.GetAthletesV1Response{}, ErrAthleteListQuery
	}

	searchQuery := strings.TrimSpace(query.Q)
	limit, offset := normalizeGroupMemberCandidatesPagination(searchQuery, query.Limit, query.Offset)

	listParams := database.GetGroupMemberCandidatesV1Params{
		PGroupID: groupID,
		PLimit:   sqlNullInt32(limit),
		POffset:  sqlNullInt32(offset),
	}
	if searchQuery != "" {
		listParams.PQ = sql.NullString{String: searchQuery, Valid: true}
	}

	records, err := s.groupRepository.GetGroupMemberCandidatesV1(ctx, listParams)
	if err != nil {
		return model.GetAthletesV1Response{}, classifyGroupError(ctx, err)
	}

	countQ := sql.NullString{}
	if searchQuery != "" {
		countQ = sql.NullString{String: searchQuery, Valid: true}
	}
	total, err := s.groupRepository.CountGroupMemberCandidatesV1(ctx, groupID, countQ)
	if err != nil {
		return model.GetAthletesV1Response{}, classifyGroupError(ctx, err)
	}

	athletes := make([]model.AthleteV1Response, 0, len(records))
	for _, record := range records {
		athletes = append(athletes, mapAthleteRecordToListResponse(record))
	}

	return model.GetAthletesV1Response{
		Athletes: athletes,
		Total:    total,
		Limit:    limit,
		Offset:   offset,
	}, nil
}

func normalizeGroupMemberCandidatesPagination(searchQuery string, limit, offset int) (int, int) {
	if offset < 0 {
		offset = 0
	}
	if limit <= 0 {
		if searchQuery == "" {
			limit = model.GroupMemberCandidatesRecentDefaultLimit
		} else {
			limit = model.AthletesListDefaultLimit
		}
	}
	return limit, offset
}

func (s *groupService) AddGroupMemberV1(ctx context.Context, groupID int64, request model.PostGroupMemberV1Request) error {
	ctx = WithOperation(ctx, "group", "AddGroupMemberV1")
	if request.AthleteID <= 0 {
		return ErrGroupValidation
	}
	_, err := s.groupRepository.AddGroupMemberV1(ctx, database.AddGroupMemberV1Params{
		PGroupID:   groupID,
		PAthleteID: request.AthleteID,
	})
	return classifyGroupError(ctx, err)
}

func (s *groupService) RemoveGroupMemberV1(ctx context.Context, groupID, athleteID int64) error {
	ctx = WithOperation(ctx, "group", "RemoveGroupMemberV1")
	err := s.groupRepository.RemoveGroupMemberV1(ctx, database.RemoveGroupMemberV1Params{
		PGroupID:   groupID,
		PAthleteID: athleteID,
	})
	return classifyGroupError(ctx, err)
}

func (s *groupService) CreateGroupScheduleRuleV1(ctx context.Context, groupID int64, request model.PostGroupScheduleRuleV1Request) (model.GroupScheduleRuleV1Response, error) {
	ctx = WithOperation(ctx, "group", "CreateGroupScheduleRuleV1")
	params, err := prepareScheduleRuleParams(groupID, 0, request.Recurrence, request.OnceDate, request.DaysOfWeek, request.StartTime, request.EndTime, request.UntilDate, request.Note)
	if err != nil {
		return model.GroupScheduleRuleV1Response{}, err
	}

	rule, err := s.groupRepository.CreateGroupScheduleRuleV1(ctx, params)
	if err != nil {
		return model.GroupScheduleRuleV1Response{}, classifyGroupError(ctx, err)
	}

	return mapScheduleRule(rule), nil
}

func (s *groupService) GetGroupScheduleRulesV1(ctx context.Context, groupID int64) (model.GetGroupScheduleRulesV1Response, error) {
	ctx = WithOperation(ctx, "group", "GetGroupScheduleRulesV1")
	records, err := s.groupRepository.GetGroupScheduleRulesV1(ctx, groupID)
	if err != nil {
		return model.GetGroupScheduleRulesV1Response{}, classifyGroupError(ctx, err)
	}

	rules := make([]model.GroupScheduleRuleV1Response, 0, len(records))
	for _, record := range records {
		rules = append(rules, mapScheduleRule(record))
	}

	return model.GetGroupScheduleRulesV1Response{Rules: rules}, nil
}

func (s *groupService) UpdateGroupScheduleRuleV1(ctx context.Context, groupID, ruleID int64, request model.PutGroupScheduleRuleV1Request) (model.GroupScheduleRuleV1Response, error) {
	ctx = WithOperation(ctx, "group", "UpdateGroupScheduleRuleV1")
	params, err := prepareScheduleRuleParams(groupID, ruleID, request.Recurrence, request.OnceDate, request.DaysOfWeek, request.StartTime, request.EndTime, request.UntilDate, request.Note)
	if err != nil {
		return model.GroupScheduleRuleV1Response{}, err
	}

	rule, err := s.groupRepository.UpdateGroupScheduleRuleV1(ctx, database.UpdateGroupScheduleRuleV1Params{
		PGroupID:    params.PGroupID,
		PRuleID:     ruleID,
		PRecurrence: params.PRecurrence,
		POnceDate:   params.POnceDate,
		PDaysOfWeek: params.PDaysOfWeek,
		PStartTime:  params.PStartTime,
		PEndTime:    params.PEndTime,
		PUntilDate:  params.PUntilDate,
		PNote:       params.PNote,
	})
	if err != nil {
		return model.GroupScheduleRuleV1Response{}, classifyGroupError(ctx, err)
	}

	return mapScheduleRule(rule), nil
}

func (s *groupService) DeleteGroupScheduleRuleV1(ctx context.Context, groupID, ruleID int64) error {
	ctx = WithOperation(ctx, "group", "DeleteGroupScheduleRuleV1")
	err := s.groupRepository.DeleteGroupScheduleRuleV1(ctx, database.DeleteGroupScheduleRuleV1Params{
		PGroupID: groupID,
		PRuleID:  ruleID,
	})
	return classifyGroupError(ctx, err)
}

func (s *groupService) GetGroupAttendanceV1(ctx context.Context, groupID int64, query model.GetGroupAttendanceV1Query) (model.GetGroupAttendanceV1Response, error) {
	ctx = WithOperation(ctx, "group", "GetGroupAttendanceV1")
	if query.SessionID <= 0 {
		return model.GetGroupAttendanceV1Response{}, ErrGroupAttendanceValidation
	}

	session, err := s.groupRepository.GetTrainingSessionV1(ctx, query.SessionID)
	if err != nil {
		return model.GetGroupAttendanceV1Response{}, classifyGroupError(ctx, err)
	}
	if session.GroupID != groupID {
		return model.GetGroupAttendanceV1Response{}, ErrGroupAttendanceValidation
	}

	rows, err := s.groupRepository.GetGroupAttendanceV1(ctx, database.GetGroupAttendanceV1Params{
		PGroupID:   groupID,
		PSessionID: query.SessionID,
	})
	if err != nil {
		return model.GetGroupAttendanceV1Response{}, classifyGroupError(ctx, err)
	}

	resp := buildGroupAttendanceV1Response(session, rows)
	resp.PaymentAlerts, _ = s.loadPaymentAlertsForGroup(ctx, groupID)
	return resp, nil
}

func (s *groupService) PutGroupAttendanceV1(ctx context.Context, groupID int64, request model.PutGroupAttendanceV1Request) (model.GetGroupAttendanceV1Response, error) {
	ctx = WithOperation(ctx, "group", "PutGroupAttendanceV1")
	if request.SessionID <= 0 {
		return model.GetGroupAttendanceV1Response{}, ErrGroupAttendanceValidation
	}
	for _, mark := range request.Marks {
		if mark.AthleteID <= 0 || !isValidAttendanceStatus(mark.Status) {
			return model.GetGroupAttendanceV1Response{}, ErrGroupAttendanceValidation
		}
	}

	session, err := s.groupRepository.GetTrainingSessionV1(ctx, request.SessionID)
	if err != nil {
		return model.GetGroupAttendanceV1Response{}, classifyGroupError(ctx, err)
	}
	if session.GroupID != groupID {
		return model.GetGroupAttendanceV1Response{}, ErrGroupAttendanceValidation
	}

	rows, err := s.groupRepository.UpsertGroupAttendanceV1(ctx, database.UpsertGroupAttendanceV1Params{
		PGroupID:   groupID,
		PSessionID: request.SessionID,
		PMarks:     attendanceMarksToPgComposite(request.Marks),
	})
	if err != nil {
		return model.GetGroupAttendanceV1Response{}, classifyGroupError(ctx, err)
	}

	marks, warnings := parseUpsertAttendanceRows(rows)
	resp := mapGroupAttendanceSessionResponseWithWarnings(session, marks, warnings)
	resp.PaymentAlerts, _ = s.loadPaymentAlertsForGroup(ctx, groupID)
	return resp, nil
}

func (s *groupService) GetGroupTrainingSessionsV1(ctx context.Context, groupID int64, query model.GetGroupTrainingSessionsV1Query) (model.GetGroupTrainingSessionsV1Response, error) {
	ctx = WithOperation(ctx, "group", "GetGroupTrainingSessionsV1")
	if err := model.ValidateGetGroupTrainingSessionsV1Query(query); err != nil {
		return model.GetGroupTrainingSessionsV1Response{}, ErrGroupTrainingSessionsQuery
	}

	rows, err := s.groupRepository.ListGroupTrainingSessionsV1(ctx, database.ListGroupTrainingSessionsV1Params{
		PGroupID: groupID,
		PFrom:    dateOnlyToTime(query.From),
		PTo:      dateOnlyToTime(query.To),
	})
	if err != nil {
		return model.GetGroupTrainingSessionsV1Response{}, classifyGroupError(ctx, err)
	}

	sessions := make([]model.GroupTrainingSessionV1Response, 0, len(rows))
	for _, row := range rows {
		sessions = append(sessions, mapGroupTrainingSessionRow(row))
	}

	return model.GetGroupTrainingSessionsV1Response{
		Sessions: sessions,
		From:     query.From,
		To:       query.To,
		Total:    len(sessions),
	}, nil
}

func (s *groupService) CancelGroupTrainingSessionsV1(ctx context.Context, groupID int64, request model.PostGroupTrainingSessionsCancelV1Request) error {
	ctx = WithOperation(ctx, "group", "CancelGroupTrainingSessionsV1")
	if len(request.Slots) == 0 || len(request.Slots) > model.GroupTrainingSessionsMaxSlots {
		return ErrGroupTrainingSessionsQuery
	}

	var reason sql.NullString
	if request.Reason != nil {
		trimmed := strings.TrimSpace(*request.Reason)
		if trimmed != "" {
			reason = sql.NullString{String: trimmed, Valid: true}
		}
	}

	err := s.groupRepository.CancelTrainingSessionsV1(ctx, database.CancelTrainingSessionsV1Params{
		PGroupID:           groupID,
		PSlots:             trainingSessionSlotsToPgComposite(request.Slots),
		PCancelledByUserID: sql.NullInt64{},
		PReason:            reason,
	})
	return classifyGroupError(ctx, err)
}

func (s *groupService) RestoreGroupTrainingSessionsV1(ctx context.Context, groupID int64, request model.PostGroupTrainingSessionsRestoreV1Request) error {
	ctx = WithOperation(ctx, "group", "RestoreGroupTrainingSessionsV1")
	if len(request.Slots) == 0 || len(request.Slots) > model.GroupTrainingSessionsMaxSlots {
		return ErrGroupTrainingSessionsQuery
	}

	err := s.groupRepository.RestoreTrainingSessionsV1(ctx, database.RestoreTrainingSessionsV1Params{
		PGroupID: groupID,
		PSlots:   trainingSessionSlotsToPgComposite(request.Slots),
	})
	return classifyGroupError(ctx, err)
}

func (s *groupService) loadPaymentAlertsForGroup(ctx context.Context, groupID int64) ([]model.AthletePaymentAlertV1, error) {
	if s.paymentRepository == nil {
		return nil, nil
	}
	members, err := s.groupRepository.GetGroupMembersV1(ctx, groupID)
	if err != nil {
		return nil, err
	}
	ids := make([]int64, 0, len(members))
	for _, member := range members {
		ids = append(ids, member.AthleteID)
	}
	rows, err := s.paymentRepository.GetAthletePaymentAlertsV1(ctx, ids)
	if err != nil {
		return nil, err
	}
	alerts := make([]model.AthletePaymentAlertV1, 0, len(rows))
	for _, row := range rows {
		alerts = append(alerts, model.AthletePaymentAlertV1{
			AthleteID: row.AthleteID,
			Code:      row.Code,
			Label:     row.Label,
			Detail:    row.Detail,
		})
	}
	return alerts, nil
}

func prepareCreateGroupV1Params(request model.PostGroupV1Request) (database.CreateGroupV1Params, error) {
	if err := model.ValidateGroupCreateFieldLengths(request); err != nil {
		return database.CreateGroupV1Params{}, ErrGroupValidation
	}

	name := strings.TrimSpace(request.Name)
	if name == "" || len(request.CoachIDs) < 1 || request.HallID <= 0 || request.SpecializationID <= 0 {
		return database.CreateGroupV1Params{}, ErrGroupValidation
	}
	if err := model.ValidateGroupCoachIDsUnique(request.CoachIDs); err != nil {
		return database.CreateGroupV1Params{}, ErrGroupValidation
	}

	return database.CreateGroupV1Params{
		PName:             name,
		PCoachIds:         append([]int64(nil), request.CoachIDs...),
		PHallID:           request.HallID,
		PSpecializationID: request.SpecializationID,
		PAgeLabel:         optionalTrimmedNullString(request.AgeLabel),
		PNote:             optionalTrimmedNullString(request.Note),
	}, nil
}

func prepareUpdateGroupV1Params(id int64, request model.PutGroupV1Request) (database.UpdateGroupV1Params, error) {
	createShape := request.AsCreateShape()
	if err := model.ValidateGroupCreateFieldLengths(createShape); err != nil {
		return database.UpdateGroupV1Params{}, ErrGroupValidation
	}

	name := strings.TrimSpace(request.Name)
	if name == "" || len(request.CoachIDs) < 1 || request.SpecializationID <= 0 {
		return database.UpdateGroupV1Params{}, ErrGroupValidation
	}
	if err := model.ValidateGroupCoachIDsUnique(request.CoachIDs); err != nil {
		return database.UpdateGroupV1Params{}, ErrGroupValidation
	}
	activityStatus := strings.ToLower(strings.TrimSpace(request.ActivityStatus))
	if activityStatus != "active" && activityStatus != "inactive" {
		return database.UpdateGroupV1Params{}, ErrGroupValidation
	}

	return database.UpdateGroupV1Params{
		PID:               id,
		PName:             name,
		PCoachIds:         append([]int64(nil), request.CoachIDs...),
		PSpecializationID: request.SpecializationID,
		PAgeLabel:         optionalTrimmedNullString(request.AgeLabel),
		PNote:             optionalTrimmedNullString(request.Note),
		PActivityStatus:   activityStatus,
	}, nil
}

func prepareScheduleRuleParams(
	groupID, ruleID int64,
	recurrence string,
	onceDate *model.DateOnly,
	days []int,
	startTime, endTime model.TimeOnly,
	untilDate *model.DateOnly,
	note *string,
) (database.CreateGroupScheduleRuleV1Params, error) {
	recurrence = strings.ToLower(strings.TrimSpace(recurrence))
	if recurrence == "" {
		return database.CreateGroupScheduleRuleV1Params{}, ErrGroupScheduleRuleValidation
	}
	if startTime.Time.IsZero() || endTime.Time.IsZero() {
		return database.CreateGroupScheduleRuleV1Params{}, ErrGroupScheduleRuleValidation
	}

	params := database.CreateGroupScheduleRuleV1Params{
		PGroupID:    groupID,
		PRecurrence: recurrence,
		PStartTime:  model.TimeOnlyToPgTime(startTime),
		PEndTime:    model.TimeOnlyToPgTime(endTime),
		PNote:       optionalTrimmedNullString(note),
	}
	_ = ruleID

	if onceDate != nil && !onceDate.Time.IsZero() {
		params.POnceDate = sql.NullTime{Time: dateOnlyToTime(*onceDate), Valid: true}
	}
	if untilDate != nil && !untilDate.Time.IsZero() {
		params.PUntilDate = sql.NullTime{Time: dateOnlyToTime(*untilDate), Valid: true}
	}

	switch recurrence {
	case "weekly":
		if err := model.ValidateScheduleRuleDays(days); err != nil {
			return database.CreateGroupScheduleRuleV1Params{}, ErrGroupScheduleRuleValidation
		}
		params.PDaysOfWeek = intSliceToInt32(days)
	case "once":
		if onceDate == nil || onceDate.Time.IsZero() {
			return database.CreateGroupScheduleRuleV1Params{}, ErrGroupScheduleRuleValidation
		}
	case "daily":
	default:
		return database.CreateGroupScheduleRuleV1Params{}, ErrGroupScheduleRuleValidation
	}

	if note != nil && strings.TrimSpace(*note) != "" {
		if len([]rune(strings.TrimSpace(*note))) > model.ScheduleRuleNoteMax {
			return database.CreateGroupScheduleRuleV1Params{}, ErrGroupScheduleRuleValidation
		}
	}

	return params, nil
}

func intSliceToInt32(values []int) []int32 {
	out := make([]int32, 0, len(values))
	for _, v := range values {
		out = append(out, int32(v))
	}
	return out
}

func mapEnrichedGroupRow(record database.GetGroupV1Row) model.GroupV1Response {
	coaches := zipGroupCoaches(
		record.CoachIds,
		record.CoachLastNames,
		record.CoachFirstNames,
		record.CoachPatronymics,
		record.CoachActivityStatuses,
	)
	return mapEnrichedGroupRowGeneric(record, coaches)
}

func mapEnrichedGroupRowFromList(record database.GetGroupsV1Row) model.GroupV1Response {
	coaches := zipGroupCoaches(
		record.CoachIds,
		record.CoachLastNames,
		record.CoachFirstNames,
		record.CoachPatronymics,
		record.CoachActivityStatuses,
	)
	return mapEnrichedGroupRowFromListGeneric(record, coaches)
}

func mapEnrichedGroupRowGeneric(record database.GetGroupV1Row, coaches []model.GroupCoachEmbedV1) model.GroupV1Response {
	return buildGroupV1Response(
		record.ID,
		record.Name,
		record.HallID,
		record.SpecializationID,
		record.SpecializationName,
		record.SpecializationArchived,
		record.AgeLabel,
		record.Note,
		record.ActivityStatus,
		record.ArchivedAt,
		record.CreatedAt,
		record.UpdatedAt,
		record.MembersCount,
		record.ScheduleSummary,
		coaches,
		record.HallName,
		record.HallActivityStatus,
		record.BranchID,
		record.BranchName,
	)
}

func mapEnrichedGroupRowFromListGeneric(record database.GetGroupsV1Row, coaches []model.GroupCoachEmbedV1) model.GroupV1Response {
	return buildGroupV1Response(
		record.ID,
		record.Name,
		record.HallID,
		record.SpecializationID,
		record.SpecializationName,
		record.SpecializationArchived,
		record.AgeLabel,
		record.Note,
		record.ActivityStatus,
		record.ArchivedAt,
		record.CreatedAt,
		record.UpdatedAt,
		record.MembersCount,
		record.ScheduleSummary,
		coaches,
		record.HallName,
		record.HallActivityStatus,
		record.BranchID,
		record.BranchName,
	)
}

func buildGroupV1Response(
	id int64,
	name string,
	hallID int64,
	specializationID int64,
	specializationName interface{},
	specializationArchived bool,
	ageLabel interface{},
	note interface{},
	activityStatus database.RootGroupActivityStatus,
	archivedAt interface{},
	createdAt, updatedAt time.Time,
	membersCount int64,
	scheduleSummary interface{},
	coaches []model.GroupCoachEmbedV1,
	hallName string,
	hallActivityStatus database.RootHallActivityStatus,
	branchID interface{},
	branchName interface{},
) model.GroupV1Response {
	return model.GroupV1Response{
		ID:                     id,
		Name:                   name,
		HallID:                 hallID,
		SpecializationID:       specializationID,
		SpecializationName:     interfaceToString(specializationName),
		SpecializationArchived: specializationArchived,
		ActivityStatus:         string(activityStatus),
		MembersCount:           membersCount,
		CreatedAt:              createdAt,
		UpdatedAt:              updatedAt,
		AgeLabel:               interfaceToOptionalString(ageLabel),
		Note:                   interfaceToOptionalString(note),
		ScheduleSummary:        interfaceToOptionalString(scheduleSummary),
		ArchivedAt:             interfaceToOptionalTime(archivedAt),
		Coaches:                coaches,
		Hall: model.GroupHallEmbedV1{
			ID:             hallID,
			Name:           hallName,
			BranchID:       interfaceToOptionalInt64(branchID),
			BranchName:     interfaceToOptionalString(branchName),
			ActivityStatus: string(hallActivityStatus),
		},
	}
}

func zipGroupCoaches(
	ids []int64,
	lastNames, firstNames, patronymics []string,
	statuses []database.RootCoachActivityStatus,
) []model.GroupCoachEmbedV1 {
	if len(ids) == 0 {
		return []model.GroupCoachEmbedV1{}
	}
	out := make([]model.GroupCoachEmbedV1, 0, len(ids))
	for i, id := range ids {
		embed := model.GroupCoachEmbedV1{ID: id, ActivityStatus: "active"}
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
		if i < len(statuses) {
			embed.ActivityStatus = string(statuses[i])
		}
		out = append(out, embed)
	}
	return out
}

func mapGroupMemberRow(record database.GetGroupMembersV1Row) model.GroupMemberV1Response {
	return model.GroupMemberV1Response{
		AthleteID:      record.AthleteID,
		LastName:       record.LastName,
		FirstName:      record.FirstName,
		Patronymic:     interfaceToOptionalString(record.Patronymic),
		Phone:          interfaceToOptionalString(record.Phone),
		BirthDate:      model.DateOnly{Time: record.BirthDate},
		ActivityStatus: string(record.ActivityStatus),
		CreatedAt:      record.MemberCreatedAt,
	}
}

func buildGroupAttendanceV1Response(session database.GetTrainingSessionV1Row, rows []database.GetGroupAttendanceV1Row) model.GetGroupAttendanceV1Response {
	marks := make([]model.AttendanceMarkResponseV1, 0, len(rows))
	for _, record := range rows {
		marks = append(marks, mapAttendanceMarkRow(record.AthleteID, database.RootAttendanceStatus(record.Status), record.UpdatedAt))
	}
	return mapGroupAttendanceSessionResponse(session, marks)
}

func mapGroupAttendanceSessionResponse(session database.GetTrainingSessionV1Row, marks []model.AttendanceMarkResponseV1) model.GetGroupAttendanceV1Response {
	return model.GetGroupAttendanceV1Response{
		GroupID:        session.GroupID,
		SessionID:      session.ID,
		RuleID:         session.RuleID,
		OccurrenceDate: model.DateOnly{Time: session.OccurrenceDate},
		StartTime:      model.PgTimeToTimeOnly(session.StartTime),
		EndTime:        model.PgTimeToTimeOnly(session.EndTime),
		Marks:          marks,
	}
}

func mapAttendanceMarkRow(athleteID int64, status database.RootAttendanceStatus, updatedAt time.Time) model.AttendanceMarkResponseV1 {
	return model.AttendanceMarkResponseV1{
		AthleteID: athleteID,
		Status:    string(status),
		UpdatedAt: updatedAt,
	}
}

func attendanceMarksToPgComposite(marks []model.AttendanceMarkV1) []string {
	if len(marks) == 0 {
		return nil
	}
	out := make([]string, len(marks))
	for i, mark := range marks {
		out[i] = fmt.Sprintf("(%d,%s)", mark.AthleteID, mark.Status)
	}
	return out
}

func trainingSessionSlotsToPgComposite(slots []model.GroupTrainingSessionSlotV1) []string {
	out := make([]string, len(slots))
	for i, slot := range slots {
		start := model.TimeOnlyToPgTime(slot.StartTime)
		out[i] = fmt.Sprintf("(%d,%s,%s)", slot.RuleID, slot.OccurrenceDate.Time.Format("2006-01-02"), start.Format("15:04:05"))
	}
	return out
}

func mapGroupTrainingSessionRow(row database.ListGroupTrainingSessionsV1Row) model.GroupTrainingSessionV1Response {
	resp := model.GroupTrainingSessionV1Response{
		RuleID:         row.RuleID,
		OccurrenceDate: model.DateOnly{Time: row.OccurrenceDate},
		StartTime:      model.PgTimeToTimeOnly(row.StartTime),
		EndTime:        model.PgTimeToTimeOnly(row.EndTime),
		Status:         row.Status,
		Hall: model.GroupTrainingSessionHallEmbedV1{
			ID:         row.HallID,
			Name:       row.HallName,
			BranchID:   row.BranchID,
			BranchName: row.BranchName,
		},
		Coaches: zipGroupTrainingSessionCoaches(
			row.CoachIds,
			row.CoachLastNames,
			row.CoachFirstNames,
			row.CoachPatronymics,
		),
	}
	if row.SessionID > 0 {
		id := row.SessionID
		resp.SessionID = &id
	}
	return resp
}

func zipGroupTrainingSessionCoaches(ids []int64, lastNames, firstNames, patronymics []string) []model.GroupTrainingSessionCoachEmbedV1 {
	if len(ids) == 0 {
		return []model.GroupTrainingSessionCoachEmbedV1{}
	}
	out := make([]model.GroupTrainingSessionCoachEmbedV1, 0, len(ids))
	for i, id := range ids {
		embed := model.GroupTrainingSessionCoachEmbedV1{ID: id}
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

func interfaceToBool(value interface{}) bool {
	switch v := value.(type) {
	case bool:
		return v
	case *bool:
		if v == nil {
			return false
		}
		return *v
	default:
		return false
	}
}

func isValidAttendanceStatus(status string) bool {
	switch strings.ToLower(strings.TrimSpace(status)) {
	case "present", "absent", "sick":
		return true
	default:
		return false
	}
}

func mapScheduleRule(record database.RootGroupScheduleRule) model.GroupScheduleRuleV1Response {
	response := model.GroupScheduleRuleV1Response{
		ID:         record.ID,
		GroupID:    record.GroupID,
		Recurrence: string(record.Recurrence),
		StartTime:  model.PgTimeToTimeOnly(record.StartTime),
		EndTime:    model.PgTimeToTimeOnly(record.EndTime),
		CreatedAt:  record.CreatedAt,
		UpdatedAt:  record.UpdatedAt,
	}
	if record.OnceDate.Valid {
		d := model.DateOnly{Time: record.OnceDate.Time}
		response.OnceDate = &d
	}
	if record.UntilDate.Valid {
		d := model.DateOnly{Time: record.UntilDate.Time}
		response.UntilDate = &d
	}
	if len(record.DaysOfWeek) > 0 {
		days := make([]int, 0, len(record.DaysOfWeek))
		for _, day := range record.DaysOfWeek {
			days = append(days, int(day))
		}
		response.DaysOfWeek = days
	}
	if record.Note.Valid {
		value := record.Note.String
		response.Note = &value
	}
	return response
}

func classifyGroupError(ctx context.Context, err error) error {
	if err == nil {
		return nil
	}
	var pqErr *pq.Error
	if errors.As(err, &pqErr) {
		switch pqErr.Code {
		case database.PgErrNoDataFound:
			lower := strings.ToLower(pqErr.Message)
			switch {
			case strings.Contains(lower, "schedule rule"):
				return ErrGroupScheduleRuleNotFound
			case strings.Contains(lower, "training session"):
				return ErrGroupAttendanceValidation
			case strings.Contains(lower, "session is not cancelled"):
				return ErrSessionNotCancelled
			case strings.Contains(lower, "session does not belong"):
				return ErrGroupAttendanceValidation
			case strings.Contains(lower, "athlete is not in group"):
				return ErrGroupMemberNotFound
			case strings.Contains(lower, "athlete"):
				return ErrAthleteNotFound
			case strings.Contains(lower, "coach"):
				return ErrCoachNotFound
			case strings.Contains(lower, "hall"):
				return ErrHallNotFound
			default:
				return ErrGroupNotFound
			}
		case database.PgErrUniqueViolation:
			lower := strings.ToLower(pqErr.Message)
			if strings.Contains(lower, "already in group") {
				return ErrGroupMemberAlreadyExists
			}
			return ErrGroupNameConflict
		case database.PgErrDatetimeFieldOverflow, database.PgErrInvalidDatetimeFormat:
			return ErrGroupScheduleRuleValidation
		case database.PgErrInvalidTextRepresentation:
			return ErrGroupAttendanceValidation
		case database.PgErrInvalidParameterValue:
			lower := strings.ToLower(pqErr.Message)
			if strings.Contains(lower, "training session cancelled") {
				return ErrSessionCancelled
			}
			if strings.Contains(lower, "past session not allowed") {
				return ErrPastSessionNotAllowed
			}
			if strings.Contains(lower, "slot not in schedule") {
				return ErrSlotNotInSchedule
			}
			if strings.Contains(lower, "session is not cancelled") {
				return ErrSessionNotCancelled
			}
			if strings.Contains(lower, "date range too large") || strings.Contains(lower, "invalid date range") || strings.Contains(lower, "from and to are required") {
				return ErrGroupTrainingSessionsQuery
			}
			if strings.Contains(lower, "slots are required") || strings.Contains(lower, "too many slots") {
				return ErrGroupTrainingSessionsQuery
			}
			if strings.Contains(lower, "athlete is not in group for attendance") {
				return ErrGroupAttendanceAthleteNotInGroup
			}
			if strings.Contains(lower, "cannot activate group while hall is inactive") {
				return ErrGroupCannotActivateInactiveHall
			}
			if strings.Contains(lower, "coach_ids") || strings.Contains(lower, "coach must be active") || strings.Contains(lower, "hall must be active") {
				return ErrGroupValidation
			}
			if strings.Contains(lower, "athlete must be active") {
				return ErrGroupValidation
			}
			if strings.Contains(lower, "invalid athlete_id") {
				return ErrGroupAttendanceValidation
			}
			if strings.Contains(lower, "invalid activity_status filter") || strings.Contains(lower, "invalid limit") {
				return ErrGroupListQuery
			}
			if strings.Contains(lower, "recurrence") || strings.Contains(lower, "time") || strings.Contains(lower, "date") || strings.Contains(lower, "days_of_week") {
				return ErrGroupScheduleRuleValidation
			}
			return ErrGroupValidation
		}
	}
	LogUnexpectedServiceError(ctx, "group", err)
	return err
}

func normalizeGroupsPagination(limit, offset int) (int, int) {
	if limit <= 0 {
		limit = model.GroupsListDefaultLimit
	}
	if offset < 0 {
		offset = 0
	}
	return limit, offset
}

func interfaceToString(value interface{}) string {
	if value == nil {
		return ""
	}
	switch v := value.(type) {
	case string:
		return v
	case []byte:
		return string(v)
	default:
		return fmt.Sprint(v)
	}
}

func interfaceToOptionalString(value interface{}) *string {
	if value == nil {
		return nil
	}
	var raw string
	switch v := value.(type) {
	case string:
		raw = v
	case []byte:
		raw = string(v)
	default:
		raw = fmt.Sprint(v)
	}
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return nil
	}
	return &raw
}

func interfaceToOptionalTime(value interface{}) *time.Time {
	if value == nil {
		return nil
	}
	switch v := value.(type) {
	case time.Time:
		return &v
	case *time.Time:
		return v
	default:
		return nil
	}
}

func interfaceToOptionalInt64(value interface{}) *int64 {
	if value == nil {
		return nil
	}
	switch v := value.(type) {
	case int64:
		return &v
	case int32:
		n := int64(v)
		return &n
	case int:
		n := int64(v)
		return &n
	case string:
		n, err := strconv.ParseInt(strings.TrimSpace(v), 10, 64)
		if err != nil {
			return nil
		}
		return &n
	default:
		return nil
	}
}
