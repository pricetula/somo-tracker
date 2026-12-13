// Package metrics provides Prometheus metrics for database operations.
package metrics

import (
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
)

var (
	// DBQueryDurationSeconds tracks database query duration by query type.
	DBQueryDurationSeconds = promauto.NewHistogramVec(
		prometheus.HistogramOpts{
			Name:    "db_query_duration_seconds",
			Help:    "Duration of database queries in seconds",
			Buckets: []float64{0.005, 0.01, 0.025, 0.05, 0.1, 0.25, 0.5, 1.0, 2.5, 5.0},
		},
		[]string{"query_type"}, // select, insert, update, delete, migration
	)

	// DBQueryErrorsTotal tracks database query errors by query type.
	DBQueryErrorsTotal = promauto.NewCounterVec(
		prometheus.CounterOpts{
			Name: "db_query_errors_total",
			Help: "Total number of database query errors",
		},
		[]string{"query_type"}, // select, insert, update, delete, migration
	)

	// RedisOperationDurationSeconds tracks Redis operation duration by operation.
	RedisOperationDurationSeconds = promauto.NewHistogramVec(
		prometheus.HistogramOpts{
			Name:    "redis_operation_duration_seconds",
			Help:    "Duration of Redis operations in seconds",
			Buckets: []float64{0.001, 0.005, 0.01, 0.025, 0.05, 0.1, 0.25, 0.5, 1.0},
		},
		[]string{"operation"}, // get, set, del, ping, script
	)

	// RedisOperationErrorsTotal tracks Redis operation errors by operation.
	RedisOperationErrorsTotal = promauto.NewCounterVec(
		prometheus.CounterOpts{
			Name: "redis_operation_errors_total",
			Help: "Total number of Redis operation errors",
		},
		[]string{"operation", "error"}, // operation: get, set, del, ping, script; error: timeout, connection, script
	)

	// ActiveSessions tracks the current number of active sessions.
	ActiveSessions = promauto.NewGaugeVec(
		prometheus.GaugeOpts{
			Name: "active_sessions",
			Help: "Number of active sessions",
		},
		[]string{"session_type"}, // temporary, full
	)
)

// RecordDBQueryDuration records the duration of a database query.
func RecordDBQueryDuration(queryType string, durationSeconds float64) {
	DBQueryDurationSeconds.WithLabelValues(queryType).Observe(durationSeconds)
}

// RecordDBQueryError records a database query error.
func RecordDBQueryError(queryType string) {
	DBQueryErrorsTotal.WithLabelValues(queryType).Inc()
}

// RecordRedisOperationDuration records the duration of a Redis operation.
func RecordRedisOperationDuration(operation string, durationSeconds float64) {
	RedisOperationDurationSeconds.WithLabelValues(operation).Observe(durationSeconds)
}

// RecordRedisOperationError records a Redis operation error.
func RecordRedisOperationError(operation, errType string) {
	RedisOperationErrorsTotal.WithLabelValues(operation, errType).Inc()
}

// SetActiveSessions sets the active sessions gauge.
func SetActiveSessions(sessionType string, count float64) {
	ActiveSessions.WithLabelValues(sessionType).Set(count)
}
