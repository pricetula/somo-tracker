# Backup & Restore Runbook

## Purpose

Step-by-step procedures for backing up and restoring Somotracker's PostgreSQL database.
Supports ADR-0021 (Backup & Disaster Recovery, accepted — not yet implemented).

> **Current status:** Backup infrastructure (pg_basebackup, WAL archiving, pg_dump logical
> backups) is **not yet implemented**. This runbook documents the procedures to follow once
> infrastructure is in place. Until then, there is **no backup** of production school data.

## Backup Strategy

| Backup Type | Frequency | Tool | Retention | Purpose |
|-------------|-----------|------|-----------|---------|
| Physical base backup | Daily | `pg_basebackup` | 35 days | Full cluster restore |
| WAL archiving | Continuous | `archive_command` | 35 days | Point-in-time recovery (PITR) |
| Logical dump (per org) | Daily | `pg_dump` | 35 days | Single-organization restore |

All backups are stored in object storage (S3-compatible) with 35-day retention.

## Prerequisites

- `psql` client installed
- `pg_basebackup` installed (same major version as production PG)
- `pg_dump` installed
- AWS CLI or compatible S3 tool configured
- Backup credentials from Doppler (`BACKUP_S3_BUCKET`, `BACKUP_S3_ACCESS_KEY`,
  `BACKUP_S3_SECRET_KEY`, `BACKUP_S3_ENDPOINT`)
- `DATABASE_URL` for the production PostgreSQL instance

## Procedure 1: Physical Base Backup

Creates a full copy of the PostgreSQL data directory. Used for disaster recovery.

```bash
# Set environment variables
export DATABASE_URL="postgresql://user:pass@host:5432/db"
export BACKUP_S3_BUCKET="somo-backups"
export BACKUP_DATE=$(date +%Y%m%d)
export BACKUP_PATH="/tmp/pg_basebackup_${BACKUP_DATE}"

# Create base backup
pg_basebackup \
  -D "${BACKUP_PATH}" \
  -Ft \
  -z \
  -P \
  -X stream \
  -c fast \
  -h $(echo $DATABASE_URL | awk -F[/@] '{print $4}') \
  -p 5432 \
  -U backup_user

# Verify backup
pg_verifybackup "${BACKUP_PATH}"

# Upload to object storage
tar -czf "base_backup_${BACKUP_DATE}.tar.gz" -C "${BACKUP_PATH}" .
aws s3 cp "base_backup_${BACKUP_DATE}.tar.gz" \
  "s3://${BACKUP_S3_BUCKET}/base-backups/"

# Cleanup
rm -rf "${BACKUP_PATH}" "base_backup_${BACKUP_DATE}.tar.gz"
```

### Verification

After upload, verify the object exists:
```bash
aws s3 ls "s3://${BACKUP_S3_BUCKET}/base-backups/base_backup_${BACKUP_DATE}.tar.gz"
```

## Procedure 2: Logical Dump (Single Organization)

Creates a logical dump of a single organization's data. Used for single-org restore (e.g.,
accidental deletion by a school admin).

```bash
export ORG_ID="<organization-uuid>"
export BACKUP_DATE=$(date +%Y%m%d)

# Dump organization-scoped data
pg_dump \
  "$DATABASE_URL" \
  --schema=public \
  --table=organizations \
  --table=users \
  --table=schools \
  --table=user_schools \
  --table=students \
  --table=teachers \
  --table=guardians \
  --table=student_guardians \
  --table=enrollments \
  --table=classes \
  --table=streams \
  --table=grade_years \
  --table=academic_years \
  --table=academic_terms \
  --table=school_subjects \
  --table=assessments \
  --table=assessment_results \
  --table=attendance_records \
  --table=consent_records \
  --file="org_${ORG_ID}_${BACKUP_DATE}.sql"

# Compress and upload
gzip "org_${ORG_ID}_${BACKUP_DATE}.sql"
aws s3 cp "org_${ORG_ID}_${BACKUP_DATE}.sql.gz" \
  "s3://${BACKUP_S3_BUCKET}/logical-backups/${ORG_ID}/"
```

## Procedure 3: Full Cluster Point-in-Time Recovery

Restores the entire database cluster to a specific point in time. Used for disaster recovery
(corruption, accidental bulk deletion).

### Step 1: Stop the Application

```bash
# Scale backend to 0 replicas on Render, or stop the service
# This prevents writes during recovery
```

### Step 2: Restore Base Backup

```bash
export RESTORE_DATE=$(date +%Y%m%d)
export PITR_TARGET="2026-12-01 14:30:00+00"  # Target recovery time

# Download latest base backup before PITR target
aws s3 cp "s3://${BACKUP_S3_BUCKET}/base-backups/base_backup_20261201.tar.gz" \
  /tmp/base_backup.tar.gz

# Extract to PostgreSQL data directory
systemctl stop postgresql  # or Render equivalent
mv /var/lib/postgresql/data /var/lib/postgresql/data.old
mkdir /var/lib/postgresql/data
tar -xzf /tmp/base_backup.tar.gz -C /var/lib/postgresql/data
chown -R postgres:postgres /var/lib/postgresql/data
chmod 700 /var/lib/postgresql/data
```

### Step 3: Configure WAL Recovery

Create `recovery.signal` and `postgresql.auto.conf`:

```bash
cat >> /var/lib/postgresql/data/postgresql.auto.conf << EOF
restore_command = 'aws s3 cp s3://${BACKUP_S3_BUCKET}/wal-archives/%f %p'
recovery_target_time = '${PITR_TARGET}'
recovery_target_action = 'promote'
EOF

touch /var/lib/postgresql/data/recovery.signal

# Start PostgreSQL
systemctl start postgresql
```

### Step 4: Verify Recovery

```bash
# Check recovery completed
pg_isready

# Verify data integrity
psql "$DATABASE_URL" -c "SELECT count(*) FROM schools;"
psql "$DATABASE_URL" -c "SELECT count(*) FROM students;"

# Check PostgreSQL logs for recovery completion
tail -n 50 /var/log/postgresql/postgresql.log
```

### Step 5: Resume Application

```bash
# Scale backend back up on Render
# Verify /readyz returns 200
curl https://api.somotracker.com/readyz
```

## Procedure 4: Single-Organization Restore

Restores one organization's data from a logical dump without affecting other organizations.

### Step 1: Create a New Database

```bash
export ORG_ID="<organization-uuid>"
export RESTORE_DB="somo_restore_${ORG_ID}"

createdb "$RESTORE_DB"
```

### Step 2: Restore Logical Dump

```bash
aws s3 cp "s3://${BACKUP_S3_BUCKET}/logical-backups/${ORG_ID}/org_${ORG_ID}_20261201.sql.gz" \
  /tmp/org_restore.sql.gz

gunzip -c /tmp/org_restore.sql.gz | psql "$DATABASE_URL/$RESTORE_DB"
```

### Step 3: Copy Organization Data to Production

```bash
# Use postgres_fdw or pg_dump/pg_restore with --data-only
# Copy only the affected organization's rows
psql "$DATABASE_URL" << EOF
-- Insert organization data from restore DB into production
INSERT INTO organizations SELECT * FROM dblink('dbname=${RESTORE_DB}', 'SELECT * FROM organizations WHERE id = '${ORV_ID}') AS t(...);
-- Repeat for each table, filtering by organization_id
EOF
```

### Step 4: Verify

```bash
psql "$DATABASE_URL" -c "SELECT id, name, created_at FROM organizations WHERE id = '${ORG_ID}';"
```

## Procedure 5: Verify Backup Integrity

### Monthly Restore Test

1. Restore latest base backup to a staging PostgreSQL instance.
2. Replay WAL to a recent point in time.
3. Run `pg_verifybackup` on physical backups.
4. Run `pg_restore --list` on logical dumps.
5. Verify row counts match production (within expected variance).
6. Document the test result and any issues.

### Verification Commands

```bash
# Verify physical backup
pg_verifybackup /path/to/base/backup

# Verify logical dump
pg_restore --list /path/to/logical_dump.sql

# Check WAL archive status
psql "$DATABASE_URL" -c "SELECT archived_count, failed_count FROM pg_stat_archiver;"
```

## Monitoring & Alerting

| Alert | Condition | Severity |
|-------|-----------|----------|
| BackupFailed | Base backup did not complete in 24 hours | Critical |
| WALArchiveFailed | WAL archive failed for > 1 hour | Critical |
| LogicalDumpFailed | Org logical dump did not complete | Warning |
| BackupNotVerified | No restore test in 30 days | Warning |

## Links

- `docs/adr/0021-backup-disaster-recovery.md` — Backup and DR design (accepted, not implemented)
- `docs/data-retention.md` — Data retention periods
- `docs/capacity-planning.md` — Infrastructure scaling guidance
- `docs/monitoring-alerting.md` — Alert definitions