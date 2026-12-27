# ADR-0030: Efficient Listing and Filtering Patterns

## Metadata

| Field      | Value                                     |
| ---------- | ----------------------------------------- |
| id         | ADR-0030                                  |
| title      | Efficient Listing and Filtering Patterns  |
| status     | accepted                                  |
| date       | 2026-12-27                                |
| author     | backend, frontend                         |
| deciders   | backend, frontend                         |
| relates_to | ADR-0027 (Reusable Server-Driven DataTable)|

## Status

accepted

## Context

Somotracker lists records across many resources (students, teachers, classes, subjects, etc.) via server-driven DataTable components. The initial implementation (ADR-0027) used offset-based pagination (`LIMIT/OFFSET`), B-tree indexes only on foreign keys, and plain-text `ILIKE '%...%'` search. As datasets grow, these patterns degrade:

1. **OFFSET pagination** forces PostgreSQL to scan and discard all preceding rows on every page request — cost grows linearly with page depth.
2. **Leading-wildcard ILIKE** (`ILIKE '%text%'`) cannot use a standard B-tree index; PostgreSQL performs a sequential scan on every search request.
3. **Missing composite indexes** mean filter + sort combinations require multiple index scans or heap fetches.

We need documented, repeatable patterns for efficient listing and filtering across all resources.

## Decision

We will standardize on the following patterns for all list endpoints:

### 1. Cursor-based (keyset) pagination as the default

Use row-value comparison instead of `OFFSET`:

```sql
WHERE (created_at, id) > ($cursor_created_at, $cursor_id)
ORDER BY created_at DESC, id DESC
LIMIT $limit
```

**Why:** Keyset pagination is O(1) per page regardless of depth — the index seek jumps directly to the cursor position without scanning discarded rows. OFFSET pagination is O(n) with page depth.

**When to use:** Any list endpoint with deterministic ordering (default `created_at DESC, id DESC`).

**When offset is acceptable:** Endpoints where users sort by non-default columns (e.g. `full_name`, `admission_number`). Keyset pagination only works efficiently for the primary sort column; for secondary sorts, fall back to offset but cap offset at 1,000,000 (existing validator limit).

### 2. Composite indexes for filter + sort patterns

Create composite covering indexes matching the most common query pattern:

```sql
-- Students list: school_id + deleted_at + status (equality filters)
CREATE INDEX idx_students_school_deleted_status
    ON students (school_id, deleted_at, status)
    WHERE deleted_at IS NULL;

-- Students default sort: school_id + deleted_at + created_at DESC
CREATE INDEX idx_students_school_deleted_created
    ON students (school_id, deleted_at, created_at DESC)
    WHERE deleted_at IS NULL;

-- Subjects list: school_id + education_level_id
CREATE INDEX idx_school_subjects_school_level
    ON school_subjects (school_id, education_level_id);
```

**Rule:** Column order matters — equality columns first, then the sort column. Add partial `WHERE` clauses when the query always filters on them (e.g. `deleted_at IS NULL`, `is_active = TRUE`).

### 3. GIN trigram indexes for substring/ILIKE search

Enable `pg_trgm` and create GIN indexes for free-text search columns:

```sql
CREATE EXTENSION IF NOT EXISTS "pg_trgm";

CREATE INDEX idx_students_full_name_trgm
    ON students USING GIN (full_name gin_trgm_ops);

CREATE INDEX idx_students_admission_number_trgm
    ON students USING GIN (admission_number gin_trgm_ops);
```

**Why:** Standard B-tree indexes cannot support `ILIKE '%text%'` (leading wildcard). GIN trigram indexes make substring/ILIKE searches indexable instead of sequential scans.

**Apply to:** Any column searched via `ILIKE '%...%'` or `LIKE '%...%'` (names, codes, email, admission numbers, etc.).

### 4. Backend filter implementation pattern

Every list endpoint should accept and validate filter query parameters:

| Parameter | Type | Example | Validation |
|-----------|------|---------|------------|
| `search` | string | `?search=john` | ILIKE on searchable columns |
| `sort` | string | `?sort=full_name` | Whitelist against allowed columns |
| `order` | string | `?order=desc` | Must be `asc` or `desc` |
| Resource filters | string/repeated | `?status=active&status=inactive` | Validate against allowed values |

**Backend flow:**

```
Handler: parse + validate query params
  → Service: pass params to store, fetch limit+1 for hasMore
  → Store: sqlc query with parameterized WHERE/ORDER BY
  → SQL: dynamic WHERE via ($param = '' OR column = value) pattern
```

**SQL pattern for optional filters:**

```sql
WHERE ($2::text = '' OR s.full_name ILIKE '%' || $2 || '%')
  AND ($3::text = '' OR s.status = ANY(string_to_array($3, ',')))
```

This keeps the query plan stable (sqlc static prepared statements) while allowing optional filters. Empty string means "no filter".

### 5. Cursor encoding

Encode the cursor as base64 for safe URL transport:

```
format: base64("created_at_rfc3339_nano|uuid")
example: base64("2026-12-27T10:00:00.000000000Z|0192...")
```

The cursor is opaque to the frontend. The backend decodes it into the row-value comparison parameters.

### 6. Response contract

All list responses should return:

```json
{
  "data": [...],
  "limit": 20,
  "offset": 0,
  "next_cursor": "opaque-base64-cursor-or-null",
  "has_more": true
}
```

- `next_cursor` is null when there are no more records.
- Exact totals are not required (avoid expensive `COUNT(*)` queries).
- Fetch `limit + 1` rows to determine `has_more`, then trim to `limit`.

## Implementation checklist for new list endpoints

When adding filter + pagination support to a resource list endpoint:

1. **SQL query** (`store/queries/{resource}.sql`):
   - Add `search` parameter with `ILIKE '%' || $n || '%'` pattern
   - Add filter parameters with `($n = '' OR column = value)` pattern
   - Add `sort`/`order` with `CASE WHEN` dynamic ordering (or keyset row-value for default sort)
   - Add cursor-based query variant using `(col1, col2) > ($cursor1, $cursor2)`

2. **sqlc regeneration**: Run `make generate-sqlc` to regenerate Go types and query functions.

3. **Store layer**: Add cursor-based method alongside existing offset method; update `StoreInterface`.

4. **Service layer**: Accept cursor params; choose keyset vs offset based on sort column; fetch `limit + 1`; encode/decode cursor via base64.

5. **Handler layer**: Parse `cursor`, `search`, `sort`, `order`, and resource filters; validate sort against whitelist; add swagger `@Param` annotations.

6. **Indexes**: Add migration(s) with:
   - Composite index for filter + sort columns (equality columns first).
   - GIN trigram indexes on ILIKE-searched columns.
   - Partial `WHERE` clauses matching query filters.

7. **Swagger**: Run `make generate-swag` to regenerate OpenAPI docs.

8. **Frontend types**: Run `make generate-frontend-types` to regenerate `api.ts`.

9. **Frontend API**: Update `list{Resource}` to pass `cursor`, `search`, `sorting`, `filters`; map `next_cursor`/`has_more` from response.

10. **Tests**: Update mock store expectations and service tests for new signatures.

## Files changed in this implementation

| File | Change |
|------|--------|
| `migrations/00000000000025_add_listing_indexes.sql` | `pg_trgm` extension, `students.status`, composite indexes, GIN trigram indexes |
| `migrations/00000000000026_add_subject_listing_indexes.sql` | Composite + GIN trigram indexes on `school_subjects` |
| `backend/internal/students/store/queries/students.sql` | Added `ListStudentsCursor` keyset query |
| `backend/internal/students/store/store.go` | Added `ListStudentsCursor` |
| `backend/internal/students/store/store_interface.go` | Added `ListStudentsCursor` to interface |
| `backend/internal/students/service/service.go` | Cursor encode/decode, keyset vs offset selection |
| `backend/internal/students/handler/handler.go` | Cursor parsing, swagger `@Param cursor` |
| `frontend/src/features/students/api/students.api.ts` | Pass `cursor` param, map `next_cursor`/`has_more` |

## Performance expectations

| Query pattern | Before | After |
|---------------|--------|-------|
| First page, default sort | ~O(n) index scan | ~O(1) index seek |
| Page 50, limit 20 | Scans ~1,000 rows | Scans 20 rows |
| `ILIKE '%john%'` on 50k students | Sequential scan | GIN trigram index scan |
| Filter + sort combined | Multiple index scans | Single composite index scan |

## Alternatives considered

| Alternative | Why rejected |
|-------------|--------------|
| Exact `COUNT(*)` for total | Expensive on large tables; not required by frontend |
| Multi-column sorting | Cursor logic becomes complex; single-column sufficient initially |
| Generic advanced filter builder | Not needed initially; resource-defined filters suffice |
| Client-side filtering | Defeats server-driven architecture; loads all data upfront |
| Traditional page-number pagination | Less efficient than cursor pagination for large datasets |

## Links

- Data Table Component: `docs/adr/0027-data-table-component.md`
- Multi-tenancy model: `docs/adr/0002-multi-tenancy-model.md`
