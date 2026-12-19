package service

import (
	"testing"

	"github.com/WhiteMaks/go_academy_portal_service/autogenerate/database"
	"github.com/WhiteMaks/go_academy_portal_service/internal/model"
	"github.com/stretchr/testify/require"
)

func TestPrepareResponses_AndUserParams(t *testing.T) {
	require.Equal(t, model.EmptyResponse{}, PrepareEmptyResponse())
	require.Contains(t, PrepareForbiddenErrorResponse().Message, "forbidden")

	params, err := PrepareCreateUserV1RecordParams(model.PostUserV1Request{
		Username: "user1",
		Password: "secret-pass",
	}, database.RootUserRoleCoach, true)
	require.NoError(t, err)
	require.Equal(t, "user1", params.PUsername)
	require.NotEmpty(t, params.PPassword)
	require.Equal(t, database.RootUserRoleCoach, params.PRole)
	require.True(t, params.PIsActive)
}
