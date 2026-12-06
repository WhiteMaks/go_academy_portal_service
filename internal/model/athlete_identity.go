package model

import (
	"errors"
	"regexp"
	"strings"
	"time"
)

var (
	passportSeriesPattern   = regexp.MustCompile(`^\d{4}$`)
	passportNumberPattern   = regexp.MustCompile(`^\d{6}$`)
	identityUnitCodePattern = regexp.MustCompile(`^\d{3}-\d{3}$`)
)

// AthleteIdentityBlockConfigured reports whether the request carries any identity field (before completeness checks).
func AthleteIdentityBlockConfigured(req PostAthleteV1Request) bool {
	return identityFieldAnySet(req)
}

// ValidateAthleteIdentityBlock checks identity document fields (parity with resolve_athlete_identity_v1).
func ValidateAthleteIdentityBlock(req PostAthleteV1Request) error {
	anySet := identityFieldAnySet(req)
	if !anySet {
		return nil
	}

	kind := strings.ToLower(strings.TrimSpace(identityString(req.IdentityDocumentKind)))
	if kind == "" {
		return errors.New("identity block partial")
	}
	if kind != AthleteIdentityKindPassport && kind != AthleteIdentityKindBirthCertificate {
		return errors.New("invalid identity_document_kind")
	}

	series := strings.TrimSpace(identityString(req.IdentitySeries))
	number := strings.TrimSpace(identityString(req.IdentityNumber))
	issuedBy := strings.TrimSpace(identityString(req.IdentityIssuedBy))
	unitCode := strings.TrimSpace(identityString(req.IdentityUnitCode))

	coreSet := series != "" && number != "" && issuedBy != "" && req.IdentityIssuedOn != nil && !req.IdentityIssuedOn.Time.IsZero()
	if kind == AthleteIdentityKindPassport {
		coreSet = coreSet && unitCode != ""
	}
	if !coreSet {
		return errors.New("identity block partial")
	}

	if runeLen(issuedBy) > AthleteIdentityIssuedByMaxLen {
		return errors.New("identity field too long")
	}

	issuedOn := dateOnlyToUTC(req.IdentityIssuedOn.Time)
	today := time.Now().UTC()
	todayDate := time.Date(today.Year(), today.Month(), today.Day(), 0, 0, 0, 0, time.UTC)
	if issuedOn.After(todayDate) {
		return errors.New("identity_issued_on in future")
	}
	birthDate := dateOnlyToUTC(req.BirthDate.Time)
	if issuedOn.Before(birthDate) {
		return errors.New("identity_issued_on before birth_date")
	}

	switch kind {
	case AthleteIdentityKindPassport:
		if !passportSeriesPattern.MatchString(series) || !passportNumberPattern.MatchString(number) {
			return errors.New("invalid passport series or number")
		}
		if !identityUnitCodePattern.MatchString(unitCode) {
			return errors.New("invalid identity_unit_code")
		}
	case AthleteIdentityKindBirthCertificate:
		if unitCode != "" {
			return errors.New("identity_unit_code for birth certificate")
		}
		if runeLen(series) > AthleteIdentitySeriesMaxLen || !passportNumberPattern.MatchString(number) {
			return errors.New("invalid birth certificate series or number")
		}
	}

	return nil
}

func identityFieldAnySet(req PostAthleteV1Request) bool {
	if identityOptionalStringSet(req.IdentityDocumentKind) {
		return true
	}
	if identityOptionalStringSet(req.IdentitySeries) ||
		identityOptionalStringSet(req.IdentityNumber) ||
		identityOptionalStringSet(req.IdentityIssuedBy) ||
		identityOptionalStringSet(req.IdentityUnitCode) {
		return true
	}
	return req.IdentityIssuedOn != nil && !req.IdentityIssuedOn.Time.IsZero()
}

func identityString(value *string) string {
	if value == nil {
		return ""
	}
	return *value
}

func identityOptionalStringSet(value *string) bool {
	return value != nil && strings.TrimSpace(*value) != ""
}

func dateOnlyToUTC(t time.Time) time.Time {
	return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, time.UTC)
}
