package model

// Лимиты полей спортсмена — см. .docs/field-limits.md, migration 4, react api/constants/athleteFieldLimits.ts.
// Используются в athlete_validators.go и athlete_service (не дублировать magic numbers в binding/sql).
const (
	AthleteNameMaxLen  = 100
	AthleteNoteMaxLen  = 2000
	AthletePhoneMaxLen = 16 // E.164: '+' и до 15 цифр

	AthleteIdentitySeriesMaxLen         = 20
	AthleteIdentityNumberMaxLen         = 20
	AthleteIdentityIssuedByMaxLen       = 500
	AthleteIdentityUnitCodeMaxLen       = 7
	AthleteIdentityPassportSeriesLen    = 4
	AthleteIdentityPassportNumberLen    = 6
	AthleteIdentityCertificateNumberLen = 6

	AthleteIdentityKindPassport         = "passport"
	AthleteIdentityKindBirthCertificate = "birth_certificate"

	AthletesListDefaultLimit = ListQueryDefaultLimit
	AthletesListMaxLimit     = ListQueryMaxLimit
	AthletesSearchQMaxLen    = 200
)

// AthletePhone builds an optional phone field for athlete create/update JSON.
func AthletePhone(value string) *string {
	if value == "" {
		return nil
	}
	v := value
	return &v
}
