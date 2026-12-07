# Vulnerable OTP Application

A deliberately insecure training platform for learning **OTP and 2FA attack
techniques**. DVWA-style, but focused entirely on one-time-password and
two-factor authentication flaws. Each lab ships at four difficulty levels —
**low**, **medium**, **high** and **impossible** (the secure reference) — with
per-player flags, tiered hints, a source viewer, a fake inbox/phone for
delivered codes, and a multi-player scoreboard.

> ⚠️ This application is intentionally vulnerable. Run it only on an isolated,
> trusted machine. It binds to `127.0.0.1` by default. Never expose it to the
> public internet.

Version 2 is a ground-up rewrite in **Go + SQLite** (single binary, no CGO).
The original PHP application is preserved in [`legacy/`](legacy/).
See [`docs/REQUIREMENTS.md`](docs/REQUIREMENTS.md) for the full specification
and [`docs/walkthroughs/`](docs/walkthroughs/) for solutions.

## Quick start

### From source

```bash
go run .
```

Then open <http://127.0.0.1:8080>. On first run the server prints an **admin
password** and an **initial invite code** to the console. Use the invite code
to register a player at `/register`; use the admin account at `/admin` to
generate more invite codes and manage the event.

Flags:

```
-addr   address to listen on (default 127.0.0.1:8080)
-db     path to the SQLite database file (default vulnotp.db)
```

Environment variables:

```
VULNOTP_ADMIN_USER    admin username (default "admin")
VULNOTP_ADMIN_PASS    admin password (default: random, printed on first run)
VULNOTP_FLAG_SECRET   HMAC secret for flags (default: generated and stored)
```

Reset everything by deleting the database file (`vulnotp.db`).

Demo data: run with `-seed` to populate 5 demo players (password `Passw0rd!`), 10 spare invite codes, and a sample scoreboard — handy for workshops. It runs once on an empty database.

```bash
go run . -seed
```

### With Docker

```bash
docker build -t vulnotp .
docker run --rm -p 127.0.0.1:8080:8080 vulnotp
```

## Labs

**Phase 1**

| ID | Lab | Theme |
|----|-----|-------|
| L-01 | OTP Bypass via Response Tampering | Auth state trusts the client |
| L-02 | OTP Brute Force | Missing / ineffective rate limit |
| L-03 | Rate-Limit Bypass | Limit keyed on a spoofable identifier |
| L-04 | OTP Reuse / No Expiry | Codes not consumed, superseded, or expired |
| L-05 | OTP Leaked in Response | Code disclosed in body, comment, or header |

**Phase 2**

| ID | Lab | Theme |
|----|-----|-------|
| L-06 | Weak / Predictable OTP | Static, clock-derived, or too-short codes |
| L-07 | TOTP Secret Exposure | Secret readable or derivable |
| L-08 | Backup Code Flaws | Static, short, or reusable recovery codes |
| L-09 | 2FA Step Skip | Protected route misses the OTP check |
| L-10 | Password-Reset OTP IDOR | Reset not bound to the account |

**Phase 3**

| ID | Lab | Theme |
|----|-----|-------|
| L-11 | Magic Link Token Flaws | Token forgeable, enumerable, or mis-issued |
| L-12 | Remember-Device Cookie Tampering | Unsigned trusted-device cookie |
| L-13 | Race Condition on OTP Verify | Non-atomic check-then-consume (TOCTOU) |
| L-14 | Disable 2FA via CSRF | No CSRF token / no re-auth on disable |

All 14 labs are now implemented.

## How it works

- **Platform auth is secure** (bcrypt, server-side sessions, invite-gated
  registration). Only the labs are vulnerable, and only by design.
- **Each player is isolated**: lab accounts, OTP state and rate counters are
  keyed per player, so one player's attacks never affect another's.
- **Flags are per-player** HMACs, so they cannot be shared. Submit them on the
  dashboard to score; harder levels are worth more. Unlocking a hint costs
  points.

## Legacy application

The original PHP + Google Authenticator app lives in [`legacy/`](legacy/) with
its own [README](legacy/README.md). It is kept for reference and is not part of
the v2 build.

## License

GNU General Public License v3.0 — see [LICENSE](LICENSE).

## Author

**Mohammed Danish Amber** — [mohammeddanishamber.com](http://www.mohammeddanishamber.com)
