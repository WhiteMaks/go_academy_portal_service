package model

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestPrepareGetDashboardBirthdaysV1Params_Defaults(t *testing.T) {
	params, err := PrepareGetDashboardBirthdaysV1Params(GetDashboardBirthdaysV1Query{})
	require.NoError(t, err)
	require.Equal(t, DashboardBirthdaysWindowDaysDefault, params.WindowDays)
	require.False(t, params.AnchorDate.Time.IsZero())
}

func TestPrepareGetDashboardBirthdaysV1Params_WindowOutOfRange(t *testing.T) {
	zero := 0
	_, err := PrepareGetDashboardBirthdaysV1Params(GetDashboardBirthdaysV1Query{WindowDays: &zero})
	require.ErrorIs(t, err, ErrDashboardBirthdaysQuery)

	fifteen := 15
	_, err = PrepareGetDashboardBirthdaysV1Params(GetDashboardBirthdaysV1Query{WindowDays: &fifteen})
	require.ErrorIs(t, err, ErrDashboardBirthdaysQuery)
}

func TestValidateGetDashboardBirthdaysV1Query_ExplicitWindow(t *testing.T) {
	seven := 7
	require.NoError(t, ValidateGetDashboardBirthdaysV1Query(GetDashboardBirthdaysV1Query{WindowDays: &seven}))
}
