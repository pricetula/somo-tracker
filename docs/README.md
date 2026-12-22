# Documentation Guide

## Purpose

This directory contains architecture decisions, feature specifications, operational guides, and
implementation reviews for Somotracker.

## Source-of-truth order

When two documents conflict, resolve them in this order:

1. The applicable `AGENTS.md` contract.
2. `docs/specs/019-backend-production-contract.md` for the backend production contracts it
   explicitly covers.
3. Accepted ADRs in `docs/adr/`.
4. Approved specifications in `docs/specs/`.
5. Operational guides in this directory.
6. Draft specifications, which are non-normative implementation notes.
7. Review documents, which track remediation status rather than define desired behavior.

A document marked `proposed` is not an accepted architecture decision. A document marked `draft` is
not an approved feature specification. Operational guides must describe the current deployed system;
target-state behavior belongs in an accepted ADR or approved specification.

## Backend remediation baseline

`docs/specs/019-backend-production-contract.md` is the approved target contract for the findings in
`docs/reviews/backend-implementation-review.md`.

The review records the current implementation gap. The remediation contract defines the desired
behavior. A finding is closed only after implementation and its required regression test pass.

### Canonical backend documents

| Area | Document |
|---|---|
| Backend remediation baseline | `docs/specs/019-backend-production-contract.md` |
| New developer orientation | `docs/architecture-overview.md` — how the app works (layers, request lifecycle, folder tour) |
| Authentication architecture | `docs/adr/0001-authentication-architecture.md` |
| Multi-tenancy | `docs/adr/0002-multi-tenancy-model.md` |
| Session management | `docs/adr/0003-session-management.md` |
| Email outbox | `docs/adr/0004-email-outbox-delivery.md` |
| Rate limiting | `docs/adr/0029-rate-limiting-and-abuse-resistance.md` |
| Education configuration and seeding | `docs/adr/0020-education-configuration-migrations-seeding.md` |
| Observability | `docs/adr/0022-observability.md` |
| RBAC scope | `docs/adr/0019-rbac-authorization.md` |
| Session concurrency | `docs/adr/0025-session-concurrency.md` |
| Session-scoped school resolution | `docs/adr/0028-school-id-resolved-from-session.md` |
| Database scaling strategy | `docs/adr/0032-database-scaling-strategy.md` |
| Timetable & scheduling module | `docs/adr/0033-timetable-scheduling-module.md` |
| Report cards & transcripts | `docs/adr/0034-report-cards-transcripts.md` |
| Student promotion & year-end workflow | `docs/adr/0035-student-promotion-workflow.md` |

## Status vocabulary

### ADRs

- `proposed` — under discussion; not normative.
- `accepted` — approved architecture decision.
- `superseded` — retained for history and replaced by another ADR.

### Specifications

- `draft` — implementation notes under development; not normative.
- `approved` — agreed feature behavior.
- `superseded` — retained for history and replaced by another specification.

### Reviews

A review is a point-in-time assessment. Line references and findings must be revalidated after
code changes. Do not close a finding based only on a diff.

## Writing rules

- Use one stable identifier per ADR and specification. Filenames and metadata identifiers must
  match.
- State whether a document describes the current implementation or a target state.
- Never document security controls as active before their implementation and regression tests
  exist.
- Keep operational configuration examples synchronized with `docs/secrets.md` and the applicable
  `AGENTS.md` file.
- Never commit real secrets. Examples use placeholders only.
- Regenerate Swagger and frontend API types when endpoint paths or response types change.

## Known historical naming corrections

- The detailed accepted rate-limiting decision was previously stored under
  `docs/adr/0001-rate-limiting-strategy.md` while its body identified itself as ADR-0002. It is
  now `docs/adr/0029-rate-limiting-and-abuse-resistance.md` with the ID ADR-0029.
- The education configuration specification previously duplicated SPEC-002 with the OTP
  verification specification. It is now `docs/specs/006-education-system-configuration.md` with
  the ID SPEC-006.

## Feature specification index

Specifications in `docs/specs/` are organized by domain. All role specs use the shared RBAC
model defined in `ADR-0019` and `ADR-0031`.

### Authentication & onboarding

| ID | Document | Status |
|----|----------|--------|
| SPEC-001 | `docs/specs/001-auth-otp-request.md` | draft |
| SPEC-002 | `docs/specs/002-auth-otp-verify.md` | draft |
| SPEC-003 | `docs/specs/003-auth-onboard.md` | draft |
| SPEC-004 | `docs/specs/004-auth-session.md` | draft |
| SPEC-005 | `docs/specs/005-auth-logout.md` | draft |

### User roles & RBAC

| ID | Document | Status |
|----|----------|--------|
| SPEC-034 | `docs/specs/034-owner-role.md` | draft |
| SPEC-035 | `docs/specs/035-admin-role.md` | draft |
| SPEC-036 | `docs/specs/036-teacher-role.md` | draft |
| SPEC-037 | `docs/specs/037-viewer-role.md` | draft |
| SPEC-038 | `docs/specs/038-guardian-role.md` | draft |

### Student & academic records

| ID | Document | Status |
|----|----------|--------|
| SPEC-041 | `docs/specs/041-students-management.md` | draft |
| SPEC-042 | `docs/specs/042-teachers-management.md` | draft |
| SPEC-043 | `docs/specs/043-classes-streams.md` | draft |
| SPEC-044 | `docs/specs/044-academic-years-terms.md` | draft |
| SPEC-045 | `docs/specs/045-subjects-curriculum.md` | draft |

### Assessment, grading & attendance

| ID | Document | Status |
|----|----------|--------|
| SPEC-046 | `docs/specs/046-assessments-grading.md` | draft |
| SPEC-047 | `docs/specs/047-attendance-tracking.md` | draft |

### Guardians & configuration

| ID | Document | Status |
|----|----------|--------|
| SPEC-048 | `docs/specs/048-guardians.md` | draft |
| SPEC-049 | `docs/specs/049-school-configuration.md` | draft |
| SPEC-050 | `docs/specs/050-dashboard.md` | draft |

### Deferred (future release)

| ID | Document | Status | Reason |
|----|----------|--------|--------|
| SPEC-051 | `docs/specs/051-report-cards.md` | draft | Deferred per ADR-0016 |
| SPEC-052 | `docs/specs/052-fees-payments.md` | draft | Deferred per ADR-0018 |

### Timetable, Report Cards & Promotion

| ID | Document | Status |
|----|----------|--------|
| SPEC-053 | `docs/specs/053-timetable-scheduling.md` | draft |
| SPEC-054 | `docs/specs/054-report-cards.md` | draft |
| SPEC-055 | `docs/specs/055-student-promotion.md` | draft |

### Infrastructure & operations

| ID | Document | Status |
|----|----------|--------|
| SPEC-006 | `docs/specs/006-education-system-configuration.md` | proposed |
| SPEC-010 | `docs/specs/010-ratelimit-phase0-trust-boundary.md` | draft |
| SPEC-011 | `docs/specs/011-ratelimit-phase1-core-limiter.md` | draft |
| SPEC-012 | `docs/specs/012-ratelimit-phase2-otp-hardening.md` | draft |
| SPEC-013 | `docs/specs/013-ratelimit-phase3-bot-defense.md` | draft |
| SPEC-014 | `docs/specs/014-ratelimit-phase4-global-middleware-observability.md` | draft |
| SPEC-015 | `docs/specs/015-ratelimit-api-contract.md` | draft |
| SPEC-016 | `docs/specs/016-ratelimit-config-reference.md` | draft |
| SPEC-017 | `docs/specs/017-ratelimit-test-plan.md` | draft |
| SPEC-018 | `docs/specs/018-ratelimit-runbook.md` | draft |
| SPEC-019 | `docs/specs/019-backend-production-contract.md` | approved |
| SPEC-029 | `docs/specs/029-list-school-invites.md` | draft |
| SPEC-030 | `docs/specs/030-invite-expired-transition.md` | draft |
| SPEC-031 | `docs/specs/031-resend-school-invite.md` | draft |
| SPEC-032 | `docs/specs/032-accept-invite-response.md` | draft |
| SPEC-033 | `docs/specs/033-redis-cache-invalidation.md` | draft |

### Operational Guides

| Document | Purpose |
|----------|---------|
| `docs/capacity-planning.md` | When and how to scale infrastructure (triggers, instance sizing, Brevo upgrade) |
| `docs/data-retention.md` | Data retention periods, deletion process, GDPR/COPPA compliance |
| `docs/frontend-architecture.md` | Frontend architecture, BFF proxy, feature slices, generated API types |
| `docs/monitoring-alerting.md` | Prometheus metrics, alert thresholds, dashboards, incident runbooks |
| `docs/scaling-strategy.md` | Long-term scaling path (read replicas, sharding, multi-region) |
| `docs/security-compliance.md` | Security controls, compliance obligations (GDPR, COPPA, Kenya DPA) |
| `docs/api-deprecation.md` | API versioning, deprecation process, sunset policy |

### Runbooks

| Document | Purpose |
|----------|---------|
| `docs/runbooks/backup-restore.md` | PostgreSQL backup, PITR restore, single-org restore procedures |
| `docs/runbooks/incident-response.md` | Incident severity levels, response procedures, communication templates |

### Related Documents

- `docs/auth-flow.md` — Detailed OTP signup/signin/onboarding flow
- `docs/bff-proxy.md` — BFF route mapping and cookie forwarding
- `docs/security.md` — Security overview and threat model
- `docs/local-dev.md` — Local development runbook
- `docs/deployment.md` — Production deployment overview
- `docs/secrets.md` — Env var reference
- `AGENTS.md` — Agent/contract rules (config, testing, git workflow)
