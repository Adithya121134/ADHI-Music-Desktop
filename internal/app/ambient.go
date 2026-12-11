package app

import (
	"math"

	"github.com/egoist/mygo/ui"

	"github.com/EchoMusicApp/Echo-Music/internal/m3"
)

type ambientOrb struct {
	x, y     float32
	radius   float32
	speedX   float64
	speedY   float64
	phase    float64
	alpha    float32
	isBright bool
}

// Restrained 4-orb set for Intel UHD 620 integrated graphics.
var adhiAmbientOrbs = []ambientOrb{
	{x: 0.16, y: 0.22, radius: 2.2, speedX: 0.12, speedY: 0.08, phase: 0.2, alpha: 0.24, isBright: true},
	{x: 0.54, y: 0.18, radius: 2.4, speedX: 0.08, speedY: -0.07, phase: 2.6, alpha: 0.20, isBright: true},
	{x: 0.82, y: 0.30, radius: 2.0, speedX: 0.09, speedY: 0.10, phase: 5.1, alpha: 0.22, isBright: true},
	{x: 0.36, y: 0.72, radius: 1.9, speedX: -0.09, speedY: 0.10, phase: 1.4, alpha: 0.18},
}

// attachAmbientGoldParticles renders restrained floating Royal/Champagne Gold
// particles behind the content sheet, throttled to 12 FPS on active playback
// so Intel UHD 620 integrated graphics remain cool and responsive.
func (a *app) attachAmbientGoldParticles(c *ui.Context, el ui.Element) {
	if c.Preferences().ReduceMotion {
		return
	}
	sc := m3.Of(c).Scheme
	playing := a.player.Playing()
	el.Draw(func(p *ui.Painter, r ui.Rect) {
		if r.W <= 0 || r.H <= 0 {
			return
		}
		if playing {
			p.AnimationFrameRate(8)
		}
		t := float64(p.Now().UnixNano()) / 1e9
		pulse := float32(1.0)
		if playing {
			pulse = 1.0 + 0.18*float32(0.5+0.5*math.Sin(t*2.6))
		}
		p.Clip(r, m3.ExtraLarge, func() {
			for _, orb := range adhiAmbientOrbs {
				cx := orb.x + 0.025*float32(math.Sin(t*orb.speedX+orb.phase))
				cy := orb.y + 0.025*float32(math.Cos(t*orb.speedY+orb.phase))
				col := sc.Primary
				if orb.isBright {
					col = sc.Secondary
				}
				rad := orb.radius * 4.0 * pulse
				p.FillRadialGradient(r, ui.RadialGradient{
					Center: ui.Point{X: cx, Y: cy},
					Radius: rad,
					Stops: []ui.GradientStop{
						{Color: col.Alpha(orb.alpha), At: 0},
						{Color: col.Alpha(orb.alpha * 0.30), At: 0.45},
						{Color: ui.Transparent, At: 1},
					},
				}, 0)
			}
		})
	})
}
