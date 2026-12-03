package model

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestValidateAthleteIdentityBlock_emptyOk(t *testing.T) {
	req := PostAthleteV1Request{
		BirthDate: DateOnly{Time: time.Date(2010, 1, 1, 0, 0, 0, 0, time.UTC)},
	}
	require.NoError(t, ValidateAthleteIdentityBlock(req))
}

func TestValidateAthleteIdentityBlock_partialRejected(t *testing.T) {
	series := "1234"
	req := PostAthleteV1Request{
		BirthDate:      DateOnly{Time: time.Date(2010, 1, 1, 0, 0, 0, 0, time.UTC)},
		IdentitySeries: &series,
	}
	require.Error(t, ValidateAthleteIdentityBlock(req))
}

func TestValidateAthleteIdentityBlock_passportOk(t *testing.T) {
	kind := AthleteIdentityKindPassport
	series := "1234"
	number := "567890"
	issuedBy := "УМВД"
	unit := "130-001"
	issuedOn := DateOnly{Time: time.Date(2020, 5, 10, 0, 0, 0, 0, time.UTC)}
	req := PostAthleteV1Request{
		BirthDate:            DateOnly{Time: time.Date(2010, 1, 1, 0, 0, 0, 0, time.UTC)},
		IdentityDocumentKind: &kind,
		IdentitySeries:       &series,
		IdentityNumber:       &number,
		IdentityIssuedBy:     &issuedBy,
		IdentityUnitCode:     &unit,
		IdentityIssuedOn:     &issuedOn,
	}
	require.NoError(t, ValidateAthleteIdentityBlock(req))
}
