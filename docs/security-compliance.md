# Security & Compliance

## Purpose

Defines Somotracker's security posture, compliance obligations, and the controls in place to
protect school data, particularly child and student data. Supports ADR-0017 (Data Protection &
Child Privacy, proposed).

## Authentication & Session Security

### OTP-Based Authentication

| Control | Implementation | Status |
|---------|---------------|--------|
| Email-based OTP | 6-digit code, HMAC-SHA256 stored | Implemented |
| OTP lifetime | 10 minutes max TTL | Implemented |
| Single-use OTP | Invalidated after verification | Implemented |
| Constant-time comparison | `crypto/subtle.ConstantTimeCompare` | Implemented |
| Enumeration resistance | Same response whether email exists | Implemented |
| Turnstile bot protection | Cloudflare Turnstile, server-side verified | Implemented |
| Rate limiting on OTP | Per-email, per-IP, per-global budget | Implemented |
| Rate limiting on verify | Per-challenge, per-email, per-IP | Implemented |

### Session Management

| Control | Implementation | Status |
|---------|---------------|--------|
| Opaque session token | 256-bit random value | Implemented |
| Token hash storage | SHA-256 hash in database | Implemented |
| HttpOnly cookie | JavaScript cannot access | Implemented |
| SameSite=Lax | CSRF protection | Implemented |
| Secure flag (production) | HTTPS only via `__Host-` prefix | Implemented |
| Session duration | 30 min (new users), 30 days (existing) | Implemented |
| Session revocation on logout | Token revoked in database | Implemented (BACKEND-009) |
| Session revalidation | User/org/school active status checked | Implemented (BACKEND-012) |

## Authorization

| Control | Implementation | Status |
|---------|---------------|--------|
| Multi-tenancy | Schema-level `organization_id` isolation | Implemented (ADR-0002) |
| Composite FKs | Prevents cross-org data access | Implemented (migration 00000000000013) |
| RBAC roles | owner, admin, teacher, viewer | Stored only (ADR-0019) |
| RBAC enforcement | **Not enforced** — deferred to post-MVP | Not implemented |
| Active school scope | Session stores `active_school_id` | Implemented |

> **Warning:** RBAC is not enforced in MVP. Any authenticated user with a valid session and
> active school assignment can perform all actions within that school. Do not use in production
> environments requiring differentiated staff permissions until RBAC enforcement is implemented.

## Data Protection

### PII Handling

| Data | Protection | Status |
|------|-----------|--------|
| Email addresses | Normalized, HMAC'd in logs and Redis keys | Implemented (BACKEND-019) |
| OTP codes | HMAC-SHA256, never plaintext | Implemented |
| Session tokens | SHA-256 hashed before storage | Implemented |
| Student names | Stored plaintext (necessary for operations) | Implemented |
| Guardian contact info | Stored plaintext (necessary for operations) | Implemented |
| Date of birth | Stored, informational only | Implemented |

### Logging

- Raw email addresses never appear in log statements (replaced with HMAC log ID).
- Rate-limit Redis keys use HMAC'd email, never raw email.
- IP addresses normalized (/32 IPv4, /64 IPv6) in rate-limit keys.
- Error codes logged server-side only; never returned to client in detail.

## Network Security

### CORS

| Control | Implementation | Status |
|---------|---------------|--------|
| Allowed origins | `CORS_ORIGINS` config (frontend only) | Implemented |
| Credentials | Enabled when origins specified | Implemented |
| Wildcard | Only when `CORS_ORIGINS` is empty | Implemented |

### BFF Trust Boundary

| Control | Implementation | Status |
|---------|---------------|--------|
| BFF service secret | `BFF_SERVICE_SECRET` required on all API requests | Implemented |
| Trusted BFF CIDRs | Optional `TRUSTED_BFF_CIDRS` restriction | Configured |
| Client IP extraction | Via `TRUSTED_PROXY_HOPS` from `X-Forwarded-For` | Implemented |
| Exempt paths | `/healthz`, `/readyz`, `/livez`, `/metrics` | Implemented |

### Transport Security

| Control | Implementation | Status |
|---------|---------------|--------|
| HTTPS (production) | `__Host-` cookie prefix enforces HTTPS | Implemented |
| TLS | Managed by Vercel (frontend) and Render (backend) | Implemented |
| HSTS | Not configured | Not implemented |

## Compliance Obligations

### GDPR (General Data Protection Regulation)

Applies if Somotracker processes data of EU/EEA residents. Current status:

| Requirement | Status | Notes |
|-------------|--------|-------|
| Lawful basis for processing | Partial | Consent records table exists |
| Right to access | Not implemented | No data export endpoint |
| Right to rectification | Partial | Schools can edit student/teacher data |
| Right to erasure | Not implemented | No deletion endpoint |
| Right to data portability | Not implemented | No export endpoint |
| Right to object | Not implemented | No objection handling |
| Data breach notification | Not implemented | No breach detection process |
| Data protection impact assessment | Not done | Required for child data |
| Data processing register | Not done | Required |

### COPPA (Children's Online Privacy Protection Act)

Applies if Somotracker collects data from children under 13 in the US. Current status:

| Requirement | Status | Notes |
|-------------|--------|-------|
| Parental consent | Not implemented | Guardian consent flow pending |
| Direct notice to parents | Not implemented | No parent notification |
| Data retention limits | Partially implemented | Retention policy defined (docs/data-retention.md) |
| No unnecessary data collection | Implemented | Only essential data collected |

### Kenya Data Protection Act, 2019

Applies to Kenyan school data. Current status:

| Requirement | Status | Notes |
|-------------|--------|-------|
| Data minimization | Implemented | Only essential data collected |
| Purpose limitation | Implemented | Data used only for school operations |
| Security safeguards | Implemented | Encryption at rest (PG), in transit (TLS) |
| Breach notification | Not implemented | No breach detection process |
| Data protection officer | Not designated | No DPO appointed |

### Rwanda, Tanzania, Uganda

Similar data protection laws apply. Somotracker's table-driven education configuration
(SPEC-006) supports per-country configuration but compliance validation is pending per country.

## Implementation Gaps

The following must be implemented before Somotracker can claim compliance with major
regulations:

| Gap | Regulation(s) | Priority |
|-----|---------------|----------|
| Data export endpoint | GDPR, Kenya DPA | High |
| Data deletion endpoint | GDPR, Kenya DPA, COPPA | High |
| Guardian consent flow | COPPA, GDPR | High |
| Audit logging | GDPR, all | High |
| Breach detection & notification | GDPR, all | High |
| Data protection officer designation | GDPR | Medium |
| Data processing register | GDPR | Medium |
| DPIA for child data | GDPR, COPPA | Medium |
| HSTS header | General security | Low |

## Security Review Checklist

Before each release, verify:

- [ ] No raw emails in log statements
- [ ] No raw emails in Redis keys
- [ ] All error responses use canonical envelope
- [ ] Rate-limit headers do not reveal which key triggered
- [ ] CORS origins are production domains only
- [ ] Session cookies are HttpOnly and Secure (production)
- [ ] RBAC enforcement status is documented (deferred in MVP)
- [ ] New endpoints have swagger annotations and generated frontend types
- [ ] Configuration has no fallback defaults
- [ ] Migrations are idempotent and tested

## Incident Response: Security

### Suspected Data Breach

1. Contain: Revoke affected sessions, rotate API keys.
2. Investigate: Review access logs, identify compromised data.
3. Notify: Inform affected schools and regulators per applicable law (GDPR: 72 hours).
4. Remediate: Patch vulnerability, improve monitoring.

### Suspected Rate-Limit Abuse

1. Identify: Review `ratelimit_429_total` by tier and IP/email hash.
2. Block: Add IP to temporary blocklist if attack pattern identified.
3. Adjust: Tighten rate limits via Doppler if needed.
4. Alert: Notify on-call if 429 rate > 5% over 10 minutes.

## Links

- `docs/adr/0017-data-protection-child-privacy.md` — Data protection and child privacy (proposed)
- `docs/security.md` — Security overview and threat model
- `docs/adr/0029-rate-limiting-and-abuse-resistance.md` — Rate limiting and bot defense
- `docs/data-retention.md` — Data retention periods and deletion process
- `docs/adr/0002-multi-tenancy-model.md` — Multi-tenancy and data isolation