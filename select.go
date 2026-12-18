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

// Select is an EVA-UI dropdown selector with full keyboard navigation, sharp borders,
// inverted active rows, and a play-triangle indicator in a fixed left gutter.
type Select struct {
	widget.DisableableWidget

	Options     []string
	Selected    string
	PlaceHolder string
	Role        Role
	Borderless  bool
	OnChanged   func(string)

	hovered bool
	focused bool
	open    bool
	popup   *selectPopUp
}

var (
	_ fyne.Tappable     = (*Select)(nil)
	_ fyne.Focusable    = (*Select)(nil)
	_ fyne.Disableable  = (*Select)(nil)
	_ desktop.Hoverable = (*Select)(nil)
)

// NewSelect constructs a dropdown selector with the given options and change handler.
func NewSelect(options []string, onChanged func(string)) *Select {
	s := &Select{
		Options:     options,
		PlaceHolder: "SELECT OPTION",
		OnChanged:   onChanged,
	}
	s.ExtendBaseWidget(s)
	return s
}

func (s *Select) setBorderless(v bool) {
	if s.Borderless == v {
		return
	}
	s.Borderless = v
	s.Refresh()
}

// SelectedIndex returns the index of Selected in Options, or -1 if none matches.
func (s *Select) SelectedIndex() int {
	for i, opt := range s.Options {
		if opt == s.Selected {
			return i
		}
	}
	return -1
}

// SetSelectedIndex selects the option at idx if in range.
func (s *Select) SetSelectedIndex(idx int) {
	if idx < 0 || idx >= len(s.Options) {
		return
	}
	s.SetSelected(s.Options[idx])
}

// SetSelected updates the active option and triggers OnChanged if it changed.
func (s *Select) SetSelected(value string) {
	if s.Selected == value {
		return
	}
	s.Selected = value
	s.Refresh()
	if s.OnChanged != nil {
		s.OnChanged(value)
	}
}

// SetOptions replaces the available options and refreshes the widget.
func (s *Select) SetOptions(options []string) {
	s.Options = options
	s.Refresh()
}

func (s *Select) Tapped(_ *fyne.PointEvent) {
	if s.Disabled() {
		return
	}
	if s.open {
		s.closeMenu()
		return
	}
	s.openMenu()
}

func (s *Select) FocusGained() {
	if s.Disabled() {
		return
	}
	s.focused = true
	s.Refresh()
	scrollFocusedIntoView(s)
}

func (s *Select) FocusLost() {
	if !s.focused {
		return
	}
	s.focused = false
	s.Refresh()
}

func (s *Select) TypedRune(_ rune) {}

func (s *Select) TypedKey(ev *fyne.KeyEvent) {
	if s.Disabled() {
		return
	}
	switch ev.Name {
	case fyne.KeySpace, fyne.KeyReturn, fyne.KeyEnter:
		s.openMenu()
	case fyne.KeyDown:
		if len(s.Options) == 0 {
			return
		}
		idx := s.SelectedIndex()
		if idx < len(s.Options)-1 {
			s.SetSelectedIndex(idx + 1)
		}
	case fyne.KeyUp:
		if len(s.Options) == 0 {
			return
		}
		idx := s.SelectedIndex()
		if idx < 0 {
			s.SetSelectedIndex(0)
		} else if idx > 0 {
			s.SetSelectedIndex(idx - 1)
		}
	case fyne.KeyHome:
		if len(s.Options) > 0 {
			s.SetSelectedIndex(0)
		}
	case fyne.KeyEnd:
		if len(s.Options) > 0 {
			s.SetSelectedIndex(len(s.Options) - 1)
		}
	case fyne.KeyEscape:
		dismissTopOverlay(s)
	}
}

func (s *Select) MouseIn(_ *desktop.MouseEvent) {
	if s.Disabled() {
		return
	}
	s.hovered = true
	s.Refresh()
}

func (s *Select) MouseMoved(_ *desktop.MouseEvent) {}

func (s *Select) MouseOut() {
	if !s.hovered {
		return
	}
	s.hovered = false
	s.Refresh()
}

func (s *Select) openMenu() {
	cnv := fyne.CurrentApp().Driver().CanvasForObject(s)
	if cnv == nil || len(s.Options) == 0 {
		return
	}

	// Ensure the base canvas layer focuses s so focus returns here when the popup closes.
	cnv.Focus(s)

	activeIdx := s.SelectedIndex()
	if activeIdx < 0 {
		activeIdx = 0
	}

	var framed *selectMenuFrame
	rows := make([]*selectOption, len(s.Options))
	items := make([]fyne.CanvasObject, len(s.Options))
	for i, opt := range s.Options {
		idx := i
		opt := opt
		row := newSelectOption(
			opt,
			s.Role,
			opt == s.Selected,
			idx == activeIdx,
			func() {
				if framed != nil {
					framed.setActive(idx)
				}
			},
			func() {
				s.closeMenu()
				s.SetSelected(opt)
			},
		)
		rows[idx] = row
		items[idx] = row
	}

	list := container.New(&tightVBoxLayout{}, items...)
	menuBody := fyne.CanvasObject(list)
	var scroll *container.Scroll

	const maxMenuHeight float32 = 240
	contentH := list.MinSize().Height
	if contentH > maxMenuHeight {
		scroll = container.NewVScroll(list)
		scroll.SetMinSize(fyne.NewSize(list.MinSize().Width, maxMenuHeight))
		menuBody = scroll
		contentH = maxMenuHeight
	}

	framed = newSelectMenuFrame(
		s.Role,
		menuBody,
		scroll,
		rows,
		activeIdx,
		func(idx int) {
			s.closeMenu()
			s.SetSelectedIndex(idx)
		},
		func() {
			s.closeMenu()
		},
		func() {
			s.closeMenu()
			cnv.FocusNext()
		},
	)

	menuW := max(s.Size().Width, framed.MinSize().Width)
	maxMenuW := max(cnv.Size().Width-16, 160)
	if menuW > maxMenuW {
		menuW = maxMenuW
	}
	menuH := contentH + 2 // 1px top + 1px bottom border

	pos := fyne.CurrentApp().Driver().AbsolutePositionForObject(s)
	x := pos.X
	if x+menuW > cnv.Size().Width-8 {
		x = max(cnv.Size().Width-menuW-8, 8)
	}
	y := pos.Y + s.Size().Height + 2
	if y+menuH > cnv.Size().Height && pos.Y-menuH-2 >= 0 {
		y = pos.Y - menuH - 2
	}

	s.open = true
	s.Refresh()

	s.popup = newSelectPopUp(framed, cnv, func() {
		s.open = false
		s.popup = nil
		s.Refresh()
	})
	s.popup.ShowAtPosition(fyne.NewPos(x, y))
	s.popup.Resize(fyne.NewSize(menuW, menuH))

	// Move keyboard focus into the overlay menu so arrows/Enter/Esc drive it.
	cnv.Focus(framed)
}

func (s *Select) closeMenu() {
	if s.popup != nil {
		s.popup.Hide()
		s.popup = nil
	}
	if s.open {
		s.open = false
		s.Refresh()
	}
}

func (s *Select) CreateRenderer() fyne.WidgetRenderer {
	bg := canvas.NewRectangle(color.Transparent)
	bg.CornerRadius = 0
	bg.StrokeWidth = 1

	txt := canvas.NewText("", color.White)
	// txt.TextStyle = fyne.TextStyle{Monospace: true}

	arrow := &canvas.Image{FillMode: canvas.ImageFillContain}

	r := &selectRenderer{
		sel:     s,
		bg:      bg,
		txt:     txt,
		arrow:   arrow,
		objects: []fyne.CanvasObject{bg, txt, arrow},
	}
	r.Refresh()
	return r
}

type selectRenderer struct {
	sel       *Select
	bg        *canvas.Rectangle
	txt       *canvas.Text
	arrow     *canvas.Image
	fullText  string
	lastArrow color.NRGBA
	objects   []fyne.CanvasObject
}

const (
	selectPadX      float32 = 10
	selectArrowSize float32 = 9
	selectMinWidth  float32 = 140
)

func (r *selectRenderer) MinSize() fyne.Size {
	textSize := r.sel.Theme().Size(theme.SizeNameText)
	r.txt.TextSize = textSize
	h := fyne.MeasureText("Mg", textSize, r.txt.TextStyle).Height
	return fyne.NewSize(selectMinWidth, max(h+14, 32))
}

func (r *selectRenderer) fitText(availW float32) {
	if availW <= 0 {
		r.txt.Text = ""
		return
	}
	r.txt.Text = truncateToWidth(r.fullText, availW, r.txt.TextSize, r.txt.TextStyle)
}

func (r *selectRenderer) Layout(size fyne.Size) {
	r.bg.Move(fyne.NewPos(0, 0))
	r.bg.Resize(size)

	arrowX := max(size.Width-selectPadX-selectArrowSize, 0)
	r.arrow.Move(fyne.NewPos(arrowX, (size.Height-selectArrowSize)/2))
	r.arrow.Resize(fyne.NewSize(selectArrowSize, selectArrowSize))

	availW := max(arrowX-selectPadX-8, 0)
	r.fitText(availW)
	tm := r.txt.MinSize()
	r.txt.Move(fyne.NewPos(selectPadX, (size.Height-tm.Height)/2))
	r.txt.Resize(fyne.NewSize(availW, tm.Height))
}

func (r *selectRenderer) Refresh() {
	th := r.sel.Theme()
	r.txt.TextSize = th.Size(theme.SizeNameText)

	inputBg := resolveColor(th, theme.ColorNameInputBackground, PaletteOriginal.InputBg)
	border := resolveColor(th, ColorNameBorder, PaletteOriginal.Border)
	accent := roleColor(th, r.sel.Role)
	fg := resolveColor(th, theme.ColorNameForeground, PaletteOriginal.Foreground)
	muted := resolveColor(th, ColorNameMuted, PaletteOriginal.Muted)
	disabled := resolveColor(th, ColorNameDisabled, PaletteOriginal.Disabled)

	if r.sel.Selected != "" {
		r.fullText = r.sel.Selected
		r.txt.Color = fg
	} else {
		r.fullText = r.sel.PlaceHolder
		r.txt.Color = muted
	}
	if sz := r.sel.Size(); sz.Width > 0 {
		arrowX := max(sz.Width-selectPadX-selectArrowSize, 0)
		r.fitText(max(arrowX-selectPadX-8, 0))
	} else {
		r.txt.Text = r.fullText
	}

	arrowColor := accent
	r.bg.StrokeWidth = 1
	switch {
	case r.sel.Disabled():
		r.bg.FillColor = withAlpha(inputBg, 0x80)
		r.bg.StrokeColor = withAlpha(disabled, 0x88)
		r.txt.Color = disabled
		arrowColor = disabled
	case r.sel.open:
		r.bg.FillColor = withAlpha(accent, 0x18)
		r.bg.StrokeColor = accent
		r.bg.StrokeWidth = 2
	case r.sel.focused:
		r.bg.FillColor = withAlpha(accent, 0x14)
		r.bg.StrokeColor = accent
		r.bg.StrokeWidth = 2
	case r.sel.hovered:
		r.bg.FillColor = withAlpha(accent, 0x10)
		r.bg.StrokeColor = accent
	default:
		r.bg.FillColor = inputBg
		r.bg.StrokeColor = border
	}
	if r.sel.Borderless && !r.sel.focused && !r.sel.open {
		r.bg.StrokeWidth = 0
		r.bg.StrokeColor = color.Transparent
	}

	ac := color.NRGBAModel.Convert(arrowColor).(color.NRGBA)
	if r.arrow.Resource == nil || ac != r.lastArrow {
		r.lastArrow = ac
		r.arrow.Resource = triangleSVG("eva-select-down.svg", "2,3 10,3 6,9", ac)
	}

	r.bg.Refresh()
	r.txt.Refresh()
	r.arrow.Refresh()
}

func (r *selectRenderer) Objects() []fyne.CanvasObject { return r.objects }
func (r *selectRenderer) Destroy()                     {}

// --- Popup & Keyboard-Navigable Menu Frame ---

type selectPopUp struct {
	widget.PopUp
	onDismiss func()
}

func newSelectPopUp(content fyne.CanvasObject, cnv fyne.Canvas, onDismiss func()) *selectPopUp {
	p := &selectPopUp{onDismiss: onDismiss}
	p.Content = content
	p.Canvas = cnv
	p.ExtendBaseWidget(p)
	return p
}

func (p *selectPopUp) Tapped(_ *fyne.PointEvent) {
	p.Hide()
	if p.onDismiss != nil {
		p.onDismiss()
	}
}

func (p *selectPopUp) TappedSecondary(_ *fyne.PointEvent) {
	p.Hide()
	if p.onDismiss != nil {
		p.onDismiss()
	}
}

type selectMenuFrame struct {
	widget.BaseWidget

	role      Role
	content   fyne.CanvasObject
	scroll    *container.Scroll
	rows      []*selectOption
	activeIdx int
	onConfirm func(int)
	onCancel  func()
	onTab     func()
}

var (
	_ fyne.Focusable = (*selectMenuFrame)(nil)
	_ fyne.Tabbable  = (*selectMenuFrame)(nil)
)

func newSelectMenuFrame(
	role Role,
	content fyne.CanvasObject,
	scroll *container.Scroll,
	rows []*selectOption,
	activeIdx int,
	onConfirm func(int),
	onCancel func(),
	onTab func(),
) *selectMenuFrame {
	f := &selectMenuFrame{
		role:      role,
		content:   content,
		scroll:    scroll,
		rows:      rows,
		activeIdx: activeIdx,
		onConfirm: onConfirm,
		onCancel:  onCancel,
		onTab:     onTab,
	}
	f.ExtendBaseWidget(f)
	return f
}

func (f *selectMenuFrame) AcceptsTab() bool { return true }
func (f *selectMenuFrame) FocusGained()     {}
func (f *selectMenuFrame) FocusLost()       {}
func (f *selectMenuFrame) TypedRune(_ rune) {}

func (f *selectMenuFrame) TypedKey(ev *fyne.KeyEvent) {
	switch ev.Name {
	case fyne.KeyDown:
		f.setActive(f.activeIdx + 1)
	case fyne.KeyUp:
		f.setActive(f.activeIdx - 1)
	case fyne.KeyHome:
		f.setActive(0)
	case fyne.KeyEnd:
		f.setActive(len(f.rows) - 1)
	case fyne.KeyReturn, fyne.KeyEnter, fyne.KeySpace:
		if f.onConfirm != nil {
			f.onConfirm(f.activeIdx)
		}
	case fyne.KeyEscape:
		if f.onCancel != nil {
			f.onCancel()
		}
	case fyne.KeyTab:
		if f.onTab != nil {
			f.onTab()
		}
	}
}

func (f *selectMenuFrame) setActive(idx int) {
	if len(f.rows) == 0 {
		return
	}
	idx = max(0, min(idx, len(f.rows)-1))
	if idx == f.activeIdx {
		return
	}
	if f.activeIdx >= 0 && f.activeIdx < len(f.rows) {
		f.rows[f.activeIdx].setActive(false)
	}
	f.activeIdx = idx
	f.rows[f.activeIdx].setActive(true)

	if f.scroll != nil {
		row := f.rows[idx]
		top := row.Position().Y
		bottom := top + row.Size().Height
		viewH := f.scroll.Size().Height
		if top < f.scroll.Offset.Y {
			f.scroll.Offset.Y = top
			f.scroll.Refresh()
		} else if bottom > f.scroll.Offset.Y+viewH {
			f.scroll.Offset.Y = bottom - viewH
			f.scroll.Refresh()
		}
	}
}

func (f *selectMenuFrame) CreateRenderer() fyne.WidgetRenderer {
	bg := canvas.NewRectangle(color.Transparent)
	bg.CornerRadius = 0
	bg.StrokeWidth = 1

	r := &selectMenuFrameRenderer{
		frame:   f,
		bg:      bg,
		objects: []fyne.CanvasObject{bg, f.content},
	}
	r.Refresh()
	return r
}

type selectMenuFrameRenderer struct {
	frame   *selectMenuFrame
	bg      *canvas.Rectangle
	objects []fyne.CanvasObject
}

func (r *selectMenuFrameRenderer) MinSize() fyne.Size {
	cm := r.frame.content.MinSize()
	return fyne.NewSize(cm.Width+2, cm.Height+2)
}

func (r *selectMenuFrameRenderer) Layout(size fyne.Size) {
	r.bg.Move(fyne.NewPos(0, 0))
	r.bg.Resize(size)
	r.frame.content.Move(fyne.NewPos(1, 1))
	r.frame.content.Resize(fyne.NewSize(max(size.Width-2, 0), max(size.Height-2, 0)))
}

func (r *selectMenuFrameRenderer) Refresh() {
	th := r.frame.Theme()
	r.bg.FillColor = resolveColor(th, ColorNamePanel, PaletteOriginal.Panel)
	r.bg.StrokeColor = roleColor(th, r.frame.role)
	r.bg.Refresh()
	r.frame.content.Refresh()
}

func (r *selectMenuFrameRenderer) Objects() []fyne.CanvasObject { return r.objects }
func (r *selectMenuFrameRenderer) Destroy()                     {}

// --- Option Row (left gutter + play-triangle indicator + unified mouse/keyboard highlight) ---

type selectOption struct {
	widget.BaseWidget

	label    string
	role     Role
	selected bool
	active   bool
	onHover  func()
	onTapped func()
}

var (
	_ fyne.Tappable     = (*selectOption)(nil)
	_ desktop.Hoverable = (*selectOption)(nil)
)

func newSelectOption(label string, role Role, selected, active bool, onHover, onTapped func()) *selectOption {
	o := &selectOption{
		label:    label,
		role:     role,
		selected: selected,
		active:   active,
		onHover:  onHover,
		onTapped: onTapped,
	}
	o.ExtendBaseWidget(o)
	return o
}

func (o *selectOption) setActive(active bool) {
	if o.active == active {
		return
	}
	o.active = active
	o.Refresh()
}

func (o *selectOption) Tapped(_ *fyne.PointEvent) {
	if o.onTapped != nil {
		o.onTapped()
	}
}

func (o *selectOption) MouseIn(_ *desktop.MouseEvent) {
	if o.onHover != nil {
		o.onHover()
	}
}

func (o *selectOption) MouseMoved(_ *desktop.MouseEvent) {}
func (o *selectOption) MouseOut()                        {}

func (o *selectOption) CreateRenderer() fyne.WidgetRenderer {
	bg := canvas.NewRectangle(color.Transparent)
	txt := canvas.NewText(o.label, color.White)
	// txt.TextStyle = fyne.TextStyle{Monospace: true}
	tri := &canvas.Image{FillMode: canvas.ImageFillContain}

	r := &selectOptionRenderer{
		opt:     o,
		bg:      bg,
		txt:     txt,
		tri:     tri,
		objects: []fyne.CanvasObject{bg, tri, txt},
	}
	r.Refresh()
	return r
}

type selectOptionRenderer struct {
	opt     *selectOption
	bg      *canvas.Rectangle
	txt     *canvas.Text
	tri     *canvas.Image
	lastTri color.NRGBA
	objects []fyne.CanvasObject
}

const (
	optionGutterW  float32 = 24
	optionTriSize  float32 = 8
	optionPadRight float32 = 12
)

func (r *selectOptionRenderer) MinSize() fyne.Size {
	r.txt.TextSize = r.opt.Theme().Size(theme.SizeNameText)
	ts := fyne.MeasureText(r.opt.label, r.txt.TextSize, r.txt.TextStyle)
	return fyne.NewSize(optionGutterW+ts.Width+optionPadRight, max(ts.Height+12, 30))
}

func (r *selectOptionRenderer) Layout(size fyne.Size) {
	r.bg.Move(fyne.NewPos(0, 0))
	r.bg.Resize(size)

	r.tri.Move(fyne.NewPos((optionGutterW-optionTriSize)/2, (size.Height-optionTriSize)/2))
	r.tri.Resize(fyne.NewSize(optionTriSize, optionTriSize))

	availW := max(size.Width-optionGutterW-optionPadRight, 0)
	r.txt.Text = truncateToWidth(r.opt.label, availW, r.txt.TextSize, r.txt.TextStyle)
	tm := r.txt.MinSize()
	r.txt.Move(fyne.NewPos(optionGutterW, (size.Height-tm.Height)/2))
	r.txt.Resize(fyne.NewSize(availW, tm.Height))
}

func (r *selectOptionRenderer) Refresh() {
	th := r.opt.Theme()
	r.txt.Text = r.opt.label
	r.txt.TextSize = th.Size(theme.SizeNameText)

	bgDark := resolveColor(th, theme.ColorNameBackground, PaletteOriginal.Background)
	panelBg := resolveColor(th, ColorNamePanel, PaletteOriginal.Panel)
	accent := roleColor(th, r.opt.role)
	fg := resolveColor(th, theme.ColorNameForeground, PaletteOriginal.Foreground)

	var triColor color.Color
	if r.opt.active {
		r.bg.FillColor = accent
		r.txt.Color = bgDark
		triColor = bgDark
	} else {
		r.bg.FillColor = panelBg
		if r.opt.selected {
			r.txt.Color = accent
		} else {
			r.txt.Color = fg
		}
		triColor = accent
	}

	if r.opt.selected {
		r.tri.Show()
		tc := color.NRGBAModel.Convert(triColor).(color.NRGBA)
		if r.tri.Resource == nil || tc != r.lastTri {
			r.lastTri = tc
			r.tri.Resource = triangleSVG("eva-select-play.svg", "3,2 10,6 3,10", tc)
		}
		r.tri.Refresh()
	} else {
		r.tri.Hide()
	}

	r.bg.Refresh()
	r.txt.Refresh()
}

func (r *selectOptionRenderer) Objects() []fyne.CanvasObject { return r.objects }
func (r *selectOptionRenderer) Destroy()                     {}

// --- Helpers ---

type tightVBoxLayout struct{}

func (l *tightVBoxLayout) MinSize(objs []fyne.CanvasObject) fyne.Size {
	var w, h float32
	for _, o := range objs {
		if !o.Visible() {
			continue
		}
		m := o.MinSize()
		w = max(w, m.Width)
		h += m.Height
	}
	return fyne.NewSize(w, h)
}

func (l *tightVBoxLayout) Layout(objs []fyne.CanvasObject, size fyne.Size) {
	var y float32
	for _, o := range objs {
		if !o.Visible() {
			continue
		}
		h := o.MinSize().Height
		o.Move(fyne.NewPos(0, y))
		o.Resize(fyne.NewSize(size.Width, h))
		y += h
	}
}

func triangleSVG(name, points string, c color.NRGBA) fyne.Resource {
	svg := fmt.Sprintf(
		`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 12 12"><polygon points="%s" fill="#%02x%02x%02x" fill-opacity="%.3f"/></svg>`,
		points, c.R, c.G, c.B, float64(c.A)/255.0,
	)
	return fyne.NewStaticResource(name, []byte(svg))
}

func truncateToWidth(text string, maxW, textSize float32, style fyne.TextStyle) string {
	if text == "" || maxW <= 0 {
		return ""
	}
	if fyne.MeasureText(text, textSize, style).Width <= maxW {
		return text
	}
	const ellipsis = "…"
	ellW := fyne.MeasureText(ellipsis, textSize, style).Width
	if ellW > maxW {
		return ""
	}
	runes := []rune(text)
	lo, hi := 0, len(runes)
	for lo < hi {
		mid := (lo + hi + 1) / 2
		w := fyne.MeasureText(string(runes[:mid])+ellipsis, textSize, style).Width
		if w <= maxW {
			lo = mid
		} else {
			hi = mid - 1
		}
	}
	if lo == 0 {
		return ellipsis
	}
	return string(runes[:lo]) + ellipsis
}

