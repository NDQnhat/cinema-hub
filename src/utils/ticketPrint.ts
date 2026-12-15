import type { Booking } from '../types';
import { formatCurrency, formatDate, formatTime } from './cn';

const escapeHtml = (value?: string | number) =>
  String(value ?? '')
    .replace(/&/g, '&amp;')
    .replace(/</g, '&lt;')
    .replace(/>/g, '&gt;')
    .replace(/"/g, '&quot;')
    .replace(/'/g, '&#039;');

export const printBookingTicket = (booking: Booking) => {
  const tickets = booking.tickets?.length
    ? booking.tickets
    : booking.qrCode
      ? [{ id: 0, ticketCode: booking.bookingCode || String(booking.id), qrUrl: booking.qrCode, status: 'VALID' as const }]
      : [];
  const ticketRows = tickets.map((ticket) => `
    <div class="ticket-code">
      <span>${escapeHtml(ticket.ticketCode)}</span>
      <small>${escapeHtml(ticket.status || 'VALID')}</small>
    </div>
  `).join('');

  const html = `
<!doctype html>
<html>
<head>
  <meta charset="utf-8" />
  <title>Ticket ${escapeHtml(booking.bookingCode || booking.id)}</title>
  <style>
    * { box-sizing: border-box; }
    body { margin: 0; padding: 32px; font-family: Arial, sans-serif; color: #111827; background: #f3f4f6; }
    .ticket { max-width: 720px; margin: 0 auto; background: #fff; border: 1px solid #d1d5db; border-radius: 12px; overflow: hidden; }
    .header { padding: 24px; color: white; background: #111827; }
    .header h1 { margin: 0 0 8px; font-size: 28px; }
    .header p { margin: 0; color: #d1d5db; }
    .content { padding: 24px; display: grid; gap: 18px; }
    .grid { display: grid; grid-template-columns: repeat(2, minmax(0, 1fr)); gap: 14px 24px; }
    .label { margin: 0 0 4px; font-size: 12px; text-transform: uppercase; color: #6b7280; letter-spacing: .04em; }
    .value { margin: 0; font-size: 16px; font-weight: 700; }
    .total { display: flex; justify-content: space-between; align-items: center; padding-top: 18px; border-top: 1px solid #e5e7eb; font-size: 20px; font-weight: 800; }
    .ticket-code { display: flex; justify-content: space-between; gap: 16px; padding: 12px 14px; border: 1px dashed #9ca3af; border-radius: 8px; font-family: Consolas, monospace; }
    .ticket-code small { color: #6b7280; }
    @media print {
      body { padding: 0; background: #fff; }
      .ticket { border-radius: 0; border: none; }
    }
  </style>
</head>
<body>
  <main class="ticket">
    <section class="header">
      <h1>${escapeHtml(booking.movieTitle || 'Cinema Hub Ticket')}</h1>
      <p>Booking ${escapeHtml(booking.bookingCode || booking.id)}</p>
    </section>
    <section class="content">
      <div class="grid">
        <div><p class="label">Cinema</p><p class="value">${escapeHtml(booking.cinemaName)}</p></div>
        <div><p class="label">Room</p><p class="value">${escapeHtml(booking.roomName)}</p></div>
        <div><p class="label">Date</p><p class="value">${escapeHtml(formatDate(booking.startTime))}</p></div>
        <div><p class="label">Time</p><p class="value">${escapeHtml(formatTime(booking.startTime))}</p></div>
        <div><p class="label">Seats</p><p class="value">${escapeHtml(booking.seatNumbers?.join(', '))}</p></div>
        <div><p class="label">Status</p><p class="value">${escapeHtml(booking.status)}</p></div>
      </div>
      ${ticketRows}
      <div class="total"><span>Total</span><span>${escapeHtml(formatCurrency(booking.totalAmount))}</span></div>
    </section>
  </main>
</body>
</html>`;

  const printWindow = window.open('', '_blank', 'width=820,height=720');
  if (!printWindow) {
    window.print();
    return;
  }
  printWindow.opener = null;
  printWindow.document.open();
  printWindow.document.write(html);
  printWindow.document.close();
  printWindow.focus();
  window.setTimeout(() => {
    try {
      printWindow.print();
    } catch {
      // ignore if user already closed print popup
    }
  }, 200);
};
