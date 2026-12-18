package evaui

import (
	"image/color"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
)

const (
	menuMaxHeight  float32 = 320
	menuHeaderH    float32 = 28
	menuViewportPd float32 = 8
)

// ShowContextMenu displays a standard *fyne.Menu styled in EVA-UI (RolePrimary) at pos on cnv.
// Drop-in replacement for widget.ShowPopUpMenuAtPosition.
func ShowContextMenu(menu *fyne.Menu, cnv fyne.Canvas, pos fyne.Position) *ContextMenu {
	return ShowContextMenuWithRole(menu, cnv, pos, RolePrimary)
}

// ShowContextMenuWithRole displays a standard *fyne.Menu styled with the given EVA-UI Role at pos on cnv.
func ShowContextMenuWithRole(menu *fyne.Menu, cnv fyne.Canvas, pos fyne.Position, role Role) *ContextMenu {
	if menu == nil || cnv == nil || len(menu.Items) == 0 {
		return nil
	}
	cm := &ContextMenu{
		canvas: cnv,
		role:   role,
	}
	cm.ExtendBaseWidget(cm)
	cm.showRoot(menu, pos)
	return cm
}

// ContextMenuArea wraps any Fyne CanvasObject so right-clicking it opens an EVA-UI context menu.
type ContextMenuArea struct {
	widget.BaseWidget

	Content   fyne.CanvasObject
	BuildMenu func() *fyne.Menu
}

var _ fyne.SecondaryTappable = (*ContextMenuArea)(nil)

// NewContextMenuArea attaches a right-click EVA-UI context menu to content.
func NewContextMenuArea(content fyne.CanvasObject, buildMenu func() *fyne.Menu) *ContextMenuArea {
	a := &ContextMenuArea{
		Content:   content,
		BuildMenu: buildMenu,
	}
	a.ExtendBaseWidget(a)
	return a
}

func (a *ContextMenuArea) TappedSecondary(ev *fyne.PointEvent) {
	if a.BuildMenu == nil {
		return
	}
	cnv := fyne.CurrentApp().Driver().CanvasForObject(a)
	if cnv == nil {
		return
	}
	ShowContextMenu(a.BuildMenu(), cnv, ev.AbsolutePosition)
}

func (a *ContextMenuArea) CreateRenderer() fyne.WidgetRenderer {
	return widget.NewSimpleRenderer(a.Content)
}

// ContextMenu is a single canvas overlay managing a root menu and any open submenu levels.
type ContextMenu struct {
	widget.BaseWidget

	OnDismiss func()

	canvas      fyne.Canvas
	role        Role
	levels      []*menuLevel
	activeLevel int
	shown       bool
}

var (
	_ fyne.Tappable          = (*ContextMenu)(nil)
	_ fyne.SecondaryTappable = (*ContextMenu)(nil)
	_ fyne.Focusable         = (*ContextMenu)(nil)
	_ fyne.Tabbable          = (*ContextMenu)(nil)
)

type menuLevel struct {
	menu   *fyne.Menu
	panel  *menuPanel
	pos    fyne.Position
	bounds fyne.Size
	source *fyne.MenuItem // Parent item that opened this level (nil for root)
}

func (cm *ContextMenu) showRoot(menu *fyne.Menu, pos fyne.Position) {
	lvl := cm.buildLevel(0, menu, nil)
	cnvSize := cm.canvas.Size()
	lvl.bounds = cm.panelSize(lvl.panel, cnvSize)
	lvl.pos = clampMenuPos(pos, lvl.bounds, cnvSize)

	cm.levels = []*menuLevel{lvl}
	cm.activeLevel = 0
	cm.shown = true

	cm.canvas.Overlays().Add(cm)
	cm.Resize(cnvSize)
	cm.Refresh()
	cm.canvas.Focus(cm)
}

// Hide closes the context menu and all open submenus.
func (cm *ContextMenu) Hide() {
	if !cm.shown {
		return
	}
	cm.shown = false
	cm.levels = nil
	cm.canvas.Overlays().Remove(cm)
	if cm.OnDismiss != nil {
		cm.OnDismiss()
	}
}

func (cm *ContextMenu) Tapped(_ *fyne.PointEvent) {
	cm.Hide()
}

func (cm *ContextMenu) TappedSecondary(_ *fyne.PointEvent) {
	cm.Hide()
}

func (cm *ContextMenu) AcceptsTab() bool { return true }
func (cm *ContextMenu) FocusGained()     {}
func (cm *ContextMenu) FocusLost()       {}
func (cm *ContextMenu) TypedRune(_ rune) {}

func (cm *ContextMenu) TypedKey(ev *fyne.KeyEvent) {
	if len(cm.levels) == 0 {
		return
	}
	lvlIdx := max(0, min(cm.activeLevel, len(cm.levels)-1))
	panel := cm.levels[lvlIdx].panel

	switch ev.Name {
	case fyne.KeyDown:
		panel.moveActive(1)
	case fyne.KeyUp:
		panel.moveActive(-1)
	case fyne.KeyHome:
		panel.selectEdge(true)
	case fyne.KeyEnd:
		panel.selectEdge(false)
	case fyne.KeyRight:
		if row := panel.activeRow(); row != nil && hasSubmenu(row.item) {
			cm.openSubmenu(lvlIdx, row, true)
		}
	case fyne.KeyLeft:
		if lvlIdx > 0 {
			cm.closeFromLevel(lvlIdx)
			cm.activeLevel = lvlIdx - 1
			cm.Refresh()
		}
	case fyne.KeyReturn, fyne.KeyEnter, fyne.KeySpace:
		if row := panel.activeRow(); row != nil {
			cm.activateRow(lvlIdx, row, true)
		}
	case fyne.KeyEscape:
		if lvlIdx > 0 {
			cm.closeFromLevel(lvlIdx)
			cm.activeLevel = lvlIdx - 1
			cm.Refresh()
		} else {
			cm.Hide()
		}
	case fyne.KeyTab:
		cm.Hide()
	}
}

func (cm *ContextMenu) buildLevel(levelIdx int, menu *fyne.Menu, source *fyne.MenuItem) *menuLevel {
	var hasCheck, hasSub bool
	for _, it := range menu.Items {
		if it == nil || it.IsSeparator {
			continue
		}
		if it.Checked {
			hasCheck = true
		}
		if hasSubmenu(it) {
			hasSub = true
		}
	}

	var panel *menuPanel
	rows := make([]*menuRow, 0, len(menu.Items))
	children := make([]fyne.CanvasObject, 0, len(menu.Items))

	for _, item := range menu.Items {
		if item == nil {
			continue
		}
		if item.IsSeparator {
			children = append(children, newMenuSeparator())
			continue
		}

		it := item
		rowIdx := len(rows)
		var row *menuRow
		row = newMenuRow(
			it,
			cm.role,
			hasCheck,
			hasSub,
			func() {
				if panel == nil {
					return
				}
				cm.activeLevel = levelIdx
				panel.setActive(rowIdx)
				if hasSubmenu(it) && !it.Disabled {
					cm.openSubmenu(levelIdx, row, false)
				} else {
					cm.closeFromLevel(levelIdx + 1)
				}
			},
			func() {
				cm.activateRow(levelIdx, row, false)
			},
		)
		rows = append(rows, row)
		children = append(children, row)
	}

	panel = newMenuPanel(menu.Label, cm.role, children, rows)
	return &menuLevel{
		menu:   menu,
		panel:  panel,
		source: source,
	}
}

func (cm *ContextMenu) activateRow(levelIdx int, row *menuRow, focusSubmenu bool) {
	if row == nil || row.item == nil || row.item.Disabled {
		return
	}
	if hasSubmenu(row.item) {
		cm.openSubmenu(levelIdx, row, focusSubmenu)
		return
	}
	action := row.item.Action
	cm.Hide()
	if action != nil {
		action()
	}
}

func (cm *ContextMenu) openSubmenu(parentLevelIdx int, row *menuRow, focusFirst bool) {
	if parentLevelIdx < 0 || parentLevelIdx >= len(cm.levels) || !hasSubmenu(row.item) {
		return
	}

	// If this exact submenu is already open at the next level, keep it open.
	if len(cm.levels) > parentLevelIdx+1 && cm.levels[parentLevelIdx+1].source == row.item {
		if focusFirst {
			cm.activeLevel = parentLevelIdx + 1
			cm.levels[parentLevelIdx+1].panel.selectEdge(true)
		}
		return
	}

	cm.closeFromLevel(parentLevelIdx + 1)

	parent := cm.levels[parentLevelIdx]
	child := cm.buildLevel(parentLevelIdx+1, row.item.ChildMenu, row.item)

	cnvSize := cm.canvas.Size()
	child.bounds = cm.panelSize(child.panel, cnvSize)

	// Position submenu flush against parent right edge (1px border overlap),
	// flipping to the left edge if it would clip off the right side of the canvas.
	var scrollOffY float32
	if parent.panel.scroll != nil {
		scrollOffY = parent.panel.scroll.Offset.Y
	}
	rowTopY := parent.pos.Y + parent.panel.bodyTop() + row.Position().Y - scrollOffY
	targetY := rowTopY - 1

	rightX := parent.pos.X + parent.bounds.Width - 1
	leftX := parent.pos.X - child.bounds.Width + 1
	targetX := rightX
	if rightX+child.bounds.Width > cnvSize.Width-menuViewportPd && leftX >= menuViewportPd {
		targetX = leftX
	}

	child.pos = clampMenuPos(fyne.NewPos(targetX, targetY), child.bounds, cnvSize)
	cm.levels = append(cm.levels, child)

	if focusFirst {
		cm.activeLevel = parentLevelIdx + 1
		child.panel.selectEdge(true)
	}
	cm.Refresh()
}

func (cm *ContextMenu) closeFromLevel(fromIdx int) {
	if fromIdx < 0 || fromIdx >= len(cm.levels) {
		return
	}
	cm.levels = cm.levels[:fromIdx]
	if cm.activeLevel >= len(cm.levels) && len(cm.levels) > 0 {
		cm.activeLevel = len(cm.levels) - 1
	}
	cm.Refresh()
}

func (cm *ContextMenu) panelSize(panel *menuPanel, cnvSize fyne.Size) fyne.Size {
	availH := max(cnvSize.Height-menuViewportPd*2, 96)
	capH := min(menuMaxHeight, availH)

	full := panel.unboundedSize()
	w := max(full.Width, 168)
	h := full.Height
	if h > capH {
		panel.setScrollable(true)
		// Reserve a bit of extra room on the right for the vertical scrollbar.
		w += 10
		h = capH
	} else {
		panel.setScrollable(false)
	}
	w = min(w, max(cnvSize.Width-menuViewportPd*2, 120))
	return fyne.NewSize(w, h)
}

func (cm *ContextMenu) CreateRenderer() fyne.WidgetRenderer {
	r := &contextMenuRenderer{cm: cm}
	r.Refresh()
	return r
}

type contextMenuRenderer struct {
	cm      *ContextMenu
	objects []fyne.CanvasObject
}

func (r *contextMenuRenderer) MinSize() fyne.Size {
	if r.cm.canvas != nil {
		return r.cm.canvas.Size()
	}
	return fyne.NewSize(100, 100)
}

func (r *contextMenuRenderer) Layout(size fyne.Size) {
	for _, lvl := range r.cm.levels {
		lvl.pos = clampMenuPos(lvl.pos, lvl.bounds, size)
		lvl.panel.Move(lvl.pos)
		lvl.panel.Resize(lvl.bounds)
	}
}

func (r *contextMenuRenderer) Refresh() {
	r.objects = r.objects[:0]
	for _, lvl := range r.cm.levels {
		r.objects = append(r.objects, lvl.panel)
		lvl.panel.Refresh()
	}
	r.Layout(r.cm.Size())
}

func (r *contextMenuRenderer) Objects() []fyne.CanvasObject { return r.objects }
func (r *contextMenuRenderer) Destroy()                     {}

// --- Individual Menu Level Panel ---

type menuPanel struct {
	widget.BaseWidget

	title  string
	role   Role
	list   *fyne.Container
	scroll *container.Scroll
	body   fyne.CanvasObject
	rows   []*menuRow

	activeIdx int
}

var (
	_ fyne.Tappable          = (*menuPanel)(nil)
	_ fyne.SecondaryTappable = (*menuPanel)(nil)
)

func newMenuPanel(title string, role Role, children []fyne.CanvasObject, rows []*menuRow) *menuPanel {
	list := container.New(&tightVBoxLayout{}, children...)
	p := &menuPanel{
		title:     title,
		role:      role,
		list:      list,
		body:      list,
		rows:      rows,
		activeIdx: -1,
	}
	p.ExtendBaseWidget(p)
	return p
}

// Absorb clicks on panel borders, headers, separators, or disabled rows.
func (p *menuPanel) Tapped(_ *fyne.PointEvent)          {}
func (p *menuPanel) TappedSecondary(_ *fyne.PointEvent) {}

func (p *menuPanel) setScrollable(scrollable bool) {
	if scrollable {
		if p.scroll == nil {
			p.scroll = container.NewVScroll(p.list)
		}
		p.body = p.scroll
	} else {
		p.scroll = nil
		p.body = p.list
	}
}

func (p *menuPanel) bodyTop() float32 {
	if p.title != "" {
		return 1 + menuHeaderH + 1
	}
	return 1
}

func (p *menuPanel) unboundedSize() fyne.Size {
	lm := p.list.MinSize()
	w := lm.Width + 2
	h := lm.Height + 2
	if p.title != "" {
		ts := p.Theme().Size(theme.SizeNameText) - 1
		tw := fyne.MeasureText(p.title, ts, fyne.TextStyle{Bold: true}).Width + 20
		w = max(w, tw)
		h += menuHeaderH + 1
	}
	return fyne.NewSize(w, h)
}

func (p *menuPanel) activeRow() *menuRow {
	if p.activeIdx < 0 || p.activeIdx >= len(p.rows) {
		return nil
	}
	return p.rows[p.activeIdx]
}

func (p *menuPanel) setActive(idx int) {
	if idx == p.activeIdx {
		return
	}
	if p.activeIdx >= 0 && p.activeIdx < len(p.rows) {
		p.rows[p.activeIdx].setActive(false)
	}
	p.activeIdx = idx
	if p.activeIdx >= 0 && p.activeIdx < len(p.rows) {
		p.rows[p.activeIdx].setActive(true)
		p.ensureRowVisible(p.rows[p.activeIdx])
	}
}

func (p *menuPanel) moveActive(delta int) {
	n := len(p.rows)
	if n == 0 {
		return
	}
	start := p.activeIdx
	if start < 0 {
		if delta > 0 {
			start = -1
		} else {
			start = n
		}
	}
	for step := 1; step <= n; step++ {
		idx := (start + delta*step + n*step) % n
		if !p.rows[idx].item.Disabled {
			p.setActive(idx)
			return
		}
	}
}

func (p *menuPanel) selectEdge(first bool) {
	if first {
		for i, row := range p.rows {
			if !row.item.Disabled {
				p.setActive(i)
				return
			}
		}
		return
	}
	for i := len(p.rows) - 1; i >= 0; i-- {
		if !p.rows[i].item.Disabled {
			p.setActive(i)
			return
		}
	}
}

func (p *menuPanel) ensureRowVisible(row *menuRow) {
	if p.scroll == nil || row == nil {
		return
	}
	top := row.Position().Y
	bottom := top + row.Size().Height
	viewH := p.scroll.Size().Height
	if viewH <= 0 {
		return
	}
	if top < p.scroll.Offset.Y {
		p.scroll.Offset.Y = top
		p.scroll.Refresh()
	} else if bottom > p.scroll.Offset.Y+viewH {
		p.scroll.Offset.Y = bottom - viewH
		p.scroll.Refresh()
	}
}

func (p *menuPanel) CreateRenderer() fyne.WidgetRenderer {
	bg := canvas.NewRectangle(color.Transparent)
	bg.CornerRadius = 0
	bg.StrokeWidth = 1

	grad := canvas.NewHorizontalGradient(color.Transparent, color.Transparent)
	rule := canvas.NewRectangle(color.Transparent)

	titleTxt := canvas.NewText(p.title, color.White)
	titleTxt.TextStyle = fyne.TextStyle{Bold: true}

	r := &menuPanelRenderer{
		panel:    p,
		bg:       bg,
		grad:     grad,
		rule:     rule,
		titleTxt: titleTxt,
	}
	r.Refresh()
	return r
}

type menuPanelRenderer struct {
	panel    *menuPanel
	bg       *canvas.Rectangle
	grad     *canvas.LinearGradient
	rule     *canvas.Rectangle
	titleTxt *canvas.Text
	objects  []fyne.CanvasObject
}

func (r *menuPanelRenderer) MinSize() fyne.Size {
	return r.panel.unboundedSize()
}

func (r *menuPanelRenderer) Layout(size fyne.Size) {
	r.bg.Move(fyne.NewPos(0, 0))
	r.bg.Resize(size)

	innerW := max(size.Width-2, 0)
	top := float32(1)

	if r.panel.title != "" {
		r.grad.Show()
		r.titleTxt.Show()
		r.rule.Show()

		r.grad.Move(fyne.NewPos(1, 1))
		r.grad.Resize(fyne.NewSize(innerW, menuHeaderH))

		tm := r.titleTxt.MinSize()
		r.titleTxt.Move(fyne.NewPos(10, 1+(menuHeaderH-tm.Height)/2))
		r.titleTxt.Resize(fyne.NewSize(max(innerW-20, 0), tm.Height))

		r.rule.Move(fyne.NewPos(1, 1+menuHeaderH))
		r.rule.Resize(fyne.NewSize(innerW, 1))
		top = 1 + menuHeaderH + 1
	} else {
		r.grad.Hide()
		r.titleTxt.Hide()
		r.rule.Hide()
	}

	r.panel.body.Move(fyne.NewPos(1, top))
	r.panel.body.Resize(fyne.NewSize(innerW, max(size.Height-top-1, 0)))
}

func (r *menuPanelRenderer) Refresh() {
	th := r.panel.Theme()
	panelBg := resolveColor(th, ColorNamePanel, PaletteOriginal.Panel)
	border := roleColor(th, r.panel.role)

	r.bg.FillColor = panelBg
	r.bg.StrokeColor = border
	r.grad.StartColor = blendColor(panelBg, border, 0.14)
	r.grad.EndColor = panelBg
	r.rule.FillColor = withAlpha(border, 0x88)

	r.titleTxt.Text = r.panel.title
	r.titleTxt.TextSize = max(th.Size(theme.SizeNameText)-1, 10)
	r.titleTxt.Color = border

	r.objects = r.objects[:0]
	r.objects = append(r.objects, r.bg, r.grad, r.titleTxt, r.rule, r.panel.body)

	r.bg.Refresh()
	r.grad.Refresh()
	r.rule.Refresh()
	r.titleTxt.Refresh()
	r.panel.body.Refresh()
}

func (r *menuPanelRenderer) Objects() []fyne.CanvasObject { return r.objects }
func (r *menuPanelRenderer) Destroy()                     {}

// --- Menu Row ---

type menuRow struct {
	widget.BaseWidget

	item     *fyne.MenuItem
	role     Role
	hasCheck bool
	hasSub   bool
	active   bool

	onHover  func()
	onTapped func()
}

var (
	_ fyne.Tappable     = (*menuRow)(nil)
	_ desktop.Hoverable = (*menuRow)(nil)
)

func newMenuRow(item *fyne.MenuItem, role Role, hasCheck, hasSub bool, onHover, onTapped func()) *menuRow {
	r := &menuRow{
		item:     item,
		role:     role,
		hasCheck: hasCheck,
		hasSub:   hasSub,
		onHover:  onHover,
		onTapped: onTapped,
	}
	r.ExtendBaseWidget(r)
	return r
}

func (r *menuRow) setActive(active bool) {
	if r.active == active {
		return
	}
	r.active = active
	r.Refresh()
}

func (r *menuRow) Tapped(_ *fyne.PointEvent) {
	if r.item.Disabled {
		return
	}
	if r.onTapped != nil {
		r.onTapped()
	}
}

func (r *menuRow) MouseIn(_ *desktop.MouseEvent) {
	if r.item.Disabled {
		return
	}
	if r.onHover != nil {
		r.onHover()
	}
}

func (r *menuRow) MouseMoved(_ *desktop.MouseEvent) {}
func (r *menuRow) MouseOut()                        {}

func (r *menuRow) CreateRenderer() fyne.WidgetRenderer {
	bg := canvas.NewRectangle(color.Transparent)
	checkSq := canvas.NewRectangle(color.Transparent)
	checkSq.CornerRadius = 0

	txt := canvas.NewText(r.item.Label, color.White)
	// txt.TextStyle = fyne.TextStyle{Monospace: true}

	tri := &canvas.Image{FillMode: canvas.ImageFillContain}

	ren := &menuRowRenderer{
		row:     r,
		bg:      bg,
		checkSq: checkSq,
		txt:     txt,
		tri:     tri,
		objects: []fyne.CanvasObject{bg, checkSq, txt, tri},
	}
	ren.Refresh()
	return ren
}

type menuRowRenderer struct {
	row     *menuRow
	bg      *canvas.Rectangle
	checkSq *canvas.Rectangle
	txt     *canvas.Text
	tri     *canvas.Image
	lastTri color.NRGBA
	objects []fyne.CanvasObject
}

const (
	menuRowPadX      float32 = 10
	menuRowCheckGut  float32 = 22
	menuRowCheckSize float32 = 7
	menuRowSubGut    float32 = 22
	menuRowTriSize   float32 = 8
)

func (r *menuRowRenderer) leftInset() float32 {
	if r.row.hasCheck {
		return menuRowCheckGut
	}
	return menuRowPadX
}

func (r *menuRowRenderer) rightInset() float32 {
	if r.row.hasSub {
		return menuRowSubGut
	}
	return menuRowPadX
}

func (r *menuRowRenderer) MinSize() fyne.Size {
	r.txt.TextSize = r.row.Theme().Size(theme.SizeNameText)
	ts := fyne.MeasureText(r.row.item.Label, r.txt.TextSize, r.txt.TextStyle)
	return fyne.NewSize(r.leftInset()+ts.Width+r.rightInset()+8, max(ts.Height+12, 28))
}

func (r *menuRowRenderer) Layout(size fyne.Size) {
	r.bg.Move(fyne.NewPos(0, 0))
	r.bg.Resize(size)

	r.checkSq.Move(fyne.NewPos(
		(menuRowCheckGut-menuRowCheckSize)/2,
		(size.Height-menuRowCheckSize)/2,
	))
	r.checkSq.Resize(fyne.NewSize(menuRowCheckSize, menuRowCheckSize))

	triX := max(size.Width-menuRowPadX-menuRowTriSize, 0)
	r.tri.Move(fyne.NewPos(triX, (size.Height-menuRowTriSize)/2))
	r.tri.Resize(fyne.NewSize(menuRowTriSize, menuRowTriSize))

	left := r.leftInset()
	right := r.rightInset()
	tm := r.txt.MinSize()
	r.txt.Move(fyne.NewPos(left, (size.Height-tm.Height)/2))
	r.txt.Resize(fyne.NewSize(max(size.Width-left-right, 0), tm.Height))
}

func (r *menuRowRenderer) Refresh() {
	th := r.row.Theme()
	r.txt.Text = r.row.item.Label
	r.txt.TextSize = th.Size(theme.SizeNameText)

	bgDark := resolveColor(th, theme.ColorNameBackground, PaletteOriginal.Background)
	panelBg := resolveColor(th, ColorNamePanel, PaletteOriginal.Panel)
	accent := roleColor(th, r.row.role)
	fg := resolveColor(th, theme.ColorNameForeground, PaletteOriginal.Foreground)
	disabled := resolveColor(th, ColorNameDisabled, PaletteOriginal.Disabled)

	var accentColor color.Color
	switch {
	case r.row.item.Disabled:
		r.bg.FillColor = panelBg
		r.txt.Color = disabled
		accentColor = disabled
	case r.row.active:
		// Invert background and foreground on hover / keyboard highlight.
		r.bg.FillColor = accent
		r.txt.Color = bgDark
		accentColor = bgDark
	default:
		r.bg.FillColor = panelBg
		if r.row.item.Checked {
			r.txt.Color = accent
		} else {
			r.txt.Color = fg
		}
		accentColor = accent
	}

	if r.row.item.Checked {
		r.checkSq.Show()
		r.checkSq.FillColor = accentColor
		r.checkSq.Refresh()
	} else {
		r.checkSq.Hide()
	}

	if hasSubmenu(r.row.item) {
		r.tri.Show()
		tc := color.NRGBAModel.Convert(accentColor).(color.NRGBA)
		if r.tri.Resource == nil || tc != r.lastTri {
			r.lastTri = tc
			r.tri.Resource = triangleSVG("eva-menu-sub.svg", "3,2 10,6 3,10", tc)
		}
		r.tri.Refresh()
	} else {
		r.tri.Hide()
	}

	r.bg.Refresh()
	r.txt.Refresh()
}

func (r *menuRowRenderer) Objects() []fyne.CanvasObject { return r.objects }
func (r *menuRowRenderer) Destroy()                     {}

// --- Separator ---

type menuSeparator struct {
	widget.BaseWidget
}

func newMenuSeparator() *menuSeparator {
	s := &menuSeparator{}
	s.ExtendBaseWidget(s)
	return s
}

func (s *menuSeparator) CreateRenderer() fyne.WidgetRenderer {
	bg := canvas.NewRectangle(color.Transparent)
	line := canvas.NewRectangle(color.Transparent)
	r := &menuSeparatorRenderer{
		sep:     s,
		bg:      bg,
		line:    line,
		objects: []fyne.CanvasObject{bg, line},
	}
	r.Refresh()
	return r
}

type menuSeparatorRenderer struct {
	sep     *menuSeparator
	bg      *canvas.Rectangle
	line    *canvas.Rectangle
	objects []fyne.CanvasObject
}

func (r *menuSeparatorRenderer) MinSize() fyne.Size {
	return fyne.NewSize(40, 9)
}

func (r *menuSeparatorRenderer) Layout(size fyne.Size) {
	r.bg.Move(fyne.NewPos(0, 0))
	r.bg.Resize(size)

	r.line.Move(fyne.NewPos(6, (size.Height-1)/2))
	r.line.Resize(fyne.NewSize(max(size.Width-12, 0), 1))
}

func (r *menuSeparatorRenderer) Refresh() {
	th := r.sep.Theme()
	r.bg.FillColor = resolveColor(th, ColorNamePanel, PaletteOriginal.Panel)
	r.line.FillColor = withAlpha(resolveColor(th, ColorNameBorder, PaletteOriginal.Border), 0x66)
	r.bg.Refresh()
	r.line.Refresh()
}

func (r *menuSeparatorRenderer) Objects() []fyne.CanvasObject { return r.objects }
func (r *menuSeparatorRenderer) Destroy()                     {}

// --- Helpers ---

func hasSubmenu(item *fyne.MenuItem) bool {
	return item != nil && item.ChildMenu != nil && len(item.ChildMenu.Items) > 0
}

func clampMenuPos(pos fyne.Position, bounds, cnvSize fyne.Size) fyne.Position {
	x := pos.X
	y := pos.Y
	if x+bounds.Width > cnvSize.Width-menuViewportPd {
		x = cnvSize.Width - bounds.Width - menuViewportPd
	}
	if y+bounds.Height > cnvSize.Height-menuViewportPd {
		y = cnvSize.Height - bounds.Height - menuViewportPd
	}
	return fyne.NewPos(max(menuViewportPd, x), max(menuViewportPd, y))
}

