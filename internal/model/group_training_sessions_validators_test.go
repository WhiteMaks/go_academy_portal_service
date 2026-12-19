package model

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestValidateGetGroupTrainingSessionsV1Query(t *testing.T) {
	from := DateOnly{Time: time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)}
	to := DateOnly{Time: time.Date(2026, 4, 3, 0, 0, 0, 0, time.UTC)}
	require.NoError(t, ValidateGetGroupTrainingSessionsV1Query(GetGroupTrainingSessionsV1Query{From: from, To: to}))

	toWide := DateOnly{Time: from.Time.AddDate(0, 0, GroupTrainingSessionsMaxSpanDays)}
	require.Error(t, ValidateGetGroupTrainingSessionsV1Query(GetGroupTrainingSessionsV1Query{From: from, To: toWide}))

	require.Error(t, ValidateGetGroupTrainingSessionsV1Query(GetGroupTrainingSessionsV1Query{}))
	require.Error(t, ValidateGetGroupTrainingSessionsV1Query(GetGroupTrainingSessionsV1Query{
		From: to, To: from,
	}))
}
