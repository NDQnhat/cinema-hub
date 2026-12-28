import { createElement } from 'react';
import { renderToStaticMarkup } from 'react-dom/server';
import { QRCodeSVG } from 'qrcode.react';
import type { Booking } from '../types';
import useAuthStore from '../stores/authStore';

const escapeHtml = (value?: string | number) =>
  String(value ?? '')
    .replace(/&/g, '&amp;')
    .replace(/</g, '&lt;')
    .replace(/>/g, '&gt;')
    .replace(/"/g, '&quot;')
    .replace(/'/g, '&#039;');

const formatDateVi = (iso?: string): string => {
  if (!iso) return '--/--/----';
  const d = new Date(iso);
  if (Number.isNaN(d.getTime())) return String(iso);
  return d.toLocaleDateString('vi-VN', {
    weekday: 'short',
    day: '2-digit',
    month: '2-digit',
    year: 'numeric',
  });
};

const formatTimeVi = (iso?: string): string => {
  if (!iso) return '--:--';
  const d = new Date(iso);
  if (Number.isNaN(d.getTime())) return '--:--';
  return d.toLocaleTimeString('vi-VN', { hour: '2-digit', minute: '2-digit' });
};

const formatVnd = (amount?: number): string =>
  `${Number(amount ?? 0).toLocaleString('vi-VN')}đ`;

const renderQrSvg = (payload: string): string =>
  renderToStaticMarkup(
    createElement(QRCodeSVG, {
      value: payload,
      size: 168,
      level: 'M',
      bgColor: '#FFFFFF',
      fgColor: '#000000',
      marginSize: 1,
    })
  );

const cleanupPrint = (iframe: HTMLIFrameElement, originalTitle: string) => {
  window.setTimeout(() => {
    try {
      if (document.title !== originalTitle) {
        document.title = originalTitle;
      }
      iframe.remove();
    } catch {
      // ignore if already removed
    }
  }, 500);
};

export const printBookingTicket = (booking: Booking) => {
  const bookingCode = booking.bookingCode || `BK-${booking.id}`;
  const safeFileCode = bookingCode.replace(/[^a-zA-Z0-9_-]/g, '') || String(booking.id);
  const tickets = booking.tickets?.length
    ? booking.tickets
    : [{
        id: 0,
        ticketCode: bookingCode,
        qrToken: undefined,
        qrUrl: booking.qrCode,
        status: 'VALID' as const,
      }];

  const currentUser = useAuthStore.getState().user;
  const customerName = currentUser?.fullName || currentUser?.email || 'Khách hàng Cinema Hub';
  const seatsLabel = booking.seatNumbers?.length ? booking.seatNumbers.join(', ') : '--';
  const dateLabel = formatDateVi(booking.startTime);
  const timeLabel = formatTimeVi(booking.startTime);
  const totalLabel = formatVnd(booking.totalAmount);
  const comboSummary =
    booking.combos && booking.combos.length > 0
      ? booking.combos.map((c) => `${c.comboName || `Combo #${c.comboId}`} x${c.quantity}`).join(', ')
      : 'Không kèm combo';

  const pagesHtml = tickets
    .map((ticket, idx) => {
      const ticketCode = ticket.ticketCode || bookingCode;
      const qrPayload = ticket.qrUrl || ticket.qrToken || booking.qrCode || ticketCode;
      const qrSvg = renderQrSvg(qrPayload);

      return `
        <div class="sheet">
          <article class="card">
            <header class="header">
              <div class="header-left">
                <div class="brand">CINEMA HUB</div>
                <div class="subtitle">VÉ XEM PHIM ĐIỆN TỬ • BOARDING PASS</div>
              </div>
              <div class="header-right">
                <div class="ticket-index">VÉ ${idx + 1}/${tickets.length}</div>
                <div class="booking-ref">#${escapeHtml(bookingCode)}</div>
              </div>
            </header>

            <div class="body">
              <section class="main-col">
                <div class="field-label">PHIM CHIẾU</div>
                <h1 class="movie-title">${escapeHtml(booking.movieTitle || 'Suất chiếu Cinema Hub')}</h1>

                <div class="grid">
                  <div>
                    <div class="field-label">RẠP CHIẾU</div>
                    <div class="field-value">${escapeHtml(booking.cinemaName || 'Cinema Hub')}</div>
                  </div>
                  <div>
                    <div class="field-label">PHÒNG CHIẾU</div>
                    <div class="field-value">${escapeHtml(booking.roomName || '--')}</div>
                  </div>
                  <div>
                    <div class="field-label">NGÀY CHIẾU</div>
                    <div class="field-value">${escapeHtml(dateLabel)}</div>
                  </div>
                  <div>
                    <div class="field-label">GIỜ BẮT ĐẦU</div>
                    <div class="field-value accent">${escapeHtml(timeLabel)}</div>
                  </div>
                  <div>
                    <div class="field-label">GHẾ NGỒI</div>
                    <div class="field-value accent">${escapeHtml(seatsLabel)}</div>
                  </div>
                  <div>
                    <div class="field-label">KHÁCH HÀNG</div>
                    <div class="field-value">${escapeHtml(customerName)}</div>
                  </div>
                </div>

                <div class="footer-pill">
                  <span class="combo-text">Bắp nước: ${escapeHtml(comboSummary.slice(0, 48))}</span>
                  <span class="total-text">TỔNG: ${escapeHtml(totalLabel)}</span>
                </div>
              </section>

              <aside class="stub-col">
                <div class="qr-frame">${qrSvg}</div>
                <div class="ticket-code">${escapeHtml(ticketCode)}</div>
                <div class="scan-label">QUÉT MÃ QR TẠI CỔNG SOÁT VÉ</div>
                <div class="scan-note">Vé có giá trị cho 01 lượt vào phòng chiếu</div>
              </aside>
            </div>

            <span class="notch notch-top" aria-hidden="true"></span>
            <span class="notch notch-bottom" aria-hidden="true"></span>
          </article>
        </div>
      `;
    })
    .join('');

  const html = `<!doctype html>
<html lang="vi">
<head>
  <meta charset="utf-8" />
  <title>CinemaHub-Ticket-${escapeHtml(safeFileCode)}</title>
  <style>
    * { box-sizing: border-box; -webkit-print-color-adjust: exact !important; print-color-adjust: exact !important; }
    @page { size: A5 landscape; margin: 0; }
    html, body { margin: 0; padding: 0; background: #0f1117; font-family: 'Segoe UI', Arial, Helvetica, sans-serif; color: #111827; }
    .sheet {
      width: 210mm;
      height: 148mm;
      background: #0f1117;
      display: flex;
      align-items: center;
      justify-content: center;
      padding: 8mm;
      page-break-after: always;
      break-after: page;
    }
    .sheet:last-child { page-break-after: auto; break-after: auto; }
    .card {
      position: relative;
      width: 100%;
      height: 100%;
      background: #fafafc;
      border-radius: 14px;
      overflow: hidden;
      display: flex;
      flex-direction: column;
    }
    .header {
      height: 22mm;
      background: linear-gradient(90deg, #14161f 0%, #1e1118 60%, #b80710 100%);
      border-bottom: 3px solid #e50914;
      display: flex;
      align-items: center;
      justify-content: space-between;
      color: #ffffff;
    }
    .header-left { padding: 0 7mm; flex: 0 0 70%; }
    .brand { font-size: 16pt; font-weight: 800; letter-spacing: 0.03em; line-height: 1.1; }
    .subtitle { font-size: 7.5pt; font-weight: 600; color: #d1d5db; letter-spacing: 0.05em; margin-top: 2px; }
    .header-right { padding: 0 6mm; flex: 0 0 30%; text-align: left; }
    .ticket-index { font-size: 9.5pt; font-weight: 700; color: #fee2e2; }
    .booking-ref { font-size: 8pt; font-weight: 600; color: #f9fafb; font-family: Consolas, monospace; margin-top: 2px; }
    .body { flex: 1; display: flex; min-height: 0; }
    .main-col {
      flex: 0 0 70%;
      padding: 6mm 7mm;
      display: flex;
      flex-direction: column;
      background: #fafafc;
    }
    .field-label { font-size: 7pt; font-weight: 700; color: #6b7280; letter-spacing: 0.05em; text-transform: uppercase; margin-bottom: 2px; }
    .movie-title { font-size: 17pt; font-weight: 800; color: #111827; margin: 0 0 5mm; line-height: 1.2; }
    .grid { display: grid; grid-template-columns: repeat(2, minmax(0, 1fr)); gap: 4.5mm 6mm; }
    .field-value { font-size: 10.5pt; font-weight: 700; color: #111827; line-height: 1.25; }
    .field-value.accent { font-size: 13pt; font-weight: 800; color: #e50914; }
    .footer-pill {
      margin-top: auto;
      background: #f3f4f6;
      border-radius: 8px;
      padding: 3.5mm 4.5mm;
      display: flex;
      align-items: center;
      justify-content: space-between;
      gap: 4mm;
    }
    .combo-text { font-size: 8pt; font-weight: 600; color: #4b5563; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
    .total-text { font-size: 11pt; font-weight: 800; color: #111827; white-space: nowrap; }
    .stub-col {
      flex: 0 0 30%;
      background: #f3f4f6;
      border-left: 2px dashed #cbd5e1;
      padding: 6mm 4mm;
      display: flex;
      flex-direction: column;
      align-items: center;
      justify-content: center;
      text-align: center;
    }
    .qr-frame {
      background: #ffffff;
      border: 1.5px solid #e5e7eb;
      border-radius: 10px;
      padding: 3mm;
      line-height: 0;
      margin-bottom: 4mm;
    }
    .qr-frame svg { width: 38mm; height: 38mm; display: block; }
    .ticket-code { font-family: Consolas, monospace; font-size: 9pt; font-weight: 700; color: #111827; word-break: break-all; margin-bottom: 2.5mm; }
    .scan-label { font-size: 7.5pt; font-weight: 700; color: #059669; margin-bottom: 1.5mm; }
    .scan-note { font-size: 6.5pt; font-weight: 500; color: #6b7280; }
    .notch {
      position: absolute;
      left: 70%;
      width: 14px;
      height: 14px;
      background: #0f1117;
      border-radius: 999px;
      transform: translateX(-50%);
    }
    .notch-top { top: -7px; }
    .notch-bottom { bottom: -7px; }
  </style>
</head>
<body>${pagesHtml}</body>
</html>`;

  const iframe = document.createElement('iframe');
  iframe.setAttribute('aria-hidden', 'true');
  iframe.style.position = 'fixed';
  iframe.style.right = '0';
  iframe.style.bottom = '0';
  iframe.style.width = '0';
  iframe.style.height = '0';
  iframe.style.border = '0';
  iframe.style.visibility = 'hidden';

  document.body.appendChild(iframe);

  const frameWin = iframe.contentWindow;
  const frameDoc = iframe.contentDocument || frameWin?.document;
  if (!frameWin || !frameDoc) {
    cleanupPrint(iframe, document.title);
    window.print();
    return;
  }

  frameDoc.open();
  frameDoc.write(html);
  frameDoc.close();

  // Chrome/Brave derives the default "Save as PDF" filename from the parent document.title.
  const originalTitle = document.title;
  const pdfTitle = `CinemaHub-Ticket-${safeFileCode}`;

  window.setTimeout(() => {
    try {
      document.title = pdfTitle;
      frameWin.onafterprint = () => cleanupPrint(iframe, originalTitle);
      frameWin.focus();
      frameWin.print();
    } catch {
      document.title = originalTitle;
    } finally {
      window.setTimeout(() => cleanupPrint(iframe, originalTitle), 60000);
    }
  }, 150);
};
