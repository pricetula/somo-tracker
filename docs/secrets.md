# Backend & Frontend Secrets Reference

All configuration is injected by **Doppler** at runtime. Nothing is read from the repo (`.env` is gitignored and contains no real values). Missing required values cause the backend to fail fast at startup — no silent fallbacks.

## Backend Environment Variables

| Variable               | Required         | Example                                                                        | Description                                           |
| ---------------------- | ---------------- | ------------------------------------------------------------------------------ | ----------------------------------------------------- |
| `APP_ENV`              | Yes              | `development`                                                                  | `development`, `test`, or `production`                |
| `LOG_LEVEL`            | Yes              | `debug`                                                                        | `debug`, `info`, `warn`, `error`                      |
| `PORT`                 | Yes              | `3030`                                                                         | HTTP port the backend listens on                      |
| `DATABASE_URL`         | Yes              | `postgres://somotracker:somotracker@postgres:5432/somotracker?sslmode=disable` | PostgreSQL connection string                          |
| `REDIS_URL`            | Yes              | `redis://redis:6379`                                                           | Redis connection string (Docker service name `redis`) |
| `BREVO_API_KEY`        | Yes              | `keys.your_brevo_key`                                                          | Brevo email provider API key                          |
| `BREVO_SENDER_EMAIL`   | Yes              | `noreply@somotracker.com`                                                      | From email address                                    |
| `BREVO_SENDER_NAME`    | Yes              | `Somotracker`                                                                  | From display name                                     |
| `EMAIL_HMAC_KEY`       | Yes              | 32-byte HMAC key                                                               | Signs OTP codes in email links                        |
| `SESSION_COOKIE_NAME`  | Yes              | `session` (dev) / `__Host-session` (prod)                                      | Session cookie name                                   |
| `TURNSTILE_ENABLED`    | Yes              | `true` / `false`                                                               | Enable Cloudflare Turnstile bot protection            |
| `TURNSTILE_SECRET_KEY` | Yes (if enabled) | `0x...`                                                                        | Turnstile secret key for server-side verification     |
| `TURNSTILE_EXPECTED_HOST` | Recommended   | `app.somotracker.com`                                                          | Expected hostname in Turnstile verification response  |
| `CORS_ORIGINS`         | Yes              | `http://localhost:3000`                                                        | Allowed CORS origins                                  |
| `BODY_LIMIT_MB`        | Yes              | `1`                                                                             | Maximum request body size in megabytes (1-100)         |
| `READ_TIMEOUT_SECONDS` | Yes              | `30`                                                                            | Maximum request read timeout in seconds (1-300)        |
| `WRITE_TIMEOUT_SECONDS`| Yes              | `30`                                                                            | Maximum response write timeout in seconds (1-300)      |
| `IDLE_TIMEOUT_SECONDS` | Yes              | `120`                                                                           | Maximum keep-alive idle timeout in seconds (1-600)     |
| `DEFAULT_PAGE_SIZE`    | Yes              | `20`                                                                            | Default number of items returned by list endpoints     |
| `MAX_PAGE_SIZE`        | Yes              | `100`                                                                           | Maximum number of items returned by list endpoints     |
| `MAX_BATCH_SIZE`       | Yes              | `100`                                                                           | Maximum number of items accepted in a bulk request     |

## Frontend Environment Variables

| Variable              | Required         | Example                 | Description                               |
| --------------------- | ---------------- | ----------------------- | ----------------------------------------- |
| `APP_URL`             | Yes              | `http://localhost:3000` | Public frontend URL                       |
| `API_URL`             | Yes              | `http://localhost:3030` | Public backend API URL                    |
| `TURNSTILE_SITE_KEY`  | Yes (if enabled) | `0x...`                 | Turnstile site key for client-side widget |
| `NODE_ENV`            | Yes              | `development`           | Node environment                          |
| `SESSION_COOKIE_NAME` | Yes              | `session`               | Must match backend                        |
| `BFF_SERVICE_SECRET` | Yes              | `local-dev-secret`      | BFF→API credential; must match backend    |
| `APP_ENV`             | Yes              | `development`           | Must match backend                        |
| `HOSTNAME`            | Yes              | `0.0.0.0`               | Hostname for Next.js                      |
| `PORT`                | Yes              | `3000`                  | Frontend port                             |

## Docker Compose Service Variables (internal, not Doppler)

| Variable            | Example       | Description            |
| ------------------- | ------------- | ---------------------- |
| `POSTGRES_DB`       | `somotracker` | Postgres database name |
| `POSTGRES_USER`     | `somotracker` | Postgres username      |
| `POSTGRES_PASSWORD` | `somotracker` | Postgres password      |

## Validation

The backend validates required values in `config.validate()` on startup. If any required variable is missing or empty, the app exits immediately with:

```
invalid configuration: missing required environment variables: DATABASE_URL, BREVO_API_KEY, ...
```

## Adding a New Secret

1. Add the variable to Doppler (development + any other environments).
2. Read it in `backend/internal/platform/config/config.go` via `firstNonEmpty("YOUR_VAR")` — **no fallback default**.
3. If it's required, add it to the `required` map in `config.validate()`.
4. Update this doc (`docs/secrets.md`).

## Troubleshooting

- `connect redis: connection refused` → `REDIS_URL` is empty or pointing at `localhost` instead of the `redis` service name.
- `missing required environment variables` → Doppler isn't injecting that variable; check your Doppler config.
- `invalid configuration` → same as above; the app won't start until all required vars are present.
