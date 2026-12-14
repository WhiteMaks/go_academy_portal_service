package util

import (
	"reflect"
	"testing"

	"github.com/go-playground/validator/v10"
	"github.com/stretchr/testify/require"
)

type e164WrongKindProbe struct {
	Phone int `validate:"e164"`
}

func TestValidateE164Value_PtrBranches(t *testing.T) {
	ok := "+79001234567"
	bad := "nope"
	blank := ""

	require.True(t, validateE164Value(reflect.ValueOf(ok)))
	require.True(t, validateE164Value(reflect.ValueOf(&ok)))
	require.True(t, validateE164Value(reflect.ValueOf(&blank)))
	require.True(t, validateE164Value(reflect.ValueOf((*string)(nil))))
	require.False(t, validateE164Value(reflect.ValueOf(bad)))
	require.False(t, validateE164Value(reflect.ValueOf(42)))

	n := 1
	require.False(t, validateE164Value(reflect.ValueOf(&n)))

	v := validator.New()
	require.NoError(t, v.RegisterValidation("e164", validateE164FieldLevel))
	require.Error(t, v.Struct(e164WrongKindProbe{Phone: 1}))
}
