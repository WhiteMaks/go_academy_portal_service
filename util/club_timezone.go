package util

import "time"

const ClubTimezone = "Europe/Moscow"

func ClubLocation() *time.Location {
	loc, err := time.LoadLocation(ClubTimezone)
	if err != nil {
		return time.UTC
	}
	return loc
}
