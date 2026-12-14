// Package backup provides backup status tracking for the Somotracker
// backend, following ADR-0021 (Backup & Disaster Recovery).
package backup

import (
	"time"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
)

var (
	// BackupRunsTotal tracks the total number of backup runs.
	BackupRunsTotal = promauto.NewCounterVec(
		prometheus.CounterOpts{
			Name: "backup_runs_total",
			Help: "Total number of backup runs",
		},
		[]string{"type", "status"}, // type: base, wal_archive, logical_dump; status: started, completed, failed
	)

	// BackupDurationSeconds tracks the duration of backup runs.
	BackupDurationSeconds = promauto.NewHistogramVec(
		prometheus.HistogramOpts{
			Name:    "backup_duration_seconds",
			Help:    "Duration of backup runs in seconds",
			Buckets: []float64{1, 5, 10, 30, 60, 300, 600, 1800, 3600},
		},
		[]string{"type"}, // type: base, wal_archive, logical_dump
	)

	// BackupSizeBytes tracks the size of backup artifacts.
	BackupSizeBytes = promauto.NewGaugeVec(
		prometheus.GaugeOpts{
			Name: "backup_size_bytes",
			Help: "Size of backup artifacts in bytes",
		},
		[]string{"type"}, // type: base, wal_archive, logical_dump
	)

	// BackupLastSuccessUnixSeconds tracks the Unix timestamp of the last successful backup.
	BackupLastSuccessUnixSeconds = promauto.NewGaugeVec(
		prometheus.GaugeOpts{
			Name: "backup_last_success_unix_seconds",
			Help: "Unix timestamp of the last successful backup",
		},
		[]string{"type"}, // type: base, wal_archive, logical_dump
	)
)

// RecordBackupRun records a backup run metric.
func RecordBackupRun(backupType string, status string) {
	BackupRunsTotal.WithLabelValues(backupType, status).Inc()
}

// RecordBackupDuration records the duration of a backup run.
func RecordBackupDuration(backupType string, durationSeconds float64) {
	BackupDurationSeconds.WithLabelValues(backupType).Observe(durationSeconds)
}

// RecordBackupSize records the size of a backup artifact.
func RecordBackupSize(backupType string, sizeBytes int64) {
	BackupSizeBytes.WithLabelValues(backupType).Set(float64(sizeBytes))
}

// RecordBackupLastSuccess records the timestamp of the last successful backup.
func RecordBackupLastSuccess(backupType string, timestamp time.Time) {
	BackupLastSuccessUnixSeconds.WithLabelValues(backupType).Set(float64(timestamp.Unix()))
}
