package service

import (
	"testing"
	"time"

	"github.com/WhiteMaks/go_academy_portal_service/internal/model"
	"github.com/stretchr/testify/require"
)

func validAthleteCreateRequest() model.PostAthleteV1Request {
	return model.PostAthleteV1Request{
		LastName:  "Иванов",
		FirstName: "Иван",
		BirthDate: model.DateOnly{Time: time.Date(2012, 2, 2, 0, 0, 0, 0, time.UTC)},
		Phone:     "+79001234567",
	}
}

func TestPrepareCreateAthleteV1Params_ValidationBranches(t *testing.T) {
	_, err := prepareCreateAthleteV1Params(model.PostAthleteV1Request{
		LastName: "", FirstName: "A", Phone: "+79001234567",
		BirthDate: model.DateOnly{Time: time.Date(2012, 1, 1, 0, 0, 0, 0, time.UTC)},
	})
	require.ErrorIs(t, err, ErrAthleteValidation)

	parentName := "Parent"
	_, err = prepareCreateAthleteV1Params(model.PostAthleteV1Request{
		LastName: "A", FirstName: "B", Phone: "+79001234567",
		BirthDate:      model.DateOnly{Time: time.Date(2012, 1, 1, 0, 0, 0, 0, time.UTC)},
		ParentLastName: &parentName,
	})
	require.ErrorIs(t, err, ErrAthleteParentPartial)

	params, err := prepareCreateAthleteV1Params(validAthleteCreateRequest())
	require.NoError(t, err)
	require.Equal(t, "Иванов", params.PLastName)
	require.Equal(t, "+79001234567", params.PPhone)
}
