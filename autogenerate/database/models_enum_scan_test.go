package database

import (
	"database/sql/driver"
	"reflect"
	"testing"

	"github.com/stretchr/testify/require"
)

// sampleWireValues — один валидный wire-значение на каждый Root* enum (sqlc).
var sampleWireValues = map[string]string{
	"RootAthleteActivityStatus":        "active",
	"RootAthleteSubscriptionStatus":    "active",
	"RootAthleteSubscriptionType":      "monthly",
	"RootAttendanceChargeCoverage":     "session_pool",
	"RootAttendanceStatus":             "present",
	"RootBillingMode":                  "monthly",
	"RootBranchActivityStatus":         "active",
	"RootCoachActivityStatus":          "active",
	"RootGroupActivityStatus":          "active",
	"RootGroupScheduleRecurrence":      "weekly",
	"RootHallActivityStatus":           "active",
	"RootPaymentKind":                  "monthly",
	"RootPaymentMethod":                "cash",
	"RootSpecializationActivityStatus": "active",
	"RootTariffOverride":               "inherit_group",
	"RootTrainingAccessWhenInDebt":     "allow",
	"RootUserRole":                     "admin",
}

var rootEnumZeroValues = []any{
	RootAthleteActivityStatus(""),
	RootAthleteSubscriptionStatus(""),
	RootAthleteSubscriptionType(""),
	RootAttendanceChargeCoverage(""),
	RootAttendanceStatus(""),
	RootBillingMode(""),
	RootBranchActivityStatus(""),
	RootCoachActivityStatus(""),
	RootGroupActivityStatus(""),
	RootGroupScheduleRecurrence(""),
	RootHallActivityStatus(""),
	RootPaymentKind(""),
	RootPaymentMethod(""),
	RootSpecializationActivityStatus(""),
	RootTariffOverride(""),
	RootTrainingAccessWhenInDebt(""),
	RootUserRole(""),
}

var nullEnumZeroValues = []any{
	NullRootAthleteActivityStatus{},
	NullRootAthleteSubscriptionStatus{},
	NullRootAthleteSubscriptionType{},
	NullRootAttendanceChargeCoverage{},
	NullRootAttendanceStatus{},
	NullRootBillingMode{},
	NullRootBranchActivityStatus{},
	NullRootCoachActivityStatus{},
	NullRootGroupActivityStatus{},
	NullRootGroupScheduleRecurrence{},
	NullRootHallActivityStatus{},
	NullRootPaymentKind{},
	NullRootPaymentMethod{},
	NullRootSpecializationActivityStatus{},
	NullRootTariffOverride{},
	NullRootTrainingAccessWhenInDebt{},
	NullRootUserRole{},
}

func TestModels_RootEnumScan(t *testing.T) {
	for _, zero := range rootEnumZeroValues {
		typ := reflect.TypeOf(zero)
		sample, ok := sampleWireValues[typ.Name()]
		require.True(t, ok, "add sample wire for %s", typ.Name())

		t.Run(typ.Name(), func(t *testing.T) {
			t.Parallel()
			ptr := reflect.New(typ).Interface().(interface{ Scan(interface{}) error })

			require.NoError(t, ptr.Scan(sample))
			require.NoError(t, ptr.Scan([]byte(sample)))

			var again interface{ Scan(interface{}) error }
			again = reflect.New(typ).Interface().(interface{ Scan(interface{}) error })
			require.Error(t, again.Scan(42))
		})
	}
}

func TestModels_NullEnumScanAndValue(t *testing.T) {
	for _, zero := range nullEnumZeroValues {
		typ := reflect.TypeOf(zero)
		innerName := typ.Name()[4:] // NullRoot... -> Root...
		sample, ok := sampleWireValues[innerName]
		require.True(t, ok, "inner enum %s", innerName)

		t.Run(typ.Name(), func(t *testing.T) {
			t.Parallel()
			v := reflect.New(typ).Elem()

			scanner := v.Addr().Interface().(interface{ Scan(interface{}) error })
			require.NoError(t, scanner.Scan(nil))

			dv, err := v.Interface().(interface{ Value() (driver.Value, error) }).Value()
			require.NoError(t, err)
			require.Nil(t, dv)

			require.NoError(t, scanner.Scan(sample))
			dv, err = v.Interface().(interface{ Value() (driver.Value, error) }).Value()
			require.NoError(t, err)
			require.Equal(t, sample, dv)
		})
	}
}
