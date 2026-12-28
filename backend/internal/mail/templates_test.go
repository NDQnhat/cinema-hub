package mail

import (
	"strings"
	"testing"
)

func TestTemplatesEscapeXSSAndApplyVietnameseFallbacks(t *testing.T) {
	r := NewTemplateRenderer("", "")
	xss := `<script>alert("xss")</script>`

	reg := r.RenderRegistrationOtp(xss, "123456", 5)
	if strings.Contains(reg, "<script>") || !strings.Contains(reg, "&lt;script&gt;") || !strings.Contains(reg, "123456") || !strings.Contains(reg, "Xác thực tài khoản Email") {
		t.Fatalf("registration OTP template failed escaping or content check")
	}

	rst := r.RenderPasswordResetOtp("", "654321", 5)
	if !strings.Contains(rst, "Quý khách") || !strings.Contains(rst, "654321") || !strings.Contains(rst, "Đặt lại mật khẩu tài khoản") {
		t.Fatalf("password reset template missing fallback/content")
	}

	bk := r.RenderBookingSuccess("An", "BK1", xss, "", "Room 1", "19:00", "A1, A2", "180.000đ")
	if strings.Contains(bk, "<script>") || !strings.Contains(bk, "Xác nhận đặt vé thành công") || !strings.Contains(bk, ">-<") {
		t.Fatalf("booking success template failed escaping or blank-row fallback")
	}

	rf := r.RenderRefundConfirmation("", "BK2", "90.000đ", "")
	if !strings.Contains(rf, "Quý khách") || !strings.Contains(rf, "Hoàn tiền theo yêu cầu") || !strings.Contains(rf, "support@cinemahub.vn") {
		t.Fatalf("refund confirmation template missing expected fallback")
	}

	rej := r.RenderRefundRejection(xss, "BK3", "120,000đ", "")
	if strings.Contains(rej, "<script>") || !strings.Contains(rej, "&lt;script&gt;") {
		t.Fatalf("refund rejection template failed XSS escaping")
	}
	if !strings.Contains(rej, "Thông báo từ chối hoàn tiền đơn vé") ||
		!strings.Contains(rej, "chưa được quản trị viên phê duyệt") ||
		!strings.Contains(rej, "không đáp ứng điều kiện chính sách rạp") ||
		!strings.Contains(rej, "giữ nguyên hiệu lực") {
		t.Fatalf("refund rejection template missing expected rejection copy")
	}
	if strings.Contains(rej, "phê duyệt và xử lý hoàn tiền thành công") {
		t.Fatalf("refund rejection template must never claim refund was approved")
	}
}
