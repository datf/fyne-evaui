package evaui

import (
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/widget"
)

func TestTabsHeadingsAndKeyboardNavigation(t *testing.T) {
	a := test.NewTempApp(t)
	a.Settings().SetTheme(NewTheme(PaletteOriginal))

	var selectedTexts []string
	tabs := NewTabs(
		NewTabHeading("CHANNELS"),
		NewTabItem("GENERAL", widget.NewLabel("General")),
		NewTabHeading("DIRECT", RoleSecondary),
		NewTabItemWithRole("ALICE", RoleAlternative, widget.NewLabel("Alice")),
		NewTabItem("BOB", widget.NewLabel("Bob")),
	)
	tabs.Location = TabLocationLeading
	tabs.OnSelected = func(item *TabItem) {
		selectedTexts = append(selectedTexts, item.Text)
	}

	// Leading heading should be skipped by initial selection.
	if got := tabs.SelectedIndex(); got != 1 {
		t.Fatalf("expected initial SelectedIndex=1, got %d", got)
	}
	if got := tabs.Selected().Text; got != "GENERAL" {
		t.Fatalf("expected initial Selected=GENERAL, got %q", got)
	}

	// Attempting to select a heading index must be ignored.
	tabs.SelectIndex(0)
	tabs.SelectIndex(2)
	if got := tabs.SelectedIndex(); got != 1 {
		t.Fatalf("expected heading SelectIndex to be ignored, got %d", got)
	}

	// Keyboard Down should skip heading at index 2 and land on index 3 (ALICE).
	tabs.bar.TypedKey(&fyne.KeyEvent{Name: fyne.KeyDown})
	if got := tabs.SelectedIndex(); got != 3 {
		t.Fatalf("expected KeyDown to skip heading to 3, got %d", got)
	}
	if got := tabs.activeRole(); got != RoleAlternative {
		t.Fatalf("expected activeRole=RoleAlternative for ALICE, got %v", got)
	}

	// Keyboard End -> index 4 (BOB), Home -> index 1 (GENERAL).
	tabs.bar.TypedKey(&fyne.KeyEvent{Name: fyne.KeyEnd})
	if got := tabs.SelectedIndex(); got != 4 {
		t.Fatalf("expected KeyEnd to select 4, got %d", got)
	}
	tabs.bar.TypedKey(&fyne.KeyEvent{Name: fyne.KeyHome})
	if got := tabs.SelectedIndex(); got != 1 {
		t.Fatalf("expected KeyHome to select 1, got %d", got)
	}

	if len(selectedTexts) != 3 || selectedTexts[0] != "ALICE" || selectedTexts[1] != "BOB" || selectedTexts[2] != "GENERAL" {
		t.Fatalf("unexpected OnSelected sequence: %v", selectedTexts)
	}
}

func TestTabsHeadingRoleAndBorderless(t *testing.T) {
	a := test.NewTempApp(t)
	th := NewTheme(PaletteOriginal)
	a.Settings().SetTheme(th)

	sharedContent := widget.NewLabel("Shared")
	tabs := NewTabs(
		NewTabHeading("INHERITED"),
		NewTabHeading("OVERRIDE", RoleAlert),
		NewTabItem("ONE", sharedContent),
		NewTabItem("TWO", sharedContent),
	)
	tabs.Role = RoleSecondary
	tabs.Borderless = true
	tabs.Location = TabLocationLeading
	tabs.BarPadding = TabPadding{Top: 8, Left: 8, Bottom: 8, Right: 0}
	tabs.BarWidth = 200

	r := tabs.CreateRenderer().(*tabsRenderer)
	r.Layout(fyne.NewSize(600, 300))

	barR := tabs.bar.CreateRenderer().(*tabBarRenderer)
	barR.Refresh()

	if got, want := barR.visuals[0].txt.Color, roleColor(th, RoleSecondary); got != want {
		t.Fatalf("inherited heading color = %v, want %v", got, want)
	}
	if got, want := barR.visuals[1].txt.Color, roleColor(th, RoleAlert); got != want {
		t.Fatalf("override heading color = %v, want %v", got, want)
	}
	if r.paneBg.StrokeWidth != 0 || r.stripBg.StrokeWidth != 0 {
		t.Fatalf("expected zero outer stroke width in Borderless mode")
	}
	if !r.seamBridge.Visible() {
		t.Fatalf("expected seamBridge visible when BarPadding.Right == 0")
	}
	if !sharedContent.Visible() {
		t.Fatalf("expected sharedContent to remain visible when shared across multiple tabs")
	}

	tabs.BarPadding.Right = 8
	r.Layout(fyne.NewSize(600, 300))
	if r.seamBridge.Visible() {
		t.Fatalf("expected seamBridge hidden when BarPadding.Right > 0")
	}
}
