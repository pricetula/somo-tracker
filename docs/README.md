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
