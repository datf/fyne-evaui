package evaui

import (
	"image/color"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
)

// RadioOption describes one selectable choice inside a RadioGroup.
type RadioOption struct {
	Label    string
	Value    string // Optional logical value; defaults to Label if empty
	SubLabel string // Optional muted secondary tag aligned to the trailing edge
	Disabled bool   // Disables this individual option while leaving the group active
}

func (o RadioOption) value() string {
	if o.Value != "" {
		return o.Value
	}
	return o.Label
}

// RadioGroup is an EVA-UI single-selection radio group with roving keyboard focus,
// optional secondary labels, per-option disabling, and vertical or horizontal layout.
type RadioGroup struct {
	widget.DisableableWidget

	Options    []RadioOption
	Selected   string
	Role       Role
	Horizontal bool
	OnChanged  func(string)

	hoveredIdx int
	pressedIdx int
	focused    bool
}

var (
	_ fyne.Tappable     = (*RadioGroup)(nil)
	_ fyne.Focusable    = (*RadioGroup)(nil)
	_ fyne.Disableable  = (*RadioGroup)(nil)
	_ desktop.Hoverable = (*RadioGroup)(nil)
	_ desktop.Mouseable = (*RadioGroup)(nil)
)

// NewRadioGroup constructs a RadioGroup from plain string labels (matching widget.NewRadioGroup).
func NewRadioGroup(options []string, onChanged func(string)) *RadioGroup {
	opts := make([]RadioOption, len(options))
	for i, s := range options {
		opts[i] = RadioOption{Label: s, Value: s}
	}
	return NewRadioGroupWithOptions(opts, onChanged)
}

// NewRadioGroupWithOptions constructs a RadioGroup with rich options (SubLabel, Value, Disabled).
func NewRadioGroupWithOptions(options []RadioOption, onChanged func(string)) *RadioGroup {
	rg := &RadioGroup{
		Options:    options,
		OnChanged:  onChanged,
		hoveredIdx: -1,
		pressedIdx: -1,
	}
	rg.ExtendBaseWidget(rg)
	return rg
}

// SelectedIndex returns the index of the selected option, or -1 if none matches.
func (rg *RadioGroup) SelectedIndex() int {
	if rg.Selected == "" {
		return -1
	}
	for i, opt := range rg.Options {
		if opt.value() == rg.Selected {
			return i
		}
	}
	return -1
}

// SetSelected updates the active value and triggers OnChanged if it changed.
func (rg *RadioGroup) SetSelected(value string) {
	if rg.Selected == value {
		return
	}
	rg.Selected = value
	rg.Refresh()
	if rg.OnChanged != nil {
		rg.OnChanged(value)
	}
}

// SetSelectedIndex selects the option at idx if in range and not disabled.
func (rg *RadioGroup) SetSelectedIndex(idx int) {
	if idx < 0 || idx >= len(rg.Options) || rg.Options[idx].Disabled {
		return
	}
	rg.SetSelected(rg.Options[idx].value())
}

// SetOptions replaces the choices using plain string labels.
func (rg *RadioGroup) SetOptions(options []string) {
	opts := make([]RadioOption, len(options))
	for i, s := range options {
		opts[i] = RadioOption{Label: s, Value: s}
	}
	rg.SetRadioOptions(opts)
}

// SetRadioOptions replaces the choices and refreshes the widget.
func (rg *RadioGroup) SetRadioOptions(options []RadioOption) {
	rg.Options = options
	rg.hoveredIdx = -1
	rg.pressedIdx = -1
	rg.Refresh()
}

func (rg *RadioGroup) Tapped(ev *fyne.PointEvent) {
	if rg.Disabled() {
		return
	}
	idx := rg.indexAt(ev.Position)
	if idx < 0 || rg.Options[idx].Disabled {
		return
	}
	if cnv := fyne.CurrentApp().Driver().CanvasForObject(rg); cnv != nil {
		cnv.Focus(rg)
	}
	rg.SetSelectedIndex(idx)
}

func (rg *RadioGroup) FocusGained() {
	if rg.Disabled() {
		return
	}
	rg.focused = true
	rg.Refresh()
	scrollFocusedIntoView(rg)
}

func (rg *RadioGroup) FocusLost() {
	if !rg.focused && rg.pressedIdx == -1 {
		return
	}
	rg.focused = false
	rg.pressedIdx = -1
	rg.Refresh()
}

func (rg *RadioGroup) TypedRune(_ rune) {}

func (rg *RadioGroup) TypedKey(ev *fyne.KeyEvent) {
	if rg.Disabled() {
		return
	}
	switch ev.Name {
	case fyne.KeyDown, fyne.KeyRight:
		rg.moveSelection(1)
	case fyne.KeyUp, fyne.KeyLeft:
		rg.moveSelection(-1)
	case fyne.KeyHome:
		rg.selectEdge(true)
	case fyne.KeyEnd:
		rg.selectEdge(false)
	case fyne.KeySpace, fyne.KeyReturn, fyne.KeyEnter:
		if rg.SelectedIndex() < 0 {
			rg.selectEdge(true)
		}
	case fyne.KeyEscape:
		dismissTopOverlay(rg)
	}
}

func (rg *RadioGroup) moveSelection(delta int) {
	n := len(rg.Options)
	if n == 0 {
		return
	}
	cur := rg.SelectedIndex()
	if cur < 0 {
		rg.selectEdge(delta > 0)
		return
	}
	for step := 1; step <= n; step++ {
		idx := (cur + delta*step + n*step) % n
		if !rg.Options[idx].Disabled {
			rg.SetSelectedIndex(idx)
			return
		}
	}
}

func (rg *RadioGroup) selectEdge(first bool) {
	if first {
		for i, opt := range rg.Options {
			if !opt.Disabled {
				rg.SetSelectedIndex(i)
				return
			}
		}
		return
	}
	for i := len(rg.Options) - 1; i >= 0; i-- {
		if !rg.Options[i].Disabled {
			rg.SetSelectedIndex(i)
			return
		}
	}
}

func (rg *RadioGroup) firstEnabledIndex() int {
	for i, opt := range rg.Options {
		if !opt.Disabled {
			return i
		}
	}
	return -1
}

func (rg *RadioGroup) MouseIn(ev *desktop.MouseEvent) {
	if rg.Disabled() {
		return
	}
	rg.updateHover(ev.Position)
}

func (rg *RadioGroup) MouseMoved(ev *desktop.MouseEvent) {
	if rg.Disabled() {
		return
	}
	rg.updateHover(ev.Position)
}

func (rg *RadioGroup) MouseOut() {
	if rg.hoveredIdx == -1 && rg.pressedIdx == -1 {
		return
	}
	rg.hoveredIdx = -1
	rg.pressedIdx = -1
	rg.Refresh()
}

func (rg *RadioGroup) MouseDown(ev *desktop.MouseEvent) {
	if rg.Disabled() {
		return
	}
	idx := rg.indexAt(ev.Position)
	if idx < 0 || rg.Options[idx].Disabled {
		return
	}
	rg.pressedIdx = idx
	rg.Refresh()
}

func (rg *RadioGroup) MouseUp(_ *desktop.MouseEvent) {
	if rg.pressedIdx == -1 {
		return
	}
	rg.pressedIdx = -1
	rg.Refresh()
}

func (rg *RadioGroup) updateHover(pos fyne.Position) {
	idx := rg.indexAt(pos)
	if idx >= 0 && rg.Options[idx].Disabled {
		idx = -1
	}
	if idx != rg.hoveredIdx {
		rg.hoveredIdx = idx
		rg.Refresh()
	}
}

const (
	radioPadX     float32 = 8
	radioPadY     float32 = 6
	radioRingSize float32 = 16
	radioDotSize  float32 = 8
	radioLabelGap float32 = 10
	radioSubGap   float32 = 14
	radioVGap     float32 = 2
	radioHGap     float32 = 8
)

func (rg *RadioGroup) rowHeight() float32 {
	textSize := rg.Theme().Size(theme.SizeNameText)
	h := fyne.MeasureText("Mg", textSize, fyne.TextStyle{}).Height
	return max(max(h, radioRingSize)+radioPadY*2, 30)
}

func (rg *RadioGroup) optionMinWidth(idx int) float32 {
	if idx < 0 || idx >= len(rg.Options) {
		return radioPadX*2 + radioRingSize
	}
	opt := rg.Options[idx]
	textSize := rg.Theme().Size(theme.SizeNameText)
	subSize := max(textSize-2, 10)

	w := radioPadX*2 + radioRingSize
	if opt.Label != "" {
		w += radioLabelGap + fyne.MeasureText(opt.Label, textSize, fyne.TextStyle{}).Width
	}
	if opt.SubLabel != "" {
		w += radioSubGap + fyne.MeasureText(opt.SubLabel, subSize, fyne.TextStyle{}).Width
	}
	return w
}

func (rg *RadioGroup) optionRect(idx int, total fyne.Size) (fyne.Position, fyne.Size) {
	rowH := rg.rowHeight()
	if rg.Horizontal {
		var x float32
		for i := 0; i < idx; i++ {
			x += rg.optionMinWidth(i) + radioHGap
		}
		return fyne.NewPos(x, 0), fyne.NewSize(rg.optionMinWidth(idx), rowH)
	}
	y := float32(idx) * (rowH + radioVGap)
	return fyne.NewPos(0, y), fyne.NewSize(max(total.Width, rg.optionMinWidth(idx)), rowH)
}

func (rg *RadioGroup) indexAt(pos fyne.Position) int {
	sz := rg.Size()
	for i := range rg.Options {
		p, s := rg.optionRect(i, sz)
		if pos.X >= p.X && pos.X <= p.X+s.Width && pos.Y >= p.Y && pos.Y <= p.Y+s.Height {
			return i
		}
	}
	return -1
}

func (rg *RadioGroup) CreateRenderer() fyne.WidgetRenderer {
	r := &radioGroupRenderer{rg: rg}
	r.Refresh()
	return r
}

type radioRowVisual struct {
	rowBg    *canvas.Rectangle
	ring     *canvas.Circle
	dot      *canvas.Circle
	labelTxt *canvas.Text
	subTxt   *canvas.Text
}

type radioGroupRenderer struct {
	rg      *RadioGroup
	rows    []radioRowVisual
	objects []fyne.CanvasObject
}

func (r *radioGroupRenderer) MinSize() fyne.Size {
	n := len(r.rg.Options)
	if n == 0 {
		return fyne.NewSize(0, 0)
	}
	rowH := r.rg.rowHeight()
	if r.rg.Horizontal {
		var w float32
		for i := range r.rg.Options {
			w += r.rg.optionMinWidth(i)
			if i > 0 {
				w += radioHGap
			}
		}
		return fyne.NewSize(w, rowH)
	}

	var maxW float32
	for i := range r.rg.Options {
		maxW = max(maxW, r.rg.optionMinWidth(i))
	}
	h := float32(n)*rowH + float32(n-1)*radioVGap
	return fyne.NewSize(maxW, h)
}

func (r *radioGroupRenderer) Layout(size fyne.Size) {
	for i, vis := range r.rows {
		opt := r.rg.Options[i]
		pos, sz := r.rg.optionRect(i, size)

		vis.rowBg.Move(pos)
		vis.rowBg.Resize(sz)

		ringX := pos.X + radioPadX
		ringY := pos.Y + (sz.Height-radioRingSize)/2
		vis.ring.Move(fyne.NewPos(ringX, ringY))
		vis.ring.Resize(fyne.NewSize(radioRingSize, radioRingSize))

		dotOff := (radioRingSize - radioDotSize) / 2
		vis.dot.Move(fyne.NewPos(ringX+dotOff, ringY+dotOff))
		vis.dot.Resize(fyne.NewSize(radioDotSize, radioDotSize))

		labelX := ringX + radioRingSize + radioLabelGap
		availRight := max(pos.X+sz.Width-radioPadX, labelX)

		if opt.SubLabel != "" {
			vis.subTxt.Show()
			sm := vis.subTxt.MinSize()
			subX := max(availRight-sm.Width, labelX)
			vis.subTxt.Move(fyne.NewPos(subX, pos.Y+(sz.Height-sm.Height)/2))
			vis.subTxt.Resize(fyne.NewSize(max(availRight-subX, 0), sm.Height))
			availRight = max(subX-radioSubGap, labelX)
		} else {
			vis.subTxt.Hide()
		}

		if opt.Label != "" {
			vis.labelTxt.Show()
			lm := vis.labelTxt.MinSize()
			vis.labelTxt.Move(fyne.NewPos(labelX, pos.Y+(sz.Height-lm.Height)/2))
			vis.labelTxt.Resize(fyne.NewSize(max(availRight-labelX, 0), lm.Height))
		} else {
			vis.labelTxt.Hide()
		}
	}
}

func (r *radioGroupRenderer) Refresh() {
	n := len(r.rg.Options)
	if len(r.rows) != n {
		r.rows = make([]radioRowVisual, n)
		r.objects = make([]fyne.CanvasObject, 0, n*5)
		for i := range r.rows {
			rowBg := canvas.NewRectangle(color.Transparent)
			rowBg.CornerRadius = 0
			rowBg.StrokeWidth = 1

			ring := canvas.NewCircle(color.Transparent)
			ring.StrokeWidth = 1

			dot := canvas.NewCircle(color.Transparent)

			labelTxt := canvas.NewText("", color.White)
			labelTxt.TextStyle = fyne.TextStyle{}

			subTxt := canvas.NewText("", color.White)
			subTxt.Alignment = fyne.TextAlignTrailing
			subTxt.TextStyle = fyne.TextStyle{}

			r.rows[i] = radioRowVisual{
				rowBg:    rowBg,
				ring:     ring,
				dot:      dot,
				labelTxt: labelTxt,
				subTxt:   subTxt,
			}
			r.objects = append(r.objects, rowBg, ring, dot, labelTxt, subTxt)
		}
	}

	th := r.rg.Theme()
	textSize := th.Size(theme.SizeNameText)
	subSize := max(textSize-2, 10)

	inputBg := resolveColor(th, theme.ColorNameInputBackground, PaletteOriginal.InputBg)
	border := resolveColor(th, ColorNameBorder, PaletteOriginal.Border)
	accent := roleColor(th, r.rg.Role)
	fg := resolveColor(th, theme.ColorNameForeground, PaletteOriginal.Foreground)
	muted := resolveColor(th, ColorNameMuted, PaletteOriginal.Muted)
	disabledCol := resolveColor(th, ColorNameDisabled, PaletteOriginal.Disabled)

	selIdx := r.rg.SelectedIndex()
	focusIdx := selIdx
	if focusIdx < 0 {
		focusIdx = r.rg.firstEnabledIndex()
	}

	for i, vis := range r.rows {
		opt := r.rg.Options[i]
		selected := i == selIdx
		disabled := r.rg.Disabled() || opt.Disabled
		hovered := !disabled && i == r.rg.hoveredIdx
		pressed := !disabled && i == r.rg.pressedIdx
		focusedRow := !disabled && r.rg.focused && i == focusIdx

		vis.labelTxt.Text = opt.Label
		vis.labelTxt.TextSize = textSize
		vis.subTxt.Text = opt.SubLabel
		vis.subTxt.TextSize = subSize

		var rowFill, rowStroke, ringFill, ringStroke, dotFill, labelColor, subColor color.Color
		rowFill = color.Transparent
		rowStroke = color.Transparent
		ringStrokeW := float32(1)

		if disabled {
			ringFill = withAlpha(inputBg, 0x80)
			ringStroke = withAlpha(disabledCol, 0x88)
			dotFill = disabledCol
			labelColor = disabledCol
			subColor = disabledCol
		} else {
			switch {
			case pressed:
				rowFill = withAlpha(accent, 0x22)
			case hovered:
				rowFill = withAlpha(accent, 0x10)
			case focusedRow:
				rowFill = withAlpha(accent, 0x12)
			}

			if focusedRow {
				rowStroke = withAlpha(accent, 0x66)
				ringStrokeW = 2
			}

			if selected {
				ringFill = withAlpha(accent, 0x1e)
				ringStroke = accent
				dotFill = accent
				labelColor = fg
			} else {
				ringFill = inputBg
				if hovered || focusedRow {
					ringStroke = accent
				} else {
					ringStroke = border
				}
				dotFill = color.Transparent
				labelColor = fg
			}
			subColor = muted
		}

		vis.rowBg.FillColor = rowFill
		vis.rowBg.StrokeColor = rowStroke

		vis.ring.FillColor = ringFill
		vis.ring.StrokeColor = ringStroke
		vis.ring.StrokeWidth = ringStrokeW

		vis.dot.FillColor = dotFill
		if selected {
			vis.dot.Show()
		} else {
			vis.dot.Hide()
		}

		vis.labelTxt.Color = labelColor
		vis.subTxt.Color = subColor

		vis.rowBg.Refresh()
		vis.ring.Refresh()
		vis.dot.Refresh()
		vis.labelTxt.Refresh()
		vis.subTxt.Refresh()
	}

	r.Layout(r.rg.Size())
}

func (r *radioGroupRenderer) Objects() []fyne.CanvasObject { return r.objects }
func (r *radioGroupRenderer) Destroy()                     {}
