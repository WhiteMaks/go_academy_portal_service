package route

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestRouteConstants_NonEmpty(t *testing.T) {
	paths := []string{
		ApiUserV1,
		ApiAthletesV1,
		ApiGroupsV1,
		ApiPaymentsOverviewV1,
		ApiScheduleEventsV1,
		ApiMicroserviceV1,
	}
	for _, p := range paths {
		require.NotEmpty(t, p)
		require.Contains(t, p, "/api/")
	}
}
