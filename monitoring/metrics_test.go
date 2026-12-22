package monitoring

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
)

func TestHealthAndMetricsHTTPHandlers(t *testing.T) {
	gin.SetMode(gin.TestMode)
	metrics := NewMetrics()
	router := gin.New()
	router.Use(metrics.Middleware())
	RegisterRoutes(router, metrics)

	tests := []struct {
		name string
		path string
	}{
		{name: "health endpoint", path: "/health"},
		{name: "metrics endpoint", path: "/metrics"},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			request := httptest.NewRequest(http.MethodGet, test.path, nil)
			response := httptest.NewRecorder()
			router.ServeHTTP(response, request)
			if response.Code != http.StatusOK {
				t.Fatalf("expected status 200, got %d", response.Code)
			}
		})
	}
}

func TestMetricsRecordCountsAndLatency(t *testing.T) {
	metrics := NewMetrics()
	metrics.Record(http.MethodGet, "/tasks", http.StatusOK, 10)
	metrics.Record(http.MethodGet, "/tasks", http.StatusInternalServerError, 30)

	stats := metrics.Snapshot()["GET /tasks"]
	if stats.Requests != 2 || stats.Errors != 1 || stats.Average != 20 {
		t.Fatalf("unexpected endpoint stats: %+v", stats)
	}
}
