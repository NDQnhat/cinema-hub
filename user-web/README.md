# Cinema Hub — Customer Web (`user-web/`)

Customer-facing SPA for **Cinema Hub**, powered by the primary **Go backend (`../backend/`)**.

## Tech Stack
- **React 19** + **TypeScript** + **Vite 8**
- **Tailwind CSS 3** + **Zustand** + **React Router 7**
- **Axios** (stateless JWT + `HttpOnly` refresh cookie rotation) + **`qrcode.react`**

## Key Features
- Movie browsing, search, genres, news, festivals & **2-column "Showtimes First"** schedule page
- Realtime seat map with **SSE updates** & anti-single-seat-gap validation
- Concessions/combos, vouchers, loyalty points redemption, **PayOS** & **SePay VietQR** checkout
- **My Bookings** & **Booking Detail**: vector-QR boarding-pass PDF export (`CinemaHub-Ticket-<code>.pdf`), movie reviews (requires check-in), and full **VietQR bank-enabled refund workflow** (create, edit & resubmit on rejection, and **10-minute expiring signed proof viewer** with countdown & key refresh)
- Auth with **Email OTP** verification, password reset & **Google OAuth 2.0**

## Getting Started

```powershell
cd user-web
Copy-Item .env.example .env   # Set VITE_API_BASE_URL (e.g. http://localhost:8081/api/v1)
npm install
npm run dev
```

## Lint, Test & Build

```powershell
npm run lint            # ESLint (0 errors, 0 warnings)
npm test                # Vitest + React Testing Library (9 files, 30 tests)
npm run test:coverage   # Run tests with V8 coverage summary
npm run build           # tsc -b && vite build
```
