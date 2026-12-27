package routers

import (
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"testing"
)

func TestInitConfigRouter_RegistersRoutes(t *testing.T) {
	r := newRouter(InitConfigRouter)

	expected := []struct {
		method string
		path   string
	}{
		{http.MethodGet, "/api/config/latest"},
		{http.MethodPost, "/api/config/add"},
	}

	for _, e := range expected {
		if !hasRoute(r, e.method, e.path) {
			t.Errorf("expected route %s %s to be registered", e.method, e.path)
		}
	}
}

// TestConfigValidation covers the error/validation paths that return
// before any database call is made.
func TestConfigValidation(t *testing.T) {
	r := newRouter(InitConfigRouter)

	cases := []struct {
		name        string
		method      string
		path        string
		body        io.Reader
		wantStatus  int
		wantMessage string
	}{
		{
			name:        "addConfig with malformed body",
			method:      http.MethodPost,
			path:        "/api/config/add",
			body:        strings.NewReader("{"),
			wantStatus:  http.StatusBadRequest,
			wantMessage: "Invalid config body",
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
