package mail

import (
	"bufio"
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"math/big"
	"net"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func selfSignedTLSConfig(t *testing.T) (*tls.Config, *x509.CertPool) {
	t.Helper()
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatalf("GenerateKey: %v", err)
	}
	tmpl := x509.Certificate{
		SerialNumber: big.NewInt(1),
		Subject:      pkix.Name{CommonName: "127.0.0.1"},
		NotBefore:    time.Now().Add(-time.Hour),
		NotAfter:     time.Now().Add(time.Hour),
		KeyUsage:     x509.KeyUsageDigitalSignature | x509.KeyUsageKeyEncipherment,
		ExtKeyUsage:  []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth},
		IPAddresses:  []net.IP{net.ParseIP("127.0.0.1")},
		DNSNames:     []string{"localhost"},
	}
	der, err := x509.CreateCertificate(rand.Reader, &tmpl, &tmpl, &key.PublicKey, key)
	if err != nil {
		t.Fatalf("CreateCertificate: %v", err)
	}
	cert, err := x509.ParseCertificate(der)
	if err != nil {
		t.Fatalf("ParseCertificate: %v", err)
	}
	pool := x509.NewCertPool()
	pool.AddCert(cert)
	srvCfg := &tls.Config{
		MinVersion: tls.VersionTLS12,
		Certificates: []tls.Certificate{{
			Certificate: [][]byte{der},
			PrivateKey:  key,
		}},
	}
	return srvCfg, pool
}

func TestBuildMIMEMessageSanitizesCRLFAndEncodesUTF8(t *testing.T) {
	if _, err := BuildMIMEMessage(Message{
		From: "sender@example.com",
		To:   "victim@example.com\r\nBcc: evil@example.com",
	}); err == nil {
		t.Fatal("expected error for CRLF in recipient address")
	}

	raw, err := BuildMIMEMessage(Message{
		From:      "noreply@cinemahub.vn",
		FromName:  "Cinema Hub\r\nX-Injected: yes",
		To:        "user@example.com",
		Subject:   "Xác nhận đặt vé\r\nBcc: evil@example.com",
		PlainBody: "plain",
		HTMLBody:  "<b>Xin chào</b>",
	})
	if err != nil {
		t.Fatalf("BuildMIMEMessage error: %v", err)
	}
	s := string(raw)
	headerPart, _, _ := strings.Cut(s, "\r\n\r\n")
	for _, line := range strings.Split(headerPart, "\r\n") {
		if strings.HasPrefix(strings.ToLower(line), "x-injected:") || strings.HasPrefix(strings.ToLower(line), "bcc:") {
			t.Fatalf("header injection created extra header line %q:\n%s", line, headerPart)
		}
	}
	if !strings.Contains(s, "=?utf-8?b?") || !strings.Contains(s, "multipart/alternative") {
		t.Fatalf("expected RFC 2047 UTF-8 header and multipart/alternative:\n%s", s)
	}
}

func TestStartTLSSenderRefusesPlaintextAndSucceedsWithTLS(t *testing.T) {
	// 1. Plaintext server without STARTTLS MUST be rejected before AUTH.
	lnPlain, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen plain: %v", err)
	}
	defer lnPlain.Close()
	var sawAuthPlain atomic.Bool
	go func() {
		conn, err := lnPlain.Accept()
		if err != nil {
			return
		}
		defer conn.Close()
		_, _ = conn.Write([]byte("220 localhost ESMTP\r\n"))
		sc := bufio.NewScanner(conn)
		for sc.Scan() {
			line := sc.Text()
			if strings.HasPrefix(strings.ToUpper(line), "AUTH") {
				sawAuthPlain.Store(true)
			}
			if strings.HasPrefix(strings.ToUpper(line), "EHLO") {
				_, _ = conn.Write([]byte("250-localhost\r\n250 AUTH PLAIN\r\n"))
				continue
			}
			_, _ = conn.Write([]byte("250 OK\r\n"))
		}
	}()

	_, portStr, _ := net.SplitHostPort(lnPlain.Addr().String())
	portPlain, _ := strconv.Atoi(portStr)
	senderPlain := &StartTLSSender{Host: "127.0.0.1", Port: portPlain, UserName: "u", Password: "p"}
	if err := senderPlain.Send(context.Background(), Message{
		From: "from@example.com", To: "to@example.com", Subject: "Hi", PlainBody: "Hello",
	}); err == nil || !strings.Contains(err.Error(), "STARTTLS") {
		t.Fatalf("expected STARTTLS refusal error, got %v", err)
	}
	if sawAuthPlain.Load() {
		t.Fatal("credentials were transmitted without STARTTLS!")
	}

	// 2. STARTTLS server MUST complete handshake, auth, and DATA cleanly.
	srvTLS, rootPool := selfSignedTLSConfig(t)
	lnTLS, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen tls: %v", err)
	}
	defer lnTLS.Close()
	var receivedData atomic.Bool
	go func() {
		conn, err := lnTLS.Accept()
		if err != nil {
			return
		}
		defer conn.Close()
		_, _ = conn.Write([]byte("220 127.0.0.1 ESMTP\r\n"))
		r := bufio.NewReader(conn)
		for {
			line, err := r.ReadString('\n')
			if err != nil {
				return
			}
			upper := strings.ToUpper(strings.TrimSpace(line))
			switch {
			case strings.HasPrefix(upper, "EHLO"):
				_, _ = conn.Write([]byte("250-127.0.0.1\r\n250-STARTTLS\r\n250 AUTH PLAIN\r\n"))
			case upper == "STARTTLS":
				_, _ = conn.Write([]byte("220 Ready to start TLS\r\n"))
				tconn := tls.Server(conn, srvTLS)
				if err := tconn.Handshake(); err != nil {
					return
				}
				conn = tconn
				r = bufio.NewReader(conn)
			case strings.HasPrefix(upper, "AUTH"):
				_, _ = conn.Write([]byte("235 2.7.0 Authenticated\r\n"))
			case strings.HasPrefix(upper, "MAIL FROM"):
				_, _ = conn.Write([]byte("250 OK\r\n"))
			case strings.HasPrefix(upper, "RCPT TO"):
				_, _ = conn.Write([]byte("250 OK\r\n"))
			case upper == "DATA":
				_, _ = conn.Write([]byte("354 End data with <CR><LF>.<CR><LF>\r\n"))
				for {
					dl, err := r.ReadString('\n')
					if err != nil {
						return
					}
					if dl == ".\r\n" {
						receivedData.Store(true)
						_, _ = conn.Write([]byte("250 Queued\r\n"))
						break
					}
				}
			case upper == "QUIT":
				_, _ = conn.Write([]byte("221 Bye\r\n"))
				return
			default:
				_, _ = conn.Write([]byte("250 OK\r\n"))
			}
		}
	}()

	_, portTLSStr, _ := net.SplitHostPort(lnTLS.Addr().String())
	portTLS, _ := strconv.Atoi(portTLSStr)
	senderTLS := &StartTLSSender{
		Host:      "127.0.0.1",
		Port:      portTLS,
		UserName:  "user",
		Password:  "pass",
		TLSConfig: &tls.Config{RootCAs: rootPool, ServerName: "127.0.0.1", MinVersion: tls.VersionTLS12},
	}
	if err := senderTLS.Send(context.Background(), Message{
		From:      "noreply@cinemahub.vn",
		FromName:  "Cinema Hub",
		To:        "guest@example.com",
		Subject:   "Test STARTTLS",
		PlainBody: "Hello",
		HTMLBody:  "<p>Hello</p>",
	}); err != nil {
		t.Fatalf("STARTTLS send failed: %v", err)
	}
	if !receivedData.Load() {
		t.Fatal("mock SMTP server never received message body")
	}
}
