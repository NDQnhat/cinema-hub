"""
Cinema Hub Spring Boot (backend/) -> Go (backend-go/) Multi-Wave Migration Workflow.

Executes Option 2 sequentially across Waves 0..6:
  For each Wave:
    1. deep-investigation (read Java source -> wave-<id>-investigation.md)
    2. plan               (design Go slice -> wave-<id>-plan.md)
    3. complex-task-execution (implement Go code + tests + verify -> wave-<id>-verification.md)
    4. final-audit        (independent skeptical reviewer)
    5. Bounded repair + delta re-audit loop (max 2 attempts if NOT_READY or Critical/High findings)

Strict Isolation:
  - Only write inside d:\\PTIT-School\\LTHDV\\cinema_hub\\backend-go\\
  - backend/, user-web/, admin-web/, and root .agent-state/ are strictly READ-ONLY.
  - Never print/copy secret values from backend/.env.
  - Never drop/truncate/mutate real cinema_db.

Optional Args:
  - start_index (int, default 0): index in WAVES to start from (0..8)
  - end_index   (int, default 8): index in WAVES to stop after (inclusive)
  - max_repairs (int, default 2): repair + re-audit attempts per wave
"""

import json

ROOT = r"d:\PTIT-School\LTHDV\cinema_hub"
BACKEND_JAVA = r"d:\PTIT-School\LTHDV\cinema_hub\backend"
BACKEND_GO = r"d:\PTIT-School\LTHDV\cinema_hub\backend-go"
STATE_DIR = r"d:\PTIT-School\LTHDV\cinema_hub\backend-go\.agent-state"

SKILL_INVESTIGATE = r"C:\Users\DELL\.gemini\config\skills\deep-investigation\SKILL.md"
SKILL_EXECUTE = r"C:\Users\DELL\.gemini\config\skills\complex-task-execution\SKILL.md"
SKILL_AUDIT = r"C:\Users\DELL\.gemini\config\skills\final-audit\SKILL.md"

COMMON_RULES = f"""
HARD INVARIANTS (MUST NEVER BE VIOLATED):
1. Isolation: Write/create/edit/delete files ONLY inside `{BACKEND_GO}`.
   `{BACKEND_JAVA}`, `user-web/`, `admin-web/`, and `{ROOT}\\.agent-state\\` are STRICTLY READ-ONLY.
2. Shell: Windows PowerShell 5.1 — use `;` (NOT `&&` or `||`) and check `$LASTEXITCODE`.
3. Secrets: NEVER read, print, copy, log, or embed secret values from `{BACKEND_JAVA}\\.env`. Only inspect `.env.example` or key names.
4. Database Safety: NEVER drop, truncate, alter, or mutate the real `cinema_db` database. Use mocked SQL (`sqlmock` / interfaces / httptest) for unit tests, and only touch an isolated temporary database (`cinema_hub_go_test`) if explicitly safe.
5. API Contract Compatibility:
   - Base context path: `/api/v1`
   - JSON naming: `snake_case` matching Spring Boot (`spring.jackson.property-naming-strategy=SNAKE_CASE`)
   - Null omission: mirror `spring.jackson.default-property-inclusion=non_null` carefully (do NOT accidentally drop meaningful `0` / `false` / `""` numeric/bool/required fields with sloppy `omitempty`; use pointers for nullable fields!)
   - Date/time serialization: ISO-8601 strings (not Unix timestamps)
   - Envelope: `ApiResponse` (`success`, `message`, `data`, `timestamp`) and `ErrorResponse` (`success`, `message`, `code`, `errors`, `data`, `error_id`, `timestamp`)
   - Error messages & HTTP status codes must match `GlobalExceptionHandler.java` (400/401/403/404/409/429/500).
6. Security & Concurrency:
   - Enforce RBAC (`ADMIN`, `STAFF`, `USER`) fail-closed; `STAFF` MUST NOT refund, approve/reject refunds, change loyalty rules, manage combos/prices/roles, or create ADMIN/STAFF accounts.
   - Enforce IDOR checks (`resource.user_id == authUser.ID`) returning HTTP 403.
   - Use parameterized SQL only (zero string-interpolated user input).
   - Use `SELECT ... FOR UPDATE` with deterministic `ORDER BY id ASC` for multi-row locks.
   - External SMTP / SSE broadcasts MUST run AFTER `tx.Commit() == nil` (`AfterCommit`), never while holding a DB transaction.
   - Constant-time HMAC / secret comparison (`hmac.Equal` / `subtle.ConstantTimeCompare`).
   - OTP failed attempts MUST persist even when rejecting the request (`noRollbackFor` semantics -> commit counter update before returning error!).
7. Zero Stubs: Do NOT leave TODO/FIXME/mock/placeholder endpoints or fake-green tests. Wire every controller route into the real router in `{BACKEND_GO}`.
8. Keep `{BACKEND_GO}\\.agent-state\\` updated concisely as the durable ledger.
"""

WAVES = [
    {
        "id": "0",
        "name": "Wave 0: Foundation, Schema, Core Runtime & Parity Runner",
        "scope": (
            "Initialize Go module `cinema-hub-backend-go` (`go 1.26`) inside `backend-go/` using "
            "`go-chi/chi/v5`, `go-sql-driver/mysql`, `golang-jwt/jwt/v5`, `golang.org/x/crypto/bcrypt`, "
            "`go-playground/validator/v10`, `robfig/cron/v3`, `DATA-DOG/go-sqlmock` (tests). "
            "Build: "
            "(1) `internal/config` loading all env keys from `backend/.env.example` (plus `backend-go/.env.example`); "
            "(2) `migrations/` copying `V0__base_schema.sql` .. `V4__loyalty_config_and_tiers.sql` verbatim from `backend/src/main/resources/db/migration/` + `internal/database` MySQL pool, idempotent Go migration runner (using its own `go_schema_migrations` table so it never conflicts with Flyway), `WithTx` with `AfterCommit` callback registry, and `ShedLock` MySQL JDBC-compatible distributed lock helper against table `shedlock` (`NOW(3)` DB time); "
            "(3) `internal/domain` with ALL 23 Java enums (`entity/enums/*.java`) + custom error types mirroring `exception/*.java` (`BaseException`, `BusinessException`, `ConflictException`, `ForbiddenException`, `ResourceNotFoundException`, `SoftDeleteBlockedException`, `TooManyRequestsException`, `UnauthorizedException`) + converter helpers matching `GenderConverter` / `HallTypeConverter`; "
            "(4) `internal/httpx` (`ApiResponse`, `ErrorResponse`, `PageResponse` matching Spring Page JSON, centralized error writer mirroring `GlobalExceptionHandler.java`, `request_id` middleware, `slog` request logger, gzip compression, `NoCacheApiFilter`, CORS matching `SecurityConfig.java`, security headers `X-Content-Type-Options`, `X-Frame-Options: DENY`, `Referrer-Policy`, `go-playground/validator/v10` formatter, JSON decode/encode helpers); "
            "(5) `internal/security` (JWT HS256 compatible with JJWT `JwtUtil.java`, BCrypt password encoder/verifier, `AuthPrincipal`, `RequireAuth`/`OptionalAuth`/`RequireRole`/`RequireAnyRole` middleware, `AuthRateLimit` per-IP sliding-window middleware matching exact paths & limits 20/10/30 per 60s from `AuthRateLimitFilter.java`, `AuthEntryPoint` 401 & `AccessDeniedHandler` 403 JSON responses); "
            "(6) `internal/cache` (in-memory thread-safe TTL cache for `movies`, `seatMap`, `showtimes`, 10m TTL, max 500 entries + invalidation API); "
            "(7) `internal/mail` (STARTTLS SMTP client + bounded async worker pool + HTML template renderer matching `EmailTemplateService.java` & `EmailService.java`, no-op safe when unconfigured); "
            "(8) `internal/scheduler` (wrapping `robfig/cron/v3` + `database.ShedLock` with graceful shutdown); "
            "(9) `internal/server` (chi router builder with `/api/v1` base path, `/api/v1/actuator/health` public, `/api/v1/actuator/info` & `/api/v1/actuator/metrics` ADMIN-only, JSON 404 mirroring `NoResourceFoundException`, route registration hook interface `RegisterRoutes`); "
            "(10) `cmd/server/main.go` (graceful shutdown, env loading, scheduler start/stop, pool close); "
            "(11) `cmd/parity/main.go` (HTTP Golden Parity Runner comparing status, selected headers like `Set-Cookie`/`Retry-After`/`Content-Type`, JSON structure/values ignoring dynamic fields like `timestamp`/`error_id`/tokens, plus optional suite JSON input and unit tests!); "
            "(12) `scripts/verify.ps1` running `go vet ./...`, `go build ./...`, `go test ./...`. "
            "Do NOT touch any Java/FE files."
        ),
        "java_sources": [
            "build.gradle",
            "src/main/resources/application.properties",
            ".env.example",
            "src/main/resources/db/migration/",
            "src/main/java/com/ptit/movie/entity/enums/",
            "src/main/java/com/ptit/movie/entity/converter/",
            "src/main/java/com/ptit/movie/exception/",
            "src/main/java/com/ptit/movie/config/",
            "src/main/java/com/ptit/movie/filter/",
            "src/main/java/com/ptit/movie/security/",
            "src/main/java/com/ptit/movie/dto/response/ApiResponse.java",
            "src/main/java/com/ptit/movie/dto/response/ErrorResponse.java",
            "src/main/java/com/ptit/movie/service/EmailService.java",
            "src/main/java/com/ptit/movie/service/EmailTemplateService.java",
        ],
        "expected_endpoints": 3,
    },
    {
        "id": "1",
        "name": "Wave 1: Public Read-Only Catalog (8 controllers, 27 endpoints)",
        "scope": (
            "Port all 8 catalog/content client controllers and their underlying services, DTOs, repositories, "
            "cache usage, and `MovieSpecification` dynamic SQL filter (27 HTTP endpoints total). "
            "Note: `SeatController` is intentionally deferred to Wave 4 with Booking & SSE. "
            "Check `SecurityConfig.java` carefully: GET `/movies/**`, `/genres/**`, `/cinemas/**`, `/showtimes/**`, "
            "`/combos/**`, `/reviews/**`, `/promotions/public` are public; mutating endpoints like POST `/reviews/**` "
            "and non-public `/promotions/**` require auth — verify EXACT method/path rules directly from Java controllers!"
        ),
        "java_sources": [
            "src/main/java/com/ptit/movie/controller/client/MovieController.java",
            "src/main/java/com/ptit/movie/controller/client/GenreController.java",
            "src/main/java/com/ptit/movie/controller/client/CinemaController.java",
            "src/main/java/com/ptit/movie/controller/client/ShowtimeController.java",
            "src/main/java/com/ptit/movie/controller/client/ComboController.java",
            "src/main/java/com/ptit/movie/controller/client/ReviewController.java",
            "src/main/java/com/ptit/movie/controller/client/PromotionController.java",
            "src/main/java/com/ptit/movie/controller/client/NewsController.java",
            "src/main/java/com/ptit/movie/repository/specification/MovieSpecification.java",
        ],
        "expected_endpoints": 27,
    },
    {
        "id": "2",
        "name": "Wave 2: Auth, Email OTP, Google OAuth & Purge Crons (1 controller, 14 endpoints)",
        "scope": (
            "Port `AuthController` (14 endpoints), `AuthServiceImpl`, `OtpServiceImpl`, "
            "`GoogleTokenVerifierService`, refresh token repository & rotation, HttpOnly refresh cookie (`Set-Cookie`), "
            "`register-staff` (ADMIN-only), `AUTH_REQUIRE_EMAIL_OTP` toggle, and the 2 ShedLock cron jobs: "
            "`purgeExpiredRefreshTokens` (`0 0 3 * * *`) and `purgeExpiredEmailOtps` (`0 30 3 * * *`). "
            "CRITICAL: `OtpServiceImpl` uses `@Transactional(noRollbackFor = ...)` so failed OTP attempts and "
            "15-minute `blocked_until` lockout MUST commit to DB before returning HTTP 400/429! "
            "Also enforce `SecureRandom` (`crypto/rand`), BCrypt OTP/reset-token hash, 5-min TTL, 60s resend cooldown, "
            "5 sends/hour window, AfterCommit SMTP email dispatch, zero plaintext OTP/token logging, "
            "and Google JWKS RSA verification (`iss`, `aud`, `exp`, `email_verified == true`) with cached keys and HTTP timeouts. "
            "Port tests matching `AuthControllerMappingTest`, `JwtSecurityTest`, `AuthServiceImplTest`, `OtpAndGoogleAuthTest`."
        ),
        "java_sources": [
            "src/main/java/com/ptit/movie/controller/auth/AuthController.java",
            "src/main/java/com/ptit/movie/service/impl/AuthServiceImpl.java",
            "src/main/java/com/ptit/movie/service/impl/OtpServiceImpl.java",
            "src/main/java/com/ptit/movie/service/impl/GoogleTokenVerifierService.java",
            "src/main/java/com/ptit/movie/repository/UserRepository.java",
            "src/main/java/com/ptit/movie/repository/RefreshTokenRepository.java",
            "src/main/java/com/ptit/movie/repository/EmailOtpRepository.java",
            "src/main/java/com/ptit/movie/security/jwt/JwtUtil.java",
            "src/test/java/com/ptit/movie/service/impl/OtpAndGoogleAuthTest.java",
            "src/test/java/com/ptit/movie/service/impl/AuthServiceImplTest.java",
        ],
        "expected_endpoints": 14,
    },
    {
        "id": "3a",
        "name": "Wave 3A: Admin Catalog & Content (6 controllers, 32 endpoints)",
        "scope": (
            "Port 6 ADMIN-only catalog/content controllers (all protected by `RequireRole(\"ADMIN\")`, matching `BaseAdminController`): "
            "`AdminActorController` (5), `AdminDirectorController` (5), `AdminGenreController` (5), "
            "`AdminMovieController` (8), `AdminNewsController` (5), `AdminFestivalController` (4). "
            "Include soft-delete blocking (`SoftDeleteBlockedException` -> 409 `SOFT_DELETE_BLOCKED` with `data` preview), "
            "Vietnamese unique slug normalization, principal author binding on news/festivals, cache invalidation on `movies`."
        ),
        "java_sources": [
            "src/main/java/com/ptit/movie/controller/admin/AdminActorController.java",
            "src/main/java/com/ptit/movie/controller/admin/AdminDirectorController.java",
            "src/main/java/com/ptit/movie/controller/admin/AdminGenreController.java",
            "src/main/java/com/ptit/movie/controller/admin/AdminMovieController.java",
            "src/main/java/com/ptit/movie/controller/admin/AdminNewsController.java",
            "src/main/java/com/ptit/movie/controller/admin/AdminFestivalController.java",
            "src/test/java/com/ptit/movie/service/NewsPostServiceTest.java",
        ],
        "expected_endpoints": 32,
    },
    {
        "id": "3b1",
        "name": "Wave 3B1: Admin Venue & Scheduling (5 controllers, 25 endpoints)",
        "scope": (
            "Port 5 ADMIN-only venue/scheduling controllers (all `RequireRole(\"ADMIN\")`, matching `BaseAdminController`): "
            "`AdminCinemaController` (7), `AdminScreenController` (6), `AdminScreenSeatController` (6), "
            "`AdminSeatTypeController` (1), `AdminShowtimeController` (5). "
            "Include `PESSIMISTIC_WRITE` (`SELECT ... FOR UPDATE`) room lock where Java uses it, "
            "cache invalidation (`showtimes`, `seatMap`, `movies`), soft-delete preview/blocking (`409 SOFT_DELETE_BLOCKED`), "
            "and check overlap validation for showtimes in `ShowtimeServiceImpl`."
        ),
        "java_sources": [
            "src/main/java/com/ptit/movie/controller/admin/AdminCinemaController.java",
            "src/main/java/com/ptit/movie/controller/admin/AdminScreenController.java",
            "src/main/java/com/ptit/movie/controller/admin/AdminScreenSeatController.java",
            "src/main/java/com/ptit/movie/controller/admin/AdminSeatTypeController.java",
            "src/main/java/com/ptit/movie/controller/admin/AdminShowtimeController.java",
            "src/main/java/com/ptit/movie/service/impl/ShowtimeServiceImpl.java",
        ],
        "expected_endpoints": 25,
    },
    {
        "id": "3b2",
        "name": "Wave 3B2: Admin Pricing, Combos, Promotions, Users & Dashboard (5 controllers, 24 endpoints)",
        "scope": (
            "Port 5 ADMIN-only ops/pricing/user/dashboard controllers (all `RequireRole(\"ADMIN\")`, matching `BaseAdminController`): "
            "`AdminPriceTicketController` (5), `AdminComboController` (5), `AdminPromotionController` (5), "
            "`AdminUserController` (7), `AdminDashboardController` (2). "
            "Include real aggregate SQL queries for `AdminDashboardController`, role/status safety checks on `AdminUserController`, "
            "stock/price validation and soft-delete previews where implemented in Java, cache invalidation where relevant, "
            "and port tests matching `PriceConfigServiceTest` and `AdminComboServiceTest`."
        ),
        "java_sources": [
            "src/main/java/com/ptit/movie/controller/admin/AdminPriceTicketController.java",
            "src/main/java/com/ptit/movie/controller/admin/AdminComboController.java",
            "src/main/java/com/ptit/movie/controller/admin/AdminPromotionController.java",
            "src/main/java/com/ptit/movie/controller/admin/AdminUserController.java",
            "src/main/java/com/ptit/movie/controller/admin/AdminDashboardController.java",
            "src/test/java/com/ptit/movie/service/PriceConfigServiceTest.java",
            "src/test/java/com/ptit/movie/service/impl/AdminComboServiceTest.java",
        ],
        "expected_endpoints": 24,
    },
    {
        "id": "4",
        "name": "Wave 4: Core Booking, Seat Hold, Anti-Gap, SSE Realtime, Notifications & 3 Crons (4 controllers, 21 endpoints)",
        "scope": (
            "Port the tightly-coupled booking/seat/SSE/notification cluster TOGETHER so SSE and writers share the same Go runtime: "
            "`SeatController` (2 incl. SSE stream), `BookingController` (8), `NotificationController` (5), `AdminBookingController` (6). "
            "Port `SeatEventPublisher` (Go `http.Flusher` SSE hub: `connected` + `seat-update` JSON events, 500/showtime, 5000 total, 5m timeout, safe cleanup on `ctx.Done()`), "
            "`SeatSelectionRuleValidator` (anti-single-seat-gap rule!), `SeatServiceImpl` (`SELECT ... FOR UPDATE ORDER BY id ASC`), "
            "`BookingServiceImpl` (699 LOC — authoritative DB pricing, combo stock reservation/restore, promotion apply/rollback, ticket creation, loyalty reversal hooks), "
            "`NotificationServiceImpl`, and 3 ShedLock cron jobs: `releaseExpiredHeldSeats` (60s), `cancelExpiredBookings` (60s), `sendUpcomingShowtimeReminders` (300s). "
            "IDOR checks on bookings & notifications returning 403. ALL SSE publishes & emails run in `AfterCommit`. "
            "Include concurrency/race unit tests for SSE hub & seat-gap validator & booking state transitions."
        ),
        "java_sources": [
            "src/main/java/com/ptit/movie/controller/client/SeatController.java",
            "src/main/java/com/ptit/movie/controller/client/BookingController.java",
            "src/main/java/com/ptit/movie/controller/client/NotificationController.java",
            "src/main/java/com/ptit/movie/controller/admin/AdminBookingController.java",
            "src/main/java/com/ptit/movie/service/SeatEventPublisher.java",
            "src/main/java/com/ptit/movie/service/impl/SeatServiceImpl.java",
            "src/main/java/com/ptit/movie/service/impl/BookingServiceImpl.java",
            "src/main/java/com/ptit/movie/service/impl/NotificationServiceImpl.java",
            "src/main/java/com/ptit/movie/service/impl/PromotionServiceImpl.java",
            "src/test/java/com/ptit/movie/service/SeatSelectionRuleValidatorTest.java",
            "src/test/java/com/ptit/movie/service/SeatEventPublisherTest.java",
            "src/test/java/com/ptit/movie/service/impl/BookingServiceImplTest.java",
            "src/test/java/com/ptit/movie/service/ExtendedBookingServiceTest.java",
        ],
        "expected_endpoints": 21,
    },
    {
        "id": "5a",
        "name": "Wave 5A: Payments (PayOS, SePay, Cash, Mock, Webhooks), Refunds & Loyalty (5 controllers, 26 endpoints)",
        "scope": (
            "Port `PaymentController` (8), `LoyaltyController` (4), `AdminPaymentController` (7), "
            "`AdminRefundController` (3), `AdminLoyaltyController` (4). "
            "Port `PaymentServiceImpl` (1,159 LOC), `PayOsClient` (253 LOC, HMAC-SHA256 sorted params + constant-time `hmac.Equal`), "
            "SePay VietQR + bank transaction polling + duplicate tx guard, mock toggle (default false), webhook amount/status/late-callback validation "
            "(reject callbacks on EXPIRED/CANCELLED/REFUNDED or taken seats cleanly), "
            "`RefundServiceImpl` (404 LOC — Admin-only approve/reject, customer submit only for own PAID booking >=12h before showtime with no USED ticket; "
            "full atomic reversal of payment/booking/ticket/seats/SSE/combo/promotion/loyalty + AuditLog + Notification + AfterCommit HTML email), "
            "`MembershipServiceImpl` (606 LOC — configurable tiers, idempotent earn on PAID, redeem on PENDING/CONFIRMED, reverse on REFUNDED). "
            "Also wire any loyalty/payment hooks back into Wave 4 Booking cancel/expire flows cleanly!"
        ),
        "java_sources": [
            "src/main/java/com/ptit/movie/controller/client/PaymentController.java",
            "src/main/java/com/ptit/movie/controller/client/LoyaltyController.java",
            "src/main/java/com/ptit/movie/controller/admin/AdminPaymentController.java",
            "src/main/java/com/ptit/movie/controller/admin/AdminRefundController.java",
            "src/main/java/com/ptit/movie/controller/admin/AdminLoyaltyController.java",
            "src/main/java/com/ptit/movie/service/impl/PaymentServiceImpl.java",
            "src/main/java/com/ptit/movie/service/impl/PayOsClient.java",
            "src/main/java/com/ptit/movie/service/impl/RefundServiceImpl.java",
            "src/main/java/com/ptit/movie/service/impl/MembershipServiceImpl.java",
            "src/test/java/com/ptit/movie/service/impl/PaymentServiceImplTest.java",
            "src/test/java/com/ptit/movie/service/impl/RefundWorkflowTest.java",
            "src/test/java/com/ptit/movie/service/impl/MembershipServiceImplTest.java",
            "src/test/java/com/ptit/movie/service/impl/AuditGapRemediationTest.java",
        ],
        "expected_endpoints": 26,
    },
    {
        "id": "5b",
        "name": "Wave 5B: Staff POS, Counter Bookings/Payments, Customers & QR Check-in (4 controllers, 15 endpoints)",
        "scope": (
            "Port `StaffController` (2 incl. multipart `qrImage` upload decoded using `github.com/makiuchi-d/gozxing` — validate size/type!), "
            "`StaffBookingController` (5), `StaffPaymentController` (5), `StaffUserController` (3). "
            "Enforce `RequireAnyRole(\"STAFF\", \"ADMIN\")` and strictly forbid `STAFF` from refunding, modifying roles, "
            "creating ADMIN/STAFF accounts, or altering loyalty/combo/price configs! "
            "Wire counter POS booking, combo add-on, CASH/SEPAY recording, customer lookup & `ROLE_USER` quick-create, "
            "ticket check-in locking (`FOR UPDATE`). Port tests matching `StaffPortalSecurityTest` & `StaffServiceImplTest`."
        ),
        "java_sources": [
            "src/main/java/com/ptit/movie/controller/staff/StaffController.java",
            "src/main/java/com/ptit/movie/controller/staff/StaffBookingController.java",
            "src/main/java/com/ptit/movie/controller/staff/StaffPaymentController.java",
            "src/main/java/com/ptit/movie/controller/staff/StaffUserController.java",
            "src/main/java/com/ptit/movie/service/impl/StaffServiceImpl.java",
            "src/test/java/com/ptit/movie/controller/staff/StaffPortalSecurityTest.java",
            "src/test/java/com/ptit/movie/service/impl/StaffServiceImplTest.java",
        ],
        "expected_endpoints": 15,
    },
    {
        "id": "6",
        "name": "Wave 6: Full 184-Endpoint Route Audit, Race Tests, Parity Harness & Global Final Audit",
        "scope": (
            "Comprehensive whole-project verification inside `backend-go/`: "
            "(1) Programmatically enumerate ALL HTTP method+path mappings from the 38 concrete Java controllers in `backend/` "
            "and diff them 1-to-1 against `backend-go` registered chi routes (`chi.Walk` test!), proving 184/184 route + HTTP method coverage "
            "(plus Actuator health/info/metrics) — fix any missing/mismatched route immediately! "
            "(2) Run `go vet ./...`, `go build ./...`, `go test ./...`, and attempt `go test -race ./...` (record exact output & status). "
            "(3) Run `cmd/parity` tests and verify the parity runner works end-to-end against two `httptest` / mock servers (and check safely if live Spring oracle can be tested without touching `cinema_db` or stale JAR). "
            "(4) Check `git status -s` in workspace root / `backend/` / `user-web/` / `admin-web/` to prove ZERO modifications outside `backend-go/`. "
            "(5) Update `backend-go/README.md` with clear run/build/test/parity instructions and complete `backend-go/.agent-state/final-audit-report.md`."
        ),
        "java_sources": [
            "src/main/java/com/ptit/movie/controller/",
            "src/test/java/com/ptit/movie/controller/ApiRouteMappingTest.java",
            "src/main/resources/postman/MovieAPI.postman_collection.json",
        ],
        "expected_endpoints": 184,
    },
]

INVESTIGATE_SCHEMA = {
    "type": "object",
    "properties": {
        "summary": {"type": "string"},
        "investigation_file": {"type": "string"},
        "routes_count": {"type": "integer"},
        "routes": {"type": "array", "items": {"type": "string"}},
        "ac_list": {"type": "array", "items": {"type": "string"}},
        "risks": {"type": "array", "items": {"type": "string"}},
        "blockers": {"type": "array", "items": {"type": "string"}},
    },
    "required": ["summary", "investigation_file", "routes_count", "routes", "ac_list", "risks", "blockers"],
}

PLAN_SCHEMA = {
    "type": "object",
    "properties": {
        "summary": {"type": "string"},
        "plan_file": {"type": "string"},
        "go_files": {"type": "array", "items": {"type": "string"}},
        "test_files": {"type": "array", "items": {"type": "string"}},
        "verification_commands": {"type": "array", "items": {"type": "string"}},
    },
    "required": ["summary", "plan_file", "go_files", "test_files", "verification_commands"],
}

EXEC_SCHEMA = {
    "type": "object",
    "properties": {
        "summary": {"type": "string"},
        "files_changed": {"type": "array", "items": {"type": "string"}},
        "build_ok": {"type": "boolean"},
        "vet_ok": {"type": "boolean"},
        "test_ok": {"type": "boolean"},
        "tests_summary": {"type": "string"},
        "ac_status": {"type": "string"},
        "blockers": {"type": "array", "items": {"type": "string"}},
    },
    "required": ["summary", "files_changed", "build_ok", "vet_ok", "test_ok", "tests_summary", "ac_status", "blockers"],
}

AUDIT_SCHEMA = {
    "type": "object",
    "properties": {
        "verdict": {"type": "string", "enum": ["READY", "READY_WITH_LIMITATIONS", "NOT_READY"]},
        "critical_high_findings": {"type": "array", "items": {"type": "string"}},
        "medium_findings": {"type": "array", "items": {"type": "string"}},
        "low_info_findings": {"type": "array", "items": {"type": "string"}},
        "limitations": {"type": "array", "items": {"type": "string"}},
        "summary": {"type": "string"},
    },
    "required": ["verdict", "critical_high_findings", "medium_findings", "low_info_findings", "limitations", "summary"],
}


def fmt_sources(sources):
    return "\n".join(f"- `{BACKEND_JAVA}\\{s.replace('/', chr(92))}`" for s in sources)


async def run_migration():
    cfg = args or {}
    start_idx = int(cfg.get("start_index", 0))
    end_idx = int(cfg.get("end_index", len(WAVES) - 1))
    max_repairs = int(cfg.get("max_repairs", 2))
    resume_exec_ids = set(cfg.get("resume_exec_ids", []))

    wave_reports = []
    stopped_early = False
    checkpoint_path = f"{STATE_DIR}\\workflow-checkpoint.json"
    if start_idx > 0:
        try:
            with open(checkpoint_path, "r", encoding="utf-8") as cf:
                prior = json.load(cf)
                wave_reports = [
                    r for r in prior.get("reports", []) if int(r.get("index", -1)) < start_idx
                ]
        except Exception:
            wave_reports = []

    for idx, w in enumerate(WAVES):
        if idx < start_idx or idx > end_idx:
            continue

        wid = w["id"]
        wname = w["name"]
        inv_path = f"{STATE_DIR}\\wave-{wid}-investigation.md"
        plan_path = f"{STATE_DIR}\\wave-{wid}-plan.md"
        ver_path = f"{STATE_DIR}\\wave-{wid}-verification.md"
        audit_path = f"{STATE_DIR}\\wave-{wid}-audit.md"

        phase(wname)
        if wid in resume_exec_ids:
            log(f"[{wid}] Resuming from Stage C (reusing existing investigation & plan)")
            inv = {
                "routes_count": w["expected_endpoints"],
                "ac_list": [f"See {inv_path}"],
                "risks": [f"See {inv_path}"],
            }
            plan = {"go_files": [], "test_files": []}
        else:
            log(f"[{wid}] Starting Stage A: deep-investigation")

            inv = await agent(
                prompt=f"""Stage A (deep-investigation) for {wname}

Read `{SKILL_INVESTIGATE}` if needed and follow Mode B (pre-implementation handoff).
You are READ-ONLY on `{BACKEND_JAVA}` and all frontend repos. The ONLY file you write is `{inv_path}`.

Wave scope:
{w['scope']}

Primary Java sources to inspect thoroughly (also follow referenced DTOs, services, repositories, entities, enums, and tests):
{fmt_sources(w['java_sources'])}

Expected endpoint count in this wave: {w['expected_endpoints']}

Tasks:
1. Read EVERY listed Java file (and its referenced DTOs, services, repositories, entities, tests) — no guessing.
2. Document EVERY HTTP route (method, exact full path under `/api/v1`, auth/RBAC rule, query params, path params, request body `snake_case` fields + validation rules, response body `snake_case` fields + `non_null` vs nullable behavior, HTTP status codes, error codes/messages).
3. Document exact SQL/JPA behavior, custom `@Query`, `JOIN FETCH`, `PESSIMISTIC_WRITE` + `ORDER BY id ASC`, `@Transactional` boundaries, `noRollbackFor`, `AfterCommit` side effects (email/SSE), cache reads/evictions, `@Scheduled`/`@SchedulerLock` expressions, and security/IDOR checks.
4. Define explicit, testable Acceptance Criteria (`AC-W{wid}-1`, `AC-W{wid}-2`, ...).
5. Write the complete handoff document to `{inv_path}` with `path:line` evidence tags (`Verified` / `Inferred` / `Unknown`). Keep it concise, structured, and factual so you finish cleanly.
6. Call `finish` immediately after writing `{inv_path}` with concise structured results (exact route strings like `"GET /api/v1/movies/{{id}}"`). You MUST call `finish` before ending.

{COMMON_RULES}""",
                schema=INVESTIGATE_SCHEMA,
                role=f"W{wid} Deep Investigation",
                type_name="self",
            )
            log(f"[{wid}] Investigation done: {inv['routes_count']} routes, {len(inv['ac_list'])} ACs, {len(inv['blockers'])} blockers")

            log(f"[{wid}] Starting Stage B: plan")
            plan = await agent(
                prompt=f"""Stage B (plan) for {wname}

Read `{inv_path}` and inspect existing `{BACKEND_GO}` packages/structure (if Wave > 0) so you integrate cleanly with established conventions.
The ONLY file you write is `{plan_path}`.

Wave scope:
{w['scope']}

Investigation summary:
- Routes discovered: {inv['routes_count']}
- ACs: {json.dumps(inv['ac_list'], ensure_ascii=False)}
- Risks: {json.dumps(inv['risks'], ensure_ascii=False)}

Tasks:
1. Design the exact Go implementation slice inside `{BACKEND_GO}` matching existing package conventions.
2. List every Go file to create/modify, key structs/DTOs (with exact `json:"snake_case"` tags — noting pointer types where `non_null` vs zero-value matters!), repository SQL queries (parameterized + `FOR UPDATE ORDER BY id ASC` where required), service methods, handlers, middleware, router wiring, cron jobs, cache invalidations, and `AfterCommit` hooks.
3. Design comprehensive unit & integration tests (happy path + boundary + validation + error codes + RBAC 401/403 + IDOR 403 + concurrency/race tests where relevant — NO false-green mocks that hide business logic).
4. Write `{plan_path}` clearly and concisely.
5. Call `finish` with the structured plan summary.

{COMMON_RULES}""",
                schema=PLAN_SCHEMA,
                role=f"W{wid} Plan",
                type_name="self",
            )
            log(f"[{wid}] Plan done: {len(plan['go_files'])} Go files, {len(plan['test_files'])} test files")

        log(f"[{wid}] Starting Stage C: complex-task-execution")
        resume_hint = ""
        if wid in resume_exec_ids:
            resume_hint = (
                "\nIMPORTANT RESUME CONTEXT: A previous Stage C run already wrote partial WIP files "
                "(e.g. `internal/payment/*.go` and updates in `internal/booking` / `cmd/server`). "
                "Inspect existing files and run `go vet ./...; go build ./...; go test ./...` first, "
                "preserve valid completed code, fix any compile/test issues, finish all missing wiring & tests, "
                "and call `finish` promptly once verified.\n"
            )
        exec_res = await agent(
            prompt=f"""Stage C (complex-task-execution) for {wname}

Read `{SKILL_EXECUTE}` (summary rules below), `{inv_path}`, and `{plan_path}`.
Implement the COMPLETE {wname} strictly inside `{BACKEND_GO}`!
{resume_hint}
Wave scope:
{w['scope']}

Tasks:
1. Inspect existing `{BACKEND_GO}` files before editing so you reuse shared helpers (`config`, `database`, `httpx`, `security`, `cache`, `mail`, `scheduler`, `domain`, `server`).
2. Implement ALL files, SQL queries, validation, error handling, RBAC/IDOR guards, transactions, `FOR UPDATE ORDER BY id ASC`, `AfterCommit` hooks, cache invalidations, cron registrations, and router wiring in `{BACKEND_GO}`. ZERO stubs, ZERO TODO placeholders.
3. If adding Go dependencies, run `go get` and `go mod tidy` inside `{BACKEND_GO}`.
4. Write thorough Go unit & integration tests covering every `AC-W{wid}-*` (positive, negative, boundary, 401/403 RBAC/IDOR, error envelope, `snake_case` JSON, SQL lock order / `noRollbackFor` / HMAC / SSE / QR / concurrency as relevant).
5. Run verification inside `{BACKEND_GO}`:
   `Set-Location '{BACKEND_GO}'; go vet ./...; $v=$LASTEXITCODE; go build ./...; $b=$LASTEXITCODE; go test -count=1 ./...; $t=$LASTEXITCODE; "VET=$v BUILD=$b TEST=$t"`
   Fix every single error or failing test cleanly (no test weakening, no swallowed errors).
6. Record exact commands, exit codes, test output summary, and AC mapping in `{ver_path}`.
7. Update `{STATE_DIR}\\progress.md` (mark Wave {wid} `DONE` pending audit) and `{STATE_DIR}\\decisions.md` (if any material decisions were made).
8. Call `finish` with exact verified results.

{COMMON_RULES}""",
            schema=EXEC_SCHEMA,
            role=f"W{wid} Execute & Test",
            type_name="self",
        )
        log(
            f"[{wid}] Execution done: build={exec_res['build_ok']} vet={exec_res['vet_ok']} "
            f"test={exec_res['test_ok']} files={len(exec_res['files_changed'])}"
        )

        # Stage D + E: Independent Final Audit + bounded repair loop
        audit = None
        for attempt in range(max_repairs + 1):
            label = "Final Audit" if attempt == 0 else f"Delta Re-Audit #{attempt}"
            log(f"[{wid}] Starting Stage D: {label}")

            prior_ctx = ""
            if attempt > 0 and audit is not None:
                prior_ctx = (
                    f"\nPrevious audit findings to verify fixed:\n"
                    f"- Critical/High: {json.dumps(audit['critical_high_findings'], ensure_ascii=False)}\n"
                    f"- Medium: {json.dumps(audit['medium_findings'], ensure_ascii=False)}\n"
                )

            audit = await agent(
                prompt=f"""Stage D ({label}) for {wname} — INDEPENDENT SKEPTICAL REVIEWER

Read `{SKILL_AUDIT}` (summary rules below), `{inv_path}`, `{plan_path}`, and `{ver_path}`.
Act as an independent adversarial reviewer trying to BREAK `{BACKEND_GO}` against `{BACKEND_JAVA}`.
DO NOT edit production code — only write/overwrite `{audit_path}` and run read-only checks (`go vet ./...`, `go build ./...`, `go test ./...`, `git status -s`).
{prior_ctx}
Wave scope:
{w['scope']}

Check rigorously:
1. Completeness: Compare every route in `{inv_path}` (expected {w['expected_endpoints']} endpoints) against actual chi routes & handlers in `{BACKEND_GO}`. Any missing route, wrong HTTP method, wrong path param, or stub/TODO = `Critical`!
2. Contract Parity: `snake_case` JSON tags, `non_null` vs meaningful zero values (`0`/`false`/`""`), ISO timestamps, `ApiResponse` / `ErrorResponse` envelope, HTTP status codes (400/401/403/404/409/429/500), cookies (`HttpOnly`, `SameSite`, `Secure`, `MaxAge`), pagination fields.
3. Security & RBAC & IDOR: Every protected endpoint enforces auth & correct role (`ADMIN` vs `STAFF` vs `USER`), user-owned resources check ownership (403), parameterized SQL only, constant-time HMAC/secret checks, no secrets/OTPs/tokens in logs.
4. Concurrency & Transactions: `SELECT ... FOR UPDATE ORDER BY id ASC`, `AfterCommit` for email/SSE, `noRollbackFor` commit semantics for OTP failed attempts, proper resource cleanup (`rows.Close()`, `resp.Body.Close()`, `ctx.Done()`, `tx.Rollback()`).
5. Test Quality (Hunt False Greens!): Check tests actually test real logic (not mocking away the exact behavior under test, no skipped tests, no swallowed errors). Run `Set-Location '{BACKEND_GO}'; go vet ./...; go build ./...; go test -count=1 ./...` yourself and verify exit code 0!
6. Isolation Check: Run `git -C '{ROOT}' status -s` and verify `backend/`, `user-web/`, `admin-web/`, and root `.agent-state/` have ZERO unintended changes.
7. Write `{audit_path}` with severity-tagged findings (`Critical`/`High`/`Medium`/`Low`/`Info`) citing exact `file:line`.
8. Verdict rules:
   - `NOT_READY` if ANY `Critical` or `High` finding exists, or build/vet/test fails, or core AC is unverified.
   - `READY_WITH_LIMITATIONS` if no `Critical`/`High`, checks pass, and only external environment items (live MySQL/SMTP/PayOS/SePay) remain unexercised.
   - `READY` if everything is complete and verified with no `Critical`/`High`.
9. Call `finish` with the structured audit result.

{COMMON_RULES}""",
                schema=AUDIT_SCHEMA,
                role=f"W{wid} {label}",
                type_name="self",
            )
            log(
                f"[{wid}] {label}: verdict={audit['verdict']} "
                f"crit/high={len(audit['critical_high_findings'])} med={len(audit['medium_findings'])}"
            )

            needs_fix = (
                audit["verdict"] == "NOT_READY"
                or len(audit["critical_high_findings"]) > 0
            )
            if not needs_fix:
                break

            if attempt >= max_repairs:
                log(f"[{wid}] Reached max repair attempts ({max_repairs}) with NOT_READY! Stopping workflow early.")
                stopped_early = True
                break

            log(f"[{wid}] Starting Stage E: Repair Attempt #{attempt + 1}")
            repair_res = await agent(
                prompt=f"""Stage E (Repair Attempt #{attempt + 1}) for {wname}

The independent audit found issues in `{BACKEND_GO}` that MUST be fixed properly (no hacks, no weakened tests, no swallowed errors).
Read `{audit_path}` and `{ver_path}`.

Critical/High findings to fix (ALL mandatory):
{json.dumps(audit['critical_high_findings'], ensure_ascii=False, indent=2)}

Medium findings (fix if in-scope & small/safe):
{json.dumps(audit['medium_findings'], ensure_ascii=False, indent=2)}

Tasks:
1. Read exact cited files & corresponding Java oracle files in `{BACKEND_JAVA}` before patching.
2. Apply minimal, clean, root-cause fixes inside `{BACKEND_GO}`.
3. Add/strengthen regression tests proving each fixed bug cannot recur.
4. Run inside `{BACKEND_GO}`:
   `Set-Location '{BACKEND_GO}'; go vet ./...; $v=$LASTEXITCODE; go build ./...; $b=$LASTEXITCODE; go test -count=1 ./...; $t=$LASTEXITCODE; "VET=$v BUILD=$b TEST=$t"`
5. Append repair verification output to `{ver_path}` and update `{STATE_DIR}\\progress.md`.
6. Call `finish` with exact verified results.

{COMMON_RULES}""",
                schema=EXEC_SCHEMA,
                role=f"W{wid} Repair #{attempt + 1}",
                type_name="self",
            )
            log(
                f"[{wid}] Repair #{attempt + 1} done: build={repair_res['build_ok']} "
                f"vet={repair_res['vet_ok']} test={repair_res['test_ok']}"
            )

        wave_reports.append({
            "index": idx,
            "wave": wid,
            "name": wname,
            "routes_found": inv["routes_count"],
            "expected_endpoints": w["expected_endpoints"],
            "verdict": audit["verdict"],
            "critical_high": len(audit["critical_high_findings"]),
            "medium": len(audit["medium_findings"]),
            "limitations": audit["limitations"],
            "summary": audit["summary"],
        })

        with open(checkpoint_path, "w", encoding="utf-8") as cf:
            json.dump(
                {
                    "last_completed_index": idx,
                    "stopped_early": stopped_early,
                    "reports": wave_reports,
                },
                cf,
                ensure_ascii=False,
                indent=2,
            )

        safe_note = audit["summary"][:200].replace("\n", " ").replace("|", "/")
        await agent(
            prompt=f"""Update `{STATE_DIR}\\progress.md` row for Wave {wid} to reflect exact final status:
- Status: `{'BLOCKED' if stopped_early else 'VERIFIED'}`
- Audit Verdict: `{audit['verdict']}`
- Notes: `routes={inv['routes_count']}/{w['expected_endpoints']} {safe_note}`
Do not edit any other file. Call `finish` with `"ok"`.""",
            schema={"type": "string"},
            role=f"W{wid} Update Ledger",
            type_name="self",
            model="flash",
        )

        if stopped_early:
            break

    phase("Workflow Summary")
    result_payload = {
        "stopped_early": stopped_early,
        "completed_waves": len(wave_reports),
        "reports": wave_reports,
        "total_tokens": tokens_used(),
    }
    log(json.dumps(result_payload, ensure_ascii=False, indent=2))
    print(json.dumps(result_payload, ensure_ascii=False, indent=2))
    return result_payload


await run_migration()
