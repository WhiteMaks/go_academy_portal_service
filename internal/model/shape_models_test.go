package model

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestPutCoachV1Request_AsCreateShape(t *testing.T) {
	put := PutCoachV1Request{
		LastName: "A", FirstName: "B", Phone: "+79001234567",
		BirthDate:         DateOnly{Time: time.Date(1990, 1, 1, 0, 0, 0, 0, time.UTC)},
		SpecializationIDs: []int64{1, 2},
		ActivityStatus:    "active",
	}
	create := put.AsCreateShape()
	require.Equal(t, put.SpecializationIDs, create.SpecializationIDs)
	require.Equal(t, "B", create.FirstName)
}

func TestPutHallV1Request_AsCreateShape(t *testing.T) {
	put := PutHallV1Request{Name: "Зал", ActivityStatus: "active"}
	create := put.AsCreateShape()
	require.Equal(t, "Зал", create.Name)
	require.Equal(t, int64(0), create.BranchID)
}

func TestPutSpecializationV1Request_AsCreateShape(t *testing.T) {
	put := PutSpecializationV1Request{Name: "Дзюдо", ActivityStatus: "active"}
	require.Equal(t, PostSpecializationV1Request{Name: "Дзюдо"}, put.AsCreateShape())
}

func TestPutGroupV1Request_AsCreateShape(t *testing.T) {
	note := "n"
	put := PutGroupV1Request{
		Name: "G", CoachIDs: []int64{1}, SpecializationID: 2, ActivityStatus: "active", Note: &note,
	}
	create := put.AsCreateShape()
	require.Equal(t, &note, create.Note)
	require.Equal(t, int64(0), create.HallID)
}
