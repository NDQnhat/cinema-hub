# Cinema Hub — Online & Counter-POS Cinema Ticketing Platform

A full-stack **3-tier cinema ticketing monorepo** featuring a high-performance **Go (`backend-go/`)** REST API, customer online booking SPA (`user-web/`), realtime seat-locking via SSE, dual Vietnamese payment gateways (PayOS & SePay VietQR), staff counter-POS with QR check-in & boarding-pass PDF tickets, full bank-verified refund workflow with expiring private Cloudinary proofs, and an admin operations portal (`admin-web/`).

---

## Architecture

```text
cinema-hub/
├── backend-go/    # Primary Go 1.26.1 REST API (chi/v5, MySQL 8 cinebooking_db, ShedLock, Cloudinary)
├── user-web/      # Customer SPA (React 19, TypeScript, Vite 8, Tailwind CSS 3, Zustand)
├── admin-web/     # Admin & Staff Operations Portal (React 19, Ant Design 6, Tailwind CSS 4, Recharts 3)
├── CONTEXT.md     # Domain state machines, role matrix & environment reference
├── UI_DESIGN_SYSTEM.md
└── AGENTS.md
```

> **Note:** The legacy Spring Boot `backend/` codebase has been replaced by `backend-go/` and removed from Git tracking.

---

## Key Features by Role

| Role | Capabilities |
| :--- | :--- |
| **`USER`** | Browse movies/showtimes (2-column "Showtimes First" schedule grid)/news/festivals, interactive seat map with **anti-single-seat-gap rule**, hold seats (10 min TTL), add concessions/combos, apply vouchers & **loyalty points**, pay via **PayOS / SePay VietQR**, view booking history & vector-QR boarding-pass PDF tickets, submit/edit/resubmit **refund requests with VietQR bank selection & 10-minute signed proof viewer**, write movie reviews (after ticket check-in), notification center & 2h showtime reminders, **Email OTP** verification/password reset, **Google OAuth 2.0** login |
| **`STAFF`** | Dedicated Staff Portal (`/staff/*`), realtime counter-POS booking & combo add-ons, **Cash change calculator & SePay QR modal with auto-polling**, QR ticket check-in (camera scan & image upload via `gozxing`, Vietnamese error messages), customer lookup & quick `ROLE_USER` registration, printable **boarding-pass PDF tickets** — *restricted from issuing refunds or changing system configs* |
| **`ADMIN`** | Full operations dashboard (`/admin/*`) with Recharts analytics, CRUD for movies, genres, people, cinemas, rooms, seats, showtimes, ticket pricing, combos & stock management, promotions, news & festivals (Vietnamese unique slug normalization), Cloudinary image uploads, **Admin-only refund approval queue** with pending notification badge/banner, structured rejection reasons & **private Cloudinary proof upload (10-min expiring URL)**, **configurable loyalty earn/redeem rules & membership tiers**, user & role management |

---

## Engineering & Security Highlights

- **Concurrency-Safe Seat Holding:** `SELECT ... FOR UPDATE` row locks with deterministic `ORDER BY id ASC` ordering to prevent deadlocks and double-booking, paired with real-time **SSE (`SeatStatusEvent`)** seat status broadcasting.
- **Anti-Single-Seat-Gap Validation:** Enforced on both frontend UX and backend hold logic.
- **Transactional Payment Integrity:** Server-side price/discount/loyalty recomputation (never trusting client amounts), PayOS HMAC-SHA256 webhook verification, SePay transaction deduplication (`https://my.sepay.vn/userapi/transactions/list`), and atomic rollback on expiry/cancellation/refund.
- **Distributed Schedulers:** Background jobs (refresh/OTP purge, expired booking/seat cleanup & 2-hour showtime reminders) guarded by MySQL **ShedLock**.
- **Authentication & Security:** Stateless HS256 JWT access tokens + `HttpOnly` refresh cookie rotation, BCrypt-hashed single-use 6-digit Email OTP (`crypto/rand`, 5-min TTL, 60s resend cooldown, 5 wrong attempts → 15-min lockout), server-side Google `id_token` verification, strict IDOR ownership checks, and fail-closed RBAC (`ADMIN` / `STAFF` / `USER`).
- **Private Refund Proofs:** Uploaded to Cloudinary as `type=authenticated`, served exclusively through server-signed 10-minute expiring download URLs after ownership/admin checks.
- **Versioned Migrations:** Additive SQL migrations `V0`–`V6` tracked in `go_schema_migrations` (`cinebooking_db`).
- **Non-blocking Email:** Branded HTML SMTP emails executed asynchronously via buffered worker queue after transaction commit.
- **Frontend Hardening:** Strict HTML sanitization (`DOMParser` whitelist), CSV formula-injection neutralization, safe CSS URL validation, Open Redirect guards, and route-level code splitting (`React.lazy` + `Suspense`).

---

## Tech Stack

- **Backend (`backend-go/`):** Go `1.26.1`, `chi/v5`, `database/sql` + `go-sql-driver/mysql` (MySQL 8), `golang-jwt/jwt/v5`, `robfig/cron/v3`, `makiuchi-d/gozxing`, `golang.org/x/crypto`, Cloudinary REST API, VietQR Bank API
- **User Web (`user-web/`):** React 19, TypeScript, Vite 8, Tailwind CSS 3, Zustand, React Router 7, Axios, `qrcode.react`
- **Admin Web (`admin-web/`):** React 19, TypeScript, Vite 8, Ant Design 6, Tailwind CSS 4, Recharts 3, `qrcode`, React Router 7

---

## Getting Started

### Prerequisites
- **Go `1.26.1+`** (optional: GCC/MinGW-W64 for `go test -race` on Windows)
- **MySQL 8**
- **Node.js 20+** & **npm**

### 1. Backend (`backend-go/`)

```powershell
cd backend-go
Copy-Item .env.example .env   # Fill in MySQL (cinebooking_db), JWT_SECRET, SMTP, Google OAuth, PayOS/SePay, Cloudinary
go run ./cmd/server
```

- API Base URL: `http://localhost:8081/api/v1` (or configured `SERVER_PORT`, default `8080`)
- Health Check: `http://localhost:8081/api/v1/actuator/health`
- Demo seed accounts (`V5__seed_demo_data.sql`): `admin@cinema.local`, `staff@cinema.local`, `user@cinema.local`

### 2. Customer Web (`user-web/`)

```powershell
cd user-web
Copy-Item .env.example .env
npm install
npm run dev
```

### 3. Admin & Staff Portal (`admin-web/`)

```powershell
cd admin-web
Copy-Item .env.example .env
npm install
npm run dev
```

---

## Environment Variables

| App | Key Variables |
| :--- | :--- |
| **`backend-go/.env`** | `APP_ENV`, `SERVER_PORT`, `DB_NAME` (`cinebooking_db`), `DB_USERNAME`, `DB_PASSWORD`, `MIGRATIONS_ENABLED`, `JWT_SECRET`, `COOKIE_SECURE`, `AUTH_REQUIRE_EMAIL_OTP`, `GOOGLE_CLIENT_ID`, `MAIL_USER_NAME`, `MAIL_APP_PASSWORD`, `PAYOS_CLIENT_ID`, `PAYOS_API_KEY`, `PAYOS_CHECKSUM_KEY`, `SEPAY_API_URL`, `SEPAY_API_KEY`, `SEPAY_ACCOUNT_NO`, `PAYMENT_WEBHOOK_SECRET`, `PAYMENT_MOCK_ENABLED`, `CLOUDINARY_CLOUD_NAME`, `CLOUDINARY_API_KEY`, `CLOUDINARY_API_SECRET` |
| **`user-web/.env`** | `VITE_API_BASE_URL`, `VITE_MOCK_PAYMENT`, `VITE_GOOGLE_CLIENT_ID` |
| **`admin-web/.env`** | `VITE_API_URL` |

> Never commit `.env` files or real credentials. Only `.env.example` templates are tracked in Git.

---

## Verification

- **Backend Go (`backend-go/`):** `.\scripts\verify.ps1 -Race` (`VET=0 BUILD=0 TEST=0`, 21 packages, 194 routes)
- **User Web (`user-web/`):** `npm run build` (`tsc -b && vite build`)
- **Admin Web (`admin-web/`):** `npm run build` (`tsc -b && vite build`)
