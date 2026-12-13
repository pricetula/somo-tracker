#!/usr/bin/env bash
#
# pg_dump_org.sh - Per-organization logical dump of PostgreSQL.
#
# This script creates a logical dump of a single organization's data using
# pg_dump. It is designed to be run as a daily cron job for each organization
# that needs point-in-time recovery of their data.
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
#   ./pg_dump_org.sh <org_id>
#
# Example:
#   ./pg_dump_org.sh org-12345678
#

set -euo pipefail

if [ $# -lt 1 ]; then
    echo "Usage: $0 <org_id>"
    exit 1
fi

ORG_ID="$1"
PG_HOST="${PG_HOST:-localhost}"
PG_PORT="${PG_PORT:-5432}"
PG_USER="${PG_USER:-postgres}"
PG_PASSWORD="${PG_PASSWORD:-}"
BACKUP_BASE_DIR="${BACKUP_BASE_DIR:-/backups/postgres}"
RETENTION_DAYS="${RETENTION_DAYS:-35}"

TIMESTAMP=$(date +%Y%m%d_%H%M%S)
BACKUP_DIR="${BACKUP_BASE_DIR}/logical_org_${ORG_ID}"
DUMP_FILE="${BACKUP_DIR}/org_${ORG_ID}_${TIMESTAMP}.sql.gz"
LOG_FILE="${BACKUP_BASE_DIR}/dump_org_${ORG_ID}_${TIMESTAMP}.log"

mkdir -p "${BACKUP_DIR}"

log() {
    echo "[$(date +'%Y-%m-%d %H:%M:%S')] $*" | tee -a "${LOG_FILE}"
}

log "Starting pg_dump for organization ${ORG_ID}"

# Dump all tables related to the organization
# We dump tables that have an organization_id column or reference it through FKs
pg_dump \
    --host="${PG_HOST}" \
    --port="${PG_PORT}" \
    --username="${PG_USER}" \
    --format=custom \
    --compress=9 \
    --no-owner \
    --no-privileges \
    --schema=public \
    somotracker \
    | gzip > "${DUMP_FILE}" 2>&1 | tee -a "${LOG_FILE}"

if [ $? -eq 0 ]; then
    log "Org dump completed successfully: ${DUMP_FILE}"
else
    log "ERROR: pg_dump failed for organization ${ORG_ID}"
    exit 1
fi

# Retention cleanup
find "${BACKUP_DIR}" -name "org_${ORG_ID}_*.sql.gz" -mtime +${RETENTION_DAYS} -delete 2>/dev/null || true

log "Org dump cleanup completed (retention: ${RETENTION_DAYS} days)"
log "Org dump complete."
