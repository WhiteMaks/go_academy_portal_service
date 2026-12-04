package model

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestValidateCoachCreateBirthDates(t *testing.T) {
	past := DateOnly{Time: time.Date(1990, 1, 1, 0, 0, 0, 0, time.UTC)}
	require.NoError(t, ValidateCoachCreateBirthDates(past))
	future := DateOnly{Time: time.Now().UTC().AddDate(2, 0, 0)}
	require.ErrorIs(t, ValidateCoachCreateBirthDates(future), ErrCoachBirthDateFuture)
}
