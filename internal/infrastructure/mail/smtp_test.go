package mail

import (
	"io"
	"mime"
	"mime/quotedprintable"
	netmail "net/mail"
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
