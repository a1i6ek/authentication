package app

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/a1i6ek/authentication/internal/brand"
	"github.com/a1i6ek/authentication/internal/metrics"
)

// The metrics listener serves /metrics alone, and none is made without an
// address.
func TestTheMetricsListenerServesOnlyMetrics(t *testing.T) {
	if newMetricsServer("") != nil {
		t.Fatal("a metrics listener was made with no address")
	}
	metrics.SetVersion("1.2.3")
	server := newMetricsServer("127.0.0.1:0")

	tests := []struct {
		path   string
		status int
		holds  []string
	}{
		{"/metrics", http.StatusOK, []string{"go_goroutines", brand.Slug + `_build_info{version="1.2.3"} 1`}},
		{"/", http.StatusNotFound, nil},
		{"/api/v1/admin/users", http.StatusNotFound, nil},
	}
	for _, tt := range tests {
		w := httptest.NewRecorder()
		server.Handler.ServeHTTP(w, httptest.NewRequest(http.MethodGet, tt.path, nil))
		body, _ := io.ReadAll(w.Body)
		if w.Code != tt.status {
			t.Errorf("GET %s = %d, want %d", tt.path, w.Code, tt.status)
		}
		for _, want := range tt.holds {
			if !strings.Contains(string(body), want) {
				t.Errorf("GET %s does not hold %q", tt.path, want)
			}
		}
	}
}
