# Cinema Hub — Online & Counter-POS Cinema Ticketing Platform

A full-stack **3-tier cinema ticketing monorepo** featuring customer online booking, realtime seat-locking via SSE, dual Vietnamese payment gateways (PayOS & SePay VietQR), staff counter-POS with QR check-in & PDF boarding passes, and an admin operations portal.

---

## Architecture

```text
cinema-hub/
├── backend/       # Spring Boot 3.4.5 REST API (Java 21, MySQL 8, JPA/Hibernate, Flyway)
├── user-web/      # Customer SPA (React 19, TypeScript, Vite, Tailwind CSS, Zustand)
├── admin-web/     # Admin & Staff Operations Portal (React 19, Ant Design, Tailwind CSS, Recharts)
├── CONTEXT.md     # Domain state machines, role matrix & environment reference
├── UI_DESIGN_SYSTEM.md
└── AGENTS.md
```

---

## Key Features by Role

| Role | Capabilities |
| :--- | :--- |
| **`USER`** | Browse movies/showtimes/news/festivals, interactive seat map with **anti-single-seat-gap rule**, hold seats (10 min TTL), add concessions/combos, apply vouchers & **loyalty points**, pay via **PayOS / SePay VietQR**, view booking history & QR tickets, submit refund requests, movie reviews, notification center & 2h showtime email reminders, **Email OTP** verification/password reset, **Google OAuth 2.0** login |
| **`STAFF`** | Dedicated Staff Portal (`/staff/*`), realtime counter-POS booking & combo add-ons, record `CASH` / `SEPAY` payments, QR ticket check-in (camera scan & image upload via ZXing), customer lookup & quick `ROLE_USER` registration, printable **PDF boarding-pass tickets** (jsPDF + qrcode) — *restricted from issuing refunds or changing system configs* |
| **`ADMIN`** | Full operations dashboard (`/admin/*`) with Recharts analytics, CRUD for movies, genres, people, cinemas, rooms, seats, showtimes, ticket pricing, combos & stock management, promotions, news & festivals (Vietnamese unique slug normalization), **Admin-only refund approval queue** with `AuditLog`, **configurable loyalty earn/redeem rules & membership tiers** (Silver/Gold/Platinum), user & role management |

---

## Engineering & Security Highlights

- **Concurrency-Safe Seat Holding:** `PESSIMISTIC_WRITE` row locks with deterministic `ORDER BY id ASC` ordering to prevent deadlocks and double-booking, paired with real-time **SSE (`SeatStatusEvent`)** seat status broadcasting.
- **Anti-Single-Seat-Gap Validation:** Enforced on both frontend UX and backend hold logic.
- **Transactional Payment Integrity:** Server-side price/discount/loyalty recomputation (never trusting client amounts), PayOS HMAC-SHA256 webhook verification, SePay transaction deduplication, and atomic rollback on expiry/cancellation/refund.
- **Distributed Schedulers:** `@Scheduled` jobs (expired booking/seat cleanup & 2-hour showtime reminders) guarded by **JDBC ShedLock** (`ShedLockConfig`).
- **Authentication & Security:** Stateless JWT access tokens + `HttpOnly` refresh cookie rotation, BCrypt-hashed single-use 6-digit Email OTP (`SecureRandom`, 5-min TTL, 60s resend cooldown, 5 wrong attempts → 15-min lockout), server-side Google `id_token` verification, strict IDOR ownership checks, and fail-closed RBAC (`ADMIN` / `STAFF` / `USER`).
- **Database Migrations:** Versioned **Flyway** migrations (`V0`–`V4`) with `spring.jpa.open-in-view=false` and `JOIN FETCH` / `@EntityGraph` query optimization.
- **Non-blocking Email:** Branded HTML SMTP emails executed asynchronously after transaction commit (`TransactionSynchronizationManager.afterCommit()` + `@Async`).
- **Frontend Hardening:** Strict HTML sanitization (`DOMParser` whitelist), CSV formula-injection neutralization, safe CSS URL validation, Open Redirect guards, and route-level code splitting (`React.lazy` + `Suspense`).

---

## Tech Stack

- **Backend:** Java 21, Spring Boot 3.4.5, Spring Security, Spring Data JPA/Hibernate, Flyway, MySQL 8, Virtual Threads, Caffeine Cache, ShedLock, JavaMailSender, ZXing, SpringDoc OpenAPI (Swagger)
- **User Web:** React 19, TypeScript, Vite 8, Tailwind CSS 3, Zustand, React Router 7, Axios, `qrcode.react`
- **Admin Web:** React 19, TypeScript, Vite, Ant Design 6, Tailwind CSS 4, Recharts 3, jsPDF, `qrcode`, React Router 7

---

## Getting Started

### Prerequisites
- **Java 21** (JDK)
- **MySQL 8**
- **Node.js 20+** & **npm**

### 1. Backend (`backend/`)

```bash
cd backend
cp .env.example .env   # Fill in MySQL credentials, JWT_SECRET, SMTP, Google OAuth, PayOS/SePay
./gradlew bootRun      # Windows PowerShell: .\gradlew.bat bootRun
```

- API Base URL: `http://localhost:8080/api/v1`
- Swagger UI: `http://localhost:8080/api/v1/swagger-ui.html`
- Health Check: `http://localhost:8080/api/v1/actuator/health`

### 2. Customer Web (`user-web/`)

```bash
cd user-web
cp .env.example .env
npm install
npm run dev
```

### 3. Admin & Staff Portal (`admin-web/`)

```bash
cd admin-web
cp .env.example .env
npm install
npm run dev
```

---

## Environment Variables

| App | Key Variables |
| :--- | :--- |
| **`backend/.env`** | `DB_USERNAME`, `DB_PASSWORD`, `DDL_AUTO`, `FLYWAY_ENABLED`, `JWT_SECRET`, `COOKIE_SECURE`, `AUTH_REQUIRE_EMAIL_OTP`, `GOOGLE_CLIENT_ID`, `MAIL_USER_NAME`, `MAIL_APP_PASSWORD`, `PAYOS_CLIENT_ID`, `PAYOS_API_KEY`, `PAYOS_CHECKSUM_KEY`, `SEPAY_API_KEY`, `SEPAY_ACCOUNT_NO`, `PAYMENT_WEBHOOK_SECRET`, `PAYMENT_MOCK_ENABLED` |
| **`user-web/.env`** | `VITE_API_BASE_URL`, `VITE_MOCK_PAYMENT`, `VITE_GOOGLE_CLIENT_ID` |
| **`admin-web/.env`** | `VITE_API_URL` |

> Never commit `.env` files or real credentials. Only `.env.example` templates are tracked in Git.

---

## Verification

- **Backend tests:** `.\gradlew.bat test --no-daemon` (22 suites, 95 tests passing on last full regression run)
- **User Web build:** `npm run build` (`tsc -b && vite build`)
- **Admin Web build:** `npm run build` (`tsc -b && vite build`)
