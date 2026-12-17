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
	cases := []struct {
		name    string
		palette evaui.Palette
		file    string
	}{
		{"original", evaui.PaletteOriginal, "gallery_original.png"},
		{"modern", evaui.PaletteModern, "gallery_modern.png"},
		{"mono", evaui.PaletteMono, "gallery_mono.png"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			a := test.NewTempApp(t)
			a.Settings().SetTheme(evaui.NewTheme(tc.palette))

			w := test.NewWindow(buildGallery())
			defer w.Close()

			if wc, ok := w.Canvas().(software.WindowlessCanvas); ok {
				wc.SetScale(2)
			}
			w.Resize(fyne.NewSize(900, 560))

			img := w.Canvas().Capture()
			captureOrAssert(t, img, tc.file)
		})
	}
}

func buildGallery() fyne.CanvasObject {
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

	avatar := image.NewNRGBA(image.Rect(0, 0, 24, 24))
	for y := 0; y < 24; y++ {
		for x := 0; x < 24; x++ {
			c := color.NRGBA{R: 0x3b, G: 0x1e, B: 0x54, A: 0xff}
			if (x+y)%6 == 0 {
				c = color.NRGBA{R: 0x5e, G: 0xe3, B: 0x9b, A: 0xff}
			}
			avatar.SetNRGBA(x, y, c)
		}
	}
	cutBadgeTL := evaui.NewBadge("UNIT-01 // TL CUT", evaui.BadgeAmber)
	cutBadgeTL.Image = avatar
	cutBadgeTL.CutCorners = evaui.CornerTopLeft | evaui.CornerBottomRight

	cutBadgeBoth := evaui.NewBadge("UNIT-02 // ALL CUT", evaui.BadgeBlue)
	cutBadgeBoth.Image = avatar
	cutBadgeBoth.CutCorners = evaui.CornerAll

	seg := evaui.NewSegmentedControl([]string{"ORIGINAL", "MODERN", "MONO"}, evaui.RoleInformation, nil)
	seg.SetSelected("ORIGINAL")

	roleSeg := evaui.NewSegmentedControlWithOptions([]evaui.SegmentOption{
		{Label: "NOMINAL", Role: evaui.RoleSecondary},
		{Label: "DIRECTIVE", Role: evaui.RolePrimary},
		{Label: "ALT ROUTE", Role: evaui.RoleAlternative},
		{Label: "CRITICAL", Role: evaui.RoleAlert},
		{Label: "LOCKED", Role: evaui.RolePrimary, Disabled: true},
	}, nil)
	roleSeg.SetSelected("DIRECTIVE")

	rolePanels := container.NewGridWithColumns(2,
		evaui.NewPanel("PRIMARY // DIRECT ACTION", evaui.RolePrimary, widget.NewLabel("Amber panel — solid SAVE / tinted APPLY.")),
		evaui.NewPanel("SECONDARY // HELPER", evaui.RoleSecondary, widget.NewLabel("Mint panel — solid ENABLE MIC / tinted SETTINGS.")),
		evaui.NewPanel("ALTERNATIVE // LONGER PATH", evaui.RoleAlternative, widget.NewLabel("Blue panel — solid IMPORT SEED / tinted SYNC.")),
		evaui.NewPanel("ALERT // EXIT OR WARN", evaui.RoleAlert, widget.NewLabel("Red panel — solid HANG UP / tinted STAND DOWN.")),
	)

	tabs := evaui.NewTabs(
		evaui.NewTabItem("01 // ROLES", container.NewVBox(
			evaui.NewPanel("BUTTON ROLES (SOLID & TINTED)", evaui.RolePrimary, container.NewVBox(solidRow, tintedRow)),
			rolePanels,
			evaui.NewPanel("SEGMENTED, INFO & CUT-CORNER BADGES", evaui.RoleInformation, container.NewVBox(
				seg,
				roleSeg,
				container.NewHBox(cutBadgeTL, cutBadgeBoth),
			)),
		)),
		evaui.NewTabItem("02 // SECONDARY", widget.NewLabel("Unselected tab renders grey on black.")),
		evaui.NewTabItem("03 // INFO", widget.NewLabel("Hover raises FG to white with white-alpha BG.")),
	)
	tabs.SetTabLocation(evaui.TabLocationLeading)

	return tabs
}

func captureOrAssert(t *testing.T, img image.Image, name string) {
	t.Helper()

	if img.Bounds().Empty() {
		t.Fatal("captured empty image")
	}

	goldenPath := filepath.Join("testdata", name)
	if os.Getenv("UPDATE_SCREENSHOTS") == "1" {
		if err := os.MkdirAll("testdata", 0o755); err != nil {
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

	if _, err := os.Stat(goldenPath); os.IsNotExist(err) {
		t.Logf("baseline %s not found; run UPDATE_SCREENSHOTS=1 go test ./... to generate it", goldenPath)
		return
	}

	test.AssertImageMatches(t, name, img)
}
