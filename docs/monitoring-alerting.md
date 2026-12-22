# Monitoring & Alerting

## Purpose

Defines the Prometheus metrics, alert thresholds, and incident response procedures for
Somotracker. Supports ADR-0022 (Observability, accepted).

## Prometheus Metrics

All metrics are exposed at `GET /metrics` on the Go backend. Metrics are **never labeled
with raw IP or email addresses**.

### Rate Limiting Metrics

| Metric | Type | Labels | Description |
|--------|------|--------|-------------|
| `ratelimit_decisions_total` | Counter | `tier`, `result` | Total rate limit decisions (allowed/denied) |
| `ratelimit_429_total` | Counter | `tier` | Total 429 responses by tier |
| `ratelimit_check_duration_seconds` | Histogram | — | Redis Lua script execution time |
| `ratelimit_redis_errors_total` | Counter | — | Redis errors during rate limit checks |
| `ratelimit_failopen_total` | Counter | `tier` | Fail-open decisions when Redis is unavailable |

### Auth Metrics

| Metric | Type | Labels | Description |
|--------|------|--------|-------------|
| `otp_sends_total` | Counter | — | Total OTP emails sent |
| `otp_verify_failures_total` | Counter | — | Total failed OTP verifications |
| `otp_challenge_invalidated_total` | Counter | — | Total challenges invalidated |

### Bot Defense Metrics

| Metric | Type | Labels | Description |
|--------|------|--------|-------------|
| `bot_challenge_total` | Counter | `provider`, `result` | PoW/Turnstile challenge results |
| `bot_risk_score` | Histogram | — | Risk score distribution (0–100) |
| `bot_stepup_total` | Counter | `level` | Step-up challenge triggers (medium/high/critical) |

### Email Metrics

| Metric | Type | Labels | Description |
|--------|------|--------|-------------|
| `brevo_budget_utilization` | Gauge | — | Daily OTP send budget utilization (0–1) |

### Database Metrics

| Metric | Type | Labels | Description |
|--------|------|--------|-------------|
| `db_query_duration_seconds` | Histogram | `query`, `result` | SQL query execution time |
| `db_connections_open` | Gauge | — | Open database connections |

### HTTP Metrics

| Metric | Type | Labels | Description |
|--------|------|--------|-------------|
| `http_requests_total` | Counter | `method`, `path`, `status` | Total HTTP requests |
| `http_request_duration_seconds` | Histogram | `method`, `path` | Request duration |

> **Note:** Path labels are normalized (UUIDs replaced with `:uuid`, digits with `:num`) to
> prevent high-cardinality label explosions.

## Alerts

### Critical (Page Immediately)

| Alert | Condition | Severity | Response |
|-------|-----------|----------|----------|
| BackendDown | Backend not responding to `/healthz` for 2 min | Critical | Page on-call engineer |
| DatabaseDown | PostgreSQL unreachable for 2 min | Critical | Page on-call engineer |
| RedisDown | Redis unreachable for 2 min | Critical | Page on-call engineer (auth will 503) |
| BrevoBudgetExhausted | OTP send budget > 90% (270/300) | Critical | Page on-call; upgrade Brevo tier |

### Warning (Ticket Within 24 Hours)

| Alert | Condition | Severity | Response |
|-------|-----------|----------|----------|
| High429Rate | Auth-tier 429 rate > 5% over 10 min | Warning | Investigate attack or misconfigured client |
| BrevoBudgetHigh | OTP send budget > 70% (210/300) | Warning | Plan Brevo upgrade |
| RedisFailover | `ratelimit_failopen_total` increasing | Warning | Redis degraded; fail-open mode active |
| ReplicationLag | PostgreSQL replica lag > 5 seconds | Warning | Read data may be stale |
| HighErrorRate | 5xx error rate > 1% over 5 min | Warning | Investigate backend errors |
| SlowQueries | p95 query duration > 500 ms | Warning | Optimize slow queries |

### Info (Review Weekly)

| Alert | Condition | Severity | Response |
|-------|-----------|----------|----------|
| NewUserSignup | Spike in OTP requests | Info | Monitor for abuse |
| BotRiskShift | Downward shift in PoW solve times | Info | Possible solver farm |
| BackupFailed | Scheduled backup did not complete | Info | Investigate backup infrastructure |

## Dashboards

### System Health Dashboard

Panels:
- Backend request rate and error rate
- Database CPU, memory, disk usage
- Redis memory usage, connected clients
- Response time p50/p95/p99
- Uptime percentage

### Rate Limiting Dashboard

Panels:
- 429 rate by tier (OTP request, OTP verify, onboard, session, global)
- Redis key count and memory usage
- Fail-open vs fail-closed decisions
- Rate limit check latency

### Auth Dashboard

Panels:
- OTP requests per day
- OTP verification success/failure rate
- Session creation and expiry rate
- Active sessions count

### Brevo Email Dashboard

Panels:
- Daily OTP send count vs budget (250/day)
- Email delivery success/failure rate
- Bounce rate
- Delivery latency

## Runbook: Redis Outage

### Symptoms
- `POST /api/v1/auth/otp/request` returns 503 (fail-closed)
- `POST /api/v1/auth/otp/verify` returns 503 (fail-closed)
- `POST /api/v1/auth/onboard` returns 503 (fail-closed)
- `GET /api/v1/auth/session` continues working (fail-open)
- Other API endpoints continue working (fail-open)
- `ratelimit_failopen_total` increases for session/global tiers

### Response
1. Check Redis status: `redis-cli PING` or Render dashboard.
2. If Redis is down but will recover soon: wait for automatic failover (if replica configured).
3. If Redis is down for extended period:
   - Auth endpoints remain 503 (fail-closed) — this is intentional to protect Brevo budget.
   - Notify users that login is temporarily unavailable.
   - Fail-open tiers remain available for existing sessions.
4. After Redis recovers: verify rate-limit counters reset correctly; no manual action needed
   (keys have TTLs).

## Runbook: Brevo Budget Exhausted

### Symptoms
- `POST /api/v1/auth/otp/request` returns 429 (rate_limited)
- `otp_sends_total` plateaus at 250/day
- Users cannot request OTP codes

### Response
1. Verify Brevo dashboard shows 300/day limit reached.
2. If paid upgrade is planned: upgrade Brevo tier immediately.
3. If no upgrade available: users cannot receive OTP codes until UTC midnight (budget resets).
4. Communicate outage to affected schools.
5. Post-incident: review `RATE_LIMIT_OTP_SEND_BUDGET_PER_DAY` and plan Brevo upgrade.

## Runbook: Database Connection Exhaustion

### Symptoms
- Backend returns 503 for all database-backed endpoints
- `db_connections_open` near `max_connections`
- Slow query warnings

### Response
1. Check PgBouncer status (if deployed).
2. Add backend replicas or upgrade PostgreSQL instance.
3. Kill long-running queries: `SELECT pg_terminate_backend(pid) FROM pg_stat_activity WHERE state = 'idle in transaction' AND now() - query_start > interval '5 minutes'`.
4. Post-incident: add indexes or optimize slow queries.

## Log Levels

| Environment | Level | Output |
|-------------|-------|--------|
| Development | `debug` | stdout (JSON) |
| Staging | `info` | stdout (JSON) |
| Production | `info` | stdout (JSON) + log aggregator |

PII is never logged (BACKEND-019 fix). Emails are logged as HMAC-only log IDs.

## Links

- `docs/adr/0022-observability.md` — Observability ADR
- `docs/adr/0029-rate-limiting-and-abuse-resistance.md` — Rate limiting (includes observability section)
- `docs/capacity-planning.md` — Scaling thresholds and triggers
- `docs/deployment.md` — Production deployment overview