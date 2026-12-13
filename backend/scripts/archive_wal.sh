#!/usr/bin/env bash
#
# archive_wal.sh - WAL archiving script for PostgreSQL.
#
# This script is called by PostgreSQL's archive_command to archive WAL segments
# to object storage. It is configured in postgresql.conf as:
#
#   archive_command = '/path/to/archive_wal.sh %f %p'
#   archive_mode = on
#
# Required environment variables:
#   AWS_ACCESS_KEY_ID     S3-compatible access key
#   AWS_SECRET_ACCESS_KEY S3-compatible secret key
#   AWS_ENDPOINT          S3-compatible endpoint URL
#   AWS_REGION            S3 region (default: us-east-1)
#   BACKUP_BUCKET         S3 bucket name for backups
#
# Usage:
#   ./archive_wal.sh <wal_filename> <wal_file_path>
#

set -euo pipefail

if [ $# -lt 2 ]; then
    echo "Usage: $0 <wal_filename> <wal_file_path>"
    exit 1
fi

WAL_FILENAME="$1"
WAL_FILE_PATH="$2"
AWS_ENDPOINT="${AWS_ENDPOINT:-https://s3.amazonaws.com}"
AWS_REGION="${AWS_REGION:-us-east-1}"
BACKUP_BUCKET="${BACKUP_BUCKET:-somotracker-backups}"

S3_KEY="wal_archive/${WAL_FILENAME}"

log() {
    echo "[$(date +'%Y-%m-%d %H:%M:%S')] $*"
}

log "Archiving WAL segment: ${WAL_FILENAME}"

# Upload WAL segment to S3
aws s3 cp "${WAL_FILE_PATH}" "s3://${BACKUP_BUCKET}/${S3_KEY}" \
    --endpoint-url="${AWS_ENDPOINT}" \
    --region="${AWS_REGION}" \
    2>&1

if [ $? -eq 0 ]; then
    log "WAL segment archived: ${S3_KEY}"
else
    log "ERROR: Failed to archive WAL segment: ${WAL_FILENAME}"
    exit 1
fi
