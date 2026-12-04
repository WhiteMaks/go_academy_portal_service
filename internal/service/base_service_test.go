package service

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestPrepareErrorResponse(t *testing.T) {
	resp := PrepareErrorResponse(errors.New("boom"))
	require.Equal(t, "boom", resp.Message)
}

func TestPrepareForbiddenErrorResponse(t *testing.T) {
	resp := PrepareForbiddenErrorResponse()
	require.Equal(t, "forbidden", resp.Message)
}

func TestPrepareEmptyResponse(t *testing.T) {
	require.NotNil(t, PrepareEmptyResponse())
}
