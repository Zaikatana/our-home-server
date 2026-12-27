package routers

import (
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"testing"
)

func TestInitGoalsRouter_RegistersRoutes(t *testing.T) {
	r := newRouter(InitGoalsRouter)

	expected := []struct {
		method string
		path   string
	}{
		{http.MethodGet, "/api/goals/all"},
		{http.MethodGet, "/api/goals/:goalId"},
		{http.MethodDelete, "/api/goals/:goalId"},
		{http.MethodPost, "/api/goals/add"},
		{http.MethodPut, "/api/goals/:goalId"},
	}

	for _, e := range expected {
		if !hasRoute(r, e.method, e.path) {
			t.Errorf("expected route %s %s to be registered", e.method, e.path)
		}
	}
}

// TestGoalValidation covers the error/validation paths that return
// before any database call is made.
func TestGoalValidation(t *testing.T) {
	r := newRouter(InitGoalsRouter)

	cases := []struct {
		name        string
		method      string
		path        string
		body        io.Reader
		wantStatus  int
		wantMessage string
	}{
		{
			name:        "getGoal with invalid uuid",
			method:      http.MethodGet,
			path:        "/api/goals/not-a-uuid",
			wantStatus:  http.StatusNotFound,
			wantMessage: "Goal is invalid",
		},
		{
			name:        "deleteGoal with invalid uuid",
			method:      http.MethodDelete,
			path:        "/api/goals/not-a-uuid",
			wantStatus:  http.StatusNotFound,
			wantMessage: "Goal is invalid",
		},
		{
			name:        "addGoal with malformed body",
			method:      http.MethodPost,
			path:        "/api/goals/add",
			body:        strings.NewReader("{"),
			wantStatus:  http.StatusBadRequest,
			wantMessage: "Invalid goal body",
		},
		{
			name:        "updateGoal with invalid uuid",
			method:      http.MethodPut,
			path:        "/api/goals/not-a-uuid",
			body:        strings.NewReader(`{}`),
			wantStatus:  http.StatusNotFound,
			wantMessage: "Goal is invalid",
		},
		{
			name:        "updateGoal with malformed body",
			method:      http.MethodPut,
			path:        "/api/goals/" + validUUID,
			body:        strings.NewReader("{"),
			wantStatus:  http.StatusBadRequest,
			wantMessage: "Invalid goal body",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			w := performRequest(r, tc.method, tc.path, tc.body)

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
