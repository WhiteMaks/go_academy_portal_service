package route

const (
	ApiUserV1      = "/api/user/v1"
	ApiUserAdminV1 = "/api/user/admin/v1"
	ApiUserTokenV1 = "/api/user/token/v1"

	ApiAthleteV1                     = "/api/athlete/v1"
	ApiAthletesV1                    = "/api/athletes/v1"
	ApiAthleteByIDV1                 = "/api/athletes/v1/:id"
	ApiAthleteBillingProfileV1       = "/api/athletes/v1/:id/billing-profile"
	ApiAthleteFamilyContextV1        = "/api/athletes/v1/:id/family-context"
	ApiAthleteBillingV1              = "/api/athletes/v1/:id/billing"
	ApiAthleteCancelLatestPaymentV1  = "/api/athletes/v1/:id/billing/cancel-latest-payment"
	ApiAthleteLinkedAthletesV1       = "/api/athletes/v1/:id/linked-athletes"
	ApiAthleteLinkedPeerCandidatesV1 = "/api/athletes/v1/:id/linked-athletes/candidates/v1"
	ApiAthleteLinkedAthleteByPeerV1  = "/api/athletes/v1/:id/linked-athletes/:linkedId"

	ApiCoachV1     = "/api/coach/v1"
	ApiCoachesV1   = "/api/coaches/v1"
	ApiCoachByIDV1 = "/api/coaches/v1/:id"

	ApiSpecializationV1     = "/api/specialization/v1"
	ApiSpecializationsV1    = "/api/specializations/v1"
	ApiSpecializationByIDV1 = "/api/specializations/v1/:id"

	ApiBranchV1      = "/api/branch/v1"
	ApiBranchesV1    = "/api/branches/v1"
	ApiBranchByIDV1  = "/api/branches/v1/:id"
	ApiHallV1        = "/api/hall/v1"
	ApiBranchHallsV1 = "/api/branches/v1/:id/halls/v1"
	ApiHallByIDV1    = "/api/halls/v1/:id"

	ApiGroupV1                 = "/api/group/v1"
	ApiGroupsV1                = "/api/groups/v1"
	ApiGroupByIDV1             = "/api/groups/v1/:id"
	ApiGroupMembersV1          = "/api/groups/v1/:id/members/v1"
	ApiGroupMemberCandidatesV1 = "/api/groups/v1/:id/members/candidates/v1"
	ApiGroupMemberByAthleteV1  = "/api/groups/v1/:id/members/v1/:athlete_id"
	ApiGroupScheduleRulesV1    = "/api/groups/v1/:id/schedule-rules/v1"
	ApiGroupScheduleRuleByIDV1 = "/api/groups/v1/:id/schedule-rules/v1/:rule_id"
	ApiGroupAttendanceV1       = "/api/groups/v1/:id/attendance/v1"
	ApiGroupSessionsV1         = "/api/groups/v1/:id/sessions/v1"
	ApiGroupSessionsCancelV1   = "/api/groups/v1/:id/sessions/v1/cancel"
	ApiGroupSessionsRestoreV1  = "/api/groups/v1/:id/sessions/v1/restore"
	ApiGroupPricingV1          = "/api/groups/v1/:id/pricing"

	ApiPaymentsOverviewV1 = "/api/payments/v1/overview"
	ApiPaymentRecordsV1   = "/api/payments/v1/records"

	ApiAttendanceSessionsSummaryV1 = "/api/attendance/v1/sessions-summary"

	ApiScheduleEventsV1        = "/api/schedule/v1/events"
	ApiScheduleFilterOptionsV1 = "/api/schedule/v1/filter-options"

	ApiDashboardBirthdaysV1 = "/api/dashboard/v1/birthdays"

	ApiMicroserviceV1 = "/api/microservice/v1"
)
