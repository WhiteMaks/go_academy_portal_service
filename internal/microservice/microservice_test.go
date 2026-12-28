package microservice

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/WhiteMaks/go_academy_portal_service/util"
)

func TestNewMicroserviceRegistersAuthRoutes(t *testing.T) {
	ms := NewMicroservice(util.Microservice{
		Port:          8080,
		TokenKey:      "test-token-key",
		TokenLifeTime: time.Minute,
	}, nil)

	registeredRoutes := make(map[string]bool)
	for _, route := range ms.Router.Routes() {
		registeredRoutes[route.Method+" "+route.Path] = true
	}

	expected := []string{
		"GET /api/microservice/v1",
		"POST /api/user/token/v1",
		"POST /api/user/admin/v1",
		"GET /api/user/v1",
		"POST /api/user/v1",
		"POST /api/athlete/v1",
		"GET /api/athletes/v1",
		"GET /api/athletes/v1/:id",
		"PUT /api/athletes/v1/:id",
		"GET /api/athletes/v1/:id/billing-profile",
		"PATCH /api/athletes/v1/:id/billing-profile",
		"GET /api/athletes/v1/:id/family-context",
		"GET /api/athletes/v1/:id/linked-athletes/candidates/v1",
		"GET /api/athletes/v1/:id/linked-athletes",
		"POST /api/athletes/v1/:id/linked-athletes",
		"DELETE /api/athletes/v1/:id/linked-athletes/:linkedId",
		"GET /api/athletes/v1/:id/billing",
		"POST /api/athletes/v1/:id/billing/cancel-latest-payment",
		"POST /api/specialization/v1",
		"GET /api/specializations/v1",
		"GET /api/specializations/v1/:id",
		"PUT /api/specializations/v1/:id",
		"POST /api/coach/v1",
		"GET /api/coaches/v1",
		"GET /api/coaches/v1/:id",
		"PUT /api/coaches/v1/:id",
		"POST /api/branch/v1",
		"GET /api/branches/v1",
		"GET /api/branches/v1/:id/halls/v1",
		"GET /api/branches/v1/:id",
		"PUT /api/branches/v1/:id",
		"POST /api/hall/v1",
		"GET /api/halls/v1/:id",
		"PUT /api/halls/v1/:id",
		"POST /api/group/v1",
		"GET /api/groups/v1",
		"GET /api/groups/v1/:id",
		"PUT /api/groups/v1/:id",
		"GET /api/groups/v1/:id/members/v1",
		"GET /api/groups/v1/:id/members/candidates/v1",
		"POST /api/groups/v1/:id/members/v1",
		"DELETE /api/groups/v1/:id/members/v1/:athlete_id",
		"GET /api/groups/v1/:id/attendance/v1",
		"PUT /api/groups/v1/:id/attendance/v1",
		"GET /api/groups/v1/:id/pricing",
		"PUT /api/groups/v1/:id/pricing",
		"GET /api/payments/v1/overview",
		"POST /api/payments/v1/records",
		"GET /api/attendance/v1/sessions-summary",
		"POST /api/groups/v1/:id/schedule-rules/v1",
		"GET /api/groups/v1/:id/schedule-rules/v1",
		"PUT /api/groups/v1/:id/schedule-rules/v1/:rule_id",
		"DELETE /api/groups/v1/:id/schedule-rules/v1/:rule_id",
		"GET /api/schedule/v1/events",
		"GET /api/schedule/v1/filter-options",
		"GET /api/dashboard/v1/birthdays",
	}
	for _, route := range expected {
		if !registeredRoutes[route] {
			t.Errorf("expected route %q to be registered", route)
		}
	}
}

func TestCORSPreflightReflectsConfiguredOrigin(t *testing.T) {
	ms := NewMicroservice(util.Microservice{
		Port:             8080,
		TokenKey:         "test-token-key",
		TokenLifeTime:    time.Minute,
		CorsAllowOrigins: "http://136.234.85.154",
	}, nil)

	recorder := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodOptions, "/api/microservice/v1", nil)
	request.Header.Set("Origin", "http://136.234.85.154")
	request.Header.Set("Access-Control-Request-Method", "GET")

	ms.Router.ServeHTTP(recorder, request)

	if got := recorder.Header().Get("Access-Control-Allow-Origin"); got != "http://136.234.85.154" {
		t.Fatalf("Access-Control-Allow-Origin = %q, want %q", got, "http://136.234.85.154")
	}
}
