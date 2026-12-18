package evaui

import (
	"fmt"
	"image/color"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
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

func TestTabsStripOnlyLeadingFillsWidth(t *testing.T) {
	a := test.NewTempApp(t)
	a.Settings().SetTheme(NewTheme(PaletteOriginal))

	tabs := NewTabs(
		NewTabHeading("01 // GROUP CHATS"),
		NewTabItem("#GENERAL", nil),
		NewTabHeading("02 // DIRECT 1:1", RoleSecondary),
		NewTabItem("ALICE", nil),
	)
	tabs.Location = TabLocationLeading
	tabs.Borderless = true
	tabs.BarPadding = TabPadding{Top: 8, Left: 8, Right: 8, Bottom: 8}

	w := test.NewTempWindow(t, tabs)
	w.Resize(fyne.NewSize(260, 300))

	r := tabs.CreateRenderer().(*tabsRenderer)
	r.Layout(fyne.NewSize(260, 300))
	if r.paneBg.Visible() || r.seamLine.Visible() || r.seamBridge.Visible() {
		t.Fatalf("expected paneBg/seamLine/seamBridge hidden in strip-only mode")
	}
	if r.stripBg.Size().Width != 260 {
		t.Fatalf("expected stripBg to fill full width 260, got %v", r.stripBg.Size().Width)
	}
}

func TestTabsRefreshRebuildsObjectsWhenContentChangesWithSameItemCount(t *testing.T) {
	a := test.NewTempApp(t)
	a.Settings().SetTheme(NewTheme(PaletteOriginal))

	tabs := NewTabs(
		NewTabHeading("01 // GROUP CHATS"),
		NewTabItem("#GENERAL", nil),
	)
	tabs.Location = TabLocationLeading

	r := tabs.CreateRenderer().(*tabsRenderer)
	r.Layout(fyne.NewSize(600, 300))

	content := widget.NewLabel("CHAT PANE")
	tabs.Items = []*TabItem{
		NewTabHeading("01 // GROUP CHATS"),
		NewTabItem("#GENERAL", content),
	}
	tabs.Refresh()
	r.Refresh()

	found := false
	for _, obj := range r.Objects() {
		if obj == content {
			found = true
			break
		}
	}
	if !found {
		t.Fatalf("expected updated Content to be present in tabsRenderer.Objects() after same-length Items replacement")
	}
	if !content.Visible() {
		t.Fatalf("expected updated Content to be visible after Refresh")
	}
}

func TestTabsBarFooterLeadingAndOverflowScroll(t *testing.T) {
	a := test.NewTempApp(t)
	a.Settings().SetTheme(NewTheme(PaletteOriginal))

	sharedContent := widget.NewLabel("CHAT PANE")
	items := make([]*TabItem, 0, 21)
	items = append(items, NewTabHeading("01 // CHANNELS"))
	for i := 1; i <= 20; i++ {
		items = append(items, NewTabItem(fmt.Sprintf("#CHANNEL-%02d", i), sharedContent))
	}

	footerRect := canvas.NewRectangle(color.Black)
	footerRect.SetMinSize(fyne.NewSize(120, 64))

	tabs := NewTabs(items...)
	tabs.Location = TabLocationLeading
	tabs.Borderless = true
	tabs.BarWidth = 240
	tabs.BarPadding = TabPadding{Top: 10, Left: 10, Bottom: 10}
	tabs.BarFooter = footerRect

	const totalW, totalH float32 = 640, 320
	tabs.Resize(fyne.NewSize(totalW, totalH))

	r := tabs.CreateRenderer().(*tabsRenderer)
	r.Layout(fyne.NewSize(totalW, totalH))

	foundFooter := false
	for _, obj := range r.Objects() {
		if obj == footerRect {
			foundFooter = true
			break
		}
	}
	if !foundFooter {
		t.Fatalf("expected BarFooter to be present in tabsRenderer.Objects()")
	}

	wantFooterH := footerRect.MinSize().Height
	wantStripH := totalH - wantFooterH
	wantNavW := tabs.BarWidth - 1

	if footerRect.Position().X != 0 || footerRect.Position().Y != wantStripH {
		t.Fatalf("BarFooter position = %v, want (0, %v)", footerRect.Position(), wantStripH)
	}
	if footerRect.Size().Width != wantNavW || footerRect.Size().Height != wantFooterH {
		t.Fatalf("BarFooter size = %v, want (%v, %v)", footerRect.Size(), wantNavW, wantFooterH)
	}
	if r.seamLine.Position().X != wantNavW || r.seamLine.Size().Height != totalH {
		t.Fatalf("seamLine pos=%v size=%v, want x=%v full height=%v", r.seamLine.Position(), r.seamLine.Size(), wantNavW, totalH)
	}
	if !tabs.prevBtn.Visible() || !tabs.nextBtn.Visible() {
		t.Fatalf("expected overflow stepper buttons to be visible with 20 tabs above BarFooter")
	}
	if got := tabs.nextBtn.Position().Y + tabs.nextBtn.Size().Height; got > footerRect.Position().Y+0.5 {
		t.Fatalf("nextBtn bottom edge (%v) overlaps BarFooter top (%v)", got, footerRect.Position().Y)
	}
	if got := tabs.barClip.Position().Y + tabs.barClip.Size().Height; got > footerRect.Position().Y+0.5 {
		t.Fatalf("barClip bottom edge (%v) overlaps BarFooter top (%v)", got, footerRect.Position().Y)
	}
	if tabs.bar.maxScroll() <= 0 {
		t.Fatalf("expected positive maxScroll for overflowing tabs, got %v", tabs.bar.maxScroll())
	}

	// Selecting the last tab must scroll it into view above the footer without moving the footer.
	lastIdx := len(tabs.Items) - 1
	tabs.SelectIndex(lastIdx)
	r.syncSeamBridge()
	if tabs.bar.scrollOffset <= 0 {
		t.Fatalf("expected scrollOffset > 0 after selecting last tab, got %v", tabs.bar.scrollOffset)
	}
	_, lastEnd := tabs.bar.rawTabSpan(lastIdx)
	if lastEnd > tabs.bar.scrollOffset+tabs.bar.viewExtent+0.5 {
		t.Fatalf("last tab bottom (%v) extends past visible viewport (%v)", lastEnd, tabs.bar.scrollOffset+tabs.bar.viewExtent)
	}
	if footerRect.Position().Y != wantStripH {
		t.Fatalf("BarFooter moved after scrolling: got y=%v, want %v", footerRect.Position().Y, wantStripH)
	}
	if r.seamBridge.Visible() {
		bridgeBottom := r.seamBridge.Position().Y + r.seamBridge.Size().Height
		if bridgeBottom > footerRect.Position().Y+0.5 {
			t.Fatalf("seamBridge bottom (%v) bleeds into BarFooter (%v)", bridgeBottom, footerRect.Position().Y)
		}
	}

	// Wheel scrolling down reaches maxScroll and up returns to 0 while keeping BarFooter fixed.
	tabs.bar.Scrolled(&fyne.ScrollEvent{Scrolled: fyne.NewDelta(0, -2000)})
	if tabs.bar.scrollOffset != tabs.bar.maxScroll() {
		t.Fatalf("expected wheel scroll down to clamp to maxScroll (%v), got %v", tabs.bar.maxScroll(), tabs.bar.scrollOffset)
	}
	tabs.bar.Scrolled(&fyne.ScrollEvent{Scrolled: fyne.NewDelta(0, 2000)})
	if tabs.bar.scrollOffset != 0 {
		t.Fatalf("expected wheel scroll up to clamp to 0, got %v", tabs.bar.scrollOffset)
	}
	if footerRect.Position().Y != wantStripH || footerRect.Size().Height != wantFooterH {
		t.Fatalf("BarFooter altered after wheel scroll: pos=%v size=%v", footerRect.Position(), footerRect.Size())
	}
}

func TestTabsBarFooterStripOnlyAndTopLocation(t *testing.T) {
	a := test.NewTempApp(t)
	a.Settings().SetTheme(NewTheme(PaletteOriginal))

	footerRect := canvas.NewRectangle(color.Black)
	footerRect.SetMinSize(fyne.NewSize(100, 56))

	tabs := NewTabs(
		NewTabHeading("01 // CHANNELS"),
		NewTabItem("#GENERAL", nil),
		NewTabItem("#RANDOM", nil),
	)
	tabs.Location = TabLocationLeading
	tabs.Borderless = true
	tabs.BarFooter = footerRect

	r := tabs.CreateRenderer().(*tabsRenderer)
	r.Layout(fyne.NewSize(260, 300))

	if footerRect.Size().Width != 260 {
		t.Fatalf("expected strip-only BarFooter width 260, got %v", footerRect.Size().Width)
	}
	if footerRect.Position().Y != 244 {
		t.Fatalf("expected strip-only BarFooter y=244, got %v", footerRect.Position().Y)
	}

	tabs.SetTabLocation(TabLocationTop)
	r.Refresh()
	for _, obj := range r.Objects() {
		if obj == footerRect {
			t.Fatalf("expected BarFooter to be omitted from Objects() in TabLocationTop")
		}
	}
}
