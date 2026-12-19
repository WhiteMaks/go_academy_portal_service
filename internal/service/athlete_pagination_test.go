package service

import (
	"testing"

	"github.com/WhiteMaks/go_academy_portal_service/internal/model"
	"github.com/stretchr/testify/require"
)

func TestNormalizeAthletesPagination(t *testing.T) {
	limit, offset := normalizeAthletesPagination(0, -3)
	require.Equal(t, model.AthletesListDefaultLimit, limit)
	require.Equal(t, 0, offset)

	limit, offset = normalizeAthletesPagination(10, 5)
	require.Equal(t, 10, limit)
	require.Equal(t, 5, offset)
}

func TestNormalizeAthletePhone_AlreadyE164(t *testing.T) {
	phone, err := normalizeAthletePhone(model.AthletePhone("+79001234567"))
	require.NoError(t, err)
	require.True(t, phone.Valid)
	require.Equal(t, "+79001234567", phone.String)
}
