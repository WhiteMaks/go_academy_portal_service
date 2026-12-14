package service

import (
	"strings"
	"testing"
	"time"

	"github.com/WhiteMaks/go_academy_portal_service/internal/model"
	"github.com/stretchr/testify/require"
)

func validAthleteCreateRequest() model.PostAthleteV1Request {
	return model.PostAthleteV1Request{
		LastName:  "Иванов",
		FirstName: "Иван",
		BirthDate: model.DateOnly{Time: time.Date(2012, 2, 2, 0, 0, 0, 0, time.UTC)},
		Phone:     model.AthletePhone("+79001234567"),
	}
}

func TestPrepareCreateAthleteV1Params_ValidationBranches(t *testing.T) {
	_, err := prepareCreateAthleteV1Params(model.PostAthleteV1Request{
		LastName: "", FirstName: "A", Phone: model.AthletePhone("+79001234567"),
		BirthDate: model.DateOnly{Time: time.Date(2012, 1, 1, 0, 0, 0, 0, time.UTC)},
	})
	require.ErrorIs(t, err, ErrAthleteValidation)

	parentName := "Parent"
	_, err = prepareCreateAthleteV1Params(model.PostAthleteV1Request{
		LastName: "A", FirstName: "B", Phone: model.AthletePhone("+79001234567"),
		BirthDate:      model.DateOnly{Time: time.Date(2012, 1, 1, 0, 0, 0, 0, time.UTC)},
		ParentLastName: &parentName,
	})
	require.ErrorIs(t, err, ErrAthleteParentPartial)

	params, err := prepareCreateAthleteV1Params(validAthleteCreateRequest())
	require.NoError(t, err)
	require.Equal(t, "Иванов", params.PLastName)
	require.True(t, params.PPhone.Valid)
	require.Equal(t, "+79001234567", params.PPhone.String)
}

func TestPrepareCreateAthleteV1Params_WithIdentity(t *testing.T) {
	kind := model.AthleteIdentityKindPassport
	series := "1234"
	number := "123456"
	issuedBy := "ОВД"
	unit := "123-456"
	birth := time.Date(2010, 6, 1, 0, 0, 0, 0, time.UTC)
	issued := time.Date(2020, 6, 2, 0, 0, 0, 0, time.UTC)
	req := model.PostAthleteV1Request{
		LastName: "A", FirstName: "B", Phone: model.AthletePhone("+79001234567"),
		BirthDate:            model.DateOnly{Time: birth},
		IdentityDocumentKind: &kind,
		IdentitySeries:       &series,
		IdentityNumber:       &number,
		IdentityIssuedBy:     &issuedBy,
		IdentityUnitCode:     &unit,
		IdentityIssuedOn:     &model.DateOnly{Time: issued},
	}
	params, err := prepareCreateAthleteV1Params(req)
	require.NoError(t, err)
	require.True(t, params.PIdentityDocumentKind.Valid)
	require.Equal(t, kind, params.PIdentityDocumentKind.String)
}

func TestPrepareCreateAthleteV1Params_Parent2Complete(t *testing.T) {
	pln, pfn, pp := "PL", "PF", "PP"
	pbd := model.DateOnly{Time: time.Date(1988, 1, 1, 0, 0, 0, 0, time.UTC)}
	pph := "+79007654321"
	req := validAthleteCreateRequest()
	req.Parent2LastName = &pln
	req.Parent2FirstName = &pfn
	req.Parent2Patronymic = &pp
	req.Parent2BirthDate = &pbd
	req.Parent2Phone = &pph
	params, err := prepareCreateAthleteV1Params(req)
	require.NoError(t, err)
	require.True(t, params.PParent2LastName.Valid)
	require.Equal(t, "+79007654321", params.PParent2Phone.String)
}

func TestPrepareCreateAthleteV1Params_WithoutPhone(t *testing.T) {
	req := validAthleteCreateRequest()
	req.Phone = nil
	params, err := prepareCreateAthleteV1Params(req)
	require.NoError(t, err)
	require.False(t, params.PPhone.Valid)

	empty := ""
	req.Phone = &empty
	params, err = prepareCreateAthleteV1Params(req)
	require.NoError(t, err)
	require.False(t, params.PPhone.Valid)

	plus := "+"
	req.Phone = &plus
	params, err = prepareCreateAthleteV1Params(req)
	require.NoError(t, err)
	require.False(t, params.PPhone.Valid)
}

func TestNormalizeAthletePhoneRequired(t *testing.T) {
	empty := ""
	_, err := normalizeAthletePhoneRequired(&empty)
	require.ErrorIs(t, err, ErrAthleteValidation)

	ok := "+79001234567"
	phone, err := normalizeAthletePhoneRequired(&ok)
	require.NoError(t, err)
	require.Equal(t, ok, phone)
}

func TestNormalizeAthletePhone_TooLongAfterNormalize(t *testing.T) {
	long := "+7" + strings.Repeat("9", 20)
	_, err := normalizeAthletePhone(&long)
	require.ErrorIs(t, err, ErrAthleteValidation)
}

func TestNormalizeAthletePhone_EmptySentinels(t *testing.T) {
	empty := ""
	phone, err := normalizeAthletePhone(&empty)
	require.NoError(t, err)
	require.False(t, phone.Valid)

	plus := "+   "
	phone, err = normalizeAthletePhone(&plus)
	require.NoError(t, err)
	require.False(t, phone.Valid)
}
