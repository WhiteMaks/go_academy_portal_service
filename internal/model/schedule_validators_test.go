package model

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestValidateGetScheduleEventsV1Query(t *testing.T) {
	require.Error(t, ValidateGetScheduleEventsV1Query(GetScheduleEventsV1Query{
		From: DateOnly{Time: time.Date(2026, 12, 2, 0, 0, 0, 0, time.UTC)},
		To:   DateOnly{Time: time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)},
	}))

	require.Error(t, ValidateGetScheduleEventsV1Query(GetScheduleEventsV1Query{
		From: DateOnly{Time: time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)},
		To:   DateOnly{Time: time.Date(2027, 1, 31, 0, 0, 0, 0, time.UTC)},
	}))

	require.NoError(t, ValidateGetScheduleEventsV1Query(GetScheduleEventsV1Query{
		From: DateOnly{Time: time.Date(2026, 11, 24, 0, 0, 0, 0, time.UTC)},
		To:   DateOnly{Time: time.Date(2026, 11, 30, 0, 0, 0, 0, time.UTC)},
	}))

	require.Error(t, ValidateGetScheduleEventsV1Query(GetScheduleEventsV1Query{}))

	active := "active"
	require.NoError(t, ValidateGetScheduleEventsV1Query(GetScheduleEventsV1Query{
		From:           DateOnly{Time: time.Date(2026, 11, 24, 0, 0, 0, 0, time.UTC)},
		To:             DateOnly{Time: time.Date(2026, 11, 30, 0, 0, 0, 0, time.UTC)},
		ActivityStatus: &active,
	}))
	bad := "paused"
	require.Error(t, ValidateGetScheduleEventsV1Query(GetScheduleEventsV1Query{
		From:           DateOnly{Time: time.Date(2026, 11, 24, 0, 0, 0, 0, time.UTC)},
		To:             DateOnly{Time: time.Date(2026, 11, 30, 0, 0, 0, 0, time.UTC)},
		ActivityStatus: &bad,
	}))
}
