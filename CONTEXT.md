# CONTEXT.md — Cinema Hub Architecture & Domain Reference

## 1. System Overview
**Cinema Hub** is an online and counter-POS cinema ticketing platform composed of three applications:
- **`backend/`**: Spring Boot 3.4.5 REST API (Java 21, Virtual Threads, context path `/api/v1`, MySQL 8 + Hibernate JPA `open-in-view=false`, Stateless JWT + HttpOnly Refresh Cookie, Caffeine Cache, JDBC ShedLock, SSE realtime seat stream, PayOS + SePay payment gateways, JavaMailSender SMTP, ZXing QR decoding).
- **`user-web/`**: Customer SPA (React 19, TypeScript, Vite, Tailwind CSS, Zustand, React Router v7).
- **`admin-web/`**: Operations Portal for `ADMIN` and `STAFF` (React 19, TypeScript, Vite, Ant Design, Tailwind CSS, Recharts, jsPDF + qrcode).

---

## 2. Core State Machines

### 2.1. Booking (`BookingStatus`)
- `PENDING` -> `CONFIRMED` -> `PAID` -> `CHECKED_IN` / `COMPLETED`
- Unpaid timeouts/cancels: `PENDING` / `CONFIRMED` -> `CANCELLED` or `EXPIRED` (every 60s via ShedLock scheduler, releases held seats safely, rolls back promotion, restores combo stock, reverses redeemed loyalty points).
- Paid refunds (**Admin-only**):
  - Customer submits `RefundRequest(PENDING)` when booking is `PAID`, showtime is `>= 12h` away, and no ticket is `USED`/`checkedIn`.
  - Admin approves -> `Payment(REFUNDED)`, `Booking(REFUNDED)`, `Ticket(CANCELLED)`, releases seats + SSE `AVAILABLE`, rolls back promotion, restores combo stock, reverses loyalty points, writes `AuditLog`, sends Notification + HTML Email.

### 2.2. Payment (`PaymentStatus` & `PaymentProvider`)
- Active gateways: `PAYOS` (hosted checkout + HMAC-SHA256 webhook + amount match), `SEPAY` (VietQR + bank transaction polling + duplicate tx guard), `CASH` (counter POS by `STAFF`/`ADMIN`), mock (dev toggle only).
- `PENDING` -> `SUCCESS` | `FAILED` -> `REFUNDED`. Late callbacks on `EXPIRED`/`CANCELLED`/`REFUNDED` bookings or already-taken seats are rejected cleanly.

### 2.3. Seat Holding (`ShowtimeSeatStatus`)
- `AVAILABLE` -> `HELD` (10 min TTL, `PESSIMISTIC_WRITE` + `ORDER BY id ASC`, anti-single-seat-gap rule validated in `SeatServiceImpl` & FE) -> `BOOKED` -> (on cancel/expire/refund, only if no other active booking owns seat) -> `AVAILABLE` + SSE `SeatStatusEvent` (`seat_id`, `status`).

### 2.4. Auth, OTP & Loyalty
- **Email OTP (`EmailOtp`, `OtpPurpose`: `REGISTER` | `RESET_PASSWORD`)**:
  - 6-digit OTP, 5-minute TTL, BCrypt hashed, 60s resend cooldown, max 5 sends/hour, max 5 wrong attempts -> 15-minute lockout (`blocked_until`).
- **Google OAuth (`auth_provider = GOOGLE`)**:
  - Verified server-side via Google JWKS RSA keys + `app.google.client-id`.
- **Loyalty (`LoyaltyConfig`, `LoyaltyPoint`, `PointLog`)**:
  - Admin configures earn rate (`vnd_per_point`), redeem rate (`point_redeem_value_vnd`), max redeem percent (`max_redeem_percent`), and Silver/Gold/Platinum thresholds (`min_points`, `min_spend`, `min_tickets`, `multiplier`).
  - Earned on `PAID` (idempotent), reversed on `REFUNDED`, redeemable on `PENDING`/`CONFIRMED` checkout.

---

## 3. Role Matrix
| Role | Routes & Privileges |
|---|---|
| `USER` | Public browsing, `/bookings/**`, `/combos/**`, `/payments/**`, `/promotions/**`, `/reviews/**`, `/notifications/**`, `/loyalty/**`, submit `RefundRequest` |
| `STAFF` | `/staff/checkin`, `/staff/checkin/upload`, `/staff/bookings/**` (POS & combo add-on, cannot refund), `/staff/payments/**` (record CASH/SEPAY, cannot refund), `/staff/users/**` (customer lookup & `ROLE_USER` quick-create) |
| `ADMIN` | Full `/admin/**` (movies, people, genres, cinemas, rooms, seats, showtimes, prices, combos, promotions, bookings, payments, refunds, loyalty config/members, news, festivals, users, dashboard analytics) + `/staff/**` |

---

## 4. Environment Variables (`.env`)
- **`backend/.env`**: `DB_USERNAME`, `DB_PASSWORD`, `JWT_SECRET`, `COOKIE_SECURE`, `MAIL_USER_NAME`, `MAIL_APP_PASSWORD`, `MAIL_FROM_ADDRESS`, `MAIL_FROM_NAME`, `MAIL_SUPPORT_EMAIL`, `GOOGLE_CLIENT_ID`, `AUTH_REQUIRE_EMAIL_OTP`, `PAYOS_CLIENT_ID`, `PAYOS_API_KEY`, `PAYOS_CHECKSUM_KEY`, `PAYOS_RETURN_URL`, `PAYOS_CANCEL_URL`, `SEPAY_API_KEY`, `SEPAY_ACCOUNT_NO`, `SEPAY_ACCOUNT_NAME`, `PAYMENT_WEBHOOK_SECRET`, `PAYMENT_MOCK_ENABLED`.
- **`user-web/.env`**: `VITE_API_BASE_URL`, `VITE_MOCK_PAYMENT`, `VITE_GOOGLE_CLIENT_ID`.
- **`admin-web/.env`**: `VITE_API_URL`.
