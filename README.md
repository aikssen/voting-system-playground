# SoundFlow — Feature Voting System

A production-minded MVP for a public feature voting portal: users sign up, submit feature requests, discover what others have asked for, and vote on the ones that matter most.

This is an assessment project. It is intentionally scoped; see the four docs at the root for the design and the explicit non-goals.

## Stack

- **Backend**: Go 1.22+, Chi router, `sqlx` + `mattn/go-sqlite3` (CGO), golang-jwt, bcrypt.
- **Frontend**: React 18 + TypeScript, Vite, TailwindCSS, TanStack Query, React Hook Form + Zod, Vitest + React Testing Library.
- **Database**: SQLite (file-backed; schema and SQL written to be PostgreSQL-compatible).
- **Container**: `docker compose` brings up `api` (port 3000) and `web` (port 5173). Nginx serves the SPA and reverse-proxies `/api` to the backend.

## Quick start

```bash
# 1. Provide a JWT secret (32 bytes minimum)
cp .env.example .env
# Edit .env and set JWT_SECRET to 32+ random bytes

# 2. Build and start
docker compose up --build

# 3. Open the app
open http://localhost:5173
```

The first start seeds the database with 12 users, 30 feature requests, and ~200 votes distributed across the last 14 days so the trending sort has signal. Re-runs are no-ops (seed only fires on an empty `users` table).

### Default seed credentials

Every seeded user has the password `soundflow!` (mind the exclamation mark — it satisfies the special-character policy).

| Email | Name |
| --- | --- |
| `ever@soundflow.test` | Ever Cifuentes |
| `ada@soundflow.test` | Ada Lovelace |
| `linus@soundflow.test` | Linus Torvalds |
| … | (9 more) |

## Local development (without Docker)

### Backend

```bash
cd backend
CGO_ENABLED=1 go build -tags "sqlite_math_functions" -o ./bin/api ./cmd/api
JWT_SECRET="$(openssl rand -base64 48)" \
  PORT=3000 \
  DB_PATH=./data/soundflow.db \
  LOG_LEVEL=info \
  CORS_ORIGIN=http://localhost:5173 \
  ./bin/api
```

Run tests:

```bash
CGO_ENABLED=1 go test -tags "sqlite_math_functions" ./...
```

### Frontend

```bash
cd frontend
pnpm install
pnpm dev      # http://localhost:5173 (Vite proxies /api → http://localhost:3000)
pnpm test     # Vitest
pnpm build    # production build into dist/
pnpm typecheck
```

## API

Base path: `/api/v1`. All responses are JSON; errors use the envelope:

```json
{ "error": { "code": "VALIDATION_FAILED", "message": "...", "fields": { "title": "..." } } }
```

Stable error codes: `VALIDATION_FAILED` (400), `UNAUTHORIZED` (401), `FORBIDDEN` (403), `NOT_FOUND` (404), `CONFLICT` (409), `DUPLICATE_FEATURE_REQUEST` (409), `RATE_LIMITED` (429), `INTERNAL` (500), `HEALTHCHECK_FAILED` (503).

| Method | Path | Auth | Notes |
| --- | --- | --- | --- |
| `GET` | `/health` | — | Pings DB and verifies `PRAGMA foreign_keys` |
| `POST` | `/auth/signup` | — | `name`, `email`, `password`, `password_confirm`; rate-limited |
| `POST` | `/auth/login` | — | `email`, `password`; rate-limited |
| `GET` | `/auth/me` | bearer | Returns the current user |
| `POST` | `/features` | bearer | Create; rejects duplicates within 30 days with `409 DUPLICATE_FEATURE_REQUEST` |
| `GET` | `/features` | — | `q`, `sort` (`newest`/`most_voted`/`trending`, default `trending`), `page`, `limit` (default 20, max 100) |
| `GET` | `/features/{id}` | — | Single item |
| `POST` | `/features/{id}/vote` | bearer | Self-vote → `403`; duplicate → `409`; returns new count for optimistic UI |

## Trending formula

```sql
vote_count / POWER(hours_since_last_activity + 2, 1.8)
```

Hacker News–style gravity. `hours_since_last_activity` is hours since `MAX(feature_request.created_at, MAX(votes.created_at))`. The list query computes this in a single CTE, with the active viewer's `has_voted` flagged in the same pass. Tie-break is `id DESC` (UUIDv7 = time-ordered, so the tie-break is deterministic).

## Known limitations

These are intentional scope decisions for the assessment. They are documented so reviewers do not mistake them for oversights.

- JWT is stored in `localStorage` and is therefore exposed to any XSS. A strict Content-Security-Policy (no `'unsafe-inline'` anywhere) is set on both the API and the served HTML to mitigate this risk. In production, `httpOnly` cookies would be preferred.
- A 4-character minimum password is acceptable for this scope. Per-IP rate limiting is applied to `/auth/*` to limit brute-force, but the policy is still weak by production standards. Production would require stronger policy and account lockout.
- No email verification, no password recovery, no multi-factor authentication.
- Trending scoring uses a single-decay formula. Future tuning is captured as a stretch goal.
- SQLite is used for simplicity. The schema and SQL are written to be PostgreSQL-compatible but are not actively tested against PostgreSQL.

## Repository layout

```
.
├── backend/         # Go API (cmd/api, internal/{config,features,platform})
├── frontend/        # React + Vite SPA
├── docker-compose.yml
├── .env.example
├── LICENSE          # MIT
├── PROJECT.md       # product scope and business rules
├── ARCHITECTURE.md  # system design, API contract, security, testing
├── DESIGN.md        # UI/UX specification
└── TASKS.md         # implementation roadmap
```

## License

MIT. See `LICENSE`.
