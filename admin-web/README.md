# Cinema Hub — Admin & Staff Operations Portal (`admin-web/`)

Operations portal for **Cinema Hub** (`ADMIN` and `STAFF` roles), powered by the primary **Go backend (`../backend/`)**.

## Tech Stack
- **React 19** + **TypeScript** + **Vite 8**
- **Ant Design 6** + **Tailwind CSS 4** + **Recharts 3**
- **Axios** (stateless JWT + `HttpOnly` refresh cookie rotation) + **`qrcode`**

## Key Features
- **Fail-closed RBAC**: `ADMIN` accesses `/admin/*` & `/staff/*` (login defaults to `/admin/dashboard`); `STAFF` accesses `/staff/*` only
- **Staff Counter POS (`/staff/pos`)**: live seat selection, combo add-ons, **Cash change calculator**, **SePay QR payment modal** (auto-polling & auto-close on success), and hidden-iframe **boarding-pass PDF printing**
- **Staff Check-In (`/staff/checkin`)**: QR camera/image scan with Vietnamese validation feedback
- **Admin Dashboard (`/admin/*`)**: Recharts revenue analytics, full CRUD (movies, genres, people, cinemas, rooms, seats, showtimes, pricing, combos, promotions, news, festivals, users), Cloudinary image uploads, loyalty configuration
- **Refund Queue (`/admin/refunds`)**: live 30s polling pending badge & top banner, VietQR bank info with logo/BIN, **private Cloudinary proof upload**, structured rejection reasons, and **10-minute signed proof viewer** with countdown & refresh

## Getting Started

```powershell
cd admin-web
Copy-Item .env.example .env   # Set VITE_API_URL (e.g. http://localhost:8081/api/v1)
npm install
npm run dev
```

## Lint, Test & Build

```powershell
npm run lint            # ESLint (0 errors, 0 warnings)
npm test                # Vitest + React Testing Library (8 files, 23 tests)
npm run test:coverage   # Run tests with V8 coverage summary
npm run build           # tsc -b && vite build
```
