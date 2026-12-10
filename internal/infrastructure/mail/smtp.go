package mail

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/tls"
	"encoding/hex"
	"fmt"
	"io"
	"mime"
	"mime/quotedprintable"
	"net"
	netmail "net/mail"
	"net/smtp"
	"strings"
	"time"
)

type Sender interface {
	Send(ctx context.Context, to, subject, text string) error
}

type SMTP struct {
	host     string
	port     int
	user     string
	password string
	from     string
	fromName string
	tlsMode  string
	timeout  time.Duration
}

func NewSMTP(host string, port int, user, password, from, fromName, tlsMode string, timeout time.Duration) (*SMTP, error) {
	if strings.TrimSpace(host) == "" || strings.TrimSpace(from) == "" {
		return nil, fmt.Errorf("SMTP_HOST and SMTP_FROM are required")
	}
	fromAddress, err := netmail.ParseAddress(from)
	if err != nil {
		return nil, fmt.Errorf("invalid SMTP_FROM: %w", err)
	}
	if hasHeaderInjection(fromName) {
		return nil, fmt.Errorf("invalid SMTP_FROM_NAME")
	}
	return &SMTP{
		host: host, port: port, user: user, password: password,
		from: fromAddress.Address, fromName: fromName, tlsMode: tlsMode, timeout: timeout,
	}, nil
}

func (s *SMTP) Send(ctx context.Context, to, subject, text string) error {
	recipient, message, err := s.buildMessage(to, subject, text, time.Now().UTC())
	if err != nil {
		return err
	}
	address := net.JoinHostPort(s.host, fmt.Sprint(s.port))
	dialer := &net.Dialer{Timeout: s.timeout}
	var (
		client *smtp.Client
		conn   net.Conn
	)
	if s.tlsMode == "tls" {
		conn, err = tls.DialWithDialer(dialer, "tcp", address, &tls.Config{
			MinVersion: tls.VersionTLS12,
			ServerName: s.host,
		})
		if err != nil {
			return fmt.Errorf("dial SMTP TLS: %w", err)
		}
		client, err = smtp.NewClient(conn, s.host)
	} else {
		conn, err = dialer.DialContext(ctx, "tcp", address)
		if err != nil {
			return fmt.Errorf("dial SMTP: %w", err)
		}
		client, err = smtp.NewClient(conn, s.host)
	}
	if err != nil {
		return fmt.Errorf("create SMTP client: %w", err)
	}
	defer client.Close()

	if deadline, ok := ctx.Deadline(); ok {
		_ = conn.SetDeadline(deadline)
	} else {
		_ = conn.SetDeadline(time.Now().Add(s.timeout))
	}
	if s.tlsMode == "starttls" {
		if err := client.StartTLS(&tls.Config{MinVersion: tls.VersionTLS12, ServerName: s.host}); err != nil {
			return fmt.Errorf("start SMTP TLS: %w", err)
		}
	}
	if s.user != "" {
		if err := client.Auth(smtp.PlainAuth("", s.user, s.password, s.host)); err != nil {
			return fmt.Errorf("authenticate SMTP: %w", err)
		}
	}
	if err := client.Mail(s.from); err != nil {
		return fmt.Errorf("set SMTP sender: %w", err)
	}
	if err := client.Rcpt(recipient); err != nil {
		return fmt.Errorf("set SMTP recipient: %w", err)
	}
	writer, err := client.Data()
	if err != nil {
		return fmt.Errorf("open SMTP body: %w", err)
	}
	if _, err := io.WriteString(writer, message); err != nil {
		_ = writer.Close()
		return fmt.Errorf("write SMTP body: %w", err)
	}
	if err := writer.Close(); err != nil {
		return fmt.Errorf("close SMTP body: %w", err)
	}
	// Providers such as QQ Mail may drop or send non-standard bytes on QUIT after 250 OK for DATA.
	_ = client.Quit()
	return nil
}

func (s *SMTP) buildMessage(to, subject, text string, now time.Time) (string, string, error) {
	if hasHeaderInjection(subject) || hasHeaderInjection(to) {
		return "", "", fmt.Errorf("invalid mail header")
	}
	toAddr, err := netmail.ParseAddress(strings.TrimSpace(to))
	if err != nil || toAddr.Address == "" {
		return "", "", fmt.Errorf("invalid recipient: %w", err)
	}
	messageID, err := newMessageID(s.from, now)
	if err != nil {
		return "", "", fmt.Errorf("generate message id: %w", err)
	}
	fromHeader := (&netmail.Address{Name: s.fromName, Address: s.from}).String()
	toHeader := (&netmail.Address{Address: toAddr.Address}).String()
	replyToHeader := (&netmail.Address{Address: s.from}).String()

	normalizedBody := strings.ReplaceAll(strings.ReplaceAll(text, "\r\n", "\n"), "\r", "\n")
	var bodyBuf bytes.Buffer
	qpWriter := quotedprintable.NewWriter(&bodyBuf)
	if _, err := io.WriteString(qpWriter, normalizedBody); err != nil {
		return "", "", fmt.Errorf("encode SMTP body: %w", err)
	}
	if err := qpWriter.Close(); err != nil {
		return "", "", fmt.Errorf("close SMTP body encoder: %w", err)
	}

	headers := strings.Join([]string{
		"From: " + fromHeader,
		"To: " + toHeader,
		"Reply-To: " + replyToHeader,
		"Date: " + now.UTC().Format(time.RFC1123Z),
		"Message-ID: " + messageID,
		"Subject: " + mime.QEncoding.Encode("utf-8", subject),
		"Auto-Submitted: auto-generated",
		"MIME-Version: 1.0",
		"Content-Type: text/plain; charset=UTF-8",
		"Content-Transfer-Encoding: quoted-printable",
	}, "\r\n")
	return toAddr.Address, headers + "\r\n\r\n" + bodyBuf.String(), nil
}

func newMessageID(from string, now time.Time) (string, error) {
	var raw [16]byte
	if _, err := rand.Read(raw[:]); err != nil {
		return "", err
	}
	domainPart := "localhost"
	if _, after, ok := strings.Cut(from, "@"); ok && strings.TrimSpace(after) != "" {
		domainPart = strings.TrimSpace(after)
	}
	return fmt.Sprintf("<%d.%s@%s>", now.UTC().UnixNano(), hex.EncodeToString(raw[:]), domainPart), nil
}

func hasHeaderInjection(value string) bool {
	return strings.ContainsAny(value, "\r\n")
}
