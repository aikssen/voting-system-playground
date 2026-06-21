# SoundFlow Feature Voting System

This document defines the implementation plan for the project.

It serves as:

- Project roadmap
- Progress tracker
- AI execution plan

The goal is to deliver a production-minded MVP while keeping the implementation aligned with the assessment scope.

---

## Phase 1 — Planning & Validation

### Documentation Review

- Review `PROJECT.md`
- Review `ARCHITECTURE.md`
- Review `DESIGN.md`
- Validate consistency across all documents (run the inconsistency checklist from the review)

### Scope Validation

- Validate requirements against assessment goals
- Identify unnecessary complexity
- Confirm MVP scope

### Technical Planning

- Validate API design (endpoints, error envelope, pagination envelope)
- Validate database model (UNIQUE constraints, indexes, timestamp strategy)
- Validate frontend architecture (route map, state management, route guards)
- Validate authentication strategy (JWT secret handling, token storage, 401 interceptor)
- Lock the trending formula and document the invariant test
- Lock anonymous-user flow (`/` is auth-gated; `/login` and `/signup` are public)

---

## Phase 2 — Backend API

### Project Setup

- Create Go module (Go 1.22+, toolchain pinned in `go.mod`)
- Configure Chi router
- Configure application bootstrap
- Configure environment variables (`JWT_SECRET`, `PORT`, `DB_PATH`, `LOG_LEVEL`, `CORS_ORIGIN`)
- Refuse to start if `JWT_SECRET` is unset or shorter than 32 bytes
- Add `golang-migrate` runner wired to `migrations/`
- Add seed runner wired to `seeds/`, idempotent on non-empty `users` table. Seed shape: 12 users, 30 feature requests, 200 votes distributed across the last 14 days, so the trending formula has non-trivial signal.
- Add `zerolog` setup with request-id middleware
- Add recovery middleware
- Add CORS middleware (origin, methods, headers per ARCHITECTURE)
- Add Content-Security-Policy response header middleware (no `'unsafe-inline'`)
- Add request body size limit (16 KiB)
- Add per-IP token-bucket rate limiter applied to `/api/v1/auth/*` (10 burst, ~30 req/min sustained)
- Configure SQLite PRAGMAs on every new connection (`foreign_keys=ON`, `journal_mode=WAL`, `busy_timeout=5000`, `synchronous=NORMAL`)
- Configure HTTP server timeouts: `ReadHeaderTimeout=5s`, `ReadTimeout=10s`, `WriteTimeout=10s`, `IdleTimeout=60s`
- Add graceful shutdown on `SIGTERM` / `SIGINT` with 15 s grace period
- `/health` pings the DB and checks `PRAGMA foreign_keys`; returns `503` with details on failure

### Users Feature Slice

Domain:

- Define `User` model

Persistence:

- Create `users` table with `email` UNIQUE
- Create `users` repository
- Define `UsersRepository` interface in the service package

Application:

- Implement `auth` service: signup, login, password policy enforcement
- Implement bcrypt hashing (cost 12)
- Implement JWT generation (HS256) and validation with standard `sub`/`iat`/`exp` claims
- Add password policy validation: min 4, max 72 bytes, ≥1 special
- Add `name` validation: 1–60 chars, trimmed
- Add email validation: RFC-5321-lite format, max 254 chars, lower-cased, unique
- Use UUIDv7 for the user primary key (via `github.com/google/uuid` v1.6+)

API:

- `POST /api/v1/auth/signup`
- `POST /api/v1/auth/login`
- `GET /api/v1/auth/me`
- Auth middleware for protected routes

### Features Slice

Domain:

- Define `FeatureRequest` model

Persistence:

- Create `feature_requests` table with FK to `users`
- Indexes: `created_at`, `author_id`
- Create `features` repository (single-query list with vote aggregate via CTE/LEFT JOIN)
- Define `FeaturesRepository` interface in the service package

Application:

- Implement `features` service: create, list, get
- Implement title/description validation
- Implement duplicate detection (`LOWER(TRIM(title))` match within 30 days inclusive → 409 with existing id). Predicate: `created_at >= strftime('%s','now') - 30*86400`.
- Implement trending score in SQL using `POWER(hours_since_last_activity + 2, 1.8)` over a single CTE; tie-break on `id DESC` (UUIDv7, time-ordered)
- Use UUIDv7 for the feature request primary key

API:

- `POST /api/v1/features`
- `GET /api/v1/features` (anonymous, with `q`, `sort`, `page`, `limit`)
- `GET /api/v1/features/{id}` (anonymous)

### Votes Slice

Domain:

- Define `Vote` model

Persistence:

- Create `votes` table with FKs to `users` and `feature_requests`
- `UNIQUE (user_id, feature_request_id)` constraint
- Indexes: `(user_id, feature_request_id)`, `feature_request_id`, `created_at`
- Create `votes` repository
- Define `VotesRepository` interface in the service package

Application:

- Implement `votes` service: create
- Enforce "no self-vote" inside a transaction: read `feature_request.author_id`, compare to `user_id`, then insert
- Return updated `vote_count` and `has_voted` in response

API:

- `POST /api/v1/features/{id}/vote`
- UUIDv7 for the vote primary key (cosmetic; the UNIQUE constraint is the real invariant)

### Healthcheck

- `GET /health` returns `{"status": "ok"}`

### Docker

- `backend/Dockerfile` (multi-stage build)
- `docker-compose.yml` with `api` and `frontend` services, named volume, healthcheck
- `.env.example` with required and optional variables
- Seed runner invoked on container start, gated on empty `users` table
- Migration runner invoked on container start, fail-fast on error

---

## Phase 3 — Frontend Experience

### Project Setup

- Create React + TypeScript app with Vite
- Configure TailwindCSS
- Configure pnpm
- Configure Vite dev proxy: `/api` → `http://localhost:3000`
- Configure Jest + React Testing Library
- Add dependencies: `@tanstack/react-query`, `react-hook-form`, `zod`, `react-router-dom`

### Routing and Auth

- Routes: `/login`, `/signup`, `/` (auth-gated), `*` (404 view)
- Route guard: redirect to `/login?next=<path>` if no token
- `next` validation: must be a same-origin path; otherwise default to `/`
- 401 interceptor: clear token, redirect to `/login?next=<path>`
- Stale-token behavior during a write: revert optimistic state, clear token, redirect to `/login?next=<currentPath>`, show a toast
- Token persistence in `localStorage`
- On app load: call `GET /api/v1/auth/me`; on 401, clear token
- Root-level `<ErrorBoundary>` renders a recoverable error UI

### Layout

- Sticky header with logo + logout (when authenticated)
- Mobile-first responsive layout
- Hero section on home page
- Card list below the search and filters

### Hero Section

- Background imagery (self-hosted to satisfy CSP)
- Title, description, primary CTA
- CTA expands the inline submission form

### Discovery Experience

- Search input with 250 ms debounce
- Quick filters: Trending, Most Voted, Newest
- URL state for `q`, `sort`, `page`
- Pagination control

### Feature Cards

- Display title, description (2-line clamp), author, creation date (relative), vote count, vote action
- Hover and focus states
- Vote button with optimistic update via TanStack Query

### Voting Experience

- Connect voting API
- Optimistic UI update using the response's `vote_count`
- Vote feedback animation (respects `prefers-reduced-motion`)
- Error handling with revert and toast

### Feature Submission

- Inline expandable form (React Hook Form + Zod)
- Inline validation (title 2–100, description 2–200)
- **Signup form includes a "Confirm password" field** with Zod `refine` enforcing match
- On success: close form, prepend new request to list

### User Experience States

- Loading states (skeleton cards)
- Empty states (empty search, empty feed)
- Error states (failed vote, failed submit, failed list with retry)
- Success notifications (toast on vote, inline on submit)

### Accessibility

- Visible focus rings (cyan, 2px)
- **Single** `aria-live="polite"` region for vote count announcements (one per page, not per card)
- `prefers-reduced-motion` respected
- Form fields labeled, validation via `aria-invalid` and `aria-describedby`
- Card list with `role="list"` and `role="listitem"`
- Hero image with descriptive `alt`

### Frontend Tests

- Smoke tests for vote flow and submit flow (Jest + React Testing Library)
- Test that the auth-gated home redirects when no token
- Test that the 401 interceptor clears the token

---

## Phase 4 — Integration

### API Integration

- Connect authentication endpoints
- Connect feature endpoints
- Connect voting endpoints
- Confirm CORS works in dev (Vite proxy + backend CORS)
- Confirm CSP headers are present on every API response

### End-to-End Validation

- User signup (no token → after signup has token → home accessible)
- User login (token persisted, page reload preserves session)
- Feature creation (inline form, validation errors, success)
- Feature discovery (search, sort, pagination)
- Feature voting (optimistic update, error revert)
- Ranking validation (trending and most-voted order matches formula)
- Anonymous redirect (visit `/` without token → `/login`)

---

## Phase 5 — Quality & Testing

### Backend Testing

- Auth tests: signup, login, `/me`, password policy, JWT expiration handling
- Feature request tests: validation, create, list, get, duplicate detection
- Voting tests: create, duplicate, self-vote rejection, transactional safety
- Repository and service tests against in-memory SQLite (single source of truth for SQL behavior; no hand-written repository fakes)
- Handler tests with `httptest`
- Trending formula regression test: known inputs produce known numerical scores (locks the formula, not just the ordering)
- Trending invariant test: monotonicity property documented in ARCHITECTURE
- Healthcheck tests: 200 with mocked DB ping; 503 with a closed DB
- Rate limit test: `429 RATE_LIMITED` after the bucket is exhausted on `/auth/*`
- Graceful shutdown test: in-flight request completes; subsequent requests are refused

### Coverage Targets

- Services: ≥ 70% line coverage
- Handlers: ≥ 60% line coverage
- Repositories are exercised through service-level integration tests

### Frontend Validation

- Responsive layout validation (mobile, tablet, desktop)
- Mobile usability validation
- Accessibility validation (axe-core in CI, plus manual keyboard/contrast checks)
- Smoke tests (Jest + React Testing Library): auth-gate redirect, 401 interceptor clears token and redirects, vote optimistic update + revert, submit inline validation, error boundary renders, 404 route renders
- Single `aria-live` region verified by a DOM test (no per-card live regions)

---

## Phase 6 — Delivery

### Documentation

- Create `README.md` with setup instructions, architecture overview, API reference
- Document environment variables in `.env.example`
- Document the trending formula (in SQL form, `POWER(..., 1.8)`)
- Document the known limitations
- Add `LICENSE` (MIT)
- Define `prompts.txt`: a log of LLM prompts used during the build (one per substantive interaction, dated). Append-only during the build.
- Define `CLAUDE.md`: AI assistant conventions, including the rule to consult `PROJECT.md`, `ARCHITECTURE.md`, `DESIGN.md`, and `TASKS.md` before answering; not user-facing.

### Final Review

- Architecture review (matches ARCHITECTURE doc)
- UX review (matches DESIGN doc)
- Code review (lint, vet, `go test`, `pnpm test`, `pnpm build`)
- Scope review (matches PROJECT non-goals)

### Deployment Verification

- Verify `docker compose up` starts cleanly
- Verify healthcheck passes
- Verify migrations apply on a fresh volume
- Verify seed data appears
- Verify CSP header is present on every response

### Assessment Delivery

- Update `prompts.txt` with the build session
- Verify repository structure matches ARCHITECTURE
- Record Loom walkthrough
- Push final repository to GitHub

---

## Stretch Goals

Optional improvements if time allows.

Product:

- Improved trending algorithm (gravity tuning, last-vote-time vs last-comment-time)
- Tagging or categorization of feature requests

User Experience:

- Additional animations (card entrance, filter transitions)
- Additional mobile polish (swipe actions)

Discovery:

- Better search ranking (full-text search with SQLite FTS5, or `tsvector` on PostgreSQL)
- Similar request suggestions on the submission form
