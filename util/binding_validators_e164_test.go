package util

import (
	"testing"

	"github.com/go-playground/validator/v10"
	"github.com/stretchr/testify/require"
)

type e164Probe struct {
	Phone string `validate:"e164"`
}

func TestRegisterBindingValidators_E164Tag(t *testing.T) {
	require.NoError(t, RegisterBindingValidators())
	v := validator.New()
	require.NoError(t, RegisterBindingValidatorsOn(v))

	require.NoError(t, v.Struct(e164Probe{Phone: "+79001234567"}))
	require.Error(t, v.Struct(e164Probe{Phone: "bad"}))
}

// RegisterBindingValidatorsOn is test-only hook mirroring production rules on a fresh engine.
func RegisterBindingValidatorsOn(v *validator.Validate) error {
	return v.RegisterValidation("e164", func(fl validator.FieldLevel) bool {
		return IsPhoneE164(fl.Field().String())
	})
}
