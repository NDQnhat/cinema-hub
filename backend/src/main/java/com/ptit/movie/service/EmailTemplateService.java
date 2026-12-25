package com.ptit.movie.service;

import org.springframework.beans.factory.annotation.Value;
import org.springframework.stereotype.Service;
import org.springframework.util.StringUtils;
import org.springframework.web.util.HtmlUtils;

@Service
public class EmailTemplateService {

    @Value("${app.mail.from-name:Cinema Hub}")
    private String brandName;

    @Value("${app.mail.support-email:support@cinemahub.vn}")
    private String supportEmail;

    public String renderRegistrationOtp(String fullName, String otp, int expiryMinutes) {
        String safeName = escape(StringUtils.hasText(fullName) ? fullName : "Quý khách");
        String safeOtp = escape(otp);
        String body = """
                <p style="margin:0 0 16px;color:#e5e7eb;font-size:15px;line-height:1.6;">
                  Xin chào <strong style="color:#ffffff;">%s</strong>,
                </p>
                <p style="margin:0 0 20px;color:#cbd5e1;font-size:14px;line-height:1.6;">
                  Cảm ơn bạn đã đăng ký tài khoản thành viên tại <strong style="color:#f59e0b;">%s</strong>.
                  Vui lòng nhập mã xác thực OTP dưới đây để hoàn tất kích hoạt tài khoản email của bạn:
                </p>
                %s
                <p style="margin:20px 0 0;color:#94a3b8;font-size:13px;line-height:1.6;">
                  Mã có hiệu lực trong <strong>%d phút</strong>. Vì lý do bảo mật, tuyệt đối không chia sẻ mã này cho bất kỳ ai (kể cả nhân viên rạp).
                </p>
                """.formatted(safeName, escape(brandName), renderOtpBox(safeOtp), expiryMinutes);
        return wrapLayout("Xác thực tài khoản Email", body);
    }

    public String renderPasswordResetOtp(String fullName, String otp, int expiryMinutes) {
        String safeName = escape(StringUtils.hasText(fullName) ? fullName : "Quý khách");
        String safeOtp = escape(otp);
        String body = """
                <p style="margin:0 0 16px;color:#e5e7eb;font-size:15px;line-height:1.6;">
                  Xin chào <strong style="color:#ffffff;">%s</strong>,
                </p>
                <p style="margin:0 0 20px;color:#cbd5e1;font-size:14px;line-height:1.6;">
                  Hệ thống nhận được yêu cầu đặt lại mật khẩu cho tài khoản <strong style="color:#f59e0b;">%s</strong> của bạn.
                  Sử dụng mã OTP sau để xác nhận đặt lại mật khẩu:
                </p>
                %s
                <p style="margin:20px 0 0;color:#94a3b8;font-size:13px;line-height:1.6;">
                  Mã có hiệu lực trong <strong>%d phút</strong>. Nếu bạn không thực hiện yêu cầu này, vui lòng bỏ qua email và kiểm tra lại bảo mật tài khoản.
                </p>
                """.formatted(safeName, escape(brandName), renderOtpBox(safeOtp), expiryMinutes);
        return wrapLayout("Đặt lại mật khẩu tài khoản", body);
    }

    public String renderBookingSuccess(
            String fullName,
            String bookingCode,
            String movieTitle,
            String cinemaName,
            String roomName,
            String showtime,
            String seatCodes,
            String totalAmount) {
        String body = """
                <p style="margin:0 0 16px;color:#e5e7eb;font-size:15px;line-height:1.6;">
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
                </p>
                """.formatted(
                escape(StringUtils.hasText(fullName) ? fullName : "Quý khách"),
                escape(brandName),
                renderRow("Mã đặt vé", bookingCode, "#f59e0b"),
                renderRow("Phim", movieTitle, "#ffffff"),
                renderRow("Rạp", cinemaName, "#e5e7eb"),
                renderRow("Phòng chiếu", roomName, "#e5e7eb"),
                renderRow("Suất chiếu", showtime, "#e5e7eb"),
                renderRow("Ghế", seatCodes, "#f59e0b"),
                renderRow("Tổng thanh toán", totalAmount, "#10b981")
        );
        return wrapLayout("Xác nhận đặt vé thành công", body);
    }

    public String renderRefundConfirmation(
            String fullName,
            String bookingCode,
            String amount,
            String reason) {
        String body = """
                <p style="margin:0 0 16px;color:#e5e7eb;font-size:15px;line-height:1.6;">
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
                </p>
                """.formatted(
                escape(StringUtils.hasText(fullName) ? fullName : "Quý khách"),
                renderRow("Mã đơn vé", bookingCode, "#f59e0b"),
                renderRow("Số tiền hoàn", amount, "#10b981"),
                renderRow("Ghi chú / Lý do", StringUtils.hasText(reason) ? reason : "Hoàn tiền theo yêu cầu", "#e5e7eb"),
                escape(supportEmail),
                escape(supportEmail)
        );
        return wrapLayout("Xác nhận hoàn tiền đơn vé", body);
    }

    private String renderOtpBox(String safeOtp) {
        return """
                <div style="background:#0f1115;border:1px dashed #e50914;border-radius:12px;padding:20px;text-align:center;margin:16px 0;">
                  <div style="color:#94a3b8;font-size:11px;text-transform:uppercase;letter-spacing:2px;margin-bottom:8px;">Mã xác thực OTP</div>
                  <div style="color:#f59e0b;font-family:Consolas,'Courier New',monospace;font-size:34px;font-weight:800;letter-spacing:10px;">%s</div>
                </div>
                """.formatted(safeOtp);
    }

    private String renderRow(String label, String value, String valueColor) {
        return """
                <tr>
                  <td style="padding:8px 12px;color:#94a3b8;font-size:13px;border-bottom:1px solid #1f2430;width:36%%;">%s</td>
                  <td style="padding:8px 12px;color:%s;font-size:14px;font-weight:600;border-bottom:1px solid #1f2430;text-align:right;">%s</td>
                </tr>
                """.formatted(escape(label), valueColor, escape(StringUtils.hasText(value) ? value : "-"));
    }

    private String wrapLayout(String title, String contentHtml) {
        String safeBrand = escape(brandName);
        String safeTitle = escape(title);
        String safeSupport = escape(supportEmail);
        return """
                <!DOCTYPE html>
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
                </html>
                """.formatted(safeTitle, safeBrand, safeBrand, safeTitle, contentHtml, safeBrand, safeSupport, safeSupport);
    }

    private String escape(String value) {
        return HtmlUtils.htmlEscape(value == null ? "" : value);
    }
}
