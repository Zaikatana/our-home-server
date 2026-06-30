package routers

import (
	"net/http"
	"testing"
)

func TestInitTransactionCategoriesRouter_RegistersRoutes(t *testing.T) {
	r := newRouter(InitTransactionCategoriesRouter)

	if !hasRoute(r, http.MethodGet, "/api/transaction-categories/all") {
		t.Errorf("expected route GET /api/transaction-categories/all to be registered")
	}
}
