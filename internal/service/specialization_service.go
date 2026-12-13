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

var (
	ErrSpecializationValidation   = errors.New("specialization validation failed")
	ErrSpecializationNotFound     = errors.New("specialization not found")
	ErrSpecializationNameConflict = errors.New("specialization with the same name already exists")
	ErrSpecializationListQuery    = errors.New("invalid specializations list query")
)

type SpecializationService interface {
	CreateSpecializationV1(ctx context.Context, request model.PostSpecializationV1Request) (model.SpecializationV1Response, error)
	GetSpecializationsV1(ctx context.Context, query model.GetSpecializationsV1Query) (model.GetSpecializationsV1Response, error)
	GetSpecializationV1(ctx context.Context, id int64) (model.SpecializationV1Response, error)
	UpdateSpecializationV1(ctx context.Context, id int64, request model.PutSpecializationV1Request) (model.SpecializationV1Response, error)
}

type specializationService struct {
	specializationRepository repository.SpecializationRepository
}

func NewSpecializationService(specializationRepository repository.SpecializationRepository) SpecializationService {
	return &specializationService{specializationRepository: specializationRepository}
}

func (s *specializationService) CreateSpecializationV1(ctx context.Context, request model.PostSpecializationV1Request) (model.SpecializationV1Response, error) {
	ctx = WithOperation(ctx, "specialization", "CreateSpecializationV1")
	name, err := prepareSpecializationName(request.Name)
	if err != nil {
		return model.SpecializationV1Response{}, err
	}

	record, err := s.specializationRepository.CreateSpecializationV1(ctx, name)
	if err != nil {
		return model.SpecializationV1Response{}, classifySpecializationError(ctx, err)
	}

	return mapSpecializationRecordToResponse(record, false), nil
}

func (s *specializationService) GetSpecializationsV1(ctx context.Context, query model.GetSpecializationsV1Query) (model.GetSpecializationsV1Response, error) {
	ctx = WithOperation(ctx, "specialization", "GetSpecializationsV1")
	if err := model.ValidateGetSpecializationsV1Query(query); err != nil {
		return model.GetSpecializationsV1Response{}, ErrSpecializationListQuery
	}

	limit, offset := normalizeSpecializationsPagination(query.Limit, query.Offset)
	searchQuery := strings.TrimSpace(query.Q)

	listParams := database.GetSpecializationsV1Params{
		PLimit:  sqlNullInt32(limit),
		POffset: sqlNullInt32(offset),
	}
	countParams := database.CountSpecializationsV1Params{}

	if searchQuery != "" {
		q := sql.NullString{String: searchQuery, Valid: true}
		listParams.PQ = q
		countParams.PQ = q
	}
	if query.ActivityStatus != nil {
		status := sql.NullString{String: strings.ToLower(strings.TrimSpace(*query.ActivityStatus)), Valid: true}
		listParams.PActivityStatus = status
		countParams.PActivityStatus = status
	}
	if query.IncludeArchived != nil {
		listParams.PIncludeArchived = sql.NullBool{Bool: *query.IncludeArchived, Valid: true}
		countParams.PIncludeArchived = listParams.PIncludeArchived
	}

	records, err := s.specializationRepository.GetSpecializationsV1(ctx, listParams)
	if err != nil {
		return model.GetSpecializationsV1Response{}, err
	}

	total, err := s.specializationRepository.CountSpecializationsV1(ctx, countParams)
	if err != nil {
		return model.GetSpecializationsV1Response{}, err
	}

	items := make([]model.SpecializationV1Response, 0, len(records))
	for _, record := range records {
		items = append(items, mapSpecializationListRowToResponse(record))
	}

	return model.GetSpecializationsV1Response{
		Specializations: items,
		Total:           total,
		Limit:           limit,
		Offset:          offset,
	}, nil
}

func (s *specializationService) GetSpecializationV1(ctx context.Context, id int64) (model.SpecializationV1Response, error) {
	ctx = WithOperation(ctx, "specialization", "GetSpecializationV1")
	record, err := s.specializationRepository.GetSpecializationV1(ctx, id)
	if err != nil {
		return model.SpecializationV1Response{}, classifySpecializationError(ctx, err)
	}
	return mapSpecializationRecordToResponse(record, false), nil
}

func (s *specializationService) UpdateSpecializationV1(ctx context.Context, id int64, request model.PutSpecializationV1Request) (model.SpecializationV1Response, error) {
	ctx = WithOperation(ctx, "specialization", "UpdateSpecializationV1")
	name, err := prepareSpecializationName(request.Name)
	if err != nil {
		return model.SpecializationV1Response{}, err
	}

	activityStatus := strings.ToLower(strings.TrimSpace(request.ActivityStatus))
	if activityStatus != "active" && activityStatus != "inactive" {
		return model.SpecializationV1Response{}, ErrSpecializationValidation
	}

	record, err := s.specializationRepository.UpdateSpecializationV1(ctx, database.UpdateSpecializationV1Params{
		PID:             id,
		PName:           name,
		PActivityStatus: activityStatus,
		PArchive:        sql.NullBool{Bool: request.Archive, Valid: true},
	})
	if err != nil {
		return model.SpecializationV1Response{}, classifySpecializationError(ctx, err)
	}

	return mapSpecializationRecordToResponse(record, false), nil
}

func prepareSpecializationName(raw string) (string, error) {
	if err := model.ValidateSpecializationCreateFieldLengths(model.PostSpecializationV1Request{Name: raw}); err != nil {
		return "", ErrSpecializationValidation
	}
	name := strings.TrimSpace(raw)
	if name == "" {
		return "", ErrSpecializationValidation
	}
	return name, nil
}

func mapSpecializationRecordToResponse(record database.RootSpecialization, withCounts bool) model.SpecializationV1Response {
	response := model.SpecializationV1Response{
		ID:             record.ID,
		Name:           record.Name,
		ActivityStatus: string(record.ActivityStatus),
		CreatedAt:      record.CreatedAt,
		UpdatedAt:      record.UpdatedAt,
	}
	if record.ArchivedAt.Valid {
		value := record.ArchivedAt.Time
		response.ArchivedAt = &value
	}
	_ = withCounts
	return response
}

func mapSpecializationListRowToResponse(record database.GetSpecializationsV1Row) model.SpecializationV1Response {
	response := model.SpecializationV1Response{
		ID:             record.ID,
		Name:           record.Name,
		ActivityStatus: string(record.ActivityStatus),
		CreatedAt:      record.CreatedAt,
		UpdatedAt:      record.UpdatedAt,
		GroupsCount:    &record.GroupsCount,
		CoachesCount:   &record.CoachesCount,
	}
	if t := interfaceToOptionalTime(record.ArchivedAt); t != nil {
		response.ArchivedAt = t
	}
	return response
}

func classifySpecializationError(ctx context.Context, err error) error {
	var pqErr *pq.Error
	if errors.As(err, &pqErr) {
		switch pqErr.Code {
		case database.PgErrNoDataFound:
			return ErrSpecializationNotFound
		case database.PgErrUniqueViolation:
			return ErrSpecializationNameConflict
		case database.PgErrInvalidParameterValue:
			return ErrSpecializationValidation
		}
	}
	LogUnexpectedServiceError(ctx, "specialization", err)
	return err
}

func normalizeSpecializationsPagination(limit, offset int) (int, int) {
	if limit <= 0 {
		limit = model.SpecializationsListDefaultLimit
	}
	if offset < 0 {
		offset = 0
	}
	return limit, offset
}
