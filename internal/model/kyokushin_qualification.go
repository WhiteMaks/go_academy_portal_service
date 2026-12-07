package model

import "strings"

// Kyokushin qualification rank codes (kyu / dan) — must match
// athletes_kyokushin_qualification_code_check and coaches_kyokushin_qualification_code_check.
var KyokushinQualificationCodes = []string{
	"kyu_white",
	"kyu_10", "kyu_9", "kyu_8", "kyu_7", "kyu_6", "kyu_5", "kyu_4", "kyu_3", "kyu_2", "kyu_1",
	"dan_1", "dan_2", "dan_3", "dan_4", "dan_5", "dan_6", "dan_7", "dan_8", "dan_9", "dan_10",
}

var kyokushinQualificationCodeSet map[string]struct{}

func init() {
	kyokushinQualificationCodeSet = make(map[string]struct{}, len(KyokushinQualificationCodes))
	for _, code := range KyokushinQualificationCodes {
		kyokushinQualificationCodeSet[code] = struct{}{}
	}
}

// IsValidKyokushinQualificationCode reports whether code is a known rank (non-empty, exact match).
func IsValidKyokushinQualificationCode(code string) bool {
	_, ok := kyokushinQualificationCodeSet[code]
	return ok
}

// IsKyokushinQualificationCodeEmptyOrValid is true for clear values (nil, blank) or whitelist codes.
func IsKyokushinQualificationCodeEmptyOrValid(code *string) bool {
	if code == nil {
		return true
	}
	trimmed := strings.TrimSpace(*code)
	if trimmed == "" {
		return true
	}
	return IsValidKyokushinQualificationCode(trimmed)
}
