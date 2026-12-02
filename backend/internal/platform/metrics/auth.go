package metrics

import (
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
)

var (
	// AuthOTPRequestsTotal tracks OTP request outcomes.
	AuthOTPRequestsTotal = promauto.NewCounterVec(
		prometheus.CounterOpts{
			Name: "auth_otp_requests_total",
			Help: "Total number of OTP request outcomes",
		},
		[]string{"result"}, // sent, rate_limited, blocked, internal_error, invalid_email, turnstile_failed
	)

	// AuthOTPVerifyAttemptsTotal tracks OTP verification outcomes.
	AuthOTPVerifyAttemptsTotal = promauto.NewCounterVec(
		prometheus.CounterOpts{
			Name: "auth_otp_verify_attempts_total",
			Help: "Total number of OTP verification attempts",
		},
		[]string{"result"}, // success, invalid_code, expired, max_attempts, already_used, internal_error
	)

	// AuthOnboardingTotal tracks onboarding outcomes.
	AuthOnboardingTotal = promauto.NewCounterVec(
		prometheus.CounterOpts{
			Name: "auth_onboarding_total",
			Help: "Total number of onboarding attempts",
		},
		[]string{"result"}, // success, invalid_session, rate_limited, internal_error
	)
)

// RecordAuthOTPRequest records an OTP request outcome.
func RecordAuthOTPRequest(result string) {
	AuthOTPRequestsTotal.WithLabelValues(result).Inc()
}

// RecordAuthOTPVerifyAttempt records an OTP verification attempt.
func RecordAuthOTPVerifyAttempt(result string) {
	AuthOTPVerifyAttemptsTotal.WithLabelValues(result).Inc()
}

// RecordAuthOnboarding records an onboarding attempt.
func RecordAuthOnboarding(result string) {
	AuthOnboardingTotal.WithLabelValues(result).Inc()
}
