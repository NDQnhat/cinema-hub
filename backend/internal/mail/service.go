package mail

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"cinema-hub-backend-go/internal/config"
)

const (
	DefaultQueueSize   = 64
	DefaultWorkerCount = 2
	DefaultSendTimeout = 15 * time.Second
)

var (
	// ErrQueueFull is returned when the async mail queue is saturated.
	ErrQueueFull = errors.New("mail queue is full")
	// ErrServiceClosed is returned when attempting to enqueue after Close has started.
	ErrServiceClosed = errors.New("mail service is closed")
)

// Stats holds outbound email metrics (safe to expose via actuator metrics).
type Stats struct {
	Sent       uint64 `json:"sent"`
	Failed     uint64 `json:"failed"`
	Skipped    uint64 `json:"skipped"`
	Dropped    uint64 `json:"dropped"`
	QueueDepth int    `json:"queue_depth"`
}

// BookingEmailInfo holds the fields needed by SendBookingCreatedEmail (EmailService.java:77-88).
type BookingEmailInfo struct {
	ToEmail     string
	FullName    string
	BookingCode string
	ExpiresAt   string
	FinalAmount string
}

// Service provides bounded async email delivery matching EmailService.java.
// When MAIL_USER_NAME or MAIL_APP_PASSWORD is blank, sends safely no-op with WARN log.
type Service struct {
	sender      SMTPSender
	userName    string
	appPassword string
	fromAddress string
	fromName    string
	templates   *TemplateRenderer
	sendTimeout time.Duration
	log         *slog.Logger

	queue  chan Message
	mu     sync.RWMutex
	closed bool
	wg     sync.WaitGroup

	sent    atomic.Uint64
	failed  atomic.Uint64
	skipped atomic.Uint64
	dropped atomic.Uint64
}

// ServiceOption configures optional Service parameters.
type ServiceOption func(*serviceOpts)

type serviceOpts struct {
	queueSize   int
	workerCount int
	sendTimeout time.Duration
	sender      SMTPSender
}

func WithQueueSize(size int) ServiceOption {
	return func(o *serviceOpts) {
		if size > 0 {
			o.queueSize = size
		}
	}
}

func WithWorkerCount(count int) ServiceOption {
	return func(o *serviceOpts) {
		if count > 0 {
			o.workerCount = count
		}
	}
}

func WithSendTimeout(d time.Duration) ServiceOption {
	return func(o *serviceOpts) {
		if d > 0 {
			o.sendTimeout = d
		}
	}
}

func WithSMTPSender(sender SMTPSender) ServiceOption {
	return func(o *serviceOpts) {
		o.sender = sender
	}
}

// NewService starts a bounded async mail worker pool using cfg.
func NewService(cfg *config.Config, log *slog.Logger, opts ...ServiceOption) *Service {
	if log == nil {
		log = slog.Default()
	}
	so := serviceOpts{
		queueSize:   DefaultQueueSize,
		workerCount: DefaultWorkerCount,
		sendTimeout: DefaultSendTimeout,
	}
	for _, opt := range opts {
		if opt != nil {
			opt(&so)
		}
	}
	if so.sender == nil {
		so.sender = &StartTLSSender{
			Host:     cfg.MailHost,
			Port:     cfg.MailPort,
			UserName: cfg.MailUserName,
			Password: cfg.MailAppPassword,
		}
	}

	fromName := strings.TrimSpace(cfg.MailFromName)
	if fromName == "" {
		fromName = "Cinema Hub"
	}

	svc := &Service{
		sender:      so.sender,
		userName:    strings.TrimSpace(cfg.MailUserName),
		appPassword: strings.TrimSpace(cfg.MailAppPassword),
		fromAddress: strings.TrimSpace(cfg.MailFromAddress),
		fromName:    fromName,
		templates:   NewTemplateRenderer(fromName, cfg.MailSupportEmail),
		sendTimeout: so.sendTimeout,
		log:         log,
		queue:       make(chan Message, so.queueSize),
	}

	for range so.workerCount {
		svc.wg.Add(1)
		go svc.worker()
	}
	return svc
}

// IsConfigured reports whether both SMTP username and app password are set.
func (s *Service) IsConfigured() bool {
	return s != nil && s.userName != "" && s.appPassword != ""
}

// SendEmail enqueues a plain-text email matching EmailService.sendEmail.
func (s *Service) SendEmail(toEmail, subject, body string) error {
	if !s.IsConfigured() {
		s.skipped.Add(1)
		s.log.Warn("Skip sending email because MAIL_USER_NAME or MAIL_APP_PASSWORD is not configured", "to", maskEmail(toEmail))
		return nil
	}
	return s.enqueue(Message{
		From:      s.resolveFromAddress(),
		FromName:  s.fromName,
		To:        toEmail,
		Subject:   subject,
		PlainBody: body,
	})
}

// SendHTMLEmail enqueues a branded multipart HTML email matching EmailService.sendHtmlEmail.
func (s *Service) SendHTMLEmail(toEmail, subject, htmlBody, plainTextFallback string) error {
	if !s.IsConfigured() {
		s.skipped.Add(1)
		s.log.Warn("Skip sending HTML email because MAIL_USER_NAME or MAIL_APP_PASSWORD is not configured", "to", maskEmail(toEmail))
		return nil
	}
	plain := plainTextFallback
	if strings.TrimSpace(plain) == "" {
		plain = subject
	}
	return s.enqueue(Message{
		From:      s.resolveFromAddress(),
		FromName:  s.fromName,
		To:        toEmail,
		Subject:   subject,
		PlainBody: plain,
		HTMLBody:  htmlBody,
	})
}

// SendBookingCreatedEmail sends a branded Vietnamese HTML email when a pending booking is created.
func (s *Service) SendBookingCreatedEmail(info BookingEmailInfo) error {
	if strings.TrimSpace(info.ToEmail) == "" {
		return nil
	}
	recipientName := strings.TrimSpace(info.FullName)
	if recipientName == "" {
		recipientName = "Quý khách"
	}
	formattedExpiry := formatDisplayTimestamp(info.ExpiresAt)
	formattedAmount := formatVNDAmount(info.FinalAmount)
	subject := fmt.Sprintf("[%s] Đơn đặt vé đã được tạo - %s", s.fromName, info.BookingCode)
	plainBody := fmt.Sprintf(
		"Xin chào %s,\n\nĐơn đặt vé %s của bạn tại %s đã được khởi tạo và ghế đang được tạm giữ.\nVui lòng hoàn tất thanh toán trước %s.\nTổng thanh toán: %s.\n\nCảm ơn bạn đã sử dụng %s.",
		recipientName,
		info.BookingCode,
		s.fromName,
		formattedExpiry,
		formattedAmount,
		s.fromName,
	)
	htmlBody := s.templates.RenderBookingCreated(recipientName, info.BookingCode, info.ExpiresAt, info.FinalAmount)
	return s.SendHTMLEmail(info.ToEmail, subject, htmlBody, plainBody)
}

// Stats returns current counters and queue depth.
func (s *Service) Stats() Stats {
	if s == nil {
		return Stats{}
	}
	s.mu.RLock()
	depth := len(s.queue)
	s.mu.RUnlock()
	return Stats{
		Sent:       s.sent.Load(),
		Failed:     s.failed.Load(),
		Skipped:    s.skipped.Load(),
		Dropped:    s.dropped.Load(),
		QueueDepth: depth,
	}
}

// Close stops accepting new emails and drains queued messages until ctx expires.
func (s *Service) Close(ctx context.Context) error {
	if s == nil {
		return nil
	}
	s.mu.Lock()
	if s.closed {
		s.mu.Unlock()
		return nil
	}
	s.closed = true
	close(s.queue)
	s.mu.Unlock()

	done := make(chan struct{})
	go func() {
		s.wg.Wait()
		close(done)
	}()

	select {
	case <-done:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

// CanAccept reports whether the outbound mail queue is open and currently has spare capacity.
func (s *Service) CanAccept() bool {
	if s == nil {
		return false
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	return !s.closed && len(s.queue) < cap(s.queue)
}

func (s *Service) enqueue(msg Message) error {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if s.closed {
		s.dropped.Add(1)
		return ErrServiceClosed
	}
	select {
	case s.queue <- msg:
		return nil
	default:
		s.dropped.Add(1)
		s.log.Error("Mail queue is full; dropping outbound email", "to", maskEmail(msg.To), "subject", msg.Subject)
		return ErrQueueFull
	}
}

func (s *Service) worker() {
	defer s.wg.Done()
	for msg := range s.queue {
		func() {
			defer func() {
				if r := recover(); r != nil {
					s.failed.Add(1)
					s.log.Error("Mail worker recovered from panic", "to", maskEmail(msg.To), "subject", msg.Subject, "panic", fmt.Sprint(r))
				}
			}()
			ctx, cancel := context.WithTimeout(context.Background(), s.sendTimeout)
			err := s.sender.Send(ctx, msg)
			cancel()
			if err != nil {
				s.failed.Add(1)
				s.log.Error("Failed to send email", "to", maskEmail(msg.To), "subject", msg.Subject, "error", err)
				return
			}
			s.sent.Add(1)
			s.log.Info("Email sent", "to", maskEmail(msg.To), "subject", msg.Subject)
		}()
	}
}

func (s *Service) resolveFromAddress() string {
	if s.fromAddress != "" {
		return s.fromAddress
	}
	return s.userName
}

func maskEmail(raw string) string {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return ""
	}
	at := strings.IndexByte(trimmed, '@')
	if at <= 0 || at == len(trimmed)-1 {
		return "***"
	}
	return trimmed[:1] + "***" + trimmed[at:]
}
