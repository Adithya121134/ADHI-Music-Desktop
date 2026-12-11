package m3

import (
	"github.com/egoist/mygo/plugins/glass"
	"github.com/egoist/mygo/ui"
)

type NavItem struct {
	ID             string
	Label          string
	Icon, Selected *ui.SVG
	Hint           []KeyPart
}

const (
	RailCollapsed float32 = 96
	RailExpanded  float32 = 236
)

const (
	railInset     float32 = 16
	railIconInset float32 = 16
)

const (
	navRowHeight             = 60
	collapsedIndicatorHeight = 32
	expandedIndicatorHeight  = 48
)

var railSpring = Spring{260, 1}

const railFadeGain = 3

type RailSpec struct {
	Items      []NavItem
	Footer     []NavItem
	Selected   string
	Expanded   bool
	HideToggle bool
	TopInset   float32
}

type RailEvent struct {
	Item   string
	Toggle bool
}

func Rail(c *ui.Context, spec RailSpec) RailEvent {
	var event RailEvent
	sc := Of(c).Scheme
	rail := ui.Column(c.Key("m3-rail"))
	p := Animate(rail, "expand", pick(spec.Expanded, float32(1), 0), railSpring)
	p = min(max(p, 0), 1)
	railWidth := RailCollapsed + (RailExpanded-RailCollapsed)*p
	expanded := p > 0.5
	fade := min(abs32(2*p-1)*railFadeGain, 1)
	rail.Width(railWidth).Shrink(0).FillHeight().ClipX().
		Margin(8, 0, 8, 8).PaddingY(12).Gap(6).Radius(ExtraLarge).
		Material(glass.Glass{
			Tint:    sc.SurfaceContainerLow.Alpha(0.68),
			Clarity: 0.45,
		}).
		Border(1, sc.OutlineVariant.Alpha(0.30))
	rail.AlignItems(ui.Start).Children(func() {
		if spec.TopInset > 0 {
			ui.Box(c).Height(spec.TopInset).FillWidth().Shrink(0).DragWindow()
		}
		// ADHI MUSIC "A" emblem header aligned with nav icons
		brandPadLeft := railInset + railIconInset - 4
		ui.Row(c.Key("adhi-rail-brand")).FillWidth().Padding(4, railInset, 8, brandPadLeft).Gap(10).AlignItems(ui.Center).Children(func() {
			ui.Box(c).Size(36, 36).Radius(Small).Shrink(0).Padding(4).
				Background(ADHIObsidian.Alpha(0.72)).
				Border(1, sc.Primary.Alpha(0.42)).
				Center().Children(func() {
				Logo(c, 26)
			})
			if expanded {
				ui.Column(c).Gap(0).Opacity(fade).MinWidth(0).Children(func() {
					EmphasizedText(c, LabelLarge, "ADHI").TextColor(sc.OnSurface).SingleLine()
					Text(c, LabelSmall, "MUSIC").TextColor(sc.Primary).SingleLine()
				})
			}
		})
		if !spec.HideToggle {
			menu := railMenu(c, p, expanded)
			menu.Margin(0, 0, 4, RailCollapsed/2-MinTarget/2)
			if menu.Clicked() {
				event.Toggle = true
			}
		} else {
			ui.Box(c).Height(4)
		}
		for _, item := range spec.Items {
			if navItem(c, item, item.ID == spec.Selected, expanded, fade, railWidth) {
				event.Item = item.ID
			}
		}
		ui.Spacer(c)
		for _, item := range spec.Footer {
			if navItem(c, item, item.ID == spec.Selected, expanded, fade, railWidth) {
				event.Item = item.ID
			}
		}
	})
	return event
}

func railMenu(c *ui.Context, open float32, expanded bool) ui.Element {
	sc := Of(c).Scheme
	label := pick(expanded, "Collapse navigation", "Expand navigation")
	b := ui.ButtonBase(c.Key("rail-menu"))
	b.Size(MinTarget, MinTarget).Center().Cursor(ui.CursorPointer).Label(label).Tooltip(label).Transition(Fade(EffectsFast))
	b.Children(func() {
		fill := StateFill(ui.Transparent, sc.OnSurfaceVariant, b.Hovered(), b.Pressed(), b.FocusVisible())
		shape := ui.Box(c).Size(32, 32).Radius(16).Background(fill).Center()
		focusRing(c, b, shape, 16)
		shape.Children(func() {
			icons := ui.Box(c).Size(24, 24).Center()
			icons.Children(func() {
				ui.Icon(c, IconMenu).Absolute().Top(0).Left(0).Size(24, 24).
					Rotate(180 * open).Opacity(1 - open)
				ui.Icon(c, IconMenuOpen).Absolute().Top(0).Left(0).Size(24, 24).
					Rotate(180 * (open - 1)).Opacity(open)
			})
		})
	})
	return b
}

func navItem(c *ui.Context, item NavItem, selected, expanded bool, fade, railWidth float32) bool {
	sc := Of(c).Scheme
	open := min(max((railWidth-RailCollapsed)/(RailExpanded-RailCollapsed), 0), 1)
	b := ui.ButtonBase(c.Key(item.ID))
	icon := item.Icon
	if selected && item.Selected != nil {
		icon = item.Selected
	}
	iconColor, labelColor := sc.OnSurfaceVariant, sc.OnSurfaceVariant
	if selected {
		iconColor, labelColor = sc.Primary, sc.OnSurface
	}

	b.Column().Width(railWidth).Height(navRowHeight).Justify(ui.Start).AlignItems(ui.Start).Cursor(ui.CursorPointer).Label(item.Label)
	b.Children(func() {
		pill := ui.Row(c).Radius(Full).AlignItems(ui.Center)
		target := float32(0)
		if selected {
			target = 1
		}
		sel := min(max(Animate(pill, "sel", target, SpatialDefault), 0), 1)
		height := collapsedIndicatorHeight + (expandedIndicatorHeight-collapsedIndicatorHeight)*open
		marginTop := (navRowHeight-height)/2*open + (20-height/2)*(1-open)
		fill := ui.Transparent
		if selected {
			fill = sc.Primary.Alpha(0.18 * sel)
			pill.Border(1, sc.Primary.Alpha(0.45*sel))
		}
		pill.Width(railWidth - 2*railInset)
		pill.Height(height).Margin(marginTop, railInset, 0, railInset).Shrink(0).ClipX().
			Background(StateFill(fill, sc.OnSurface, b.Hovered() && !selected, b.Pressed(), b.FocusVisible()))
		focusRing(c, b, pill, Full)
		pill.PaddingX(railIconInset).Gap(10)
		pill.Children(func() {
			ui.Icon(c, icon).FontSize(22).TextColor(iconColor).Shrink(0)
		})
		expandedLabelLeft := railInset + railIconInset + 22 + 10
		if expanded {
			label := ui.Box(c.Key(item.Label)).Absolute().Top((navRowHeight-LabelLarge.Line)/2).Left(expandedLabelLeft).
				Width(max(railWidth-expandedLabelLeft-railInset-8, 40)).Height(LabelLarge.Line).Opacity(fade).Clip()
			label.Children(func() {
				LabelLarge.Style(ui.Text(c, item.Label), selected).TextColor(labelColor).SingleLine()
			})
		} else {
			label := ui.Box(c.Key(item.Label)).Absolute().Top(39).Left(0).
				Width(RailCollapsed).Height(LabelMedium.Line).Opacity(fade).Clip()
			label.Children(func() {
				LabelMedium.Style(ui.Text(c, item.Label), selected).TextColor(labelColor).
					TextAlign(ui.Center).SingleLine()
			})
		}
		if len(item.Hint) > 0 {
			at := ui.Box(c).Absolute().PassThrough()
			if expanded {
				at.Top(18).Right(railInset + 14)
			} else {
				at.Top(20).Left(RailCollapsed/2 + 6)
			}
			at.Children(func() { KeyBadge(c, item.Hint...) })
		}
	})
	return b.Clicked()
}

func abs32(x float32) float32 {
	if x < 0 {
		return -x
	}
	return x
}
