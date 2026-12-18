package evaui

import (
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/test"
)

func TestScrollFocusedIntoView(t *testing.T) {
	a := test.NewTempApp(t)
	a.Settings().SetTheme(NewTheme(PaletteOriginal))

	var checks []*Checkbox
	items := make([]fyne.CanvasObject, 0, 16)
	for i := 0; i < 16; i++ {
		cb := NewCheckbox("ITEM", nil)
		checks = append(checks, cb)
		items = append(items, cb)
	}

	panel := NewPanel("TOGGLES", RolePrimary, container.NewVBox(items...))
	scroll := container.NewVScroll(panel)
	tabs := NewTabs(NewTabItem("TOGGLES", scroll))

	w := test.NewTempWindow(t, tabs)
	w.Resize(fyne.NewSize(400, 220))

	if scroll.Offset.Y != 0 {
		t.Fatalf("expected initial scroll offset 0, got %v", scroll.Offset.Y)
	}

	// Focus an off-screen checkbox near the bottom: scroll should move down.
	w.Canvas().Focus(checks[len(checks)-1])
	if scroll.Offset.Y <= 0 {
		t.Fatalf("expected scroll offset > 0 after focusing bottom checkbox, got %v", scroll.Offset.Y)
	}
	scrolledDown := scroll.Offset.Y

	// Focus the top checkbox: scroll should move back up toward 0.
	w.Canvas().Focus(checks[0])
	if scroll.Offset.Y >= scrolledDown {
		t.Fatalf("expected scroll offset to decrease when focusing top checkbox (was %v, now %v)", scrolledDown, scroll.Offset.Y)
	}
}
