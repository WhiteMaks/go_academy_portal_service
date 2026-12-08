package model

import (
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func validPassportAthleteRequest() PostAthleteV1Request {
	kind := AthleteIdentityKindPassport
	series := "1234"
	number := "123456"
	issuedBy := "ОВД"
	unit := "123-456"
	birth := time.Date(2010, 6, 1, 0, 0, 0, 0, time.UTC)
	issued := time.Date(2020, 6, 2, 0, 0, 0, 0, time.UTC)
	return PostAthleteV1Request{
		LastName: "A", FirstName: "B", Phone: AthletePhone("+79001234567"),
		BirthDate:            DateOnly{Time: birth},
		IdentityDocumentKind: &kind,
		IdentitySeries:       &series,
		IdentityNumber:       &number,
		IdentityIssuedBy:     &issuedBy,
		IdentityUnitCode:     &unit,
		IdentityIssuedOn:     &DateOnly{Time: issued},
	}
}

func TestAthleteIdentityBlockConfigured_PartialFields(t *testing.T) {
	series := "1234"
	require.True(t, AthleteIdentityBlockConfigured(PostAthleteV1Request{IdentitySeries: &series}))
}

func TestAthleteIdentityBlockConfigured(t *testing.T) {
	require.False(t, AthleteIdentityBlockConfigured(PostAthleteV1Request{}))
	req := validPassportAthleteRequest()
	require.True(t, AthleteIdentityBlockConfigured(req))

	issued := DateOnly{Time: time.Date(2020, 1, 1, 0, 0, 0, 0, time.UTC)}
	require.True(t, AthleteIdentityBlockConfigured(PostAthleteV1Request{IdentityIssuedOn: &issued}))
}

func TestValidateAthleteIdentityBlock_PassportOK(t *testing.T) {
	require.NoError(t, ValidateAthleteIdentityBlock(validPassportAthleteRequest()))
}

func TestValidateAthleteIdentityBlock_InvalidKind(t *testing.T) {
	req := validPassportAthleteRequest()
	bad := "driver_license"
	req.IdentityDocumentKind = &bad
	require.ErrorContains(t, ValidateAthleteIdentityBlock(req), "invalid identity_document_kind")
}

func TestValidateAthleteIdentityBlock_IssuedBeforeBirth(t *testing.T) {
	req := validPassportAthleteRequest()
	tooEarly := time.Date(2005, 1, 1, 0, 0, 0, 0, time.UTC)
	req.IdentityIssuedOn = &DateOnly{Time: tooEarly}
	require.ErrorContains(t, ValidateAthleteIdentityBlock(req), "before birth_date")
}

func TestValidateAthleteIdentityBlock_BirthCertificateOK(t *testing.T) {
	kind := AthleteIdentityKindBirthCertificate
	series := "III-АБ"
	number := "123456"
	issuedBy := "ЗАГС"
	req := PostAthleteV1Request{
		LastName: "A", FirstName: "B", Phone: AthletePhone("+79001234567"),
		BirthDate:            DateOnly{Time: time.Date(2010, 1, 1, 0, 0, 0, 0, time.UTC)},
		IdentityDocumentKind: &kind,
		IdentitySeries:       &series,
		IdentityNumber:       &number,
		IdentityIssuedBy:     &issuedBy,
		IdentityIssuedOn:     &DateOnly{Time: time.Date(2010, 2, 1, 0, 0, 0, 0, time.UTC)},
	}
	require.NoError(t, ValidateAthleteIdentityBlock(req))
}

func TestValidateAthleteIdentityBlock_InvalidPassportSeries(t *testing.T) {
	req := validPassportAthleteRequest()
	bad := "12"
	req.IdentitySeries = &bad
	require.ErrorContains(t, ValidateAthleteIdentityBlock(req), "invalid passport")
}

func TestValidateAthleteIdentityBlock_IssuedByTooLong(t *testing.T) {
	req := validPassportAthleteRequest()
	long := strings.Repeat("а", AthleteIdentityIssuedByMaxLen+1)
	req.IdentityIssuedBy = &long
	require.ErrorContains(t, ValidateAthleteIdentityBlock(req), "too long")
}

func TestValidateAthleteIdentityBlock_IssuedInFuture(t *testing.T) {
	req := validPassportAthleteRequest()
	future := time.Now().UTC().AddDate(0, 0, 2)
	req.IdentityIssuedOn = &DateOnly{Time: future}
	require.ErrorContains(t, ValidateAthleteIdentityBlock(req), "future")
}

func TestValidateAthleteIdentityBlock_BirthCertificateRejectsUnitCode(t *testing.T) {
	kind := AthleteIdentityKindBirthCertificate
	series := "III-АБ"
	number := "123456"
	issuedBy := "ЗАГС"
	unit := "123-456"
	req := PostAthleteV1Request{
		LastName: "A", FirstName: "B", Phone: AthletePhone("+79001234567"),
		BirthDate:            DateOnly{Time: time.Date(2010, 1, 1, 0, 0, 0, 0, time.UTC)},
		IdentityDocumentKind: &kind,
		IdentitySeries:       &series,
		IdentityNumber:       &number,
		IdentityIssuedBy:     &issuedBy,
		IdentityUnitCode:     &unit,
		IdentityIssuedOn:     &DateOnly{Time: time.Date(2010, 2, 1, 0, 0, 0, 0, time.UTC)},
	}
	require.ErrorContains(t, ValidateAthleteIdentityBlock(req), "identity_unit_code for birth certificate")
}
