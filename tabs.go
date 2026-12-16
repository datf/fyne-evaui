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

// TabItem pairs a tab header label with its panel content.
type TabItem struct {
	Text    string
	Content fyne.CanvasObject
}

// NewTabItem constructs a TabItem.
func NewTabItem(text string, content fyne.CanvasObject) *TabItem {
	return &TabItem{
		Text:    text,
		Content: content,
	}
}

// Tabs is an EVA-UI tabbed container supporting scrollable horizontal and vertical
// tab strips, overlapping 1px borders, a normal-background active tab and pane,
// and full keyboard navigation.
type Tabs struct {
	widget.BaseWidget

	Items      []*TabItem
	Location   TabLocation
	OnSelected func(*TabItem)

	selected int
	bar      *tabBar
	barClip  *container.Clip
	prevBtn  *tabNavBtn
	nextBtn  *tabNavBtn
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

// SelectedIndex returns the active tab index, or -1 if there are no items.
func (t *Tabs) SelectedIndex() int {
	if len(t.Items) == 0 {
		return -1
	}
	return max(0, min(t.selected, len(t.Items)-1))
}

// Selected returns the currently active TabItem, or nil if empty.
func (t *Tabs) Selected() *TabItem {
	idx := t.SelectedIndex()
	if idx < 0 {
		return nil
	}
	return t.Items[idx]
}

// SelectIndex activates the tab at idx, scrolls it into view, and fires OnSelected if it changed.
func (t *Tabs) SelectIndex(idx int) {
	if idx < 0 || idx >= len(t.Items) {
		return
	}
	if t.selected == idx {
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

// Append adds a new tab item and refreshes the container.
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
	} else {
		if t.prevBtn.Disabled() {
			t.prevBtn.Enable()
		}
	}

	if t.bar.scrollOffset >= maxOff-0.5 {
		if !t.nextBtn.Disabled() {
			t.nextBtn.Disable()
		}
	} else {
		if t.nextBtn.Disabled() {
			t.nextBtn.Enable()
		}
	}
}

func (t *Tabs) CreateRenderer() fyne.WidgetRenderer {
	paneBg := canvas.NewRectangle(color.Transparent)
	paneBg.CornerRadius = 0
	paneBg.StrokeWidth = 1

	stripBg := canvas.NewRectangle(color.Transparent)
	stripBg.CornerRadius = 0
	stripBg.StrokeWidth = 1

	r := &tabsRenderer{
		tabs:    t,
		paneBg:  paneBg,
		stripBg: stripBg,
	}
	r.Refresh()
	return r
}

type tabsRenderer struct {
	tabs      *Tabs
	paneBg    *canvas.Rectangle
	stripBg   *canvas.Rectangle
	itemCount int
	objects   []fyne.CanvasObject
}

const (
	tabRowHeight  float32 = 36
	tabContentPad float32 = 12
	tabNavWidth   float32 = 26
	tabNavHeight  float32 = 24
)

func (r *tabsRenderer) MinSize() fyne.Size {
	var maxCW, maxCH float32
	for _, item := range r.tabs.Items {
		if item == nil || item.Content == nil {
			continue
		}
		cm := item.Content.MinSize()
		maxCW = max(maxCW, cm.Width)
		maxCH = max(maxCH, cm.Height)
	}

	paneMinW := maxCW + 2 + tabContentPad*2
	paneMinH := maxCH + 2 + tabContentPad*2

	// Cap the tab strip's contribution along its scroll axis so long tab lists
	// scroll cleanly instead of forcing the window wider/taller than the viewport.
	if r.tabs.Location == TabLocationLeading {
		barW := r.tabs.bar.leadingWidth()
		minBarH := min(r.tabs.bar.leadingHeight(), 120)
		return fyne.NewSize((barW-1)+paneMinW, max(minBarH, paneMinH))
	}

	minBarW := min(r.tabs.bar.topWidth(), 180)
	return fyne.NewSize(max(minBarW, paneMinW), (tabRowHeight-1)+paneMinH)
}

func (r *tabsRenderer) Layout(size fyne.Size) {
	var contentPos fyne.Position
	var contentSize fyne.Size

	if r.tabs.Location == TabLocationLeading {
		barW := r.tabs.bar.leadingWidth()
		totalH := r.tabs.bar.leadingHeight()

		r.stripBg.Move(fyne.NewPos(0, 0))
		r.stripBg.Resize(fyne.NewSize(barW, size.Height))

		// Pane starts 1px left of barW so the active tab border overlaps cleanly.
		r.paneBg.Move(fyne.NewPos(barW-1, 0))
		r.paneBg.Resize(fyne.NewSize(max(size.Width-(barW-1), 0), size.Height))

		overflow := totalH > size.Height+0.5 && size.Height > tabNavHeight*2+20
		if overflow {
			r.tabs.prevBtn.setDirection("up")
			r.tabs.nextBtn.setDirection("down")
			r.tabs.prevBtn.Show()
			r.tabs.nextBtn.Show()

			r.tabs.prevBtn.Move(fyne.NewPos(0, 0))
			r.tabs.prevBtn.Resize(fyne.NewSize(barW, tabNavHeight))

			r.tabs.nextBtn.Move(fyne.NewPos(0, size.Height-tabNavHeight))
			r.tabs.nextBtn.Resize(fyne.NewSize(barW, tabNavHeight))

			clipY := tabNavHeight - 1
			clipH := max(size.Height-(tabNavHeight-1)*2, 0)
			r.tabs.barClip.Move(fyne.NewPos(0, clipY))
			r.tabs.barClip.Resize(fyne.NewSize(barW+1, clipH))
			r.tabs.bar.syncViewport(clipH, totalH)
		} else {
			r.tabs.prevBtn.Hide()
			r.tabs.nextBtn.Hide()

			r.tabs.barClip.Move(fyne.NewPos(0, 0))
			r.tabs.barClip.Resize(fyne.NewSize(barW+1, size.Height))
			r.tabs.bar.syncViewport(size.Height, totalH)
		}

		contentPos = fyne.NewPos(barW+tabContentPad, 1+tabContentPad)
		contentSize = fyne.NewSize(
			max(size.Width-barW-1-tabContentPad*2, 0),
			max(size.Height-2-tabContentPad*2, 0),
		)
	} else {
		totalW := r.tabs.bar.topWidth()

		r.stripBg.Move(fyne.NewPos(0, 0))
		r.stripBg.Resize(fyne.NewSize(size.Width, tabRowHeight))

		r.paneBg.Move(fyne.NewPos(0, tabRowHeight-1))
		r.paneBg.Resize(fyne.NewSize(size.Width, max(size.Height-(tabRowHeight-1), 0)))

		overflow := totalW > size.Width+0.5 && size.Width > tabNavWidth*2+20
		if overflow {
			r.tabs.prevBtn.setDirection("left")
			r.tabs.nextBtn.setDirection("right")
			r.tabs.prevBtn.Show()
			r.tabs.nextBtn.Show()

			r.tabs.prevBtn.Move(fyne.NewPos(0, 0))
			r.tabs.prevBtn.Resize(fyne.NewSize(tabNavWidth, tabRowHeight))

			r.tabs.nextBtn.Move(fyne.NewPos(size.Width-tabNavWidth, 0))
			r.tabs.nextBtn.Resize(fyne.NewSize(tabNavWidth, tabRowHeight))

			clipX := tabNavWidth - 1
			clipW := max(size.Width-(tabNavWidth-1)*2, 0)
			r.tabs.barClip.Move(fyne.NewPos(clipX, 0))
			r.tabs.barClip.Resize(fyne.NewSize(clipW, tabRowHeight+1))
			r.tabs.bar.syncViewport(clipW, totalW)
		} else {
			r.tabs.prevBtn.Hide()
			r.tabs.nextBtn.Hide()

			r.tabs.barClip.Move(fyne.NewPos(0, 0))
			r.tabs.barClip.Resize(fyne.NewSize(size.Width, tabRowHeight+1))
			r.tabs.bar.syncViewport(size.Width, totalW)
		}

		contentPos = fyne.NewPos(1+tabContentPad, tabRowHeight+tabContentPad)
		contentSize = fyne.NewSize(
			max(size.Width-2-tabContentPad*2, 0),
			max(size.Height-tabRowHeight-1-tabContentPad*2, 0),
		)
	}

	r.tabs.syncNavButtons()

	sel := r.tabs.SelectedIndex()
	for i, item := range r.tabs.Items {
		if item == nil || item.Content == nil {
			continue
		}
		if i == sel {
			item.Content.Move(contentPos)
			item.Content.Resize(contentSize)
			item.Content.Show()
		} else {
			item.Content.Hide()
		}
	}
}

func (r *tabsRenderer) Refresh() {
	if r.itemCount != len(r.tabs.Items) || len(r.objects) == 0 {
		r.rebuildObjects()
	}

	th := r.tabs.Theme()
	normalBg := resolveColor(th, theme.ColorNameBackground, PaletteOriginal.Background)
	panelBg := resolveColor(th, ColorNamePanel, PaletteOriginal.Panel)
	amber := resolveColor(th, ColorNameAmber, PaletteOriginal.Amber)
	border := resolveColor(th, ColorNameBorder, PaletteOriginal.Border)

	paneBorder := withAlpha(border, 0x77)
	stripFill := blendColor(panelBg, amber, 0.04)

	r.paneBg.FillColor = normalBg
	r.paneBg.StrokeColor = paneBorder
	r.paneBg.Refresh()

	r.stripBg.FillColor = stripFill
	r.stripBg.StrokeColor = paneBorder
	r.stripBg.Refresh()

	r.tabs.bar.Refresh()
	r.tabs.barClip.Refresh()
	r.tabs.prevBtn.Refresh()
	r.tabs.nextBtn.Refresh()
	r.Layout(r.tabs.Size())

	if active := r.tabs.Selected(); active != nil && active.Content != nil {
		active.Content.Refresh()
	}
}

func (r *tabsRenderer) rebuildObjects() {
	r.itemCount = len(r.tabs.Items)
	// Z-order: paneBg -> stripBg -> clipped tabBar (overlaps pane border) -> overflow steppers -> active content.
	r.objects = r.objects[:0]
	r.objects = append(r.objects, r.paneBg, r.stripBg, r.tabs.barClip, r.tabs.prevBtn, r.tabs.nextBtn)
	for _, item := range r.tabs.Items {
		if item != nil && item.Content != nil {
			r.objects = append(r.objects, item.Content)
		}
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
	b.tabs.syncNavButtons()
}

func (b *tabBar) stepScroll(dir float32) {
	step := b.viewExtent * 0.6
	if b.tabs.Location == TabLocationLeading {
		step = max(step, tabRowHeight*2)
	} else {
		step = max(step, 96)
	}
	b.setScrollOffset(b.scrollOffset + dir*step)
}

func (b *tabBar) revealIndex(idx int) {
	if idx < 0 || idx >= len(b.tabs.Items) {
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
}

func (b *tabBar) FocusLost() {
	if !b.focused {
		return
	}
	b.focused = false
	b.Refresh()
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
		if cur > 0 {
			b.tabs.SelectIndex(cur - 1)
		}
	case fyne.KeyRight, fyne.KeyDown:
		if cur < n-1 {
			b.tabs.SelectIndex(cur + 1)
		}
	case fyne.KeyHome:
		b.tabs.SelectIndex(0)
	case fyne.KeyEnd:
		b.tabs.SelectIndex(n - 1)
	case fyne.KeyEscape:
		dismissTopOverlay(b)
	}
}

func (b *tabBar) Tapped(ev *fyne.PointEvent) {
	idx := b.indexAt(ev.Position)
	if idx < 0 {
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
	if idx != b.hoveredIdx {
		b.hoveredIdx = idx
		b.Refresh()
	}
}

func (b *tabBar) rawTabSpan(idx int) (start, end float32) {
	if b.tabs.Location == TabLocationLeading {
		y := float32(idx) * (tabRowHeight - 1)
		return y, y + tabRowHeight
	}
	var x float32
	for i := 0; i < idx; i++ {
		x += b.topTabWidth(i) - 1
	}
	return x, x + b.topTabWidth(idx)
}

func (b *tabBar) tabRect(idx int) (fyne.Position, fyne.Size) {
	if b.tabs.Location == TabLocationLeading {
		w := b.leadingWidth()
		y := float32(idx)*(tabRowHeight-1) - b.scrollOffset
		return fyne.NewPos(0, y), fyne.NewSize(w, tabRowHeight)
	}

	var x float32
	for i := 0; i < idx; i++ {
		x += b.topTabWidth(i) - 1
	}
	return fyne.NewPos(x-b.scrollOffset, 0), fyne.NewSize(b.topTabWidth(idx), tabRowHeight)
}

func (b *tabBar) indexAt(pos fyne.Position) int {
	sz := b.Size()
	if pos.X < 0 || pos.Y < 0 || pos.X > sz.Width || pos.Y > sz.Height {
		return -1
	}
	for i := range b.tabs.Items {
		p, s := b.tabRect(i)
		if pos.X >= p.X && pos.X <= p.X+s.Width && pos.Y >= p.Y && pos.Y <= p.Y+s.Height {
			return i
		}
	}
	return -1
}

func (b *tabBar) topTabWidth(idx int) float32 {
	if idx < 0 || idx >= len(b.tabs.Items) || b.tabs.Items[idx] == nil {
		return 88
	}
	textSize := b.Theme().Size(theme.SizeNameText)
	// Measure bold width so tabs never shift width when toggled active/inactive.
	tw := fyne.MeasureText(b.tabs.Items[idx].Text, textSize, fyne.TextStyle{Bold: true}).Width
	return max(tw+24, 88)
}

func (b *tabBar) topWidth() float32 {
	if len(b.tabs.Items) == 0 {
		return 88
	}
	var w float32
	for i := range b.tabs.Items {
		w += b.topTabWidth(i)
		if i > 0 {
			w -= 1 // 1px overlapping shared border
		}
	}
	return w
}

func (b *tabBar) leadingWidth() float32 {
	textSize := b.Theme().Size(theme.SizeNameText)
	style := fyne.TextStyle{Bold: true}
	var maxW float32 = 148
	for _, item := range b.tabs.Items {
		if item == nil {
			continue
		}
		tw := fyne.MeasureText(item.Text, textSize, style).Width + 28
		if tw > maxW {
			maxW = tw
		}
	}
	return maxW
}

func (b *tabBar) leadingHeight() float32 {
	n := len(b.tabs.Items)
	if n == 0 {
		return tabRowHeight
	}
	return float32(n)*tabRowHeight - float32(n-1)
}

func (b *tabBar) CreateRenderer() fyne.WidgetRenderer {
	r := &tabBarRenderer{
		bar:    b,
		bridge: canvas.NewRectangle(color.Transparent),
	}
	r.Refresh()
	return r
}

type tabVisual struct {
	bg  *canvas.Rectangle
	txt *canvas.Text
}

type tabBarRenderer struct {
	bar     *tabBar
	visuals []tabVisual
	bridge  *canvas.Rectangle // Erases the shared 1px border between active tab and paneBg
	objects []fyne.CanvasObject
}

func (r *tabBarRenderer) MinSize() fyne.Size {
	if r.bar.tabs.Location == TabLocationLeading {
		return fyne.NewSize(r.bar.leadingWidth()+1, tabRowHeight)
	}
	return fyne.NewSize(tabRowHeight, tabRowHeight+1)
}

func (r *tabBarRenderer) Layout(_ fyne.Size) {
	sel := r.bar.tabs.SelectedIndex()
	for i, vis := range r.visuals {
		pos, sz := r.bar.tabRect(i)
		vis.bg.Move(pos)
		vis.bg.Resize(sz)

		tm := vis.txt.MinSize()
		if r.bar.tabs.Location == TabLocationLeading {
			vis.txt.Alignment = fyne.TextAlignLeading
			vis.txt.Move(fyne.NewPos(pos.X+12, pos.Y+(sz.Height-tm.Height)/2))
			vis.txt.Resize(fyne.NewSize(max(sz.Width-20, 0), tm.Height))
		} else {
			vis.txt.Alignment = fyne.TextAlignCenter
			vis.txt.Move(fyne.NewPos(pos.X, pos.Y+(sz.Height-tm.Height)/2))
			vis.txt.Resize(fyne.NewSize(sz.Width, tm.Height))
		}
	}

	if sel >= 0 && sel < len(r.visuals) {
		pos, sz := r.bar.tabRect(sel)
		inset := float32(1)
		if r.bar.focused {
			inset = 2
		}

		r.bridge.Show()
		if r.bar.tabs.Location == TabLocationLeading {
			r.bridge.Move(fyne.NewPos(pos.X+sz.Width-2, pos.Y+inset))
			r.bridge.Resize(fyne.NewSize(3, max(sz.Height-inset*2, 0)))
		} else {
			r.bridge.Move(fyne.NewPos(pos.X+inset, pos.Y+sz.Height-2))
			r.bridge.Resize(fyne.NewSize(max(sz.Width-inset*2, 0), 3))
		}
	} else {
		r.bridge.Hide()
	}
}

func (r *tabBarRenderer) Refresh() {
	th := r.bar.Theme()
	textSize := th.Size(theme.SizeNameText)

	normalBg := resolveColor(th, theme.ColorNameBackground, PaletteOriginal.Background)
	panelBg := resolveColor(th, ColorNamePanel, PaletteOriginal.Panel)
	border := resolveColor(th, ColorNameBorder, PaletteOriginal.Border)
	amber := resolveColor(th, ColorNameAmber, PaletteOriginal.Amber)
	fg := resolveColor(th, theme.ColorNameForeground, PaletteOriginal.Foreground)
	muted := resolveColor(th, ColorNameMuted, PaletteOriginal.Muted)

	stripFill := blendColor(panelBg, amber, 0.04)
	hoverFill := blendColor(stripFill, amber, 0.08)
	paneBorder := withAlpha(border, 0x77)

	n := len(r.bar.tabs.Items)
	if len(r.visuals) != n {
		r.visuals = make([]tabVisual, n)
		for i := range r.visuals {
			bg := canvas.NewRectangle(color.Transparent)
			bg.CornerRadius = 0
			bg.StrokeWidth = 1

			txt := canvas.NewText("", fg)
			// txt.TextStyle = fyne.TextStyle{Monospace: true}

			r.visuals[i] = tabVisual{bg: bg, txt: txt}
		}
	}

	sel := r.bar.tabs.SelectedIndex()
	for i, vis := range r.visuals {
		if r.bar.tabs.Items[i] != nil {
			vis.txt.Text = r.bar.tabs.Items[i].Text
		}
		vis.txt.TextSize = textSize

		switch {
		case i == sel:
			vis.bg.FillColor = normalBg
			vis.bg.StrokeColor = amber
			if r.bar.focused {
				vis.bg.StrokeWidth = 2
			} else {
				vis.bg.StrokeWidth = 1
			}
			vis.txt.TextStyle = fyne.TextStyle{Bold: true}
			vis.txt.Color = amber
		case i == r.bar.hoveredIdx:
			vis.bg.FillColor = hoverFill
			vis.bg.StrokeColor = paneBorder
			vis.bg.StrokeWidth = 1
			vis.txt.TextStyle = fyne.TextStyle{Bold: false}
			vis.txt.Color = fg
		default:
			vis.bg.FillColor = stripFill
			vis.bg.StrokeColor = paneBorder
			vis.bg.StrokeWidth = 1
			vis.txt.TextStyle = fyne.TextStyle{Bold: false}
			vis.txt.Color = muted
		}

		vis.bg.Refresh()
		vis.txt.Refresh()
	}

	r.bridge.FillColor = normalBg
	r.bridge.Refresh()

	// Z-order: inactive tabs -> active tab + seam bridge on top.
	r.objects = r.objects[:0]
	for i, vis := range r.visuals {
		if i == sel {
			continue
		}
		r.objects = append(r.objects, vis.bg, vis.txt)
	}
	if sel >= 0 && sel < len(r.visuals) {
		r.objects = append(r.objects, r.visuals[sel].bg, r.bridge, r.visuals[sel].txt)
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
	panelBg := resolveColor(th, ColorNamePanel, PaletteOriginal.Panel)
	border := resolveColor(th, ColorNameBorder, PaletteOriginal.Border)
	amber := resolveColor(th, ColorNameAmber, PaletteOriginal.Amber)
	muted := resolveColor(th, ColorNameMuted, PaletteOriginal.Muted)

	stripFill := blendColor(panelBg, amber, 0.04)
	hoverFill := blendColor(stripFill, amber, 0.14)
	paneBorder := withAlpha(border, 0x77)

	var fill, stroke, iconCol color.Color
	switch {
	case r.btn.Disabled():
		fill = stripFill
		stroke = paneBorder
		iconCol = withAlpha(muted, 0x48)
	case r.btn.pressed:
		fill = amber
		stroke = amber
		iconCol = bgDark
	case r.btn.hovered:
		fill = hoverFill
		stroke = amber
		iconCol = amber
	default:
		fill = stripFill
		stroke = paneBorder
		iconCol = amber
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


