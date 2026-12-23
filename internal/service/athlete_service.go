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
	ErrAthleteValidation          = errors.New("athlete validation failed")
	ErrAthleteNotFound            = errors.New("athlete not found")
	ErrAthletePhoneConflict       = errors.New("athlete with the same phone already exists")
	ErrAthleteParentPartial       = errors.New("fill all parent fields or leave the parent block empty")
	ErrAthleteIdentityPartial     = errors.New("fill all identity document fields or leave the identity block empty")
	ErrAthleteListQuery           = errors.New("invalid athletes list query")
	ErrAthleteLinkedSelf          = errors.New("cannot link athlete to self")
	ErrAthleteLinkedInactive      = errors.New("linked athlete must be active")
	ErrAthleteLinkedAlreadyExists = errors.New("athletes already linked")
	ErrAthleteLinkedPeerNotFound  = errors.New("linked peer not found")
)

type AthleteService interface {
	CreateAthleteV1(ctx context.Context, request model.PostAthleteV1Request) (model.AthleteV1Response, error)
	GetAthletesV1(ctx context.Context, query model.GetAthletesV1Query) (model.GetAthletesV1Response, error)
	GetAthleteV1(ctx context.Context, id int64) (model.AthleteV1Response, error)
	UpdateAthleteV1(ctx context.Context, id int64, request model.PutAthleteV1Request) (model.AthleteV1Response, error)
	GetAthleteLinkedPeersV1(ctx context.Context, athleteID int64) (model.GetAthleteLinkedPeersV1Response, error)
	GetAthleteLinkedPeerCandidatesV1(ctx context.Context, athleteID int64, query model.GetAthleteLinkedPeerCandidatesV1Query) (model.GetAthletesV1Response, error)
	LinkAthletePeerV1(ctx context.Context, athleteID int64, request model.PostAthleteLinkedPeerV1Request) error
	UnlinkAthletePeerV1(ctx context.Context, athleteID, linkedAthleteID int64) error
}

type athleteService struct {
	athleteRepository repository.AthleteRepository
}

func NewAthleteService(athleteRepository repository.AthleteRepository) AthleteService {
	return &athleteService{athleteRepository: athleteRepository}
}

func (s *athleteService) CreateAthleteV1(ctx context.Context, request model.PostAthleteV1Request) (model.AthleteV1Response, error) {
	ctx = WithOperation(ctx, "athlete", "CreateAthleteV1")
	params, err := prepareCreateAthleteV1Params(request)
	if err != nil {
		return model.AthleteV1Response{}, err
	}

	record, err := s.athleteRepository.CreateAthleteV1(ctx, params)
	if err != nil {
		return model.AthleteV1Response{}, classifyAthleteError(ctx, err)
	}

	return mapAthleteRecordToResponse(record), nil
}

func (s *athleteService) GetAthletesV1(ctx context.Context, query model.GetAthletesV1Query) (model.GetAthletesV1Response, error) {
	ctx = WithOperation(ctx, "athlete", "GetAthletesV1")
	if err := model.ValidateGetAthletesV1Query(query); err != nil {
		return model.GetAthletesV1Response{}, ErrAthleteListQuery
	}

	limit, offset := normalizeAthletesPagination(query.Limit, query.Offset)
	searchQuery := strings.TrimSpace(query.Q)

	tariffOverride := athletesTariffOverrideParam(query.TariffOverride)

	listParams := database.GetAthletesV1Params{
		PLimit:          sqlNullInt32(limit),
		POffset:         sqlNullInt32(offset),
		PTariffOverride: tariffOverride,
	}
	if searchQuery != "" {
		listParams.PQ = sql.NullString{String: searchQuery, Valid: true}
	}

	records, err := s.athleteRepository.GetAthletesV1(ctx, listParams)
	if err != nil {
		return model.GetAthletesV1Response{}, err
	}

	countParams := database.CountAthletesV1Params{PTariffOverride: tariffOverride}
	if searchQuery != "" {
		countParams.PQ = sql.NullString{String: searchQuery, Valid: true}
	}
	total, err := s.athleteRepository.CountAthletesV1(ctx, countParams)
	if err != nil {
		return model.GetAthletesV1Response{}, err
	}

	athletes := make([]model.AthleteV1Response, 0, len(records))
	for _, record := range records {
		athletes = append(athletes, mapAthleteListRowToListResponse(record))
	}

	return model.GetAthletesV1Response{
		Athletes: athletes,
		Total:    total,
		Limit:    limit,
		Offset:   offset,
	}, nil
}

func (s *athleteService) GetAthleteV1(ctx context.Context, id int64) (model.AthleteV1Response, error) {
	ctx = WithOperation(ctx, "athlete", "GetAthleteV1")
	record, err := s.athleteRepository.GetAthleteV1(ctx, id)
	if err != nil {
		return model.AthleteV1Response{}, classifyAthleteError(ctx, err)
	}
	return mapAthleteRecordToResponse(record), nil
}

func (s *athleteService) UpdateAthleteV1(ctx context.Context, id int64, request model.PutAthleteV1Request) (model.AthleteV1Response, error) {
	ctx = WithOperation(ctx, "athlete", "UpdateAthleteV1")
	params, err := prepareUpdateAthleteV1Params(id, request)
	if err != nil {
		return model.AthleteV1Response{}, err
	}

	record, err := s.athleteRepository.UpdateAthleteV1(ctx, params)
	if err != nil {
		return model.AthleteV1Response{}, classifyAthleteError(ctx, err)
	}

	return mapAthleteRecordToResponse(record), nil
}

func (s *athleteService) GetAthleteLinkedPeersV1(ctx context.Context, athleteID int64) (model.GetAthleteLinkedPeersV1Response, error) {
	ctx = WithOperation(ctx, "athlete", "GetAthleteLinkedPeersV1")
	rows, err := s.athleteRepository.GetAthleteLinkedPeersV1(ctx, athleteID)
	if err != nil {
		return model.GetAthleteLinkedPeersV1Response{}, classifyAthleteError(ctx, err)
	}
	linked := make([]model.LinkedAthleteV1Response, 0, len(rows))
	for _, row := range rows {
		linked = append(linked, mapAthleteLinkedPeerRow(row))
	}
	return model.GetAthleteLinkedPeersV1Response{LinkedAthletes: linked}, nil
}

func (s *athleteService) GetAthleteLinkedPeerCandidatesV1(
	ctx context.Context,
	athleteID int64,
	query model.GetAthleteLinkedPeerCandidatesV1Query,
) (model.GetAthletesV1Response, error) {
	ctx = WithOperation(ctx, "athlete", "GetAthleteLinkedPeerCandidatesV1")
	if err := model.ValidateGetAthleteLinkedPeerCandidatesV1Query(query); err != nil {
		return model.GetAthletesV1Response{}, ErrAthleteListQuery
	}

	searchQuery := strings.TrimSpace(query.Q)
	limit, offset := normalizeLinkedPeerCandidatesPagination(searchQuery, query.Limit, query.Offset)

	listParams := database.GetAthleteLinkedPeerCandidatesV1Params{
		PAthleteID: athleteID,
		PLimit:     sqlNullInt32(limit),
		POffset:    sqlNullInt32(offset),
	}
	if searchQuery != "" {
		listParams.PQ = sql.NullString{String: searchQuery, Valid: true}
	}

	records, err := s.athleteRepository.GetAthleteLinkedPeerCandidatesV1(ctx, listParams)
	if err != nil {
		return model.GetAthletesV1Response{}, classifyAthleteError(ctx, err)
	}

	countQ := sql.NullString{}
	if searchQuery != "" {
		countQ = sql.NullString{String: searchQuery, Valid: true}
	}
	total, err := s.athleteRepository.CountAthleteLinkedPeerCandidatesV1(ctx, athleteID, countQ)
	if err != nil {
		return model.GetAthletesV1Response{}, classifyAthleteError(ctx, err)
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

func normalizeLinkedPeerCandidatesPagination(searchQuery string, limit, offset int) (int, int) {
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

func (s *athleteService) LinkAthletePeerV1(ctx context.Context, athleteID int64, request model.PostAthleteLinkedPeerV1Request) error {
	ctx = WithOperation(ctx, "athlete", "LinkAthletePeerV1")
	err := s.athleteRepository.LinkAthletePeerV1(ctx, athleteID, request.LinkedAthleteID)
	return classifyAthleteError(ctx, err)
}

func (s *athleteService) UnlinkAthletePeerV1(ctx context.Context, athleteID, linkedAthleteID int64) error {
	ctx = WithOperation(ctx, "athlete", "UnlinkAthletePeerV1")
	err := s.athleteRepository.UnlinkAthletePeerV1(ctx, athleteID, linkedAthleteID)
	return classifyAthleteError(ctx, err)
}

func mapAthleteLinkedPeerRow(row database.GetAthleteLinkedPeersV1Row) model.LinkedAthleteV1Response {
	var patronymic *string
	if p := strings.TrimSpace(row.Patronymic); p != "" {
		patronymic = &p
	}
	return model.LinkedAthleteV1Response{
		ID:             row.ID,
		FullName:       model.AthleteFullName(row.LastName, row.FirstName, patronymic),
		ActivityStatus: string(row.ActivityStatus),
	}
}

func prepareUpdateAthleteV1Params(id int64, request model.PutAthleteV1Request) (database.UpdateAthleteV1Params, error) {
	createParams, err := prepareCreateAthleteV1Params(request.AsCreateShape())
	if err != nil {
		return database.UpdateAthleteV1Params{}, err
	}

	return database.UpdateAthleteV1Params{
		PID:                         id,
		PLastName:                   createParams.PLastName,
		PFirstName:                  createParams.PFirstName,
		PBirthDate:                  createParams.PBirthDate,
		PPhone:                      createParams.PPhone,
		PPatronymic:                 createParams.PPatronymic,
		PNote:                       createParams.PNote,
		PParentLastName:             createParams.PParentLastName,
		PParentFirstName:            createParams.PParentFirstName,
		PParentPatronymic:           createParams.PParentPatronymic,
		PParentBirthDate:            createParams.PParentBirthDate,
		PParentPhone:                createParams.PParentPhone,
		PParent2LastName:            createParams.PParent2LastName,
		PParent2FirstName:           createParams.PParent2FirstName,
		PParent2Patronymic:          createParams.PParent2Patronymic,
		PParent2BirthDate:           createParams.PParent2BirthDate,
		PParent2Phone:               createParams.PParent2Phone,
		PActivityStatus:             request.ActivityStatus,
		PIdentityDocumentKind:       createParams.PIdentityDocumentKind,
		PIdentitySeries:             createParams.PIdentitySeries,
		PIdentityNumber:             createParams.PIdentityNumber,
		PIdentityIssuedOn:           createParams.PIdentityIssuedOn,
		PIdentityIssuedBy:           createParams.PIdentityIssuedBy,
		PIdentityUnitCode:           createParams.PIdentityUnitCode,
		PKyokushinQualificationCode: createParams.PKyokushinQualificationCode,
	}, nil
}

func prepareCreateAthleteV1Params(request model.PostAthleteV1Request) (database.CreateAthleteV1Params, error) {
	if err := model.ValidateAthleteCreateFieldLengths(request); err != nil {
		return database.CreateAthleteV1Params{}, ErrAthleteValidation
	}

	lastName := strings.TrimSpace(request.LastName)
	firstName := strings.TrimSpace(request.FirstName)
	if lastName == "" || firstName == "" {
		return database.CreateAthleteV1Params{}, ErrAthleteValidation
	}

	phone, err := normalizeAthletePhone(request.Phone)
	if err != nil {
		return database.CreateAthleteV1Params{}, err
	}

	if request.BirthDate.Time.IsZero() {
		return database.CreateAthleteV1Params{}, ErrAthleteValidation
	}
	if err := model.ValidateAthleteCreateBirthDates(request); err != nil {
		return database.CreateAthleteV1Params{}, ErrAthleteValidation
	}

	parentBlock := athleteParentBlockFields{
		lastName:   request.ParentLastName,
		firstName:  request.ParentFirstName,
		patronymic: request.ParentPatronymic,
		birthDate:  request.ParentBirthDate,
		phone:      request.ParentPhone,
	}
	parent2Block := athleteParentBlockFields{
		lastName:   request.Parent2LastName,
		firstName:  request.Parent2FirstName,
		patronymic: request.Parent2Patronymic,
		birthDate:  request.Parent2BirthDate,
		phone:      request.Parent2Phone,
	}
	if athleteParentBlockPartial(parentBlock) && !athleteParentBlockComplete(parentBlock) {
		return database.CreateAthleteV1Params{}, ErrAthleteParentPartial
	}
	if athleteParentBlockPartial(parent2Block) && !athleteParentBlockComplete(parent2Block) {
		return database.CreateAthleteV1Params{}, ErrAthleteParentPartial
	}
	parentComplete := athleteParentBlockComplete(parentBlock)
	parent2Complete := athleteParentBlockComplete(parent2Block)

	if err := model.ValidateAthleteIdentityBlock(request); err != nil {
		switch err.Error() {
		case "identity block partial":
			return database.CreateAthleteV1Params{}, ErrAthleteIdentityPartial
		default:
			return database.CreateAthleteV1Params{}, ErrAthleteValidation
		}
	}

	params := database.CreateAthleteV1Params{
		PLastName:   lastName,
		PFirstName:  firstName,
		PBirthDate:  dateOnlyToTime(request.BirthDate),
		PPhone:      phone,
		PPatronymic: optionalTrimmedNullString(request.Patronymic),
		PNote:       optionalTrimmedNullString(request.Note),
	}

	if parentComplete {
		if err := applyAthleteParentBlockToCreateParams(&params, parentBlock); err != nil {
			return database.CreateAthleteV1Params{}, err
		}
	}
	if parent2Complete {
		if err := applyAthleteParent2BlockToCreateParams(&params, parent2Block); err != nil {
			return database.CreateAthleteV1Params{}, err
		}
	}

	appendAthleteIdentityParams(&params, request)
	params.PKyokushinQualificationCode = kyokushinQualificationNullString(request.KyokushinQualificationCode)

	return params, nil
}

func mapAthleteRecordToResponse(record database.RootAthlete) model.AthleteV1Response {
	response := model.AthleteV1Response{
		ID:             record.ID,
		LastName:       record.LastName,
		FirstName:      record.FirstName,
		BirthDate:      model.DateOnly{Time: record.BirthDate},
		ActivityStatus: string(record.ActivityStatus),
		CreatedAt:      record.CreatedAt,
		UpdatedAt:      record.UpdatedAt,
	}

	if record.Phone.Valid {
		value := record.Phone.String
		response.Phone = &value
	}
	if record.Patronymic.Valid {
		value := record.Patronymic.String
		response.Patronymic = &value
	}
	if record.ParentLastName.Valid {
		value := record.ParentLastName.String
		response.ParentLastName = &value
	}
	if record.ParentFirstName.Valid {
		value := record.ParentFirstName.String
		response.ParentFirstName = &value
	}
	if record.ParentPatronymic.Valid {
		value := record.ParentPatronymic.String
		response.ParentPatronymic = &value
	}
	if record.ParentBirthDate.Valid {
		response.ParentBirthDate = &model.DateOnly{Time: record.ParentBirthDate.Time}
	}
	if record.ParentPhone.Valid {
		value := record.ParentPhone.String
		response.ParentPhone = &value
	}
	if record.Parent2LastName.Valid {
		value := record.Parent2LastName.String
		response.Parent2LastName = &value
	}
	if record.Parent2FirstName.Valid {
		value := record.Parent2FirstName.String
		response.Parent2FirstName = &value
	}
	if record.Parent2Patronymic.Valid {
		value := record.Parent2Patronymic.String
		response.Parent2Patronymic = &value
	}
	if record.Parent2BirthDate.Valid {
		response.Parent2BirthDate = &model.DateOnly{Time: record.Parent2BirthDate.Time}
	}
	if record.Parent2Phone.Valid {
		value := record.Parent2Phone.String
		response.Parent2Phone = &value
	}
	if record.Note.Valid {
		value := record.Note.String
		response.Note = &value
	}
	if record.ArchivedAt.Valid {
		value := record.ArchivedAt.Time
		response.ArchivedAt = &value
	}

	mapAthleteIdentityRecordToResponse(record, &response)
	response.KyokushinQualificationCode = kyokushinQualificationPtrFromDB(record.KyokushinQualificationCode)

	return response
}

func mapAthleteRecordToListResponse(record database.RootAthlete) model.AthleteV1Response {
	response := mapAthleteRecordToResponse(record)
	response.IdentityDocumentKind = nil
	response.IdentitySeries = nil
	response.IdentityNumber = nil
	response.IdentityIssuedOn = nil
	response.IdentityIssuedBy = nil
	response.IdentityUnitCode = nil
	response.Parent2LastName = nil
	response.Parent2FirstName = nil
	response.Parent2Patronymic = nil
	response.Parent2BirthDate = nil
	response.Parent2Phone = nil
	return response
}

func mapAthleteListRowToListResponse(row database.GetAthletesV1Row) model.AthleteV1Response {
	response := mapAthleteRecordToListResponse(athleteListRowToRootAthlete(row))
	response.BillingSummary = &model.AthleteBillingSummaryV1{
		BillingMode:           string(row.BillingMode),
		BillingModeNormalized: string(row.BillingModeNormalized),
		PricingGroupID:        row.PricingGroupID,
		PricingGroupName:      row.PricingGroupName,
		TariffOverride:        string(row.TariffOverride),
		UnitAmountCents:       row.UnitAmountCents,
		AmountLabel:           row.AmountLabel,
	}
	return response
}

func athleteListRowToRootAthlete(row database.GetAthletesV1Row) database.RootAthlete {
	return database.RootAthlete{
		ID:                         row.ID,
		LastName:                   row.LastName,
		FirstName:                  row.FirstName,
		Patronymic:                 athletesCoalescedStringToNull(row.Patronymic),
		BirthDate:                  row.BirthDate,
		Phone:                      athletesCoalescedStringToNull(row.Phone),
		ParentLastName:             athletesCoalescedStringToNull(row.ParentLastName),
		ParentFirstName:            athletesCoalescedStringToNull(row.ParentFirstName),
		ParentPatronymic:           athletesCoalescedStringToNull(row.ParentPatronymic),
		ParentBirthDate:            athletesSentinelDateToNull(row.ParentBirthDate),
		ParentPhone:                athletesCoalescedStringToNull(row.ParentPhone),
		Note:                       athletesCoalescedStringToNull(row.Note),
		ActivityStatus:             row.ActivityStatus,
		ArchivedAt:                 athletesSentinelTimeToNull(row.ArchivedAt),
		CreatedAt:                  row.CreatedAt,
		UpdatedAt:                  row.UpdatedAt,
		IdentityDocumentKind:       athletesCoalescedStringToNull(row.IdentityDocumentKind),
		IdentitySeries:             athletesCoalescedStringToNull(row.IdentitySeries),
		IdentityNumber:             athletesCoalescedStringToNull(row.IdentityNumber),
		IdentityIssuedOn:           athletesSentinelDateToNull(row.IdentityIssuedOn),
		IdentityIssuedBy:           athletesCoalescedStringToNull(row.IdentityIssuedBy),
		IdentityUnitCode:           athletesCoalescedStringToNull(row.IdentityUnitCode),
		Parent2LastName:            athletesCoalescedStringToNull(row.Parent2LastName),
		Parent2FirstName:           athletesCoalescedStringToNull(row.Parent2FirstName),
		Parent2Patronymic:          athletesCoalescedStringToNull(row.Parent2Patronymic),
		Parent2BirthDate:           athletesSentinelDateToNull(row.Parent2BirthDate),
		Parent2Phone:               athletesCoalescedStringToNull(row.Parent2Phone),
		KyokushinQualificationCode: athletesCoalescedStringToNull(row.KyokushinQualificationCode),
		SessionsRemaining:          row.SessionsRemaining,
	}
}

func athletesTariffOverrideParam(raw string) database.NullRootTariffOverride {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return database.NullRootTariffOverride{}
	}
	return database.NullRootTariffOverride{
		RootTariffOverride: database.RootTariffOverride(trimmed),
		Valid:              true,
	}
}

func athletesCoalescedStringToNull(value string) sql.NullString {
	if strings.TrimSpace(value) == "" {
		return sql.NullString{}
	}
	return sql.NullString{String: value, Valid: true}
}

func athletesSentinelDateToNull(value time.Time) sql.NullTime {
	if value.IsZero() || value.Year() <= 1 {
		return sql.NullTime{}
	}
	return sql.NullTime{Time: value, Valid: true}
}

func athletesSentinelTimeToNull(value time.Time) sql.NullTime {
	if value.IsZero() || value.Year() <= 1 {
		return sql.NullTime{}
	}
	return sql.NullTime{Time: value, Valid: true}
}

func mapAthleteIdentityRecordToResponse(record database.RootAthlete, response *model.AthleteV1Response) {
	if !record.IdentityDocumentKind.Valid {
		return
	}
	kind := record.IdentityDocumentKind.String
	response.IdentityDocumentKind = &kind
	if record.IdentitySeries.Valid {
		value := record.IdentitySeries.String
		response.IdentitySeries = &value
	}
	if record.IdentityNumber.Valid {
		value := record.IdentityNumber.String
		response.IdentityNumber = &value
	}
	if record.IdentityIssuedOn.Valid {
		response.IdentityIssuedOn = &model.DateOnly{Time: record.IdentityIssuedOn.Time}
	}
	if record.IdentityIssuedBy.Valid {
		value := record.IdentityIssuedBy.String
		response.IdentityIssuedBy = &value
	}
	if record.IdentityUnitCode.Valid {
		value := record.IdentityUnitCode.String
		response.IdentityUnitCode = &value
	}
}

func appendAthleteIdentityParams(params *database.CreateAthleteV1Params, request model.PostAthleteV1Request) {
	if !identityFieldAnySetInRequest(request) {
		return
	}
	kind := strings.ToLower(strings.TrimSpace(ptrToString(request.IdentityDocumentKind)))
	params.PIdentityDocumentKind = sql.NullString{String: kind, Valid: true}
	params.PIdentitySeries = optionalTrimmedNullString(request.IdentitySeries)
	params.PIdentityNumber = optionalTrimmedNullString(request.IdentityNumber)
	if request.IdentityIssuedOn != nil && !request.IdentityIssuedOn.Time.IsZero() {
		params.PIdentityIssuedOn = sql.NullTime{
			Time:  dateOnlyToTime(*request.IdentityIssuedOn),
			Valid: true,
		}
	}
	params.PIdentityIssuedBy = optionalTrimmedNullString(request.IdentityIssuedBy)
	if kind == model.AthleteIdentityKindPassport {
		params.PIdentityUnitCode = optionalTrimmedNullString(request.IdentityUnitCode)
	}
}

func identityFieldAnySetInRequest(request model.PostAthleteV1Request) bool {
	return model.AthleteIdentityBlockConfigured(request)
}

func isIdentityKindSet(value *string) bool {
	return value != nil && strings.TrimSpace(*value) != ""
}

func classifyAthleteError(ctx context.Context, err error) error {
	var pqErr *pq.Error
	if errors.As(err, &pqErr) {
		switch pqErr.Code {
		case database.PgErrNoDataFound:
			lower := strings.ToLower(pqErr.Message)
			if strings.Contains(lower, "linked peer not found") {
				return ErrAthleteLinkedPeerNotFound
			}
			if strings.Contains(lower, "linked athlete not found") {
				return ErrAthleteNotFound
			}
			return ErrAthleteNotFound
		case database.PgErrUniqueViolation:
			if strings.Contains(strings.ToLower(pqErr.Message), "already linked") {
				return ErrAthleteLinkedAlreadyExists
			}
			return ErrAthletePhoneConflict
		case database.PgErrInvalidParameterValue:
			return mapAthleteValidationMessage(pqErr.Message)
		case database.PgErrCheckViolation:
			return ErrAthleteValidation
		}
	}
	LogUnexpectedServiceError(ctx, "athlete", err)
	return err
}

func mapAthleteValidationMessage(message string) error {
	lower := strings.ToLower(message)
	switch {
	case strings.Contains(lower, "cannot link athlete to self"):
		return ErrAthleteLinkedSelf
	case strings.Contains(lower, "linked athlete must be active"):
		return ErrAthleteLinkedInactive
	case strings.Contains(lower, "athlete must be active"):
		return ErrAthleteValidation
	case strings.Contains(lower, "parent"):
		return ErrAthleteParentPartial
	case strings.Contains(lower, "identity"):
		if strings.Contains(lower, "fill all identity") {
			return ErrAthleteIdentityPartial
		}
		return ErrAthleteValidation
	case strings.Contains(lower, "passport"):
		return ErrAthleteValidation
	case strings.Contains(lower, "birth certificate"):
		return ErrAthleteValidation
	case strings.Contains(lower, "phone"):
		return ErrAthleteValidation
	default:
		return ErrAthleteValidation
	}
}

func normalizeAthletePhone(raw *string) (sql.NullString, error) {
	if athletePhoneInputEmpty(raw) {
		return sql.NullString{}, nil
	}
	normalized, err := util.NormalizePhoneE164(strings.TrimSpace(*raw))
	if err != nil {
		return sql.NullString{}, ErrAthleteValidation
	}
	if len(normalized) > model.AthletePhoneMaxLen {
		return sql.NullString{}, ErrAthleteValidation
	}
	return sql.NullString{String: normalized, Valid: true}, nil
}

func normalizeAthletePhoneRequired(raw *string) (string, error) {
	phone, err := normalizeAthletePhone(raw)
	if err != nil {
		return "", err
	}
	if !phone.Valid {
		return "", ErrAthleteValidation
	}
	return phone.String, nil
}

func athletePhoneInputEmpty(raw *string) bool {
	if raw == nil {
		return true
	}
	trimmed := strings.TrimSpace(*raw)
	if trimmed == "" {
		return true
	}
	stripped := strings.ReplaceAll(strings.ReplaceAll(trimmed, " ", ""), "-", "")
	if stripped == "+" {
		return true
	}
	hasDigit := false
	hasLetter := false
	for _, r := range stripped {
		if r >= '0' && r <= '9' {
			hasDigit = true
		}
		if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') {
			hasLetter = true
		}
	}
	if hasLetter {
		return false
	}
	if !hasDigit && strings.ContainsAny(stripped, "+()") {
		return true
	}
	return false
}

func normalizeAthletesPagination(limit, offset int) (int, int) {
	if limit <= 0 {
		limit = model.AthletesListDefaultLimit
	}
	if offset < 0 {
		offset = 0
	}
	return limit, offset
}

func kyokushinQualificationPtr(ns sql.NullString) *string {
	if !ns.Valid {
		return nil
	}
	trimmed := strings.TrimSpace(ns.String)
	if trimmed == "" {
		return nil
	}
	return &trimmed
}

// kyokushinQualificationPtrFromDB maps sqlc scan types (NullString, string, composite text, etc.).
func kyokushinQualificationPtrFromDB(v any) *string {
	switch typed := v.(type) {
	case sql.NullString:
		return kyokushinQualificationPtr(typed)
	case string:
		trimmed := strings.TrimSpace(typed)
		if trimmed == "" {
			return nil
		}
		return &trimmed
	case *string:
		if typed == nil {
			return nil
		}
		trimmed := strings.TrimSpace(*typed)
		if trimmed == "" {
			return nil
		}
		return &trimmed
	case []byte:
		trimmed := strings.TrimSpace(string(typed))
		if trimmed == "" {
			return nil
		}
		return &trimmed
	case nil:
		return nil
	default:
		return nil
	}
}

func kyokushinQualificationNullString(code *string) sql.NullString {
	if code == nil {
		return sql.NullString{}
	}
	trimmed := strings.TrimSpace(*code)
	if trimmed == "" {
		return sql.NullString{}
	}
	return sql.NullString{String: trimmed, Valid: true}
}

func optionalTrimmedNullString(value *string) sql.NullString {
	if value == nil {
		return sql.NullString{}
	}
	trimmed := strings.TrimSpace(*value)
	if trimmed == "" {
		return sql.NullString{}
	}
	return sql.NullString{String: trimmed, Valid: true}
}

func sqlNullInt32(value int) sql.NullInt32 {
	return sql.NullInt32{Int32: int32(value), Valid: true}
}

func isParentFieldSet(value *string) bool {
	return value != nil && strings.TrimSpace(*value) != ""
}

type athleteParentBlockFields struct {
	lastName   *string
	firstName  *string
	patronymic *string
	birthDate  *model.DateOnly
	phone      *string
}

func athleteParentBlockPartial(block athleteParentBlockFields) bool {
	return isParentFieldSet(block.lastName) ||
		isParentFieldSet(block.firstName) ||
		isParentFieldSet(block.patronymic) ||
		block.birthDate != nil && !block.birthDate.Time.IsZero() ||
		isParentFieldSet(block.phone)
}

func athleteParentBlockComplete(block athleteParentBlockFields) bool {
	return isParentFieldSet(block.lastName) &&
		isParentFieldSet(block.firstName) &&
		block.birthDate != nil && !block.birthDate.Time.IsZero() &&
		isParentFieldSet(block.phone)
}

func applyAthleteParentBlockToCreateParams(params *database.CreateAthleteV1Params, block athleteParentBlockFields) error {
	params.PParentLastName = optionalTrimmedNullString(block.lastName)
	params.PParentFirstName = optionalTrimmedNullString(block.firstName)
	params.PParentPatronymic = optionalTrimmedNullString(block.patronymic)
	parentBirth := dateOnlyToTime(*block.birthDate)
	params.PParentBirthDate = sql.NullTime{Time: parentBirth, Valid: true}
	parentPhone, phoneErr := normalizeAthletePhoneRequired(block.phone)
	if phoneErr != nil {
		return phoneErr
	}
	params.PParentPhone = sql.NullString{String: parentPhone, Valid: true}
	return nil
}

func applyAthleteParent2BlockToCreateParams(params *database.CreateAthleteV1Params, block athleteParentBlockFields) error {
	params.PParent2LastName = optionalTrimmedNullString(block.lastName)
	params.PParent2FirstName = optionalTrimmedNullString(block.firstName)
	params.PParent2Patronymic = optionalTrimmedNullString(block.patronymic)
	parentBirth := dateOnlyToTime(*block.birthDate)
	params.PParent2BirthDate = sql.NullTime{Time: parentBirth, Valid: true}
	parentPhone, phoneErr := normalizeAthletePhoneRequired(block.phone)
	if phoneErr != nil {
		return phoneErr
	}
	params.PParent2Phone = sql.NullString{String: parentPhone, Valid: true}
	return nil
}

func ptrToString(value *string) string {
	if value == nil {
		return ""
	}
	return *value
}

func dateOnlyToTime(date model.DateOnly) time.Time {
	t := date.Time
	return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, time.UTC)
}
