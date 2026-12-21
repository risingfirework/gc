package service

import (
	"strings"
	"testing"

	"tka/apps/backend/internal/domain"
)

func TestRenderBrandedEmailHTML(t *testing.T) {
	html := renderBrandedEmailHTML(
		EmailBranding{PlatformName: "SIAP <X>", AccentColor: "#00ff88", SchoolName: "SD Nusantara"},
		"Verifikasi email",
		"Halo, Raka.\nBuka https://platform.test/verify?token=abc <x> untuk melanjutkan.",
	)
	if !strings.Contains(html, "SD Nusantara") {
		t.Fatal("school name should replace platform name")
	}
	if strings.Contains(html, "SIAP <X>") {
		t.Fatal("platform name should not leak unescaped when school set")
	}
	if !strings.Contains(html, "#00ff88") {
		t.Fatal("accent color missing")
	}
	if !strings.Contains(html, `href="https://platform.test/verify?token=abc%20<x>"`) &&
		!strings.Contains(html, `href="https://platform.test/verify?token=abc`) {
		t.Fatalf("link not rendered: %s", html)
	}
	if strings.Contains(html, "<x> untuk") {
		t.Fatal("raw angle bracket leaked into html")
	}
	if !strings.Contains(html, "&lt;x&gt;") {
		t.Fatal("angle bracket should be escaped")
	}
}

func TestRenderBrandedEmailHTMLFallbackColor(t *testing.T) {
	html := renderBrandedEmailHTML(EmailBranding{AccentColor: "red; });"}, "S", "text")
	if !strings.Contains(html, "#00a894") {
		t.Fatal("invalid accent color should fall back to default")
	}
	if strings.Contains(html, "red;") {
		t.Fatal("invalid accent color leaked")
	}
}

func TestEmailMessageMultipart(t *testing.T) {
	plain := emailMessage("Platform", "no-reply@platform.test", emailMessageInput())
	if strings.Contains(plain, "multipart") {
		t.Fatal("without HTML the message must stay text/plain")
	}
	message := emailMessageInput()
	message.HTML = "<p>Verifikasi</p>"
	alt := emailMessage("Platform", "no-reply@platform.test", message)
	if !strings.Contains(alt, "multipart/alternative; boundary=") {
		t.Fatal("html message must be multipart")
	}
	if !strings.Contains(alt, "Content-Type: text/html; charset=UTF-8") {
		t.Fatal("html part missing")
	}
	if !strings.Contains(alt, "<p>Verifikasi</p>") {
		t.Fatal("html body missing")
	}
	textIdx := strings.Index(alt, "Content-Type: text/plain")
	htmlIdx := strings.Index(alt, "Content-Type: text/html")
	if textIdx < 0 || htmlIdx < 0 || textIdx > htmlIdx {
		t.Fatal("text part must precede html part")
	}
}

func emailMessageInput() domain.EmailMessage {
	return domain.EmailMessage{
		To:      "siswa@example.test",
		Subject: "Verifikasi",
		Text:    "Buka tautan ini",
	}
}
