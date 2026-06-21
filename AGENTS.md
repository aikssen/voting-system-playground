# AGENTS.md — SoundFlow Feature Voting

Working notes for AI agents and engineers touching this codebase. The four design docs at the repo root (`PROJECT.md`, `ARCHITECTURE.md`, `DESIGN.md`, `TASKS.md`) are the source of truth for *what* the product is; this file is about *how the code is organized and run*.

If something here contradicts the docs, the docs win for product scope and this file wins for build mechanics.

---

## 1. Project at a glance

- **What**: A public feature voting portal for a fictional music streaming product called SoundFlow. Sign up, submit feature requests, search/sort/paginate, vote.
- **Scope**: Assessment project. Many production decisions are deliberately simplified (see `PROJECT.md` → "Known limitations" and "Non-Goals").
- **License**: MIT.

## 2. Repository layout

```
.
├── backend/                 # Go API
│   ├── cmd/api/main.go      # entrypoint
│   ├── internal/
│   │   ├── config/          # env loading
│   │   ├── platform/        # auth, db, httpapi, logging, ratelimit
│   │   └── features/        # users, feature_requests, votes
│   ├── Dockerfile
│   ├── go.mod / go.sum
│   └── .env.example
├── frontend/                # React + Vite SPA
│   ├── src/
│   │   ├── lib/             # api, authContext, types, validate, time, useTweenNumber, announcer, toast, queryClient
│   │   ├── features/
│   │   │   ├── auth/        # LoginPage, SignupPage, ProtectedRoute
│   │   │   ├── feature_list/  # HomePage, Hero, SearchBar, SortTabs, FeatureCard, useFeatureList, useVote
│   │   │   └── submit/      # SubmitForm
│   │   ├── shell/           # Header, ErrorBoundary, NotFound
│   │   ├── styles/globals.css
│   │   ├── test/setup.ts    # vitest + localStorage polyfill
│   │   ├── __tests__/       # auth.test.tsx
│   │   ├── App.tsx
│   │   └── main.tsx
│   ├── Dockerfile
│   ├── nginx.conf
│   ├── package.json / pnpm-lock.yaml
│   ├── tailwind.config.ts / postcss.config.js
│   ├── tsconfig.json / vite.config.ts / vitest.config.ts
│   └── .env.example
├── docker-compose.yml
├── scripts/smoke.sh         # end-to-end smoke test
├── .env.example
├── LICENSE
└── README.md
```

Root design docs: `PROJECT.md` (product), `ARCHITECTURE.md` (system), `DESIGN.md` (UI/UX), `TASKS.md` (roadmap).

## 3. Backend (Go)

### Stack
- Go 1.22+ (toolchain pinned in `go.mod`).
- `github.com/go-chi/chi/v5` for routing.
- `github.com/jmoiron/sqlx` is in go.mod but the code uses `database/sql` directly — sqlx is unused, safe to remove in a future cleanup.
- `github.com/mattn/go-sqlite3` (CGO). **Build tag `sqlite_math_functions` is required** for `POWER()`.
- `github.com/golang-jwt/jwt/v5` (HS256).
- `github.com/google/uuid` v1.6+ (UUIDv7).
- `github.com/rs/zerolog` (wrapped in `internal/platform/logging` for an `Info(msg, kv...)`-style API).
- `golang.org/x/crypto/bcrypt` (cost 12 in prod, 4 in tests).
- `golang.org/x/time/rate` for the token bucket.

### Architectural style
- **Vertical slice** in `internal/features/<feature>/` — each slice has `model.go`, `dto.go`, `service.go`, `handler.go`, plus `_test.go` files.
- `internal/platform/` holds cross-cutting concerns; it must not import from `features/`.
- The `users` slice's `handler.go` exposes `PublicRoutes()` (signup, login) and an exported `Me` method (so the router can wrap it with the auth middleware).
- The `votes` slice is a `Service` only — it has no `Repository`, because the transactional flow (lock feature row → check author → insert vote → count) is small enough to live in the service. Don't add a `Repository` for it.
- Repositories are tested through their services, never with hand-written fakes. **Tests use in-memory SQLite** (`db.NewTestDB(t)`) and apply migrations to it.

### Build & test
```bash
# from backend/
CGO_ENABLED=1 go test -tags "sqlite_math_functions" -count=1 ./...
CGO_ENABLED=1 go build -tags "sqlite_math_functions" -o ./bin/api ./cmd/api
```
- The `sqlite_math_functions` tag is mandatory; without it, the trending CTE fails with `no such function: POWER`.
- All tests must be runnable with `go test` and no other tooling. No `golangci-lint` config is committed; running `gofmt -l .` should be clean and `go vet ./...` should be silent.

### Migrations
- Hand-rolled in `internal/platform/db/migrations.go`. Reads `*.up.sql` from the embedded `migrations/` directory in the same package and applies them in lexical order, tracking applied versions in a `schema_migrations` table.
- Add a new migration by dropping `NNNN_name.up.sql` and `NNNN_name.down.sql` into that directory. Both up and down are required by convention.
- `migrations/` lives **inside the package** because Go's `//go:embed` cannot reach the `backend/migrations/` path the docs reference. The `ARCHITECTURE.md` text is the older wording.

### Env vars
Loaded in `internal/config/config.go`; the binary refuses to start if `JWT_SECRET` is missing or shorter than 32 bytes. See `backend/.env.example` for the full list. The docker compose file passes them through from the root `.env`.

### Key SQL — trending
The CTE is the single source of truth for the trending math. Do not "optimize" it without re-reading `ARCHITECTURE.md → Trending Strategy`:
```sql
vote_count / POWER(hours_since_last_activity + 2.0, 1.8) DESC
```
- `hours_since_last_activity` is computed as `(strftime('%s','now') - last_activity) / 3600.0` — Unix-seconds arithmetic, not Julian-day. The earlier `julianday(...)` version is wrong; the SQL form was rewritten and locked in.
- Tie-break: `id DESC`. UUIDv7 means the tie-break is deterministic and recent-first. If you switch back to UUIDv4, you have to re-derive a tie-break.
- Single CTE; the count subquery uses the same CTE to keep `total` accurate.

### Locked decisions (do not change without updating `ARCHITECTURE.md`)
- D1: Trending uses `POWER(..., 1.8)`.
- D2: UUIDv7 for `users.id`, `feature_requests.id`, `votes.id` (cosmetic for votes).
- D3: Per-IP token-bucket rate limit on `/api/v1/auth/*` (10 burst, 1 token / 2 s) via `internal/platform/ratelimit`.
- D4: CSP `style-src 'self'` only; no `'unsafe-inline'` anywhere (HTML meta + response header + nginx header).
- D5: Vite proxy keeps the `/api` path; backend mounts at `/api/v1`. The frontend always calls relative paths.
- D6: `mattn/go-sqlite3` with CGO; `debian:bookworm-slim` base; PRAGMAs `foreign_keys=ON`, `journal_mode=WAL`, `busy_timeout=5000`, `synchronous=NORMAL` set on every connection.
- D7: In-memory SQLite only for repo tests; no hand-written repository fakes.
- D8: Server timeouts `ReadHeaderTimeout=5s, ReadTimeout=10s, WriteTimeout=10s, IdleTimeout=60s`; graceful shutdown on `SIGTERM`/`SIGINT` with 15 s grace.
- D9: `/health` pings the DB and verifies `PRAGMA foreign_keys`; returns `503 HEALTHCHECK_FAILED` on either failure.
- D10: Duplicate feature detection is **inclusive** (`created_at >= now - 30*86400`).
- D11: Email is lower-cased and unique; name is 1–60 chars trimmed; password 4–72 bytes with ≥1 special character.
- D12: `CONFIRM_PASSWORD` enforced client-side via Zod `refine`; the API trusts the client.

## 4. Frontend (React + Vite)

### Stack
- React 18, TypeScript, Vite 5.
- TanStack Query for server state, with optimistic vote update and revert on error.
- React Hook Form + Zod (`@hookform/resolvers/zod`) for forms.
- React Router 6 with `MemoryRouter` swap in tests (see `App.tsx` for the `router` prop).
- TailwindCSS 3 with a custom design system (see `tailwind.config.ts`).
- Vitest + React Testing Library. **Not** Jest — the docs say Jest, the code says Vitest. They share the RTL API.

### Dev / test / build
```bash
# from frontend/
pnpm install
pnpm dev          # http://localhost:5173 (Vite proxies /api → http://localhost:3000)
pnpm test
pnpm build
pnpm typecheck    # tsc --noEmit
pnpm lint
```

### Provider stack (in `App.tsx`)
```
ErrorBoundary → QueryClientProvider → AnnouncerProvider → AuthProvider → ToastProvider → Router
```
- The `App` component accepts `client` (QueryClient) and `router` props so tests can swap them.
- The single `aria-live="polite"` region is owned by `<AnnouncerProvider>`. **Do not add another live region** — a per-card `aria-live` was tried and breaks screen reader announcements.

### Notable components
- `lib/api.ts` — fetch wrapper. Throws `ApiError(status, code, message, fields)`. Hooks `setOnUnauthorized` so the auth context can react to 401s globally.
- `lib/authContext.tsx` — token persisted in `localStorage` under `sf_token`; `setSession`, `refresh`, `signOut`. The 401 interceptor clears the token and forces `status: 'guest'`.
- `features/feature_list/useVote.ts` — the canonical optimistic vote pattern. Snapshots all `['features']` queries, applies +1, then reverts on error and toasts.
- `features/feature_list/FeatureCard.tsx` — uses `useTweenNumber` for the count animation and `useVote` for the button. The success burst is `animate-vote-burst` on the gradient fill; `prefers-reduced-motion` is respected by both CSS and the hook.
- `lib/useTweenNumber.ts` — `requestAnimationFrame`-driven count tween with `prefers-reduced-motion` short-circuit. Use it for any number that changes as a result of user action.
- `lib/announcer.tsx` — the single live region. `announce(msg)` from any component. Tests assert `document.querySelectorAll('[aria-live="polite"]').length === 1`.

### Validation
- `lib/validate.ts` is the single source of truth for form schemas (`loginSchema`, `signupSchema`, `featureSchema`). The server has its own validation; both must agree on length/range policy.
- Password regex: `Array.from(s).some(c) → SPECIAL_CHARS.includes(c)`. Special char set is `!@#$%^&*()_+-=[]{};':"|\,.<>/?`.
- Email validation: light RFC-5321-lite (local-part `@` domain with at least one `.`), max 254 chars, normalized to lower-case.

### Visual design system
All design tokens live in `tailwind.config.ts` and `src/styles/globals.css`. The aesthetic is "premium 2026 SaaS startup" (Linear/Arc/Raycast style):
- Glassmorphism via `.glass` / `.glass-strong` (saturate + blur).
- Gradient text via `.text-gradient` and `.text-gradient-static`.
- Animated CTAs via `.btn-shine` and `.btn-success` (sweep shimmer on hover, gradient shift, press scale).
- Glow tokens: `shadow-glow`, `shadow-glow-success`, `shadow-elev-1/2/3`.
- Keyframes: `gradient-shift`, `shimmer-sweep`, `vote-burst`, `vote-count-pop`, `card-rise`, `glow-pulse`, `float-blob`, `fade-up`.
- All animations honor `prefers-reduced-motion: reduce` (declared in `globals.css`).
- The color palette centers on `#06B6D4` (cyan) and `#7C3AED` (violet) with `#22C55E` (green) for success.
- Background: a fixed `radial-gradient` mesh layered over `#09090B` (declared in `body`).
- Inputs use a single visual rhythm: `rounded-xl border border-white/[0.08] bg-white/[0.03] focus:border-cyan-400/50 focus:shadow-glow`.
- Buttons come in three flavors: `.btn-shine` (primary gradient), `.btn-success` (post-vote gradient), or pill-shaped glass with hover-lift for tertiary actions.

### Test patterns
- Each Vitest file that touches `localStorage` needs the polyfill in `src/test/setup.ts`. Don't delete the `MemoryStorage` shim.
- For Router-dependent tests, render the `<App>` with `router={(children) => <MemoryRouter initialEntries={[...]}>{children}</MemoryRouter>}`. Never wrap the App in another router.
- The smoke `src/__tests__/auth.test.tsx` asserts: redirect-to-login on no token, token persistence, and exactly one `aria-live` region mounted. Keep this invariant.
- The smoke `src/features/feature_list/SortTabs.test.tsx` is a useful template for "render + interact + assert" component tests.

## 5. Infrastructure

### Docker
- `backend/Dockerfile` is multi-stage: `golang:1.22-bookworm` for the build, `debian:bookworm-slim` for the runtime. **`wget` is installed in the runtime image** because the `HEALTHCHECK` uses it; without it the healthcheck fails and the container is restarted in a loop.
- `frontend/Dockerfile` is multi-stage: `node:20-alpine` (with `corepack` enabling pnpm 9) for the build, `nginx:1.27-alpine` for runtime. The `COPY` line for the lockfile must include `pnpm-lock.yaml` alongside `package.json` or `--frozen-lockfile` fails.
- `frontend/nginx.conf` serves the SPA and reverse-proxies `/api/` to the `api` service. CSP headers are set here in addition to the API response header (defense in depth).
- `docker-compose.yml` defines `api` and `web` services plus a named volume `soundflow_sqlite`. The `web` service depends on `api` being healthy.

### Common ops
```bash
cp .env.example .env                            # then set JWT_SECRET to 32+ random bytes
JWT_SECRET="$(openssl rand -base64 48)" docker compose up --build
# in another shell:
API=http://localhost:3000 WEB=http://localhost:5173 bash scripts/smoke.sh
docker compose down
docker volume rm assesment-playground_soundflow_sqlite   # to wipe seeded data
```

### `scripts/smoke.sh`
End-to-end smoke (13 checks): health, anonymous list, 404, 401, CSP header, SPA shell, signup → create → duplicate (409) → vote → self-vote (403) → duplicate vote (409). The duplicate test captures the title from the first create and reuses it, so re-running the script is safe.

## 6. Conventions and gotchas

- **No comments in code** unless the user asks for them. Doc-comments are fine in theory, but the project ships none — be consistent.
- **No emojis in code or docs**.
- **No mocking libraries**. Hand-written fakes used to exist for repositories; they were removed (D7). Tests are expected to exercise real SQLite via `db.NewTestDB(t)`.
- **Migrations are append-only**. Never edit a migration that has been applied to a real database. Add a new one.
- **Frontend services that touch the API must use `request()` from `lib/api.ts`** so 401 handling, error envelope parsing, and `setOnUnauthorized` are consistent.
- **Do not add another `aria-live` region**. Update `<AnnouncerProvider>` and use `announce()` instead.
- **The Tailwind config is the design system**. Don't sprinkle ad-hoc gradients in components; add a token there and reference it via a class.
- **`vitest` is the test runner**, not `jest`. `pnpm test` runs `vitest run`. Both are configured to use `jsdom`.
- **Frontend typecheck** is part of the build (`tsc -b && vite build`). Always run it before declaring a task done.
- **`prefers-reduced-motion` is non-negotiable**. Every new animation must have a CSS short-circuit (`globals.css` already includes a global rule) and any JS-driven animation should check `window.matchMedia('(prefers-reduced-motion: reduce)').matches` (see `useTweenNumber` for the pattern).

## 7. Known divergences between docs and code (worth flagging for follow-up)

1. **Migration path** — `ARCHITECTURE.md` says `backend/migrations/`. Code embeds from `backend/internal/platform/db/migrations/`. Either move the files up and use a different embed strategy, or update the doc.
2. **Test runner** — `ARCHITECTURE.md` and `TASKS.md` say `Jest`. Code uses `Vitest`. Same RTL API; a one-line doc update would close the gap.
3. **Handler coverage target** — `ARCHITECTURE.md` claims ≥60% on handlers. Current measured coverage is mixed (40–70% per handler). A few small 404/500-path tests would close it.
4. **Self-hosted fonts** — `DESIGN.md` mentions self-hosted Inter and Geist. CSS falls back to `system-ui` / `-apple-system` / `Segoe UI`. Strict CSP forbids Google Fonts, and shipping WOFF2 was deferred. Either commit to shipping the fonts or update `DESIGN.md`.
5. **`prompts.txt` and `CLAUDE.md`** — mentioned in `TASKS.md` Phase 6. Not present. The build log is captured implicitly via this file.
6. **Seed data lives in Go** — `ARCHITECTURE.md` references `seeds/` SQL files. The actual implementation is `internal/platform/db/seed.go` (Go). Document the source of truth in `ARCHITECTURE.md` if you keep it this way.

## 8. How to add a new feature (recipe)

Backend:
1. Create `backend/internal/features/<name>/{model,dto,service,handler}.go` plus `_test.go` files.
2. Add a migration in `backend/internal/platform/db/migrations/NNNN_<name>.{up,down}.sql`.
3. Wire the routes in `backend/cmd/api/main.go` (consider the auth-gate, rate-limit, and CSP groups).
4. Add a focused test in `service_test.go` and a handler test in `handler_test.go`.

Frontend:
1. Add a slice under `frontend/src/features/<name>/` with the page(s) and any hooks.
2. Add a schema in `frontend/src/lib/validate.ts` if the slice has forms.
3. Mount the route in `App.tsx` and the nav in `shell/Header.tsx` if needed.
4. If it adds a new live event (vote, comment, …), call `useAnnouncer().announce(...)` and never add a new `aria-live` region.
5. Add a Vitest test that exercises the user-facing flow, not the internals.
6. Re-run `pnpm typecheck && pnpm test && pnpm build` and the smoke script.

## 9. Quick reference

```bash
# Backend
cd backend
CGO_ENABLED=1 go test -tags "sqlite_math_functions" -count=1 ./...
CGO_ENABLED=1 go build -tags "sqlite_math_functions" -o ./bin/api ./cmd/api

# Frontend
cd frontend
pnpm install
pnpm typecheck
pnpm test
pnpm build

# Full stack
cd ..
cp .env.example .env
JWT_SECRET="$(openssl rand -base64 48)" docker compose up --build
API=http://localhost:3000 WEB=http://localhost:5173 bash scripts/smoke.sh
```
