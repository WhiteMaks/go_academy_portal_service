package model

import (
	"testing"

	"github.com/go-playground/validator/v10"
	"github.com/stretchr/testify/require"
)

func TestIsValidKyokushinQualificationCode(t *testing.T) {
	require.True(t, IsValidKyokushinQualificationCode("kyu_white"))
	require.True(t, IsValidKyokushinQualificationCode("kyu_6"))
	require.True(t, IsValidKyokushinQualificationCode("dan_10"))
	require.False(t, IsValidKyokushinQualificationCode("invalid_code"))
	require.False(t, IsValidKyokushinQualificationCode(""))
}

func TestKyokushinBindingValidator_onAthleteAndCoachDTO(t *testing.T) {
	t.Parallel()

	v := validator.New()
	v.SetTagName("binding")
	require.NoError(t, RegisterAthleteBindingValidators(v))
	require.NoError(t, RegisterCoachBindingValidators(v))

	bad := "not_a_belt"
	birth := DateOnly{}
	phone := "+79001234567"
	require.Error(t, v.Struct(PostAthleteV1Request{
		LastName: "A", FirstName: "B", BirthDate: birth, Phone: AthletePhone(phone),
		KyokushinQualificationCode: &bad,
	}))
	require.Error(t, v.Struct(PostCoachV1Request{
		LastName: "A", FirstName: "B", BirthDate: birth, Phone: phone, SpecializationIDs: []int64{1},
		KyokushinQualificationCode: &bad,
	}))

	ok := "kyu_1"
	require.NoError(t, v.Struct(PostAthleteV1Request{
		LastName: "A", FirstName: "B", BirthDate: birth, Phone: AthletePhone(phone),
		KyokushinQualificationCode: &ok,
	}))
}

func TestIsKyokushinQualificationCodeEmptyOrValid(t *testing.T) {
	require.True(t, IsKyokushinQualificationCodeEmptyOrValid(nil))
	empty := ""
	require.True(t, IsKyokushinQualificationCodeEmptyOrValid(&empty))
	space := "  "
	require.True(t, IsKyokushinQualificationCodeEmptyOrValid(&space))
	valid := "kyu_1"
	require.True(t, IsKyokushinQualificationCodeEmptyOrValid(&valid))
	bad := "kyu_0"
	require.False(t, IsKyokushinQualificationCodeEmptyOrValid(&bad))
}
