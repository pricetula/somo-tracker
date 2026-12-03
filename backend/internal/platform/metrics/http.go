// Package metrics provides Prometheus metrics for the Somotracker backend.
package metrics

import (
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
)

var (
	// HTTPRequestsTotal tracks total HTTP requests by method, path, status, and error code.
	HTTPRequestsTotal = promauto.NewCounterVec(
		prometheus.CounterOpts{
			Name: "http_requests_total",
			Help: "Total number of HTTP requests",
		},
		[]string{"method", "path", "status", "code"},
	)

	// HTTPRequestDurationSeconds tracks HTTP request latency.
	HTTPRequestDurationSeconds = promauto.NewHistogramVec(
		prometheus.HistogramOpts{
			Name:    "http_request_duration_seconds",
			Help:    "Duration of HTTP requests in seconds",
			Buckets: []float64{0.005, 0.01, 0.025, 0.05, 0.1, 0.25, 0.5, 1.0, 2.5, 5.0},
		},
		[]string{"method", "path", "status"},
	)

	// HTTPErrorsTotal tracks all non-2xx HTTP responses.
	HTTPErrorsTotal = promauto.NewCounterVec(
		prometheus.CounterOpts{
			Name: "http_errors_total",
			Help: "Total number of non-2xx HTTP responses",
		},
		[]string{"method", "path", "status", "code"},
	)
)

// RecordHTTPRequest records an HTTP request.
func RecordHTTPRequest(method, path, status, code string) {
	HTTPRequestsTotal.WithLabelValues(method, path, status, code).Inc()
}

// RecordHTTPError records an HTTP error response.
func RecordHTTPError(method, path, status, code string) {
	HTTPErrorsTotal.WithLabelValues(method, path, status, code).Inc()
}

// RecordHTTPRequestDuration records HTTP request duration.
func RecordHTTPRequestDuration(method, path, status string, durationSeconds float64) {
	HTTPRequestDurationSeconds.WithLabelValues(method, path, status).Observe(durationSeconds)
}
