package mail

import (
	"bytes"
	"context"
	"errors"
	"io"
	"log/slog"
	"strings"
	"sync"
	"testing"
	"time"

	"cinema-hub-backend-go/internal/config"
)

type fakeSender struct {
	mu       sync.Mutex
	messages []Message
	gate     chan struct{}
	err      error
}

func (f *fakeSender) Send(_ context.Context, msg Message) error {
	if f.gate != nil {
		<-f.gate
	}
	if f.err != nil {
		return f.err
	}
	f.mu.Lock()
	f.messages = append(f.messages, msg)
	f.mu.Unlock()
	return nil
}

func TestServiceUnconfiguredIsNoOpSafe(t *testing.T) {
	silent := slog.New(slog.NewTextHandler(io.Discard, nil))
	fs := &fakeSender{}
	svc := NewService(&config.Config{}, silent, WithSMTPSender(fs))
	defer func() { _ = svc.Close(context.Background()) }()

	if svc.IsConfigured() {
		t.Fatal("expected IsConfigured() == false when mail credentials blank")
	}
	if err := svc.SendEmail("a@b.com", "sub", "body"); err != nil {
		t.Fatalf("SendEmail unconfigured error: %v", err)
	}
	if err := svc.SendHTMLEmail("a@b.com", "sub", "<b>b</b>", ""); err != nil {
		t.Fatalf("SendHTMLEmail unconfigured error: %v", err)
	}
	if st := svc.Stats(); st.Skipped != 2 || st.Sent != 0 {
		t.Fatalf("unexpected stats: %+v", st)
	}
	if len(fs.messages) != 0 {
		t.Fatal("fake sender must not be called when unconfigured")
	}
}

func TestServiceDrainQueueFullAndFromFallback(t *testing.T) {
	silent := slog.New(slog.NewTextHandler(io.Discard, nil))
	gate := make(chan struct{})
	fs := &fakeSender{gate: gate}

	svc := NewService(&config.Config{
		MailUserName:    "smtp@cinemahub.vn",
		MailAppPassword: "app-password",
		MailFromName:    "Cinema Hub",
	}, silent, WithSMTPSender(fs), WithQueueSize(1), WithWorkerCount(1))

	if err := svc.SendBookingCreatedEmail(BookingEmailInfo{
		ToEmail:     "guest@example.com",
		FullName:    "Nguyen Van A",
		BookingCode: "BK-001",
		ExpiresAt:   "2026-12-26 20:00",
		FinalAmount: "150000",
	}); err != nil {
		t.Fatalf("SendBookingCreatedEmail #1: %v", err)
	}

	// Wait briefly until worker picks up #1, then fill queue slot with #2 and overflow #3.
	time.Sleep(20 * time.Millisecond)
	if err := svc.SendEmail("g2@example.com", "s2", "b2"); err != nil {
		t.Fatalf("SendEmail #2: %v", err)
	}
	if err := svc.SendEmail("g3@example.com", "s3", "b3"); !errors.Is(err, ErrQueueFull) {
		t.Fatalf("expected ErrQueueFull, got %v", err)
	}

	close(gate)
	if err := svc.Close(context.Background()); err != nil {
		t.Fatalf("Close drain error: %v", err)
	}

	// Sending after Close returns ErrServiceClosed cleanly (no panic).
	if err := svc.SendEmail("g4@example.com", "s4", "b4"); !errors.Is(err, ErrServiceClosed) {
		t.Fatalf("expected ErrServiceClosed, got %v", err)
	}

	st := svc.Stats()
	if st.Sent != 2 || st.Dropped != 2 {
		t.Fatalf("unexpected stats after drain: %+v", st)
	}
	if fs.messages[0].From != "smtp@cinemahub.vn" || fs.messages[0].FromName != "Cinema Hub" || !strings.Contains(fs.messages[0].Subject, "BK-001") {
		t.Fatalf("unexpected booking email message: %+v", fs.messages[0])
	}
	if !strings.Contains(fs.messages[0].Subject, "Đơn đặt vé đã được tạo") ||
		!strings.Contains(fs.messages[0].HTMLBody, "150.000đ") ||
		!strings.Contains(fs.messages[0].HTMLBody, "Đơn đặt vé đã được tạo") ||
		!strings.Contains(fs.messages[0].PlainBody, "Xin chào Nguyen Van A") {
		t.Fatalf("expected branded Vietnamese HTML booking-created email, got: %+v", fs.messages[0])
	}
	if fs.messages[1].FromName != "Cinema Hub" {
		t.Fatalf("expected SendEmail to include FromName 'Cinema Hub', got %q", fs.messages[1].FromName)
	}
}

func TestMaskEmailAndNoRawEmailInLogs(t *testing.T) {
	if got := maskEmail("alice@example.com"); got != "a***@example.com" {
		t.Fatalf("maskEmail(alice@example.com) = %q", got)
	}
	if got := maskEmail(""); got != "" {
		t.Fatalf("maskEmail('') = %q", got)
	}
	if got := maskEmail("invalid-address"); got != "***" {
		t.Fatalf("maskEmail(invalid) = %q", got)
	}

	var buf bytes.Buffer
	log := slog.New(slog.NewTextHandler(&buf, &slog.HandlerOptions{Level: slog.LevelDebug}))
	svc := NewService(&config.Config{}, log)
	defer func() { _ = svc.Close(context.Background()) }()
	if err := svc.SendEmail("secret.user@cinema.vn", "hello", "body"); err != nil {
		t.Fatalf("SendEmail skipped error: %v", err)
	}
	if err := svc.SendHTMLEmail("other.user@cinema.vn", "hello", "<p>hi</p>", "hi"); err != nil {
		t.Fatalf("SendHTMLEmail skipped error: %v", err)
	}
	out := buf.String()
	if strings.Contains(out, "secret.user@cinema.vn") || strings.Contains(out, "other.user@cinema.vn") {
		t.Fatalf("raw recipient email leaked into logs: %s", out)
	}
	if !strings.Contains(out, "s***@cinema.vn") || !strings.Contains(out, "o***@cinema.vn") {
		t.Fatalf("expected masked emails in logs, got: %s", out)
	}
}
