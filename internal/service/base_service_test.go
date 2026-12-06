package service

import (
	"errors"
	"testing"

	"github.com/WhiteMaks/go_academy_portal_service/autogenerate/database"
	"github.com/WhiteMaks/go_academy_portal_service/internal/model"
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

func TestPrepareCreateUserV1RecordParams_Success(t *testing.T) {
	params, err := PrepareCreateUserV1RecordParams(model.PostUserV1Request{
		Username: "admin1",
		Password: "secret-pass-12",
	}, database.RootUserRoleAdmin, true)
	require.NoError(t, err)
	require.Equal(t, "admin1", params.PUsername)
	require.Equal(t, database.RootUserRoleAdmin, params.PRole)
	require.True(t, params.PIsActive)
	require.NotEmpty(t, params.PPassword)
}
