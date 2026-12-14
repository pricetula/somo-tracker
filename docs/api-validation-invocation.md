# API Validation Invocation Rules

## Overview

This document defines when and how to use request validation in the Somotracker
backend API. All mutating endpoints (POST/PUT/PATCH/DELETE) must validate
incoming request bodies before processing. Read-only endpoints (GET) should
validate query parameters when applicable.

## Validation Layers

### Layer 1: Content-Type Middleware (automatic)

The `validation.ContentTypeMiddleware` is registered on the auth route group
(`backend/internal/auth/handler/handler.go:RegisterRoutes`). It validates:

- **Content-Type header**: Mutating requests must use `application/json`
- **Body presence**: Mutating requests must have a non-empty body
- **Body validity**: The body must be valid JSON

This middleware runs before the handler and returns `400 INVALID_REQUEST`
if any check fails. It is a safety net — handlers should not rely on it
alone.

### Layer 2: Field-Level Validation (handler responsibility)

Every handler must call `h.validator.BindAndValidate(c, &req)` to validate
the request body against the Go struct's validation tags. This checks:

- Required fields are present
- Field types are correct (email, UUID, numeric, etc.)
- Field constraints (min, max, len, oneof, etc.)
- Custom validation logic

## When to Validate

| Endpoint Type | Content-Type Middleware | Field-Level Validation |
|---------------|------------------------|------------------------|
| POST /api/v1/auth/* | ✅ Automatic | ✅ Handler must call |
| PUT /api/v1/* | ✅ Automatic | ✅ Handler must call |
| PATCH /api/v1/* | ✅ Automatic | ✅ Handler must call |
| DELETE /api/v1/* | ✅ Automatic | ✅ Handler must call |
| GET /api/v1/* | ❌ Not applied | ⚠️ Query params if applicable |

## How to Use

### 1. Define a Request DTO with Validation Tags

```go
type RequestOTPRequest struct {
    Email          string       `json:"email" validate:"required,email,max=254"`
    TurnstileToken string       `json:"turnstile_token,omitempty" validate:"omitempty,max=2048"`
    PowSolution    *PowSolution `json:"pow_solution,omitempty" validate:"omitempty"`
    HoneypotField  string       `json:"honeypot_field,omitempty"`
}
```

### 2. Call BindAndValidate in the Handler

```go
func (h *Handler) RequestOTP(c fiber.Ctx) error {
    var req RequestOTPRequest
    if err := h.validator.BindAndValidate(c, &req); err != nil {
        return err // Returns canonical 400 INVALID_REQUEST with field errors
    }
    // Proceed with business logic
    ...
}
```

### 3. Validate Path Parameters

```go
userID, err := h.validator.UUIDParam(c, "userId")
if err != nil {
    return err
}
```

### 4. Validate Pagination

```go
page, err := h.validator.Pagination(c, 20, 100)
if err != nil {
    return err
}
```

### 5. Validate Date Ranges

```go
if err := validation.DateRange(start, end); err != nil {
    return err
}
```

## Validation Tags Reference

| Tag | Description | Example |
|-----|-------------|---------|
| `required` | Field must be present and non-zero | `email validate:"required"` |
| `email` | Must be a valid email address | `email validate:"required,email"` |
| `uuid` | Must be a valid UUID | `id validate:"required,uuid"` |
| `numeric` | Must contain only digits | `code validate:"required,len=6,numeric"` |
| `len=N` | Must be exactly N characters | `code validate:"len=6"` |
| `min=N` | Must be at least N | `name validate:"min=1"` |
| `max=N` | Must be at most N | `name validate:"max=255"` |
| `oneof=X,Y` | Must be one of listed values | `role validate:"oneof=admin teacher viewer"` |
| `omitempty` | Field may be empty | `token validate:"omitempty,max=2048"` |

## Error Response

Validation failures return the canonical error envelope:

```json
{
  "code": "invalid_request",
  "message": "request validation failed",
  "errors": {
    "email": ["is required"],
    "turnstile_token": ["is required"]
  },
  "request_id": "abc123",
  "details": {}
}
```

## Do's and Don'ts

### Do

- Call `BindAndValidate` at the top of every mutating handler
- Validate all user-provided input (body, query params, path params)
- Use `validate:"required"` for mandatory fields
- Use `validate:"email"` for email fields
- Use `validate:"uuid"` for UUID fields
- Return validation errors immediately (don't proceed with invalid input)

### Don't

- Skip validation for "simple" endpoints
- Trust client-provided data without validation
- Use `validate:""` (no tags) on fields that should be validated
- Duplicate validation logic across handlers

## Examples

### Complete Handler Example

```go
func (h *Handler) Onboard(c fiber.Ctx) error {
    var req OnboardRequest
    if err := h.validator.BindAndValidate(c, &req); err != nil {
        return err
    }

    // All fields are now validated:
    // - organization_name: required, max 255
    // - school_name: required, max 255
    // - user_name: required, max 255
    // - country_id: required, uuid
    // - education_system_id: required, uuid

    sessionToken := c.Cookies(h.sessionCookieName)
    // ... proceed with business logic
}
```

### Invalid Handler Example (DO NOT DO)

```go
func (h *Handler) BadExample(c fiber.Ctx) error {
    var req SomeRequest
    // NO validation call - body is trusted without checks
    if err := c.Bind().Body(&req); err != nil {
        return err
    }
    // Proceed with unvalidated data - BAD PRACTICE
    ...
}
```

## Related Documents

| Document | Description |
|----------|-------------|
| `docs/adr/0029-rate-limiting-and-abuse-resistance.md` | Rate limiting strategy |
| `docs/specs/019-backend-production-contract.md` | Backend production contract |
| `backend/internal/platform/validation/validator.go` | Validator implementation |
| `backend/internal/platform/validation/middleware.go` | Content-Type middleware |
