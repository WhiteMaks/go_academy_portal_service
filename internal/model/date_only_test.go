package model

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestDateOnly_MarshalJSON_ZeroIsNull(t *testing.T) {
	data, err := json.Marshal(DateOnly{})
	require.NoError(t, err)
	require.Equal(t, "null", string(data))
}

func TestDateOnly_JSONRoundTrip(t *testing.T) {
	orig := DateOnly{Time: time.Date(2015, 7, 8, 15, 30, 0, 0, time.UTC)}
	data, err := json.Marshal(orig)
	require.NoError(t, err)
	require.Equal(t, `"2015-07-08"`, string(data))

	var decoded DateOnly
	require.NoError(t, json.Unmarshal(data, &decoded))
	require.Equal(t, time.Date(2015, 7, 8, 0, 0, 0, 0, time.UTC), decoded.Time)

	var zero DateOnly
	require.NoError(t, json.Unmarshal([]byte("null"), &zero))
	require.True(t, zero.Time.IsZero())
}

func TestDateOnly_UnmarshalTextAndParam(t *testing.T) {
	var d DateOnly
	require.NoError(t, d.UnmarshalText([]byte("2020-01-02")))
	require.Equal(t, 2020, d.Time.Year())

	require.NoError(t, d.UnmarshalParam("2020-03-04"))
	require.Equal(t, 3, int(d.Time.Month()))

	require.Error(t, d.UnmarshalText([]byte("")))
	require.Error(t, d.UnmarshalText([]byte("not-a-date")))
}

func TestPutAthleteV1Request_AsCreateShape(t *testing.T) {
	note := "n"
	put := PutAthleteV1Request{
		LastName: "A", FirstName: "B", Phone: AthletePhone("+79001234567"),
		BirthDate: DateOnly{Time: time.Date(2010, 1, 1, 0, 0, 0, 0, time.UTC)},
		Note:      &note, ActivityStatus: "active",
	}
	create := put.AsCreateShape()
	require.Equal(t, put.LastName, create.LastName)
	require.Equal(t, put.Note, create.Note)
}

func TestPutBranchV1Request_AsCreateShape(t *testing.T) {
	put := PutBranchV1Request{Name: "N", Address: "A", ActivityStatus: "active"}
	require.Equal(t, PostBranchV1Request{Name: "N", Address: "A"}, put.AsCreateShape())
}
