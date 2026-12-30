package database

import (
	"database/sql"
	"fmt"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestAttendanceCharge_FirstAbsentDebitsSessionPool(t *testing.T) {
	fix := setupAttChargeFixture(t, "fstabs", 10)
	athleteID := addAthleteToGroup(t, fix.Ctx, fix.GroupID, "+7920", "abs1")
	grantSessionsPurchase(t, fix.Ctx, athleteID, 3, fix.Occurrence, fix.UnitCents)
	start := athleteSessionsRemaining(t, fix.Ctx, athleteID)

	upsertAttendanceMarks(t, fix.Ctx, fix.GroupID, fix.SessionID,
		[]string{formatAttendanceMarkComposite(athleteID, "absent")})

	require.Equal(t, start-1, athleteSessionsRemaining(t, fix.Ctx, athleteID))
	require.Equal(t, 1, testCountAttendanceCharges(t, fix.Ctx, athleteID, fix.GroupID, fix.Occurrence, RootAttendanceChargeCoverageSessionPool))
	require.Equal(t, 1, testCountBillingTimelineDebits(t, fix.Ctx, athleteID))
}

func TestAttendanceCharge_FirstSickNoDebit(t *testing.T) {
	fix := setupAttChargeFixture(t, "fstsck", 11)
	athleteID := addAthleteToGroup(t, fix.Ctx, fix.GroupID, "+7921", "sck1")
	grantSessionsPurchase(t, fix.Ctx, athleteID, 3, fix.Occurrence, fix.UnitCents)
	start := athleteSessionsRemaining(t, fix.Ctx, athleteID)

	upsertAttendanceMarks(t, fix.Ctx, fix.GroupID, fix.SessionID,
		[]string{formatAttendanceMarkComposite(athleteID, "sick")})

	require.Equal(t, start, athleteSessionsRemaining(t, fix.Ctx, athleteID))
	require.Equal(t, 0, testCountAttendanceCharges(t, fix.Ctx, athleteID, fix.GroupID, fix.Occurrence, RootAttendanceChargeCoverageSessionPool))
	require.Equal(t, 0, testCountBillingTimelineDebits(t, fix.Ctx, athleteID))
}

func TestAttendanceCharge_RepeatBillableIdempotent(t *testing.T) {
	fix := setupAttChargeFixture(t, "rpt", 12)
	athleteID := addAthleteToGroup(t, fix.Ctx, fix.GroupID, "+7922", "rpt1")
	grantSessionsPurchase(t, fix.Ctx, athleteID, 4, fix.Occurrence, fix.UnitCents)
	start := athleteSessionsRemaining(t, fix.Ctx, athleteID)

	mark := func(status string) {
		upsertAttendanceMarks(t, fix.Ctx, fix.GroupID, fix.SessionID,
			[]string{formatAttendanceMarkComposite(athleteID, status)})
	}

	mark("present")
	afterFirst := athleteSessionsRemaining(t, fix.Ctx, athleteID)
	require.Equal(t, start-1, afterFirst)

	mark("present")
	mark("absent")
	mark("absent")
	require.Equal(t, afterFirst, athleteSessionsRemaining(t, fix.Ctx, athleteID))
	require.Equal(t, 1, testCountAttendanceCharges(t, fix.Ctx, athleteID, fix.GroupID, fix.Occurrence, RootAttendanceChargeCoverageSessionPool))
}

func TestAttendanceCharge_SickTwiceNoDebit(t *testing.T) {
	fix := setupAttChargeFixture(t, "sck2", 13)
	athleteID := addAthleteToGroup(t, fix.Ctx, fix.GroupID, "+7923", "sck2")
	grantSessionsPurchase(t, fix.Ctx, athleteID, 2, fix.Occurrence, fix.UnitCents)
	start := athleteSessionsRemaining(t, fix.Ctx, athleteID)

	for i := 0; i < 2; i++ {
		upsertAttendanceMarks(t, fix.Ctx, fix.GroupID, fix.SessionID,
			[]string{formatAttendanceMarkComposite(athleteID, "sick")})
	}
	require.Equal(t, start, athleteSessionsRemaining(t, fix.Ctx, athleteID))
	require.Equal(t, 0, testCountAttendanceCharges(t, fix.Ctx, athleteID, fix.GroupID, fix.Occurrence, RootAttendanceChargeCoverageSessionPool))
}

func TestAttendanceCharge_StatusTransitionSessions(t *testing.T) {
	// Тот же сценарий, что в проде: present ↔ absent без возврата; sick возвращает/не списывает.
	fix := setupAttChargeFixture(t, "trans", 14)
	athleteID := addAthleteToGroup(t, fix.Ctx, fix.GroupID, "+7924", "trn1")
	grantSessionsPurchase(t, fix.Ctx, athleteID, 5, fix.Occurrence, fix.UnitCents)

	mark := func(status string) {
		upsertAttendanceMarks(t, fix.Ctx, fix.GroupID, fix.SessionID,
			[]string{formatAttendanceMarkComposite(athleteID, status)})
	}
	rem := func() int32 { return athleteSessionsRemaining(t, fix.Ctx, athleteID) }
	start := rem()

	mark("absent")
	require.Equal(t, start-1, rem())
	mark("present")
	require.Equal(t, start-1, rem())
	mark("sick")
	require.Equal(t, start, rem())
	mark("present")
	require.Equal(t, start-1, rem())
}

func TestAttendanceCharge_DirectApplyWrongPrevSimulatesLeakNoDebit(t *testing.T) {
	fix := setupAttChargeFixture(t, "leakdir", 15)
	athleteID := addAthleteToGroup(t, fix.Ctx, fix.GroupID, "+7925", "lk1")
	grantSessionsPurchase(t, fix.Ctx, athleteID, 2, fix.Occurrence, fix.UnitCents)
	start := athleteSessionsRemaining(t, fix.Ctx, athleteID)

	prev := "present"
	leaked := testApplyAttendanceChargeDirect(t, fix.Ctx, athleteID, fix.GroupID, fix.SessionID, fix.Occurrence, "present", &prev)
	require.NotEmpty(t, leaked)
	require.Equal(t, "noop", leaked[0].Action)
	require.Equal(t, start, athleteSessionsRemaining(t, fix.Ctx, athleteID))

	applied := testApplyAttendanceChargeDirect(t, fix.Ctx, athleteID, fix.GroupID, fix.SessionID, fix.Occurrence, "present", nil)
	require.NotEmpty(t, applied)
	require.Equal(t, "applied", applied[0].Action)
	require.Equal(t, "session_pool", applied[0].Coverage)
	require.Equal(t, start-1, athleteSessionsRemaining(t, fix.Ctx, athleteID))
}

func TestAttendanceCharge_BatchThreeAthletesEachDebitOnce(t *testing.T) {
	fix := setupAttChargeFixture(t, "b3", 16)
	a1 := addAthleteToGroup(t, fix.Ctx, fix.GroupID, "+7930", "b3a")
	a2 := addAthleteToGroup(t, fix.Ctx, fix.GroupID, "+7931", "b3b")
	a3 := addAthleteToGroup(t, fix.Ctx, fix.GroupID, "+7932", "b3c")
	for _, id := range []int64{a1, a2, a3} {
		grantSessionsPurchase(t, fix.Ctx, id, 2, fix.Occurrence, fix.UnitCents)
	}

	before := map[int64]int32{
		a1: athleteSessionsRemaining(t, fix.Ctx, a1),
		a2: athleteSessionsRemaining(t, fix.Ctx, a2),
		a3: athleteSessionsRemaining(t, fix.Ctx, a3),
	}

	upsertAttendanceMarks(t, fix.Ctx, fix.GroupID, fix.SessionID, []string{
		formatAttendanceMarkComposite(a1, "present"),
		formatAttendanceMarkComposite(a2, "absent"),
		formatAttendanceMarkComposite(a3, "present"),
	})

	require.Equal(t, before[a1]-1, athleteSessionsRemaining(t, fix.Ctx, a1))
	require.Equal(t, before[a2]-1, athleteSessionsRemaining(t, fix.Ctx, a2))
	require.Equal(t, before[a3]-1, athleteSessionsRemaining(t, fix.Ctx, a3))
}

func TestAttendanceCharge_BatchSecondAthleteLeakPrevAbsent(t *testing.T) {
	fix := setupAttChargeFixture(t, "blkabs", 17)
	first := addAthleteToGroup(t, fix.Ctx, fix.GroupID, "+7933", "bla")
	second := addAthleteToGroup(t, fix.Ctx, fix.GroupID, "+7934", "blb")
	grantSessionsPurchase(t, fix.Ctx, second, 3, fix.Occurrence, fix.UnitCents)

	upsertAttendanceMarks(t, fix.Ctx, fix.GroupID, fix.SessionID,
		[]string{formatAttendanceMarkComposite(first, "absent")})

	before := athleteSessionsRemaining(t, fix.Ctx, second)
	upsertAttendanceMarks(t, fix.Ctx, fix.GroupID, fix.SessionID, []string{
		formatAttendanceMarkComposite(first, "absent"),
		formatAttendanceMarkComposite(second, "present"),
	})
	require.Equal(t, before-1, athleteSessionsRemaining(t, fix.Ctx, second))
}

func TestAttendanceCharge_BatchSecondAthleteLeakPrevSick(t *testing.T) {
	fix := setupAttChargeFixture(t, "blksck", 18)
	first := addAthleteToGroup(t, fix.Ctx, fix.GroupID, "+7935", "bls")
	second := addAthleteToGroup(t, fix.Ctx, fix.GroupID, "+7936", "bls2")
	grantSessionsPurchase(t, fix.Ctx, second, 3, fix.Occurrence, fix.UnitCents)

	upsertAttendanceMarks(t, fix.Ctx, fix.GroupID, fix.SessionID,
		[]string{formatAttendanceMarkComposite(first, "sick")})

	before := athleteSessionsRemaining(t, fix.Ctx, second)
	upsertAttendanceMarks(t, fix.Ctx, fix.GroupID, fix.SessionID, []string{
		formatAttendanceMarkComposite(first, "sick"),
		formatAttendanceMarkComposite(second, "present"),
	})
	require.Equal(t, before-1, athleteSessionsRemaining(t, fix.Ctx, second))
}

func TestAttendanceCharge_BatchReverseOrderNewAthletes(t *testing.T) {
	fix := setupAttChargeFixture(t, "rev", 19)
	a := addAthleteToGroup(t, fix.Ctx, fix.GroupID, "+7937", "revA")
	b := addAthleteToGroup(t, fix.Ctx, fix.GroupID, "+7938", "revB")
	grantSessionsPurchase(t, fix.Ctx, a, 2, fix.Occurrence, fix.UnitCents)
	grantSessionsPurchase(t, fix.Ctx, b, 2, fix.Occurrence, fix.UnitCents)

	bBefore := athleteSessionsRemaining(t, fix.Ctx, b)
	aBefore := athleteSessionsRemaining(t, fix.Ctx, a)

	upsertAttendanceMarks(t, fix.Ctx, fix.GroupID, fix.SessionID, []string{
		formatAttendanceMarkComposite(b, "present"),
		formatAttendanceMarkComposite(a, "present"),
	})

	require.Equal(t, bBefore-1, athleteSessionsRemaining(t, fix.Ctx, b))
	require.Equal(t, aBefore-1, athleteSessionsRemaining(t, fix.Ctx, a))
}

func TestAttendanceCharge_BatchResaveWholeGroupIdempotent(t *testing.T) {
	fix := setupAttChargeFixture(t, "rsv", 20)
	a := addAthleteToGroup(t, fix.Ctx, fix.GroupID, "+7939", "rsvA")
	b := addAthleteToGroup(t, fix.Ctx, fix.GroupID, "+7940", "rsvB")
	grantSessionsPurchase(t, fix.Ctx, a, 3, fix.Occurrence, fix.UnitCents)
	grantSessionsPurchase(t, fix.Ctx, b, 3, fix.Occurrence, fix.UnitCents)

	batch := []string{
		formatAttendanceMarkComposite(a, "present"),
		formatAttendanceMarkComposite(b, "absent"),
	}
	upsertAttendanceMarks(t, fix.Ctx, fix.GroupID, fix.SessionID, batch)
	afterFirstA := athleteSessionsRemaining(t, fix.Ctx, a)
	afterFirstB := athleteSessionsRemaining(t, fix.Ctx, b)

	upsertAttendanceMarks(t, fix.Ctx, fix.GroupID, fix.SessionID, batch)
	require.Equal(t, afterFirstA, athleteSessionsRemaining(t, fix.Ctx, a))
	require.Equal(t, afterFirstB, athleteSessionsRemaining(t, fix.Ctx, b))
}

func TestAttendanceCharge_ExemptInsertsNoneNotInTimeline(t *testing.T) {
	fix := setupAttChargeFixture(t, "exm", 21)
	athleteID := addAthleteToGroup(t, fix.Ctx, fix.GroupID, "+7941", "exm1")
	_, err := testQueries.UpsertAthleteBillingProfileV1(fix.Ctx, UpsertAthleteBillingProfileV1Params{
		PAthleteID: athleteID, PBillingMode: RootBillingModeMonthly,
		PPricingGroupID: sql.NullInt64{Int64: fix.GroupID, Valid: true},
		PTariffOverride: RootTariffOverrideInheritGroup,
		PIsExempt:       true,
	})
	require.NoError(t, err)

	rows := upsertAttendanceMarks(t, fix.Ctx, fix.GroupID, fix.SessionID,
		[]string{formatAttendanceMarkComposite(athleteID, "present")})
	w := warningsForAthlete(rows, athleteID)
	require.NotEmpty(t, w)
	require.Equal(t, "no_coverage", w[0].WarningCode)

	require.Equal(t, 1, testCountAttendanceCharges(t, fix.Ctx, athleteID, fix.GroupID, fix.Occurrence, RootAttendanceChargeCoverageNone))
	require.Equal(t, 0, testCountBillingTimelineDebits(t, fix.Ctx, athleteID))
}

func TestAttendanceCharge_SingleSessionZeroPoolWarning(t *testing.T) {
	fix := setupAttChargeFixture(t, "ss0", 22)
	athleteID := addAthleteToGroup(t, fix.Ctx, fix.GroupID, "+7942", "ss01")
	_, err := testQueries.UpsertAthleteBillingProfileV1(fix.Ctx, UpsertAthleteBillingProfileV1Params{
		PAthleteID: athleteID, PBillingMode: RootBillingModeSingleSession,
		PPricingGroupID: sql.NullInt64{Int64: fix.GroupID, Valid: true},
		PTariffOverride: RootTariffOverrideInheritGroup,
	})
	require.NoError(t, err)

	rows := upsertAttendanceMarks(t, fix.Ctx, fix.GroupID, fix.SessionID,
		[]string{formatAttendanceMarkComposite(athleteID, "present")})
	w := warningsForAthlete(rows, athleteID)
	require.True(t, len(w) > 0, "expected sessions_depleted warning")
	require.Equal(t, "sessions_depleted", w[0].WarningCode)

	require.Equal(t, int32(-1), athleteSessionsRemaining(t, fix.Ctx, athleteID))
	require.Equal(t, 1, testCountAttendanceCharges(t, fix.Ctx, athleteID, fix.GroupID, fix.Occurrence, RootAttendanceChargeCoverageSessionDebt))
	require.Equal(t, 1, testCountBillingTimelineDebits(t, fix.Ctx, athleteID))
}

func TestAttendanceCharge_LastSessionEmitsDepletedWarning(t *testing.T) {
	fix := setupAttChargeFixture(t, "lst", 23)
	athleteID := addAthleteToGroup(t, fix.Ctx, fix.GroupID, "+7943", "lst1")
	grantSessionsPurchase(t, fix.Ctx, athleteID, 1, fix.Occurrence, fix.UnitCents)

	rows := upsertAttendanceMarks(t, fix.Ctx, fix.GroupID, fix.SessionID,
		[]string{formatAttendanceMarkComposite(athleteID, "present")})
	w := warningsForAthlete(rows, athleteID)
	codes := make([]string, 0, len(w))
	for _, row := range w {
		codes = append(codes, row.WarningCode)
	}
	require.Contains(t, codes, "sessions_depleted")
	require.Equal(t, int32(0), athleteSessionsRemaining(t, fix.Ctx, athleteID))
	require.Equal(t, 1, testCountBillingTimelineDebits(t, fix.Ctx, athleteID))
}

func TestAttendanceCharge_LowSessionsWarning(t *testing.T) {
	fix := setupAttChargeFixture(t, "low", 24)
	athleteID := addAthleteToGroup(t, fix.Ctx, fix.GroupID, "+7944", "low1")
	grantSessionsPurchase(t, fix.Ctx, athleteID, 2, fix.Occurrence, fix.UnitCents)

	rows := upsertAttendanceMarks(t, fix.Ctx, fix.GroupID, fix.SessionID,
		[]string{formatAttendanceMarkComposite(athleteID, "absent")})
	w := warningsForAthlete(rows, athleteID)
	codes := make([]string, 0, len(w))
	for _, row := range w {
		codes = append(codes, row.WarningCode)
	}
	require.Contains(t, codes, "sessions_low")
}

func TestAttendanceCharge_MonthlyGrantThenPresentDebits(t *testing.T) {
	fix := setupAttChargeFixture(t, "mth", 25)
	athleteID := addAthleteToGroup(t, fix.Ctx, fix.GroupID, "+7945", "mth1")
	_, err := testQueries.RecordPaymentV1(fix.Ctx, RecordPaymentV1Params{
		PAthleteID: athleteID, PKind: RootPaymentKindMonthly, PAmountCents: 350000,
		PPaidAt: fix.Occurrence, PMethod: RootPaymentMethodCash,
		PMonthsCount: sql.NullInt32{Int32: 1, Valid: true},
	})
	require.NoError(t, err)
	before := athleteSessionsRemaining(t, fix.Ctx, athleteID)
	require.Greater(t, before, int32(0))

	upsertAttendanceMarks(t, fix.Ctx, fix.GroupID, fix.SessionID,
		[]string{formatAttendanceMarkComposite(athleteID, "present")})
	require.Equal(t, before-1, athleteSessionsRemaining(t, fix.Ctx, athleteID))
}

func TestAttendanceCharge_UniqueChargePerGroupDay(t *testing.T) {
	fix := setupAttChargeFixture(t, "uniq", 26)
	athleteID := addAthleteToGroup(t, fix.Ctx, fix.GroupID, "+7946", "uniq1")
	grantSessionsPurchase(t, fix.Ctx, athleteID, 3, fix.Occurrence, fix.UnitCents)

	upsertAttendanceMarks(t, fix.Ctx, fix.GroupID, fix.SessionID,
		[]string{formatAttendanceMarkComposite(athleteID, "present")})
	upsertAttendanceMarks(t, fix.Ctx, fix.GroupID, fix.SessionID,
		[]string{formatAttendanceMarkComposite(athleteID, "sick")})
	upsertAttendanceMarks(t, fix.Ctx, fix.GroupID, fix.SessionID,
		[]string{formatAttendanceMarkComposite(athleteID, "absent")})

	totalPool := testCountAttendanceCharges(t, fix.Ctx, athleteID, fix.GroupID, fix.Occurrence, RootAttendanceChargeCoverageSessionPool)
	require.Equal(t, 1, totalPool)
}

func TestAttendanceCharge_RestoreWithoutChargeIsNoop(t *testing.T) {
	fix := setupAttChargeFixture(t, "nopr", 27)
	athleteID := addAthleteToGroup(t, fix.Ctx, fix.GroupID, "+7947", "nop1")
	grantSessionsPurchase(t, fix.Ctx, athleteID, 2, fix.Occurrence, fix.UnitCents)
	start := athleteSessionsRemaining(t, fix.Ctx, athleteID)

	upsertAttendanceMarks(t, fix.Ctx, fix.GroupID, fix.SessionID,
		[]string{formatAttendanceMarkComposite(athleteID, "sick")})
	upsertAttendanceMarks(t, fix.Ctx, fix.GroupID, fix.SessionID,
		[]string{formatAttendanceMarkComposite(athleteID, "present")})
	upsertAttendanceMarks(t, fix.Ctx, fix.GroupID, fix.SessionID,
		[]string{formatAttendanceMarkComposite(athleteID, "sick")})

	require.Equal(t, start, athleteSessionsRemaining(t, fix.Ctx, athleteID))
	require.Equal(t, 0, testCountAttendanceCharges(t, fix.Ctx, athleteID, fix.GroupID, fix.Occurrence, RootAttendanceChargeCoverageSessionPool))
}

func TestAttendanceCharge_ZeroPoolDebitsToDebtSickRestoresPresentAgain(t *testing.T) {
	fix := setupAttChargeFixture(t, "debt2", 28)
	athleteID := addAthleteToGroup(t, fix.Ctx, fix.GroupID, "+7950", "dbt1")

	upsertAttendanceMarks(t, fix.Ctx, fix.GroupID, fix.SessionID,
		[]string{formatAttendanceMarkComposite(athleteID, "present")})
	require.Equal(t, int32(-1), athleteSessionsRemaining(t, fix.Ctx, athleteID))
	require.Equal(t, 1, testCountAttendanceCharges(t, fix.Ctx, athleteID, fix.GroupID, fix.Occurrence, RootAttendanceChargeCoverageSessionDebt))

	upsertAttendanceMarks(t, fix.Ctx, fix.GroupID, fix.SessionID,
		[]string{formatAttendanceMarkComposite(athleteID, "sick")})
	require.Equal(t, int32(0), athleteSessionsRemaining(t, fix.Ctx, athleteID))

	upsertAttendanceMarks(t, fix.Ctx, fix.GroupID, fix.SessionID,
		[]string{formatAttendanceMarkComposite(athleteID, "present")})
	require.Equal(t, int32(-1), athleteSessionsRemaining(t, fix.Ctx, athleteID))
}

func TestAttendanceCharge_PaymentAfterDebtTimelineBalance(t *testing.T) {
	fix := setupAttChargeFixture(t, "dbtpay", 29)
	athleteID := addAthleteToGroup(t, fix.Ctx, fix.GroupID, "+7951", "dbtp")
	var ruleID int64
	err := testDatabase.QueryRowContext(fix.Ctx, `
		SELECT rule_id FROM root.training_sessions WHERE id = $1`, fix.SessionID).Scan(&ruleID)
	require.NoError(t, err)

	upsertAttendanceMarks(t, fix.Ctx, fix.GroupID, fix.SessionID,
		[]string{formatAttendanceMarkComposite(athleteID, "present")})

	occ2 := fix.Occurrence.AddDate(0, 0, 7)
	session2, err := testQueries.EnsureTrainingSessionV1(fix.Ctx, EnsureTrainingSessionV1Params{
		PGroupID: fix.GroupID, PRuleID: ruleID, POccurrenceDate: occ2, PStartTime: fix.SessionStart,
	})
	require.NoError(t, err)
	upsertAttendanceMarks(t, fix.Ctx, fix.GroupID, session2,
		[]string{formatAttendanceMarkComposite(athleteID, "present")})
	require.Equal(t, int32(-2), athleteSessionsRemaining(t, fix.Ctx, athleteID))

	_, err = testQueries.RecordPaymentV1(fix.Ctx, RecordPaymentV1Params{
		PAthleteID: athleteID, PKind: RootPaymentKindMonthly, PAmountCents: 350000,
		PPaidAt: fix.Occurrence, PMethod: RootPaymentMethodCash,
		PMonthsCount: sql.NullInt32{Int32: 1, Valid: true},
	})
	require.NoError(t, err)
	require.Equal(t, int32(10), athleteSessionsRemaining(t, fix.Ctx, athleteID))

	subs, err := testQueries.ListActiveAthleteSubscriptionsV1(fix.Ctx, athleteID)
	require.NoError(t, err)
	require.Len(t, subs, 1)
	require.Equal(t, int32(12), subs[0].SessionsTotal)
	require.Equal(t, int32(10), subs[0].SessionsRemaining)

	rows, err := testQueries.ListAthleteBillingTimelineV1(fix.Ctx, ListAthleteBillingTimelineV1Params{
		PAthleteID: athleteID,
		PLimit:     10,
	})
	require.NoError(t, err)
	var payRow *ListAthleteBillingTimelineV1Row
	for i := range rows {
		if rows[i].EntryType == "payment" {
			payRow = &rows[i]
			break
		}
	}
	require.NotNil(t, payRow)
	require.Equal(t, int32(10), payRow.SessionsBalanceAfter)
}

func TestAttendanceCharge_ApplyInvalidParamsRaise(t *testing.T) {
	fix := setupAttChargeFixture(t, "inv", 8)
	athleteID := addAthleteToGroup(t, fix.Ctx, fix.GroupID, "+7948", "inv1")

	_, err := testDatabase.ExecContext(fix.Ctx, `
		SELECT * FROM root.apply_attendance_charge_v1(
			0::bigint, $1::bigint, $2::date, $3::bigint,
			'present'::root.attendance_status, NULL::root.attendance_status)`,
		fix.GroupID, fix.Occurrence, fix.SessionID)
	require.Error(t, err)

	_, err = testDatabase.ExecContext(fix.Ctx, `
		SELECT * FROM root.apply_attendance_charge_v1(
			$1::bigint, $2::bigint, NULL::date, $3::bigint,
			'present'::root.attendance_status, NULL::root.attendance_status)`,
		athleteID, fix.GroupID, fix.SessionID)
	require.Error(t, err)
}

// TestAttendanceCharge_BatchManyAthletesStress — порядок в массиве не должен влиять на списание у «чистых» спортсменов.
func TestAttendanceCharge_BatchManyAthletesStress(t *testing.T) {
	fix := setupAttChargeFixture(t, "many", 9)
	const n = 8
	ids := make([]int64, n)
	for i := 0; i < n; i++ {
		ids[i] = addAthleteToGroup(t, fix.Ctx, fix.GroupID, fmt.Sprintf("+795%d", i), fmt.Sprintf("m%d", i))
		grantSessionsPurchase(t, fix.Ctx, ids[i], 2, fix.Occurrence, fix.UnitCents)
	}

	before := make(map[int64]int32, n)
	for _, id := range ids {
		before[id] = athleteSessionsRemaining(t, fix.Ctx, id)
	}

	marks := make([]string, n)
	for i, id := range ids {
		status := "present"
		if i%3 == 1 {
			status = "absent"
		} else if i%3 == 2 {
			status = "sick"
		}
		marks[i] = formatAttendanceMarkComposite(id, status)
	}
	upsertAttendanceMarks(t, fix.Ctx, fix.GroupID, fix.SessionID, marks)

	for i, id := range ids {
		want := before[id]
		if i%3 != 2 {
			want = before[id] - 1
		}
		require.Equal(t, want, athleteSessionsRemaining(t, fix.Ctx, id), "athlete index %d", i)
	}
}
