package model

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestBirthDateNotAfterToday(t *testing.T) {
	require.False(t, BirthDateNotAfterToday(DateOnly{}))
	past := DateOnly{Time: time.Date(2000, 1, 1, 0, 0, 0, 0, time.UTC)}
	require.True(t, BirthDateNotAfterToday(past))
	future := DateOnly{Time: time.Now().UTC().AddDate(1, 0, 0)}
	require.False(t, BirthDateNotAfterToday(future))
}

func TestValidateAthleteCreateBirthDates_FutureAthlete(t *testing.T) {
	future := DateOnly{Time: time.Now().UTC().AddDate(1, 0, 0)}
	req := PostAthleteV1Request{BirthDate: future}
	require.ErrorIs(t, ValidateAthleteCreateBirthDates(req), ErrAthleteBirthDateFuture)
}

func TestValidateAthleteCreateBirthDates_FutureParent2(t *testing.T) {
	future := DateOnly{Time: time.Now().UTC().AddDate(1, 0, 0)}
	req := PostAthleteV1Request{
		BirthDate:        DateOnly{Time: time.Date(2010, 1, 1, 0, 0, 0, 0, time.UTC)},
		Parent2BirthDate: &future,
	}
	require.ErrorIs(t, ValidateAthleteCreateBirthDates(req), ErrAthleteBirthDateFuture)
}

func TestValidateAthleteCreateBirthDates_ValidParents(t *testing.T) {
	parentBD := DateOnly{Time: time.Date(1985, 3, 1, 0, 0, 0, 0, time.UTC)}
	parent2BD := DateOnly{Time: time.Date(1987, 5, 2, 0, 0, 0, 0, time.UTC)}
	req := PostAthleteV1Request{
		BirthDate:        DateOnly{Time: time.Date(2010, 1, 1, 0, 0, 0, 0, time.UTC)},
		ParentBirthDate:  &parentBD,
		Parent2BirthDate: &parent2BD,
	}
	require.NoError(t, ValidateAthleteCreateBirthDates(req))
}

func TestValidateAthleteCreateBirthDates_FutureParent(t *testing.T) {
	futureParent := DateOnly{Time: time.Now().UTC().AddDate(1, 0, 0)}
	req := PostAthleteV1Request{
		BirthDate:       DateOnly{Time: time.Date(2010, 1, 1, 0, 0, 0, 0, time.UTC)},
		ParentBirthDate: &futureParent,
	}
	require.ErrorIs(t, ValidateAthleteCreateBirthDates(req), ErrAthleteBirthDateFuture)
}
