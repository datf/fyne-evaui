package evaui

import (
	"image/color"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"
)

func TestInputGroupBorderlessAndRole(t *testing.T) {
	a := test.NewTempApp(t)
	th := NewTheme(PaletteOriginal)
	a.Settings().SetTheme(th)

	leadBtn := NewButton("+", RoleInformation, nil)
	ta := NewTextArea("Write a message...")
	trailBtn := NewSolidButton("SEND", RolePrimary, nil)

	g := NewInputGroup(leadBtn, ta, trailBtn)
	g.LeadingWidth = 44
	g.TrailingWidth = 84
	g.MinHeight = 42

	if !leadBtn.Borderless || !trailBtn.Borderless {
		t.Fatalf("expected Leading and Trailing buttons to be marked Borderless automatically")
	}

	leadR := leadBtn.CreateRenderer().(*buttonRenderer)
	if leadR.bg.StrokeWidth != 0 || leadR.bg.StrokeColor != color.Transparent {
		t.Fatalf("expected resting borderless button to have zero stroke")
	}

	g.SetRole(RoleSecondary)
	gr := g.CreateRenderer().(*inputGroupRenderer)
	if got, want := gr.borderTop.FillColor, roleColor(th, RoleSecondary); got != want {
		t.Fatalf("outer border color = %v, want %v", got, want)
	}
}

func TestInputGroupVerticalGrowthKeepsButtonWidths(t *testing.T) {
	a := test.NewTempApp(t)
	a.Settings().SetTheme(NewTheme(PaletteOriginal))

	leadBtn := NewButton("+", RoleInformation, nil)
	ta := NewTextArea("Write to #cabin-october...")
	ta.MaxRows = 6
	trailBtn := NewSolidButton("SEND", RolePrimary, nil)

	g := NewInputGroup(leadBtn, ta, trailBtn)
	g.LeadingWidth = 44
	g.TrailingWidth = 84
	g.MinHeight = 42

	w := test.NewTempWindow(t, g)
	w.Resize(fyne.NewSize(500, 200))

	initialMinH := g.MinSize().Height
	ta.SetText("line 1\nline 2\nline 3\nline 4")

	grownMinH := g.MinSize().Height
	if grownMinH <= initialMinH {
		t.Fatalf("expected InputGroup MinSize.Height to grow for multiline text (was %v, now %v)", initialMinH, grownMinH)
	}

	g.Resize(fyne.NewSize(500, grownMinH))
	expectedInnerH := snapPx(grownMinH) - g.borderSize()*2

	if leadBtn.Size().Width != 44 {
		t.Fatalf("expected Leading width to remain 44, got %v", leadBtn.Size().Width)
	}
	if trailBtn.Size().Width != 84 {
		t.Fatalf("expected Trailing width to remain 84, got %v", trailBtn.Size().Width)
	}
	if leadBtn.Size().Height != expectedInnerH {
		t.Fatalf("expected Leading height to stretch to %v, got %v", expectedInnerH, leadBtn.Size().Height)
	}
	if trailBtn.Size().Height != expectedInnerH {
		t.Fatalf("expected Trailing height to stretch to %v, got %v", expectedInnerH, trailBtn.Size().Height)
	}
}

func TestTextAreaSubmitOnEnter(t *testing.T) {
	a := test.NewTempApp(t)
	a.Settings().SetTheme(NewTheme(PaletteOriginal))

	var submitted string
	ta := NewTextArea("Message")
	ta.OnSubmit = func(s string) { submitted = s }
	ta.SetText("HELLO NERV")

	ta.TypedKey(&fyne.KeyEvent{Name: fyne.KeyReturn})
	if submitted != "HELLO NERV" {
		t.Fatalf("expected OnSubmit with %q, got %q", "HELLO NERV", submitted)
	}
	if ta.AcceptsTab() {
		t.Fatalf("expected TextArea.AcceptsTab() to default to false so Tab advances focus")
	}
	ta.AllowTab = true
	if !ta.AcceptsTab() {
		t.Fatalf("expected TextArea.AcceptsTab() to return true when AllowTab is set")
	}
}
