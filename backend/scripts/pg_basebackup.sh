#!/usr/bin/env bash
#
# pg_basebackup.sh - Daily full base backup of PostgreSQL.
#
# This script performs a full physical backup of the PostgreSQL data directory
# using pg_basebackup. It is designed to be run as a daily cron job at
# off-peak hours.
#
# Required environment variables:
#   PG_HOST          PostgreSQL host (default: localhost)
#   PG_PORT          PostgreSQL port (default: 5432)
#   PG_USER          PostgreSQL user (default: postgres)
#   PG_PASSWORD      PostgreSQL password (optional, for .pgpass)
#   BACKUP_BASE_DIR  Base directory for backups (default: /backups/postgres)
#   RETENTION_DAYS   Retention period in days (default: 35)
#
# Usage:
#   ./pg_basebackup.sh
#

set -euo pipefail

PG_HOST="${PG_HOST:-localhost}"
PG_PORT="${PG_PORT:-5432}"
PG_USER="${PG_USER:-postgres}"
PG_PASSWORD="${PG_PASSWORD:-}"
BACKUP_BASE_DIR="${BACKUP_BASE_DIR:-/backups/postgres}"
RETENTION_DAYS="${RETENTION_DAYS:-35}"

TIMESTAMP=$(date +%Y%m%d_%H%M%S)
BACKUP_DIR="${BACKUP_BASE_DIR}/base_${TIMESTAMP}"
LOG_FILE="${BACKUP_BASE_DIR}/backup_${TIMESTAMP}.log"

mkdir -p "${BACKUP_BASE_DIR}"

log() {
    echo "[$(date +'%Y-%m-%d %H:%M:%S')] $*" | tee -a "${LOG_FILE}"
}

log "Starting pg_basebackup to ${BACKUP_DIR}"

# Run pg_basebackup
pg_basebackup \
    --host="${PG_HOST}" \
    --port="${PG_PORT}" \
    --username="${PG_USER}" \
    --format=tar \
    --compress=9 \
    --checkpoint=fast \
    --label="somotracker_base_${TIMESTAMP}" \
    --pgdata="${BACKUP_DIR}" \
    2>&1 | tee -a "${LOG_FILE}"

if [ $? -eq 0 ]; then
    log "Base backup completed successfully: ${BACKUP_DIR}"
else
    log "ERROR: pg_basebackup failed"
    exit 1
fi

# Retention cleanup: remove backups older than RETENTION_DAYS
find "${BACKUP_BASE_DIR}" -maxdepth 1 -type d -name "base_*" -mtime +${RETENTION_DAYS} -exec rm -rf {} \; 2>/dev/null || true
find "${BACKUP_BASE_DIR}" -maxdepth 1 -name "backup_*.log" -mtime +${RETENTION_DAYS} -delete 2>/dev/null || true

log "Backup cleanup completed (retention: ${RETENTION_DAYS} days)"
log "Backup complete."
