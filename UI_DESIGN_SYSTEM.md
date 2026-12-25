# UI_DESIGN_SYSTEM.md — Cinema Hub Visual & UX Standards

## 1. Visual Identity & Palette
Cinema Hub uses a dark cinema aesthetic shared across customer and operations apps:
- **Canvas Primary:** `#0f1115` (`bg-dark-950` / admin main background)
- **Surface Card / Panel:** `#1a1d23` / `#161b22` (`glass-card`, bordered `1px solid rgba(255,255,255,0.08)` or `#2a2f3a`)
- **Primary Brand Accent (Cinema Crimson):** `#e50914` (hover `#b91c1c` / `#dc2626`)
- **Secondary VIP / Loyalty Gold:** `#f59e0b` (amber/gold badges, VIP seats, loyalty tier highlights)
- **Semantic Status Colors:**
  - Success / Paid / Valid: Emerald `#10b981` (`bg-emerald-500/10 border-emerald-500/30 text-emerald-400`)
  - Warning / Pending / Gap Alert: Amber `#f59e0b` (`bg-amber-500/10 border-amber-500/30 text-amber-300`)
  - Danger / Cancelled / Blocked: Red `#ef4444` (`bg-red-500/10 border-red-500/30 text-red-400`)
  - Info / Refunded / Checked-in: Cyan/Blue `#06b6d4` / `#3b82f6`

---

## 2. Shared Component Conventions
- **Buttons:** Clear primary/secondary/danger/ghost hierarchy, always show loading spinner and `disabled` state while requests are in flight to prevent double submission.
- **Modals & Drawers:** Esc-key dismissal only when open, explicit Cancel & Confirm actions, never dismiss destructive confirmations accidentally.
- **Forms & Verification (OTP / Checkout / Config):**
  - Client-side validation mirrors backend rules and shows inline Vietnamese messages per field.
  - OTP inputs support 6-digit numeric entry, live 60-second resend countdown, and visible 15-minute lockout guidance on `429`.
- **Seat Map & Anti-Single-Seat-Gap UX:**
  - Color legend clearly distinguishes: Available (slate), Selected (crimson), VIP (amber/gold), Couple (pink), Held (yellow), Booked (muted/X).
  - Violating the single-seat-gap rule highlights affected seat codes (e.g. `A2`) in an inline alert banner and blocks checkout progression until corrected.

---

## 3. Feature-Specific UI Patterns
- **Notification Bell (`user-web` Header):** Unread badge capped at `99+`, dropdown popover showing latest items with unread dot + type icon + relative timestamp, click marks read and deep-links to relevant page.
- **Membership Tier Cards (`user-web` & `admin-web`):**
  - `BRONZE`: warm copper/stone gradient
  - `SILVER`: cool metallic slate gradient
  - `GOLD`: amber-gold gradient
  - `PLATINUM`: sleek obsidian + platinum shimmer border
- **Staff Counter POS (`admin-web` `/staff/pos`):** High-density split layout (Left: Showtime + Live SSE Seat Grid + Combos; Right: Order Summary + Customer Quick-Select + Cash Change Calculator + Instant Ticket Print/PDF).
- **Cinema Boarding-Pass PDF Ticket (`ticketPdf.ts`):**
  - Ticket card aspect ratio structured like a physical cinema boarding pass: dark obsidian background (`#0f1115`), crimson top strip (`#e50914`), gold seat highlight (`#f59e0b`), perforated vertical stub divider, crisp QR code on white high-contrast square (`#ffffff` quiet zone so optical scanners read reliably), movie title, cinema/room, date/time, seat code, ticket code, combos, and amount paid.
  - Must render full Vietnamese diacritics cleanly via offscreen 2x canvas -> PDF embedding.

---

## 4. Branded Email Template Spec (`EmailTemplateService`)
- Inline-CSS table layout (`max-width: 600px`) compatible with Gmail/Outlook web & mobile clients.
- Dark header bar `#0f1115` with `#e50914` accent strip and **CINEMA HUB** wordmark.
- Large monospace OTP code box (`32px`, `letter-spacing: 8px`) with explicit expiry notice and security warning ("Không chia sẻ mã này cho bất kỳ ai").
- Structured summary table for booking confirmation and refund confirmation emails, plus brand footer (`mailFromName`, `supportEmail`).
