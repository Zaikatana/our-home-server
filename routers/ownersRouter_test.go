package routers

import (
	"net/http"
	"testing"
)

func TestInitOwnersRouter_RegistersRoutes(t *testing.T) {
	r := newRouter(InitOwnersRouter)

	if !hasRoute(r, http.MethodGet, "/api/owners/all") {
		t.Errorf("expected route GET /api/owners/all to be registered")
	}
}
