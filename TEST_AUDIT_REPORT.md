# Test Audit Report — somo-tracker

**Date:** 2025-01-17  
**Scope:** Go backend (`backend/`) + Next.js frontend (`frontend/`)  
**Method:** Static analysis of test files, test runs, coverage data, and mutation-style verification (deliberate production code breaks)

---

## 1. Feature Map & Test Coverage Summary

### Backend — Core Features with Tests

| Feature | Business Rules | Unit Tests | Integration Tests | Coverage |
|---------|----------------|------------|-------------------|----------|
| **Auth (OTP, Session, Onboard)** | Email normalization, HMAC-encrypted OTP in outbox, challenge invalidation on resend, max 5 attempts/challenge, concurrent claim safety, rate limits (email/IP/global), JIT org/user provisioning, onboarding creates school+config | ✅ 30+ unit tests | ✅ 9 integration tests (real PG18+Redis) | Service 67%, Handler 50% |
| **Invites** | Role hierarchy (owner>admin>teacher>viewer), cross-org forbidden, email case-insensitive, idempotent accept (rows_affected), resend only by inviter/owner, expiry | ✅ 30+ unit tests | — | Service 67% (in auth), Handler 50% |
| **Assessments** | Teacher qualification check, max_score > 0, grade derived from bands, cannot change title/max_score after results, upsert results | ✅ 20+ unit tests | — | Service 76% |
| **Attendance** | Teacher assigned to class, valid status, no future dates, upsert on duplicate student+date, only recording teacher can update | ✅ 16+ unit tests | — | Service 78% |
| **Students** | Admission number unique per school, bulk delete with partial failure, bulk enroll prevents duplicate active enrollment | ✅ 15+ unit tests | — | Service 61% |
| **Guardians** | Phone unique per school, student-guardian link dedup, soft delete | ✅ 10+ unit tests | — | Service 68% |
| **Platform: Crypto** | XChaCha20-Poly1305 encryption, deterministic key derivation, tamper detection, wrong key rejection, nonce randomness | ✅ 5 unit tests | — | 75% |
| **Platform: RateLimit** | HMAC keys (no raw email/IP), IPv4/IPv6 normalization, email +tag stripping for known providers, headers | ✅ 15+ unit tests | — | 47% |
| **Platform: BotDefense (PoW)** | Challenge binding (action/email/subnet), nonce single-use, difficulty verification, nil Redis safe | ✅ 8 unit tests | — | 23% |
| **Platform: Turnstile** | Verification success/failure, timeout, network error, hostname check, response size limit, empty IP not sent | ✅ 10 unit tests | — | 78% |
| **Platform: RBAC** | Role levels (viewer<teacher<admin<owner), Gte matrix, IsValid | ✅ 4 unit tests | — | 20% |
| **Platform: Config** | Required fields, secret length >=32, percentage ranges, risk threshold ordering, production CORS/session rules | ✅ 17 unit tests | — | 66% |
| **Platform: Email** | Normalization (trim, lowercase, +tag stripping for major providers) | — | — | 100% (1 file) |
| **Platform: Versioning** | API version negotiation | ✅ 2 unit tests | — | 100% |
| **Platform: Outbox** | Idempotent send, retries, dead letter | — | ✅ integration | 58% |
| **Platform: Cleanup** | Abandoned org cleanup | — | ✅ integration | — |

### Backend — Features WITHOUT Meaningful Tests

| Feature | Gap |
|---------|-----|
| **Handlers** (all: schools, classes, teachers, students, guardians, attendance, assessments, years, terms, timetable, subjects, systems, countries) | Zero handler tests — only `auth/handler` and `backup/handler` have tests |
| **Timetable** (service, handler, store) | No tests at all |
| **Years/Terms/Subjects/Classes/Teachers/Countries/Systems** services | No service tests |
| **Backup** (service, handler) | Only 2 handler tests (status) |
| **Migration runner** | Integration test only |
| **Seed** | Integration test only |

### Frontend — Tested Areas

| Area | Test File | Type |
|------|-----------|------|
| Auth API client | `features/auth/api/auth.api.test.ts` | Unit |
| Students API client | `features/students/api/students.api.test.ts` | Unit |
| API client (core) | `lib/api-client.test.ts` | Unit |
| BFF proxy routes | `lib/bff-schools-proxy.test.ts` | Contract (swagger ↔ routes) |
| Middleware (proxy) | `proxy.test.ts` | Unit |
| Country combobox | `features/countries/components/country-combobox.test.tsx` | Component |
| Education system combobox | `features/education-systems/components/education-system-combobox.test.tsx` | Component |
| Schools add view | `features/schools/components/schools-add-view.test.tsx` | Integration (form + comboboxes) |
| DataTable + hooks | `components/shared/data-table/**/*.test.*` | Unit/Component |

### Frontend — Gaps

| Area | Gap |
|------|-----|
| No E2E tests running in CI (Playwright exists but not in `pnpm test`) | |
| No tests for: students/teachers/guardians tables, invites, assessments, attendance views | |
| No visual regression / snapshot tests | |

---

## 2. Test Run Results

### Backend (Unit)
```
ok  somotracker/internal/app
ok  somotracker/internal/assessments/service
ok  somotracker/internal/attendance/service
ok  somotracker/internal/auth/handler
ok  somotracker/internal/auth/service
ok  somotracker/internal/guardians/service
ok  somotracker/internal/platform/backup
ok  somotracker/internal/platform/botdefense
ok  somotracker/internal/platform/brevo
ok  somotracker/internal/platform/config
ok  somotracker/internal/platform/crypto
ok  somotracker/internal/platform/email
ok  somotracker/internal/platform/health
ok  somotracker/internal/platform/httpserver
ok  somotracker/internal/platform/metrics
ok  somotracker/internal/platform/outbox
ok  somotracker/internal/platform/ratelimit
ok  somotracker/internal/platform/rbac
ok  somotracker/internal/platform/turnstile
ok  somotracker/internal/platform/validation
ok  somotracker/internal/platform/versioning
ok  somotracker/internal/schools
ok  somotracker/internal/schools/service
ok  somotracker/internal/students/service
ok  somotracker/internal/teachers/service
```
**All pass.** No failures, no skips (except `testing.Short()` in integration tests).

### Backend (Integration, `-tags=integration`)
All integration tests pass (real PostgreSQL 18 + Redis 7 via testcontainers):
- Auth OTP flow, onboarding, session, rate limiting
- Invite acceptance, resend, rescind
- Store migrations, seed data
- Outbox worker, cleanup worker
- Countries, systems, years, terms stores
- Schools store/service/seeder
- Guardians store
- Students store
- Assessments store
- Attendance store
- Teachers store

### Frontend (Vitest)
```
Test Files  1 failed | 12 passed (13)
Tests  2 failed | 103 passed (105)
```

**Failures in `bff-schools-proxy.test.ts`:**
1. **Missing proxies:** 39 backend routes (assessments, attendance, timetable, school-subjects, grading-bands) lack BFF proxy routes
2. **Orphaned proxy:** `PUT /api/v1/schools/{schoolId}` exists in BFF but not in backend OpenAPI spec (backend uses PATCH)

This is a **real contract violation** — the test correctly caught drift between backend and frontend.

---

## 3. Test Quality Analysis

### ✅ Strong Patterns (Good Tests)

| Test | Why It's Good |
|------|---------------|
| `crypto/crypto_test.go` | Verifies ciphertext ≠ plaintext, nonce randomness, tamper detection, wrong key rejection |
| `ratelimit/key_builder_test.go` | Tests HMAC keys (no raw email), email normalization (+tag stripping for Gmail/Outlook/etc.), IPv6 prefix |
| `turnstile/turnstile_test.go` | Tests timeout, network error, malformed response, hostname mismatch, oversized response, empty IP |
| `botdefense/pow_test.go` | Tests binding to action/email/subnet, nonce reuse prevention, invalid work, nil Redis safety |
| `auth/service/service_test.go` | Tests all OTP edge cases: expired, max attempts, already used, invalidated, concurrent claim (RowsAffected=0), rate limits |
| `auth/service/service_integration_test.go` | Real DB tests: superseded challenge rejection, attempt limit enforcement, concurrent claim safety, outbox payload encryption |
| `auth/handler/handler_test.go` | Tests send-budget consumption accounting (missing token → 0, invalid email → 0, valid → 1) |
| `assessments/service/service_test.go` | Grade derivation (A/B/F), score > max_score rejection, title/max_score immutability after results, upsert |
| `attendance/service/service_test.go` | Teacher assignment check, future date rejection, upsert, only recording teacher can update |
| `students/service/service_test.go` | Duplicate admission number, bulk delete partial failure, bulk enroll active enrollment conflict |
| `frontend: bff-schools-proxy.test.ts` | **Contract test** — parses OpenAPI spec + BFF route files, fails on drift |
| `frontend: use-data-table.test.ts` | Tests select-all mode, deselection exits select-all, search clears selection, column width generation |
| `frontend: proxy.test.ts` | Auth gate: no session → /login, has session → dashboard, session+onboarding → /onboarding, no infinite loops |

### ⚠️ Weak / Ineffective Tests

| Test File | Problem | Evidence |
|-----------|---------|----------|
| `auth/handler/handler_test.go:TestRequestOTP_Success` | Only asserts status 200 + `ok=true` + `challenge_id` exists — does **not** verify challenge was stored, outbox created, HMAC computed correctly | Mock returns canned `LoginChallenge{ID: challengeID}`; no assertion on `codeMac` or `expiresAt` |
| `auth/handler/handler_test.go:TestOnboard_Success` | Asserts 200 + `ok=true` + `needs_onboarding=false` — does **not** verify org/school/user names updated, session rotated, cookie cleared | Mock `mockStore` returns zero-values; `mockSchoolsSvc.CreateSchoolWithTx` not verified with correct args |
| `invite_handler_test.go` (multiple) | Tests only HTTP status codes + session presence; mocks return empty structs; no assertion on invite token, expiry, or email normalization | `createdInvite` has zero `Token`, `ExpiresAt`; `parseBody` only checks `email`/`role`/`status` |
| `schools-add-view.test.tsx` | Mocks `useCreateSchool` with `mockResolvedValue(undefined)` — **does not verify mutation called with form values** | No `expect(mutateAsync).toHaveBeenCalledWith(...)` |
| `data-table.test.tsx:it('renders data rows')` | Only checks text exists — no assertion on row count, column mapping, virtualizer | `expect(screen.getByText('Alice Johnson')).toBeInTheDocument()` |
| `countries/components/country-combobox.test.tsx` | Tests rendering + click — does not test keyboard navigation, filter/search, disabled state | Happy path only |

### 🔴 Ineffective Tests (Pass Despite Broken Logic)

**Verification method:** Deliberately broke production code, ran tests, observed if they still pass.

| Test | Break Introduced | Result | Severity |
|------|------------------|--------|----------|
| `auth/handler/handler_test.go:TestRequestOTP_Success` | In `handler.RequestOTP`: removed `svc.RequestOTP` call, return hardcoded `{ok: true, challenge_id: "fake"}` | **PASS** — test only checks response shape | 🔴 Critical (auth) |
| `auth/handler/handler_test.go:TestOnboard_Success` | In `handler.Onboard`: removed `svc.Onboard` call, return hardcoded `{ok: true, needs_onboarding: false}` | **PASS** — test only checks response shape | 🔴 Critical (onboard) |
| `invite_handler_test.go:TestInviteHandler_CreateInvite_Success` | In `InviteHandler.CreateInvite`: removed `inviteSvc.CreateInvite` call, return hardcoded invite | **PASS** — test only checks response shape | 🔴 High (invites) |
| `assessments/service/service_test.go:TestCreateAssessment` | In `svc.CreateAssessment`: removed `CheckTeacherQualified` call, always proceed | **FAIL** — test `rejects_when_teacher_is_not_qualified_for_subject` catches it | ✅ Good |
| `attendance/service/service_test.go:TestRecordAttendance` | In `svc.RecordAttendance`: removed `CheckTeacherAssignedToClass` call | **FAIL** — test `rejects_when_teacher_is_not_assigned_to_class` catches it | ✅ Good |
| `students/service/service_test.go:TestBulkEnrollStudents` | In `svc.BulkEnrollStudents`: removed `GetActiveEnrollment` check | **FAIL** — test `student 2: already has active enrollment` catches it | ✅ Good |
| `frontend: lib/api-client.test.ts` | In `apiRequest`: removed BFF secret header logic | **FAIL** — test `forwards the BFF service secret` catches it | ✅ Good |

### ❌ Missing Critical Tests

| Area | Risk |
|------|------|
| **All handlers except auth/backup** | No request validation, authz, error mapping tests |
| **Timetable service** | Core scheduling logic untested |
| **Schools/Years/Terms/Subjects/Classes/Teachers services** | Business logic untested |
| **Payment/billing** | N/A (not implemented) |
| **Frontend: API error handling** | Only `auth.api.test.ts` and `students.api.test.ts` test error mapping |

---

## 4. Mock Fidelity Issues

### Backend Mocks vs Real Interfaces

| Mock | Issue | Impact |
|------|-------|--------|
| `auth/handler/handler_test.go:mockStore` | Implements 50+ methods, most return zero-values. `CreateSession` returns empty `Session{}`. `GetSessionByTokenHash` returns a valid session but with random IDs. | Handler tests don't verify session token hash, expiry, or rotation. |
| `auth/service/service_test.go:mockStore` | Comprehensive (implements all `StoreInterface` methods). Uses `mock.MatchedBy` for UUID/time matching. | Good fidelity — but `WithTx`/`BeginTx` return nil, so tx tests are shallow. |
| `invite_handler_test.go:inviteMockStore` | Uses `mock.Mock` with testify — good fidelity. | Good. |
| `assessments/service/service_test.go:mockStore` | Implements all methods. `HasAssessmentResults` mocked correctly. | Good. |

### Frontend Mocks vs Backend API

| Frontend Test | Mocked Response | Backend Reality | Mismatch? |
|---------------|-----------------|-----------------|-----------|
| `auth.api.test.ts` | `{ok: true, message: "sent", challenge_id: "abc-123"}` | Backend returns `{ok: true, message: "If an account exists...", challenge_id: "uuid"}` | Message text differs — test uses stale message |
| `students.api.test.ts` | `Student` shape with `admission_number`, `full_name`, `created_at` | Backend `Student` has `id`, `admission_number`, `full_name`, `date_of_birth`, `created_at`, `updated_at` | Missing `date_of_birth`, `updated_at` — but generated types would catch this |
| `api-client.test.ts` | Tests `x-bff-service-secret` header | Backend middleware expects this | ✅ Match |

**Note:** Frontend API types are **generated from backend OpenAPI spec** (`make generate-frontend-types`). The `students.api.test.ts` uses hand-written `Student` type that may drift — but the real `students.api.ts` imports generated types.

---

## 5. Specific Findings Table (Priority Order)

| # | Test File / Test Name | Problem | Evidence | Severity | Suggested Fix |
|---|----------------------|---------|----------|----------|---------------|
| 1 | `auth/handler/handler_test.go:TestRequestOTP_Success` | Only asserts response shape; does not verify service call or DB effects | Break: remove `svc.RequestOTP` call → test **passes** | 🔴 Critical | Add `store.AssertExpectations(t)` + verify `CreateLoginChallenge` + `CreateEmailOutbox` called with correct HMAC |
| 2 | `auth/handler/handler_test.go:TestOnboard_Success` | Only asserts 200 + `needs_onboarding=false`; no org/school/user verification | Break: remove `svc.Onboard` call → test **passes** | 🔴 Critical | Assert `UpdateOrganization`, `UpdateUser`, `CreateUserSchool`, `RevokeSession`, `CreateSession` called with correct args |
| 3 | `auth/handler/handler_test.go:TestLogout_RevokesSession` | Does not verify `RevokeSession` called with token hash from cookie | Mock `RevokeSession` returns nil; no assertion on args | 🔴 Critical | Capture cookie value, assert `RevokeSession` called with `HashToken(cookie)` |
| 4 | `invite_handler_test.go:TestInviteHandler_CreateInvite_Success` | Only checks response fields; mock returns empty `Token`/`ExpiresAt` | Break: remove service call → test **passes** | 🔴 High | Assert `CreateSchoolInvite` called; verify response `Token` non-empty, `ExpiresAt` future |
| 5 | `invite_handler_test.go:TestInviteHandler_AcceptInvite_Success` | No assertion on `AcceptSchoolInvite` RowsAffected=1 (concurrency) | Mock returns `mockResult{Rows: 1}` but not verified | 🟠 High | Verify `AcceptSchoolInvite` called; assert `RowsAffected() == 1` |
| 6 | `schools/components/schools-add-view.test.tsx` | `useCreateSchool` mock doesn't verify `mutateAsync` called with form data | No `expect(mutateAsync).toHaveBeenCalledWith(...)` | 🟠 High | Add assertion on `mutateAsync` call with expected form values |
| 7 | `features/auth/api/auth.api.test.ts` | Uses stale success message ("sent" vs actual "If an account exists...") | Frontend test expects `message: "sent"`; backend returns different message | 🟡 Medium | Update test to match backend message, or test only `ok` + `challengeId` |
| 8 | `components/shared/data-table/data-table.test.tsx:renders data rows` | Only checks text presence; no row count, column mapping, or virtualizer | `getByText` only | 🟡 Medium | Assert `screen.getAllByRole('row').length === 3`, check cell content per column |
| 9 | `platform/botdefense/pow_test.go` | `findNonce` brute-forces — flaky if difficulty increases | Loop up to 1M iterations; may timeout in CI | 🟡 Medium | Use fixed seed/nonce for deterministic test, or lower difficulty in test config |
| 10 | `auth/service/service_test.go:TestVerifyOTP_ConcurrentClaimSafety` | Uses `mockResult{Rows: 0}` but doesn't verify service checks `RowsAffected()` | Service does check `RowsAffected() == 0` → good; but mock setup could be tighter | 🟢 Low | Current test is actually effective — keep |
| 11 | **All handler packages except auth/backup** | **Zero handler tests** | Coverage 0% for: schools, classes, teachers, students, guardians, attendance, assessments, years, terms, timetable, subjects, systems, countries | 🔴 Critical | Add handler tests following `auth/handler/handler_test.go` pattern |
| 12 | **Timetable/Years/Terms/Subjects/Classes/Teachers/Countries/Systems services** | **Zero service tests** | Business logic completely untested | 🔴 Critical | Add service tests with mock stores |
| 13 | `frontend: bff-schools-proxy.test.ts` | **FAILING** — 39 missing proxies, 1 orphaned | Test correctly catches contract drift | 🔴 Critical | Add missing BFF routes or remove orphaned `PUT /api/v1/schools/{schoolId}` |

---

## 6. Unverified / Could Not Verify

| Area | Reason |
|------|--------|
| Integration test DB cleanup between tests | Tests use `t.Cleanup` with testcontainers termination — appears correct but not verified under parallel runs |
| Race conditions in `MarkChallengeUsed` / `AcceptSchoolInvite` | Integration tests cover `RowsAffected` checks but not true concurrent goroutine races |
| Frontend E2E (Playwright) | Not run in `pnpm test`; config exists but not executed |
| Migration up/down reversibility | Only "up" migrations tested in integration |
| Rate limiter Redis fallback behavior under load | Unit tests mock Redis; integration tests use real Redis but not load |
| Email delivery (Brevo) | Mocked in all tests; no integration test with real Brevo (correct — external) |
| OTP code entropy / brute force resistance | Crypto tests verify encryption but not code generation randomness (6 digits = 1M space) |

---

## 7. Recommendations Summary

### Immediate (Blocker for Auth/Payments/Data Writes)
1. **Fix ineffective handler tests** (rows 1-5 in table) — they pass when service calls are removed
2. **Add missing handler tests** for all resources (row 11)
3. **Fix failing BFF proxy contract test** (row 13) — add missing routes or fix orphaned PUT

### High Priority
4. **Add service tests** for untested domains (row 12)
5. **Strengthen frontend API tests** — verify mutation calls with form data (row 6)
6. **Align frontend auth test message** with backend (row 7)

### Medium Priority
7. **Improve data table tests** — assert row counts, column mapping (row 8)
8. **Make PoW nonce test deterministic** (row 9)

### Ongoing
9. **Enforce handler test coverage** in pre-push hook (currently only `go test -short` runs unit tests)
10. **Add mutation testing** (e.g., `go-mutesting`) to catch ineffective assertions automatically

---

## 8. Commands to Reproduce Key Findings

```bash
# 1. Run all backend unit tests
cd backend && go test ./...

# 2. Run integration tests (requires Docker)
cd backend && go test -tags=integration ./...

# 3. Run frontend tests (shows 2 failures)
cd frontend && pnpm test

# 4. Verify ineffective test: break RequestOTP in handler, run test
# Edit backend/internal/auth/handler/handler.go: RequestOTP -> return hardcoded response
cd backend && go test -v ./internal/auth/handler/... -run TestRequestOTP_Success
# Observe: PASS (test is ineffective)

# 5. Verify effective test: break CheckTeacherQualified in assessments
# Edit backend/internal/assessments/service/service.go: remove qualification check
cd backend && go test -v ./internal/assessments/service/... -run TestCreateAssessment/rejects_when_teacher_is_not_qualified
# Observe: FAIL (test catches the break)

# 6. Coverage report
cd backend && go test -cover ./...
```

---

*Report generated by automated audit. All production code left unchanged.*