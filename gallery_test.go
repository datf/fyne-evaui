package evaui_test

import (
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/driver/software"
	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/widget"

	evaui "github.com/datf/fyne-evaui"
	"github.com/datf/fyne-evaui/fonts/barlow"
)

func toNRGBA(c color.Color) color.NRGBA {
	return color.NRGBAModel.Convert(c).(color.NRGBA)
}

func TestButtonTapAndDisable(t *testing.T) {
	a := test.NewTempApp(t)
	a.Settings().SetTheme(evaui.NewTheme(evaui.PaletteOriginal))

	taps := 0
	btn := evaui.NewButton("EXECUTE", evaui.RoleAlert, func() { taps++ })

	test.Tap(btn)
	if taps != 1 {
		t.Fatalf("expected 1 tap, got %d", taps)
	}

	btn.Disable()
	test.Tap(btn)
	if taps != 1 {
		t.Fatalf("disabled button should not fire OnTapped, got %d", taps)
	}

	// Hovering a disabled button must not alter its darker-gray disabled styling or bold weight.
	w := test.NewWindow(btn)
	defer w.Close()
	r := btn.CreateRenderer()
	objs := r.Objects()
	txt := objs[1].(*canvas.Text)
	if !txt.TextStyle.Bold {
		t.Fatalf("disabled button text must remain bold")
	}
	wantDisabled := evaui.PaletteOriginal.Disabled
	if got := toNRGBA(txt.Color); got != wantDisabled {
		t.Fatalf("disabled button text color = %#v, want %#v", got, wantDisabled)
	}
	btn.MouseIn(&desktop.MouseEvent{})
	r.Refresh()
	if got := toNRGBA(txt.Color); got != wantDisabled {
		t.Fatalf("disabled button should ignore hover: got %#v, want %#v", got, wantDisabled)
	}
}

func TestRoleColorMapping(t *testing.T) {
	palettes := []struct {
		name string
		p    evaui.Palette
	}{
		{"original", evaui.PaletteOriginal},
		{"modern", evaui.PaletteModern},
		{"mono", evaui.PaletteMono},
	}

	for _, tc := range palettes {
		t.Run(tc.name, func(t *testing.T) {
			th := evaui.NewTheme(tc.p)
			cases := []struct {
				role evaui.Role
				want color.NRGBA
			}{
				{evaui.RolePrimary, tc.p.Amber},
				{evaui.RoleSecondary, tc.p.Mint},
				{evaui.RoleAlternative, tc.p.Blue},
				{evaui.RoleAlert, tc.p.Alert},
				{evaui.RoleInformation, tc.p.Info},
			}
			for _, c := range cases {
				if got := toNRGBA(evaui.RoleColor(th, c.role)); got != c.want {
					t.Errorf("RoleColor(%v) = %#v, want %#v", c.role, got, c.want)
				}
			}
		})
	}
}

func TestButtonRoleVisuals(t *testing.T) {
	a := test.NewTempApp(t)
	a.Settings().SetTheme(evaui.NewTheme(evaui.PaletteOriginal))

	checkBtn := func(role evaui.Role, solid bool, wantAccent color.NRGBA) {
		t.Helper()
		var b *evaui.Button
		if solid {
			b = evaui.NewSolidButton("ACTION", role, nil)
		} else {
			b = evaui.NewButton("ACTION", role, nil)
		}
		r := b.CreateRenderer()
		bg := r.Objects()[0].(*canvas.Rectangle)
		txt := r.Objects()[1].(*canvas.Text)

		if toNRGBA(bg.StrokeColor) != wantAccent {
			t.Errorf("role %v solid=%v border = %#v, want %#v", role, solid, toNRGBA(bg.StrokeColor), wantAccent)
		}
		if solid {
			if toNRGBA(bg.FillColor) != wantAccent {
				t.Errorf("solid role %v fill = %#v, want %#v", role, toNRGBA(bg.FillColor), wantAccent)
			}
			if toNRGBA(txt.Color) != evaui.PaletteOriginal.Background {
				t.Errorf("solid role %v fg = %#v, want black %#v", role, toNRGBA(txt.Color), evaui.PaletteOriginal.Background)
			}
			// Hover brightens the solid fill toward white with a white border while keeping black text for WCAG AA contrast.
			b.MouseIn(&desktop.MouseEvent{})
			r.Refresh()
			white := color.NRGBA{R: 0xff, G: 0xff, B: 0xff, A: 0xff}
			if toNRGBA(bg.StrokeColor) != white {
				t.Errorf("solid role %v hover border = %#v, want white %#v", role, toNRGBA(bg.StrokeColor), white)
			}
			if toNRGBA(txt.Color) != evaui.PaletteOriginal.Background {
				t.Errorf("solid role %v hover fg = %#v, want black %#v", role, toNRGBA(txt.Color), evaui.PaletteOriginal.Background)
			}
		} else {
			if toNRGBA(txt.Color) != wantAccent {
				t.Errorf("tinted role %v fg = %#v, want %#v", role, toNRGBA(txt.Color), wantAccent)
			}
			if toNRGBA(bg.FillColor).A == 0xff {
				t.Errorf("tinted role %v fill should be translucent over black, got opaque %#v", role, toNRGBA(bg.FillColor))
			}
		}
	}

	roles := []struct {
		role   evaui.Role
		accent color.NRGBA
	}{
		{evaui.RolePrimary, evaui.PaletteOriginal.Amber},
		{evaui.RoleSecondary, evaui.PaletteOriginal.Mint},
		{evaui.RoleAlternative, evaui.PaletteOriginal.Blue},
		{evaui.RoleAlert, evaui.PaletteOriginal.Alert},
		{evaui.RoleInformation, evaui.PaletteOriginal.Info},
	}
	for _, rc := range roles {
		checkBtn(rc.role, false, rc.accent)
		checkBtn(rc.role, true, rc.accent)
	}
}

func TestConfirmDialogAlertButtons(t *testing.T) {
	a := test.NewTempApp(t)
	a.Settings().SetTheme(evaui.NewTheme(evaui.PaletteOriginal))

	dlg := evaui.NewConfirmDialog("TERMINATE", "Confirm?", "SEVER POWER", "STAND DOWN", evaui.RoleAlert, nil)
	if len(dlg.Actions) != 2 {
		t.Fatalf("expected 2 actions, got %d", len(dlg.Actions))
	}
	standDown := dlg.Actions[0].(*evaui.Button)
	severPower := dlg.Actions[1].(*evaui.Button)

	if standDown.Role != evaui.RoleAlert || standDown.Solid {
		t.Errorf("stand down should be tinted RoleAlert (red on black), got role=%v solid=%v", standDown.Role, standDown.Solid)
	}
	if severPower.Role != evaui.RoleAlert || !severPower.Solid {
		t.Errorf("sever power should be solid RoleAlert (black on red), got role=%v solid=%v", severPower.Role, severPower.Solid)
	}
}

func TestBadgeLeftCornerClipsFlushImage(t *testing.T) {
	a := test.NewTempApp(t)
	a.Settings().SetTheme(evaui.NewTheme(evaui.PaletteOriginal))

	src := image.NewNRGBA(image.Rect(0, 0, 24, 24))
	for y := 0; y < 24; y++ {
		for x := 0; x < 24; x++ {
			src.SetNRGBA(x, y, color.NRGBA{R: 0x5e, G: 0xe3, B: 0x9b, A: 0xff})
		}
	}

	b := evaui.NewBadge("UNIT-01", evaui.BadgeAmber)
	b.Image = src
	b.CutCorners = evaui.CornerTopLeft | evaui.CornerBottomLeft

	r := b.CreateRenderer()
	sz := r.MinSize()
	r.Layout(sz)

	iconObj := r.Objects()[1].(*canvas.Image)
	if iconObj.Position().X != 1 {
		t.Fatalf("badge image should touch leftmost border (x=1), got x=%v", iconObj.Position().X)
	}
	if iconObj.Image == nil {
		t.Fatalf("expected clipped image on badge")
	}
	ib := iconObj.Image.Bounds()
	// Top-left and bottom-left corners of the clipped image must be transparent, while center stays opaque.
	if _, _, _, aTL := iconObj.Image.At(ib.Min.X, ib.Min.Y).RGBA(); aTL != 0 {
		t.Errorf("top-left pixel should be clipped transparent, got alpha=%d", aTL)
	}
	if _, _, _, aBL := iconObj.Image.At(ib.Min.X, ib.Max.Y-1).RGBA(); aBL != 0 {
		t.Errorf("bottom-left pixel should be clipped transparent, got alpha=%d", aBL)
	}
	if _, _, _, aMid := iconObj.Image.At(ib.Min.X+ib.Dx()/2, ib.Min.Y+ib.Dy()/2).RGBA(); aMid == 0 {
		t.Errorf("center pixel of clipped image should remain opaque")
	}
}

func TestPanelRoles(t *testing.T) {
	a := test.NewTempApp(t)
	a.Settings().SetTheme(evaui.NewTheme(evaui.PaletteOriginal))

	cases := []struct {
		role evaui.Role
		want color.NRGBA
	}{
		{evaui.RolePrimary, evaui.PaletteOriginal.Amber},
		{evaui.RoleSecondary, evaui.PaletteOriginal.Mint},
		{evaui.RoleAlternative, evaui.PaletteOriginal.Blue},
		{evaui.RoleAlert, evaui.PaletteOriginal.Alert},
		{evaui.RoleInformation, evaui.PaletteOriginal.Info},
	}

	for _, tc := range cases {
		p := evaui.NewPanel("TITLE", tc.role, widget.NewLabel("BODY"))
		r := p.CreateRenderer()
		bg := r.Objects()[0].(*canvas.Rectangle)
		title := r.Objects()[2].(*canvas.Text)
		if !title.TextStyle.Bold {
			t.Errorf("panel role %v title must be bold", tc.role)
		}
		if got := toNRGBA(bg.StrokeColor); got != tc.want {
			t.Errorf("panel role %v border = %#v, want %#v", tc.role, got, tc.want)
		}
		if got := toNRGBA(title.Color); got != tc.want {
			t.Errorf("panel role %v title = %#v, want %#v", tc.role, got, tc.want)
		}
	}
}

func TestGalleryScreenshots(t *testing.T) {
	fonts := barlow.FontSet()

	// 1. Full color-scheme showcases across all three built-in palettes.
	paletteCases := []struct {
		name    string
		palette evaui.Palette
		file    string
	}{
		{"original", evaui.PaletteOriginal, "gallery_original.png"},
		{"modern", evaui.PaletteModern, "gallery_modern.png"},
		{"mono", evaui.PaletteMono, "gallery_mono.png"},
	}

	for _, tc := range paletteCases {
		t.Run("palette_"+tc.name, func(t *testing.T) {
			a := test.NewTempApp(t)
			a.Settings().SetTheme(evaui.NewTheme(tc.palette).WithFonts(fonts))

			w := test.NewWindow(buildPaletteShowcase())
			defer w.Close()

			if wc, ok := w.Canvas().(software.WindowlessCanvas); ok {
				wc.SetScale(2)
			}
			w.Resize(fyne.NewSize(920, 620))

			captureOrAssert(t, w.Canvas().Capture(), tc.file)
		})
	}

	// 2. Per-component showcase sheets (rendered in PaletteOriginal with Barlow Condensed).
	componentCases := []struct {
		name  string
		file  string
		size  fyne.Size
		build func() fyne.CanvasObject
	}{
		{"inputs_toggles", "components_inputs_toggles.png", fyne.NewSize(920, 560), buildInputsTogglesShowcase},
		{"meters_alerts", "components_meters_alerts.png", fyne.NewSize(920, 740), buildMetersAlertsShowcase},
		{"cards_badges", "components_cards_badges.png", fyne.NewSize(920, 580), buildCardsBadgesShowcase},
	}

	for _, tc := range componentCases {
		t.Run("components_"+tc.name, func(t *testing.T) {
			a := test.NewTempApp(t)
			a.Settings().SetTheme(evaui.NewTheme(evaui.PaletteOriginal).WithFonts(fonts))

			w := test.NewWindow(tc.build())
			defer w.Close()

			if wc, ok := w.Canvas().(software.WindowlessCanvas); ok {
				wc.SetScale(2)
			}
			w.Resize(tc.size)

			captureOrAssert(t, w.Canvas().Capture(), tc.file)
		})
	}

	// 3. Modal dialogs showcase (Blue Settings dialog with Cancel / Apply / Save).
	t.Run("components_dialog", func(t *testing.T) {
		a := test.NewTempApp(t)
		a.Settings().SetTheme(evaui.NewTheme(evaui.PaletteOriginal).WithFonts(fonts))

		w := test.NewWindow(buildPaletteShowcase())
		defer w.Close()

		if wc, ok := w.Canvas().(software.WindowlessCanvas); ok {
			wc.SetScale(2)
		}
		w.Resize(fyne.NewSize(920, 540))

		nameEntry := widget.NewEntry()
		nameEntry.SetText("KESTREL-04")
		modeSelect := evaui.NewSelect([]string{"LCL SYNC // STANDARD", "DUMMY PLUG // OVERRIDE"}, nil)
		modeSelect.SetSelected("LCL SYNC // STANDARD")

		dlg := evaui.NewDialog(
			"SIGNALING & PLUG SETTINGS",
			evaui.RoleAlternative,
			container.NewVBox(
				widget.NewLabel("DESIGNATION CODE"),
				nameEntry,
				widget.NewLabel("OPERATION PROFILE"),
				modeSelect,
			),
			evaui.NewButton("CANCEL", evaui.RoleAlert, nil),
			evaui.NewButton("APPLY", evaui.RolePrimary, nil),
			evaui.NewSolidButton("SAVE", evaui.RolePrimary, nil),
		)
		dlg.Eyebrow = "SETTINGS // 16"
		dlg.Subtitle = "Cancel discards changes (Red/Black), Apply commits in place (Amber/Black), Save commits and exits (Black/Amber)."
		dlg.MinWidth = 520
		dlg.Show(w.Canvas())

		captureOrAssert(t, w.Canvas().Capture(), "components_dialog.png")
	})
}

func makeDemoAvatar(primary, accent color.NRGBA) image.Image {
	img := image.NewNRGBA(image.Rect(0, 0, 28, 28))
	for y := 0; y < 28; y++ {
		for x := 0; x < 28; x++ {
			c := primary
			if (x+y)%6 == 0 || (x >= 8 && x <= 19 && y >= 7 && y <= 20 && (x == 8 || x == 19 || y == 7 || y == 20)) {
				c = accent
			}
			img.SetNRGBA(x, y, c)
		}
	}
	return img
}

func buildPaletteShowcase() fyne.CanvasObject {
	disabledBtn := evaui.NewSolidButton("LOCKED", evaui.RolePrimary, nil)
	disabledBtn.Disable()

	solidRow := container.NewHBox(
		evaui.NewSolidButton("SAVE", evaui.RolePrimary, nil),
		evaui.NewSolidButton("ENABLE MIC", evaui.RoleSecondary, nil),
		evaui.NewSolidButton("IMPORT SEED", evaui.RoleAlternative, nil),
		evaui.NewSolidButton("HANG UP", evaui.RoleAlert, nil),
		disabledBtn,
	)

	tintedRow := container.NewHBox(
		evaui.NewButton("APPLY", evaui.RolePrimary, nil),
		evaui.NewButton("SETTINGS", evaui.RoleSecondary, nil),
		evaui.NewButton("SYNC DEVICE", evaui.RoleAlternative, nil),
		evaui.NewButton("CANCEL", evaui.RoleAlert, nil),
		evaui.NewButton("INFO", evaui.RoleInformation, nil),
	)

	seg := evaui.NewSegmentedControl([]string{"ORIGINAL", "MODERN", "MONO"}, evaui.RoleInformation, nil)
	seg.SetSelected("ORIGINAL")

	roleSeg := evaui.NewSegmentedControlWithOptions([]evaui.SegmentOption{
		{Label: "NOMINAL", Role: evaui.RoleSecondary},
		{Label: "DIRECTIVE", Role: evaui.RolePrimary},
		{Label: "ALT ROUTE", Role: evaui.RoleAlternative},
		{Label: "CRITICAL", Role: evaui.RoleAlert},
		{Label: "LOCKED", Role: evaui.RolePrimary, Disabled: true},
	}, nil)
	roleSeg.EqualWidth = true
	roleSeg.SetSelected("DIRECTIVE")

	wrappedLabel := func(s string) *widget.Label {
		l := widget.NewLabel(s)
		l.Wrapping = fyne.TextWrapWord
		return l
	}

	rolePanels := container.NewGridWithColumns(2,
		evaui.NewPanel("PRIMARY // DIRECT MISSION", evaui.RolePrimary, wrappedLabel("Solid SAVE / tinted APPLY — direct mission action.")),
		evaui.NewPanel("SECONDARY // OPTIONAL HELPER", evaui.RoleSecondary, wrappedLabel("Solid ENABLE MIC / tinted SETTINGS — helper action.")),
		evaui.NewPanel("ALTERNATIVE // ANOTHER CHOICE", evaui.RoleAlternative, wrappedLabel("Solid IMPORT SEED / tinted SYNC — alternate path.")),
		evaui.NewPanel("ALERT // BLOCKING OR EXIT", evaui.RoleAlert, wrappedLabel("Solid HANG UP / tinted STAND DOWN — opposing action.")),
	)

	tabs := evaui.NewTabs(
		evaui.NewTabItem("01 // ROLES", container.NewVBox(
			evaui.NewPanel("BUTTON ROLES (SOLID INVERTED & TINTED ON BLACK)", evaui.RolePrimary, container.NewVBox(solidRow, tintedRow)),
			rolePanels,
			evaui.NewPanel("INFORMATION // DISPLAY & SEGMENTED CONTROLS", evaui.RoleInformation, container.NewVBox(seg, roleSeg)),
		)),
		evaui.NewTabItem("02 // INPUTS", widget.NewLabel("Unselected tab renders grey on black.")),
		evaui.NewTabItem("03 // METERS", widget.NewLabel("Hover raises FG to white with white-alpha BG.")),
		evaui.NewTabItem("04 // CARDS", widget.NewLabel("Brutalist edge-to-edge layout.")),
	)
	tabs.SetTabLocation(evaui.TabLocationLeading)

	return tabs
}

func buildInputsTogglesShowcase() fyne.CanvasObject {
	entry := widget.NewEntry()
	entry.SetText("PATTERN BLUE // 380M")
	inputRow := container.NewBorder(
		nil, nil, nil,
		evaui.NewButton("CLR", evaui.RoleAlert, nil),
		entry,
	)

	unitSelect := evaui.NewSelect([]string{"UNIT KESTREL-04 · ACTIVE", "UNIT EVA-01 · STANDBY"}, nil)
	unitSelect.SetSelected("UNIT KESTREL-04 · ACTIVE")

	cb1 := evaui.NewCheckbox("LCL Pressurization (99.998%)", nil)
	cb1.SubLabel = "STAGE 01"
	cb1.Checked = true
	cb2 := evaui.NewCheckbox("A10 Nerve Synapse Bridge", nil)
	cb2.SubLabel = "STAGE 02"
	cb2.Checked = true
	cb3 := evaui.NewCheckbox("External Umbilical Cable Lock", nil)
	cb3.SubLabel = "STAGE 03"
	cbLocked := evaui.NewCheckbox("Magi Override Lock", nil)
	cbLocked.SubLabel = "LOCKED"
	cbLocked.Checked = true
	cbLocked.Disable()

	routeRadio := evaui.NewRadioGroupWithOptions([]evaui.RadioOption{
		{Label: "DIRECT P2P (WEBRTC)", Value: "webrtc", SubLabel: "PRIMARY"},
		{Label: "WEBSOCKET RELAY", Value: "relay", SubLabel: "FALLBACK"},
		{Label: "DUMMY PLUG OVERRIDE", Value: "dummy", SubLabel: "LOCKED", Disabled: true},
	}, nil)
	routeRadio.SetSelected("webrtc")

	swPrimary := evaui.NewSwitch("TERMINAL BULKHEAD SEAL", nil)
	swPrimary.SubLabel = "PRIMARY (AMBER)"
	swPrimary.Role = evaui.RolePrimary
	swPrimary.Checked = true

	swSecondary := evaui.NewSwitch("RESTRAINT PYLON LOCKS", nil)
	swSecondary.SubLabel = "SECONDARY (MINT)"
	swSecondary.Role = evaui.RoleSecondary
	swSecondary.Checked = true

	swAlt := evaui.NewSwitch("MULTI-DEVICE SEED SYNC", nil)
	swAlt.SubLabel = "ALTERNATIVE (BLUE)"
	swAlt.Role = evaui.RoleAlternative
	swAlt.Checked = true

	swAlert := evaui.NewSwitch("DUMMY PLUG OVERRIDE", nil)
	swAlert.SubLabel = "ALERT (RED)"
	swAlert.Role = evaui.RoleAlert
	swAlert.Checked = true

	swLocked := evaui.NewSwitch("INTERNAL BATTERY RESERVE", nil)
	swLocked.Checked = true
	swLocked.Disable()

	leftCol := container.NewBorder(
		evaui.NewPanel("ENTRY & SELECT", evaui.RolePrimary, container.NewVBox(inputRow, unitSelect)),
		nil, nil, nil,
		evaui.NewPanel("CHECKBOXES", evaui.RoleSecondary, container.NewVBox(cb1, cb2, cb3, cbLocked)),
	)
	rightCol := container.NewBorder(
		evaui.NewPanel("RADIO GROUP", evaui.RoleAlternative, routeRadio),
		nil, nil, nil,
		evaui.NewPanel("SWITCHES (ALL ROLES + DISABLED)", evaui.RolePrimary, container.NewVBox(swPrimary, swSecondary, swAlt, swAlert, swLocked)),
	)

	return container.NewGridWithColumns(2, leftCol, rightCol)
}

func buildMetersAlertsShowcase() fyne.CanvasObject {
	cpuMeter := evaui.NewMeter(72)
	cpuMeter.Label = "KESTREL-04 // CPU LOAD"
	cpuMeter.ShowValue = true
	cpuMeter.Segments = 10
	cpuMeter.Ticks = 10
	cpuMeter.Thickness = evaui.MeterLarge
	cpuMeter.Box = true
	cpuMeter.SetThresholds(50, 80, 20)

	syncMeter := evaui.NewMeter(38)
	syncMeter.Label = "A10 NEURAL LINK (NOMINAL)"
	syncMeter.ShowValue = true
	syncMeter.Segments = 8
	syncMeter.Tone = evaui.MeterToneMint

	dangerMeter := evaui.NewMeter(92)
	dangerMeter.Label = "THERMAL LIMIT (CRITICAL)"
	dangerMeter.ShowValue = true
	dangerMeter.Segments = 10
	dangerMeter.Tone = evaui.MeterToneAlert

	nominalAlert := evaui.NewAlert(evaui.AlertNominal, "EXTERNAL UMBILICAL NOMINAL", "Main energy supply synchronized at 99.998% LCL purity.")
	nominalAlert.Tag = "SECONDARY // NOMINAL"

	warningAlert := evaui.NewAlert(evaui.AlertWarning, "PRIMARY DIRECTIVE ACTIVE", "Elevate A.T. Field phase scanners across Sector 07.")
	warningAlert.Tag = "PRIMARY // CAUTION"

	altAlert := evaui.NewAlert(evaui.AlertAlternative, "ALTERNATIVE ROUTE: DEVICE SYNC", "Import a recovery seed or pair another device to restore channel keys.")
	altAlert.Tag = "ALTERNATIVE // ROUTE"

	dangerAlert := evaui.NewAlert(evaui.AlertDanger, "EMERGENCY · INTERNAL BATTERY ONLY", "Umbilical conduit severed. Active operational limit 04:58 remaining.")
	dangerAlert.Tag = "ALERT // DANGER"

	infoAlert := evaui.NewAlert(evaui.AlertInfo, "INFORMATIONAL TELEMETRY", "Direct peer-to-peer WebRTC transport negotiated over signaling endpoint.")
	infoAlert.Tag = "INFORMATION // LOG"

	return container.NewBorder(
		evaui.NewPanel("SEGMENTED & THRESHOLD METERS", evaui.RolePrimary, container.NewVBox(cpuMeter, syncMeter, dangerMeter)),
		dangerAlert,
		nil, nil,
		container.NewGridWithRows(2,
			container.NewGridWithColumns(2, nominalAlert, warningAlert),
			container.NewGridWithColumns(2, altAlert, infoAlert),
		),
	)
}

func buildCardsBadgesShowcase() fyne.CanvasObject {
	c1 := evaui.NewCard("0x9A4F...C81E", "DF", "SPEAKING")
	c1.SetTone(evaui.CardToneSpeaking)
	c2 := evaui.NewCard("COUNCIL // 01", "01", "SOUND ONLY")
	c2.SetTone(evaui.CardToneDefault)
	c3 := evaui.NewCard("UNIT // 02", "02", "PINNED // AUDIO")
	c3.SetTone(evaui.CardToneAmber)
	c4 := evaui.NewCard("0xE7C0...19AA", "K4", "MUTED")
	c4.SetTone(evaui.CardToneMuted)

	cardGrid := container.NewGridWithColumns(4, c1, c2, c3, c4)

	evaAvatar := makeDemoAvatar(
		color.NRGBA{R: 0x3b, G: 0x1e, B: 0x54, A: 0xff},
		color.NRGBA{R: 0x5e, G: 0xe3, B: 0x9b, A: 0xff},
	)
	blueAvatar := makeDemoAvatar(
		color.NRGBA{R: 0x10, G: 0x26, B: 0x4a, A: 0xff},
		color.NRGBA{R: 0x4c, G: 0x96, B: 0xff, A: 0xff},
	)

	variantsRow := container.NewHBox(
		evaui.NewBadge("PRIORITY: AAA", evaui.BadgeAmber),
		evaui.NewBadge("PATTERN: BLUE", evaui.BadgeBlue),
		evaui.NewBadge("NOMINAL", evaui.BadgeMint),
		evaui.NewBadge("APPROACHING LIMITS", evaui.BadgeEmergency),
		evaui.NewBadge("REFUSED", evaui.BadgeRedPlate),
		evaui.NewBadge("SOUND ONLY", evaui.BadgeMonolith),
	)

	b1 := evaui.NewBadge("EVA // TL + BR CUT", evaui.BadgeAmber)
	b1.Image = evaAvatar
	b1.CutCorners = evaui.CornerTopLeft | evaui.CornerBottomRight

	b2 := evaui.NewBadge("KESTREL-04 // ALL CUT", evaui.BadgeBlue)
	b2.Image = blueAvatar
	b2.CutCorners = evaui.CornerAll

	b3 := evaui.NewBadge("SIGNAL // TR CUT", evaui.BadgeMint)
	b3.Image = evaAvatar
	b3.CutCorners = evaui.CornerTopRight

	avatarRow := container.NewHBox(b1, b2, b3)

	return container.NewBorder(
		nil,
		evaui.NewPanel("CHAMFERED BADGES & FLUSH CLIPPED AVATARS", evaui.RoleInformation, container.NewVBox(variantsRow, avatarRow)),
		nil, nil,
		evaui.NewPanel("VOICE MONOLITH CARDS", evaui.RoleSecondary, cardGrid),
	)
}

const screenshotDir = "screenshots"

func captureOrAssert(t *testing.T, img image.Image, name string) {
	t.Helper()

	if img.Bounds().Empty() {
		t.Fatal("captured empty image")
	}

	goldenPath := filepath.Join(screenshotDir, name)
	if os.Getenv("UPDATE_SCREENSHOTS") == "1" {
		if err := os.MkdirAll(screenshotDir, 0o755); err != nil {
			t.Fatal(err)
		}
		f, err := os.Create(goldenPath)
		if err != nil {
			t.Fatal(err)
		}
		defer f.Close()
		if err := png.Encode(f, img); err != nil {
			t.Fatal(err)
		}
		t.Logf("wrote %s (%dx%d)", goldenPath, img.Bounds().Dx(), img.Bounds().Dy())
		return
	}

	f, err := os.Open(goldenPath)
	if os.IsNotExist(err) {
		t.Logf("baseline %s not found; run UPDATE_SCREENSHOTS=1 go test ./... to generate it", goldenPath)
		return
	}
	if err != nil {
		t.Fatalf("open baseline %s: %v", goldenPath, err)
	}
	defer f.Close()

	want, err := png.Decode(f)
	if err != nil {
		t.Fatalf("decode baseline %s: %v", goldenPath, err)
	}

	if !imagesEqual(want, img) {
		failDir := filepath.Join(screenshotDir, "failed")
		_ = os.MkdirAll(failDir, 0o755)
		failPath := filepath.Join(failDir, name)
		if out, cerr := os.Create(failPath); cerr == nil {
			_ = png.Encode(out, img)
			_ = out.Close()
		}
		t.Fatalf("screenshot %s does not match baseline; actual written to %s (run UPDATE_SCREENSHOTS=1 go test ./... to update)", goldenPath, failPath)
	}
}

func imagesEqual(a, b image.Image) bool {
	ab, bb := a.Bounds(), b.Bounds()
	if ab.Dx() != bb.Dx() || ab.Dy() != bb.Dy() {
		return false
	}
	for y := 0; y < ab.Dy(); y++ {
		for x := 0; x < ab.Dx(); x++ {
			ar, ag, abl, aa := a.At(ab.Min.X+x, ab.Min.Y+y).RGBA()
			br, bg, bbl, ba := b.At(bb.Min.X+x, bb.Min.Y+y).RGBA()
			if ar != br || ag != bg || abl != bbl || aa != ba {
				return false
			}
		}
	}
	return true
}
