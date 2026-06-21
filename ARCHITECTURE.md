# Architecture Overview

The application follows a pragmatic architecture focused on:

- Simplicity
- Maintainability
- Fast delivery
- AI-assisted development
- Production-minded design

The goal is to demonstrate sound engineering decisions without introducing unnecessary complexity.

---

## High-Level Architecture

```
Frontend (SPA)
        │
        ▼
REST API
        │
        ▼
Application Services
        │
        ▼
Repositories
        │
        ▼
SQLite
```

The system is composed of:

- Responsive Frontend
- Go REST API
- SQLite Database

---

## Monorepo Structure

```
/
├── frontend/
├── backend/
│   ├── cmd/
│   │   └── api/
│   │       └── main.go
│   ├── internal/
│   │   ├── features/
│   │   │   ├── users/        (signup, login, me)
│   │   │   ├── features/     (CRUD + listing)
│   │   │   └── votes/        (vote create)
│   │   └── platform/
│   │       ├── auth/         (jwt, bcrypt, password policy)
│   │       ├── config/       (env loading)
│   │       ├── db/           (sqlx, migrations runner, seed runner)
│   │       ├── httpapi/      (chi router, middleware)
│   │       ├── ratelimit/    (per-IP token bucket for /auth/*)
│   │       └── logging/
│   ├── migrations/
│   ├── seeds/
│   ├── Dockerfile
│   └── go.mod
│   ├── src/
│   │   ├── features/
│   │   ├── pages/
│   │   ├── components/
│   │   ├── lib/
│   │   ├── routes/
│   │   └── main.tsx
│   ├── public/
│   ├── Dockerfile
│   ├── index.html
│   ├── package.json
│   ├── pnpm-lock.yaml
│   ├── vite.config.ts
│   ├── tailwind.config.ts
│   └── tsconfig.json
├── docker-compose.yml
├── .env.example
├── PROJECT.md
├── ARCHITECTURE.md
├── DESIGN.md
├── TASKS.md
├── CLAUDE.md           (AI assistant conventions; not user-facing)
├── prompts.txt         (log of LLM prompts used during the build)
└── README.md
```

---

## Backend Architecture

### Architectural Style

The backend uses **Vertical Slice Architecture with Repository Abstractions**.

Each business capability is a self-contained feature slice. Cross-cutting platform code lives under `internal/platform`. Feature slices import from `platform`; `platform` does not import from features.

A feature slice contains:

```
feature/
  handler.go     (HTTP handlers; thin)
  service.go     (business rules; owns the Repository interface)
  repository.go  (concrete implementation, lives in the same package)
  model.go       (domain types)
  dto.go         (request/response shapes)
  service_test.go
  handler_test.go
  repository_test.go
```

The `Repository` interface is declared by the service that consumes it and implemented in the same package. This avoids an over-engineered `domain/repository` package while still allowing the service to be tested with a fake.

### Layer Rules

- Handlers do not call repositories directly.
- Services do not import `net/http` types.
- Repositories do not import feature services.
- `platform` packages may not import feature packages.

---

## Technology Stack

Dependencies are installed at the latest stable version on first project creation and are thereafter **pinned via `go.mod` / `pnpm-lock.yaml`**. Bumps are reviewed in pull requests.

### Backend

- Language: Go (latest stable, pinned in `go.mod`).
- HTTP server listens on port `3000`.
- Router: Chi.
- Database access: `sqlx` over `mattn/go-sqlite3`.
- Migrations: `golang-migrate/migrate`.
- JWT: `golang-jwt/jwt/v5` (HS256).
- Password hashing: `bcrypt` (cost 12).
- Logging: `zerolog`.
- Testing: standard `testing` package + `stretchr/testify`.
- Validation: explicit checks in services (no struct-tag validators).

### Frontend

- React with TypeScript.
- Vite dev server on port `5173`.
- TailwindCSS.
- TanStack Query for server state and optimistic updates.
- React Hook Form + Zod for the inline submission form and validation schemas.
- React Router for routing.
- pnpm for package management.
- Jest + React Testing Library for unit and smoke tests.

---

## Frontend Architecture

The frontend is:

- Mobile-first
- Responsive
- SPA (Single Page Application)

The frontend communicates exclusively through the REST API. Tokens are sent in the `Authorization: Bearer <jwt>` header. A 401 response from the API causes the client to clear the token and redirect to `/login?next=<currentPath>`.

The home page (`/`) is auth-gated. Unauthenticated visits redirect to `/login`.

---

## Domain Model

### User

Responsibilities:

- Authentication
- Ownership of Feature Requests
- Voting

Fields:

- `id` (UUIDv7, primary key)
- `name`
- `email` (UNIQUE)
- `password_hash`
- `created_at` (INTEGER, Unix seconds, UTC)

### Feature Request

Responsibilities:

- Submission
- Discovery
- Prioritization

Fields:

- `id` (UUIDv7, primary key)
- `title`
- `description`
- `author_id` (FK to `users.id`)
- `created_at` (INTEGER, Unix seconds, UTC)

No `updated_at` — feature requests are immutable. No soft delete — delete is out of scope.

### Vote

Responsibilities:

- Ranking
- Popularity
- Trending

Fields:

- `id` (UUIDv7, primary key)
- `feature_request_id` (FK to `feature_requests.id`)
- `user_id` (FK to `users.id`)
- `created_at` (INTEGER, Unix seconds, UTC)

Constraints:

- `UNIQUE (user_id, feature_request_id)` — enforces "one vote per user per feature" at the database level, preventing race conditions.

---

## Business Rules

The backend must enforce:

- Authentication required for `POST /api/v1/features`, `POST /api/v1/features/{id}/vote`, and `GET /`.
- Authentication required to read `GET /api/v1/auth/me`.
- Anonymous (`GET /api/v1/features`, `GET /api/v1/features/{id}`, `GET /health`) is allowed.
- One vote per user per feature (DB UNIQUE constraint + service-level check).
- No self-voting (service check; check is wrapped in a transaction with the vote insert).
- Title is required, 2 to 100 characters.
- Description is required, 2 to 200 characters.
- Password policy: minimum 4 characters, maximum 72 characters, at least 1 special character. Validation is performed in the auth service before hashing.
- Duplicate feature detection: a new request whose normalized title matches an existing request created within the last 30 days is rejected with `409 DUPLICATE_FEATURE_REQUEST` returning the existing request's id. The 30-day window is **inclusive**: a request created at exactly `now - 30*86400` seconds is still considered a duplicate. The predicate is `created_at >= strftime('%s','now') - 30*86400`.

---

## REST API

Base path: `/api/v1`.

All responses use JSON. Errors use the envelope defined below.

### Healthcheck

```
GET /health
```

Response 200:

```json
{ "status": "ok" }
```

Anonymous.

### Error Envelope

```json
{
  "error": {
    "code": "VALIDATION_FAILED",
    "message": "Title is required",
    "fields": { "title": "Title is required" }
  }
}
```

`code` is a stable, machine-readable string from a documented set:

- `VALIDATION_FAILED` (400)
- `UNAUTHORIZED` (401)
- `FORBIDDEN` (403)
- `NOT_FOUND` (404)
- `CONFLICT` (409)
- `DUPLICATE_FEATURE_REQUEST` (409)
- `RATE_LIMITED` (429)
- `INTERNAL` (500)

### Pagination Envelope

```json
{
  "items": [ ... ],
  "page": 1,
  "limit": 20,
  "total": 137,
  "has_more": true
}
```

---

### Authentication

#### Sign Up

```
POST /api/v1/auth/signup
```

Request:

```json
{
  "name": "Ever",
  "email": "ever@example.com",
  "password": "password!"
}
```

Response 201:

```json
{
  "token": "jwt",
  "user": { "id": "uuid", "name": "Ever", "email": "ever@example.com" }
}
```

Errors: `400 VALIDATION_FAILED`, `409 CONFLICT` (email taken).

#### Login

```
POST /api/v1/auth/login
```

Request:

```json
{
  "email": "ever@example.com",
  "password": "password!"
}
```

Response 200:

```json
{
  "token": "jwt",
  "user": { "id": "uuid", "name": "Ever", "email": "ever@example.com" }
}
```

Errors: `400 VALIDATION_FAILED`, `401 UNAUTHORIZED`.

#### Me

```
GET /api/v1/auth/me
```

Authentication required.

Response 200:

```json
{ "id": "uuid", "name": "Ever", "email": "ever@example.com" }
```

#### Logout

Frontend-only operation. The client removes the JWT from `localStorage`. No endpoint is exposed; the server is stateless. A future server-side revocation list is out of scope.

---

### Feature Requests

#### Create Feature Request

```
POST /api/v1/features
```

Authentication required.

Request:

```json
{
  "title": "Offline Downloads",
  "description": "Download playlists for flights and travel."
}
```

Response 201:

```json
{
  "id": "uuid",
  "title": "Offline Downloads",
  "description": "Download playlists for flights and travel.",
  "author": { "id": "uuid", "name": "Ever" },
  "created_at": 1718900000,
  "vote_count": 0,
  "has_voted": false
}
```

Errors: `400 VALIDATION_FAILED`, `401 UNAUTHORIZED`, `409 DUPLICATE_FEATURE_REQUEST` (returns existing id in `error.fields.id`).

#### List Feature Requests

```
GET /api/v1/features
```

Anonymous.

Query parameters:

- `q` (optional): substring search on title and description, case-insensitive.
- `sort` (optional): `newest` | `most_voted` | `trending` (default `trending`).
- `page` (optional, default 1).
- `limit` (optional, default 20, max 100).

Response 200: pagination envelope. Each item has the same shape as the create response, with `has_voted` correctly populated for the requesting user (or `false` if anonymous).

#### Get Feature Request

```
GET /api/v1/features/{id}
```

Anonymous. Exposed for external integrations and deep-linking.

Response 200: same item shape.

---

### Voting

#### Vote Feature Request

```
POST /api/v1/features/{id}/vote
```

Authentication required.

Response 200:

```json
{
  "feature_request_id": "uuid",
  "vote_count": 125,
  "has_voted": true
}
```

Errors: `401 UNAUTHORIZED`, `403 FORBIDDEN` (self-vote), `409 CONFLICT` (already voted).

The response is designed for optimistic UI: the client receives the new count without an extra read.

---

## Discovery Features

Supported capabilities: search, sorting, pagination.

### Search

Targets: `title`, `description`.

Behavior: case-insensitive substring match using `LIKE`. Empty `q` returns all rows.

SQLite: `LOWER(title) LIKE LOWER('%' || ? || '%') OR LOWER(description) LIKE LOWER('%' || ? || '%')`. The query uses an `OR` over two bound parameters.

PostgreSQL migration note: SQLite's `LIKE` is ASCII-case-insensitive by default. When porting to PostgreSQL, switch to `ILIKE` to preserve semantics. The repository implementation is the single point of change.

The `q` input is bound; it is never concatenated into SQL. Inputs are length-bounded (max 100 characters) to prevent abuse.

### Sorting

- `newest`: `ORDER BY created_at DESC, id DESC`.
- `most_voted`: `ORDER BY vote_count DESC, created_at DESC, id DESC`.
- `trending` (default): see below.

---

## Trending Strategy

Trending combines vote count with recency of last activity.

The mathematical intent (Hacker News–style gravity) is:

```
trending_score = vote_count / POWER(hours_since_last_activity + 2, 1.8)
```

SQL translation (the SQL form is the source of truth, not the pseudocode):

```sql
WITH stats AS (
  SELECT
    fr.id, fr.title, fr.description, fr.author_id, fr.created_at,
    COALESCE(v.cnt, 0)        AS vote_count,
    COALESCE(v.last_vote_at, fr.created_at) AS last_activity,
    CAST((julianday('now') - julianday(COALESCE(v.last_vote_at, fr.created_at))) * 24.0 AS REAL) AS hours_since
  FROM feature_requests fr
  LEFT JOIN (
    SELECT feature_request_id,
           COUNT(*)       AS cnt,
           MAX(created_at) AS last_vote_at
    FROM votes
    GROUP BY feature_request_id
  ) v ON v.feature_request_id = fr.id
)
SELECT
  id, title, description, author_id, created_at, vote_count,
  vote_count / POWER(hours_since + 2.0, 1.8) AS trending_score
FROM stats
ORDER BY trending_score DESC, id DESC
LIMIT ? OFFSET ?;
```

Notes:

- `hours_since_last_activity` is hours since `MAX(feature_request.created_at, last_vote_at)`.
- If a request has zero votes, `last_vote_at` is null and `last_activity = created_at`.
- All arithmetic is in UTC.
- The list endpoint remains one database round-trip: a single `WITH stats AS (...)` is followed by the `SELECT`. A separate `SELECT COUNT(*)` from `stats` is issued for pagination `total`. Two round-trips for the read path is acceptable; the trending math itself is one pass.
- Tie-breaker: `id DESC`. `id` is UUIDv7 (time-ordered), so this is a deterministic, recent-first tie-break.
- `has_voted` for the requester (or `false` if anonymous) is computed by extending the CTE with a conditional aggregate keyed on the requester `user_id` when present.

Invariant test (in TASKS Phase 5): for any two requests A and B, if A's `last_activity` is strictly more recent than B's and A's `vote_count >= B.vote_count`, then A's rank is not below B's.

---

## Database Strategy

SQLite is used for simplicity. The schema is written to be PostgreSQL-compatible:

- No SQLite-specific functions or pragmas in business queries.
- All timestamps stored as `INTEGER` (Unix seconds, UTC). Portable to `BIGINT` on PostgreSQL.
- Foreign keys declared with `ON DELETE NO ACTION` (defensive; delete is out of scope anyway).

Schema management:

- `golang-migrate` migrations in `backend/migrations`, executed on container start (fail-fast on error).
- Migrations are versioned and append-only. No destructive migrations during the assessment.

Seed data:

- A separate `seeds/` directory contains SQL files with realistic SoundFlow-themed feature requests and users.
- The seed runner executes only if the `users` table is empty.
- Seeding is idempotent: re-running on a non-empty database is a no-op.

### Indexes

- `users(email)` UNIQUE
- `feature_requests(created_at)`
- `feature_requests(author_id)`
- `votes(user_id, feature_request_id)` UNIQUE
- `votes(feature_request_id)`
- `votes(created_at)` (for the trending recency term)

### Build & Runtime Notes

- **Driver**: `github.com/mattn/go-sqlite3` (CGO).
- **`CGO_ENABLED=1`** is required at build time.
- **Base image**: `debian:bookworm-slim` (glibc) is the multi-stage target. Alpine is not used because the C toolchain for the SQLite driver is fragile on musl.
- **PRAGMAs applied on every new connection** (in `internal/platform/db`):
  - `PRAGMA foreign_keys = ON;` — enforces FK declarations; off by default in SQLite.
  - `PRAGMA journal_mode = WAL;` — concurrent reads with a single writer.
  - `PRAGMA busy_timeout = 5000;` — wait up to 5 s on writer contention.
  - `PRAGMA synchronous = NORMAL;` — durable enough for the scope, faster than `FULL`.
- A functional index `CREATE INDEX ... ON feature_requests(LOWER(TRIM(title)))` is created to support duplicate detection without a full table scan as the corpus grows.

---

## Security

### CORS

- Allowed origin (development): `http://localhost:5173`.
- Allowed methods: `GET, POST, OPTIONS`.
- Allowed headers: `Authorization, Content-Type`.
- Credentials: not used (token is in `Authorization` header, not cookies). The browser therefore does not need `Access-Control-Allow-Credentials`.

### Content-Security-Policy

The API sets the following response header on every response:

```
Content-Security-Policy: default-src 'self'; script-src 'self'; style-src 'self'; img-src 'self' data:; connect-src 'self'; frame-ancestors 'none'; base-uri 'self'
```

`connect-src 'self'` is intentional: the SPA calls the same origin (via the dev proxy in Vite). The proxy is configured in `vite.config.ts` to **keep the path and forward `/api` as-is** to the backend on port 3000 (no rewrite). The backend therefore mounts at `/api/v1`.

`style-src 'self'` only — Tailwind v3+ emits static CSS at build time and does not require `'unsafe-inline'`. Inline `<style>` tags injected at runtime are not used.

The same CSP is set on the served `index.html` (via the static server / Vite preview), not only on API responses.

### Request Body Size

Maximum request body: 16 KiB. Enforced by middleware.

### Rate Limiting

Per-IP token-bucket rate limiting is applied to `/api/v1/auth/*` (signup, login):

- Bucket size: 10 tokens.
- Refill rate: 1 token / 2 seconds (~30 req/min sustained, short bursts up to 10).
- Keyed on client IP (respecting `X-Forwarded-For` only when behind a known proxy).
- Exceeding the bucket returns `429 RATE_LIMITED` with the standard error envelope.

Other endpoints are not rate-limited in this scope. The implementation lives in `internal/platform/ratelimit` and is composed into the router as middleware.

### JWT

- Algorithm: HS256.
- Secret: loaded from `JWT_SECRET` environment variable. Must be at least 32 bytes. The application refuses to start with a shorter or unset secret.
- Claims: `sub` (user id), `iat` (issued at), `exp` (issued at + 24h).
- Clock-skew tolerance: 30 seconds.

### Password Hashing

- Algorithm: bcrypt.
- Cost factor: 12.
- Comparison: constant-time.

---

## Testing Strategy

Priority is given to:

- Service layer tests (business rules).
- Authentication rules.
- Voting rules.
- Trending formula correctness (numerical regression + monotonicity invariant).

Critical scenarios (table-driven where applicable):

- Duplicate vote rejection.
- Self-vote rejection.
- Authentication validation (missing, malformed, expired JWT).
- Password policy enforcement.
- Duplicate feature request detection within 30 days (inclusive).
- Trending formula: known-input regression + monotonicity invariant.
- Validation rules for title, description, name, email.
- Anonymous access to public endpoints (`GET /features`, `GET /features/{id}`, `GET /health`).
- 401 handling for protected endpoints without a token.
- Rate limit enforcement on `/auth/*`.

Coverage targets:

- Services: ≥70% line coverage.
- Handlers: ≥60% line coverage.
- Repositories are exercised through service-level integration tests, so they are not measured separately.

Test infrastructure:

- Repositories and services are tested against an **in-memory SQLite** (`:memory:`) with migrations applied per test. This is the single source of truth for SQL behavior; the same code path used in production is exercised.
- Handlers are tested with `httptest`, mounting the same router used in production.
- No hand-written `Repository` fakes. The in-memory SQLite is faster to write, exercises real SQL, and removes a class of "fake says one thing, DB says another" bugs.
- `time.Now` is wrapped behind a `Clock` interface (with a real and a `FakeClock`) so JWT expiration and trending time-decay can be tested deterministically.
- No mocking library is required.
- Frontend smoke tests (Jest + React Testing Library): auth-gate redirect, 401 interceptor, vote optimistic update + revert, submit inline validation, error boundary.

---

## Deployment

### Goals

- Single command startup.
- Reproducible environment.
- Reviewer-friendly setup.

### docker compose

```
docker compose up
```

The compose file defines two services:

- `api` (Go backend) — depends on the SQLite volume being initialized. Exposes host port 3000 → container port 3000.
- `frontend` (Vite-built SPA served by a static server, or Vite dev server in development). Exposes host port 5173 → container port 5173.

A named volume `soundflow_sqlite` persists the SQLite file at `/data/soundflow.db` inside the `api` container.

On startup, the `api` container:

1. Runs `golang-migrate up`.
2. Runs the seed runner if `users` is empty.
3. Starts the HTTP server with a `/health` endpoint for container healthchecks.

### Environment Variables

- `JWT_SECRET` (required): at least 32 bytes.
- `PORT` (optional, default 3000).
- `DB_PATH` (optional, default `/data/soundflow.db`).
- `LOG_LEVEL` (optional, default `info`).
- `CORS_ORIGIN` (optional, default `http://localhost:5173`).
- `VITE_API_BASE` (frontend build arg, default `/api/v1`): the Vite dev proxy forwards `/api` to the backend; in production the SPA is served behind a reverse proxy that does the same.

### Healthcheck

Docker `HEALTHCHECK` polls `GET /health` every 10 seconds. Unhealthy containers are restarted.

`GET /health` returns:

- `200 {"status":"ok"}` when the database responds to `SELECT 1` and `PRAGMA foreign_keys` returns a non-zero value (foreign keys are enabled).
- `503 {"status":"degraded","checks":{"db":"...","fk":"..."}}` when any check fails. The body shape uses the standard error envelope's `error.code = "HEALTHCHECK_FAILED"`.

This catches the most common production failure modes: missing/corrupt DB file, un-mounted volume, and `PRAGMA foreign_keys` reset by a misconfigured connection string.

---

## Server Hardening

- The HTTP server is configured with:
  - `ReadHeaderTimeout: 5s`
  - `ReadTimeout: 10s`
  - `WriteTimeout: 10s`
  - `IdleTimeout: 60s`
- The process handles `SIGTERM` and `SIGINT` by calling `srv.Shutdown(ctx)` with a 15 s grace period. In-flight requests are allowed to complete; new connections are refused.
- The SQLite write path serializes naturally (single-writer with WAL). A second writer in the same process is forbidden by a `sync.Mutex` around the write transaction in the `votes` and `features` services.
- Logs include `request_id`, `user_id` (when authenticated), `route`, `status`, `latency_ms`. No request body is logged (PII risk).
- The `Authorization` header value is never logged.

## Toolchain

- **Go**: 1.22+ (pinned in `go.mod` via the `toolchain` directive). CI runs on Go 1.22.
- **Node**: 20 LTS (pinned via `.nvmrc` and `engines.node` in `package.json`). CI runs on Node 20.
- **pnpm**: 9.x (pinned via `packageManager` in `package.json`).
- Linting: `golangci-lint` (v1.59+), `eslint` (flat config), `prettier` (default). Configs live at the repo root.

## Frontend Routing Rules

- `next` query parameter validation: must be a same-origin path (starts with `/`, no scheme, no `//`, no `\`). Anything else falls back to `/`.
- Default redirect after a successful login or signup is `/` when `next` is absent or invalid.
- Unmatched routes render a `404` view (not the home page).
- A root-level `<ErrorBoundary>` renders a recoverable error UI for uncaught render errors and logs to the console with the request id if available.

## Architectural Non-Goals

The following are intentionally excluded:

- Microservices
- CQRS
- Event Sourcing
- Domain Events
- Message Brokers
- OAuth
- Refresh Tokens
- RBAC
- Administration Panels
- Comments
- Moderation workflows
- Notifications
- Multi-product support
- Unvote, vote edit, vote delete
- Feature request edit, feature request delete

The architecture remains intentionally simple and appropriate for the scope of the assessment.
