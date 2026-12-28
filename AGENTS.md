# AGENTS.md — Cinema Hub Engineering & AI Agent Standards

This repository contains the **Cinema Hub** 3-tier monorepo (`backend`, `user-web`, `admin-web`). Every AI Agent and engineer modifying code here MUST follow these invariants.

---

## 1. Repository Topology & Git Rules
- Single monorepo Git repository (branch `main`, remote `origin`):
  - `backend/` — **Primary (and only tracked) backend**: Go 1.26.1 (`chi/v5`, `database/sql`, MySQL 8 `cinebooking_db`, JWT + HttpOnly refresh cookie, ShedLock, SSE, PayOS/SePay, Cloudinary)
  - `user-web/` — React 19 + TypeScript + Vite + Tailwind CSS + Zustand
  - `admin-web/` — React 19 + TypeScript + Vite + Ant Design + Tailwind CSS + Recharts
  - `backend-java/` — Legacy Spring Boot 3.4.5 archive (kept **untracked & gitignored** on local disk for reference only; never modify or commit unless explicitly requested)
- Workspace root (`cinema-hub/`) stores shared governance docs (`AGENTS.md`, `CONTEXT.md`, `README.md`, `UI_DESIGN_SYSTEM.md`).
- **Git commit discipline:** Commit completed features logically with clean scoped messages. Never commit `.env`, secrets, `node_modules/`, `dist/`, `build/`, `*.exe`, or `.agent-state/`. Never run `git push` unless explicitly instructed.
- **Shell environment:** Windows PowerShell 5.1 — use `;` instead of `&&` / `||`, and check `$LASTEXITCODE` or `$?`.

---

## 2. Backend Engineering Invariants (`backend/`)

### 2.1. JSON & API Contract
- All request/response structs MUST use explicit `snake_case` JSON tags (`access_token`, `movie_id`, `full_name`) matching `/api/v1` API conventions.
- Use pointer fields for optional/nullable values so `non_null` semantics preserve meaningful `0`, `false`, `""`, and `[]` values.
- Wrap responses in `httpx.ApiResponse` (`success`, `message`, `data`, `timestamp`), errors in `httpx.ErrorResponse`, and paginated results in `httpx.PageResponse`.

### 2.2. Security & Access Control
- Every endpoint outside explicitly permitted public routes MUST enforce authentication (`security.RequireAuth`) + role check (`security.RequireRole` / `security.RequireAnyRole`), fail-closed.
- **IDOR Prevention:** User-owned resources (`Booking`, `Notification`, `RefundRequest`, `LoyaltyPoint`, refund proof download URLs) MUST validate `resource.UserID == principal.ID` (or `ADMIN` override where allowed) and return HTTP `403`, never `500`.
- **Admin-only vs Staff privileges:**
  - `STAFF` may check in tickets, create counter bookings for `USER` customers, record counter payments (`CASH` / `SEPAY` VietQR), and view bookings/customers.
  - `STAFF` MUST NOT issue refunds, approve/reject refund requests, upload/view refund proofs, modify loyalty rules, manage combos/prices/users' roles, or create `ADMIN`/`STAFF` accounts.
  - `ADMIN` alone performs refunds, proof uploads, and administrative configuration.
- **Email & OTP Security:**
  - Frontend MUST NEVER send email directly or receive plaintext OTPs in API responses.
  - OTPs MUST be generated server-side using `crypto/rand`, hashed with BCrypt before DB persistence, time-limited (5 min), single-use, and rate-limited (`max 5 failed attempts -> 15 min block per email`).
  - Failed OTP verification increments MUST persist even when rejecting the request.
  - External OAuth tokens (`Google id_token`) MUST be verified server-side against Google JWKS (`iss`, `aud`, `exp`, `email_verified == true`), never trusting unverified client claims.
- **Cloudinary & Uploads:**
  - Validate file magic bytes (JPEG/PNG/GIF/WebP; block SVG/HTML), enforce size caps (5 MiB), and enforce folder RBAC.
  - Refund proofs (`refund-proofs`) MUST upload as `type=authenticated` (admin-only) and serve exclusively through short-lived server-signed download URLs (`10 minutes` TTL) after IDOR verification.
- **Secrets & Logging:** Never log plaintext OTPs, reset tokens, passwords, JWTs, or API keys. Never commit `.env`.

### 2.3. Concurrency, Database & Transactions
- Use independent database **`cinebooking_db`** for `backend/` (never mutate legacy `cinema_db`).
- Use `SELECT ... FOR UPDATE` row locks with deterministic `ORDER BY id ASC` ordering inside explicit transactions (`database.WithTx`) when locking multiple seats or modifying inventory, promotions, bookings, refunds, OTP states, or loyalty balances.
- Never compute prices, discounts, loyalty points, or totals from client-supplied amounts — always recompute from authoritative DB entities/configs.
- External SMTP email calls MUST execute asynchronously after transaction commit (`mail.Service` buffered queue) so DB connections are never held during network I/O.
- All scheduled background jobs (`internal/scheduler`) MUST acquire distributed locks via MySQL `shedlock` (`database.AcquireShedLock`).
- Keep versioned SQL migrations in `backend/migrations/V*.sql` additive and tracked via `go_schema_migrations`.
- Graceful shutdown order: `HTTP (15s, closes SSE hub)` -> `Scheduler (10s)` -> `Mail queue drain (10s)` -> `DB close`.

---

## 3. Frontend Engineering Invariants (`user-web/` & `admin-web/`)

### 3.1. Contract Resilience & Security
- **Adapters (`user-web/src/api/adapters.ts`, `admin-web/src/admin/apis/cores/*.apis.ts`):**
  - Read both `snake_case` and `camelCase` response properties cleanly.
  - Send `snake_case` JSON bodies matching backend DTOs.
- **XSS / Injection:**
  - Any rich HTML content MUST pass through `sanitizeHtml` (`DOMParser` strict whitelist).
  - Any dynamic CSS `backgroundImage: url(...)` in `admin-web` MUST pass through `safeCssUrl`.
  - Any CSV export MUST neutralize formula prefixes (`=`, `+`, `-`, `@`, `\t`, `\r`).
  - External links with `target="_blank"` MUST include `rel="noopener noreferrer"`.
  - Redirect targets after login/payment MUST validate relative paths or `https:` URLs to prevent Open Redirect.
- **Auth State & RBAC:**
  - Refresh tokens reside in `HttpOnly` cookies only (`withCredentials: true`). Never store refresh tokens in `localStorage`.
  - In `admin-web`, `ProtectedRoute` and `AuthContext` MUST remain fail-closed: `ADMIN` accesses `/admin/*` and `/staff/*` (defaulting to `/admin/dashboard`); `STAFF` accesses `/staff/*` only; `USER` is rejected on login and blocked from both routes.

### 3.2. UI & Code Quality
- Follow visual tokens and layout rules in `UI_DESIGN_SYSTEM.md`.
- Always provide loading states, clear Vietnamese user-facing error messages, empty states, and double-submit guards (`disabled` / `loading`) on mutating buttons.
- Do not add `console.log` debug statements.
- Keep `admin-web` routes code-split via `React.lazy` + `Suspense` inside `Dashboard.tsx`.

---

## 4. Mandatory Verification Gate Before Completion or Commit
1. **Backend Go:** `cd d:\PTIT-School\LTHDV\cinema_hub\backend; .\scripts\verify.ps1 -Race` (plus `gofmt -l .` clean) -> **VET=0 BUILD=0 TEST=0**.
2. **User Web:** `cd d:\PTIT-School\LTHDV\cinema_hub\user-web; npm run lint; npm run test:coverage; npm run build` -> **exit code 0** (0 ESLint errors/warnings, Vitest pass).
3. **Admin Web:** `cd d:\PTIT-School\LTHDV\cinema_hub\admin-web; npm run lint; npm run test:coverage; npm run build` -> **exit code 0** (0 ESLint errors/warnings, Vitest pass).
4. Review `git status` and diffs to ensure zero unintended files or secrets before running `git commit`.
