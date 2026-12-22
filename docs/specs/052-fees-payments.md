# SPEC-052: Fees & Payments (Deferred)

Endpoint: N/A (deferred to future release)

## Metadata

| Field | Value |
|-------|-------|
| id | SPEC-052 |
| title | Fees & Payments |
| status | draft |
| depends_on | specs/glossary.md, specs/034-owner-role.md, specs/035-admin-role.md, specs/038-parent-role.md, specs/041-students-management.md, ADR-0018 (fees-payments-deferred), ADR-0017 (data-protection-child-privacy) |
| api_endpoint | N/A (deferred) |
| owner | product |

## Summary

Fees and payments are **deferred to a future release** per ADR-0018. This spec documents the intended behavior so it can be implemented later without redesign. Fees management handles school fee structures (tuition, boarding, activities), invoices per student per term, payment recording, and balance tracking. Parents can view and pay invoices for their linked children (requires parent login, SPEC-038).

## Intended entities

### `fee_structures`

| Column | Type | Notes |
|--------|------|-------|
| id | UUID | Primary key |
| school_id | UUID | FK → schools.id |
| academic_year_id | UUID | FK → academic_years.id |
| grade_year_id | UUID | FK → grade_years.id |
| fee_type | TEXT | e.g. "tuition", "boarding", "activities", "exam" |
| amount | DECIMAL | |
| currency | TEXT | Default school currency |

### `fee_invoices`

| Column | Type | Notes |
|--------|------|-------|
| id | UUID | Primary key |
| student_id | UUID | FK → students.id |
| fee_structure_id | UUID | FK → fee_structures.id |
| academic_term_id | UUID | FK → academic_terms.id |
| amount_due | DECIMAL | |
| amount_paid | DECIMAL | Default 0 |
| status | TEXT | `pending`, `partial`, `paid`, `overdue` |
| due_date | DATE | |
| created_at | TIMESTAMPTZ | |

### `fee_payments`

| Column | Type | Notes |
|--------|------|-------|
| id | UUID | Primary key |
| invoice_id | UUID | FK → fee_invoices.id |
| amount | DECIMAL | |
| payment_method | TEXT | e.g. "cash", "bank_transfer", "mobile_money" |
| reference_number | TEXT | |
| paid_at | TIMESTAMPTZ | |
| recorded_by | UUID | FK → users.id |

## Intended authorization

| Action | Owner | Admin | Teacher | Viewer | Parent |
|--------|-------|-------|---------|--------|--------|
| Manage fee structures | Yes | Yes | No | No | No |
| View invoices | Yes | Yes | No | No | Linked children |
| Record payment | Yes | Yes | No | No | No |

## Intended business rules

1. **Fee structure per grade year.** Fees are defined per grade year per academic year (e.g. Grade 4 tuition differs from Grade 1).
2. **Invoice per student per term.** Each student receives an invoice for each term based on their grade year's fee structure.
3. **Balance tracking.** `amount_due - amount_paid` = outstanding balance. Status updates automatically.
4. **Parent payment.** Parents can view and pay invoices for their linked children (future release with parent login and payment integration).

## Links

- Glossary: `specs/glossary.md`
- Fees & payments deferred: `docs/adr/0018-fees-payments-deferred.md`
- Data protection: `docs/adr/0017-data-protection-child-privacy.md`
- Students management: `specs/041-students-management.md`
- Parent role: `specs/038-parent-role.md`
