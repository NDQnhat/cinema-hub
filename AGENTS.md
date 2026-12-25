# AGENTS.md — Cinema Hub Engineering & AI Agent Standards

This repository contains the **Cinema Hub** 3-tier monorepo (`backend`, `user-web`, `admin-web`). Every AI Agent and engineer modifying code here MUST follow these invariants.

---

## 1. Repository Topology & Git Rules
- Three separate Git repositories (branch `master`):
  - `backend/` — Spring Boot 3.4.5 (Java 21, Gradle, MySQL 8, JPA/Hibernate)
  - `user-web/` — React 19 + TypeScript + Vite + Tailwind CSS + Zustand
  - `admin-web/` — React 19 + TypeScript + Vite + Ant Design + Tailwind CSS + Recharts
- Workspace root (`cinema_hub/`) stores shared governance docs (`AGENTS.md`, `CONTEXT.md`, `UI_DESIGN_SYSTEM.md`) and `.agent-state/`.
- **Git commit discipline:** Commit completed features logically per subproject repo. Never commit `.env`, secrets, `node_modules/`, `dist/`, or `build/`. Never run `git push` unless explicitly instructed.
- **Shell environment:** Windows PowerShell 5.1 — use `;` instead of `&&` / `||`, and check `$LASTEXITCODE` or `$?`.

---

## 2. Backend Engineering Invariants (`backend/`)

### 2.1. JSON & API Contract
- `application.properties` configures `spring.jackson.property-naming-strategy=SNAKE_CASE`.
- Java DTO `record` fields MUST be `camelCase` so Jackson deterministically serializes/deserializes `snake_case` JSON (`access_token`, `movie_id`, `full_name`).
- **Backward compatibility:** When extending existing Java `record` DTOs, always preserve overloaded constructors matching prior argument counts so existing unit tests and callers do not break.
- **Service constructor compatibility:** For cross-cutting dependencies injected into core services (`AuthServiceImpl`, `BookingServiceImpl`, `PaymentServiceImpl`, `SeatServiceImpl`), prefer `@Autowired(required = false)` optional fields with null-safe guards when existing unit tests instantiate the service via explicit constructor calls, OR update tests cleanly in the same commit.

### 2.2. Security & Access Control
- Every endpoint outside explicitly permitted public routes in `SecurityConfig` MUST enforce authentication + `@PreAuthorize(...)` role check.
- **IDOR Prevention:** User-owned resources (`Booking`, `Notification`, `RefundRequest`, `LoyaltyPoint`) MUST validate `resource.user.id.equals(principal.getUser().getId())` in service/controller and throw `AccessDeniedException` or `ForbiddenException` (mapped to HTTP `403`, never `500`).
- **Admin-only vs Staff privileges:**
  - `ROLE_STAFF` may check in tickets, create counter bookings for `ROLE_USER` customers, record counter payments, and view bookings/customers.
  - `ROLE_STAFF` MUST NOT issue refunds, approve/reject refund requests, modify loyalty rules, manage combos/prices/users' roles, or create `ADMIN`/`STAFF` accounts.
  - `ROLE_ADMIN` alone performs refunds and administrative configuration.
- **Email & OTP Security:**
  - Frontend MUST NEVER send email directly or receive plaintext OTPs in API responses.
  - OTPs MUST be generated server-side using `SecureRandom`, hashed with `PasswordEncoder` before DB persistence, time-limited (5 min), single-use, and rate-limited (`max 5 failed attempts -> 15 min block per email`).
  - Failed OTP verification increments MUST persist even when rejecting the request (`@Transactional(noRollbackFor = ...)` or separate transaction).
  - External OAuth tokens (`Google id_token`) MUST be verified server-side against Google JWKS (`iss`, `aud`, `exp`, `email_verified == true`), never trusting unverified client claims.
- **Secrets & Logging:** Never log plaintext OTPs, reset tokens, passwords, JWTs, or API keys. Never commit `.env`.

### 2.3. Concurrency, Database & Transactions
- `spring.jpa.open-in-view=false` — always `JOIN FETCH` or `@EntityGraph` relationships read during serialization to avoid `LazyInitializationException` and N+1 queries.
- Use `PESSIMISTIC_WRITE` locks (`@Lock(LockModeType.PESSIMISTIC_WRITE)`) with deterministic `ORDER BY id ASC` ordering when locking multiple seats or modifying inventory, promotions, bookings, refunds, OTP states, or loyalty balances.
- Never compute prices, discounts, loyalty points, or totals from client-supplied amounts — always recompute from authoritative DB entities/configs.
- External SMTP email calls MUST execute via `TransactionSynchronizationManager.afterCommit()` (when synchronization is active) and `@Async` (`EmailService`), so HikariCP DB connections are never held during network I/O.
- All `@Scheduled` background jobs MUST carry `@SchedulerLock` (`ShedLockConfig`).
- Keep `backend/src/main/resources/db/schema.sql` and `db/migration/V*.sql` synchronized with all JPA entity changes.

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
  - In `admin-web`, `ProtectedRoute` and `AuthContext` MUST remain fail-closed: `ADMIN` accesses `/admin/*` and `/staff/*`; `STAFF` accesses `/staff/*` only; `USER` is rejected on login and blocked from both routes.

### 3.2. UI & Code Quality
- Follow visual tokens and layout rules in `UI_DESIGN_SYSTEM.md`.
- Always provide loading states, clear Vietnamese user-facing error messages, empty states, and double-submit guards (`disabled` / `loading`) on mutating buttons.
- Do not add `console.log` debug statements.
- Keep `admin-web` routes code-split via `React.lazy` + `Suspense` inside `Dashboard.tsx`.

---

## 4. Mandatory Verification Gate Before Completion or Commit
1. **Backend:** `cd d:\PTIT-School\LTHDV\cinema_hub\backend; .\gradlew.bat test --no-daemon` -> **0 failures, 0 errors**.
2. **User Web:** `cd d:\PTIT-School\LTHDV\cinema_hub\user-web; npm run build` -> **exit code 0**.
3. **Admin Web:** `cd d:\PTIT-School\LTHDV\cinema_hub\admin-web; npm run build` -> **exit code 0**.
4. Review diffs to ensure zero unintended files or secrets before running `git commit`.
