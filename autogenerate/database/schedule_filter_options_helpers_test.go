package database

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"
)

type filterBranchJSON struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
}

type filterHallJSON struct {
	ID         int64   `json:"id"`
	BranchID   int64   `json:"branch_id"`
	Name       string  `json:"name"`
	Subtitle   *string `json:"subtitle"`
	BranchName string  `json:"branch_name"`
}

type filterCoachJSON struct {
	ID         int64   `json:"id"`
	FirstName  string  `json:"first_name"`
	LastName   string  `json:"last_name"`
	Patronymic *string `json:"patronymic"`
}

type filterGroupJSON struct {
	ID             int64  `json:"id"`
	Name           string `json:"name"`
	ActivityStatus string `json:"activity_status"`
}

func mustUnmarshalFilterBranches(t *testing.T, raw interface{}) []filterBranchJSON {
	t.Helper()
	return mustUnmarshalFilterSlice[filterBranchJSON](t, raw)
}

func mustUnmarshalFilterHalls(t *testing.T, raw interface{}) []filterHallJSON {
	t.Helper()
	return mustUnmarshalFilterSlice[filterHallJSON](t, raw)
}

func mustUnmarshalFilterCoaches(t *testing.T, raw interface{}) []filterCoachJSON {
	t.Helper()
	return mustUnmarshalFilterSlice[filterCoachJSON](t, raw)
}

func mustUnmarshalFilterGroups(t *testing.T, raw interface{}) []filterGroupJSON {
	t.Helper()
	return mustUnmarshalFilterSlice[filterGroupJSON](t, raw)
}

func mustUnmarshalFilterSlice[T any](t *testing.T, raw interface{}) []T {
	t.Helper()
	bytes, ok := raw.([]byte)
	require.True(t, ok, "type=%T", raw)
	var out []T
	require.NoError(t, json.Unmarshal(bytes, &out))
	return out
}

func requireContainsBranch(t *testing.T, rows []filterBranchJSON, id int64, name string) {
	t.Helper()
	for _, row := range rows {
		if row.ID == id {
			require.Equal(t, name, row.Name)
			return
		}
	}
	t.Fatalf("branch id=%d not found", id)
}

func requireContainsHall(t *testing.T, rows []filterHallJSON, hallID, branchID int64, branchName, subtitle string) {
	t.Helper()
	for _, row := range rows {
		if row.ID != hallID {
			continue
		}
		require.Equal(t, branchID, row.BranchID)
		require.Equal(t, branchName, row.BranchName)
		require.NotNil(t, row.Subtitle)
		require.Equal(t, subtitle, *row.Subtitle)
		return
	}
	t.Fatalf("hall id=%d not found", hallID)
}

func requireContainsCoach(t *testing.T, rows []filterCoachJSON, id int64, firstName, patronymic string) {
	t.Helper()
	for _, row := range rows {
		if row.ID != id {
			continue
		}
		require.Equal(t, firstName, row.FirstName)
		require.NotNil(t, row.Patronymic)
		require.Equal(t, patronymic, *row.Patronymic)
		return
	}
	t.Fatalf("coach id=%d not found", id)
}

func requireNotContainsCoach(t *testing.T, rows []filterCoachJSON, id int64) {
	t.Helper()
	for _, row := range rows {
		if row.ID == id {
			t.Fatalf("coach id=%d should be excluded", id)
		}
	}
}

func requireContainsGroup(t *testing.T, rows []filterGroupJSON, id int64, status string) {
	t.Helper()
	for _, row := range rows {
		if row.ID == id {
			require.Equal(t, status, row.ActivityStatus)
			return
		}
	}
	t.Fatalf("group id=%d not found", id)
}

func requireNotContainsGroup(t *testing.T, rows []filterGroupJSON, id int64) {
	t.Helper()
	for _, row := range rows {
		if row.ID == id {
			t.Fatalf("group id=%d should be excluded", id)
		}
	}
}
