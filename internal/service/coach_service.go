package service

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"time"

	"github.com/WhiteMaks/go_academy_portal_service/autogenerate/database"
	"github.com/WhiteMaks/go_academy_portal_service/internal/model"
	"github.com/WhiteMaks/go_academy_portal_service/internal/repository"
	"github.com/WhiteMaks/go_academy_portal_service/util"
	"github.com/lib/pq"
)

var (
	ErrCoachValidation    = errors.New("coach validation failed")
	ErrCoachNotFound      = errors.New("coach not found")
	ErrCoachPhoneConflict = errors.New("coach with the same phone already exists")
	ErrCoachListQuery     = errors.New("invalid coaches list query")
)

type CoachService interface {
	CreateCoachV1(ctx context.Context, request model.PostCoachV1Request) (model.CoachV1Response, error)
	GetCoachesV1(ctx context.Context, query model.GetCoachesV1Query) (model.GetCoachesV1Response, error)
	GetCoachV1(ctx context.Context, id int64) (model.CoachV1Response, error)
	UpdateCoachV1(ctx context.Context, id int64, request model.PutCoachV1Request) (model.CoachV1Response, error)
}

type coachService struct {
	coachRepository repository.CoachRepository
}

func NewCoachService(coachRepository repository.CoachRepository) CoachService {
	return &coachService{coachRepository: coachRepository}
}

func (s *coachService) CreateCoachV1(ctx context.Context, request model.PostCoachV1Request) (model.CoachV1Response, error) {
	ctx = WithOperation(ctx, "coach", "CreateCoachV1")
	params, err := prepareCreateCoachV1Params(request)
	if err != nil {
		return model.CoachV1Response{}, err
	}

	created, err := s.coachRepository.CreateCoachV1(ctx, params)
	if err != nil {
		return model.CoachV1Response{}, classifyCoachError(ctx, err)
	}

	return s.GetCoachV1(ctx, created.ID)
}

func (s *coachService) GetCoachesV1(ctx context.Context, query model.GetCoachesV1Query) (model.GetCoachesV1Response, error) {
	ctx = WithOperation(ctx, "coach", "GetCoachesV1")
	if err := model.ValidateGetCoachesV1Query(query); err != nil {
		return model.GetCoachesV1Response{}, ErrCoachListQuery
	}

	limit, offset := normalizeCoachesPagination(query.Limit, query.Offset)
	searchQuery := strings.TrimSpace(query.Q)

	listParams := database.GetCoachesV1Params{
		PLimit:  sqlNullInt32(limit),
		POffset: sqlNullInt32(offset),
	}
	if searchQuery != "" {
		listParams.PQ = sql.NullString{String: searchQuery, Valid: true}
	}

	records, err := s.coachRepository.GetCoachesV1(ctx, listParams)
	if err != nil {
		return model.GetCoachesV1Response{}, err
	}

	countQ := sql.NullString{}
	if searchQuery != "" {
		countQ = sql.NullString{String: searchQuery, Valid: true}
	}
	total, err := s.coachRepository.CountCoachesV1(ctx, countQ)
	if err != nil {
		return model.GetCoachesV1Response{}, err
	}

	coaches := make([]model.CoachV1Response, 0, len(records))
	for _, record := range records {
		coaches = append(coaches, mapCoachEnrichedListRow(record))
	}

	return model.GetCoachesV1Response{
		Coaches: coaches,
		Total:   total,
		Limit:   limit,
		Offset:  offset,
	}, nil
}

func (s *coachService) GetCoachV1(ctx context.Context, id int64) (model.CoachV1Response, error) {
	ctx = WithOperation(ctx, "coach", "GetCoachV1")
	record, err := s.coachRepository.GetCoachV1(ctx, id)
	if err != nil {
		return model.CoachV1Response{}, classifyCoachError(ctx, err)
	}
	return mapCoachEnrichedRow(record), nil
}

func (s *coachService) UpdateCoachV1(ctx context.Context, id int64, request model.PutCoachV1Request) (model.CoachV1Response, error) {
	ctx = WithOperation(ctx, "coach", "UpdateCoachV1")
	params, err := prepareUpdateCoachV1Params(id, request)
	if err != nil {
		return model.CoachV1Response{}, err
	}

	_, err = s.coachRepository.UpdateCoachV1(ctx, params)
	if err != nil {
		return model.CoachV1Response{}, classifyCoachError(ctx, err)
	}

	return s.GetCoachV1(ctx, id)
}

func prepareUpdateCoachV1Params(id int64, request model.PutCoachV1Request) (database.UpdateCoachV1Params, error) {
	createParams, err := prepareCreateCoachV1Params(request.AsCreateShape())
	if err != nil {
		return database.UpdateCoachV1Params{}, err
	}

	return database.UpdateCoachV1Params{
		PID:                         id,
		PLastName:                   createParams.PLastName,
		PFirstName:                  createParams.PFirstName,
		PPatronymic:                 createParams.PPatronymic,
		PPhone:                      createParams.PPhone,
		PSpecializationIds:          createParams.PSpecializationIds,
		PNote:                       createParams.PNote,
		PActivityStatus:             request.ActivityStatus,
		PBirthDate:                  createParams.PBirthDate,
		PKyokushinQualificationCode: createParams.PKyokushinQualificationCode,
	}, nil
}

func prepareCreateCoachV1Params(request model.PostCoachV1Request) (database.CreateCoachV1Params, error) {
	if err := model.ValidateCoachCreateFieldLengths(request); err != nil {
		return database.CreateCoachV1Params{}, ErrCoachValidation
	}

	lastName := strings.TrimSpace(request.LastName)
	firstName := strings.TrimSpace(request.FirstName)
	if lastName == "" || firstName == "" || len(request.SpecializationIDs) < 1 {
		return database.CreateCoachV1Params{}, ErrCoachValidation
	}

	phone, err := normalizeCoachPhone(request.Phone)
	if err != nil {
		return database.CreateCoachV1Params{}, err
	}

	if request.BirthDate.Time.IsZero() {
		return database.CreateCoachV1Params{}, ErrCoachValidation
	}
	if err := model.ValidateCoachCreateBirthDates(request.BirthDate); err != nil {
		return database.CreateCoachV1Params{}, ErrCoachValidation
	}

	return database.CreateCoachV1Params{
		PLastName:                   lastName,
		PFirstName:                  firstName,
		PPatronymic:                 optionalTrimmedNullString(request.Patronymic),
		PBirthDate:                  dateOnlyToTime(request.BirthDate),
		PPhone:                      phone,
		PSpecializationIds:          append([]int64(nil), request.SpecializationIDs...),
		PNote:                       optionalTrimmedNullString(request.Note),
		PKyokushinQualificationCode: kyokushinQualificationNullString(request.KyokushinQualificationCode),
	}, nil
}

func mapCoachEnrichedRow(record database.GetCoachV1Row) model.CoachV1Response {
	response := mapCoachEnrichedFields(
		record.ID,
		record.LastName,
		record.FirstName,
		record.Patronymic,
		record.BirthDate,
		record.Phone,
		record.Note,
		record.ActivityStatus,
		record.ArchivedAt,
		record.CreatedAt,
		record.UpdatedAt,
		record.SpecializationIds,
		stringSliceFromDB(record.SpecializationNames),
	)
	response.KyokushinQualificationCode = kyokushinQualificationPtrFromDB(record.KyokushinQualificationCode)
	return response
}

func mapCoachEnrichedListRow(record database.GetCoachesV1Row) model.CoachV1Response {
	response := mapCoachEnrichedFields(
		record.ID,
		record.LastName,
		record.FirstName,
		record.Patronymic,
		record.BirthDate,
		record.Phone,
		record.Note,
		record.ActivityStatus,
		record.ArchivedAt,
		record.CreatedAt,
		record.UpdatedAt,
		record.SpecializationIds,
		stringSliceFromDB(record.SpecializationNames),
	)
	response.GroupsCount = &record.GroupsCount
	response.KyokushinQualificationCode = kyokushinQualificationPtrFromDB(record.KyokushinQualificationCode)
	return response
}

func mapCoachEnrichedFields(
	id int64,
	lastName, firstName string,
	patronymic interface{},
	birthDate time.Time,
	phone string,
	note interface{},
	activityStatus database.RootCoachActivityStatus,
	archivedAt interface{},
	createdAt, updatedAt time.Time,
	ids []int64,
	names []string,
) model.CoachV1Response {
	response := model.CoachV1Response{
		ID:                id,
		LastName:          lastName,
		FirstName:         firstName,
		BirthDate:         model.DateOnly{Time: birthDate},
		Phone:             phone,
		SpecializationIDs: append([]int64(nil), ids...),
		Specializations:   zipCoachSpecializations(ids, names),
		ActivityStatus:    string(activityStatus),
		CreatedAt:         createdAt,
		UpdatedAt:         updatedAt,
	}
	response.Patronymic = interfaceToOptionalString(patronymic)
	response.Note = interfaceToOptionalString(note)
	response.ArchivedAt = interfaceToOptionalTime(archivedAt)
	return response
}

func zipCoachSpecializations(ids []int64, names []string) []model.CoachSpecializationEmbedV1 {
	out := make([]model.CoachSpecializationEmbedV1, 0, len(ids))
	for i, id := range ids {
		name := ""
		if i < len(names) {
			name = names[i]
		}
		out = append(out, model.CoachSpecializationEmbedV1{ID: id, Name: name})
	}
	return out
}

func stringSliceFromDB(value interface{}) []string {
	switch v := value.(type) {
	case []string:
		return v
	case pq.StringArray:
		return []string(v)
	case []byte:
		return parsePostgresStringArrayBytes(v)
	case string:
		return parsePostgresStringArrayBytes([]byte(v))
	case nil:
		return nil
	default:
		return nil
	}
}

func parsePostgresStringArrayBytes(raw []byte) []string {
	if len(raw) == 0 {
		return nil
	}
	var arr pq.StringArray
	if err := pq.Array(&arr).Scan(raw); err != nil {
		return nil
	}
	return []string(arr)
}

func classifyCoachError(ctx context.Context, err error) error {
	var pqErr *pq.Error
	if errors.As(err, &pqErr) {
		switch pqErr.Code {
		case database.PgErrNoDataFound:
			return ErrCoachNotFound
		case database.PgErrUniqueViolation:
			return ErrCoachPhoneConflict
		case database.PgErrInvalidParameterValue:
			return mapCoachValidationMessage(pqErr.Message)
		}
	}
	LogUnexpectedServiceError(ctx, "coach", err)
	return err
}

func mapCoachValidationMessage(message string) error {
	lower := strings.ToLower(message)
	switch {
	case strings.Contains(lower, "phone"), strings.Contains(lower, "specialization"):
		return ErrCoachValidation
	default:
		return ErrCoachValidation
	}
}

func normalizeCoachPhone(raw string) (string, error) {
	normalized, err := util.NormalizePhoneE164(raw)
	if err != nil {
		return "", ErrCoachValidation
	}
	if len(normalized) > model.CoachPhoneMaxLen {
		return "", ErrCoachValidation
	}
	return normalized, nil
}

func normalizeCoachesPagination(limit, offset int) (int, int) {
	if limit <= 0 {
		limit = model.CoachesListDefaultLimit
	}
	if offset < 0 {
		offset = 0
	}
	return limit, offset
}
