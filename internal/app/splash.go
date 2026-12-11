package app

import (
	_ "embed"
	"encoding/base64"
	"math"
	"strings"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/EchoMusicApp/Echo-Music/internal/m3"
)

//go:embed splash.html
var splashHTMLTemplate string

//go:embed assets/adhi_logo_gold.png
var splashLogoPNG []byte

const (
	splashMinReveal = 1200 * time.Millisecond
	splashFadeOut   = 240 * time.Millisecond
	splashMaxWait   = 2600 * time.Millisecond
)

type splashState struct {
	done     bool
	init     bool
	ready    bool
	fading   bool
	fadeAt   time.Time
	progress float64
	status   string
	err      string
	at       time.Time
}

func buildSplashHTML() string {
	logoURI := "data:image/png;base64," + base64.StdEncoding.EncodeToString(splashLogoPNG)
	return strings.Replace(splashHTMLTemplate, "<!--ADHI_LOGO_DATA_URI-->", logoURI, 1)
}

func (a *app) setSplashProgress(progress float64, status string) {
	a.splash.progress = progress
	a.splash.status = status
	if progress >= 1 {
		a.splash.ready = true
	}
}

func (a *app) setSplashError(err string) {
	a.splash.err = err
	a.splash.status = err
}

func easeOutCubic(t float64) float32 {
	if t <= 0 {
		return 0
	}
	if t >= 1 {
		return 1
	}
	return float32(1 - math.Pow(1-t, 3))
}

func (a *app) splashOverlay(c *ui.Context) {
	s := &a.splash
	if s.done || a.desktop == nil || a.desktop.win == nil {
		return
	}
	if !s.init {
		s.init = true
		s.at = c.Now()
	}

	now := c.Now()
	elapsed := now.Sub(s.at)
	reduced := c.Preferences().ReduceMotion
	minWait := splashMinReveal
	if reduced {
		minWait = 0
	}

	if !s.fading && s.err == "" && ((s.ready && elapsed >= minWait) || elapsed >= splashMaxWait) {
		s.fading = true
		s.fadeAt = now
		if reduced {
			s.done = true
			return
		}
	}

	overlayAlpha := float32(1.0)
	if s.fading {
		fadeElapsed := now.Sub(s.fadeAt)
		if fadeElapsed >= splashFadeOut {
			s.done = true
			return
		}
		overlayAlpha = 1 - float32(fadeElapsed)/float32(splashFadeOut)
	}

	c.AnimationFrame()

	// Stage 1: Logo slides down from -28px into center (0ms -> 460ms).
	logoT := float64(elapsed) / float64(460*time.Millisecond)
	logoProg := easeOutCubic(logoT)
	if reduced {
		logoProg = 1
	}
	logoOffsetY := -28 * (1 - logoProg)

	// Stage 2: Letters A -> D -> H -> I stagger in sequentially (420ms, 500ms, 580ms, 660ms).
	letters := [4]string{"A", "D", "H", "I"}
	letterDelays := [4]time.Duration{
		420 * time.Millisecond,
		500 * time.Millisecond,
		580 * time.Millisecond,
		660 * time.Millisecond,
	}
	const letterDur = 320 * time.Millisecond

	sc := m3.Of(c).Scheme
	overlay := ui.Box(c.Key("adhi-splash")).Absolute().Top(0).Left(0).Right(0).Bottom(0).
		Background(m3.ADHIObsidian.Alpha(overlayAlpha)).Opacity(overlayAlpha).Center()
	overlay.Children(func() {
		ui.Column(c).AlignItems(ui.Center).Gap(20).Children(func() {
			// Fixed-height slot keeps final center position stable while logo slides down.
			ui.Box(c).Size(120, 120).Center().Children(func() {
				ui.Box(c).Size(120, 120).Margin(logoOffsetY, 0, -logoOffsetY, 0).Opacity(logoProg).Center().Children(func() {
					m3.Logo(c, 120)
				})
			})
			ui.Row(c).Height(38).Gap(12).AlignItems(ui.Center).Justify(ui.Center).Children(func() {
				for i, ch := range letters {
					p := float32(1)
					if !reduced {
						p = easeOutCubic(float64(elapsed-letterDelays[i]) / float64(letterDur))
					}
					dy := 10 * (1 - p)
					ui.Box(c.Key("splash-ch-"+ch)).Height(36).Margin(dy, 0, -dy, 0).Opacity(p).Center().Children(func() {
						m3.EmphasizedText(c, m3.HeadlineMedium, ch).TextColor(m3.ADHIPearlWhite).FontWeight(700)
					})
				}
			})
			if s.err != "" {
				m3.Text(c, m3.BodyMedium, s.err).TextColor(sc.Error)
				if m3.Button(c, m3.ButtonSpec{Label: "Continue", Kind: m3.Tonal, Key: "splash-continue"}).Clicked() {
					s.done = true
				}
			}
		})
	})
}
