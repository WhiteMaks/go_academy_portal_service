package util

import (
	"testing"

	"github.com/gin-gonic/gin/binding"
	"github.com/go-playground/validator/v10"
	"github.com/stretchr/testify/require"
)

func TestRegisterBindingValidators(t *testing.T) {
	require.NoError(t, RegisterBindingValidators())
}

func TestRegisterBindingValidators_E164RejectsNonString(t *testing.T) {
	require.NoError(t, RegisterBindingValidators())
	engine, ok := binding.Validator.Engine().(*validator.Validate)
	require.True(t, ok)

	require.Error(t, engine.Var(1, "e164"))
}
