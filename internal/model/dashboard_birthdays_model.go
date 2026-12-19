package model

const (
	DashboardBirthdaysWindowDaysDefault  = 4
	DashboardBirthdaysWindowDaysMin      = 1
	DashboardBirthdaysWindowDaysMax      = 14
	DashboardBirthdaysAnchorMaxDaysAhead = 366
)

type GetDashboardBirthdaysV1Query struct {
	WindowDays *int     `form:"window_days"`
	AnchorDate DateOnly `form:"anchor_date"`
}

type GetDashboardBirthdaysV1Params struct {
	AnchorDate DateOnly
	WindowDays int
}

type DashboardBirthdayItemV1 struct {
	PersonKind     string   `json:"person_kind"`
	ID             int64    `json:"id"`
	LastName       string   `json:"last_name"`
	FirstName      string   `json:"first_name"`
	Patronymic     *string  `json:"patronymic,omitempty"`
	BirthDate      DateOnly `json:"birth_date"`
	OccurrenceDate DateOnly `json:"occurrence_date"`
	DayOffset      int      `json:"day_offset"`
	RelativeLabel  *string  `json:"relative_label"` // null when UI shows дд.мм
	TurningAge     int      `json:"turning_age"`
}

type GetDashboardBirthdaysV1Response struct {
	AnchorDate DateOnly                  `json:"anchor_date"`
	WindowDays int                       `json:"window_days"`
	FromDate   DateOnly                  `json:"from_date"`
	ToDate     DateOnly                  `json:"to_date"`
	Items      []DashboardBirthdayItemV1 `json:"items"`
}
