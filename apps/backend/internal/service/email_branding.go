package service

import (
	"html"
	"strings"
)

// EmailBranding adalah identitas visual yang ditempelkan pada email bermerek.
type EmailBranding struct {
	PlatformName string
	AccentColor  string
	SchoolName   string
}

// renderBrandedEmailHTML membungkus teks email dengan template HTML sederhana
// berwarna sesuai identitas platform atau sekolah.
func renderBrandedEmailHTML(branding EmailBranding, subject, text string) string {
	name := strings.TrimSpace(branding.PlatformName)
	if school := strings.TrimSpace(branding.SchoolName); school != "" {
		name = school
	}
	if name == "" {
		name = "SIAP SIAP LMS"
	}
	accent := strings.TrimSpace(branding.AccentColor)
	if !schoolPrimaryColorPattern.MatchString(accent) {
		accent = "#00a894"
	}
	paragraphs := make([]string, 0, 12)
	for _, line := range strings.Split(strings.ReplaceAll(text, "\r\n", "\n"), "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		escaped := html.EscapeString(line)
		if idx := firstURLIndex(line); idx >= 0 {
			url := strings.TrimSpace(line[idx:])
			escaped = html.EscapeString(strings.TrimSpace(line[:idx])) +
				` <a href="` + html.EscapeString(url) + `" style="color:` + accent + `;font-weight:600">` + html.EscapeString(url) + `</a>`
		}
		paragraphs = append(paragraphs, `<p style="margin:0 0 12px">`+escaped+`</p>`)
	}
	return `<!doctype html><html lang="id"><body style="margin:0;padding:24px;background:#f4f6f9;font-family:Arial,Helvetica,sans-serif;color:#1c2733">` +
		`<div style="max-width:560px;margin:0 auto;background:#ffffff;border-radius:12px;overflow:hidden;border:1px solid #e3e8ef">` +
		`<div style="background:` + accent + `;padding:18px 24px;color:#ffffff;font-size:18px;font-weight:700">` + html.EscapeString(name) + `</div>` +
		`<div style="padding:24px;font-size:14px;line-height:1.6"><h1 style="margin:0 0 16px;font-size:17px">` + html.EscapeString(subject) + `</h1>` +
		strings.Join(paragraphs, "") +
		`</div><div style="padding:16px 24px;background:#f8fafc;border-top:1px solid #e3e8ef;font-size:12px;color:#5b6675">` +
		`Email otomatis dari ` + html.EscapeString(name) + `. Jangan balas email ini.` +
		`</div></div></body></html>`
}

func firstURLIndex(line string) int {
	for _, token := range []string{"http://", "https://"} {
		if idx := strings.Index(line, token); idx >= 0 {
			return idx
		}
	}
	return -1
}
