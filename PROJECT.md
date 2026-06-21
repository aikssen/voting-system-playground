# SoundFlow Feature Voting System

## Vision

SoundFlow is a fictional mobile-first music streaming platform.

This project represents the public feature voting portal used by SoundFlow users to help shape the future of the product.

Users can submit ideas, discover requests from the community, and vote on the features they believe should be prioritized by the product team.

The goal is to create a simple, modern, and production-minded platform that allows product feedback to be collected and prioritized efficiently.

---

## Product Goals

The platform should allow users to:

1. Submit new feature requests.
2. Discover existing feature requests.
3. Prioritize features through voting.

The platform should make it easy for product teams to understand which requests matter most to users.

---

## Core User Journey

1. Anonymous visitor arrives at `/` and is redirected to `/login?next=/`.
2. User signs up or logs in.
3. User is redirected back to `/` (or to the validated `next` path if present and same-origin) and sees the discovery feed.
4. User searches or sorts requests.
5. User votes on requests submitted by other users.
6. User submits new feature requests.
7. Popular and recent requests rise in visibility through the trending score.

---

## Core Features

### Authentication

Users can:

- Sign Up
- Log In
- Log Out

Authentication is intentionally simple. JWT tokens are issued with a 24-hour expiration and stored client-side in `localStorage`. The server is stateless; logout is a frontend operation that removes the token.

A user must be logged in to access the home page, submit feature requests, and vote.

The email address must be unique (case-insensitive comparison; stored normalized to lower-case).

Signup fields and validation:

- `name`: required, 1 to 60 characters, trimmed of leading/trailing whitespace.
- `email`: required, must match a basic RFC-5321-lite format (local-part `@` domain with at least one `.`), max 254 characters, stored lower-cased and used as the uniqueness key.
- `password`: see password policy below.
- `password_confirm` (signup only): must equal `password`; sent to the API for completeness but the canonical source of truth is the client-side `Zod` `refine` check.

Password policy:

- Minimum 4 characters.
- Maximum 72 characters (the bcrypt input limit, byte-counted; the API rejects with `400 VALIDATION_FAILED` if the byte length exceeds 72).
- At least 1 character from the set:
  ```
  ! @ # $ % ^ & * ( ) _ + - = [ ] { } ; ' : " \ | , . < > / ?
  ```

A `GET /api/v1/auth/me` endpoint is exposed so the frontend can validate a stored token on app load and on route changes.

### Feature Requests

Users can:

- Create feature requests.
- View feature requests.
- Search feature requests.
- Sort feature requests.

Each feature request contains:

- Title
- Description
- Author
- Creation Date
- Vote Count

Field validation:

- Title: required, 2 to 100 characters.
- Description: required, 2 to 200 characters.

### Voting

Authenticated users can vote on feature requests.

The system tracks:

- Total votes per request.
- Whether the requesting user has already voted (returned with the request payload for optimistic UI).
- Trending score (locked formula in ARCHITECTURE).

---

## Business Rules

### Voting Rules

- A user may vote only once per feature request.
- A user cannot vote for their own feature request.
- Votes are tied to authenticated users.
- Unvote, vote edit, and vote delete are out of scope.

### Feature Request Rules

- Both `title` and `description` are required.
- Title length: 2 to 100 characters.
- Description length: 2 to 200 characters.
- Feature requests cannot be edited or deleted.
- Duplicate detection is enforced: a new request whose normalized title (`LOWER(TRIM(title))`) matches an existing request created within the last 30 days is rejected with `409 Conflict` and returns the existing request's id. This is a core requirement, not a stretch goal.

### Discovery and Prioritization

- Search operates on title and description, case-insensitive substring match.
- Sort modes: `newest`, `most_voted`, `trending` (default).
- Pagination: 20 items per page by default.

---

## Non-Goals

The following capabilities are intentionally out of scope:

- OAuth providers
- Email verification
- Password recovery
- Role-based access control
- Administration panel
- Moderation workflows
- Notifications
- Comments
- Multi-product support
- Refresh tokens
- Microservices, CQRS, event sourcing, message brokers
- Unvote, vote edit, vote delete
- Feature request edit, feature request delete

---

## Known Limitations

These are intentional scope decisions for the assessment. They are documented so reviewers do not mistake them for oversights.

- JWT is stored in `localStorage` and is therefore exposed to any XSS. A strict Content-Security-Policy (no `'unsafe-inline'` anywhere) is set on both the API and the served HTML to mitigate this risk. In production, `httpOnly` cookies would be preferred.
- A 4-character minimum password is acceptable for this scope. Per-IP rate limiting is applied to `/auth/*` to limit brute-force, but the policy is still weak by production standards. Production would require stronger policy and account lockout.
- No email verification, no password recovery, no multi-factor authentication.
- Trending scoring uses a single-decay formula (`POWER(hours + 2, 1.8)`). Future tuning is captured as a stretch goal.
- SQLite is used for simplicity. The schema and SQL are written to be PostgreSQL-compatible but are not actively tested against PostgreSQL.

---

## Success Criteria

A successful implementation allows users to:

- Create an account.
- Log in and remain logged in across reloads.
- Submit feature requests with inline validation feedback.
- Discover requests through search, sort, and pagination.
- Vote on requests from other users with immediate visual feedback.
- View rankings based on the most-voted and trending scores.

The application should feel like a realistic product rather than a simple CRUD demonstration.
