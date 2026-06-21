# Product Identity

## Product Name

SoundFlow

## Tagline

Help shape the future of SoundFlow.

Submit ideas, discover requests, and vote on what matters most.

## Product Context

SoundFlow is a fictional mobile-first music streaming platform.

This application represents the public feature voting portal used by SoundFlow users to influence future product development.

The experience should feel like a real startup product rather than a technical assessment project.

The visual identity should communicate:

- Innovation
- Community
- Simplicity
- Product-led thinking

---

# Design Goals

The interface should optimize for:

- Fast discovery
- Low friction voting
- Quick feature submission
- Mobile usability
- Visual clarity

The experience should feel lightweight, modern, and highly focused.

Every screen element should support one of the three core product goals:

- Submit
- Discover
- Prioritize

---

# Design Principles

## Simplicity First

Users should immediately understand:

- What the product is
- What requests exist
- How to vote
- How to submit ideas

Avoid unnecessary navigation.

Avoid unnecessary screens.

Avoid unnecessary user actions.

## Discovery First

Discovery is a primary product capability.

Users should be able to:

- Search requests
- Browse requests
- Compare popularity
- Discover trends

with minimal effort.

## Voting Should Be Frictionless

Voting is the most important user action.

Users should never be forced to:

- Open a detail page
- Navigate to another screen
- Perform multiple clicks

to vote on a request.

Voting should remain available directly from the request card.

## Mobile First

The application is designed for mobile devices first.

Desktop layouts are adaptations of the mobile experience rather than independent designs.

---

# Visual Inspiration

The application feels inspired by:

- Linear
- Vercel
- Supabase
- Notion

Characteristics:

- Clean layouts
- Large spacing
- Premium appearance
- Subtle animations
- Minimal chrome
- Strong typography

Avoid:

- Bootstrap appearance
- Enterprise dashboards
- CRUD applications
- Material Design aesthetics
- Dense interfaces
- Large forms

---

# Color System

## Background

Primary background: `#09090B` (near-black).

The application should feel immersive and modern.

## Primary Accent

`#06B6D4` (cyan).

Used for:

- Links
- Active states
- Focus states
- Key actions

## Success Actions

`#22C55E` (green).

Used for:

- Voting
- Success feedback
- Positive interactions

## Cards

Cards are slightly lighter than the background.

Use:

- Subtle borders (1px, low-opacity white)
- Minimal shadows
- High contrast text

Avoid heavy visual effects.

---

# Typography

Preferred fonts: Inter and Geist. Both are self-hosted to satisfy the project's Content-Security-Policy (`default-src 'self'`).

Typography should feel:

- Modern
- Professional
- Readable

Use generous spacing. Avoid decorative typography.

---

# Theme

Dark mode only. Dark mode is part of the SoundFlow brand identity. Light mode is intentionally out of scope.

---

# Layout

## Header

Sticky navigation bar visible at all times.

Contents:

- SoundFlow logo
- Logout (visible when authenticated)

The header is compact and unobtrusive. On mobile, the header collapses to logo + logout icon.

## Hero Section

Large hero section at the top of the home page.

Purpose:

- Explain the product
- Establish brand identity
- Encourage feature submission

Background imagery may include:

- Vinyl records
- Headphones
- Music equipment
- Neon lighting
- Modern gradients

Hero content:

- Title: "Shape the Future of SoundFlow"
- Description: "Help us decide which features we build next."
- Primary action: "Submit Feature Request" — expands the inline submission form in place.

## Auth-Gated Home

The home page (`/`) is only visible to authenticated users. Anonymous visitors are redirected to `/login?next=/`. After a successful login or signup, the user is returned to `/`.

The login and signup screens are the only public-facing screens.

---

# Primary Experience

## Single Page Experience

The home page functions primarily as a single-page experience.

Most user actions occur without page navigation.

Users can:

- Discover requests
- Search requests
- Sort requests
- Vote on requests
- Submit requests

without leaving the main screen.

This is an intentional UX decision.

## Search

Search is a first-class feature.

Position: immediately below the Hero section.

Placeholder: "Search feature requests…"

Supported targets: title and description.

Search input is debounced at 250 ms.

## Filters

Quick filters are displayed near the search input.

Available filters:

- Trending (default)
- Most Voted
- Newest

Filters are lightweight and instantly responsive.

## Feature Cards

Feature requests are always displayed as cards. Tables are never used.

Each card contains:

- Title
- Description (truncated to two lines)
- Author
- Creation Date (relative format, e.g. "2 days ago")
- Vote Count
- Vote Action

Example:

```
Offline Downloads
Download playlists for flights and travel.
▲ 124 votes
by Ever • 2 days ago
```

Cards support:

- Hover state
- Subtle transitions
- Rounded corners
- Comfortable spacing
- Visible focus state (cyan outline, 2px) for keyboard users

## Voting Experience

Voting feels immediate.

Requirements:

- Instant visual feedback
- Immediate vote count update
- Success indication
- Lightweight animation (respects `prefers-reduced-motion`)

Voting is possible directly from the card. No detail page is required. This is an intentional product decision.

The vote endpoint returns the new count, which the client applies optimistically. On error, the count is reverted and a toast is shown.

**Accessibility (vote count):** exactly **one** `aria-live="polite"` region exists for the page, positioned just above the card list. When a vote is registered on any card, the live region text is updated to e.g. `"Vote recorded. This request now has 125 votes."` and the card's own vote count is updated silently. A per-card `aria-live` is **not** used: with N cards on the page, screen readers either over-announce or mute the announcements. The single-region pattern produces a reliable announcement.

## Feature Submission

Feature submission is lightweight.

The user is not redirected to another page.

Preferred approach: inline expandable form, opened by the Hero CTA or a persistent "New Request" button.

Example:

```
Title
[______________________________]

Description
[______________________________]

[ Create Request ]
```

Validation rules:

- Title: 2 to 100 characters.
- Description: 2 to 200 characters.

Validation errors are shown inline beneath each field. The form does not block on submit; errors appear as the user types or on blur.

The form closes on successful submission, the new request appears at the top of the list, and the inline success state is briefly highlighted.

---

# Authentication

Authentication is intentionally simple.

Required screens:

- Login
- Sign Up

Avoid:

- Password recovery
- Email verification
- Social login
- Multi-step onboarding

Authentication exists to support:

- Ownership
- Voting rules
- User accountability

The login screen supports an inline signup link and vice versa. Both forms include password requirements as helper text.

The **signup form** collects:

- Name (1–60 characters, trimmed)
- Email (validated for basic format, max 254 characters, lower-cased before submission)
- Password (4–72 bytes, ≥1 special character)
- **Confirm password** — required; must match. Zod `refine` enforces the match on the client. The API trusts the client and treats a matched pair as one field, but the client surface is two fields.

The **login form** collects:

- Email
- Password

After a successful login or signup, the user is redirected to `next` (when valid and same-origin) or `/` by default. Invalid `next` values silently fall back to `/`.

---

# Responsiveness

The application works well on:

- Mobile devices (priority 1)
- Tablets (priority 2)
- Desktop browsers (priority 3)

Tailwind breakpoints are used:

- Mobile: default (< 640px)
- Tablet: `sm` to `lg` (640–1024px)
- Desktop: `lg` and above (> 1024px)

---

# Accessibility

The interface provides:

- Sufficient color contrast (cyan-on-near-black and green-on-near-black both exceed WCAG AA).
- Visible focus states on every interactive element.
- Keyboard navigation support across the entire flow.
- Readable typography (minimum body 16px).
- A **single** `aria-live="polite"` region for vote count announcements (see *Voting Experience*).
- `prefers-reduced-motion` disables the vote animation.
- Form fields have associated labels; validation errors are announced via `aria-invalid` and `aria-describedby`.
- The hero image has descriptive `alt` text.
- Card lists use `role="list"` and items use `role="listitem"`.

Accessibility is not sacrificed for aesthetics.

---

# Loading, Empty, and Error States

### Loading

Skeleton cards matching the dimensions of a real card. Three skeletons are shown while the first page loads. Subsequent pages do not show skeletons; a small inline spinner is used at the bottom of the list.

### Empty

- Empty search: "No requests match your search." with a hint to clear the search input.
- Empty feed (no requests in the system): "Be the first to suggest a feature." with a CTA that opens the inline form.

### Error

- Failed vote: revert optimistic update, show a toast "Couldn't record your vote. Try again."
- Failed submit: inline error under the form, the form remains open with the user's input intact.
- Failed list load: full-section error state with a "Retry" button.

### Route errors

- A root-level React `<ErrorBoundary>` renders a recoverable error UI for uncaught render errors. It displays a generic message, a "Reload" button, and (if available) the request id from the last API call.
- Unmatched routes (e.g. `/foobar`) render a dedicated `404` view with a link back to `/` or `/login` depending on auth state. They do **not** redirect silently.

### Stale-token behavior

If the API returns `401` during a write (vote, submit), the optimistic state is reverted, the token is cleared, and the user is redirected to `/login?next=<currentPath>`. A toast explains: "Your session expired. Please log in again."

---

# CSP Reflection

The Content-Security-Policy defined in ARCHITECTURE is reflected in the frontend implementation:

- No inline scripts.
- No third-party fonts, scripts, or styles. Inter and Geist are self-hosted.
- No third-party analytics or tracking in the assessment scope.
- The static server (production) and Vite preview (production-like local) both set the CSP header on the served `index.html` — the CSP is not only an API response header.
- The HTML meta tag `<meta http-equiv="Content-Security-Policy" content="...">` mirrors the server header as a defense-in-depth measure for first-paint.
- `style-src 'self'` only; Tailwind emits static CSS at build time and no inline `<style>` is ever injected.

---

# Success Criteria

A successful design feels like a modern SaaS product launched in 2026.

A reviewer immediately understands:

- What SoundFlow is
- What users can do
- Which requests are most important
- How to participate

The final result looks intentional, polished, and product-focused rather than a traditional CRUD application.
