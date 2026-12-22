# Scaling Strategy

## Purpose

Defines the long-term architectural path for scaling Somotracker beyond a single-region,
single-database deployment. This document covers read replicas, sharding, multi-region
deployment, and the trade-offs of each approach.

## Current State

Somotracker runs on a **single PostgreSQL 18 instance** and **single Redis 7 instance**, both
hosted on Render. The Go backend can run multiple replicas, but all replicas connect to the same
databases. Multi-tenancy is enforced at the schema level (ADR-0002) with `organization_id` on
every resource.

This architecture supports approximately:
- 10–100 organizations (schools/districts)
- 1,000–10,000 active users
- 10,000–100,000 assessment records

## Phase 1: Read Replicas (Immediate, 0–3 months)

### Rationale

Read-heavy workloads dominate school management systems:
- `GET /api/v1/auth/session` — SPA polling (every 1–5 minutes per tab)
- `GET /api/v1/schools/*` — School configuration reads
- `GET /api/v1/academic-years`, `GET /api/v1/terms` — List reads
- Dashboard data aggregation

### Implementation

1. Add a PostgreSQL read replica in the same region as the primary.
2. Configure the Go backend with two database connections:
   - `DATABASE_URL_WRITE` → primary (all mutations)
   - `DATABASE_URL_READ` → read replica (all reads)
3. Route service methods: read-only methods use the read connection; mutations use the write
   connection.
4. Monitor replication lag. If lag > 5 seconds, reads may return stale data — acceptable for
   session checks and dashboard data, not for assessment entry.

### Limitations

- Read replica lag means recently written data may not be immediately visible.
- All writes still go to a single primary instance.
- Does not solve write-throughput or storage limits.

## Phase 2: Connection Pooling (Immediate, 0–3 months)

### Rationale

Each backend replica opens its own PostgreSQL connection pool. With 3+ backend replicas, the
primary can exhaust its `max_connections` limit.

### Implementation

1. Deploy **PgBouncer** (or Render's built-in connection pooling) in front of PostgreSQL.
2. Configure backend replicas to connect to PgBouncer instead of directly to PostgreSQL.
3. Set PgBouncer `default_pool_size` to 80% of PostgreSQL `max_connections`.
4. Use `transaction` pooling mode for backend connections.

## Phase 3: Redis Replication & Failover (3–6 months)

### Rationale

Redis is a single point of failure for rate limiting and sessions. If Redis goes down:
- Fail-closed tiers (OTP request, verify, onboard) return 503 — system is unavailable for auth.
- Fail-open tiers (session, global API) allow traffic but lose rate-limit protection.

### Implementation

1. Add a Redis replica for automatic failover (Render managed Redis or Redis Sentinel).
2. Configure the Go backend with a secondary `REDIS_URL_REPLICA` for read-only operations
   (session lookup, rate-limit reads).
3. All writes (rate-limit increments, session creation) go to the primary.
4. Monitor `ratelimit_failopen_total` metric — if it spikes, Redis is degraded.

## Phase 4: Sharding by Organization (6–18 months)

### When to Shard

Shard when any of these are true:
- Single organization generates > 50% of total database write traffic.
- PostgreSQL instance exceeds 16 vCPU / 64 GB RAM and vertical scaling is cost-prohibitive.
- Data residency laws require country-specific database placement (e.g., Kenyan school data
  must remain in Kenya).
- Total database size exceeds 1 TB.

### Sharding Strategy

**Shard key:** `organization_id`

All tables have `organization_id` (directly or via composite FK). Route queries by
`organization_id` hash to the appropriate shard.

| Shard | Organization Range | Location |
|-------|-------------------|----------|
| Shard 1 | org_id hash 0–33% | Region A |
| Shard 2 | org_id hash 33–66% | Region B |
| Shard 3 | org_id hash 66–100% | Region C |

### Implementation Steps

1. Add a `shard_id` column (or derive from `organization_id` hash) to all org-scoped tables.
2. Create a shard routing service that maps `organization_id` → shard connection string.
3. Modify the Go backend to route database operations through the shard router.
4. Migrate existing data: create new shards, copy data per organization, cut over traffic.
5. Cross-shard queries are not supported — each org's data lives on exactly one shard.

### Limitations

- Complex operational overhead (backups, migrations, failover per shard).
- No cross-organization reporting or global search.
- Adding a new shard requires rebalancing.

## Phase 5: Multi-Region Deployment (12–24 months)

### Rationale

Required when:
- Users are geographically distributed (e.g., Kenya + Rwanda + Tanzania + Uganda schools).
- Data residency requires in-country data storage.
- Disaster recovery RTO < 4 hours requires a hot standby in another region.

### Architecture

| Component | Primary Region | Secondary Region |
|-----------|---------------|------------------|
| Frontend | Vercel (edge) | Vercel (edge) |
| Backend | Render Region A | Render Region B |
| PostgreSQL | Primary (Region A) | Read replica (Region B) |
| Redis | Primary (Region A) | Replica (Region B) |

### Traffic Routing

- DNS-based failover or global load balancer routes users to the nearest region.
- Writes always go to the primary region (PostgreSQL primary).
- Reads can be served from the secondary region's read replica.

### Limitations

- PostgreSQL cross-region replication lag can be significant (100+ ms).
- Write latency for users in the secondary region is higher (must call primary region).
- Increased operational complexity.

## Decision Matrix

| Scenario | Recommended Approach | Timeline |
|----------|---------------------|----------|
| < 100 schools, single country | Single PG + single Redis | Current |
| 100–500 schools, read-heavy | Read replica + PgBouncer | 0–3 months |
| 500+ schools, write-heavy | Shard by organization | 6–18 months |
| Multi-country, data residency | Multi-region | 12–24 months |
| Redis downtime concerns | Redis replication + failover | 3–6 months |

## Links

- `docs/capacity-planning.md` — Concrete scaling thresholds and triggers
- `docs/adr/0002-multi-tenancy-model.md` — Multi-tenancy model (sharding key is `organization_id`)
- `docs/adr/0021-backup-disaster-recovery.md` — Backup and DR strategy
- `docs/deployment.md` — Production deployment overview