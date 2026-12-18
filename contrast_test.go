package evaui

import (
	"fmt"
	"image/color"
	"math"
	"testing"

	"fyne.io/fyne/v2"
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
				hlItem := NewTabItem("HIGHLIGHT", widget.NewLabel("C"))
				hlItem.Highlight = true
				hlItem.TrailingText = "3"

				tabs := NewTabs(
					NewTabHeading("SECTION", rc.role),
					NewTabItem("ACTIVE", widget.NewLabel("A")),
					NewTabItem("INACTIVE", widget.NewLabel("B")),
					hlItem,
				)
				tabs.SetRole(rc.role)
				r := tabs.bar.CreateRenderer().(*tabBarRenderer)
				r.Refresh()

				// Section heading (index 0)
				assertContrast(t, fmt.Sprintf("%s/Tabs/%s/heading", pal.name, rc.name),
					r.visuals[0].txt.Color, pal.p.Background, pal.p.Background, wcagAANormalText)

				// Active tab (index 1)
				assertContrast(t, fmt.Sprintf("%s/Tabs/%s/active", pal.name, rc.name),
					r.visuals[1].txt.Color, r.visuals[1].bg.FillColor, pal.p.Background, wcagAANormalText)

				// Unselected tab resting (index 2)
				assertContrast(t, fmt.Sprintf("%s/Tabs/%s/unselected", pal.name, rc.name),
					r.visuals[2].txt.Color, r.visuals[2].bg.FillColor, pal.p.Background, wcagAANormalText)

				// Highlighted inactive tab resting (index 3)
				assertContrast(t, fmt.Sprintf("%s/Tabs/%s/highlight", pal.name, rc.name),
					r.visuals[3].txt.Color, r.visuals[3].bg.FillColor, pal.p.Background, wcagAANormalText)

				// Unselected tab hovered (index 2)
				tabs.bar.hoveredIdx = 2
				r.Refresh()
				assertContrast(t, fmt.Sprintf("%s/Tabs/%s/hover", pal.name, rc.name),
					r.visuals[2].txt.Color, r.visuals[2].bg.FillColor, pal.p.Background, wcagAANormalText)

				// Highlighted tab hovered (index 3)
				tabs.bar.hoveredIdx = 3
				r.Refresh()
				assertContrast(t, fmt.Sprintf("%s/Tabs/%s/highlight-hover", pal.name, rc.name),
					r.visuals[3].txt.Color, r.visuals[3].bg.FillColor, pal.p.Background, wcagAANormalText)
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

func TestAccessibilityRoleThemedControlsContrast(t *testing.T) {
	for _, pal := range allPalettes {
		t.Run(pal.name, func(t *testing.T) {
			a := test.NewTempApp(t)
			a.Settings().SetTheme(NewTheme(pal.p))

			for _, rc := range allRoles {
				// 1. Role-themed ContextMenu (header + normal/checked/active rows)
				itemNormal := fyne.NewMenuItem("NORMAL", nil)
				itemChecked := fyne.NewMenuItem("CHECKED", nil)
				itemChecked.Checked = true
				rowNormal := newMenuRow(itemNormal, rc.role, true, false, nil, nil)
				rowChecked := newMenuRow(itemChecked, rc.role, true, false, nil, nil)
				panel := newMenuPanel("HEADER", rc.role, []fyne.CanvasObject{rowNormal, rowChecked}, []*menuRow{rowNormal, rowChecked})
				pr := panel.CreateRenderer().(*menuPanelRenderer)
				pr.Refresh()
				assertContrast(t, fmt.Sprintf("%s/Menu/%s/headerStart", pal.name, rc.name),
					pr.titleTxt.Color, pr.grad.StartColor, pal.p.Panel, wcagAANormalText)
				assertContrast(t, fmt.Sprintf("%s/Menu/%s/headerEnd", pal.name, rc.name),
					pr.titleTxt.Color, pr.grad.EndColor, pal.p.Panel, wcagAANormalText)

				rrNorm := rowNormal.CreateRenderer().(*menuRowRenderer)
				rrNorm.Refresh()
				assertContrast(t, fmt.Sprintf("%s/Menu/%s/rowNormal", pal.name, rc.name),
					rrNorm.txt.Color, rrNorm.bg.FillColor, pal.p.Panel, wcagAANormalText)
				rowNormal.setActive(true)
				rrNorm.Refresh()
				assertContrast(t, fmt.Sprintf("%s/Menu/%s/rowActive", pal.name, rc.name),
					rrNorm.txt.Color, rrNorm.bg.FillColor, pal.p.Panel, wcagAANormalText)

				rrChk := rowChecked.CreateRenderer().(*menuRowRenderer)
				rrChk.Refresh()
				assertContrast(t, fmt.Sprintf("%s/Menu/%s/rowChecked", pal.name, rc.name),
					rrChk.txt.Color, rrChk.bg.FillColor, pal.p.Panel, wcagAANormalText)

				// 2. Role-themed Select (trigger + option rows)
				sel := NewSelect([]string{"OPT A", "OPT B"}, nil)
				sel.Role = rc.role
				sel.Selected = "OPT A"
				sr := sel.CreateRenderer().(*selectRenderer)
				sr.Refresh()
				assertContrast(t, fmt.Sprintf("%s/Select/%s/rest", pal.name, rc.name),
					sr.txt.Color, sr.bg.FillColor, pal.p.Panel, wcagAANormalText)
				sel.hovered = true
				sr.Refresh()
				assertContrast(t, fmt.Sprintf("%s/Select/%s/hover", pal.name, rc.name),
					sr.txt.Color, sr.bg.FillColor, pal.p.Panel, wcagAANormalText)

				opt := newSelectOption("OPT A", rc.role, true, false, nil, nil)
				or := opt.CreateRenderer().(*selectOptionRenderer)
				or.Refresh()
				assertContrast(t, fmt.Sprintf("%s/SelectOpt/%s/selected", pal.name, rc.name),
					or.txt.Color, or.bg.FillColor, pal.p.Panel, wcagAANormalText)
				opt.setActive(true)
				or.Refresh()
				assertContrast(t, fmt.Sprintf("%s/SelectOpt/%s/active", pal.name, rc.name),
					or.txt.Color, or.bg.FillColor, pal.p.Panel, wcagAANormalText)

				// 3. Role-themed Checkbox
				cb := NewCheckbox("ENABLE", nil)
				cb.Role = rc.role
				cb.Checked = true
				cbr := cb.CreateRenderer().(*checkboxRenderer)
				cbr.Refresh()
				assertContrast(t, fmt.Sprintf("%s/Checkbox/%s/checked", pal.name, rc.name),
					cbr.labelTxt.Color, cbr.rowBg.FillColor, pal.p.Panel, wcagAANormalText)

				// 4. Role-themed RadioGroup
				rg := NewRadioGroup([]string{"ONE", "TWO"}, nil)
				rg.Role = rc.role
				rg.Selected = "ONE"
				rgr := rg.CreateRenderer().(*radioGroupRenderer)
				rgr.Refresh()
				assertContrast(t, fmt.Sprintf("%s/Radio/%s/selected", pal.name, rc.name),
					rgr.rows[0].labelTxt.Color, rgr.rows[0].rowBg.FillColor, pal.p.Panel, wcagAANormalText)

				// 5. Per-tab Role override on TabItem
				tabs := NewTabs(
					NewTabItemWithRole("TAB ROLE", rc.role, widget.NewLabel("Body")),
					NewTabItem("OTHER", widget.NewLabel("Other")),
				)
				tr := tabs.bar.CreateRenderer().(*tabBarRenderer)
				tr.Refresh()
				assertContrast(t, fmt.Sprintf("%s/TabItemRole/%s/active", pal.name, rc.name),
					tr.visuals[0].txt.Color, tr.visuals[0].bg.FillColor, pal.p.Background, wcagAANormalText)
			}
		})
	}
}
