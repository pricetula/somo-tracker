# Incident Response Runbook

## Purpose

Defines the incident response process for Somotracker, including severity levels, roles,
communication, and specific procedures for common incidents.

## Severity Levels

| Severity | Definition | Response Time | Communication |
|----------|------------|---------------|---------------|
| **SEV-1 (Critical)** | Complete service outage; no users can log in or access data | 15 minutes | Page on-call immediately; status page update |
| **SEV-2 (High)** | Major feature broken; auth or assessments unavailable for many users | 30 minutes | Page on-call; notify affected schools |
| **SEV-3 (Medium)** | Feature degraded; some users affected; workaround available | 2 hours | Ticket; weekly summary |
| **SEV-4 (Low)** | Minor issue; cosmetic or single-user impact | Next business day | Ticket |

## Roles

| Role | Responsibility |
|------|---------------|
| Incident Commander (IC) | Leads response, makes decisions, declares severity |
| Scribe | Documents timeline, actions, decisions |
| On-Call Engineer | Technical investigation and remediation |
| Communications Lead | Customer and stakeholder communication |

## Incident Lifecycle

1. **Detect** — Alert, customer report, or internal monitoring
2. **Respond** — Assign IC, open incident channel, assess severity
3. **Mitigate** — Restore service (temporary fix acceptable)
4. **Resolve** — Permanent fix deployed and verified
5. **Review** — Post-incident review within 3 business days

## Common Incident Procedures

### Incident A: Complete Backend Outage

**Symptoms:**
- `GET /healthz` returns non-200 or times out
- All API endpoints return 5xx
- Frontend shows "Unable to connect" errors

**Response:**
1. Check Render dashboard for backend service status.
2. Check backend logs for errors (crash, OOM, configuration).
3. If crash: restart the backend service on Render.
4. If configuration: verify all required env vars are present (Doppler).
5. If database: check PostgreSQL status (Procedure B).
6. If Redis: check Redis status (Procedure C) — auth endpoints will 503 but other endpoints work.
7. Post-mitigation: verify `/readyz` returns 200; check for data consistency.

### Incident B: Database Unavailable

**Symptoms:**
- Backend logs show `connect postgres: connection refused`
- All data-backed endpoints return 503
- `/readyz` returns 503 (database ping fails)

**Response:**
1. Check Render PostgreSQL instance status.
2. Check connection count — is `max_connections` exhausted?
3. If connection exhaustion: kill idle connections or add PgBouncer/replicas.
4. If instance down: fail over to read replica (if configured) or wait for Render recovery.
5. If data corruption: restore from backup (see `docs/runbooks/backup-restore.md`).
6. Post-incident: verify data integrity with row count checks.

### Incident C: Redis Unavailable

**Symptoms:**
- `POST /api/v1/auth/otp/request` returns 503 (fail-closed)
- `POST /api/v1/auth/otp/verify` returns 503 (fail-closed)
- `POST /api/v1/auth/onboard` returns 503 (fail-closed)
- `GET /api/v1/auth/session` continues working (fail-open)
- `ratelimit_failopen_total` metric increases

**Response:**
1. Check Render Redis instance status.
2. If Redis down with replica: automatic failover should occur.
3. If no replica: wait for Redis recovery or restore from scratch (Redis data is ephemeral).
4. Auth endpoints remain 503 by design (fail-closed to protect Brevo budget).
5. Communicate to users: login temporarily unavailable, existing sessions still work.
6. Post-recovery: verify rate-limit counters reset; no manual cleanup needed (TTL-based).

### Incident D: Brevo Email Budget Exhausted

**Symptoms:**
- `POST /api/v1/auth/otp/request` returns 429 (rate_limited)
- Users cannot request OTP codes
- `otp_sends_total` metric at 250/day cap

**Response:**
1. Verify Brevo dashboard shows 300/day limit reached.
2. If paid upgrade available: upgrade Brevo tier immediately.
3. If no upgrade: users cannot receive OTP until UTC midnight (budget resets).
4. Communicate outage to affected schools via status page/email.
5. Post-incident: review `RATE_LIMIT_OTP_SEND_BUDGET_PER_DAY` and plan upgrade.

### Incident E: Suspected Data Breach

**Symptoms:**
- Unusual data access patterns
- Bulk export requests
- Customer report of data exposure

**Response:**
1. **Contain:** Revoke affected sessions, rotate API keys and secrets.
2. **Investigate:** Review PostgreSQL logs, access logs, identify compromised data and scope.
3. **Assess:** Determine which regulations apply (GDPR: 72-hour notification, Kenya DPA, etc.).
4. **Notify:** Inform affected schools and regulators per applicable law.
5. **Remediate:** Patch vulnerability, improve monitoring and access controls.
6. Document in post-incident review.

### Incident F: Rate-Limit Abuse / Attack

**Symptoms:**
- `ratelimit_429_total` spike from single IP or email
- Users report being rate-limited legitimately
- OTP send budget depleting rapidly

**Response:**
1. Identify source: check rate-limit metrics by tier and identifier.
2. If IP-based: check if it's a school NAT (many legitimate users) — consider loosening IP limits.
3. If attack: block offending IP range temporarily.
4. If email-based: check for disposable domain — add to disposable domain list.
5. Adjust limits via Doppler if legitimate traffic is affected.
6. Post-incident: review rate-limit configuration and bot defense thresholds.

## Communication Templates

### Status Page Update (SEV-1/SEV-2)

```
Title: Somotracker Service Degradation
Status: Identified / Investigating / Resolved
Time: <UTC timestamp>
Summary: We are experiencing <issue>. Our team is investigating.
Impact: <users affected, features unavailable>
```

### Customer Email (Data Breach)

```
Subject: Important Security Notice Regarding Your Somotracker Account

Dear <School Administrator>,

We are writing to inform you of a security incident that may have affected your school's
data on Somotracker.

<What happened>
<When it happened>
<What data was involved>
<What we are doing>
<What you can do>
<Contact information>

Sincerely,
Somotracker Security Team
```

## Post-Incident Review (PIR)

Within 3 business days of incident resolution, complete a PIR:

1. **Timeline** — When was it detected, responded to, mitigated, resolved?
2. **Root cause** — What caused the incident?
3. **Impact** — How many users, how long, what data affected?
4. **What went well** — What worked in the response?
5. **What went wrong** — What delayed detection or resolution?
6. **Action items** — Specific tasks with owners and due dates.
7. **Follow-up** — When to review action item completion.

## On-Call Escalation

| Escalation Level | Contact | When to Escalate |
|-----------------|---------|------------------|
| L1: On-Call Engineer | PagerDuty primary | Initial response |
| L2: Backend Lead | PagerDuty secondary | SEV-1 not resolved in 1 hour |
| L3: Engineering Manager | Slack @eng-lead | SEV-1 not resolved in 3 hours |
| L4: CTO | Phone | SEV-1 not resolved in 6 hours |

## Links

- `docs/monitoring-alerting.md` — Alert definitions and thresholds
- `docs/runbooks/backup-restore.md` — Backup and restore procedures
- `docs/capacity-planning.md` — Infrastructure scaling
- `docs/security-compliance.md` — Security controls and breach notification
- `docs/adr/0022-observability.md` — Observability ADR