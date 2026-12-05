package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/prometheus/client_golang/prometheus/testutil"

	"github.com/a1i6ek/authentication/internal/metrics"
)

// A request is counted under its route's pattern, so ids in addresses add
// no series, and one no route matched is counted as such.
func TestObserveCountsByRoutePattern(t *testing.T) {
	r := gin.New()
	r.Use(Observe("observed"))
	r.GET("/users/:id", func(c *gin.Context) { c.Status(http.StatusNoContent) })

	for _, path := range []string{"/users/1", "/users/2", "/nowhere"} {
		r.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest(http.MethodGet, path, nil))
	}

	tests := []struct {
		route, status string
		want          float64
	}{
		{"/users/:id", "204", 2},
		{"unmatched", "404", 1},
	}
	for _, tt := range tests {
		counted := metrics.HTTPRequests.WithLabelValues("observed", http.MethodGet, tt.route, tt.status)
		if got := testutil.ToFloat64(counted); got != tt.want {
			t.Errorf("%s answered %s: counted %v, want %v", tt.route, tt.status, got, tt.want)
		}
	}
}
