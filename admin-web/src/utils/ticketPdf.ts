import QRCode from "qrcode";
import { jsPDF } from "jspdf";

export interface TicketPdfBookingData {
  id: string | number;
  bookingCode?: string;
  movieTitle?: string;
  cinemaName?: string;
  roomName?: string;
  showtimeStartTime?: string;
  seatCodes?: string;
  totalSeats?: number;
  finalAmount?: number;
  subtotalTicket?: number;
  subtotalFood?: number;
  discountAmount?: number;
  userFullName?: string;
  userEmail?: string;
  status?: string;
  combos?: Array<{
    concessionName?: string;
    name?: string;
    quantity?: number;
    unitPrice?: number;
  }>;
  tickets?: Array<{
    id?: number;
    ticketCode?: string;
    qrToken?: string;
    qrUrl?: string;
    status?: string;
    checkedIn?: boolean;
  }>;
}

const formatDateTimeVi = (iso?: string): { date: string; time: string } => {
  if (!iso) return { date: "--/--/----", time: "--:--" };
  const d = new Date(iso);
  if (Number.isNaN(d.getTime())) return { date: String(iso), time: "--:--" };
  return {
    date: d.toLocaleDateString("vi-VN", {
      weekday: "short",
      day: "2-digit",
      month: "2-digit",
      year: "numeric",
    }),
    time: d.toLocaleTimeString("vi-VN", { hour: "2-digit", minute: "2-digit" }),
  };
};

const drawRoundedRect = (
  ctx: CanvasRenderingContext2D,
  x: number,
  y: number,
  w: number,
  h: number,
  r: number
) => {
  ctx.beginPath();
  ctx.moveTo(x + r, y);
  ctx.lineTo(x + w - r, y);
  ctx.quadraticCurveTo(x + w, y, x + w, y + r);
  ctx.lineTo(x + w, y + h - r);
  ctx.quadraticCurveTo(x + w, y + h, x + w - r, y + h);
  ctx.lineTo(x + r, y + h);
  ctx.quadraticCurveTo(x, y + h, x, y + h - r);
  ctx.lineTo(x, y + r);
  ctx.quadraticCurveTo(x, y, x + r, y);
  ctx.closePath();
};

const wrapText = (
  ctx: CanvasRenderingContext2D,
  text: string,
  maxWidth: number,
  maxLines = 2
): string[] => {
  const words = text.split(/\s+/).filter(Boolean);
  const lines: string[] = [];
  let current = "";
  for (let i = 0; i < words.length; i += 1) {
    const word = words[i];
    const candidate = current ? `${current} ${word}` : word;
    if (ctx.measureText(candidate).width <= maxWidth) {
      current = candidate;
    } else if (lines.length === maxLines - 1) {
      const rest = [current, word, ...words.slice(i + 1)].filter(Boolean).join(" ");
      let trimmed = rest;
      while (trimmed.length > 1 && ctx.measureText(`${trimmed}...`).width > maxWidth) {
        trimmed = trimmed.slice(0, -1).trimEnd();
      }
      current = trimmed.length < rest.length ? `${trimmed}...` : trimmed;
      break;
    } else {
      if (current) lines.push(current);
      current = word;
    }
  }
  if (current) lines.push(current);
  return lines.slice(0, maxLines);
};

const loadImage = (src: string): Promise<HTMLImageElement> =>
  new Promise((resolve, reject) => {
    const img = new Image();
    img.onload = () => resolve(img);
    img.onerror = reject;
    img.src = src;
  });

const renderTicketPageCanvas = async (
  booking: TicketPdfBookingData,
  ticketIndex: number,
  totalPages: number
): Promise<HTMLCanvasElement> => {
  const width = 1680;
  const height = 840;
  const canvas = document.createElement("canvas");
  canvas.width = width;
  canvas.height = height;
  const ctx = canvas.getContext("2d");
  if (!ctx) throw new Error("Canvas context not supported");

  const ticket = booking.tickets?.[ticketIndex];
  const bookingCode = booking.bookingCode || `BK-${booking.id}`;
  const ticketCode = ticket?.ticketCode || bookingCode;
  const qrPayload = ticket?.qrUrl || ticket?.qrToken || ticketCode;
  const { date, time } = formatDateTimeVi(booking.showtimeStartTime);
  const finalAmount = Number(booking.finalAmount ?? 0).toLocaleString("vi-VN") + "đ";

  // Dark outer matte background
  ctx.fillStyle = "#0F1117";
  ctx.fillRect(0, 0, width, height);

  // Boarding pass white card with shadow effect
  const cardX = 48;
  const cardY = 44;
  const cardW = width - 96;
  const cardH = height - 88;
  const stubX = cardX + Math.round(cardW * 0.7);

  ctx.save();
  drawRoundedRect(ctx, cardX, cardY, cardW, cardH, 28);
  ctx.fillStyle = "#FAFAFC";
  ctx.fill();
  ctx.clip();

  // Top crimson brand header across whole card
  const headerH = 128;
  const grad = ctx.createLinearGradient(cardX, cardY, cardX + cardW, cardY);
  grad.addColorStop(0, "#14161F");
  grad.addColorStop(0.6, "#1E1118");
  grad.addColorStop(1, "#B80710");
  ctx.fillStyle = grad;
  ctx.fillRect(cardX, cardY, cardW, headerH);

  // Red brand accent bar
  ctx.fillStyle = "#E50914";
  ctx.fillRect(cardX, cardY + headerH - 6, cardW, 6);

  // Brand title
  ctx.fillStyle = "#FFFFFF";
  ctx.font = "800 34px 'Segoe UI', Arial, sans-serif";
  ctx.fillText("CINEMA HUB", cardX + 44, cardY + 62);
  ctx.fillStyle = "#D1D5DB";
  ctx.font = "600 18px 'Segoe UI', Arial, sans-serif";
  ctx.fillText("VÉ XEM PHIM ĐIỆN TỬ • BOARDING PASS", cardX + 44, cardY + 96);

  // Right header stub label & status badge
  ctx.fillStyle = "#FEE2E2";
  ctx.font = "700 20px 'Segoe UI', Arial, sans-serif";
  ctx.fillText(`VÉ ${ticketIndex + 1}/${totalPages}`, stubX + 36, cardY + 56);
  ctx.fillStyle = "#F9FAFB";
  ctx.font = "600 16px 'Consolas', monospace";
  ctx.fillText(`#${bookingCode}`, stubX + 36, cardY + 92);

  // Main section: Movie title
  const bodyTop = cardY + headerH + 44;
  ctx.fillStyle = "#6B7280";
  ctx.font = "700 16px 'Segoe UI', Arial, sans-serif";
  ctx.fillText("PHIM CHIẾU", cardX + 44, bodyTop);

  ctx.fillStyle = "#111827";
  ctx.font = "800 38px 'Segoe UI', Arial, sans-serif";
  const movieLines = wrapText(ctx, booking.movieTitle || "Suất chiếu Cinema Hub", stubX - cardX - 100, 2);
  movieLines.forEach((line, idx) => {
    ctx.fillText(line, cardX + 44, bodyTop + 46 + idx * 46);
  });

  // Info grid (2 columns x 3 rows)
  const gridY = bodyTop + 132;
  const col1 = cardX + 44;
  const col2 = cardX + 540;

  const drawField = (x: number, y: number, label: string, value: string, accent = false) => {
    ctx.fillStyle = "#6B7280";
    ctx.font = "700 15px 'Segoe UI', Arial, sans-serif";
    ctx.fillText(label, x, y);
    ctx.fillStyle = accent ? "#E50914" : "#111827";
    ctx.font = accent
      ? "800 30px 'Segoe UI', Arial, sans-serif"
      : "700 23px 'Segoe UI', Arial, sans-serif";
    ctx.fillText(value, x, y + 32);
  };

  drawField(col1, gridY, "RẠP CHIẾU", booking.cinemaName || "Cinema Hub");
  drawField(col2, gridY, "PHÒNG CHIẾU", booking.roomName || "--");

  drawField(col1, gridY + 95, "NGÀY CHIẾU", date);
  drawField(col2, gridY + 95, "GIỜ BẮT ĐẦU", time, true);

  drawField(col1, gridY + 190, "GHẾ NGỒI", booking.seatCodes || "--", true);
  drawField(
    col2,
    gridY + 190,
    "KHÁCH HÀNG",
    booking.userFullName || booking.userEmail || "Khách tại quầy"
  );

  // Combo & Total footer inside left area
  const footerY = cardY + cardH - 86;
  ctx.fillStyle = "#F3F4F6";
  drawRoundedRect(ctx, cardX + 40, footerY - 12, stubX - cardX - 80, 70, 14);
  ctx.fill();

  const comboSummary =
    booking.combos && booking.combos.length > 0
      ? booking.combos
          .map((c) => `${c.concessionName || c.name || "Combo"} x${c.quantity ?? 1}`)
          .join(", ")
      : "Không kèm combo";

  ctx.fillStyle = "#4B5563";
  ctx.font = "600 17px 'Segoe UI', Arial, sans-serif";
  ctx.fillText(`Bắp nước: ${comboSummary.slice(0, 48)}`, cardX + 60, footerY + 29);

  ctx.fillStyle = "#111827";
  ctx.font = "800 24px 'Segoe UI', Arial, sans-serif";
  ctx.textAlign = "right";
  ctx.fillText(`TỔNG: ${finalAmount}`, stubX - 60, footerY + 31);
  ctx.textAlign = "left";

  // Right stub section: QR + Ticket Code
  ctx.fillStyle = "#F3F4F6";
  ctx.fillRect(stubX, cardY + headerH, cardX + cardW - stubX, cardH - headerH);

  const qrDataUrl = await QRCode.toDataURL(qrPayload, {
    width: 300,
    margin: 1,
    errorCorrectionLevel: "M",
  });
  const qrImg = await loadImage(qrDataUrl);
  const qrSize = 270;
  const qrX = stubX + Math.round((cardX + cardW - stubX - qrSize) / 2);
  const qrY = cardY + headerH + 64;

  // White QR frame
  ctx.fillStyle = "#FFFFFF";
  drawRoundedRect(ctx, qrX - 16, qrY - 16, qrSize + 32, qrSize + 32, 18);
  ctx.fill();
  ctx.strokeStyle = "#E5E7EB";
  ctx.lineWidth = 2;
  ctx.stroke();

  ctx.drawImage(qrImg, qrX, qrY, qrSize, qrSize);

  const stubCenterX = stubX + (cardX + cardW - stubX) / 2;
  ctx.textAlign = "center";
  ctx.fillStyle = "#111827";
  ctx.font = "700 20px 'Consolas', monospace";
  ctx.fillText(ticketCode, stubCenterX, qrY + qrSize + 56);

  ctx.fillStyle = "#059669";
  ctx.font = "700 17px 'Segoe UI', Arial, sans-serif";
  ctx.fillText("QUÉT MÃ QR TẠI CỔNG SOÁT VÉ", stubCenterX, qrY + qrSize + 90);

  ctx.fillStyle = "#6B7280";
  ctx.font = "500 14px 'Segoe UI', Arial, sans-serif";
  ctx.fillText("Vé có giá trị cho 01 lượt vào phòng chiếu", stubCenterX, qrY + qrSize + 120);
  ctx.textAlign = "left";

  // Dashed perforation vertical divider
  ctx.save();
  ctx.setLineDash([12, 10]);
  ctx.strokeStyle = "#CBD5E1";
  ctx.lineWidth = 3;
  ctx.beginPath();
  ctx.moveTo(stubX, cardY + headerH + 14);
  ctx.lineTo(stubX, cardY + cardH - 14);
  ctx.stroke();
  ctx.restore();

  ctx.restore();

  // Outer card notches (semi-circles at perforation line)
  ctx.fillStyle = "#0F1117";
  ctx.beginPath();
  ctx.arc(stubX, cardY, 20, 0, Math.PI, false);
  ctx.fill();
  ctx.beginPath();
  ctx.arc(stubX, cardY + cardH, 20, Math.PI, 0, false);
  ctx.fill();

  return canvas;
};

export const downloadBookingTicketPdf = async (booking: TicketPdfBookingData): Promise<void> => {
  const totalPages = Math.max(1, booking.tickets?.length || 1);
  const doc = new jsPDF({
    orientation: "landscape",
    unit: "mm",
    format: "a5", // 210mm x 148mm
  });

  for (let i = 0; i < totalPages; i++) {
    if (i > 0) doc.addPage("a5", "landscape");
    const canvas = await renderTicketPageCanvas(booking, i, totalPages);
    const imgData = canvas.toDataURL("image/png", 1.0);
    doc.addImage(imgData, "PNG", 0, 21.5, 210, 105);
  }

  const fileCode = (booking.bookingCode || `booking-${booking.id}`).replace(/[^a-zA-Z0-9_-]/g, "");
  doc.save(`CinemaHub-Ticket-${fileCode}.pdf`);
};

export const printBookingTicket = async (booking: TicketPdfBookingData): Promise<void> => {
  const totalPages = Math.max(1, booking.tickets?.length || 1);
  const images: string[] = [];
  for (let i = 0; i < totalPages; i++) {
    const canvas = await renderTicketPageCanvas(booking, i, totalPages);
    images.push(canvas.toDataURL("image/png", 1.0));
  }

  const fileCode = (booking.bookingCode || `booking-${booking.id}`).replace(/[^a-zA-Z0-9_-]/g, "");
  const imgsHtml = images
    .map(
      (src) =>
        `<div class="sheet"><img src="${src}" alt="Vé xem phim Cinema Hub" /></div>`
    )
    .join("");

  const html = `<!doctype html>
<html lang="vi">
<head>
  <meta charset="utf-8" />
  <title>CinemaHub-Ticket-${fileCode}</title>
  <style>
    * { box-sizing: border-box; -webkit-print-color-adjust: exact !important; print-color-adjust: exact !important; }
    @page { size: A5 landscape; margin: 0; }
    html, body { margin: 0; padding: 0; background: #0f1117; }
    .sheet { width: 210mm; height: 148mm; background: #0f1117; display: flex; align-items: center; justify-content: center; page-break-after: always; break-after: page; }
    .sheet:last-child { page-break-after: auto; break-after: auto; }
    img { width: 210mm; height: 105mm; display: block; object-fit: contain; }
  </style>
</head>
<body>${imgsHtml}</body>
</html>`;

  const iframe = document.createElement("iframe");
  iframe.setAttribute("aria-hidden", "true");
  iframe.style.position = "fixed";
  iframe.style.right = "0";
  iframe.style.bottom = "0";
  iframe.style.width = "0";
  iframe.style.height = "0";
  iframe.style.border = "0";
  iframe.style.visibility = "hidden";
  document.body.appendChild(iframe);

  const originalTitle = document.title;
  const printTitle = `CinemaHub-Ticket-${fileCode}`;
  let cleaned = false;
  const cleanup = () => {
    if (cleaned) return;
    cleaned = true;
    window.setTimeout(() => {
      try {
        // Only restore document.title if another concurrent print job has not taken it over (AW-14)
        if (document.title === printTitle) document.title = originalTitle;
        iframe.remove();
      } catch {
        // ignore
      }
    }, 500);
  };

  const frameWin = iframe.contentWindow;
  const frameDoc = iframe.contentDocument || frameWin?.document;
  if (!frameWin || !frameDoc) {
    cleanup();
    throw new Error("Không thể khởi tạo khung in vé.");
  }

  frameDoc.open();
  frameDoc.write(html);
  frameDoc.close();

  const imgs = Array.from(frameDoc.images);
  let printed = false;
  let fallbackTimer: number | null = null;
  const triggerPrint = () => {
    if (printed) return;
    printed = true;
    if (fallbackTimer !== null) {
      window.clearTimeout(fallbackTimer);
      fallbackTimer = null;
    }
    try {
      document.title = printTitle;
      frameWin.onafterprint = cleanup;
      frameWin.focus();
      frameWin.print();
    } catch {
      if (document.title === printTitle) document.title = originalTitle;
    } finally {
      window.setTimeout(cleanup, 60000);
    }
  };

  if (imgs.length === 0) {
    window.setTimeout(triggerPrint, 120);
    return;
  }
  let remaining = imgs.length;
  const done = () => {
    remaining -= 1;
    if (remaining <= 0) triggerPrint();
  };
  for (const img of imgs) {
    if (img.complete) done();
    else {
      img.addEventListener("load", done, { once: true });
      img.addEventListener("error", done, { once: true });
    }
  }
  fallbackTimer = window.setTimeout(triggerPrint, 1500);
};
