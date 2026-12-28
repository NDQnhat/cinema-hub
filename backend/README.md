# Cinema Hub — Go Backend (`backend/`)

Primary backend API for **Cinema Hub**, written in Go (`1.26.1`) under `/api/v1` with MySQL 8 (`cinebooking_db`), HS256 JWT + `HttpOnly` refresh cookies, ShedLock cron jobs, SSE seat broadcasting, PayOS/SePay VietQR payments, VietQR bank directory, and Cloudinary public & private (`authenticated`, 10-minute signed URL) media storage.

> **Verification status:** `.\scripts\verify.ps1 -Race` passes **`21/21` packages** (`VET=0 BUILD=0 TEST=0`) and route parity passes **`194/194` routes** (`184` Java-matched + `3` Actuator + `7` Go extensions). Migrations `V0`–`V6` are applied live on `cinebooking_db`. Real Cloudinary private refund-proof upload requires populating `CLOUDINARY_*` keys in `backend/.env`.

---

## 1. Prerequisites

- **Go `1.26.1+`** (`go.mod` targets `go 1.26.1`)
- **GCC / MinGW-W64** (required only for `go test -race` on Windows, e.g., `CGO_ENABLED=1`)
- **MySQL 8** (optional for unit tests — unit/repository tests use `go-sqlmock` and `httptest`; live MySQL 8 is required to run the server or integration tests against an isolated DB)
- **Optional sibling `../backend-java/` directory** in the monorepo (when present locally, `TestRouteParityAgainstJavaControllers` live-parses the 38 concrete Java controllers; when absent in CI, it validates all 194 Go routes against the checked-in golden baseline)

### Direct Dependencies (`go.mod`)

| Module | Version | Purpose |
|---|---|---|
| `github.com/go-chi/chi/v5` | `v5.5.0` | HTTP router & `chi.Walk` route audit |
| `github.com/go-sql-driver/mysql` | `v1.11.0` | MySQL 8 driver (`database/sql`) |
| `github.com/go-playground/validator/v10` | `v10.30.6` | Request struct validation |
| `github.com/golang-jwt/jwt/v5` | `v5.4.0` | HS256 JWT access/refresh tokens |
| `github.com/makiuchi-d/gozxing` | `v0.1.1` | In-memory QR image decoding (`POST /staff/checkin/upload`) |
| `github.com/robfig/cron/v3` | `v3.0.1` | Cron scheduling with ShedLock |
| `golang.org/x/crypto` | `v0.62.0` | BCrypt password/OTP hashing |
| `golang.org/x/text` | `v0.45.0` | Unicode / Vietnamese normalization |
| `github.com/DATA-DOG/go-sqlmock` | `v1.5.2` | SQL unit/repository test mocking |

---

## 2. Configuration

Copy `.env.example` to `.env` inside `backend/` and populate values locally (never commit `.env`):

```powershell
Set-Location 'd:\PTIT-School\LTHDV\cinema_hub\backend'
Copy-Item .env.example .env
```

Key groups in `.env.example` (`48` keys total: all `31` keys from `../backend-java/.env.example` + `17` Go runtime keys):

- **Runtime & Server:** `APP_ENV`, `SERVER_PORT` (default `8080`), `CORS_ALLOWED_ORIGINS`, `TRUST_PROXY_HEADERS`, `SCHEDULER_ENABLED`, `MIGRATIONS_DIR`, `MIGRATIONS_ENABLED`, `FLYWAY_ENABLED`
- **Database (MySQL 8):** `DB_HOST`, `DB_PORT`, `DB_NAME`, `DB_USERNAME`, `DB_PASSWORD`, `DB_DSN`, `DB_MAX_OPEN_CONNS` (`10`), `DB_MAX_IDLE_CONNS` (`5`), `DB_CONN_TIMEOUT_MS`
- **Hibernate/Seeding compat keys:** `DDL_AUTO`, `SQL_INIT_MODE`, `DATA_SEEDER_ENABLED`
- **Security & JWT:** `JWT_SECRET` (must be `>= 32` non-whitespace bytes; fail-closed in production), `JWT_EXPIRATION_MS` (`900000`), `JWT_REFRESH_EXPIRATION_MS` (`604800000`), `COOKIE_SECURE`, `AUTH_REQUIRE_EMAIL_OTP` (`true`)
- **OAuth:** `GOOGLE_CLIENT_ID`
- **Email (STARTTLS SMTP):** `MAIL_HOST`, `MAIL_PORT`, `MAIL_USER_NAME`, `MAIL_APP_PASSWORD`, `MAIL_FROM_ADDRESS`, `MAIL_FROM_NAME`, `MAIL_SUPPORT_EMAIL`
- **Payments & QR:** `PAYOS_*`, `SEPAY_*` (real endpoint `https://my.sepay.vn/userapi/transactions/list`), `PAYMENT_WEBHOOK_SECRET`, `PAYMENT_MOCK_ENABLED` (`false`), `TICKET_QR_CHECKIN_URL`
- **Cloudinary Media & Private Refund Proofs:** `CLOUDINARY_CLOUD_NAME`, `CLOUDINARY_API_KEY`, `CLOUDINARY_API_SECRET`, `CLOUDINARY_UPLOAD_FOLDER` (`cinema-hub`), `CLOUDINARY_UPLOAD_PRESET`

> **Safety note:** Never commit `.env` or copy secret values into logs or docs. In `APP_ENV=production`, blank/weak `JWT_SECRET` values are rejected fail-closed.

---

## 3. Database Migrations

`migrations/` contains versioned SQL scripts `V0`–`V6` (`7` files):

- `V0__base_schema.sql`
- `V1__create_shedlock_table.sql`
- `V2__auth_otp_and_google_oauth.sql`
- `V3__refund_requests.sql`
- `V4__loyalty_config_and_tiers.sql`
- `V5__seed_demo_data.sql` (demo accounts `admin@cinema.local`, `staff@cinema.local`, `user@cinema.local`, movies, genres, cinemas, rooms, showtimes, combos, promotions, news)
- `V6__enhance_refund_requests.sql` (VietQR bank payout fields, Cloudinary private proof metadata, structured rejection reason code, `updated_at`)

When `MIGRATIONS_ENABLED=true`, the Go migration runner tracks applied versions and SHA-256 checksums in `go_schema_migrations` (separate from Flyway's `flyway_schema_history`) on a single pinned `*sql.Conn` with `multiStatements=true`, while the main API connection pool enforces `multiStatements=false`.

> **Database safety:** Use the independent **`cinebooking_db`** database for `backend/` — never drop, truncate, alter, or mutate a legacy `cinema_db` database.

---

## 4. Build, Run, Test & Race Verification

All commands use **Windows PowerShell 5.1** syntax (`;`, not `&&` / `||`) from `backend/`:

```powershell
Set-Location 'd:\PTIT-School\LTHDV\cinema_hub\backend'

# Run server (reads .env in cwd)
go run ./cmd/server

# Build binary
go build ./cmd/server

# Standard verification gate: vet + build + uncached tests
.\scripts\verify.ps1

# Full verification gate including race detector (requires gcc / CGO_ENABLED=1)
.\scripts\verify.ps1 -Race

# Direct route parity check (live-parses 38 concrete Java controllers if ../backend-java is present, else golden baseline)
go test -v -count=1 ./cmd/server -run 'TestRouteParity|TestParseJavaControllerMappings|TestProductionRouterComposition'
```

> `TestRouteParityAgainstJavaControllers` always asserts the `194/194` golden route set and forbidden routes. When the untracked local archive `../backend-java/src/main/java/com/ptit/movie/controller` is present, it also live-parses all 38 concrete Java controllers to detect drift.

---

## 5. Parity CLI (`cmd/parity`)

`cmd/parity` compares HTTP responses (status code, normalized headers, exact JSON structure and numbers via `big.Rat`, `null`-vs-omitted keys, and redacted `Set-Cookie` attributes) between two base URLs.

### Flags

| Flag | Default | Description |
|---|---|---|
| `--base-a` | *(required)* | Reference base URL (e.g., `http://localhost:8080/api/v1`) |
| `--base-b` | *(required)* | Candidate base URL (e.g., `http://localhost:8081/api/v1`) |
| `--suite` | `""` | Path to JSON suite file containing `{"name":"...","cases":[...]}` |
| `--method` | `GET` | HTTP method for single-request mode |
| `--path` | `""` | Relative request path for single-request mode |
| `--header` | *(repeatable)* | Request header `'Key: Value'` |
| `--body` | `""` | JSON/raw body for single-request mode |
| `--ignore-fields` | `timestamp,error_id,access_token,refresh_token,jti,started_at` | Comma-separated JSON keys to ignore |
| `--compare-headers` | `Content-Type,Retry-After,Set-Cookie` | Comma-separated headers to compare |
| `--timeout` | `10s` | Per-request timeout |

### Exit Codes

- `0` — All cases matched
- `1` — One or more diffs or request errors
- `2` — Invalid CLI flags, headers, or suite file

### Normalization & Safety

- `Content-Type` normalized for casing, spacing, and parameters.
- `Set-Cookie` values are replaced with `<REDACTED>` before printing/comparing while preserving `httponly`, `secure`, `path`, `samesite`, `domain`, and `max-age` attributes.
- JSON numbers compare via `math/big.Rat` (so `10` == `10.0`, while `9007199254740993` != `9007199254740992`).
- Distinguishes explicit JSON `null` from omitted keys.

### Examples

```powershell
# Single request comparison
go run ./cmd/parity --base-a http://localhost:8080/api/v1 --base-b http://localhost:8081/api/v1 --path /actuator/health

# JSON suite comparison with custom auth header
go run ./cmd/parity --base-a http://localhost:8080/api/v1 --base-b http://localhost:8081/api/v1 --suite .\parity-suite.json --timeout 10s
```

---

## 6. Architecture Summary

### 21 Go Packages

- **Commands (`2`):** `cmd/server`, `cmd/parity`
- **Platform (`10`):** `internal/config`, `internal/database`, `internal/domain`, `internal/httpx`, `internal/security`, `internal/cache`, `internal/mail`, `internal/scheduler`, `internal/server`, `internal/cloudinary`
- **Domains (`8`):** `internal/auth`, `internal/catalog`, `internal/admincatalog`, `internal/adminvenue`, `internal/adminops`, `internal/booking`, `internal/payment`, `internal/staff`

### Middleware Chain (`internal/server/router.go`)

```text
RequestID -> Logger -> Recoverer -> SecurityHeaders -> CORS -> Compress -> NoCacheAPI -> AuthRateLimit -> OptionalAuth
```

### Route Inventory — `194` Total Routes under `/api/v1`

| Go Package | Source | Routes | Auth / RBAC |
|---|---|---:|---|
| `internal/server` | Actuator (`health`, `info`, `metrics`) | `3` | `health` public (`when-authorized` details); `info`/`metrics` `ADMIN` |
| `internal/cloudinary` | `POST /uploads/image` | `1` | `STAFF` / `ADMIN` (folder RBAC; `refund-proofs` is `ADMIN`-only) |
| `internal/auth` | `AuthController` (1) | `14` | Public (rate-limited) / `RequireAuth` / `ADMIN` (`register-staff`) |
| `internal/catalog` | 8 client controllers | `27` | Public `GET`; `USER` (+ IDOR & check-in review rule) on combos/promotions/reviews |
| `internal/admincatalog` | 6 admin controllers | `32` | `ADMIN` only |
| `internal/adminvenue` | 5 admin controllers | `25` | `ADMIN` only |
| `internal/adminops` | 5 admin controllers | `24` | `ADMIN` only |
| `internal/booking` | 4 controllers + `PUT /bookings/{id}/refund-request` | `22` | Public seats/SSE; `USER`/`RequireAuth` (+ IDOR); `ADMIN` bookings |
| `internal/payment` | 5 controllers + banks/proof-url/staff SePay | `31` | Public webhooks & `GET /banks`; `USER`/`ADMIN` proof-url; `STAFF`/`ADMIN` SePay POS; `ADMIN` refunds/proof upload/loyalty/payments |
| `internal/staff` | 4 staff controllers (POS & QR check-in) | `15` | `STAFF` or `ADMIN` only (Vietnamese check-in error messages) |
| **Total** | **`184` Java-matched + `3` Actuator + `7` Go extensions** | **`194`** | Fail-closed RBAC + IDOR (`403`) |

**Go Extension Routes (`7`):**
- `GET /api/v1/banks` (cached VietQR bank directory with fallback list)
- `GET /api/v1/refunds/{id}/proof-url` (10-minute signed Cloudinary download URL, owner `USER` or `ADMIN`)
- `POST /api/v1/admin/refunds/{id}/proof` (`ADMIN` private Cloudinary upload)
- `PUT /api/v1/bookings/{id}/refund-request` (`USER` edit & resubmit rejected refund)
- `POST /api/v1/staff/payments/sepay/create` (`STAFF`/`ADMIN` counter POS VietQR)
- `GET /api/v1/staff/payments/sepay/check-status/{orderCode}` (`STAFF`/`ADMIN` counter POS status polling)
- `POST /api/v1/uploads/image` (authenticated Cloudinary upload with magic-byte & folder RBAC)

**Intentionally absent routes (verified by `route_parity_test.go`):**
- `GET /api/v1/admin/festivals/{id}`
- `POST /api/v1/staff/payments/{id}/refund`
- `DELETE /api/v1/staff/payments/{id}`
- `DELETE /api/v1/staff/bookings/{id}`
- `PUT /api/v1/staff/users/{id}`
- `DELETE /api/v1/staff/users/{id}`
- Framework-only Swagger/OpenAPI routes (`/swagger-ui.html`, `/v3/api-docs`)

### Contract, Caching, Scheduler & Shutdown

- **JSON & Envelopes:** `snake_case` naming, ISO-8601 timestamps, pointer-based nullable fields (`non_null` semantics preserving `0`/`false`/`""`), `ApiResponse` (`success`, `message`, `data`, `timestamp`), `ErrorResponse` (`success`, `message`, `code`, `errors`, `data`, `error_id`, `timestamp`), `PageResponse` (`content`, `page_no`, `page_size`, `total_elements`, `total_pages`, `last`).
- **In-memory caches (`internal/cache`):** `movies`, `seatMap`, `showtimes` (10-minute TTL, max 500 entries).
- **Scheduled jobs (ShedLock via `shedlock` table):**
  1. `purgeExpiredRefreshTokens` — cron `0 0 3 * * *` (`lockAtMostFor=10m`, `lockAtLeastFor=1m`)
  2. `purgeExpiredEmailOtps` — cron `0 30 3 * * *` (`lockAtMostFor=10m`, `lockAtLeastFor=1m`)
  3. `releaseExpiredHeldSeats` — every `60s` (`lockAtMostFor=50s`, `lockAtLeastFor=10s`)
  4. `cancelExpiredBookings` — every `60s` (`lockAtMostFor=50s`, `lockAtLeastFor=10s`)
  5. `sendUpcomingShowtimeReminders` — every `300s` (`lockAtMostFor=240s`, `lockAtLeastFor=30s`)
- **Graceful shutdown order (`cmd/server/main.go`):** `HTTP (15s, closes SSE hub)` -> `Scheduler (10s)` -> `Mail queue drain (10s)` -> `DB close`.

---

## 7. Known Limitations

- All automated tests run offline with `go-sqlmock` and `httptest`; **live MySQL 8 (`cinema_hub_go_test`), live Java `:8080` oracle parity diff, live STARTTLS SMTP, live Google JWKS fetch, and PayOS/SePay sandboxes** have not been executed.
- `../backend-java/build/libs/Movie-0.0.1-SNAPSHOT.jar` is stale (built `2026-06-11`, older than newest `../backend-java/src` edit on `2026-12-17`) and must not be used as a parity oracle without rebuilding in an isolated environment.
- `MovieAPI.postman_collection.json` in `../backend-java` is stale (`50` obsolete requests); use the `38` concrete Java controllers as the parity source of truth.
- Several non-blocking cross-wave `Medium` and `Low` items remain open (disclosed in [`.agent-state/final-audit-report.md`](.agent-state/final-audit-report.md)).
