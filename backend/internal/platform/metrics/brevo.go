package metrics

import (
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
)

var (
	// BrevoSendTotal tracks Brevo email send attempts.
	BrevoSendTotal = promauto.NewCounterVec(
		prometheus.CounterOpts{
			Name: "brevo_send_total",
			Help: "Total number of Brevo email send attempts",
		},
		[]string{"result"}, // sent, failed
	)

	// BrevoSendDurationSeconds tracks Brevo API call latency.
	BrevoSendDurationSeconds = promauto.NewHistogramVec(
		prometheus.HistogramOpts{
			Name:    "brevo_send_duration_seconds",
			Help:    "Duration of Brevo API calls in seconds",
			Buckets: []float64{0.05, 0.1, 0.25, 0.5, 1.0, 2.5, 5.0, 10.0},
		},
		[]string{"result"},
	)
)

// RecordBrevoSend records a Brevo email send attempt.
func RecordBrevoSend(result string) {
	BrevoSendTotal.WithLabelValues(result).Inc()
}

// RecordBrevoSendDuration records Brevo API call duration.
func RecordBrevoSendDuration(result string, durationSeconds float64) {
	BrevoSendDurationSeconds.WithLabelValues(result).Observe(durationSeconds)
}
