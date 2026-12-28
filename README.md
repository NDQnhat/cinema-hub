# Cinema Hub — Online & Counter-POS Cinema Ticketing Platform

A full-stack **3-tier cinema ticketing monorepo** featuring a high-performance **Go (`backend/`)** REST API, customer online booking SPA (`user-web/`), realtime seat-locking via SSE, dual Vietnamese payment gateways (PayOS & SePay VietQR), staff counter-POS with QR check-in & boarding-pass PDF tickets, full bank-verified refund workflow with expiring private Cloudinary proofs, and an admin operations portal (`admin-web/`).

---

## Architecture

```text
cinema-hub/
├── backend/       # Primary (only tracked) Go 1.26.1 REST API (chi/v5, MySQL 8 cinebooking_db, ShedLock, Cloudinary)
├── user-web/      # Customer SPA (React 19, TypeScript, Vite 8, Tailwind CSS 3, Zustand, Nginx)
├── admin-web/     # Admin & Staff Operations Portal (React 19, Ant Design 6, Tailwind CSS 4, Recharts 3, Nginx)
├── .github/       # GitHub Actions CI/CD workflows (ci.yml, cd.yml) & Dependabot
├── docker-compose.yml       # Local full-stack Docker Compose (MySQL 8 + Go API + user-web + admin-web)
├── docker-compose.prod.yml  # Server production Compose using pre-built GHCR images
├── .env.docker.example      # Environment template for Docker Compose
├── CONTEXT.md     # Domain state machines, role matrix & environment reference
├── UI_DESIGN_SYSTEM.md
└── AGENTS.md
```

> **Note:** The legacy Spring Boot backend has been moved locally to `backend-java/` (gitignored, untracked) for reference/parity comparison only. `backend/` (Go) is the sole backend tracked in Git and deployed via CI/CD.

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

- **Backend (`backend/`):** Go `1.26.1`, `chi/v5`, `database/sql` + `go-sql-driver/mysql` (MySQL 8), `golang-jwt/jwt/v5`, `robfig/cron/v3`, `makiuchi-d/gozxing`, `golang.org/x/crypto`, Cloudinary REST API, VietQR Bank API
- **User Web (`user-web/`):** React 19, TypeScript, Vite 8, Tailwind CSS 3, Zustand, React Router 7, Axios, `qrcode.react`
- **Admin Web (`admin-web/`):** React 19, TypeScript, Vite 8, Ant Design 6, Tailwind CSS 4, Recharts 3, `qrcode`, React Router 7

---

## Getting Started

### Prerequisites
- **Go `1.26.1+`** (optional: GCC/MinGW-W64 for `go test -race` on Windows)
- **MySQL 8**
- **Node.js 20+** & **npm**

### 1. Backend (`backend/`)

```powershell
cd backend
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
| **`backend/.env`** | `APP_ENV`, `SERVER_PORT`, `DB_NAME` (`cinebooking_db`), `DB_USERNAME`, `DB_PASSWORD`, `MIGRATIONS_ENABLED`, `JWT_SECRET`, `COOKIE_SECURE`, `AUTH_REQUIRE_EMAIL_OTP`, `GOOGLE_CLIENT_ID`, `MAIL_USER_NAME`, `MAIL_APP_PASSWORD`, `PAYOS_CLIENT_ID`, `PAYOS_API_KEY`, `PAYOS_CHECKSUM_KEY`, `SEPAY_API_URL`, `SEPAY_API_KEY`, `SEPAY_ACCOUNT_NO`, `PAYMENT_WEBHOOK_SECRET`, `PAYMENT_MOCK_ENABLED`, `CLOUDINARY_CLOUD_NAME`, `CLOUDINARY_API_KEY`, `CLOUDINARY_API_SECRET` |
| **`user-web/.env`** | `VITE_API_BASE_URL`, `VITE_MOCK_PAYMENT`, `VITE_GOOGLE_CLIENT_ID` |
| **`admin-web/.env`** | `VITE_API_URL` |

> Never commit `.env` files or real credentials. Only `.env.example` and `.env.docker.example` templates are tracked in Git.

---

## Docker & Docker Compose

### Local Full Stack
```powershell
Copy-Item .env.docker.example .env   # Edit credentials as needed
docker compose up --build -d
```
- **User Web:** `http://localhost:3000` (Nginx proxies `/api/` and SSE seat streams to `backend:8080`)
- **Admin & Staff Portal:** `http://localhost:3001`
- **Go Backend API:** `http://localhost:8080/api/v1` (Health: `/api/v1/actuator/health`)
- **MySQL 8:** `127.0.0.1:3307` (`cinebooking_db`, auto-migrated `V0`–`V6` on startup)

### Server Production Deployment (`docker-compose.prod.yml`)
1. Copy `docker-compose.prod.yml` and a configured `.env` (with strong `JWT_SECRET` >= 32 chars, `MYSQL_ROOT_PASSWORD`, `DB_PASSWORD`, `CORS_ALLOWED_ORIGINS`, `GHCR_OWNER`) to `/opt/cinema-hub` on the server.
2. Start the stack from pre-built GHCR images:
   ```bash
   docker compose -f docker-compose.prod.yml --env-file .env pull
   docker compose -f docker-compose.prod.yml --env-file .env up -d --remove-orphans
   ```
   > MySQL is kept internal to the Docker network (not exposed publicly), and the Go API binds to `127.0.0.1:${BACKEND_PORT:-8080}`.

---

## GitHub Actions CI/CD

- **`.github/workflows/ci.yml`** (Pull Requests to `main` & reusable from CD):
  - **Path Filtering (`dorny/paths-filter@v3`):** Detects changed services (`backend/`, `user-web/`, `admin-web/`); runs all jobs on shared CI/Docker changes, tags, or manual dispatch.
  - **Backend (`backend/`):** `gofmt` check (blocking), `go mod verify`, `go vet ./...`, `go build ./...`, `go test -race -count=1 -coverprofile=coverage.out ./...`, coverage artifact, `govulncheck` (advisory)
  - **Frontend (`user-web/` & `admin-web/`):** `npm ci`, `npm run lint` (blocking, 0 errors/0 warnings), `npm run test:coverage` (Vitest + React Testing Library + V8 coverage artifact), `npm run build` (`tsc -b && vite build`), `npm audit` (advisory)
  - **Docker:** `docker compose config` validation + Buildx dry-run builds only for changed services
- **`.github/workflows/cd.yml`** (Push to `main`, tags `v*`, or manual dispatch):
  - Calls `ci.yml` -> builds & pushes only changed service images (`backend`, `user-web`, `admin-web`) to **GHCR (`ghcr.io/<owner>/cinema-hub-<service>`)** tagged with `latest`, `sha-<commit>`, and semver tags.
  - Optional SSH deploy job (`if: needs.ci.outputs.any_service == 'true' && vars.DEPLOY_ENABLED == 'true'`): copies `docker-compose.prod.yml`, pulls images, restarts stack, and verifies `/api/v1/actuator/health`.

### GitHub Secrets & Variables (for Automated Server Deploy)
| Type | Name | Description |
| :--- | :--- | :--- |
| Variable | `DEPLOY_ENABLED` | Set to `true` to enable SSH deployment job |
| Variable | `DEPLOY_PATH` | Server directory (default `/opt/cinema-hub`) |
| Variable | `VITE_API_BASE_URL` / `VITE_API_URL` | Frontend API URL baked at build time (default `/api/v1`) |
| Variable | `VITE_GOOGLE_CLIENT_ID` / `VITE_MOCK_PAYMENT` | Optional frontend build-time vars |
| Secret | `SSH_HOST`, `SSH_USER`, `SSH_KEY`, `SSH_PORT` | Target server SSH credentials (`SSH_PORT` defaults to `22`) |
| Secret | `GHCR_TOKEN` | Optional PAT if packages are private (falls back to `GITHUB_TOKEN`) |

---

## Verification

- **Backend Go (`backend/`):** `gofmt -l .` clean; `.\scripts\verify.ps1 -Race` (`VET=0 BUILD=0 TEST=0`, 21 packages, 194 routes)
- **User Web (`user-web/`):** `npm run lint` (0E/0W) · `npm run test:coverage` (9 files, 30 Vitest tests) · `npm run build` (`tsc -b && vite build`)
- **Admin Web (`admin-web/`):** `npm run lint` (0E/0W) · `npm run test:coverage` (8 files, 23 Vitest tests) · `npm run build` (`tsc -b && vite build`)
- **Docker Compose:** `docker compose -f docker-compose.yml config -q` (full local stack verified healthy)
