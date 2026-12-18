package evaui

import (
	"fmt"
	"image/color"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
)

// TabLocation controls whether tab headers sit along the top or leading (left) edge.
type TabLocation int

const (
	TabLocationTop     TabLocation = iota // Horizontal tabs across the top
	TabLocationLeading                    // Vertical tabs stacked along the left edge
)

// TabPadding configures inset padding around the items inside the tab strip.
// Leave Right = 0 in TabLocationLeading (or Bottom = 0 in TabLocationTop) so
// active tabs connect directly into the seam dividing the strip and content pane.
type TabPadding struct {
	Top    float32
	Right  float32
	Bottom float32
	Left   float32
}

// TabItem pairs a tab header (or non-selectable section heading) with its panel content,
// optional semantic role override, and optional leading/trailing Fyne accessories.
type TabItem struct {
	Text         string
	Content      fyne.CanvasObject
	Role         *Role             // Optional override; nil falls back to Tabs.Role
	IsHeading    bool              // Renders as a non-selectable section heading separator
	Highlight    bool              // Highlights inactive tab text in accent color (e.g. unread)
	Leading      fyne.CanvasObject // Optional leading Fyne object (e.g. status dot or icon)
	Trailing     fyne.CanvasObject // Optional trailing Fyne object (e.g. evaui.Badge)
	TrailingText string            // Optional lightweight right-aligned count/timestamp (ignored if Trailing != nil)
}

// NewTabItem constructs a selectable TabItem.
func NewTabItem(text string, content fyne.CanvasObject) *TabItem {
	return &TabItem{
		Text:    text,
		Content: content,
	}
}

// NewTabItemWithRole constructs a selectable TabItem with a per-tab semantic Role override.
func NewTabItemWithRole(text string, role Role, content fyne.CanvasObject) *TabItem {
	r := role
	return &TabItem{
		Text:    text,
		Content: content,
		Role:    &r,
	}
}

// NewTabHeading constructs a non-selectable section heading separator for Tabs.
// An optional Role overrides the heading's accent color; if omitted, it inherits Tabs.Role.
func NewTabHeading(text string, role ...Role) *TabItem {
	item := &TabItem{
		Text:      text,
		IsHeading: true,
	}
	if len(role) > 0 {
		r := role[0]
		item.Role = &r
	}
	return item
}

// Tabs is an EVA-UI tabbed container supporting scrollable horizontal and vertical
// tab strips, configurable rail padding, section headings, leading/trailing Fyne
// accessories, seamless active-tab cutouts, semantic roles, and full keyboard navigation.
type Tabs struct {
	widget.BaseWidget

	Items      []*TabItem
	Location   TabLocation
	Role       Role
	BarPadding   TabPadding        // Optional inset padding inside the tab strip
	BarWidth     float32           // Optional fixed rail width in TabLocationLeading (0 = auto)
	BarFooter    fyne.CanvasObject // Optional footer pinned below the leading tab strip (TabLocationLeading)
	StripSurface bool              // Shade the tab strip background with Surface2 (slightly brighter dark grey)
	Borderless   bool              // Omit outer frame borders and draw only the crisp seam divider
	OnSelected   func(*TabItem)

	selected int
	bar      *tabBar
	barClip  *container.Clip
	prevBtn  *tabNavBtn
	nextBtn  *tabNavBtn
	onScroll func()
}

// SetRole updates the semantic role used for the active tab, headings, and pane border.
func (t *Tabs) SetRole(role Role) {
	if t.Role == role {
		return
	}
	t.Role = role
	t.Refresh()
}

func (t *Tabs) itemRole(item *TabItem) Role {
	if item != nil && item.Role != nil {
		return *item.Role
	}
	return t.Role
}

func (t *Tabs) activeRole() Role {
	return t.itemRole(t.Selected())
}

// NewTabs constructs a Tabs widget defaulting to horizontal (TabLocationTop) layout.
func NewTabs(items ...*TabItem) *Tabs {
	t := &Tabs{
		Items:    items,
		Location: TabLocationTop,
	}
	t.bar = newTabBar(t)
	t.barClip = container.NewClip(t.bar)
	t.prevBtn = newTabNavBtn("left", func() { t.bar.stepScroll(-1) })
	t.nextBtn = newTabNavBtn("right", func() { t.bar.stepScroll(1) })
	t.prevBtn.Hide()
	t.nextBtn.Hide()
	t.ExtendBaseWidget(t)
	return t
}

// SetTabLocation switches between TabLocationTop and TabLocationLeading at runtime.
func (t *Tabs) SetTabLocation(loc TabLocation) {
	if t.Location == loc {
		return
	}
	t.Location = loc
	t.bar.scrollOffset = 0
	t.bar.pendingReveal = true
	t.Refresh()
}

func (t *Tabs) isSelectable(idx int) bool {
	return idx >= 0 && idx < len(t.Items) && t.Items[idx] != nil && !t.Items[idx].IsHeading
}

func (t *Tabs) hasContent() bool {
	for _, item := range t.Items {
		if item != nil && !item.IsHeading && item.Content != nil {
			return true
		}
	}
	return false
}

func (t *Tabs) firstSelectableIndex() int {
	for i := range t.Items {
		if t.isSelectable(i) {
			return i
		}
	}
	return -1
}

// SelectedIndex returns the active selectable tab index, or -1 if there are none.
func (t *Tabs) SelectedIndex() int {
	if t.isSelectable(t.selected) {
		return t.selected
	}
	return t.firstSelectableIndex()
}

// Selected returns the currently active TabItem, or nil if none is selectable.
func (t *Tabs) Selected() *TabItem {
	idx := t.SelectedIndex()
	if idx < 0 {
		return nil
	}
	return t.Items[idx]
}

// SelectIndex activates the tab at idx, scrolls it into view, and fires OnSelected if it changed.
func (t *Tabs) SelectIndex(idx int) {
	if !t.isSelectable(idx) {
		return
	}
	cur := t.SelectedIndex()
	if cur == idx {
		t.selected = idx
		t.bar.revealIndex(idx)
		return
	}
	t.selected = idx
	t.bar.revealIndex(idx)
	t.Refresh()
	if t.OnSelected != nil {
		t.OnSelected(t.Items[idx])
	}
}

// Select activates the matching TabItem.
func (t *Tabs) Select(item *TabItem) {
	for i, it := range t.Items {
		if it == item {
			t.SelectIndex(i)
			return
		}
	}
}

// Append adds a new tab item or heading and refreshes the container.
func (t *Tabs) Append(item *TabItem) {
	t.Items = append(t.Items, item)
	t.Refresh()
}

func (t *Tabs) syncNavButtons() {
	if t.prevBtn == nil || t.nextBtn == nil {
		return
	}
	maxOff := t.bar.maxScroll()
	if t.bar.scrollOffset <= 0.5 {
		if !t.prevBtn.Disabled() {
			t.prevBtn.Disable()
		}
	} else if t.prevBtn.Disabled() {
		t.prevBtn.Enable()
	}

	if t.bar.scrollOffset >= maxOff-0.5 {
		if !t.nextBtn.Disabled() {
			t.nextBtn.Disable()
		}
	} else if t.nextBtn.Disabled() {
		t.nextBtn.Enable()
	}
}

func (t *Tabs) CreateRenderer() fyne.WidgetRenderer {
	paneBg := canvas.NewRectangle(color.Transparent)
	paneBg.CornerRadius = 0
	paneBg.StrokeWidth = 1

	stripBg := canvas.NewRectangle(color.Transparent)
	stripBg.CornerRadius = 0
	stripBg.StrokeWidth = 1

	seamLine := canvas.NewRectangle(color.Transparent)
	seamLine.CornerRadius = 0

	seamBridge := canvas.NewRectangle(color.Transparent)
	seamBridge.CornerRadius = 0

	r := &tabsRenderer{
		tabs:       t,
		paneBg:     paneBg,
		stripBg:    stripBg,
		seamLine:   seamLine,
		seamBridge: seamBridge,
	}
	t.onScroll = r.syncSeamBridge
	r.Refresh()
	return r
}

type tabsRenderer struct {
	tabs       *Tabs
	paneBg     *canvas.Rectangle
	stripBg    *canvas.Rectangle
	seamLine   *canvas.Rectangle
	seamBridge *canvas.Rectangle
	clipPos    fyne.Position
	clipSize   fyne.Size
	seamCoord  float32
	objects    []fyne.CanvasObject
}

const (
	tabContentPad    float32 = 12
	tabNavWidth      float32 = 26
	tabNavHeight     float32 = 24
	tabHeadingTopGap float32 = 14
	tabHeadingBotGap float32 = 6
	tabAccGap        float32 = 8
)

func (r *tabsRenderer) footerHeight() float32 {
	if r.tabs.Location != TabLocationLeading || r.tabs.BarFooter == nil || !r.tabs.BarFooter.Visible() {
		return 0
	}
	return r.tabs.BarFooter.MinSize().Height
}

func (r *tabsRenderer) MinSize() fyne.Size {
	var maxCW, maxCH float32
	for _, item := range r.tabs.Items {
		if item == nil || item.IsHeading || item.Content == nil {
			continue
		}
		cm := item.Content.MinSize()
		maxCW = max(maxCW, cm.Width)
		maxCH = max(maxCH, cm.Height)
	}

	pad := tabContentPad
	borderW := float32(2)
	if r.tabs.Borderless {
		borderW = 1
	}
	paneMinW := maxCW + borderW + pad*2
	paneMinH := maxCH + borderW + pad*2

	// Cap the tab strip's contribution along its scroll axis so long tab lists
	// scroll cleanly instead of forcing the window wider/taller than the viewport.
	if r.tabs.Location == TabLocationLeading {
		barW := r.tabs.bar.leadingWidth()
		minBarH := min(r.tabs.bar.leadingHeight(), 140) + r.footerHeight()
		if !r.tabs.hasContent() {
			return fyne.NewSize(barW, minBarH)
		}
		return fyne.NewSize((barW-1)+paneMinW, max(minBarH, paneMinH))
	}

	topH := r.tabs.bar.topBarHeight()
	minBarW := min(r.tabs.bar.topWidth(), 180)
	if !r.tabs.hasContent() {
		return fyne.NewSize(minBarW, topH)
	}
	return fyne.NewSize(max(minBarW, paneMinW), (topH-1)+paneMinH)
}

func (r *tabsRenderer) Layout(size fyne.Size) {
	var contentPos fyne.Position
	var contentSize fyne.Size

	if r.tabs.Location == TabLocationLeading {
		stripOnly := !r.tabs.hasContent()
		barW := r.tabs.bar.leadingWidth()
		if stripOnly {
			barW = max(size.Width, 0)
		}
		totalH := r.tabs.bar.leadingHeight()

		r.stripBg.Move(fyne.NewPos(0, 0))
		r.stripBg.Resize(fyne.NewSize(barW, size.Height))

		if stripOnly {
			r.paneBg.Hide()
			r.seamLine.Hide()
		} else {
			r.paneBg.Show()
			r.seamLine.Show()
			// Pane starts 1px left of barW so the seam sits at x = barW - 1.
			r.paneBg.Move(fyne.NewPos(barW-1, 0))
			r.paneBg.Resize(fyne.NewSize(max(size.Width-(barW-1), 0), size.Height))

			r.seamCoord = barW - 1
			r.seamLine.Move(fyne.NewPos(r.seamCoord, 0))
			r.seamLine.Resize(fyne.NewSize(1, size.Height))
		}

		navW := max(barW-1, 0)
		if stripOnly {
			navW = barW
		}
		footerH := r.footerHeight()
		if footerH > size.Height {
			footerH = max(size.Height, 0)
		}
		stripH := max(size.Height-footerH, 0)

		overflow := totalH > stripH+0.5 && stripH > tabNavHeight*2+20
		if overflow {
			r.tabs.prevBtn.setDirection("up")
			r.tabs.nextBtn.setDirection("down")
			r.tabs.prevBtn.Show()
			r.tabs.nextBtn.Show()

			r.tabs.prevBtn.Move(fyne.NewPos(0, 0))
			r.tabs.prevBtn.Resize(fyne.NewSize(navW, tabNavHeight))

			r.tabs.nextBtn.Move(fyne.NewPos(0, stripH-tabNavHeight))
			r.tabs.nextBtn.Resize(fyne.NewSize(navW, tabNavHeight))

			clipY := tabNavHeight - 1
			clipH := max(stripH-(tabNavHeight-1)*2, 0)
			r.clipPos = fyne.NewPos(0, clipY)
			r.clipSize = fyne.NewSize(barW, clipH)
			r.tabs.barClip.Move(r.clipPos)
			r.tabs.barClip.Resize(r.clipSize)
			r.tabs.bar.syncViewport(clipH, totalH)
		} else {
			r.tabs.prevBtn.Hide()
			r.tabs.nextBtn.Hide()

			r.clipPos = fyne.NewPos(0, 0)
			r.clipSize = fyne.NewSize(barW, stripH)
			r.tabs.barClip.Move(r.clipPos)
			r.tabs.barClip.Resize(r.clipSize)
			r.tabs.bar.syncViewport(stripH, totalH)
		}

		if r.tabs.BarFooter != nil && r.tabs.BarFooter.Visible() {
			r.tabs.BarFooter.Move(fyne.NewPos(0, stripH))
			r.tabs.BarFooter.Resize(fyne.NewSize(navW, footerH))
		}

		outerInset := float32(1)
		if r.tabs.Borderless {
			outerInset = 0
		}
		contentPos = fyne.NewPos(barW+tabContentPad, outerInset+tabContentPad)
		contentSize = fyne.NewSize(
			max(size.Width-barW-outerInset-tabContentPad*2, 0),
			max(size.Height-outerInset*2-tabContentPad*2, 0),
		)
	} else {
		stripOnly := !r.tabs.hasContent()
		topH := r.tabs.bar.topBarHeight()
		totalW := r.tabs.bar.topWidth()

		r.stripBg.Move(fyne.NewPos(0, 0))
		r.stripBg.Resize(fyne.NewSize(size.Width, topH))

		if stripOnly {
			r.paneBg.Hide()
			r.seamLine.Hide()
		} else {
			r.paneBg.Show()
			r.seamLine.Show()
			r.paneBg.Move(fyne.NewPos(0, topH-1))
			r.paneBg.Resize(fyne.NewSize(size.Width, max(size.Height-(topH-1), 0)))

			r.seamCoord = topH - 1
			r.seamLine.Move(fyne.NewPos(0, r.seamCoord))
			r.seamLine.Resize(fyne.NewSize(size.Width, 1))
		}

		overflow := totalW > size.Width+0.5 && size.Width > tabNavWidth*2+20
		if overflow {
			r.tabs.prevBtn.setDirection("left")
			r.tabs.nextBtn.setDirection("right")
			r.tabs.prevBtn.Show()
			r.tabs.nextBtn.Show()

			r.tabs.prevBtn.Move(fyne.NewPos(0, 0))
			r.tabs.prevBtn.Resize(fyne.NewSize(tabNavWidth, max(topH-1, 0)))

			r.tabs.nextBtn.Move(fyne.NewPos(size.Width-tabNavWidth, 0))
			r.tabs.nextBtn.Resize(fyne.NewSize(tabNavWidth, max(topH-1, 0)))

			clipX := tabNavWidth - 1
			clipW := max(size.Width-(tabNavWidth-1)*2, 0)
			r.clipPos = fyne.NewPos(clipX, 0)
			r.clipSize = fyne.NewSize(clipW, topH)
			r.tabs.barClip.Move(r.clipPos)
			r.tabs.barClip.Resize(r.clipSize)
			r.tabs.bar.syncViewport(clipW, totalW)
		} else {
			r.tabs.prevBtn.Hide()
			r.tabs.nextBtn.Hide()

			r.clipPos = fyne.NewPos(0, 0)
			r.clipSize = fyne.NewSize(size.Width, topH)
			r.tabs.barClip.Move(r.clipPos)
			r.tabs.barClip.Resize(r.clipSize)
			r.tabs.bar.syncViewport(size.Width, totalW)
		}

		outerInset := float32(1)
		if r.tabs.Borderless {
			outerInset = 0
		}
		contentPos = fyne.NewPos(outerInset+tabContentPad, topH+tabContentPad)
		contentSize = fyne.NewSize(
			max(size.Width-outerInset*2-tabContentPad*2, 0),
			max(size.Height-topH-outerInset-tabContentPad*2, 0),
		)
	}

	r.syncSeamBridge()
	r.tabs.syncNavButtons()

	var activeContent fyne.CanvasObject
	if active := r.tabs.Selected(); active != nil {
		activeContent = active.Content
	}
	for _, item := range r.tabs.Items {
		if item == nil || item.IsHeading || item.Content == nil || item.Content == activeContent {
			continue
		}
		item.Content.Hide()
	}
	if activeContent != nil {
		activeContent.Move(contentPos)
		activeContent.Resize(contentSize)
		activeContent.Show()
	}
}

func (r *tabsRenderer) syncSeamBridge() {
	if !r.tabs.hasContent() {
		r.seamBridge.Hide()
		return
	}
	sel := r.tabs.SelectedIndex()
	if sel < 0 {
		r.seamBridge.Hide()
		return
	}

	inset := float32(1)
	if r.tabs.bar.focused {
		inset = 2
	}

	pos, sz := r.tabs.bar.tabRect(sel)
	if r.tabs.Location == TabLocationLeading {
		if r.tabs.BarPadding.Right > 0.5 {
			r.seamBridge.Hide()
			return
		}
		top := max(r.clipPos.Y+pos.Y+inset, r.clipPos.Y)
		bot := min(r.clipPos.Y+pos.Y+sz.Height-inset, r.clipPos.Y+r.clipSize.Height)
		if bot <= top {
			r.seamBridge.Hide()
			return
		}
		r.seamBridge.Show()
		r.seamBridge.Move(fyne.NewPos(r.seamCoord-1, top))
		r.seamBridge.Resize(fyne.NewSize(3, bot-top))
		return
	}

	if r.tabs.BarPadding.Bottom > 0.5 {
		r.seamBridge.Hide()
		return
	}
	left := max(r.clipPos.X+pos.X+inset, r.clipPos.X)
	right := min(r.clipPos.X+pos.X+sz.Width-inset, r.clipPos.X+r.clipSize.Width)
	if right <= left {
		r.seamBridge.Hide()
		return
	}
	r.seamBridge.Show()
	r.seamBridge.Move(fyne.NewPos(left, r.seamCoord-1))
	r.seamBridge.Resize(fyne.NewSize(right-left, 3))
}

func (r *tabsRenderer) Refresh() {
	r.rebuildObjects()

	th := r.tabs.Theme()
	normalBg := resolveColor(th, theme.ColorNameBackground, PaletteOriginal.Background)
	surface2 := resolveColor(th, ColorNameSurface2, PaletteOriginal.Surface2)
	accent := roleColor(th, r.tabs.activeRole())
	info := resolveColor(th, ColorNameInfo, PaletteOriginal.Info)

	paneBorder := withAlpha(accent, 0x88)
	stripBorder := withAlpha(info, 0x44)

	r.paneBg.FillColor = normalBg
	if r.tabs.StripSurface {
		r.stripBg.FillColor = surface2
	} else {
		r.stripBg.FillColor = normalBg
	}
	if r.tabs.Borderless {
		r.paneBg.StrokeWidth = 0
		r.paneBg.StrokeColor = color.Transparent
		r.stripBg.StrokeWidth = 0
		r.stripBg.StrokeColor = color.Transparent
		r.seamLine.FillColor = withAlpha(accent, 0xbb)
	} else {
		r.paneBg.StrokeWidth = 1
		r.paneBg.StrokeColor = paneBorder
		r.stripBg.StrokeWidth = 1
		r.stripBg.StrokeColor = stripBorder
		r.seamLine.FillColor = paneBorder
	}
	r.seamBridge.FillColor = normalBg

	r.paneBg.Refresh()
	r.stripBg.Refresh()
	r.seamLine.Refresh()
	r.seamBridge.Refresh()

	r.tabs.bar.Refresh()
	r.tabs.barClip.Refresh()
	r.tabs.prevBtn.Refresh()
	r.tabs.nextBtn.Refresh()
	if r.tabs.BarFooter != nil && r.tabs.Location == TabLocationLeading {
		r.tabs.BarFooter.Refresh()
	}
	r.Layout(r.tabs.Size())

	if active := r.tabs.Selected(); active != nil && active.Content != nil {
		active.Content.Refresh()
	}
}

func (r *tabsRenderer) rebuildObjects() {
	// Z-order: paneBg -> stripBg -> clipped tabBar -> barFooter -> full-height seamLine -> active seamBridge -> steppers -> unique content panes.
	r.objects = r.objects[:0]
	r.objects = append(r.objects, r.paneBg, r.stripBg, r.tabs.barClip)
	if r.tabs.BarFooter != nil && r.tabs.Location == TabLocationLeading {
		r.objects = append(r.objects, r.tabs.BarFooter)
	}
	r.objects = append(r.objects, r.seamLine, r.seamBridge, r.tabs.prevBtn, r.tabs.nextBtn)

	seen := make(map[fyne.CanvasObject]bool, len(r.tabs.Items))
	for _, item := range r.tabs.Items {
		if item == nil || item.IsHeading || item.Content == nil || seen[item.Content] {
			continue
		}
		seen[item.Content] = true
		r.objects = append(r.objects, item.Content)
	}
}

func (r *tabsRenderer) Objects() []fyne.CanvasObject { return r.objects }
func (r *tabsRenderer) Destroy()                     {}

// --- Focusable, Scrollable Tab Strip ---

type tabBar struct {
	widget.BaseWidget

	tabs          *Tabs
	hoveredIdx    int
	focused       bool
	scrollOffset  float32
	viewExtent    float32
	totalExtent   float32
	pendingReveal bool
}

var (
	_ fyne.Tappable     = (*tabBar)(nil)
	_ fyne.Focusable    = (*tabBar)(nil)
	_ fyne.Scrollable   = (*tabBar)(nil)
	_ desktop.Hoverable = (*tabBar)(nil)
)

func newTabBar(tabs *Tabs) *tabBar {
	b := &tabBar{
		tabs:       tabs,
		hoveredIdx: -1,
	}
	b.ExtendBaseWidget(b)
	return b
}

func (b *tabBar) maxScroll() float32 {
	return max(b.totalExtent-b.viewExtent, 0)
}

func (b *tabBar) syncViewport(view, total float32) {
	b.viewExtent = view
	b.totalExtent = total

	old := b.scrollOffset
	if b.pendingReveal && view > 0 {
		b.pendingReveal = false
		if idx := b.tabs.SelectedIndex(); idx >= 0 {
			start, end := b.rawTabSpan(idx)
			if start < b.scrollOffset {
				b.scrollOffset = start
			} else if end > b.scrollOffset+b.viewExtent {
				b.scrollOffset = end - b.viewExtent
			}
		}
	}
	b.scrollOffset = clampFloat32(b.scrollOffset, 0, b.maxScroll())
	if b.scrollOffset != old {
		b.hoveredIdx = -1
		b.Refresh()
		if b.tabs.onScroll != nil {
			b.tabs.onScroll()
		}
	}
}

func (b *tabBar) setScrollOffset(off float32) {
	clamped := clampFloat32(off, 0, b.maxScroll())
	if clamped == b.scrollOffset {
		return
	}
	b.scrollOffset = clamped
	b.hoveredIdx = -1
	b.Refresh()
	if b.tabs.onScroll != nil {
		b.tabs.onScroll()
	}
	b.tabs.syncNavButtons()
}

func (b *tabBar) stepScroll(dir float32) {
	step := b.viewExtent * 0.6
	if b.tabs.Location == TabLocationLeading {
		step = max(step, b.baseRowHeight()*2)
	} else {
		step = max(step, 96)
	}
	b.setScrollOffset(b.scrollOffset + dir*step)
}

func (b *tabBar) revealIndex(idx int) {
	if !b.tabs.isSelectable(idx) {
		return
	}
	if b.viewExtent <= 0 {
		b.pendingReveal = true
		return
	}
	b.pendingReveal = false
	start, end := b.rawTabSpan(idx)
	if start < b.scrollOffset {
		b.setScrollOffset(start)
	} else if end > b.scrollOffset+b.viewExtent {
		b.setScrollOffset(end - b.viewExtent)
	}
}

func (b *tabBar) Scrolled(ev *fyne.ScrollEvent) {
	if b.maxScroll() <= 0 {
		return
	}
	var delta float32
	if b.tabs.Location == TabLocationTop {
		if ev.Scrolled.DX != 0 {
			delta = -ev.Scrolled.DX
		} else {
			delta = -ev.Scrolled.DY
		}
	} else {
		delta = -ev.Scrolled.DY
	}
	if delta == 0 {
		return
	}
	b.setScrollOffset(b.scrollOffset + delta)
}

func (b *tabBar) FocusGained() {
	b.focused = true
	b.Refresh()
	if b.tabs.onScroll != nil {
		b.tabs.onScroll()
	}
	scrollFocusedIntoView(b)
}

func (b *tabBar) FocusLost() {
	if !b.focused {
		return
	}
	b.focused = false
	b.Refresh()
	if b.tabs.onScroll != nil {
		b.tabs.onScroll()
	}
}

func (b *tabBar) TypedRune(_ rune) {}

func (b *tabBar) TypedKey(ev *fyne.KeyEvent) {
	n := len(b.tabs.Items)
	if n == 0 {
		return
	}
	cur := b.tabs.SelectedIndex()
	switch ev.Name {
	case fyne.KeyLeft, fyne.KeyUp:
		for i := cur - 1; i >= 0; i-- {
			if b.tabs.isSelectable(i) {
				b.tabs.SelectIndex(i)
				return
			}
		}
	case fyne.KeyRight, fyne.KeyDown:
		for i := cur + 1; i < n; i++ {
			if b.tabs.isSelectable(i) {
				b.tabs.SelectIndex(i)
				return
			}
		}
	case fyne.KeyHome:
		if idx := b.tabs.firstSelectableIndex(); idx >= 0 {
			b.tabs.SelectIndex(idx)
		}
	case fyne.KeyEnd:
		for i := n - 1; i >= 0; i-- {
			if b.tabs.isSelectable(i) {
				b.tabs.SelectIndex(i)
				return
			}
		}
	case fyne.KeyEscape:
		dismissTopOverlay(b)
	}
}

func (b *tabBar) Tapped(ev *fyne.PointEvent) {
	idx := b.indexAt(ev.Position)
	if !b.tabs.isSelectable(idx) {
		return
	}
	if cnv := fyne.CurrentApp().Driver().CanvasForObject(b); cnv != nil {
		cnv.Focus(b)
	}
	b.tabs.SelectIndex(idx)
}

func (b *tabBar) MouseIn(ev *desktop.MouseEvent) {
	b.updateHover(ev.Position)
}

func (b *tabBar) MouseMoved(ev *desktop.MouseEvent) {
	b.updateHover(ev.Position)
}

func (b *tabBar) MouseOut() {
	if b.hoveredIdx != -1 {
		b.hoveredIdx = -1
		b.Refresh()
	}
}

func (b *tabBar) updateHover(pos fyne.Position) {
	idx := b.indexAt(pos)
	if !b.tabs.isSelectable(idx) {
		idx = -1
	}
	if idx != b.hoveredIdx {
		b.hoveredIdx = idx
		b.Refresh()
	}
}

func (b *tabBar) baseRowHeight() float32 {
	textSize := b.Theme().Size(theme.SizeNameText)
	th := fyne.MeasureText("Mg", textSize, fyne.TextStyle{Bold: true}).Height
	return ceilPx(max(th+14, 34))
}

func (b *tabBar) headingRowHeight() float32 {
	capSize := b.Theme().Size(theme.SizeNameCaptionText)
	th := fyne.MeasureText("Mg", capSize, fyne.TextStyle{Bold: true}).Height
	return ceilPx(max(th+6, 20))
}

func (b *tabBar) itemHeight(idx int) float32 {
	if idx < 0 || idx >= len(b.tabs.Items) || b.tabs.Items[idx] == nil {
		return b.baseRowHeight()
	}
	item := b.tabs.Items[idx]
	if item.IsHeading {
		return b.headingRowHeight()
	}
	h := b.baseRowHeight()
	if item.Leading != nil {
		h = max(h, ceilPx(item.Leading.MinSize().Height+10))
	}
	if item.Trailing != nil {
		h = max(h, ceilPx(item.Trailing.MinSize().Height+10))
	}
	return h
}

func (b *tabBar) topRowHeight() float32 {
	h := b.baseRowHeight()
	for _, item := range b.tabs.Items {
		if item == nil || item.IsHeading {
			continue
		}
		if item.Leading != nil {
			h = max(h, ceilPx(item.Leading.MinSize().Height+10))
		}
		if item.Trailing != nil {
			h = max(h, ceilPx(item.Trailing.MinSize().Height+10))
		}
	}
	return h
}

func (b *tabBar) topBarHeight() float32 {
	return b.tabs.BarPadding.Top + b.topRowHeight() + b.tabs.BarPadding.Bottom
}

func (b *tabBar) itemContentWidth(item *TabItem) float32 {
	if item == nil {
		return 88
	}
	th := b.Theme()
	if item.IsHeading {
		capSize := th.Size(theme.SizeNameCaptionText)
		tw := fyne.MeasureText(item.Text, capSize, fyne.TextStyle{Bold: true}).Width
		return ceilPx(tw + 16)
	}

	textSize := th.Size(theme.SizeNameText)
	w := float32(24) // 12px left + 12px right inner padding
	if item.Leading != nil {
		w += item.Leading.MinSize().Width + tabAccGap
	}
	w += fyne.MeasureText(item.Text, textSize, fyne.TextStyle{Bold: true}).Width
	if item.Trailing != nil {
		w += tabAccGap + item.Trailing.MinSize().Width
	} else if item.TrailingText != "" {
		metaSize := max(textSize-2, 11)
		w += tabAccGap + fyne.MeasureText(item.TrailingText, metaSize, fyne.TextStyle{Monospace: true}).Width
	}
	return ceilPx(max(w, 88))
}

type tabSpan struct {
	start float32
	size  float32
}

func (b *tabBar) computeLeadingSpans() ([]tabSpan, float32) {
	n := len(b.tabs.Items)
	spans := make([]tabSpan, n)
	y := b.tabs.BarPadding.Top
	prevWasTab := false

	for i, item := range b.tabs.Items {
		h := b.itemHeight(i)
		if item != nil && item.IsHeading {
			if i > 0 {
				y += tabHeadingTopGap
			}
			spans[i] = tabSpan{start: y, size: h}
			y += h + tabHeadingBotGap
			prevWasTab = false
			continue
		}
		if prevWasTab {
			y -= 1 // 1px overlapping shared border inside the same group
		}
		spans[i] = tabSpan{start: y, size: h}
		y += h
		prevWasTab = true
	}

	total := y + b.tabs.BarPadding.Bottom
	return spans, max(total, b.baseRowHeight())
}

func (b *tabBar) computeTopSpans() ([]tabSpan, float32) {
	n := len(b.tabs.Items)
	spans := make([]tabSpan, n)
	x := b.tabs.BarPadding.Left
	prevWasTab := false

	for i, item := range b.tabs.Items {
		w := b.itemContentWidth(item)
		if item != nil && item.IsHeading {
			if i > 0 {
				x += 10
			}
			spans[i] = tabSpan{start: x, size: w}
			x += w + 4
			prevWasTab = false
			continue
		}
		if prevWasTab {
			x -= 1 // 1px overlapping shared border inside the same group
		}
		spans[i] = tabSpan{start: x, size: w}
		x += w
		prevWasTab = true
	}

	total := x + b.tabs.BarPadding.Right
	return spans, max(total, 88)
}

func (b *tabBar) rawTabSpan(idx int) (start, end float32) {
	if idx < 0 || idx >= len(b.tabs.Items) {
		return 0, 0
	}
	var spans []tabSpan
	if b.tabs.Location == TabLocationLeading {
		spans, _ = b.computeLeadingSpans()
	} else {
		spans, _ = b.computeTopSpans()
	}
	return spans[idx].start, spans[idx].start + spans[idx].size
}

func (b *tabBar) effectiveLeadingWidth() float32 {
	if !b.tabs.hasContent() && b.Size().Width > 0 {
		return b.Size().Width
	}
	return b.leadingWidth()
}

func (b *tabBar) tabRect(idx int) (fyne.Position, fyne.Size) {
	if idx < 0 || idx >= len(b.tabs.Items) {
		return fyne.NewPos(0, 0), fyne.NewSize(0, 0)
	}
	if b.tabs.Location == TabLocationLeading {
		spans, _ := b.computeLeadingSpans()
		pad := b.tabs.BarPadding
		w := max(b.effectiveLeadingWidth()-pad.Left-pad.Right, 0)
		return fyne.NewPos(pad.Left, spans[idx].start-b.scrollOffset), fyne.NewSize(w, spans[idx].size)
	}

	spans, _ := b.computeTopSpans()
	return fyne.NewPos(spans[idx].start-b.scrollOffset, b.tabs.BarPadding.Top), fyne.NewSize(spans[idx].size, b.topRowHeight())
}

func (b *tabBar) indexAt(pos fyne.Position) int {
	sz := b.Size()
	if pos.X < 0 || pos.Y < 0 || pos.X > sz.Width || pos.Y > sz.Height {
		return -1
	}
	for i := range b.tabs.Items {
		if !b.tabs.isSelectable(i) {
			continue
		}
		p, s := b.tabRect(i)
		if pos.X >= p.X && pos.X <= p.X+s.Width && pos.Y >= p.Y && pos.Y <= p.Y+s.Height {
			return i
		}
	}
	return -1
}

func (b *tabBar) topWidth() float32 {
	_, total := b.computeTopSpans()
	return total
}

func (b *tabBar) leadingWidth() float32 {
	if b.tabs.BarWidth > 0 {
		return ceilPx(b.tabs.BarWidth)
	}
	pad := b.tabs.BarPadding
	var maxContent float32 = 148
	for _, item := range b.tabs.Items {
		if item == nil {
			continue
		}
		w := b.itemContentWidth(item)
		if w > maxContent {
			maxContent = w
		}
	}
	return ceilPx(pad.Left + maxContent + pad.Right)
}

func (b *tabBar) leadingHeight() float32 {
	_, total := b.computeLeadingSpans()
	return total
}

func (b *tabBar) CreateRenderer() fyne.WidgetRenderer {
	r := &tabBarRenderer{bar: b}
	r.Refresh()
	return r
}

type tabVisual struct {
	bg          *canvas.Rectangle
	txt         *canvas.Text
	trailingTxt *canvas.Text
}

type tabBarRenderer struct {
	bar     *tabBar
	visuals []tabVisual
	objects []fyne.CanvasObject
}

func (r *tabBarRenderer) MinSize() fyne.Size {
	if r.bar.tabs.Location == TabLocationLeading {
		return fyne.NewSize(r.bar.leadingWidth(), r.bar.baseRowHeight())
	}
	return fyne.NewSize(r.bar.baseRowHeight(), r.bar.topBarHeight())
}

func (r *tabBarRenderer) Layout(_ fyne.Size) {
	isLeading := r.bar.tabs.Location == TabLocationLeading
	var spans []tabSpan
	if isLeading {
		spans, _ = r.bar.computeLeadingSpans()
	} else {
		spans, _ = r.bar.computeTopSpans()
	}

	pad := r.bar.tabs.BarPadding
	leadW := max(r.bar.effectiveLeadingWidth()-pad.Left-pad.Right, 0)
	topH := r.bar.topRowHeight()

	for i, vis := range r.visuals {
		item := r.bar.tabs.Items[i]
		if item == nil {
			continue
		}

		var pos fyne.Position
		var sz fyne.Size
		if isLeading {
			pos = fyne.NewPos(pad.Left, spans[i].start-r.bar.scrollOffset)
			sz = fyne.NewSize(leadW, spans[i].size)
		} else {
			pos = fyne.NewPos(spans[i].start-r.bar.scrollOffset, pad.Top)
			sz = fyne.NewSize(spans[i].size, topH)
		}

		if item.IsHeading {
			vis.bg.Hide()
			vis.trailingTxt.Hide()
			tm := vis.txt.MinSize()
			vis.txt.Alignment = fyne.TextAlignLeading
			textX := pos.X
			if !isLeading || (!r.bar.tabs.Borderless && pad.Left == 0) {
				textX = pos.X + 8
			}
			textY := snapPx(pos.Y + (sz.Height-tm.Height)/2)
			vis.txt.Move(fyne.NewPos(textX, textY))
			vis.txt.Resize(fyne.NewSize(max(sz.Width-(textX-pos.X), 0), ceilPx(tm.Height)))
			continue
		}

		vis.bg.Show()
		vis.bg.Move(pos)
		vis.bg.Resize(sz)

		leftX := pos.X + 12
		rightX := max(pos.X+sz.Width-12, leftX)

		if item.Leading != nil {
			lm := item.Leading.MinSize()
			item.Leading.Move(fyne.NewPos(leftX, snapPx(pos.Y+(sz.Height-lm.Height)/2)))
			item.Leading.Resize(lm)
			item.Leading.Show()
			leftX += lm.Width + tabAccGap
		}

		if item.Trailing != nil {
			vis.trailingTxt.Hide()
			rm := item.Trailing.MinSize()
			tx := max(rightX-rm.Width, leftX)
			item.Trailing.Move(fyne.NewPos(tx, snapPx(pos.Y+(sz.Height-rm.Height)/2)))
			item.Trailing.Resize(rm)
			item.Trailing.Show()
			rightX = max(tx-tabAccGap, leftX)
		} else if item.TrailingText != "" {
			vis.trailingTxt.Show()
			rm := vis.trailingTxt.MinSize()
			tx := max(rightX-rm.Width, leftX)
			vis.trailingTxt.Move(fyne.NewPos(tx, snapPx(pos.Y+(sz.Height-rm.Height)/2)))
			vis.trailingTxt.Resize(fyne.NewSize(max(rightX-tx, 0), ceilPx(rm.Height)))
			rightX = max(tx-tabAccGap, leftX)
		} else {
			vis.trailingTxt.Hide()
		}

		tm := vis.txt.MinSize()
		textY := snapPx(pos.Y + (sz.Height-tm.Height)/2)
		if isLeading || item.Leading != nil || item.Trailing != nil || item.TrailingText != "" {
			vis.txt.Alignment = fyne.TextAlignLeading
			vis.txt.Move(fyne.NewPos(leftX, textY))
			vis.txt.Resize(fyne.NewSize(max(rightX-leftX, 0), ceilPx(tm.Height)))
		} else {
			vis.txt.Alignment = fyne.TextAlignCenter
			vis.txt.Move(fyne.NewPos(pos.X, textY))
			vis.txt.Resize(fyne.NewSize(sz.Width, ceilPx(tm.Height)))
		}
	}
}

func (r *tabBarRenderer) Refresh() {
	th := r.bar.Theme()
	textSize := th.Size(theme.SizeNameText)
	capSize := th.Size(theme.SizeNameCaptionText)
	metaSize := max(textSize-2, 11)

	normalBg := resolveColor(th, theme.ColorNameBackground, PaletteOriginal.Background)
	accent := roleColor(th, r.bar.tabs.activeRole())
	info := resolveColor(th, ColorNameInfo, PaletteOriginal.Info)
	fg := resolveColor(th, theme.ColorNameForeground, PaletteOriginal.Foreground)
	white := color.NRGBA{R: 0xff, G: 0xff, B: 0xff, A: 0xff}

	hoverFill := withAlpha(white, 0x1e)
	unselectedBorder := withAlpha(info, 0x44)
	hoverBorder := withAlpha(white, 0x77)

	n := len(r.bar.tabs.Items)
	if len(r.visuals) != n {
		r.visuals = make([]tabVisual, n)
		for i := range r.visuals {
			bg := canvas.NewRectangle(color.Transparent)
			bg.CornerRadius = 0
			bg.StrokeWidth = 1

			txt := canvas.NewText("", fg)
			trailingTxt := canvas.NewText("", info)
			trailingTxt.Alignment = fyne.TextAlignTrailing
			trailingTxt.TextStyle = fyne.TextStyle{Monospace: true}

			r.visuals[i] = tabVisual{bg: bg, txt: txt, trailingTxt: trailingTxt}
		}
	}

	sel := r.bar.tabs.SelectedIndex()
	for i, vis := range r.visuals {
		item := r.bar.tabs.Items[i]
		if item == nil {
			continue
		}

		if item.IsHeading {
			vis.txt.Text = item.Text
			vis.txt.TextSize = capSize
			vis.txt.TextStyle = fyne.TextStyle{Bold: true}
			vis.txt.Color = roleColor(th, r.bar.tabs.itemRole(item))
			vis.txt.Refresh()
			continue
		}

		vis.txt.Text = item.Text
		vis.txt.TextSize = textSize
		vis.trailingTxt.Text = item.TrailingText
		vis.trailingTxt.TextSize = metaSize

		switch {
		case i == sel:
			vis.bg.FillColor = normalBg
			vis.bg.StrokeColor = accent
			if r.bar.focused {
				vis.bg.StrokeWidth = 2
			} else {
				vis.bg.StrokeWidth = 1
			}
			vis.txt.TextStyle = fyne.TextStyle{Bold: true}
			vis.txt.Color = accent
			vis.trailingTxt.Color = accent
		case i == r.bar.hoveredIdx:
			vis.bg.FillColor = hoverFill
			vis.bg.StrokeColor = hoverBorder
			vis.bg.StrokeWidth = 1
			vis.txt.TextStyle = fyne.TextStyle{Bold: item.Highlight}
			vis.txt.Color = white
			vis.trailingTxt.Color = white
		default:
			vis.bg.FillColor = normalBg
			vis.bg.StrokeColor = unselectedBorder
			vis.bg.StrokeWidth = 1
			vis.txt.TextStyle = fyne.TextStyle{Bold: item.Highlight}
			if item.Highlight {
				itemAccent := roleColor(th, r.bar.tabs.itemRole(item))
				vis.txt.Color = itemAccent
				vis.trailingTxt.Color = itemAccent
			} else {
				vis.txt.Color = info
				vis.trailingTxt.Color = info
			}
		}

		vis.bg.Refresh()
		vis.txt.Refresh()
		vis.trailingTxt.Refresh()
		if item.Leading != nil {
			item.Leading.Refresh()
		}
		if item.Trailing != nil {
			item.Trailing.Refresh()
		}
	}

	// Z-order: headings & inactive tabs -> active tab on top so its role frame wins shared borders.
	r.objects = r.objects[:0]
	appendItemObjs := func(i int) {
		item := r.bar.tabs.Items[i]
		if item == nil {
			return
		}
		vis := r.visuals[i]
		if item.IsHeading {
			r.objects = append(r.objects, vis.txt)
			return
		}
		r.objects = append(r.objects, vis.bg, vis.txt, vis.trailingTxt)
		if item.Leading != nil {
			r.objects = append(r.objects, item.Leading)
		}
		if item.Trailing != nil {
			r.objects = append(r.objects, item.Trailing)
		}
	}

	for i := range r.visuals {
		if i == sel {
			continue
		}
		appendItemObjs(i)
	}
	if sel >= 0 && sel < len(r.visuals) {
		appendItemObjs(sel)
	}

	r.Layout(r.bar.Size())
}

func (r *tabBarRenderer) Objects() []fyne.CanvasObject { return r.objects }
func (r *tabBarRenderer) Destroy()                     {}

// --- Overflow Scroll Stepper Button (◀ / ▶ / ▲ / ▼) ---

type tabNavBtn struct {
	widget.DisableableWidget

	dir      string // "left", "right", "up", "down"
	onTapped func()
	hovered  bool
	pressed  bool
}

var (
	_ fyne.Tappable     = (*tabNavBtn)(nil)
	_ fyne.Disableable  = (*tabNavBtn)(nil)
	_ desktop.Hoverable = (*tabNavBtn)(nil)
	_ desktop.Mouseable = (*tabNavBtn)(nil)
)

func newTabNavBtn(dir string, onTapped func()) *tabNavBtn {
	b := &tabNavBtn{
		dir:      dir,
		onTapped: onTapped,
	}
	b.ExtendBaseWidget(b)
	return b
}

func (b *tabNavBtn) setDirection(dir string) {
	if b.dir == dir {
		return
	}
	b.dir = dir
	b.Refresh()
}

func (b *tabNavBtn) Tapped(_ *fyne.PointEvent) {
	if b.Disabled() {
		return
	}
	if b.onTapped != nil {
		b.onTapped()
	}
}

func (b *tabNavBtn) MouseIn(_ *desktop.MouseEvent) {
	if b.Disabled() {
		return
	}
	b.hovered = true
	b.Refresh()
}

func (b *tabNavBtn) MouseMoved(_ *desktop.MouseEvent) {}

func (b *tabNavBtn) MouseOut() {
	if !b.hovered && !b.pressed {
		return
	}
	b.hovered = false
	b.pressed = false
	b.Refresh()
}

func (b *tabNavBtn) MouseDown(_ *desktop.MouseEvent) {
	if b.Disabled() {
		return
	}
	b.pressed = true
	b.Refresh()
}

func (b *tabNavBtn) MouseUp(_ *desktop.MouseEvent) {
	if !b.pressed {
		return
	}
	b.pressed = false
	b.Refresh()
}

func (b *tabNavBtn) CreateRenderer() fyne.WidgetRenderer {
	bg := canvas.NewRectangle(color.Transparent)
	bg.CornerRadius = 0
	bg.StrokeWidth = 1

	icon := &canvas.Image{FillMode: canvas.ImageFillContain}
	r := &tabNavBtnRenderer{
		btn:     b,
		bg:      bg,
		icon:    icon,
		objects: []fyne.CanvasObject{bg, icon},
	}
	r.Refresh()
	return r
}

type tabNavBtnRenderer struct {
	btn       *tabNavBtn
	bg        *canvas.Rectangle
	icon      *canvas.Image
	lastDir   string
	lastColor color.NRGBA
	objects   []fyne.CanvasObject
}

func (r *tabNavBtnRenderer) MinSize() fyne.Size {
	return fyne.NewSize(tabNavWidth, tabNavHeight)
}

func (r *tabNavBtnRenderer) Layout(size fyne.Size) {
	r.bg.Move(fyne.NewPos(0, 0))
	r.bg.Resize(size)

	const iconSize float32 = 9
	r.icon.Move(fyne.NewPos((size.Width-iconSize)/2, (size.Height-iconSize)/2))
	r.icon.Resize(fyne.NewSize(iconSize, iconSize))
}

func (r *tabNavBtnRenderer) Refresh() {
	th := r.btn.Theme()
	bgDark := resolveColor(th, theme.ColorNameBackground, PaletteOriginal.Background)
	info := resolveColor(th, ColorNameInfo, PaletteOriginal.Info)
	disabled := resolveColor(th, ColorNameDisabled, PaletteOriginal.Disabled)
	white := color.NRGBA{R: 0xff, G: 0xff, B: 0xff, A: 0xff}

	unselectedBorder := withAlpha(info, 0x44)

	var fill, stroke, iconCol color.Color
	switch {
	case r.btn.Disabled():
		fill = bgDark
		stroke = withAlpha(disabled, 0x66)
		iconCol = disabled
	case r.btn.pressed:
		fill = info
		stroke = info
		iconCol = bgDark
	case r.btn.hovered:
		fill = withAlpha(white, 0x1e)
		stroke = white
		iconCol = white
	default:
		fill = bgDark
		stroke = unselectedBorder
		iconCol = info
	}

	r.bg.FillColor = fill
	r.bg.StrokeColor = stroke

	ic := color.NRGBAModel.Convert(iconCol).(color.NRGBA)
	if r.icon.Resource == nil || r.lastDir != r.btn.dir || r.lastColor != ic {
		r.lastDir = r.btn.dir
		r.lastColor = ic
		pts := "9,2 2,6 9,10" // left
		switch r.btn.dir {
		case "right":
			pts = "3,2 10,6 3,10"
		case "up":
			pts = "2,9 6,2 10,9"
		case "down":
			pts = "2,3 10,3 6,10"
		}
		name := fmt.Sprintf("eva-tab-nav-%s-%02x%02x%02x%02x.svg", r.btn.dir, ic.R, ic.G, ic.B, ic.A)
		r.icon.Resource = triangleSVG(name, pts, ic)
	}

	r.bg.Refresh()
	r.icon.Refresh()
}

func (r *tabNavBtnRenderer) Objects() []fyne.CanvasObject { return r.objects }
func (r *tabNavBtnRenderer) Destroy()                     {}

func blendColor(base, tint color.Color, ratio float64) color.NRGBA {
	b := color.NRGBAModel.Convert(base).(color.NRGBA)
	t := color.NRGBAModel.Convert(tint).(color.NRGBA)
	mix := func(x, y uint8) uint8 {
		v := float64(x)*(1-ratio) + float64(y)*ratio
		return uint8(max(0, min(255, v+0.5)))
	}
	return color.NRGBA{
		R: mix(b.R, t.R),
		G: mix(b.G, t.G),
		B: mix(b.B, t.B),
		A: b.A,
	}
}
