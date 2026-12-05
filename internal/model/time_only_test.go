package model

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestTimeOnly_MarshalJSON_ZeroIsNull(t *testing.T) {
	data, err := json.Marshal(TimeOnly{})
	require.NoError(t, err)
	require.Equal(t, "null", string(data))
	require.True(t, TimeOnlyToPgTime(TimeOnly{}).IsZero())
}

func TestTimeOnly_JSONAndPgConversion(t *testing.T) {
	orig := TimeOnly{Time: time.Date(0, 1, 1, 10, 30, 45, 0, time.UTC)}
	data, err := json.Marshal(orig)
	require.NoError(t, err)
	require.Equal(t, `"10:30:45"`, string(data))

	var decoded TimeOnly
	require.NoError(t, json.Unmarshal([]byte(`"09:15"`), &decoded))
	require.Equal(t, 9, decoded.Time.Hour())
	require.Equal(t, 15, decoded.Time.Minute())

	var zero TimeOnly
	require.NoError(t, json.Unmarshal([]byte("null"), &zero))
	require.True(t, zero.Time.IsZero())

	pg := TimeOnlyToPgTime(orig)
	require.Equal(t, 2000, pg.Year())
	require.Equal(t, 10, pg.Hour())

	round := PgTimeToTimeOnly(pg)
	require.Equal(t, 10, round.Time.Hour())
	require.Equal(t, 30, round.Time.Minute())
}

func TestTimeOnly_UnmarshalInvalid(t *testing.T) {
	var clock TimeOnly
	require.Error(t, clock.UnmarshalJSON([]byte(`""`)))
	require.Error(t, clock.UnmarshalJSON([]byte(`"25:99:99"`)))
}
