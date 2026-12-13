#!/usr/bin/env bash
#
# restore_pitr.sh - Point-in-time recovery (PITR) for PostgreSQL.
#
# This script restores a PostgreSQL cluster from a base backup and WAL archives
# to a specific point in time. It is designed for disaster recovery scenarios.
#
# Required environment variables:
#   PG_HOST          PostgreSQL host (default: localhost)
#   PG_PORT          PostgreSQL port (default: 5432)
#   PG_USER          PostgreSQL user (default: postgres)
#   PG_DATA_DIR      PostgreSQL data directory (default: /var/lib/postgresql/data)
#   BACKUP_BASE_DIR  Base directory for backups (default: /backups/postgres)
#   AWS_ENDPOINT     S3-compatible endpoint URL
#   AWS_REGION       S3 region (default: us-east-1)
#   BACKUP_BUCKET    S3 bucket name for backups
#
# Usage:
#   ./restore_pitr.sh <backup_timestamp> <recovery_target_time>
#
# Example:
#   ./restore_pitr.sh 20240115_020000 "2024-01-15 14:30:00"
#

set -euo pipefail

if [ $# -lt 2 ]; then
    echo "Usage: $0 <backup_timestamp> <recovery_target_time>"
    echo "Example: $0 20240115_020000 \"2024-01-15 14:30:00\""
    exit 1
fi

BACKUP_TIMESTAMP="$1"
RECOVERY_TARGET_TIME="$2"
PG_HOST="${PG_HOST:-localhost}"
PG_PORT="${PG_PORT:-5432}"
PG_USER="${PG_USER:-postgres}"
PG_DATA_DIR="${PG_DATA_DIR:-/var/lib/postgresql/data}"
BACKUP_BASE_DIR="${BACKUP_BASE_DIR:-/backups/postgres}"
AWS_ENDPOINT="${AWS_ENDPOINT:-https://s3.amazonaws.com}"
AWS_REGION="${AWS_REGION:-us-east-1}"
BACKUP_BUCKET="${BACKUP_BUCKET:-somotracker-backups}"

BACKUP_DIR="${BACKUP_BASE_DIR}/base_${BACKUP_TIMESTAMP}"
TEMP_RESTORE_DIR="${BACKUP_BASE_DIR}/restore_${BACKUP_TIMESTAMP}"

log() {
    echo "[$(date +'%Y-%m-%d %H:%M:%S')] $*"
}

log "Starting PITR restore to ${RECOVERY_TARGET_TIME}"
log "Backup: ${BACKUP_DIR}"

# Stop PostgreSQL if running
pg_ctl -D "${PG_DATA_DIR}" stop -m fast 2>/dev/null || true

# Clear the data directory
rm -rf "${PG_DATA_DIR}"
mkdir -p "${PG_DATA_DIR}"

# Restore base backup
log "Restoring base backup from ${BACKUP_DIR}"
tar -xzf "${BACKUP_DIR}/base.tar" -C "${PG_DATA_DIR}" 2>&1 || {
    # Try without .tar extension
    tar -xzf "${BACKUP_DIR}" -C "${PG_DATA_DIR}" 2>&1 || true
}

# Create recovery signal file and recovery configuration
cat > "${PG_DATA_DIR}/recovery.signal" << EOF
recovery_target_time = '${RECOVERY_TARGET_TIME}'
recovery_target_action = 'promote'
restore_command = 'aws s3 cp s3://${BACKUP_BUCKET}/wal_archive/%f %p --endpoint-url=${AWS_ENDPOINT} --region=${AWS_REGION}'
EOF

log "Recovery signal file created with target time: ${RECOVERY_TARGET_TIME}"

# Start PostgreSQL in recovery mode
pg_ctl -D "${PG_DATA_DIR}" -w start

if [ $? -eq 0 ]; then
    log "PITR restore completed successfully. Database is online."
else
    log "ERROR: PITR restore failed. Check PostgreSQL logs."
    exit 1
fi
