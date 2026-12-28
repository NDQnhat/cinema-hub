package mail

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/tls"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"mime"
	"net"
	netmail "net/mail"
	"net/smtp"
	"strconv"
	"strings"
	"time"
)

// Message represents an outbound plain-text or multipart HTML email.
type Message struct {
	From      string
	FromName  string
	To        string
	Subject   string
	PlainBody string
	HTMLBody  string
}

// SMTPSender transmits a prepared Message over SMTP.
type SMTPSender interface {
	Send(ctx context.Context, msg Message) error
}

// StartTLSSender sends mail over SMTP requiring STARTTLS before AUTH (fail-closed).
type StartTLSSender struct {
	Host      string
	Port      int
	UserName  string
	Password  string
	TLSConfig *tls.Config // Optional override for testing; defaults to TLS 1.2+ with ServerName=Host.
}

// Send connects to Host:Port, upgrades via mandatory STARTTLS, authenticates using
// PLAIN auth, and transmits a CRLF-sanitized UTF-8 email.
func (s *StartTLSSender) Send(ctx context.Context, msg Message) error {
	fromAddr, err := sanitizeEmailAddress(msg.From)
	if err != nil {
		return fmt.Errorf("invalid from address: %w", err)
	}
	toAddr, err := sanitizeEmailAddress(msg.To)
	if err != nil {
		return fmt.Errorf("invalid to address: %w", err)
	}

	raw, err := BuildMIMEMessage(Message{
		From:      fromAddr,
		FromName:  msg.FromName,
		To:        toAddr,
		Subject:   msg.Subject,
		PlainBody: msg.PlainBody,
		HTMLBody:  msg.HTMLBody,
	})
	if err != nil {
		return err
	}

	addr := net.JoinHostPort(s.Host, strconv.Itoa(s.Port))
	dialer := net.Dialer{}
	conn, err := dialer.DialContext(ctx, "tcp", addr)
	if err != nil {
		return fmt.Errorf("dial smtp %s: %w", addr, err)
	}

	if deadline, ok := ctx.Deadline(); ok {
		_ = conn.SetDeadline(deadline)
	} else {
		_ = conn.SetDeadline(time.Now().Add(15 * time.Second))
	}

	client, err := smtp.NewClient(conn, s.Host)
	if err != nil {
		_ = conn.Close()
		return fmt.Errorf("create smtp client: %w", err)
	}
	defer func() {
		_ = client.Close()
	}()

	// Fail-closed: refuse to authenticate or send credentials over plaintext SMTP.
	ok, _ := client.Extension("STARTTLS")
	if !ok {
		return errors.New("smtp server does not advertise STARTTLS; refusing plaintext auth")
	}

	tlsCfg := &tls.Config{
		ServerName: s.Host,
		MinVersion: tls.VersionTLS12,
	}
	if s.TLSConfig != nil {
		tlsCfg = s.TLSConfig.Clone()
		if tlsCfg.ServerName == "" {
			tlsCfg.ServerName = s.Host
		}
		if tlsCfg.MinVersion == 0 {
			tlsCfg.MinVersion = tls.VersionTLS12
		}
	}

	if err := client.StartTLS(tlsCfg); err != nil {
		return fmt.Errorf("smtp STARTTLS handshake failed: %w", err)
	}

	if s.UserName != "" || s.Password != "" {
		auth := smtp.PlainAuth("", s.UserName, s.Password, s.Host)
		if err := client.Auth(auth); err != nil {
			return fmt.Errorf("smtp auth failed: %w", err)
		}
	}

	if err := client.Mail(fromAddr); err != nil {
		return fmt.Errorf("smtp MAIL FROM failed: %w", err)
	}
	if err := client.Rcpt(toAddr); err != nil {
		return fmt.Errorf("smtp RCPT TO failed: %w", err)
	}

	wc, err := client.Data()
	if err != nil {
		return fmt.Errorf("smtp DATA command failed: %w", err)
	}
	if _, err := wc.Write(raw); err != nil {
		_ = wc.Close()
		return fmt.Errorf("smtp write body failed: %w", err)
	}
	if err := wc.Close(); err != nil {
		return fmt.Errorf("smtp finalize body failed: %w", err)
	}

	_ = client.Quit()
	return nil
}

// BuildMIMEMessage formats a CRLF-sanitized plain-text or multipart/alternative UTF-8 email.
func BuildMIMEMessage(msg Message) ([]byte, error) {
	fromAddr, err := sanitizeEmailAddress(msg.From)
	if err != nil {
		return nil, fmt.Errorf("invalid from address: %w", err)
	}
	toAddr, err := sanitizeEmailAddress(msg.To)
	if err != nil {
		return nil, fmt.Errorf("invalid to address: %w", err)
	}

	fromName := sanitizeHeader(msg.FromName)
	subject := sanitizeHeader(msg.Subject)
	fromHeader := fromAddr
	if fromName != "" {
		fromHeader = mime.BEncoding.Encode("utf-8", fromName) + " <" + fromAddr + ">"
	}
	subjectHeader := mime.BEncoding.Encode("utf-8", subject)

	var buf bytes.Buffer
	fmt.Fprintf(&buf, "From: %s\r\n", fromHeader)
	fmt.Fprintf(&buf, "To: %s\r\n", toAddr)
	fmt.Fprintf(&buf, "Subject: %s\r\n", subjectHeader)
	fmt.Fprintf(&buf, "MIME-Version: 1.0\r\n")

	if strings.TrimSpace(msg.HTMLBody) == "" {
		fmt.Fprintf(&buf, "Content-Type: text/plain; charset=UTF-8\r\n")
		fmt.Fprintf(&buf, "Content-Transfer-Encoding: base64\r\n\r\n")
		buf.Write(wrapBase64(msg.PlainBody))
		return buf.Bytes(), nil
	}

	boundary, err := generateBoundary()
	if err != nil {
		return nil, err
	}
	plain := msg.PlainBody
	if strings.TrimSpace(plain) == "" {
		plain = subject
	}

	fmt.Fprintf(&buf, "Content-Type: multipart/alternative; boundary=\"%s\"\r\n\r\n", boundary)

	fmt.Fprintf(&buf, "--%s\r\n", boundary)
	fmt.Fprintf(&buf, "Content-Type: text/plain; charset=UTF-8\r\n")
	fmt.Fprintf(&buf, "Content-Transfer-Encoding: base64\r\n\r\n")
	buf.Write(wrapBase64(plain))
	buf.WriteString("\r\n")

	fmt.Fprintf(&buf, "--%s\r\n", boundary)
	fmt.Fprintf(&buf, "Content-Type: text/html; charset=UTF-8\r\n")
	fmt.Fprintf(&buf, "Content-Transfer-Encoding: base64\r\n\r\n")
	buf.Write(wrapBase64(msg.HTMLBody))
	buf.WriteString("\r\n")

	fmt.Fprintf(&buf, "--%s--\r\n", boundary)
	return buf.Bytes(), nil
}

func sanitizeHeader(s string) string {
	s = strings.ReplaceAll(s, "\r", "")
	s = strings.ReplaceAll(s, "\n", "")
	return strings.TrimSpace(s)
}

func sanitizeEmailAddress(raw string) (string, error) {
	if strings.ContainsAny(raw, "\r\n\x00") {
		return "", errors.New("email address contains control characters")
	}
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return "", errors.New("email address is empty")
	}
	parsed, err := netmail.ParseAddress(trimmed)
	if err != nil || parsed.Address == "" {
		return "", errors.New("email address is malformed")
	}
	if strings.ContainsAny(parsed.Address, "\r\n\x00") {
		return "", errors.New("parsed email address contains control characters")
	}
	return parsed.Address, nil
}

func generateBoundary() (string, error) {
	var b [12]byte
	if _, err := rand.Read(b[:]); err != nil {
		return "", fmt.Errorf("generate mime boundary: %w", err)
	}
	return "cinemahub_" + hex.EncodeToString(b[:]), nil
}

func wrapBase64(body string) []byte {
	encoded := base64.StdEncoding.EncodeToString([]byte(body))
	var buf bytes.Buffer
	const lineLen = 76
	for len(encoded) > lineLen {
		buf.WriteString(encoded[:lineLen])
		buf.WriteString("\r\n")
		encoded = encoded[lineLen:]
	}
	buf.WriteString(encoded)
	buf.WriteString("\r\n")
	return buf.Bytes()
}
