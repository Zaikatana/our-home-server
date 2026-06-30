package routers

import (
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"testing"
)

// A syntactically valid UUID so handlers pass uuid.Parse and reach the
// body/type validation that follows (without hitting the database).
const validUUID = "11111111-1111-1111-1111-111111111111"

func TestInitTransactionsRouter_RegistersRoutes(t *testing.T) {
	r := newRouter(InitTransactionsRouter)

	expected := []struct {
		method string
		path   string
	}{
		{http.MethodGet, "/api/transactions/all"},
		{http.MethodGet, "/api/transactions/:transactionId"},
		{http.MethodDelete, "/api/transactions/:transactionId"},
		{http.MethodPost, "/api/transactions/add"},
		{http.MethodPut, "/api/transactions/:transactionId"},
		{http.MethodPost, "/api/transactions/by-owners"},
		{http.MethodPost, "/api/transactions/by-categories"},
		{http.MethodGet, "/api/transactions/:transactionId/owners"},
		{http.MethodPut, "/api/transactions/:transactionId/owners"},
	}

	for _, e := range expected {
		if !hasRoute(r, e.method, e.path) {
			t.Errorf("expected route %s %s to be registered", e.method, e.path)
		}
	}
}

// TestTransactionValidation covers the error/validation paths that return
// before any database call is made.
func TestTransactionValidation(t *testing.T) {
	r := newRouter(InitTransactionsRouter)

	cases := []struct {
		name        string
		method      string
		path        string
		body        io.Reader
		wantStatus  int
		wantMessage string
	}{
		{
			name:        "getTransaction with invalid uuid",
			method:      http.MethodGet,
			path:        "/api/transactions/not-a-uuid",
			wantStatus:  http.StatusNotFound,
			wantMessage: "Transaction is invalid",
		},
		{
			name:        "deleteTransaction with invalid uuid",
			method:      http.MethodDelete,
			path:        "/api/transactions/not-a-uuid",
			wantStatus:  http.StatusNotFound,
			wantMessage: "Transaction is invalid",
		},
		{
			name:        "getTransactionOwners with invalid uuid",
			method:      http.MethodGet,
			path:        "/api/transactions/not-a-uuid/owners",
			wantStatus:  http.StatusNotFound,
			wantMessage: "Transaction is invalid",
		},
		{
			name:        "addTransaction with malformed body",
			method:      http.MethodPost,
			path:        "/api/transactions/add",
			body:        strings.NewReader("{"),
			wantStatus:  http.StatusBadRequest,
			wantMessage: "Invalid transaction body",
		},
		{
			name:        "addTransaction with invalid transactionType",
			method:      http.MethodPost,
			path:        "/api/transactions/add",
			body:        strings.NewReader(`{"transactionType":"FOO"}`),
			wantStatus:  http.StatusBadRequest,
			wantMessage: "transactionType must be DEBIT or CREDIT",
		},
		{
			name:        "updateTransaction with invalid uuid",
			method:      http.MethodPut,
			path:        "/api/transactions/not-a-uuid",
			body:        strings.NewReader(`{}`),
			wantStatus:  http.StatusNotFound,
			wantMessage: "Transaction is invalid",
		},
		{
			name:        "updateTransaction with malformed body",
			method:      http.MethodPut,
			path:        "/api/transactions/" + validUUID,
			body:        strings.NewReader("{"),
			wantStatus:  http.StatusBadRequest,
			wantMessage: "Invalid transaction body",
		},
		{
			name:        "updateTransaction with invalid transactionType",
			method:      http.MethodPut,
			path:        "/api/transactions/" + validUUID,
			body:        strings.NewReader(`{"transactionType":"FOO"}`),
			wantStatus:  http.StatusBadRequest,
			wantMessage: "transactionType must be DEBIT or CREDIT",
		},
		{
			name:        "getTransactionsByOwners with malformed body",
			method:      http.MethodPost,
			path:        "/api/transactions/by-owners",
			body:        strings.NewReader("{"),
			wantStatus:  http.StatusBadRequest,
			wantMessage: "Invalid owner ids",
		},
		{
			name:        "getTransactionsByCategories with malformed body",
			method:      http.MethodPost,
			path:        "/api/transactions/by-categories",
			body:        strings.NewReader("{"),
			wantStatus:  http.StatusBadRequest,
			wantMessage: "Invalid category ids",
		},
		{
			name:        "setTransactionOwners with invalid uuid",
			method:      http.MethodPut,
			path:        "/api/transactions/not-a-uuid/owners",
			body:        strings.NewReader(`{}`),
			wantStatus:  http.StatusNotFound,
			wantMessage: "Transaction is invalid",
		},
		{
			name:        "setTransactionOwners with malformed body",
			method:      http.MethodPut,
			path:        "/api/transactions/" + validUUID + "/owners",
			body:        strings.NewReader("{"),
			wantStatus:  http.StatusBadRequest,
			wantMessage: "Invalid owner ids",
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
