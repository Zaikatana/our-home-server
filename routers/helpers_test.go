package routers

import (
	"io"
	"net/http"
	"net/http/httptest"

	"github.com/gin-gonic/gin"
)

func init() {
	// Keep test output clean and avoid Gin's debug warnings.
	gin.SetMode(gin.TestMode)
}

// newRouter builds a bare Gin engine (no default middleware) and applies the
// given router-init function, e.g. InitTransactionsRouter.
func newRouter(initFn func(*gin.Engine)) *gin.Engine {
	r := gin.New()
	initFn(r)
	return r
}

// performRequest serves a single request against the router and returns the
// recorded response.
func performRequest(r http.Handler, method, path string, body io.Reader) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, path, body)
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	return w
}

// hasRoute reports whether the engine has a route registered for the given
// method and path.
func hasRoute(r *gin.Engine, method, path string) bool {
	for _, route := range r.Routes() {
		if route.Method == method && route.Path == path {
			return true
		}
	}
	return false
}
