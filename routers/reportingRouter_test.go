package routers

import (
	"encoding/json"
	"net/http"
	"testing"
)

func TestInitReportingRouter_RegistersRoutes(t *testing.T) {
	r := newRouter(InitReportingRouter)

	if !hasRoute(r, http.MethodGet, "/api/reporting") {
		t.Errorf("expected route %s %s to be registered", http.MethodGet, "/api/reporting")
	}
}

// TestReportValidation covers the error/validation paths that return before any
// database call is made.
func TestReportValidation(t *testing.T) {
	r := newRouter(InitReportingRouter)

	cases := []struct {
		name        string
		path        string
		wantStatus  int
		wantMessage string
	}{
		{
			name:        "missing both dates",
			path:        "/api/reporting",
			wantStatus:  http.StatusBadRequest,
			wantMessage: "startDate and endDate are required",
		},
		{
			name:        "missing endDate",
			path:        "/api/reporting?startDate=2026-01-01",
			wantStatus:  http.StatusBadRequest,
			wantMessage: "startDate and endDate are required",
		},
		{
			name:        "malformed startDate",
			path:        "/api/reporting?startDate=not-a-date&endDate=2026-01-31",
			wantStatus:  http.StatusBadRequest,
			wantMessage: "Invalid date format",
		},
		{
			name:        "malformed endDate",
			path:        "/api/reporting?startDate=2026-01-01&endDate=01-31-2026",
			wantStatus:  http.StatusBadRequest,
			wantMessage: "Invalid date format",
		},
		{
			name:        "startDate after endDate",
			path:        "/api/reporting?startDate=2026-02-01&endDate=2026-01-01",
			wantStatus:  http.StatusBadRequest,
			wantMessage: "startDate must be before endDate",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			w := performRequest(r, http.MethodGet, tc.path, nil)

			if w.Code != tc.wantStatus {
				t.Errorf("status: got %d, want %d", w.Code, tc.wantStatus)
			}

			var resp struct {
				Message string `json:"message"`
			}
			if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
				t.Fatalf("failed to decode response body %q: %v", w.Body.String(), err)
			}
			if resp.Message != tc.wantMessage {
				t.Errorf("message: got %q, want %q", resp.Message, tc.wantMessage)
			}
		})
	}
}
