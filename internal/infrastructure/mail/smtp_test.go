package mail

import (
	"bufio"
	"context"
	"io"
	"mime"
	"mime/quotedprintable"
	"net"
	netmail "net/mail"
	"strconv"
	"strings"
	"testing"
	"time"
)

func TestBuildMessageProducesRFC5322Email(t *testing.T) {
	sender, err := NewSMTP("smtp.163.com", 465, "megaflowai@163.com", "secret", "megaflowai@163.com", "Nebula API", "tls", 10*time.Second)
	if err != nil {
		t.Fatalf("NewSMTP failed: %v", err)
	}
	now := time.Date(2026, 12, 10, 14, 30, 0, 0, time.UTC)
	bodyText := "You were invited to join Nebula API as a teacher.\n\nActivate your account:\nhttps://www.lwm78.top/teacher/activate#token=neb_inv_testtoken123\n\n测试中文正文。"

	for _, recipient := range []string{"j2320809136@gmail.com", "teacher@scu.edu.cn"} {
		addr, raw, err := sender.buildMessage(recipient, "Nebula teacher invitation", bodyText, now)
		if err != nil {
			t.Fatalf("buildMessage(%q) failed: %v", recipient, err)
		}
		if addr != recipient {
			t.Fatalf("expected recipient %q, got %q", recipient, addr)
		}
		msg, err := netmail.ReadMessage(strings.NewReader(raw))
		if err != nil {
			t.Fatalf("net/mail.ReadMessage failed for %q: %v\nraw:\n%s", recipient, err, raw)
		}
		if _, err := netmail.ParseDate(msg.Header.Get("Date")); err != nil {
			t.Fatalf("expected valid RFC 5322 Date header, got %q: %v", msg.Header.Get("Date"), err)
		}
		msgID := msg.Header.Get("Message-ID")
		if !strings.HasPrefix(msgID, "<") || !strings.HasSuffix(msgID, "@163.com>") {
			t.Fatalf("expected Message-ID with sender domain @163.com, got %q", msgID)
		}
		if got := msg.Header.Get("From"); !strings.Contains(got, "megaflowai@163.com") {
			t.Fatalf("unexpected From header: %q", got)
		}
		if got := msg.Header.Get("To"); !strings.Contains(got, recipient) {
			t.Fatalf("unexpected To header: %q", got)
		}
		if got := msg.Header.Get("Reply-To"); !strings.Contains(got, "megaflowai@163.com") {
			t.Fatalf("unexpected Reply-To header: %q", got)
		}
		if got := msg.Header.Get("Auto-Submitted"); got != "auto-generated" {
			t.Fatalf("unexpected Auto-Submitted header: %q", got)
		}
		if got := msg.Header.Get("MIME-Version"); got != "1.0" {
			t.Fatalf("unexpected MIME-Version header: %q", got)
		}
		if got := msg.Header.Get("Content-Type"); got != "text/plain; charset=UTF-8" {
			t.Fatalf("unexpected Content-Type header: %q", got)
		}
		if got := msg.Header.Get("Content-Transfer-Encoding"); got != "quoted-printable" {
			t.Fatalf("unexpected Content-Transfer-Encoding header: %q", got)
		}
		decodedSubject, err := (&mime.WordDecoder{}).DecodeHeader(msg.Header.Get("Subject"))
		if err != nil || decodedSubject != "Nebula teacher invitation" {
			t.Fatalf("unexpected decoded Subject %q (err=%v)", decodedSubject, err)
		}
		decodedBody, err := io.ReadAll(quotedprintable.NewReader(msg.Body))
		if err != nil {
			t.Fatalf("decode quoted-printable body failed: %v", err)
		}
		gotBody := strings.ReplaceAll(string(decodedBody), "\r\n", "\n")
		if gotBody != bodyText {
			t.Fatalf("decoded body mismatch:\ngot:  %q\nwant: %q", gotBody, bodyText)
		}
	}

	_, raw1, err := sender.buildMessage("j2320809136@gmail.com", "Nebula", "hello", now)
	if err != nil {
		t.Fatal(err)
	}
	_, raw2, err := sender.buildMessage("j2320809136@gmail.com", "Nebula", "hello", now)
	if err != nil {
		t.Fatal(err)
	}
	msg1, _ := netmail.ReadMessage(strings.NewReader(raw1))
	msg2, _ := netmail.ReadMessage(strings.NewReader(raw2))
	if msg1.Header.Get("Message-ID") == msg2.Header.Get("Message-ID") {
		t.Fatalf("expected distinct Message-IDs across sends, got %q", msg1.Header.Get("Message-ID"))
	}
}

func TestBuildMessageRejectsHeaderInjectionAndBadRecipient(t *testing.T) {
	sender, err := NewSMTP("smtp.163.com", 465, "megaflowai@163.com", "secret", "megaflowai@163.com", "Nebula API", "tls", 10*time.Second)
	if err != nil {
		t.Fatal(err)
	}
	now := time.Now().UTC()
	for _, tc := range []struct {
		to      string
		subject string
	}{
		{to: "bad\r\nBcc: attacker@example.com", subject: "ok"},
		{to: "j2320809136@gmail.com", subject: "ok\nBcc: attacker@example.com"},
		{to: "not-an-email", subject: "ok"},
	} {
		if _, _, err := sender.buildMessage(tc.to, tc.subject, "body", now); err == nil {
			t.Fatalf("expected buildMessage(%q, %q) to fail", tc.to, tc.subject)
		}
	}
}

func TestSendToleratesPostDataQuitDisconnect(t *testing.T) {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer listener.Close()

	captured := make(chan string, 1)
	errCh := make(chan error, 1)
	go func() {
		conn, acceptErr := listener.Accept()
		if acceptErr != nil {
			errCh <- acceptErr
			return
		}
		defer conn.Close()
		_, _ = io.WriteString(conn, "220 mock-qq-smtp ready\r\n")
		reader := bufio.NewReader(conn)
		for {
			line, readErr := reader.ReadString('\n')
			if readErr != nil {
				errCh <- readErr
				return
			}
			upper := strings.ToUpper(strings.TrimSpace(line))
			switch {
			case strings.HasPrefix(upper, "EHLO ") || strings.HasPrefix(upper, "HELO "):
				_, _ = io.WriteString(conn, "250-mock-qq-smtp\r\n250 OK\r\n")
			case strings.HasPrefix(upper, "MAIL FROM:"):
				_, _ = io.WriteString(conn, "250 OK\r\n")
			case strings.HasPrefix(upper, "RCPT TO:"):
				_, _ = io.WriteString(conn, "250 OK\r\n")
			case upper == "DATA":
				_, _ = io.WriteString(conn, "354 End data with <CR><LF>.<CR><LF>\r\n")
				var dataBuf strings.Builder
				for {
					dataLine, dataErr := reader.ReadString('\n')
					if dataErr != nil {
						errCh <- dataErr
						return
					}
					if dataLine == ".\r\n" || dataLine == ".\n" {
						break
					}
					dataBuf.WriteString(dataLine)
				}
				captured <- dataBuf.String()
				_, _ = io.WriteString(conn, "250 OK: queued as.\r\n")
			case upper == "QUIT":
				_, _ = conn.Write([]byte("\x00\x00\x00\x1a\x00\x00\x00"))
				errCh <- nil
				return
			default:
				_, _ = io.WriteString(conn, "250 OK\r\n")
			}
		}
	}()

	host, portStr, err := net.SplitHostPort(listener.Addr().String())
	if err != nil {
		t.Fatal(err)
	}
	port, err := strconv.Atoi(portStr)
	if err != nil {
		t.Fatal(err)
	}
	sender, err := NewSMTP(host, port, "", "", "3427971570@qq.com", "Nebula API", "none", 5*time.Second)
	if err != nil {
		t.Fatal(err)
	}
	if err := sender.Send(
		context.Background(),
		"2024141460017@scu.edu.cn",
		"Nebula teacher invitation",
		"Activate: https://www.lwm78.top/teacher/activate#token=neb_inv_test",
	); err != nil {
		t.Fatalf("expected Send to succeed despite post-DATA QUIT quirk, got %v", err)
	}
	if srvErr := <-errCh; srvErr != nil {
		t.Fatalf("mock SMTP server error: %v", srvErr)
	}
	raw := <-captured
	msg, err := netmail.ReadMessage(strings.NewReader(raw))
	if err != nil {
		t.Fatalf("parse captured SMTP DATA failed: %v", err)
	}
	if _, err := netmail.ParseDate(msg.Header.Get("Date")); err != nil {
		t.Fatalf("expected valid Date header, got %q: %v", msg.Header.Get("Date"), err)
	}
	if msgID := msg.Header.Get("Message-ID"); !strings.HasSuffix(msgID, "@qq.com>") {
		t.Fatalf("expected @qq.com Message-ID, got %q", msgID)
	}
}
