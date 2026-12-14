package service

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/WhiteMaks/go_academy_portal_service/autogenerate/database"
	"github.com/WhiteMaks/go_academy_portal_service/internal/model"
	"github.com/lib/pq"
	"github.com/stretchr/testify/require"
)

func TestStringSliceFromDB(t *testing.T) {
	require.Equal(t, []string{"judo"}, stringSliceFromDB([]string{"judo"}))
	require.Equal(t, []string{"judo"}, stringSliceFromDB(pq.StringArray{"judo"}))
	require.Nil(t, stringSliceFromDB(nil))
	require.Nil(t, stringSliceFromDB(123))
	require.Nil(t, stringSliceFromDB([]byte("{judo}")))
	require.Nil(t, stringSliceFromDB("{judo}"))
}

func TestNormalizeCoachPhone_Validation(t *testing.T) {
	_, err := normalizeCoachPhone("not-a-phone")
	require.ErrorIs(t, err, ErrCoachValidation)

	long := "+7" + strings.Repeat("9", model.CoachPhoneMaxLen)
	_, err = normalizeCoachPhone(long)
	require.ErrorIs(t, err, ErrCoachValidation)

	normalized, err := normalizeCoachPhone("+7 900 123-45-67")
	require.NoError(t, err)
	require.NotEmpty(t, normalized)
}

func TestMapCoachValidationMessage_OtherField(t *testing.T) {
	require.ErrorIs(t, mapCoachValidationMessage("unknown field"), ErrCoachValidation)
}

func TestNormalizeBranchesPagination(t *testing.T) {
	limit, offset := normalizeBranchesPagination(0, -3)
	require.Equal(t, model.BranchesListDefaultLimit, limit)
	require.Equal(t, 0, offset)
}

func TestParsePostgresStringArrayBytes_Empty(t *testing.T) {
	require.Nil(t, parsePostgresStringArrayBytes(nil))
	require.Nil(t, parsePostgresStringArrayBytes([]byte{}))
	require.Nil(t, parsePostgresStringArrayBytes([]byte("not-array")))
}

func TestClassifyCoachError(t *testing.T) {
	require.ErrorIs(t, classifyCoachError(context.Background(), &pq.Error{Code: database.PgErrNoDataFound, Message: "coach"}), ErrCoachNotFound)
	require.ErrorIs(t, classifyCoachError(context.Background(), &pq.Error{Code: database.PgErrUniqueViolation}), ErrCoachPhoneConflict)
	require.ErrorIs(t, classifyCoachError(context.Background(), &pq.Error{Code: database.PgErrInvalidParameterValue, Message: "phone invalid"}), ErrCoachValidation)
	plain := errors.New("io")
	require.Equal(t, plain, classifyCoachError(context.Background(), plain))
}
