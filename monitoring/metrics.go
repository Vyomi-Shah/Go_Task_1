package monitoring

import (
	"log"
	"net/http"
	"sort"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
)

type EndpointStats struct {
	Requests     uint64        `json:"requests"`
	Errors       uint64        `json:"errors"`
	TotalLatency time.Duration `json:"total_latency_ns"`
	Average      time.Duration `json:"average_latency_ns"`
}

type Metrics struct {
	mu        sync.RWMutex
	endpoints map[string]*EndpointStats
	startedAt time.Time
}

func NewMetrics() *Metrics {
	return &Metrics{endpoints: make(map[string]*EndpointStats), startedAt: time.Now()}
}

func (m *Metrics) Record(method, path string, status int, latency time.Duration) {
	key := method + " " + path
	m.mu.Lock()
	defer m.mu.Unlock()

	stats := m.endpoints[key]
	if stats == nil {
		stats = &EndpointStats{}
		m.endpoints[key] = stats
	}
	stats.Requests++
	if status >= http.StatusBadRequest {
		stats.Errors++
	}
	stats.TotalLatency += latency
	stats.Average = time.Duration(int64(stats.TotalLatency) / int64(stats.Requests))
}

func (m *Metrics) Snapshot() map[string]EndpointStats {
	m.mu.RLock()
	defer m.mu.RUnlock()

	result := make(map[string]EndpointStats, len(m.endpoints))
	for endpoint, stats := range m.endpoints {
		result[endpoint] = *stats
	}
	return result
}

func (m *Metrics) Summary() []string {
	snapshot := m.Snapshot()
	keys := make([]string, 0, len(snapshot))
	for key := range snapshot {
		keys = append(keys, key)
	}
	sort.Strings(keys)

	lines := make([]string, 0, len(keys))
	for _, key := range keys {
		stats := snapshot[key]
		lines = append(lines, key+" requests="+uintString(stats.Requests)+" errors="+uintString(stats.Errors)+" avg_latency="+stats.Average.String())
	}
	return lines
}

func uintString(value uint64) string {
	if value == 0 {
		return "0"
	}
	var digits [20]byte
	i := len(digits)
	for value > 0 {
		i--
		digits[i] = byte('0' + value%10)
		value /= 10
	}
	return string(digits[i:])
}

func (m *Metrics) Middleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		c.Next()
		latency := time.Since(start)
		path := c.FullPath()
		if path == "" {
			path = c.Request.URL.Path
		}
		status := c.Writer.Status()
		m.Record(c.Request.Method, path, status, latency)
		log.Printf("method=%s path=%s status=%d latency=%s", c.Request.Method, path, status, latency)
	}
}

func RegisterRoutes(router *gin.Engine, metrics *Metrics) {
	router.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"success": true,
			"message": "Service is healthy",
			"data": gin.H{
				"status": "ok",
				"uptime": time.Since(metrics.startedAt).String(),
			},
		})
	})

	router.GET("/metrics", func(c *gin.Context) {
		for _, line := range metrics.Summary() {
			log.Printf("usage_summary %s", line)
		}
		c.JSON(http.StatusOK, gin.H{
			"success": true,
			"message": "Usage metrics",
			"data":    metrics.Snapshot(),
		})
	})
}
