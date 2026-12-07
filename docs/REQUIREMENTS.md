# Vulnerable OTP Application v2 — Requirements Document

**Version**: 1.4
**Date**: 2026-12-07
**Status**: Delivered — all three phases implemented (labs L-01–L-14)

---

## 1. Project Overview

A rewrite of the original PHP OTP-bypass lab as a self-contained Go training platform. It is a DVWA-style application focused strictly on OTP, 2FA and authentication-flow vulnerabilities, with difficulty levels, flags and a multi-player scoreboard.

## 2. Goals & Success Criteria

- Teach OTP/2FA attack techniques from beginner to advanced level.
- Run with a single command (binary or Docker) on Linux, macOS and Windows.
- Success: all 14 labs, delivered over three release phases, work at all 4 difficulty levels, flags validate correctly, and the scoreboard works for multiple concurrent players.

## 3. Users & Stakeholders

| Role | Description |
|------|-------------|
| Player | Registers, attacks labs, submits flags, views the scoreboard |
| Admin (instructor) | Manages players, resets labs and scoreboard, configures the event |

## 4. Functional Requirements

### 4.1 Platform

- **FR-01**: Players can register with an invite code set by the admin, then log in to the platform. Platform authentication is secure and separate from the vulnerable lab code.
- **FR-02**: Each player has isolated lab state (lab users, OTPs, rate-limit counters), so one player's attacks do not affect another player.
- **FR-03**: Each lab has four difficulty levels: Low, Medium, High and Impossible. Impossible is the secure reference implementation and has no flag.
- **FR-04**: Solving a lab at a given level reveals a flag. Flags are unique per player (for example, an HMAC of player + lab + level) to prevent flag sharing.
- **FR-05**: Flag submission awards points, weighted by difficulty level.
- **FR-06**: A live scoreboard shows rank, points and solves per player.
- **FR-07**: Each lab and level has tiered hints. Unlocking a hint costs points (configurable).
- **FR-08**: A source viewer shows the handler code for the current level, including the Impossible (fixed) version.
- **FR-09**: A fake inbox / fake phone page shows delivered email and SMS OTPs and magic links per player.
- **FR-10**: Players can reset their own lab state. The admin can reset all state.
- **FR-11**: An admin panel provides player list, ban/delete, scoreboard reset, hint-cost settings and invite-code management.
- **FR-13**: The admin can export the scoreboard as CSV at the end of an event, then reset it for the next event. Scores do not persist across events.
- **FR-14**: Walkthroughs for each lab and level are published as Markdown in `docs/walkthroughs/`. They are not shown in the app.

### 4.2 Labs

| ID | Lab |
|----|-----|
| L-01 | OTP bypass via response tampering (original lab) |
| L-02 | OTP brute force with no rate limit |
| L-03 | Rate-limit bypass via headers or parameters (e.g. `X-Forwarded-For`) |
| L-04 | OTP reuse / no expiry |
| L-05 | OTP leaked in API response or debug field |
| L-06 | Weak or predictable OTP (time-seeded, short, static) |
| L-07 | TOTP secret exposure (re-fetchable QR/secret, weak secret) |
| L-08 | Backup code flaws (unlimited use, guessable) |
| L-09 | 2FA step skip via forced browsing |
| L-10 | Password-reset OTP not bound to user (IDOR) |
| L-11 | Magic link token flaws (no expiry, reusable, guessable) |
| L-12 | Remember-device cookie tampering |
| L-13 | Race condition on OTP verification |
| L-14 | 2FA disable without re-authentication (CSRF) |

### 4.3 Release Phases

| Phase | Scope |
|-------|-------|
| Phase 1 (MVP) | Full platform (FR-01 to FR-11, FR-13), Docker image, and labs L-01 to L-05 |
| Phase 2 | Labs L-06 to L-10 |
| Phase 3 | Labs L-11 to L-14 |

Each phase delivers its labs at all four difficulty levels, with hints, flags, source views and walkthroughs (FR-14).

### 4.4 Legacy Application

- **FR-12**: The original PHP application is kept, unchanged, in the `legacy/` folder for reference. It is not part of the v2 build.

## 5. Non-Functional Requirements

- **NFR-01 Portability**: Single static binary using Go `embed` for assets and templates. Pure-Go SQLite (`modernc.org/sqlite`), no CGO. Official Dockerfile and image.
- **NFR-02 Security**: Binds to `127.0.0.1` by default; prints a warning when bound to other interfaces. Platform auth, scoring and flag secrets are hardened.
- **NFR-03 Performance**: Supports about 50 concurrent players (classroom/workshop). Brute-force labs must not stall the server.
- **NFR-04 Reset**: Deleting the database file restores a clean state. Seed data loads on first run.
- **NFR-05 UI**: Server-rendered Go `html/template` pages, embedded in the binary. No SPA framework or frontend build step.
- **NFR-06 Extensibility**: Each lab is a self-contained module (handlers, templates, hints, metadata) so new labs are easy to add.

## 6. Constraints

- Go and SQLite only; no external services.
- OTP delivery is simulated only; no real SMS or email.
- Theme is limited to OTP, 2FA and authentication flows.
- No public hosted instance.

## 7. Out of Scope

- Non-auth vulnerabilities (SQL injection, XSS outside auth flows, etc.)
- Real SMS or email providers
- Public SaaS hosting or cloud multi-tenancy
- LLM/AI labs

## 8. Open Questions & Risks

| # | Question / Risk | Owner | Priority | Status |
|---|-----------------|-------|----------|--------|
| 1 | L-13 (race condition) must be reliably exploitable with SQLite write locking. | — | Medium | Resolved: the race is at the application layer (non-atomic check-then-consume across goroutines), not the DB. Vulnerable levels widen the TOCTOU window; impossible serialises it with a per-player mutex. |

## 9. Assumptions

- Players use their own attack tools (Burp Suite, curl, scripts) against the application.
- One admin account is created on first run via CLI flag or environment variable.
- English only.
