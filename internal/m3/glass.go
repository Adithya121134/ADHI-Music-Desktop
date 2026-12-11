package m3

import (
	"github.com/egoist/mygo/plugins/glass"
	"github.com/egoist/mygo/ui"
)

// ADHI MUSIC shared Liquid Glass design tokens.
var (
	ADHIObsidian       = ui.Hex("#080808")
	ADHICarbon         = ui.Hex("#121212")
	ADHIGlassSurface   = ui.RGBA(255, 255, 255, 14) // ~rgba(255,255,255,0.055)
	ADHIGlassHighlight = ui.RGBA(255, 255, 255, 31) // ~rgba(255,255,255,0.12)
	ADHIRoyalGold      = ui.Hex("#D4AF37")
	ADHIChampagneGold  = ui.Hex("#F5D76E")
	ADHIPlatinumSilver = ui.Hex("#B8B8B8")
	ADHIPearlWhite     = ui.Hex("#F5F5F5")
)

// GlassPanel renders a reusable Liquid Glass container with a subtle specular rim.
func GlassPanel(c *ui.Context, key any, radius float32, fn func()) ui.Element {
	sc := Of(c).Scheme
	box := ui.Column(c.Key(key)).Radius(radius).
		Material(glass.Glass{
			Tint:    sc.SurfaceContainer.Alpha(0.58),
			Clarity: 0.32,
		}).
		Border(1, sc.OutlineVariant.Alpha(0.32))
	if fn != nil {
		box.Children(fn)
	}
	return box
}

// GlassCard renders an interactive Liquid Glass card with hover gold reflection.
func GlassCard(c *ui.Context, key any, radius float32, fn func()) ui.Element {
	sc := Of(c).Scheme
	b := ui.ButtonBase(c.Key(key)).Radius(radius).Cursor(ui.CursorPointer).
		Material(glass.Glass{
			Tint:        sc.SurfaceContainerHigh.Alpha(0.50),
			Interactive: true,
			Clarity:     0.38,
		})
	border := sc.OutlineVariant.Alpha(0.28)
	if b.Hovered() || b.FocusVisible() {
		border = sc.Primary.Alpha(0.55)
	}
	b.Border(1, border)
	if fn != nil {
		b.Children(fn)
	}
	return b
}

// GlassSidebar renders the floating translucent navigation sidebar container.
func GlassSidebar(c *ui.Context, key any, width float32, fn func()) ui.Element {
	sc := Of(c).Scheme
	col := ui.Column(c.Key(key)).Width(width).Shrink(0).FillHeight().ClipX().
		Radius(ExtraLarge).
		Material(glass.Glass{
			Tint:    sc.SurfaceContainerLow.Alpha(0.68),
			Clarity: 0.24,
		}).
		Border(1, sc.OutlineVariant.Alpha(0.30))
	if fn != nil {
		col.Children(fn)
	}
	return col
}

// GlassPlayer renders the floating bottom Liquid Glass playback dock.
func GlassPlayer(c *ui.Context, key any, fn func()) ui.Element {
	sc := Of(c).Scheme
	row := ui.Row(c.Key(key)).
		Radius(ExtraLarge).
		Material(glass.Glass{
			Tint:    sc.SurfaceContainerHighest.Alpha(0.72),
			Clarity: 0.18,
		}).
		Border(1, sc.Primary.Alpha(0.26))
	if fn != nil {
		row.Children(fn)
	}
	return row
}

// GlassSearchBar renders a pill-shaped Liquid Glass search container.
func GlassSearchBar(c *ui.Context, key any, focused bool, fn func()) ui.Element {
	sc := Of(c).Scheme
	border := sc.OutlineVariant.Alpha(0.34)
	if focused {
		border = sc.Primary.Alpha(0.75)
	}
	row := ui.Row(c.Key(key)).Radius(Full).
		Material(glass.Glass{
			Tint:        sc.SurfaceContainerHigh.Alpha(0.55),
			Interactive: true,
			Clarity:     0.35,
		}).
		Border(1, border)
	if fn != nil {
		row.Children(fn)
	}
	return row
}

// GlassButton renders a Liquid Glass pill button.
func GlassButton(c *ui.Context, spec ButtonSpec) ui.Element {
	return Button(c, spec)
}

// GlassModal wraps content in a Liquid Glass dialog surface.
func GlassModal(c *ui.Context, open *bool, width float32, fn func()) {
	Dialog(c, open, width, fn)
}

// GlassSettingsPanel renders a Liquid Glass settings section card.
func GlassSettingsPanel(c *ui.Context, key any, fn func()) ui.Element {
	return GlassPanel(c, key, Large, fn)
}
