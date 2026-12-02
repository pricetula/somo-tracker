# Somotracker — Marketing Research Brief (desk-research only)

## Context
- **Product:** Somotracker — school attendance and learner-welfare system for Kenyan schools.
- **Stage:** Pre-launch / still in development. No real customers yet.
- **Marketing site:** Astro, deployed to Cloudflare (source in `marketing/`).
- **Constraint:** No pricing section yet. No fabricated testimonials/logos. No scarcity/urgency tactics.
- **Constraint:** No user interviews possible right now. This brief relies on desk research + product codebase inference.

## What the product does (from codebase)
Source reviewed: `backend/migrations/`, `backend/internal/education/`, `docs/adr/0012-attendance-tracking.md`.

- Daily attendance recorded once per day per stream (present / absent / late / excused). One row per student per day.
- Pre-configured Kenyan CBC structure: education systems, levels, grading bands, subjects, terms, academic years.
- Schools set up academic year → terms → grading bands → subjects.
- Teachers sign in with email OTP (no passwords). Role-based access: teachers see only their streams; admins see only their school.
- Per-school data isolation (multi-tenancy by design).
- Attendance reports computable by class, term, and learner. Welfare flags can be recorded alongside attendance.
- Tech: Go Fiber backend, Postgres 18, Redis, Next.js frontend, Astro marketing site.

## Inferred primary audience
**Kenyan headteachers / school owners** at CBC primary and junior secondary schools.
- Overwhelmed by paper registers.
- Worried about learner absenteeism and drop-out risk.
- Skeptical of complex “school ERP” software that needs IT staff or weeks to set up.
- Handle children’s data, so trust/privacy matters.

**Secondary audience:** Class teachers.
- Need to mark attendance in under a minute.
- No password resets, no complex UI.
- Workflow must match the paper register they already use.

## Inferred competitive gap
Most school management systems are generic ERPs (fees, timetable, library, transport) with complex setup and desktop-first UIs. Somotracker’s inferred gap:
- Attendance + welfare first (not a bloated ERP).
- CBC-ready out of the box (levels, subjects, grading bands, terms pre-configured).
- Password-free email OTP login.
- Set up in minutes, no IT required.
- Per-school data isolation by design.

## Messaging house (draft)

| Element | Copy |
|---|---|
| Category | Attendance & learner welfare for Kenyan schools |
| Target | Headteachers and teachers in CBC primary & junior secondary schools |
| One-line promise | Replace paper registers with fast daily attendance per stream — plus early warnings for at-risk learners. |
| Proof points | CBC-ready subjects, levels, grading bands & terms · Password-free email OTP login · Per-school data isolation · Reports by class, term, and learner |
| Primary CTA | Set up your school |
| Secondary CTA | Sign in |
| Avoid | Pricing, fake testimonials, fake logos, scarcity tactics, ERP jargon |

## Full page copy (ready to paste into Astro)

### Hero
**Headline:** Attendance and welfare tracking, built for Kenyan schools.

**Sub-headline:** Replace paper registers with fast, reliable daily attendance per stream — present, absent, late, or excused. Add learner-welfare early warnings, secure email login, per-school data isolation, and CBC-ready setup in minutes.

**CTA 1 (primary):** Set up your school  
**CTA 2 (secondary):** Sign in

**“What you get” checklist:**
- Daily attendance per stream — present, absent, late, excused
- Learner-welfare early warnings for at-risk students
- CBC-ready education systems, grading bands, subjects, terms
- Password-free email login with role-based access

### Features section
**Heading:** Everything a school needs to track attendance and welfare  
**Deck:** Built around the Kenyan school day — daily attendance per stream, learner-welfare flags, CBC-ready configuration, and secure access — so teachers can teach and administrators can act.

1. **Daily attendance, per stream** — Teachers mark attendance once per day per stream — present, absent, late, or excused. Matches the paper register workflow; no learning curve. One row per student per day prevents double entry.
2. **CBC-ready school setup** — Pre-configured education systems, levels, grading bands, subjects, and terms aligned to the Kenyan school system. Set up your academic year, terms, and grading scale in minutes — no blank-slate setup.
3. **Learner-welfare early warnings** — Record welfare concerns alongside attendance. Absence, illness, and term-time mobility patterns surface as early-warning signals to support progression decisions and safeguarding at-risk learners.
4. **Password-free, secure access** — Email-based login with a one-time code — no passwords to forget or reset. Secure session cookies with rate limiting on every endpoint. Role-based access keeps data in the right hands.
5. **Per-school data isolation** — Multi-tenancy by design. Teachers see only their streams; administrators see only their school. Learner data stays isolated where it belongs.
6. **Reports by class, term, and learner** — Attendance percentages computed on demand — no stale stored aggregates. Query trends by stream, term, or individual learner to spot chronic absenteeism early.

### How it works section
**Heading:** From setup to your first register in three steps

1. **Set up your school** — Add your school, academic year, terms, grading bands, and subjects. Everything is pre-configured for the Kenyan school system.
2. **Invite your teachers** — Staff sign in with a one-time code sent to their email — no passwords. They get role-based access to their own streams only.
3. **Track attendance & welfare** — Teachers mark daily attendance per stream in under a minute. Administrators view reports by class, term, and learner — with welfare flags on at-risk students.

### Final CTA (no pricing)
**Headline:** Ready to digitize your school’s attendance?  
**Body:** Set up your school, invite your teachers, and take your first digital register today.  
**Button:** Set up your school  
**Optional trust line:** Pricing coming soon. Join early to set up your school.

## UI recommendations (existing Astro site)
- Keep the semantic Tailwind design tokens; no hardcoded colors.
- Features: use `md:grid-cols-2 lg:grid-cols-3` for breathing room.
- Hero: put the “What you get” checklist immediately under the sub-headline so a visitor sees the offer in one scroll.
- Footer: minimal — logo, Features / How it works links, Sign in, copyright. No fake “trusted by” logos.

## Suggested handoff to ChatGPT / Claude (with web search)

Copy-paste this prompt into your preferred LLM that has web search:

> I am building a marketing landing page for Somotracker, a pre-launch school attendance and learner-welfare system for Kenyan schools (CBC curriculum).
>
> Product facts:
> - Daily attendance per stream (present / absent / late / excused), one row per student per day.
> - Pre-configured Kenyan CBC: education systems, levels, grading bands, subjects, terms, academic years.
> - Email OTP login (no passwords), role-based access, per-school data isolation.
> - Attendance reports by class, term, learner; welfare flags recordable alongside attendance.
> - No pricing on the page yet. No fake testimonials or logos. No scarcity tactics.
> - Target: Kenyan headteachers and class teachers at primary/junior secondary schools.
>
> Please do web research and return:
> 1. 5–7 real competitor school management systems used in Kenya/East Africa (names, pricing models if public, core features, typical weaknesses from app-store or social reviews).
> 2. A competitive positioning map showing where Somotracker differs (focus on attendance + welfare first, CBC-ready, minutes to set up, password-free).
> 3. A revised messaging house (category, target, one-line promise, 4 proof points, primary/secondary CTA).
> 4. Full homepage copy: hero headline, sub-headline, “what you get” bullets, 6 feature cards (headline + 2–3 sentences each), 3-step “how it works,” final CTA without pricing.
> 5. Suggested SEO keywords and meta title/description for a Kenyan school attendance product.
>
> Use Kenyan school terminology (stream, term, CBC, headteacher, register, learner). Do not invent customer quotes or pricing.

## Next steps
1. Run the LLM prompt above to get competitor intel and refined copy.
2. Paste the refined copy into the existing Astro sections in `marketing/src/components/sections/`.
3. Optionally add an email waitlist form to the final CTA (Astro server action or static form endpoint).
4. Create feature branch → PR to `develop` → PR `develop` to `main` (triggers Cloudflare deploy).

## Files already in repo
- `marketing/src/pages/index.astro` — landing page composition
- `marketing/src/components/shared/nav.astro` + `footer.astro`
- `marketing/src/components/sections/Hero.astro`, `Features.astro`, `HowItWorks.astro`, `CTA.astro`
- `marketing/docs/marketing-brief.md` — earlier brief (superseded by this document if desk research is preferred)
