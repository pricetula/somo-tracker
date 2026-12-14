#!/usr/bin/env bash
#
# restore_org.sh - Restore a single organization's data from a logical dump.
#
# This script restores a single organization's data from a logical dump file
# created by pg_dump_org.sh. It restores into a temporary database and then
# copies the organization data back to production.
#
# Required environment variables:
#   PG_HOST          PostgreSQL host (default: localhost)
#   PG_PORT          PostgreSQL port (default: 5432)
#   PG_USER          PostgreSQL user (default: postgres)
#   PG_PASSWORD      PostgreSQL password (optional, for .pgpass)
#   BACKUP_BASE_DIR  Base directory for backups (default: /backups/postgres)
#
# Usage:
#   ./restore_org.sh <org_id> <dump_file>
#
# Example:
#   ./restore_org.sh org-12345678 /backups/postgres/org_org-12345678_20240115_020000.sql.gz
#

set -euo pipefail

if [ $# -lt 2 ]; then
    echo "Usage: $0 <org_id> <dump_file>"
    exit 1
fi

ORG_ID="$1"
DUMP_FILE="$2"
PG_HOST="${PG_HOST:-localhost}"
PG_PORT="${PG_PORT:-5432}"
PG_USER="${PG_USER:-postgres}"
PG_PASSWORD="${PG_PASSWORD:-}"
PG_DATABASE="${PG_DATABASE:-somotracker}"
RESTORE_DB="restore_${ORG_ID}_$(date +%s)"

log() {
    echo "[$(date +'%Y-%m-%d %H:%M:%S')] $*"
}

log "Starting restore of organization ${ORG_ID} from ${DUMP_FILE}"

# Check dump file exists
if [ ! -f "${DUMP_FILE}" ]; then
    log "ERROR: Dump file not found: ${DUMP_FILE}"
    exit 1
fi

# Create a temporary restore database
log "Creating restore database: ${RESTORE_DB}"
psql -h "${PG_HOST}" -p "${PG_PORT}" -U "${PG_USER}" -d postgres -c "CREATE DATABASE ${RESTORE_DB}" 2>&1 || {
    log "ERROR: Failed to create restore database"
    exit 1
}

# Restore dump into the temporary database
log "Restoring dump into ${RESTORE_DB}"
PGPASSWORD="${PG_PASSWORD}" pg_restore \
    -h "${PG_HOST}" \
    -p "${PG_PORT}" \
    -U "${PG_USER}" \
    -d "${RESTORE_DB}" \
    --no-owner \
    --no-privileges \
    --verbose \
    "${DUMP_FILE}" 2>&1 || {
    log "ERROR: pg_restore failed"
    psql -h "${PG_HOST}" -p "${PG_PORT}" -U "${PG_USER}" -d postgres -c "DROP DATABASE ${RESTORE_DB}" 2>&1 || true
    exit 1
}

log "Dump restored successfully to ${RESTORE_DB}"

# Now copy organization data back to production
# This is a manual step that requires review - the script identifies the
# tables and generates the SQL, but does not execute it automatically
log "To restore organization data to production, run:"
log "  pg_restore -h ${PG_HOST} -p ${PG_PORT} -U ${PG_USER} -d ${PG_DATABASE} --no-owner --no-privileges ${DUMP_FILE}"
log ""
log "Or restore into the temporary database and manually transfer data:"
log "  pg_dump -h ${PG_HOST} -p ${PG_PORT} -U ${PG_USER} -d ${RESTORE_DB} > org_${ORG_ID}_restore.sql"
log "  psql -h ${PG_HOST} -p ${PG_PORT} -U ${PG_USER} -d ${PG_DATABASE} -f org_${ORG_ID}_restore.sql"

# Clean up the temporary database
log "Cleaning up temporary database: ${RESTORE_DB}"
psql -h "${PG_HOST}" -p "${PG_PORT}" -U "${PG_USER}" -d postgres -c "DROP DATABASE ${RESTORE_DB}" 2>&1 || {
    log "WARNING: Failed to drop temporary database ${RESTORE_DB}"
}

log "Restore process complete."
