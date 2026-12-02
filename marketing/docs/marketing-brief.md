# Somotracker — Marketing brief & feature copy

## 1. Product positioning

**Somotracker** is the attendance and learner-welfare operating system for Kenyan schools.

It replaces paper registers with fast, reliable digital attendance taken once per day per stream — present, absent, late, or excused — paired with learner-welfare early warnings that surface at-risk students (absence, illness, term-time mobility, illness) before they fall behind.

The product is purpose-built for the Kenyan school context: pre-configured education systems, levels, grading bands, subjects, and terms aligned to the Competency-Based Curriculum (CBC); secure password-free email OTP login; per-school data isolation with role-based access; and class/term/learner-level attendance reporting.

## 2. Target audience

| Segment | Role | Primary job-to-be-done |
|---|---|---|
| School administrators / headteachers | Proprietors, heads, bursars | Get accurate, auditable daily attendance across all streams; spot chronic absenteeism early |
| Teachers | Class and subject teachers | Mark daily attendance quickly in a workflow that matches the paper register they already use |
| School owners (multi-stream / multi-branch) | Directors | Isolate data per school; role-based access so staff only see their own streams |
| Education administrators | Sub-county / zone education officers | View term-level attendance trends and learner welfare flags across schools |

## 3. Tone of voice

- **Clear, not clever.** Teachers and heads are time-poor; lead with the outcome, not the feature.
- **Local.** Speak to Kenyan realities (CBC, paper registers, term-time absence, pastoralist mobility) without jargon.
- **Trust-first.** This is student data and child privacy — emphasize security (OTP, HttpOnly/Secure cookies, rate limiting, per-school isolation) and reliability.
- **Calm, not urgent.** No scarcity tactics, no countdown timers, no fake social proof.

## 4. Feature copy

### Daily attendance, per stream
**Headline:** Daily attendance that matches the register teachers already use.

Teachers mark attendance once per day per stream — present, absent, late, or excused. One row per student per day prevents double entry, and the workflow mirrors the paper register so there's no learning curve.

### Kenyan curriculum, configured in minutes
**Headline:** CBC-ready school setup, out of the box.

Pre-configured education systems, levels, grading bands, subjects, and terms aligned to the Kenyan school system. Set up your academic year, terms, and grading scale without starting from a blank slate.

### Learner welfare early warnings
**Headline:** Spot at-risk learners before they fall behind.

Record welfare concerns alongside attendance. Absence, illness, and term-time mobility patterns surface as early-warning signals to support progression decisions and safeguarding.

### Password-free, secure access
**Headline:** Secure sign-in without passwords.

Email-based OTP authentication — no passwords to forget or reset. Session cookies are HttpOnly and Secure, with rate limiting and bot protection on every endpoint, plus role-based access control.

### Per-school data isolation
**Headline:** Every school's data stays its own.

Multi-tenancy by design. Teachers see only their streams; administrators see only their school. Role-based access keeps learner data where it belongs.

### Class, term & learner reporting
**Headline:** Attendance reports by class, term, and learner.

Attendance percentages are computed on demand — no stored aggregates to go stale. Query trends by stream, term, or individual learner to spot chronic absenteeism early.

## 5. How it works (3 steps)

1. **Set up your school** — Add your school, academic year, terms, grading bands, and subjects.
2. **Invite your teachers** — Staff sign in with email OTP and get role-based access to their streams.
3. **Track attendance & welfare** — Teachers mark daily attendance per stream; administrators view reports by class, term, and learner.

## 6. Messaging hierarchy

| Level | Message |
|---|---|
| Hero H1 | Attendance and welfare tracking, built for Kenyan schools. |
| Hero sub | Replace paper registers with fast, reliable daily attendance per stream — plus learner welfare early warnings. Secure OTP login, per-school data isolation, and CBC-ready configuration. |
| Primary CTA | Set up your school |
| Secondary CTA | Sign in |
| Proof claim | No pricing on this page (intentional — pricing is handled separately). |

## 7. What to avoid (per brief)

- **No pricing section** — pricing is intentionally off this page.
- **No fabricated testimonials or logos** — we don't have public customers yet; do not invent school names or quotes.
- **No scarcity/urgency tactics** — no countdowns, "limited spots," or "only X schools left."
- **No hardcoded brand colors** — use semantic Tailwind tokens only.
