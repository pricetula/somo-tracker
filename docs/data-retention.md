# Data Retention & Privacy

## Purpose

Defines how long Somotracker retains different categories of data, the deletion process for
GDPR/COPPA compliance, and the data protection principles applied to school records. This
document supports ADR-0017 (Data Protection & Child Privacy, proposed).

## Data Categories & Retention Periods

| Data Category | Examples | Retention Period | Deletion Trigger |
|---------------|----------|------------------|------------------|
| Assessment results | Scores, grades, teacher comments | 7 years (or per local education law) | School request / account closure |
| Attendance records | Daily attendance, tardiness | 7 years | School request / account closure |
| Student records | Name, admission number, DOB | 7 years after student leaves | School request / account closure |
| Guardian records | Name, contact, relationship | 7 years after student leaves | Guardian withdrawal of consent |
| Teacher records | Name, employee number, qualifications | 7 years after employment ends | School request |
| Consent records | GDPR/COPPA consent timestamps | 7 years | Withdrawal of consent |
| OTP challenges | Challenge ID, HMAC, expiry | 24 hours | Automatic expiry |
| OTP send logs | Email metadata (no content) | 30 days | Automatic purge |
| Rate-limit counters | Redis sorted sets | Window duration (max 24 hours) | Automatic TTL expiry |
| Sessions | Token hash, expiry, active school | 30 days (full session), 30 min (temporary) | Automatic expiry / logout |
| Audit logs | Who did what, when | 2 years | Automatic purge |
| Email outbox | Encrypted email content, delivery status | 30 days | Automatic purge after delivery |

> **Note:** Retention periods for student and assessment data should be validated against local
> education regulations in Kenya, Rwanda, Tanzania, and Uganda. Some jurisdictions require
> longer retention for examination records.

## Redis Ephemeral Data

Redis stores transient data that does not require backup (ADR-0021):
- Rate-limit counters (TTL-based expiration)
- OTP challenges (24-hour TTL)
- PoW nonces (2-minute TTL)
- Session lookups (30-day TTL)

All Redis keys have TTLs and are automatically evicted. No manual deletion is required.

## Deletion Request Process

### School-Initiated Data Deletion

When a school closes its account or requests data deletion:

1. **Verify identity:** Confirm the request comes from an organization owner or admin.
2. **Export data:** Provide a JSON/CSV export of all school data before deletion (right to data
   portability).
3. **Soft delete:** Set `deleted_at` on `schools`, `users`, `students`, `teachers`, `guardians`.
4. **Cascade soft delete:** All child records (enrollments, assessments, attendance, etc.)
   inherit the parent's `deleted_at`.
5. **Purge Redis:** Flush all Redis keys associated with the school's users and sessions.
6. **Purge email outbox:** Delete pending outbox rows for the school's email addresses.
7. **Confirm deletion:** Notify the requester that data has been deleted.

### Guardian-Initiated Data Deletion (Child Privacy)

Under GDPR/COPPA-equivalent regulations, guardians may request deletion of their child's data:

1. Verify guardianship via the `student_guardians` relationship.
2. Export the student's data to the guardian.
3. Anonymize rather than hard-delete if the student has assessment records referenced by
   other records (e.g., class aggregates). Replace `full_name` with `[REDACTED]` and
   `admission_number` with a hash.
4. Hard-delete contact information (email, phone).
5. Log the deletion request and action in audit logs.

### Automated Retention Jobs

| Job | Frequency | Action |
|-----|-----------|--------|
| OTP challenge expiry | Every 5 minutes | Delete challenges older than 24 hours |
| Rate-limit key TTL | Redis native | Keys expire via TTL |
| Session cleanup | Every hour | Delete sessions past `expires_at` |
| Email outbox purge | Every day | Delete delivered outbox rows older than 30 days |
| Audit log purge | Every month | Delete audit logs older than 2 years |

## Data Protection Principles

### Data Minimization

- Only collect data necessary for school operations.
- `students.date_of_birth` is stored but **never used** for grade placement (ADR-0010, SPEC-006).
- No national ID numbers are collected.
- No health, disability, or socioeconomic data is collected.

### Purpose Limitation

- Assessment data is used only for school-internal reporting.
- Email addresses are used only for authentication and school notifications.
- No data is sold or shared with third parties (except Brevo for email delivery).

### Data Accuracy

- Schools are responsible for maintaining accurate student and guardian data.
- `normalized_email` is UNIQUE — duplicate accounts are prevented.
- Email normalization (trim, lowercase) is canonical via `platform/email.NormalizeEmail`.

### Security

- OTP codes are HMAC'd, never stored plaintext.
- Session tokens are SHA-256 hashed before storage.
- Emails in Redis rate-limit keys are HMAC'd (never raw).
- Raw emails never appear in logs (BACKEND-019 fix).

### Cross-Border Transfers

- No cross-border student transfers or certificate equivalency (SPEC-006 scope constraint).
- All data for a school resides in the region where the school's database instance is deployed.
- No data is replicated across regions without explicit consent.

## GDPR / COPPA Compliance Checklist

| Requirement | Status | Notes |
|-------------|--------|-------|
| Right to access (data export) | Not implemented | No export endpoint exists |
| Right to rectification | Partially implemented | Schools can edit student/teacher data |
| Right to erasure (deletion) | Not implemented | No deletion endpoint exists |
| Right to data portability | Not implemented | No export endpoint exists |
| Consent management | Partially implemented | `consent_records` table exists (migration 00000000000015) |
| Child data protection | Designed | ADR-0017 is proposed; guardian consent flow pending |
| Data breach notification | Not implemented | No breach detection or notification process |
| Data protection officer contact | Not implemented | No DPO designated |
| Records of processing | Not implemented | No processing activity log |

## Implementation Gaps

The following must be implemented before Somotracker can claim GDPR/COPPA compliance:

1. **Data export endpoint** — `GET /api/v1/schools/:id/export` returning all school data in JSON.
2. **Data deletion endpoint** — `DELETE /api/v1/schools/:id` with soft-delete cascade.
3. **Guardian consent flow** — `POST /api/v1/consent` for recording and withdrawing consent.
4. **Audit logging** — Log all data access, modification, and deletion events.
5. **Breach detection** — Alert on unusual data access patterns or bulk exports.
6. **Retention job scheduler** — Automated cleanup of expired OTP, sessions, and audit logs.

## Links

- `docs/adr/0017-data-protection-child-privacy.md` — Data protection and child privacy (proposed)
- `docs/adr/0021-backup-disaster-recovery.md` — Backup and DR (accepted, not implemented)
- `docs/specs/glossary.md` — Domain entity definitions
- `docs/security.md` — Security overview and threat model