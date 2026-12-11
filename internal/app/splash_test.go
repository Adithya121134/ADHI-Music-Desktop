package app

import (
	"strings"
	"testing"
)

func TestBuildSplashHTMLMinimalLogoIntro(t *testing.T) {
	html := buildSplashHTML()
	if strings.Contains(html, "cdn.jsdelivr.net") || strings.Contains(html, "unpkg.com") {
		t.Fatal("splash HTML must not depend on external CDN scripts")
	}
	if !strings.Contains(html, "data:image/png;base64,") {
		t.Fatal("splash HTML must embed the official ADHI logo PNG")
	}
	if !strings.Contains(html, "<span>A</span><span>D</span><span>H</span><span>I</span>") {
		t.Fatal("splash HTML must animate the ADHI letters sequentially")
	}
	for _, forbidden := range []string{"MUSIC DESKTOP", "WITHOUT BOUNDARIES"} {
		if strings.Contains(html, forbidden) {
			t.Fatalf("minimal splash HTML must not contain %q", forbidden)
		}
	}
}

func TestSplashProgressAndErrorState(t *testing.T) {
	a := newTestApp(t)
	a.setSplashProgress(0.5, "Initializing…")
	if a.splash.ready {
		t.Fatal("splash should not be ready at 0.5")
	}
	a.setSplashProgress(1.0, "Ready")
	if !a.splash.ready {
		t.Fatal("splash should be ready at 1.0")
	}
	a.setSplashError("startup failed")
	if a.splash.err != "startup failed" {
		t.Fatalf("unexpected splash error: %q", a.splash.err)
	}
}
