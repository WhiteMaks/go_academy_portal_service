package util

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestRegisterBindingValidators(t *testing.T) {
	require.NoError(t, RegisterBindingValidators())
}
