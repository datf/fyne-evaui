package evaui

import (
	"image/color"
	"math"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
)

// SegmentTone selects the active fill color of a SegmentOption.
type SegmentTone int

const (
	SegmentToneDefault SegmentTone = iota // Amber active fill
	SegmentToneMint                       // Mint nominal active fill
	SegmentToneAlert                      // Alert-red critical active fill
)

// SegmentOption defines one selectable segment inside a SegmentedControl.
type SegmentOption struct {
	Label    string
	Value    string // Optional logical value; defaults to Label if empty
	Tone     SegmentTone
	Disabled bool
}

func (o SegmentOption) value() string {
	if o.Value != "" {
		return o.Value
	}
	return o.Label
}

// SegmentedControl is an EVA-UI mutually-exclusive button group sharing a thick
// outer border, thin 1px internal dividers, and inverted active bg/fg styling.
type SegmentedControl struct {
	widget.DisableableWidget

	Options    []SegmentOption
	Selected   string
	EqualWidth bool // Forces all segments to share identical width
	OnChanged  func(string)

	hoveredIdx int
	pressedIdx int
	focused    bool
}

var (
	_ fyne.Tappable     = (*SegmentedControl)(nil)
	_ fyne.Focusable    = (*SegmentedControl)(nil)
	_ fyne.Disableable  = (*SegmentedControl)(nil)
	_ desktop.Hoverable = (*SegmentedControl)(nil)
	_ desktop.Mouseable = (*SegmentedControl)(nil)
)

// NewSegmentedControl constructs a SegmentedControl from plain string labels.
func NewSegmentedControl(labels []string, onChanged func(string)) *SegmentedControl {
	opts := make([]SegmentOption, len(labels))
	for i, s := range labels {
		opts[i] = SegmentOption{Label: s, Value: s}
	}
	return NewSegmentedControlWithOptions(opts, onChanged)
}

// NewSegmentedControlWithOptions constructs a SegmentedControl with per-item tones and values.
func NewSegmentedControlWithOptions(options []SegmentOption, onChanged func(string)) *SegmentedControl {
	sc := &SegmentedControl{
		Options:    options,
		OnChanged:  onChanged,
		hoveredIdx: -1,
		pressedIdx: -1,
	}
	sc.ExtendBaseWidget(sc)
	return sc
}

// SelectedIndex returns the active segment index, or -1 if none matches.
func (sc *SegmentedControl) SelectedIndex() int {
	if sc.Selected == "" {
		return -1
	}
	for i, opt := range sc.Options {
		if opt.value() == sc.Selected {
			return i
		}
	}
	return -1
}

// SetSelected activates the matching segment value and fires OnChanged if it changed.
func (sc *SegmentedControl) SetSelected(value string) {
	if sc.Selected == value {
		return
	}
	sc.Selected = value
	sc.Refresh()
	if sc.OnChanged != nil {
		sc.OnChanged(value)
	}
}

// SetSelectedIndex activates the segment at idx if in range and not disabled.
func (sc *SegmentedControl) SetSelectedIndex(idx int) {
	if idx < 0 || idx >= len(sc.Options) || sc.Options[idx].Disabled {
		return
	}
	sc.SetSelected(sc.Options[idx].value())
}

// SetOptions replaces the segments and refreshes the control.
func (sc *SegmentedControl) SetOptions(options []SegmentOption) {
	sc.Options = options
	sc.hoveredIdx = -1
	sc.pressedIdx = -1
	sc.Refresh()
}

func (sc *SegmentedControl) Tapped(ev *fyne.PointEvent) {
	if sc.Disabled() {
		return
	}
	idx := sc.indexAt(ev.Position)
	if idx < 0 || sc.Options[idx].Disabled {
		return
	}
	if cnv := fyne.CurrentApp().Driver().CanvasForObject(sc); cnv != nil {
		cnv.Focus(sc)
	}
	sc.SetSelectedIndex(idx)
}

func (sc *SegmentedControl) FocusGained() {
	if sc.Disabled() {
		return
	}
	sc.focused = true
	sc.Refresh()
}

func (sc *SegmentedControl) FocusLost() {
	if !sc.focused && sc.pressedIdx == -1 {
		return
	}
	sc.focused = false
	sc.pressedIdx = -1
	sc.Refresh()
}

func (sc *SegmentedControl) TypedRune(_ rune) {}

func (sc *SegmentedControl) TypedKey(ev *fyne.KeyEvent) {
	if sc.Disabled() {
		return
	}
	switch ev.Name {
	case fyne.KeyRight, fyne.KeyDown:
		sc.moveSelection(1)
	case fyne.KeyLeft, fyne.KeyUp:
		sc.moveSelection(-1)
	case fyne.KeyHome:
		sc.selectEdge(true)
	case fyne.KeyEnd:
		sc.selectEdge(false)
	case fyne.KeySpace, fyne.KeyReturn, fyne.KeyEnter:
		if sc.SelectedIndex() < 0 {
			sc.selectEdge(true)
		}
	case fyne.KeyEscape:
		dismissTopOverlay(sc)
	}
}

func (sc *SegmentedControl) moveSelection(delta int) {
	n := len(sc.Options)
	if n == 0 {
		return
	}
	cur := sc.SelectedIndex()
	if cur < 0 {
		sc.selectEdge(delta > 0)
		return
	}
	for step := 1; step <= n; step++ {
		idx := (cur + delta*step + n*step) % n
		if !sc.Options[idx].Disabled {
			sc.SetSelectedIndex(idx)
			return
		}
	}
}

func (sc *SegmentedControl) selectEdge(first bool) {
	if first {
		for i, opt := range sc.Options {
			if !opt.Disabled {
				sc.SetSelectedIndex(i)
				return
			}
		}
		return
	}
	for i := len(sc.Options) - 1; i >= 0; i-- {
		if !sc.Options[i].Disabled {
			sc.SetSelectedIndex(i)
			return
		}
	}
}

func (sc *SegmentedControl) MouseIn(ev *desktop.MouseEvent) {
	if sc.Disabled() {
		return
	}
	sc.updateHover(ev.Position)
}

func (sc *SegmentedControl) MouseMoved(ev *desktop.MouseEvent) {
	if sc.Disabled() {
		return
	}
	sc.updateHover(ev.Position)
}

func (sc *SegmentedControl) MouseOut() {
	if sc.hoveredIdx == -1 && sc.pressedIdx == -1 {
		return
	}
	sc.hoveredIdx = -1
	sc.pressedIdx = -1
	sc.Refresh()
}

func (sc *SegmentedControl) MouseDown(ev *desktop.MouseEvent) {
	if sc.Disabled() {
		return
	}
	idx := sc.indexAt(ev.Position)
	if idx < 0 || sc.Options[idx].Disabled {
		return
	}
	sc.pressedIdx = idx
	sc.Refresh()
}

func (sc *SegmentedControl) MouseUp(_ *desktop.MouseEvent) {
	if sc.pressedIdx == -1 {
		return
	}
	sc.pressedIdx = -1
	sc.Refresh()
}

func (sc *SegmentedControl) updateHover(pos fyne.Position) {
	idx := sc.indexAt(pos)
	if idx >= 0 && sc.Options[idx].Disabled {
		idx = -1
	}
	if idx != sc.hoveredIdx {
		sc.hoveredIdx = idx
		sc.Refresh()
	}
}

const (
	segOuterBorder float32 = 2
	segDividerW    float32 = 1
	segPadX        float32 = 12
)

func (sc *SegmentedControl) segmentMinWidth(idx int) float32 {
	if idx < 0 || idx >= len(sc.Options) {
		return 56
	}
	textSize := sc.Theme().Size(theme.SizeNameText)
	// Measure bold width so segments never shift when selected/deselected.
	tw := fyne.MeasureText(sc.Options[idx].Label, textSize, fyne.TextStyle{Bold: true}).Width
	return ceilPx(max(tw+segPadX*2, 56))
}

func (sc *SegmentedControl) segmentHeights() float32 {
	textSize := sc.Theme().Size(theme.SizeNameText)
	th := fyne.MeasureText("Mg", textSize, fyne.TextStyle{Bold: true}).Height
	return ceilPx(max(th+14, 34))
}

type segBounds struct {
	x float32
	w float32
}

func (sc *SegmentedControl) computeSegmentBounds(totalW float32) []segBounds {
	n := len(sc.Options)
	if n == 0 {
		return nil
	}

	totalW = snapPx(totalW)
	innerW := max(totalW-segOuterBorder*2, 0)
	divTotal := float32(n-1) * segDividerW
	availW := max(innerW-divTotal, 0)

	rawW := make([]float32, n)
	if sc.EqualWidth {
		each := availW / float32(n)
		for i := range rawW {
			rawW[i] = each
		}
	} else {
		var natSum float32
		for i := range rawW {
			rawW[i] = sc.segmentMinWidth(i)
			natSum += rawW[i]
		}
		extra := availW - natSum
		for i := range rawW {
			if extra >= 0 {
				rawW[i] += extra / float32(n)
			} else if natSum > 0 {
				rawW[i] = availW * (rawW[i] / natSum)
			}
		}
	}

	// Snap cumulative edges to whole pixels so every fill and 1px divider is pixel-aligned.
	out := make([]segBounds, n)
	var cumRaw, cumSnapped float32
	x := segOuterBorder
	for i := 0; i < n; i++ {
		var w float32
		if i == n-1 {
			w = max(totalW-segOuterBorder-x, 0)
		} else {
			cumRaw += rawW[i]
			nextSnapped := snapPx(cumRaw)
			w = max(nextSnapped-cumSnapped, 0)
			cumSnapped = nextSnapped
		}
		out[i] = segBounds{x: x, w: w}
		x += w + segDividerW
	}
	return out
}

func (sc *SegmentedControl) indexAt(pos fyne.Position) int {
	sz := sc.Size()
	if pos.Y < 0 || pos.Y > sz.Height {
		return -1
	}
	bounds := sc.computeSegmentBounds(sz.Width)
	for i, b := range bounds {
		if pos.X >= b.x && pos.X <= b.x+b.w {
			return i
		}
	}
	return -1
}

func (sc *SegmentedControl) CreateRenderer() fyne.WidgetRenderer {
	baseBg := canvas.NewRectangle(color.Transparent)
	baseBg.CornerRadius = 0

	r := &segmentedRenderer{
		sc:           sc,
		baseBg:       baseBg,
		borderTop:    canvas.NewRectangle(color.Transparent),
		borderBottom: canvas.NewRectangle(color.Transparent),
		borderLeft:   canvas.NewRectangle(color.Transparent),
		borderRight:  canvas.NewRectangle(color.Transparent),
	}
	r.Refresh()
	return r
}

type segmentVisual struct {
	bg  *canvas.Rectangle
	txt *canvas.Text
}

type segmentedRenderer struct {
	sc           *SegmentedControl
	baseBg       *canvas.Rectangle
	borderTop    *canvas.Rectangle
	borderBottom *canvas.Rectangle
	borderLeft   *canvas.Rectangle
	borderRight  *canvas.Rectangle
	segments     []segmentVisual
	dividers     []*canvas.Rectangle
	objects      []fyne.CanvasObject
}

func (r *segmentedRenderer) MinSize() fyne.Size {
	n := len(r.sc.Options)
	h := r.sc.segmentHeights()
	if n == 0 {
		return fyne.NewSize(56, h)
	}

	var sumW float32
	if r.sc.EqualWidth {
		var maxW float32
		for i := 0; i < n; i++ {
			maxW = max(maxW, r.sc.segmentMinWidth(i))
		}
		sumW = maxW * float32(n)
	} else {
		for i := 0; i < n; i++ {
			sumW += r.sc.segmentMinWidth(i)
		}
	}

	totalW := segOuterBorder*2 + sumW + float32(n-1)*segDividerW
	return fyne.NewSize(ceilPx(totalW), h)
}

func (r *segmentedRenderer) Layout(size fyne.Size) {
	w := snapPx(size.Width)
	h := snapPx(size.Height)
	if w <= 0 || h <= 0 {
		return
	}

	r.baseBg.Move(fyne.NewPos(0, 0))
	r.baseBg.Resize(fyne.NewSize(w, h))

	// Four crisp 0-stroke GPU quads form the shared 2px outer border.
	r.borderTop.Move(fyne.NewPos(0, 0))
	r.borderTop.Resize(fyne.NewSize(w, segOuterBorder))

	r.borderBottom.Move(fyne.NewPos(0, max(h-segOuterBorder, 0)))
	r.borderBottom.Resize(fyne.NewSize(w, segOuterBorder))

	innerH := max(h-segOuterBorder*2, 0)
	r.borderLeft.Move(fyne.NewPos(0, segOuterBorder))
	r.borderLeft.Resize(fyne.NewSize(segOuterBorder, innerH))

	r.borderRight.Move(fyne.NewPos(max(w-segOuterBorder, 0), segOuterBorder))
	r.borderRight.Resize(fyne.NewSize(segOuterBorder, innerH))

	n := len(r.segments)
	if n == 0 {
		return
	}

	innerY := segOuterBorder
	bounds := r.sc.computeSegmentBounds(w)

	for i, vis := range r.segments {
		b := bounds[i]
		vis.bg.Move(fyne.NewPos(b.x, innerY))
		vis.bg.Resize(fyne.NewSize(b.w, innerH))

		tm := vis.txt.MinSize()
		textH := ceilPx(tm.Height)
		textY := snapPx(innerY + (innerH-textH)/2)
		vis.txt.Move(fyne.NewPos(b.x, textY))
		vis.txt.Resize(fyne.NewSize(b.w, textH))

		if i < len(r.dividers) {
			r.dividers[i].Move(fyne.NewPos(b.x+b.w, innerY))
			r.dividers[i].Resize(fyne.NewSize(segDividerW, innerH))
		}
	}
}

func (r *segmentedRenderer) Refresh() {
	n := len(r.sc.Options)
	wantDivs := max(n-1, 0)

	if len(r.segments) != n || len(r.dividers) != wantDivs {
		r.segments = make([]segmentVisual, n)
		for i := range r.segments {
			bg := canvas.NewRectangle(color.Transparent)
			bg.CornerRadius = 0

			txt := canvas.NewText("", color.White)
			txt.Alignment = fyne.TextAlignCenter
			txt.TextStyle = fyne.TextStyle{}

			r.segments[i] = segmentVisual{bg: bg, txt: txt}
		}

		r.dividers = make([]*canvas.Rectangle, wantDivs)
		for i := range r.dividers {
			d := canvas.NewRectangle(color.Transparent)
			d.CornerRadius = 0
			r.dividers[i] = d
		}

		// Z-order: base fill -> segment fills -> thin 1px dividers -> crisp 2px outer border bars -> text.
		r.objects = make([]fyne.CanvasObject, 0, 5+n*2+wantDivs)
		r.objects = append(r.objects, r.baseBg)
		for _, vis := range r.segments {
			r.objects = append(r.objects, vis.bg)
		}
		for _, d := range r.dividers {
			r.objects = append(r.objects, d)
		}
		r.objects = append(r.objects, r.borderTop, r.borderBottom, r.borderLeft, r.borderRight)
		for _, vis := range r.segments {
			r.objects = append(r.objects, vis.txt)
		}
	}

	th := r.sc.Theme()
	textSize := th.Size(theme.SizeNameText)

	bgDark := resolveColor(th, theme.ColorNameBackground, PaletteOriginal.Background)
	panelBg := resolveColor(th, ColorNamePanel, PaletteOriginal.Panel)
	inputBg := resolveColor(th, theme.ColorNameInputBackground, PaletteOriginal.InputBg)
	amber := resolveColor(th, ColorNameAmber, PaletteOriginal.Amber)
	mint := resolveColor(th, ColorNameMint, PaletteOriginal.Mint)
	alert := resolveColor(th, ColorNameAlert, PaletteOriginal.Alert)
	fg := resolveColor(th, theme.ColorNameForeground, PaletteOriginal.Foreground)
	muted := resolveColor(th, ColorNameMuted, PaletteOriginal.Muted)

	toneColor := func(t SegmentTone) color.Color {
		switch t {
		case SegmentToneMint:
			return mint
		case SegmentToneAlert:
			return alert
		default:
			return amber
		}
	}

	selIdx := r.sc.SelectedIndex()
	activeAccent := amber
	if selIdx >= 0 {
		activeAccent = toneColor(r.sc.Options[selIdx].Tone)
	}

	// Opaque frame and divider colors matched to the active tone avoid muddy alpha halos.
	var outerColor color.Color = activeAccent
	var dividerColor color.Color = blendColor(panelBg, activeAccent, 0.45)

	switch {
	case r.sc.Disabled():
		outerColor = blendColor(panelBg, muted, 0.45)
		dividerColor = blendColor(panelBg, muted, 0.28)
	case r.sc.focused:
		outerColor = blendColor(activeAccent, fg, 0.30)
	case selIdx < 0:
		outerColor = blendColor(panelBg, amber, 0.65)
		dividerColor = blendColor(panelBg, amber, 0.38)
	}

	r.baseBg.FillColor = panelBg
	r.borderTop.FillColor = outerColor
	r.borderBottom.FillColor = outerColor
	r.borderLeft.FillColor = outerColor
	r.borderRight.FillColor = outerColor

	for i, vis := range r.segments {
		opt := r.sc.Options[i]
		selected := i == selIdx
		disabled := r.sc.Disabled() || opt.Disabled
		hovered := !disabled && i == r.sc.hoveredIdx
		pressed := !disabled && i == r.sc.pressedIdx
		accent := toneColor(opt.Tone)

		vis.txt.Text = opt.Label
		vis.txt.TextSize = textSize

		var fill, txtColor color.Color
		switch {
		case disabled && selected:
			fill = blendColor(panelBg, muted, 0.55)
			txtColor = bgDark
			vis.txt.TextStyle = fyne.TextStyle{Bold: true}
		case disabled:
			fill = inputBg
			txtColor = blendColor(panelBg, muted, 0.45)
			vis.txt.TextStyle = fyne.TextStyle{Bold: false}
		case selected:
			fill = accent
			txtColor = bgDark
			vis.txt.TextStyle = fyne.TextStyle{Bold: true}
		case pressed:
			fill = blendColor(panelBg, accent, 0.28)
			txtColor = accent
			vis.txt.TextStyle = fyne.TextStyle{Bold: false}
		case hovered:
			fill = blendColor(panelBg, accent, 0.14)
			txtColor = fg
			vis.txt.TextStyle = fyne.TextStyle{Bold: false}
		default:
			fill = panelBg
			txtColor = muted
			vis.txt.TextStyle = fyne.TextStyle{Bold: false}
		}

		vis.bg.FillColor = fill
		vis.txt.Color = txtColor
		vis.bg.Refresh()
		vis.txt.Refresh()
	}

	for _, d := range r.dividers {
		d.FillColor = dividerColor
		d.Refresh()
	}

	r.baseBg.Refresh()
	r.borderTop.Refresh()
	r.borderBottom.Refresh()
	r.borderLeft.Refresh()
	r.borderRight.Refresh()
	r.Layout(r.sc.Size())
}

func (r *segmentedRenderer) Objects() []fyne.CanvasObject { return r.objects }
func (r *segmentedRenderer) Destroy()                     {}

func snapPx(v float32) float32 {
	return float32(math.Round(float64(v)))
}

func ceilPx(v float32) float32 {
	return float32(math.Ceil(float64(v)))
}
