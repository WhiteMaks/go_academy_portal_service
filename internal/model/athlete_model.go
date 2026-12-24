package model

import (
	"encoding/json"
	"fmt"
	"strings"
	"time"
)

// DateOnly is a calendar date (YYYY-MM-DD) in JSON.
type DateOnly struct {
	time.Time
}

func (d DateOnly) MarshalJSON() ([]byte, error) {
	if d.Time.IsZero() {
		return []byte("null"), nil
	}
	return json.Marshal(d.Time.Format("2006-01-02"))
}

func (d *DateOnly) UnmarshalJSON(data []byte) error {
	if string(data) == "null" {
		d.Time = time.Time{}
		return nil
	}
	var raw string
	if err := json.Unmarshal(data, &raw); err != nil {
		return err
	}
	return d.parseDateString(raw)
}

// UnmarshalText supports query/form binding (YYYY-MM-DD).
func (d *DateOnly) UnmarshalText(text []byte) error {
	return d.parseDateString(string(text))
}

// UnmarshalParam supports Gin query binding (YYYY-MM-DD).
func (d *DateOnly) UnmarshalParam(param string) error {
	return d.parseDateString(param)
}

func (d *DateOnly) parseDateString(raw string) error {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return fmt.Errorf("date is required")
	}
	parsed, err := time.Parse("2006-01-02", raw)
	if err != nil {
		return fmt.Errorf("invalid date %q: %w", raw, err)
	}
	d.Time = time.Date(parsed.Year(), parsed.Month(), parsed.Day(), 0, 0, 0, 0, time.UTC)
	return nil
}

type PostAthleteV1Request struct {
	LastName                   string    `json:"last_name" binding:"required,min=1,athlete_name_max"`
	FirstName                  string    `json:"first_name" binding:"required,min=1,athlete_name_max"`
	Patronymic                 *string   `json:"patronymic,omitempty" binding:"omitempty,min=1,athlete_name_max"`
	BirthDate                  DateOnly  `json:"birth_date" binding:"required"`
	Phone                      *string   `json:"phone,omitempty" binding:"omitempty,e164"`
	ParentLastName             *string   `json:"parent_last_name,omitempty" binding:"omitempty,min=1,athlete_name_max"`
	ParentFirstName            *string   `json:"parent_first_name,omitempty" binding:"omitempty,min=1,athlete_name_max"`
	ParentPatronymic           *string   `json:"parent_patronymic,omitempty" binding:"omitempty,min=1,athlete_name_max"`
	ParentBirthDate            *DateOnly `json:"parent_birth_date,omitempty"`
	ParentPhone                *string   `json:"parent_phone,omitempty" binding:"omitempty,e164"`
	Parent2LastName            *string   `json:"parent2_last_name,omitempty" binding:"omitempty,min=1,athlete_name_max"`
	Parent2FirstName           *string   `json:"parent2_first_name,omitempty" binding:"omitempty,min=1,athlete_name_max"`
	Parent2Patronymic          *string   `json:"parent2_patronymic,omitempty" binding:"omitempty,min=1,athlete_name_max"`
	Parent2BirthDate           *DateOnly `json:"parent2_birth_date,omitempty"`
	Parent2Phone               *string   `json:"parent2_phone,omitempty" binding:"omitempty,e164"`
	Note                       *string   `json:"note,omitempty" binding:"omitempty,athlete_note_max"`
	KyokushinQualificationCode *string   `json:"kyokushin_qualification_code,omitempty" binding:"omitempty,kyokushin_qualification_code"`
	IdentityDocumentKind       *string   `json:"identity_document_kind,omitempty" binding:"omitempty,oneof=passport birth_certificate"`
	IdentitySeries             *string   `json:"identity_series,omitempty" binding:"omitempty,athlete_identity_series_max"`
	IdentityNumber             *string   `json:"identity_number,omitempty" binding:"omitempty,athlete_identity_number_max"`
	IdentityIssuedOn           *DateOnly `json:"identity_issued_on,omitempty"`
	IdentityIssuedBy           *string   `json:"identity_issued_by,omitempty" binding:"omitempty,athlete_identity_issued_by_max"`
	IdentityUnitCode           *string   `json:"identity_unit_code,omitempty" binding:"omitempty,athlete_identity_unit_code"`
}

type PutAthleteV1Request struct {
	LastName                   string    `json:"last_name" binding:"required,min=1,athlete_name_max"`
	FirstName                  string    `json:"first_name" binding:"required,min=1,athlete_name_max"`
	Patronymic                 *string   `json:"patronymic,omitempty" binding:"omitempty,min=1,athlete_name_max"`
	BirthDate                  DateOnly  `json:"birth_date" binding:"required"`
	Phone                      *string   `json:"phone,omitempty" binding:"omitempty,e164"`
	ParentLastName             *string   `json:"parent_last_name,omitempty" binding:"omitempty,min=1,athlete_name_max"`
	ParentFirstName            *string   `json:"parent_first_name,omitempty" binding:"omitempty,min=1,athlete_name_max"`
	ParentPatronymic           *string   `json:"parent_patronymic,omitempty" binding:"omitempty,min=1,athlete_name_max"`
	ParentBirthDate            *DateOnly `json:"parent_birth_date,omitempty"`
	ParentPhone                *string   `json:"parent_phone,omitempty" binding:"omitempty,e164"`
	Parent2LastName            *string   `json:"parent2_last_name,omitempty" binding:"omitempty,min=1,athlete_name_max"`
	Parent2FirstName           *string   `json:"parent2_first_name,omitempty" binding:"omitempty,min=1,athlete_name_max"`
	Parent2Patronymic          *string   `json:"parent2_patronymic,omitempty" binding:"omitempty,min=1,athlete_name_max"`
	Parent2BirthDate           *DateOnly `json:"parent2_birth_date,omitempty"`
	Parent2Phone               *string   `json:"parent2_phone,omitempty" binding:"omitempty,e164"`
	Note                       *string   `json:"note,omitempty" binding:"omitempty,athlete_note_max"`
	ActivityStatus             string    `json:"activity_status" binding:"required,oneof=active inactive"`
	KyokushinQualificationCode *string   `json:"kyokushin_qualification_code,omitempty" binding:"omitempty,kyokushin_qualification_code"`
	IdentityDocumentKind       *string   `json:"identity_document_kind,omitempty" binding:"omitempty,oneof=passport birth_certificate"`
	IdentitySeries             *string   `json:"identity_series,omitempty" binding:"omitempty,athlete_identity_series_max"`
	IdentityNumber             *string   `json:"identity_number,omitempty" binding:"omitempty,athlete_identity_number_max"`
	IdentityIssuedOn           *DateOnly `json:"identity_issued_on,omitempty"`
	IdentityIssuedBy           *string   `json:"identity_issued_by,omitempty" binding:"omitempty,athlete_identity_issued_by_max"`
	IdentityUnitCode           *string   `json:"identity_unit_code,omitempty" binding:"omitempty,athlete_identity_unit_code"`
}

// AsCreateShape returns the shared card fields for create/update validation helpers.
func (r PutAthleteV1Request) AsCreateShape() PostAthleteV1Request {
	return PostAthleteV1Request{
		LastName:                   r.LastName,
		FirstName:                  r.FirstName,
		Patronymic:                 r.Patronymic,
		BirthDate:                  r.BirthDate,
		Phone:                      r.Phone,
		ParentLastName:             r.ParentLastName,
		ParentFirstName:            r.ParentFirstName,
		ParentPatronymic:           r.ParentPatronymic,
		ParentBirthDate:            r.ParentBirthDate,
		ParentPhone:                r.ParentPhone,
		Parent2LastName:            r.Parent2LastName,
		Parent2FirstName:           r.Parent2FirstName,
		Parent2Patronymic:          r.Parent2Patronymic,
		Parent2BirthDate:           r.Parent2BirthDate,
		Parent2Phone:               r.Parent2Phone,
		Note:                       r.Note,
		KyokushinQualificationCode: r.KyokushinQualificationCode,
		IdentityDocumentKind:       r.IdentityDocumentKind,
		IdentitySeries:             r.IdentitySeries,
		IdentityNumber:             r.IdentityNumber,
		IdentityIssuedOn:           r.IdentityIssuedOn,
		IdentityIssuedBy:           r.IdentityIssuedBy,
		IdentityUnitCode:           r.IdentityUnitCode,
	}
}

type AthleteV1Response struct {
	ID                         int64                    `json:"id"`
	LastName                   string                   `json:"last_name"`
	FirstName                  string                   `json:"first_name"`
	Patronymic                 *string                  `json:"patronymic,omitempty"`
	BirthDate                  DateOnly                 `json:"birth_date"`
	Phone                      *string                  `json:"phone,omitempty"`
	ParentLastName             *string                  `json:"parent_last_name,omitempty"`
	ParentFirstName            *string                  `json:"parent_first_name,omitempty"`
	ParentPatronymic           *string                  `json:"parent_patronymic,omitempty"`
	ParentBirthDate            *DateOnly                `json:"parent_birth_date,omitempty"`
	ParentPhone                *string                  `json:"parent_phone,omitempty"`
	Parent2LastName            *string                  `json:"parent2_last_name,omitempty"`
	Parent2FirstName           *string                  `json:"parent2_first_name,omitempty"`
	Parent2Patronymic          *string                  `json:"parent2_patronymic,omitempty"`
	Parent2BirthDate           *DateOnly                `json:"parent2_birth_date,omitempty"`
	Parent2Phone               *string                  `json:"parent2_phone,omitempty"`
	Note                       *string                  `json:"note,omitempty"`
	KyokushinQualificationCode *string                  `json:"kyokushin_qualification_code,omitempty"`
	ActivityStatus             string                   `json:"activity_status"`
	ArchivedAt                 *time.Time               `json:"archived_at,omitempty"`
	CreatedAt                  time.Time                `json:"created_at"`
	UpdatedAt                  time.Time                `json:"updated_at"`
	IdentityDocumentKind       *string                  `json:"identity_document_kind,omitempty"`
	IdentitySeries             *string                  `json:"identity_series,omitempty"`
	IdentityNumber             *string                  `json:"identity_number,omitempty"`
	IdentityIssuedOn           *DateOnly                `json:"identity_issued_on,omitempty"`
	IdentityIssuedBy           *string                  `json:"identity_issued_by,omitempty"`
	IdentityUnitCode           *string                  `json:"identity_unit_code,omitempty"`
	BillingSummary             *AthleteBillingSummaryV1 `json:"billing_summary,omitempty"`
}

type AthleteBillingSummaryV1 struct {
	BillingMode           string `json:"billing_mode"`
	BillingModeNormalized string `json:"billing_mode_normalized"`
	PricingGroupID        int64  `json:"pricing_group_id"`
	PricingGroupName      string `json:"pricing_group_name"`
	TariffOverride        string `json:"tariff_override"`
	UnitAmountCents       int64  `json:"unit_amount_cents"`
	AmountLabel           string `json:"amount_label"`
}

type GetAthletesV1Query struct {
	Q              string `form:"q" binding:"omitempty,athletes_search_q_max"`
	Limit          int    `form:"limit" binding:"omitempty,athletes_page_limit"`
	Offset         int    `form:"offset" binding:"omitempty,gte=0"`
	TariffOverride string `form:"tariff_override" binding:"omitempty,oneof=inherit_group custom multiplier exempt family"`
}

type GetAthletesV1Response struct {
	Athletes []AthleteV1Response `json:"athletes"`
	Total    int64               `json:"total"`
	Limit    int                 `json:"limit"`
	Offset   int                 `json:"offset"`
}

type PostAthleteLinkedPeerV1Request struct {
	LinkedAthleteID int64 `json:"linked_athlete_id" binding:"required,gt=0"`
}

type LinkedAthleteV1Response struct {
	ID             int64  `json:"id"`
	FullName       string `json:"full_name"`
	ActivityStatus string `json:"activity_status"`
}

type GetAthleteLinkedPeersV1Response struct {
	LinkedAthletes []LinkedAthleteV1Response `json:"linked_athletes"`
}

// GetAthleteLinkedPeerCandidatesV1Query — parity with group member candidates (recent + search pagination).
type GetAthleteLinkedPeerCandidatesV1Query struct {
	Q      string `form:"q" binding:"omitempty,athletes_search_q_max"`
	Limit  int    `form:"limit" binding:"omitempty,athletes_page_limit"`
	Offset int    `form:"offset" binding:"omitempty,gte=0"`
}

// AthleteFullName formats last, first, patronymic for list/detail display.
func AthleteFullName(lastName, firstName string, patronymic *string) string {
	parts := []string{strings.TrimSpace(lastName), strings.TrimSpace(firstName)}
	if patronymic != nil {
		if p := strings.TrimSpace(*patronymic); p != "" {
			parts = append(parts, p)
		}
	}
	return strings.Join(parts, " ")
}
