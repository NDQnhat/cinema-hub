package mail

import (
	"fmt"
	"html"
	"strings"
)

// TemplateRenderer mirrors com.ptit.movie.service.EmailTemplateService with
// HTML escaping on every dynamic input to prevent XSS / HTML injection.
type TemplateRenderer struct {
	BrandName    string
	SupportEmail string
}

// NewTemplateRenderer builds a TemplateRenderer with defaults matching EmailTemplateService.java.
func NewTemplateRenderer(brandName, supportEmail string) *TemplateRenderer {
	if strings.TrimSpace(brandName) == "" {
		brandName = "Cinema Hub"
	}
	if strings.TrimSpace(supportEmail) == "" {
		supportEmail = "support@cinemahub.vn"
	}
	return &TemplateRenderer{
		BrandName:    brandName,
		SupportEmail: supportEmail,
	}
}

// RenderRegistrationOtp mirrors EmailTemplateService.renderRegistrationOtp.
func (t *TemplateRenderer) RenderRegistrationOtp(fullName, otp string, expiryMinutes int) string {
	safeName := escapeOrDefault(fullName, "Quý khách")
	safeOtp := html.EscapeString(otp)
	body := fmt.Sprintf(`<p style="margin:0 0 16px;color:#e5e7eb;font-size:15px;line-height:1.6;">
  Xin chào <strong style="color:#ffffff;">%s</strong>,
</p>
<p style="margin:0 0 20px;color:#cbd5e1;font-size:14px;line-height:1.6;">
  Cảm ơn bạn đã đăng ký tài khoản thành viên tại <strong style="color:#f59e0b;">%s</strong>.
  Vui lòng nhập mã xác thực OTP dưới đây để hoàn tất kích hoạt tài khoản email của bạn:
</p>
%s
<p style="margin:20px 0 0;color:#94a3b8;font-size:13px;line-height:1.6;">
  Mã có hiệu lực trong <strong>%d phút</strong>. Vì lý do bảo mật, tuyệt đối không chia sẻ mã này cho bất kỳ ai (kể cả nhân viên rạp).
</p>`, safeName, html.EscapeString(t.BrandName), renderOtpBox(safeOtp), expiryMinutes)
	return t.wrapLayout("Xác thực tài khoản Email", body)
}

// RenderPasswordResetOtp mirrors EmailTemplateService.renderPasswordResetOtp.
func (t *TemplateRenderer) RenderPasswordResetOtp(fullName, otp string, expiryMinutes int) string {
	safeName := escapeOrDefault(fullName, "Quý khách")
	safeOtp := html.EscapeString(otp)
	body := fmt.Sprintf(`<p style="margin:0 0 16px;color:#e5e7eb;font-size:15px;line-height:1.6;">
  Xin chào <strong style="color:#ffffff;">%s</strong>,
</p>
<p style="margin:0 0 20px;color:#cbd5e1;font-size:14px;line-height:1.6;">
  Hệ thống nhận được yêu cầu đặt lại mật khẩu cho tài khoản <strong style="color:#f59e0b;">%s</strong> của bạn.
  Sử dụng mã OTP sau để xác nhận đặt lại mật khẩu:
</p>
%s
<p style="margin:20px 0 0;color:#94a3b8;font-size:13px;line-height:1.6;">
  Mã có hiệu lực trong <strong>%d phút</strong>. Nếu bạn không thực hiện yêu cầu này, vui lòng bỏ qua email và kiểm tra lại bảo mật tài khoản.
</p>`, safeName, html.EscapeString(t.BrandName), renderOtpBox(safeOtp), expiryMinutes)
	return t.wrapLayout("Đặt lại mật khẩu tài khoản", body)
}

// RenderBookingCreated renders a branded HTML confirmation when a pending booking is created.
func (t *TemplateRenderer) RenderBookingCreated(fullName, bookingCode, expiresAt, finalAmount string) string {
	safeSupport := html.EscapeString(t.SupportEmail)
	formattedExpiry := formatDisplayTimestamp(expiresAt)
	formattedAmount := formatVNDAmount(finalAmount)
	body := fmt.Sprintf(`<p style="margin:0 0 16px;color:#e5e7eb;font-size:15px;line-height:1.6;">
  Xin chào <strong style="color:#ffffff;">%s</strong>,
</p>
<p style="margin:0 0 20px;color:#cbd5e1;font-size:14px;line-height:1.6;">
  Đơn đặt vé của bạn tại <strong style="color:#f59e0b;">%s</strong> đã được khởi tạo và ghế đang được tạm giữ cho bạn.
  Vui lòng hoàn tất thanh toán trước thời hạn bên dưới để tránh bị hủy giữ chỗ:
</p>
<table width="100%%" cellpadding="0" cellspacing="0" style="background:#0f1115;border:1px solid #2a2f3a;border-radius:10px;padding:16px;margin:16px 0;">
  %s
  %s
  %s
</table>
<div style="background:#261a10;border:1px solid #78350f;border-radius:10px;padding:14px 16px;margin:18px 0;color:#fde68a;font-size:13px;line-height:1.5;">
  ⏳ <strong>Lưu ý:</strong> Sau thời hạn giữ ghế, hệ thống sẽ tự động giải phóng ghế để khách hàng khác có thể đặt.
</div>
<p style="margin:16px 0 0;color:#94a3b8;font-size:13px;line-height:1.6;">
  Nếu bạn cần hỗ trợ hoặc gặp sự cố khi thanh toán, vui lòng liên hệ <a href="mailto:%s" style="color:#f59e0b;">%s</a>.
</p>`,
		escapeOrDefault(fullName, "Quý khách"),
		html.EscapeString(t.BrandName),
		renderRow("Mã đặt vé", bookingCode, "#f59e0b"),
		renderRow("Hạn thanh toán", formattedExpiry, "#f87171"),
		renderRow("Tổng thanh toán", formattedAmount, "#10b981"),
		safeSupport,
		safeSupport,
	)
	return t.wrapLayout("Đơn đặt vé đã được tạo", body)
}

// RenderBookingSuccess mirrors EmailTemplateService.renderBookingSuccess.
func (t *TemplateRenderer) RenderBookingSuccess(
	fullName, bookingCode, movieTitle, cinemaName, roomName, showtime, seatCodes, totalAmount string,
) string {
	body := fmt.Sprintf(`<p style="margin:0 0 16px;color:#e5e7eb;font-size:15px;line-height:1.6;">
  Xin chào <strong style="color:#ffffff;">%s</strong>,
</p>
<p style="margin:0 0 20px;color:#cbd5e1;font-size:14px;line-height:1.6;">
  Đơn đặt vé của bạn tại <strong style="color:#f59e0b;">%s</strong> đã được thanh toán thành công và phát hành vé điện tử.
</p>
<table width="100%%" cellpadding="0" cellspacing="0" style="background:#0f1115;border:1px solid #2a2f3a;border-radius:10px;padding:16px;margin:16px 0;">
  %s
  %s
  %s
  %s
  %s
  %s
  %s
</table>
<p style="margin:16px 0 0;color:#94a3b8;font-size:13px;line-height:1.6;">
  Vui lòng xuất trình mã QR vé điện tử trong mục <em>Vé của tôi</em> tại quầy soát vé trước giờ chiếu 15 phút.
</p>`,
		escapeOrDefault(fullName, "Quý khách"),
		html.EscapeString(t.BrandName),
		renderRow("Mã đặt vé", bookingCode, "#f59e0b"),
		renderRow("Phim", movieTitle, "#ffffff"),
		renderRow("Rạp", cinemaName, "#e5e7eb"),
		renderRow("Phòng chiếu", roomName, "#e5e7eb"),
		renderRow("Suất chiếu", showtime, "#e5e7eb"),
		renderRow("Ghế", seatCodes, "#f59e0b"),
		renderRow("Tổng thanh toán", totalAmount, "#10b981"),
	)
	return t.wrapLayout("Xác nhận đặt vé thành công", body)
}

// RenderRefundConfirmation mirrors EmailTemplateService.renderRefundConfirmation.
func (t *TemplateRenderer) RenderRefundConfirmation(fullName, bookingCode, amount, reason string) string {
	safeSupport := html.EscapeString(t.SupportEmail)
	resolvedReason := reason
	if strings.TrimSpace(resolvedReason) == "" {
		resolvedReason = "Hoàn tiền theo yêu cầu"
	}
	body := fmt.Sprintf(`<p style="margin:0 0 16px;color:#e5e7eb;font-size:15px;line-height:1.6;">
  Xin chào <strong style="color:#ffffff;">%s</strong>,
</p>
<p style="margin:0 0 20px;color:#cbd5e1;font-size:14px;line-height:1.6;">
  Yêu cầu hoàn vé của bạn đã được quản trị viên phê duyệt và xử lý hoàn tiền thành công.
</p>
<table width="100%%" cellpadding="0" cellspacing="0" style="background:#0f1115;border:1px solid #2a2f3a;border-radius:10px;padding:16px;margin:16px 0;">
  %s
  %s
  %s
</table>
<p style="margin:16px 0 0;color:#94a3b8;font-size:13px;line-height:1.6;">
  Ghế và vé của đơn đặt chỗ này đã được hủy hiệu lực. Nếu có thắc mắc, liên hệ <a href="mailto:%s" style="color:#f59e0b;">%s</a>.
</p>`,
		escapeOrDefault(fullName, "Quý khách"),
		renderRow("Mã đơn vé", bookingCode, "#f59e0b"),
		renderRow("Số tiền hoàn", amount, "#10b981"),
		renderRow("Ghi chú / Lý do", resolvedReason, "#e5e7eb"),
		safeSupport,
		safeSupport,
	)
	return t.wrapLayout("Xác nhận hoàn tiền đơn vé", body)
}

// RenderRefundRejection renders a rejection notice for denied refund requests so rejected
// customers never receive confirmation copy claiming their refund was approved.
func (t *TemplateRenderer) RenderRefundRejection(fullName, bookingCode, amount, reason string) string {
	safeSupport := html.EscapeString(t.SupportEmail)
	resolvedReason := reason
	if strings.TrimSpace(resolvedReason) == "" {
		resolvedReason = "Yêu cầu hoàn tiền không đáp ứng điều kiện chính sách rạp."
	}
	body := fmt.Sprintf(`<p style="margin:0 0 16px;color:#e5e7eb;font-size:15px;line-height:1.6;">
  Xin chào <strong style="color:#ffffff;">%s</strong>,
</p>
<p style="margin:0 0 20px;color:#cbd5e1;font-size:14px;line-height:1.6;">
  Rất tiếc, yêu cầu hoàn tiền cho đơn vé của bạn chưa được quản trị viên phê duyệt.
</p>
<table width="100%%" cellpadding="0" cellspacing="0" style="background:#0f1115;border:1px solid #2a2f3a;border-radius:10px;padding:16px;margin:16px 0;">
  %s
  %s
  %s
</table>
<p style="margin:16px 0 0;color:#94a3b8;font-size:13px;line-height:1.6;">
  Đơn đặt vé và vé điện tử của bạn vẫn giữ nguyên hiệu lực. Nếu có thắc mắc, liên hệ <a href="mailto:%s" style="color:#f59e0b;">%s</a>.
</p>`,
		escapeOrDefault(fullName, "Quý khách"),
		renderRow("Mã đơn vé", bookingCode, "#f59e0b"),
		renderRow("Số tiền yêu cầu", amount, "#e5e7eb"),
		renderRow("Lý do từ chối", resolvedReason, "#f87171"),
		safeSupport,
		safeSupport,
	)
	return t.wrapLayout("Thông báo từ chối hoàn tiền đơn vé", body)
}

func renderOtpBox(safeOtp string) string {
	return fmt.Sprintf(`<div style="background:#0f1115;border:1px dashed #e50914;border-radius:12px;padding:20px;text-align:center;margin:16px 0;">
  <div style="color:#94a3b8;font-size:11px;text-transform:uppercase;letter-spacing:2px;margin-bottom:8px;">Mã xác thực OTP</div>
  <div style="color:#f59e0b;font-family:Consolas,'Courier New',monospace;font-size:34px;font-weight:800;letter-spacing:10px;">%s</div>
</div>`, safeOtp)
}

func renderRow(label, value, valueColor string) string {
	return fmt.Sprintf(`<tr>
  <td style="padding:8px 12px;color:#94a3b8;font-size:13px;border-bottom:1px solid #1f2430;width:36%%;">%s</td>
  <td style="padding:8px 12px;color:%s;font-size:14px;font-weight:600;border-bottom:1px solid #1f2430;text-align:right;">%s</td>
</tr>`, html.EscapeString(label), valueColor, escapeOrDefault(value, "-"))
}

func (t *TemplateRenderer) wrapLayout(title, contentHtml string) string {
	safeBrand := html.EscapeString(t.BrandName)
	safeTitle := html.EscapeString(title)
	safeSupport := html.EscapeString(t.SupportEmail)
	return fmt.Sprintf(`<!DOCTYPE html>
<html lang="vi">
<head>
  <meta charset="UTF-8" />
  <meta name="viewport" content="width=device-width, initial-scale=1.0" />
  <title>%s - %s</title>
</head>
<body style="margin:0;padding:24px 12px;background-color:#090b0f;font-family:-apple-system,BlinkMacSystemFont,'Segoe UI',Roboto,Arial,sans-serif;">
  <table width="100%%" cellpadding="0" cellspacing="0" style="max-width:600px;margin:0 auto;background:#1a1d23;border:1px solid #2a2f3a;border-radius:14px;overflow:hidden;">
    <tr>
      <td style="background:#0f1115;border-bottom:3px solid #e50914;padding:22px 28px;">
        <div style="color:#e50914;font-size:12px;font-weight:700;letter-spacing:2px;text-transform:uppercase;">%s</div>
        <h1 style="margin:6px 0 0;color:#ffffff;font-size:20px;font-weight:700;">%s</h1>
      </td>
    </tr>
    <tr>
      <td style="padding:28px;">
        %s
      </td>
    </tr>
    <tr>
      <td style="background:#0f1115;border-top:1px solid #2a2f3a;padding:18px 28px;text-align:center;color:#64748b;font-size:12px;">
        <div>© %s — Hệ thống đặt vé xem phim trực tuyến</div>
        <div style="margin-top:4px;">Hỗ trợ khách hàng: <a href="mailto:%s" style="color:#94a3b8;text-decoration:none;">%s</a></div>
      </td>
    </tr>
  </table>
</body>
</html>`, safeTitle, safeBrand, safeBrand, safeTitle, contentHtml, safeBrand, safeSupport, safeSupport)
}

func escapeOrDefault(value, fallback string) string {
	if strings.TrimSpace(value) == "" {
		return html.EscapeString(fallback)
	}
	return html.EscapeString(value)
}

func formatDisplayTimestamp(raw string) string {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return ""
	}
	return strings.Replace(trimmed, "T", " ", 1)
}

func formatVNDAmount(raw string) string {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return ""
	}
	// If already formatted with currency symbol/suffix, keep as-is.
	lower := strings.ToLower(trimmed)
	if strings.Contains(trimmed, "đ") || strings.Contains(lower, "vnd") {
		return trimmed
	}
	// Format plain integer strings like "150000" -> "150.000đ".
	negative := false
	digits := trimmed
	if strings.HasPrefix(digits, "-") {
		negative = true
		digits = digits[1:]
	}
	if digits == "" {
		return trimmed
	}
	for i := range len(digits) {
		if digits[i] < '0' || digits[i] > '9' {
			return trimmed + "đ"
		}
	}
	var out strings.Builder
	if negative {
		out.WriteByte('-')
	}
	n := len(digits)
	for i := range n {
		if i > 0 && (n-i)%3 == 0 {
			out.WriteByte('.')
		}
		out.WriteByte(digits[i])
	}
	out.WriteString("đ")
	return out.String()
}
