# CONTEXT.md — Cinema Hub Architecture & Domain Reference

## 1. System Overview
**Cinema Hub** is an online and counter-POS cinema ticketing platform composed of three active applications:
- **`backend/`** *(Primary Backend)*: Go `1.26.1` REST API (`chi/v5`, `database/sql`, context path `/api/v1`, MySQL 8 `cinebooking_db`, `go_schema_migrations` `V0`–`V8`, Stateless HS256 JWT + HttpOnly Refresh Cookie, in-memory TTL cache, MySQL ShedLock scheduler, SSE realtime seat stream, PayOS + SePay VietQR payment gateways, Cloudinary image & private refund-proof storage, VietQR bank directory, STARTTLS SMTP mailer, `gozxing` QR decoding).
- **`user-web/`**: Customer SPA (React 19, TypeScript, Vite 8, Tailwind CSS 3, Zustand, React Router v7).
- **`admin-web/`**: Operations Portal for `ADMIN` and `STAFF` (React 19, TypeScript, Vite 8, Ant Design 6, Tailwind CSS 4, Recharts 3, `qrcode`, hidden-iframe boarding-pass PDF print).

---

## 2. Core State Machines

### 2.1. Booking (`BookingStatus`)
- `PENDING` -> `CONFIRMED` -> `PAID` -> `CHECKED_IN` / `COMPLETED`
- Unpaid timeouts/cancels: `PENDING` / `CONFIRMED` -> `CANCELLED` or `EXPIRED` (every 60s via ShedLock scheduler, releases held seats safely, rolls back promotion, restores combo stock, reverses redeemed loyalty points).
- Paid refunds (**Admin-only approval**):
  - Customer submits `RefundRequest(PENDING)` with VietQR bank metadata (`bank_bin`, `bank_name`, `bank_short_name`, `bank_logo_url`, `bank_account_no`, `bank_account_name`) and `reason` when booking is `PAID`, showtime is `>= 12h` away, and no ticket is `USED`/`checked_in`.
  - **Approve path:** Admin uploads private transfer proof image (`POST /api/v1/admin/refunds/{id}/proof`, stored on Cloudinary with `type=authenticated` in `refund-proofs`) and approves -> `Payment(REFUNDED)`, `Booking(REFUNDED)`, `Ticket(CANCELLED)`, releases seats + SSE `AVAILABLE`, rolls back promotion, restores combo stock, reverses loyalty points, writes `AuditLog`, sends Notification + HTML Email. Both Admin and owning `USER` view proof via short-lived **10-minute signed download URLs** (`GET /api/v1/refunds/{id}/proof-url`) with countdown & key refresh.
  - **Reject & Resubmit path:** Admin rejects with structured `rejection_reason_code` (`INVALID_BANK_ACCOUNT`, `WRONG_BANK_NAME`, `EXPIRED_WINDOW`, `POLICY_VIOLATION`, `OTHER`) + optional `admin_note`. Customer sees the rejection reason and can edit bank info / reason and resubmit via `PUT /api/v1/bookings/{id}/refund-request` -> returns to `PENDING`.

### 2.2. Payment (`PaymentStatus` & `PaymentProvider`)
- Active gateways:
  - `PAYOS`: hosted checkout + HMAC-SHA256 webhook + amount match.
  - `SEPAY`: VietQR QR generation + bank transaction polling against `https://my.sepay.vn/userapi/transactions/list` + duplicate tx guard (available for both Customer online checkout and Staff counter POS QR modal).
  - `CASH`: counter POS by `STAFF`/`ADMIN` with cash received / change calculator and receipt reconciliation.
  - Mock toggle (`PAYMENT_MOCK_ENABLED=false` by default).
- `PENDING` -> `SUCCESS` | `FAILED` -> `REFUNDED`. Late callbacks on `EXPIRED`/`CANCELLED`/`REFUNDED` bookings or already-taken seats are rejected cleanly.

### 2.3. Seat Holding (`ShowtimeSeatStatus`)
- `AVAILABLE` -> `HELD` (10 min TTL, `SELECT ... FOR UPDATE` + `ORDER BY id ASC`, anti-single-seat-gap rule validated in backend & FE) -> `BOOKED` -> (on cancel/expire/refund, only if no other active booking owns seat) -> `AVAILABLE` + SSE `SeatStatusEvent` (`seat_id`, `status`).

### 2.4. Reviews, Auth, OTP & Loyalty
- **Movie Reviews:** Require both purchasing a ticket for the movie **and** checking in (`b.status IN ('CHECKED_IN', 'COMPLETED') OR tickets.checked_in = b'1'`); otherwise HTTP `403` (`"Bạn phải xem phim mới được đánh giá"`).
- **Email OTP (`email_otps`, `OtpPurpose`: `REGISTER` | `RESET_PASSWORD`):**
  - 6-digit OTP (`crypto/rand`), 5-minute TTL, BCrypt hashed, 60s resend cooldown, max 5 sends/hour, max 5 wrong attempts -> 15-minute lockout (`blocked_until`).
- **Google OAuth (`auth_provider = GOOGLE`):**
  - Verified server-side via Google JWKS RSA keys + `GOOGLE_CLIENT_ID`.
- **Loyalty (`loyalty_configs`, `loyalty_points`, `point_logs`):**
  - Admin configures earn rate (`vnd_per_point`), redeem rate (`point_redeem_value_vnd`), max redeem percent (`max_redeem_percent`), and Silver/Gold/Platinum thresholds (`min_points`, `min_spend`, `min_tickets`, `multiplier`).
  - Earned on `PAID` (idempotent), reversed on `REFUNDED`, redeemable on `PENDING`/`CONFIRMED` checkout.

---

## 3. Role Matrix
| Role | Routes & Privileges |
|---|---|
| Public | Movies/showtimes/genres/cinemas/news/festivals browsing, `GET /banks`, SSE seat stream, `/payments/webhook`, `/payments/payos/webhook`, `/actuator/health` |
| `USER` | `/bookings/**` (incl. `POST`/`PUT /bookings/{id}/refund-request`), `GET /refunds/{id}/proof-url` (owner only), `/combos/**`, `/payments/**`, `/promotions/**`, `/reviews/**`, `/notifications/**`, `/loyalty/**` |
| `STAFF` | `/staff/checkin`, `/staff/checkin/upload`, `/staff/bookings/**` (POS & combo add-on, cannot refund), `/staff/payments/**` (record `CASH`/`SEPAY` + `POST /staff/payments/sepay/create`, `GET /staff/payments/sepay/check-status/{orderCode}`, cannot refund), `/staff/users/**` (customer lookup & `ROLE_USER` quick-create), `/uploads/image` (non-admin folders) |
| `ADMIN` | Full `/admin/**` (movies, people, genres, cinemas, rooms, seats, showtimes, prices, combos, promotions, bookings, payments, refunds + `POST /admin/refunds/{id}/proof`, loyalty config/members, news, festivals, users, dashboard analytics), `GET /refunds/{id}/proof-url`, `/uploads/image` (incl. private `refund-proofs`), `/actuator/info` & `/actuator/metrics` + `/staff/**` |

---

## 4. Environment Variables (`.env`)
- **`backend/.env`**: `APP_ENV`, `SERVER_PORT`, `CORS_ALLOWED_ORIGINS`, `TRUST_PROXY_HEADERS`, `TRUST_PROXY_HOPS`, `SCHEDULER_ENABLED`, `MIGRATIONS_DIR`, `MIGRATIONS_ENABLED`, `DB_HOST`, `DB_PORT`, `DB_NAME` (`cinebooking_db`), `DB_USERNAME`, `DB_PASSWORD`, `DB_DSN`, `JWT_SECRET`, `COOKIE_SECURE`, `MAIL_HOST`, `MAIL_PORT`, `MAIL_USER_NAME`, `MAIL_APP_PASSWORD`, `MAIL_FROM_ADDRESS`, `MAIL_FROM_NAME`, `MAIL_SUPPORT_EMAIL`, `GOOGLE_CLIENT_ID`, `AUTH_REQUIRE_EMAIL_OTP`, `PAYOS_API_URL`, `PAYOS_CLIENT_ID`, `PAYOS_API_KEY`, `PAYOS_CHECKSUM_KEY`, `PAYOS_RETURN_URL`, `PAYOS_CANCEL_URL`, `SEPAY_API_URL` (`https://my.sepay.vn/userapi/transactions/list`), `SEPAY_API_KEY`, `SEPAY_BANK_CODE`, `SEPAY_ACCOUNT_NO`, `SEPAY_ACCOUNT_NAME`, `PAYMENT_WEBHOOK_SECRET`, `PAYMENT_MOCK_ENABLED`, `TICKET_QR_CHECKIN_URL`, `CLOUDINARY_CLOUD_NAME`, `CLOUDINARY_API_KEY`, `CLOUDINARY_API_SECRET`, `CLOUDINARY_UPLOAD_FOLDER`, `CLOUDINARY_UPLOAD_PRESET`.
- **`user-web/.env`**: `VITE_API_BASE_URL`, `VITE_MOCK_PAYMENT`, `VITE_GOOGLE_CLIENT_ID`.
- **`admin-web/.env`**: `VITE_API_URL`.
