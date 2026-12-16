package evaui_test

import (
	"image"
	"image/png"
	"os"
	"path/filepath"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/driver/software"
	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/widget"

	evaui "github.com/datf/fyne-evaui"
)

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
}

func TestGalleryScreenshots(t *testing.T) {
	cases := []struct {
		name    string
		palette evaui.Palette
		file    string
	}{
		{"original", evaui.PaletteOriginal, "gallery_original.png"},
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
			w.Resize(fyne.NewSize(720, 360))

			img := w.Canvas().Capture()
			captureOrAssert(t, img, tc.file)
		})
	}
}

func buildGallery() fyne.CanvasObject {
	// Role-colored buttons showcase
	disabledBtn := evaui.NewButton("LOCKED", evaui.RoleDefault, nil)
	disabledBtn.Disable()

	buttonsRow := container.NewHBox(
		evaui.NewButton("DEFAULT", evaui.RoleDefault, nil),
		evaui.NewButton("DIRECTIVE", evaui.RolePrimary, nil),
		evaui.NewButton("APPROVE", evaui.RoleConfirm, nil),
		evaui.NewButton("ABORT", evaui.RoleAlert, nil),
		evaui.NewButton("GHOST", evaui.RoleGhost, nil),
		disabledBtn,
	)

	// Native Fyne Entry styled automatically via evaui.Theme
	entry := widget.NewEntry()
	entry.SetPlaceHolder("DIRECTIVE ACCESS CODE")
	entry.SetText("PATTERN BLUE // 380M")

	inputRow := container.NewBorder(
		nil, nil, nil,
		evaui.NewButton("CLR", evaui.RoleGhost, func() { entry.SetText("") }),
		entry,
	)

	content := container.NewVBox(
		evaui.NewPanel("01 // BUTTON ROLES", buttonsRow),
		evaui.NewPanel("02 // NATIVE INPUT + EVA FRAME", inputRow),
	)

	return container.NewPadded(content)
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
