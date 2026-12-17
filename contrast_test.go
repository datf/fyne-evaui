package evaui

import (
	"fmt"
	"image/color"
	"math"
	"testing"

	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/widget"
)

const (
	wcagAANormalText = 4.5
	wcagAALargeText  = 3.0
	disabledMinRatio = 2.0
)

// compositeOver blends a foreground NRGBA color over an opaque backdrop using
// standard Porter-Duff source-over alpha blending (matching Fyne/OpenGL rendering).
func compositeOver(fg, bg color.Color) color.NRGBA {
	f := color.NRGBAModel.Convert(fg).(color.NRGBA)
	b := color.NRGBAModel.Convert(bg).(color.NRGBA)
	a := float64(f.A) / 255.0
	inv := 1.0 - a
	return color.NRGBA{
		R: uint8(math.Round(float64(f.R)*a + float64(b.R)*inv)),
		G: uint8(math.Round(float64(f.G)*a + float64(b.G)*inv)),
		B: uint8(math.Round(float64(f.B)*a + float64(b.B)*inv)),
		A: 0xff,
	}
}

// relativeLuminance computes the WCAG 2.1 sRGB relative luminance (0.0 to 1.0).
func relativeLuminance(c color.NRGBA) float64 {
	linearize := func(v uint8) float64 {
		s := float64(v) / 255.0
		if s <= 0.04045 {
			return s / 12.92
		}
		return math.Pow((s+0.055)/1.055, 2.4)
	}
	return 0.2126*linearize(c.R) + 0.7152*linearize(c.G) + 0.0722*linearize(c.B)
}

// contrastRatio computes the WCAG 2.1 contrast ratio (1.0 to 21.0) of fg over bg,
// compositing translucent bg over surfaceBackdrop and translucent fg over the result.
func contrastRatio(fg, bg, surfaceBackdrop color.Color) float64 {
	opaqueBg := compositeOver(bg, surfaceBackdrop)
	opaqueFg := compositeOver(fg, opaqueBg)
	l1 := relativeLuminance(opaqueFg)
	l2 := relativeLuminance(opaqueBg)
	if l1 < l2 {
		l1, l2 = l2, l1
	}
	return (l1 + 0.05) / (l2 + 0.05)
}

func hexColor(c color.NRGBA) string {
	return fmt.Sprintf("#%02x%02x%02x", c.R, c.G, c.B)
}

func assertContrast(t *testing.T, label string, fg, bg, backdrop color.Color, minRatio float64) {
	t.Helper()
	got := contrastRatio(fg, bg, backdrop)
	if got < minRatio {
		oBg := compositeOver(bg, backdrop)
		oFg := compositeOver(fg, oBg)
		t.Errorf("%s: WCAG contrast %.2f:1 < %.2f:1 (fg=%s over composited bg=%s)",
			label, got, minRatio, hexColor(oFg), hexColor(oBg))
	}
}

var allPalettes = []struct {
	name string
	p    Palette
}{
	{"Original", PaletteOriginal},
	{"Modern", PaletteModern},
	{"Mono", PaletteMono},
}

var allRoles = []struct {
	name string
	role Role
}{
	{"Primary", RolePrimary},
	{"Secondary", RoleSecondary},
	{"Alternative", RoleAlternative},
	{"Alert", RoleAlert},
	{"Information", RoleInformation},
}

func TestAccessibilityButtonContrast(t *testing.T) {
	for _, pal := range allPalettes {
		t.Run(pal.name, func(t *testing.T) {
			a := test.NewTempApp(t)
			a.Settings().SetTheme(NewTheme(pal.p))

			// Test buttons placed on both Background and Panel surfaces.
			surfaces := []struct {
				name string
				col  color.NRGBA
			}{
				{"onBg", pal.p.Background},
				{"onPanel", pal.p.Panel},
			}

			for _, rc := range allRoles {
				for _, solid := range []bool{false, true} {
					styleName := "tinted"
					if solid {
						styleName = "solid"
					}

					var btn *Button
					if solid {
						btn = NewSolidButton("ACTION", rc.role, nil)
					} else {
						btn = NewButton("ACTION", rc.role, nil)
					}
					r := btn.CreateRenderer().(*buttonRenderer)

					checkState := func(state string, minRatio float64) {
						t.Helper()
						r.Refresh()
						for _, surf := range surfaces {
							assertContrast(
								t,
								fmt.Sprintf("%s/%s/%s/%s/%s", pal.name, rc.name, styleName, state, surf.name),
								r.txt.Color, r.bg.FillColor, surf.col, minRatio,
							)
						}
					}

					// 1. Resting
					checkState("rest", wcagAANormalText)

					// 2. Hovered
					btn.MouseIn(&desktop.MouseEvent{})
					checkState("hover", wcagAANormalText)
					btn.MouseOut()

					// 3. Pressed
					btn.MouseDown(&desktop.MouseEvent{})
					checkState("pressed", wcagAANormalText)
					btn.MouseUp(&desktop.MouseEvent{})

					// 4. Focused
					btn.FocusGained()
					checkState("focused", wcagAANormalText)
					btn.FocusLost()

					// 5. Disabled (exempt from 4.5:1 by WCAG 1.4.3, but assert visible legibility >= 2.0:1)
					btn.Disable()
					checkState("disabled", disabledMinRatio)
				}
			}
		})
	}
}

func TestAccessibilityPanelTitleGradientContrast(t *testing.T) {
	for _, pal := range allPalettes {
		t.Run(pal.name, func(t *testing.T) {
			a := test.NewTempApp(t)
			a.Settings().SetTheme(NewTheme(pal.p))

			for _, rc := range allRoles {
				p := NewPanel("DIRECTIVE // HEADER", rc.role, widget.NewLabel("BODY"))
				r := p.CreateRenderer().(*panelRenderer)
				r.Refresh()

				startCol := r.grad.StartColor
				endCol := r.grad.EndColor
				midCol := blendColor(startCol, endCol, 0.5)

				assertContrast(t, fmt.Sprintf("%s/Panel/%s/gradStart", pal.name, rc.name),
					r.title.Color, startCol, pal.p.Panel, wcagAANormalText)
				assertContrast(t, fmt.Sprintf("%s/Panel/%s/gradMid", pal.name, rc.name),
					r.title.Color, midCol, pal.p.Panel, wcagAANormalText)
				assertContrast(t, fmt.Sprintf("%s/Panel/%s/gradEnd", pal.name, rc.name),
					r.title.Color, endCol, pal.p.Panel, wcagAANormalText)
			}
		})
	}
}

func TestAccessibilityDialogContrast(t *testing.T) {
	for _, pal := range allPalettes {
		t.Run(pal.name, func(t *testing.T) {
			a := test.NewTempApp(t)
			a.Settings().SetTheme(NewTheme(pal.p))

			for _, rc := range allRoles {
				dlg := NewDialog("DIALOG TITLE", rc.role, widget.NewLabel("Body"))
				dlg.Eyebrow = "EYEBROW // 01"
				frame := newDialogFrame(dlg)
				r := frame.CreateRenderer().(*dialogFrameRenderer)
				r.Refresh()

				assertContrast(t, fmt.Sprintf("%s/Dialog/%s/title", pal.name, rc.name),
					r.title.Color, r.bg.FillColor, pal.p.Background, wcagAANormalText)
				assertContrast(t, fmt.Sprintf("%s/Dialog/%s/eyebrow", pal.name, rc.name),
					r.eyebrow.Color, r.bg.FillColor, pal.p.Background, wcagAANormalText)
			}
		})
	}
}

func TestAccessibilityTabsContrast(t *testing.T) {
	for _, pal := range allPalettes {
		t.Run(pal.name, func(t *testing.T) {
			a := test.NewTempApp(t)
			a.Settings().SetTheme(NewTheme(pal.p))

			for _, rc := range allRoles {
				tabs := NewTabs(
					NewTabItem("ACTIVE", widget.NewLabel("A")),
					NewTabItem("INACTIVE", widget.NewLabel("B")),
				)
				tabs.SetRole(rc.role)
				r := tabs.bar.CreateRenderer().(*tabBarRenderer)
				r.Refresh()

				// Active tab (index 0)
				assertContrast(t, fmt.Sprintf("%s/Tabs/%s/active", pal.name, rc.name),
					r.visuals[0].txt.Color, r.visuals[0].bg.FillColor, pal.p.Background, wcagAANormalText)

				// Unselected tab resting (index 1)
				assertContrast(t, fmt.Sprintf("%s/Tabs/%s/unselected", pal.name, rc.name),
					r.visuals[1].txt.Color, r.visuals[1].bg.FillColor, pal.p.Background, wcagAANormalText)

				// Unselected tab hovered (index 1)
				tabs.bar.hoveredIdx = 1
				r.Refresh()
				assertContrast(t, fmt.Sprintf("%s/Tabs/%s/hover", pal.name, rc.name),
					r.visuals[1].txt.Color, r.visuals[1].bg.FillColor, pal.p.Background, wcagAANormalText)
			}
		})
	}
}

func TestAccessibilitySegmentedControlContrast(t *testing.T) {
	for _, pal := range allPalettes {
		t.Run(pal.name, func(t *testing.T) {
			a := test.NewTempApp(t)
			a.Settings().SetTheme(NewTheme(pal.p))

			for _, rc := range allRoles {
				sc := NewSegmentedControlWithOptions([]SegmentOption{
					{Label: "ACTIVE", Role: rc.role},
					{Label: "IDLE", Role: rc.role},
					{Label: "LOCKED", Role: rc.role, Disabled: true},
				}, nil)
				sc.SetSelected("ACTIVE")
				r := sc.CreateRenderer().(*segmentedRenderer)
				r.Refresh()

				// Selected segment
				assertContrast(t, fmt.Sprintf("%s/Segmented/%s/selected", pal.name, rc.name),
					r.segments[0].txt.Color, r.segments[0].bg.FillColor, pal.p.Background, wcagAANormalText)

				// Unselected segment resting
				assertContrast(t, fmt.Sprintf("%s/Segmented/%s/unselected", pal.name, rc.name),
					r.segments[1].txt.Color, r.segments[1].bg.FillColor, pal.p.Background, wcagAANormalText)

				// Unselected segment hovered
				sc.hoveredIdx = 1
				r.Refresh()
				assertContrast(t, fmt.Sprintf("%s/Segmented/%s/hover", pal.name, rc.name),
					r.segments[1].txt.Color, r.segments[1].bg.FillColor, pal.p.Background, wcagAANormalText)

				// Unselected segment pressed
				sc.hoveredIdx = -1
				sc.pressedIdx = 1
				r.Refresh()
				assertContrast(t, fmt.Sprintf("%s/Segmented/%s/pressed", pal.name, rc.name),
					r.segments[1].txt.Color, r.segments[1].bg.FillColor, pal.p.Background, wcagAANormalText)

				// Disabled segment legibility
				assertContrast(t, fmt.Sprintf("%s/Segmented/%s/disabled", pal.name, rc.name),
					r.segments[2].txt.Color, r.segments[2].bg.FillColor, pal.p.Background, disabledMinRatio)
			}
		})
	}
}

func TestAccessibilityAlertAndBadgeContrast(t *testing.T) {
	alertVariants := []struct {
		name string
		v    AlertVariant
	}{
		{"Warning", AlertWarning},
		{"Nominal", AlertNominal},
		{"Alternative", AlertAlternative},
		{"Danger", AlertDanger},
		{"Info", AlertInfo},
	}

	badgeVariants := []struct {
		name string
		v    BadgeVariant
	}{
		{"Amber", BadgeAmber},
		{"Blue", BadgeBlue},
		{"Mint", BadgeMint},
		{"Emergency", BadgeEmergency},
		{"RedPlate", BadgeRedPlate},
		{"Monolith", BadgeMonolith},
	}

	for _, pal := range allPalettes {
		t.Run(pal.name, func(t *testing.T) {
			a := test.NewTempApp(t)
			a.Settings().SetTheme(NewTheme(pal.p))

			for _, av := range alertVariants {
				al := NewAlert(av.v, "ALERT HEADING", "Body message copy for accessibility check.")
				al.Tag = "TAG // 01"
				r := al.CreateRenderer().(*alertRenderer)
				r.Refresh()

				assertContrast(t, fmt.Sprintf("%s/Alert/%s/title", pal.name, av.name),
					r.titleTexts[0].Color, r.bg.FillColor, pal.p.Background, wcagAANormalText)
				assertContrast(t, fmt.Sprintf("%s/Alert/%s/body", pal.name, av.name),
					r.msgTexts[0].Color, r.bg.FillColor, pal.p.Background, wcagAANormalText)
				// Tag is uppercase small eyebrow with 80% alpha; assert >= 3.0:1 large/UI contrast.
				assertContrast(t, fmt.Sprintf("%s/Alert/%s/tag", pal.name, av.name),
					r.tagTxt.Color, r.bg.FillColor, pal.p.Background, wcagAALargeText)
			}

			for _, bv := range badgeVariants {
				b := NewBadge("STATUS", bv.v)
				b.OnTapped = func() {}
				r := b.CreateRenderer().(*badgeRenderer)
				r.Refresh()

				assertContrast(t, fmt.Sprintf("%s/Badge/%s/rest", pal.name, bv.name),
					r.txt.Color, r.fillColor, pal.p.Panel, wcagAANormalText)

				b.MouseIn(&desktop.MouseEvent{})
				r.Refresh()
				assertContrast(t, fmt.Sprintf("%s/Badge/%s/hover", pal.name, bv.name),
					r.txt.Color, r.fillColor, pal.p.Panel, wcagAANormalText)
			}
		})
	}
}
