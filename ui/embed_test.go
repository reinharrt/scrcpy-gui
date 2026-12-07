package ui

import (
	"strings"
	"testing"
)

func TestUIIsSelfContained(t *testing.T) {
	html := HTML()
	for _, placeholder := range []string{"/* APP_STYLE */", "/* APP_SCRIPT */", "<!-- ICONS -->", "__INTER_FONT__"} {
		if strings.Contains(html, placeholder) {
			t.Fatalf("unexpanded asset %s", placeholder)
		}
	}
	for _, required := range []string{`id="icon-copy"`, `id="max-size"`, `id="control"`, `id="start"`, `id="stop"`, `Content-Security-Policy`, `font-src data:`, `data:font/woff2;base64,`} {
		if !strings.Contains(html, required) {
			t.Fatalf("missing %s", required)
		}
	}
	if strings.Contains(html, "\u2014") || strings.Contains(html, `src="http`) {
		t.Fatal("UI contains a remote asset or em dash")
	}
}
