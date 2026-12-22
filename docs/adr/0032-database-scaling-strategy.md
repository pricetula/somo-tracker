# ADR-0032: Database Scaling Strategy

## Metadata

| Field | Value |
|-------|-------|
| id | ADR-0032 |
| title | Database Scaling Strategy |
| status | proposed |
| date | 2026-12-22 |
| author | engineering |
| deciders | backend, platform |
| relates_to | ADR-0002, ADR-0021, ADR-0029, SPEC-019 |

## Status

proposed

## Context

Somotracker's database design uses schema-level multi-tenancy with `organization_id` on every
resource and composite foreign keys to prevent cross-organization data leaks. The current
architecture runs on a single PostgreSQL 18 instance and single Redis 7 instance.

As the system grows beyond a small number of schools, the following scaling ceilings emerge:

1. **Unbounded table growth**: `attendance_records` (one row per student per day) and
   `assessment_results` grow linearly with students × days × assessments. At 100 schools with
   500 students each, this produces ~9.5M attendance rows and ~10M assessment result rows per
   year. Unpartitioned tables at this size degrade query performance on daily attendance
   lookups and result entry screens.

2. **Read-heavy SPA polling**: The frontend polls `GET /api/v1/auth/session` every 1–5 minutes
   per browser tab, plus dashboard reads. All reads currently hit the write-primary instance,
   creating unnecessary load.

3. **Connection exhaustion**: Each backend replica opens its own PostgreSQL connection pool.
   With 10+ replicas, `max_connections` on the primary can be exhausted without PgBouncer or
   connection pooling.

4. **Noisy neighbor risk**: A single school running heavy report queries can slow down all
   schools sharing the same instance. No per-organization resource governance exists.

5. **Data residency**: Kenyan, Rwandan, Tanzanian, and Ugandan schools may require student data
   to remain in-country per local data protection laws. A single-region deployment cannot
   satisfy this.

## Decision

Adopt a phased database scaling strategy:

### Phase 1: Query Optimization & Indexing (0–3 months)

Add targeted indexes and composite indexes for common access patterns:

| Table | Index | Rationale |
|-------|-------|-----------|
| `attendance_records` | `(class_id, attendance_date)` | Daily class attendance lookups |
| `attendance_records` | `(student_id, attendance_date DESC)` | Student attendance history for report cards |
| `assessment_results` | `(assessment_id, student_id) INCLUDE (score, grade, entered_at)` | Result entry and review screens |
| `enrollments` | `(student_id, class_id) WHERE status = 'active'` | Active enrollment queries |
| `sessions` | `(expires_at, revoked_at) WHERE revoked_at IS NULL` | Session cleanup and validation |

### Phase 2: Table Partitioning (3–6 months)

Partition the two fastest-growing tables:

- **`attendance_records`**: Range partition by `attendance_date` (monthly partitions).
  Old partitions can be detached and archived to cheaper storage after the retention period.
- **`assessment_results`**: Range partition by `academic_year_id` or `date_assessed`
  (yearly partitions aligned to academic years).

Partitioning enables:
- Partition pruning for date-scoped queries (daily attendance, term results).
- Faster archival (detach old partition instead of row-by-row DELETE).
- Independent vacuum/analyze per partition.

### Phase 3: Connection Pooling & Read Replicas (3–6 months)

1. Deploy **PgBouncer** in front of PostgreSQL in `transaction` pooling mode.
2. Add a **read replica** in the same region as the primary.
3. Route read-only service methods (session checks, dashboard data, list endpoints) to the
   read replica; mutations stay on the primary.
4. Monitor replication lag — if lag > 5 seconds, reads may return stale data (acceptable for
   session checks, not for assessment entry).

### Phase 4: Sharding by Organization (6–18 months)

Shard when any of these are true:
- Single organization generates > 50% of total write traffic.
- PostgreSQL instance exceeds 16 vCPU / 64 GB RAM and vertical scaling is cost-prohibitive.
- Data residency laws require country-specific database placement.
- Total database size exceeds 1 TB.

Shard key: `organization_id` hash. Each shard is an independent PostgreSQL instance. Cross-org
queries are not supported (by design — ADR-0002 enforces org isolation).

### Phase 5: Multi-Region Deployment (12–24 months)

Deploy PostgreSQL primary in the primary region with read replicas in secondary regions for
disaster recovery and data residency. Writes always go to the primary region.

## Alternatives Considered

| Alternative | Pros | Cons | Why rejected |
|-------------|------|------|--------------|
| No scaling strategy | Simplest | Hits ceiling at ~200 schools; no path forward | Rejected — need a documented path |
| Shard immediately | Strong isolation from day 1 | Operational complexity before needed; no cross-org reporting | Rejected — premature optimization |
| Read replica only | Helps read load | Does not solve write throughput or storage limits | Rejected — partial solution |
| Chosen phased approach | Incremental investment; each phase solves a concrete problem | Requires discipline to execute phases in order | Accepted |

## Consequences

### Positive

- Clear path from single-instance to multi-shard, multi-region architecture.
- Partitioning enables efficient archival of old attendance and assessment data.
- Read replicas reduce load on the primary for SPA polling and dashboard reads.
- Sharding by `organization_id` aligns with the existing multi-tenancy model.

### Negative

- Partitioning adds operational complexity (partition maintenance, archival jobs).
- Read replicas introduce replication lag — stale reads possible.
- Sharding eliminates cross-organization reporting and global search.

### Neutral / Risks

- Partition key choice (`attendance_date` vs `school_id`) affects which queries benefit from
  pruning. Monthly partitions on `attendance_date` chosen as the most common access pattern.
- Sharding requires rebalancing when adding new shards.
- Application-layer read/write routing must be carefully implemented to avoid sending writes
  to replicas.

## Links

- Multi-tenancy: `docs/adr/0002-multi-tenancy-model.md`
- Backup & DR: `docs/adr/0021-backup-disaster-recovery.md`
- Capacity planning: `docs/capacity-planning.md`
- Scaling strategy: `docs/scaling-strategy.md`
- Backend production contract: `docs/specs/019-backend-production-contract.md`