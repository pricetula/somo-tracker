# Capacity Planning

## Purpose

Defines when and how to scale Somotracker's infrastructure, with concrete thresholds and
triggers. This document is a living guide — revisit it after each major release and after any
incident that reveals a bottleneck.

## Current Architecture Footprint

| Component | Provider | Topology | Scaling Mode |
|-----------|----------|----------|--------------|
| Frontend (Next.js) | Vercel | Serverless functions | Auto-scales by invocation |
| Backend (Go API) | Render | Single service | Manual replica count |
| PostgreSQL 18 | Render (managed) | Single primary instance | Vertical scaling only |
| Redis 7 | Render (managed) | Single instance | Vertical scaling only |
| Brevo (email) | SaaS | Shared API | Tier-based (300/day free) |

## Scaling Triggers

### Backend (Go API)

| Metric | Threshold | Action |
|--------|-----------|--------|
| CPU utilization (sustained 10 min) | > 70% | Add a Render replica |
| Memory utilization (sustained 10 min) | > 80% | Upgrade Render plan / add replica |
| 95th percentile response time | > 500 ms | Investigate slow queries; add replica |
| Error rate (5xx) | > 1% over 5 min | Page on-call; scale replicas |
| Concurrent connections to PG | > 80% of pool | Add PgBouncer or upgrade PG |

### PostgreSQL 18

| Metric | Threshold | Action |
|--------|-----------|--------|
| CPU utilization (sustained 10 min) | > 60% | Add read replica; upgrade instance |
| Disk utilization | > 70% | Upgrade storage; archive old WAL |
| Replication lag | > 5 seconds | Investigate primary write load |
| Long-running queries | > 30 seconds | Optimize or kill; add indexes |
| Connection pool usage | > 80% | Add PgBouncer; upgrade instance |

### Redis 7

| Metric | Threshold | Action |
|--------|-----------|--------|
| Memory utilization | > 75% | Evict old keys; upgrade instance |
| Eviction rate | > 0 | Increase `maxmemory`; enable `allkeys-lru` |
| Connected clients | > 80% of max | Upgrade instance; add connection pooling |
| Hit rate | < 90% | Investigate cache patterns; increase memory |

### Brevo Email

| Metric | Threshold | Action |
|--------|-----------|--------|
| Daily OTP send budget utilization | > 70% (> 175/day) | Plan upgrade to paid tier |
| Daily OTP send budget utilization | > 90% (> 225/day) | Upgrade immediately |
| Bounce rate | > 5% | Investigate email list quality |
| Delivery latency | > 30 seconds | Contact Brevo support |

## Horizontal Scaling Guidance

### Adding Backend Replicas

The Go backend is stateless except for in-memory rate-limit fallbacks. Adding replicas:

1. Increases total Redis connections — ensure Redis `maxclients` can handle `replicas × pool_size`.
2. Runs the email outbox worker on each replica — ensure the outbox claims rows with `FOR UPDATE SKIP LOCKED` to avoid duplicate delivery.
3. Runs migrations on startup — ensure migrations are idempotent and safe to run concurrently (goose handles this via its migration lock table).

**Recommendation:** Start with 2 replicas for high availability. Add more based on CPU/memory triggers above.

### Adding Read Replicas (PostgreSQL)

Read replicas help with:
- `GET /api/v1/auth/session` polling from the frontend SPA
- `GET /api/v1/schools/*` list endpoints
- Dashboard read-heavy workloads

**Not suitable for:** Write-heavy endpoints (onboard, assessments, attendance) — these must hit the primary.

**Implementation path:**
1. Create a read replica in Render (or managed PG provider).
2. Configure the Go backend with two `DATABASE_URL`s: one for writes, one for reads.
3. Route read-only service methods to the read replica; keep mutations on the primary.
4. Monitor replication lag — if lag > 5 seconds, reads may return stale data.

### Redis Clustering

Redis is used for:
- Rate-limit counters (must be consistent — cannot tolerate split-brain)
- Session lookup (must be consistent)
- OTP challenges (must be consistent)
- PoW nonces (must be consistent)

Because all Redis data must be strongly consistent, **Redis Cluster is not recommended** for this use case. Instead:

1. Use a single Redis instance with replication (primary + replica for failover).
2. If memory becomes a concern, increase `maxmemory` and use `allkeys-lru` eviction for rate-limit keys (acceptable — rate limits are best-effort).
3. Consider Redis Sentinel for automatic failover.

## Vertical Scaling Guidance

### PostgreSQL Instance Sizing

| Tier | Use Case | vCPU | RAM | Storage |
|------|----------|------|-----|---------|
| Development | Local dev, testing | 2 | 4 GB | 20 GB |
| Staging | Pre-production validation | 2 | 8 GB | 50 GB |
| Production (launch) | < 50 schools, < 5k users | 4 | 16 GB | 100 GB |
| Production (growth) | 50–200 schools, 5k–50k users | 8 | 32 GB | 500 GB |
| Production (scale) | 200+ schools, 50k+ users | 16+ | 64+ GB | 1 TB+ |

### Redis Instance Sizing

| Tier | Use Case | Memory | Max Clients |
|------|----------|--------|-------------|
| Development | Local dev | 256 MB | 100 |
| Production (launch) | < 50 schools | 1 GB | 500 |
| Production (growth) | 50–200 schools | 4 GB | 2000 |
| Production (scale) | 200+ schools | 8+ GB | 5000+ |

## When to Shard by Organization

Sharding (splitting data across multiple databases by `organization_id`) should be considered when:

1. A single organization generates > 50% of total write traffic ("noisy neighbor").
2. PostgreSQL vertical scaling is no longer cost-effective (> 16 vCPU, > 64 GB RAM).
3. Data residency requirements demand country-specific database placement.
4. Total database size exceeds 1 TB.

**Sharding strategy:** Route by `organization_id` hash. Each shard is an independent PostgreSQL instance. Cross-org queries are not supported (by design — ADR-0002 enforces org isolation).

**Do not shard until:** You have at least 100+ organizations and database costs exceed 20% of infrastructure budget.

## Brevo Upgrade Trigger

Upgrade from Brevo free tier (300 emails/day) to a paid plan when:

1. Daily OTP send budget consistently exceeds 225/300 (75% utilization) for 7 consecutive days, OR
2. A single school onboarding event (250+ welcome emails) is planned, OR
3. Non-OTP transactional email (invitations, password recovery, notifications) exceeds 50/day.

## Review Cadence

- **Weekly:** Review Prometheus dashboards for CPU, memory, and error rate trends.
- **Monthly:** Review Brevo email utilization and plan upgrades.
- **Quarterly:** Reassess instance sizing and read replica needs.
- **Before major feature launch:** Run load tests against staging to validate capacity headroom.

## Links

- `docs/scaling-strategy.md` — Long-term scaling architecture (read replicas, sharding, multi-region)
- `docs/adr/0022-observability.md` — Observability and metrics
- `docs/adr/0029-rate-limiting-and-abuse-resistance.md` — Rate limit configuration
- `docs/deployment.md` — Production deployment overview