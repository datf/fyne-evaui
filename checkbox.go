package evaui

import (
	"image/color"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
)

// Checkbox is an EVA-UI squared checkbox with an inner filled square indicator,
// optional trailing secondary label, and full keyboard/mouse interaction.
type Checkbox struct {
	widget.DisableableWidget

	Label     string
	SubLabel  string // Optional muted secondary tag aligned to the trailing edge
	Role      Role
	Checked   bool
	OnChanged func(bool)

	hovered bool
	pressed bool
	focused bool
}

var (
	_ fyne.Tappable     = (*Checkbox)(nil)
	_ fyne.Focusable    = (*Checkbox)(nil)
	_ fyne.Disableable  = (*Checkbox)(nil)
	_ desktop.Hoverable = (*Checkbox)(nil)
	_ desktop.Mouseable = (*Checkbox)(nil)
)

// NewCheckbox constructs a squared EVA-UI checkbox.
func NewCheckbox(label string, onChanged func(bool)) *Checkbox {
	c := &Checkbox{
		Label:     label,
		OnChanged: onChanged,
	}
	c.ExtendBaseWidget(c)
	return c
}

// SetChecked updates the checked state and fires OnChanged if it changed.
func (c *Checkbox) SetChecked(checked bool) {
	if c.Checked == checked {
		return
	}
	c.Checked = checked
	c.Refresh()
	if c.OnChanged != nil {
		c.OnChanged(checked)
	}
}

// Toggle flips the checked state.
func (c *Checkbox) Toggle() {
	c.SetChecked(!c.Checked)
}

func (c *Checkbox) Tapped(_ *fyne.PointEvent) {
	if c.Disabled() {
		return
	}
	if cnv := fyne.CurrentApp().Driver().CanvasForObject(c); cnv != nil {
		cnv.Focus(c)
	}
	c.Toggle()
}

func (c *Checkbox) FocusGained() {
	if c.Disabled() {
		return
	}
	c.focused = true
	c.Refresh()
	scrollFocusedIntoView(c)
}

func (c *Checkbox) FocusLost() {
	if !c.focused && !c.pressed {
		return
	}
	c.focused = false
	c.pressed = false
	c.Refresh()
}

func (c *Checkbox) TypedRune(_ rune) {}

func (c *Checkbox) TypedKey(ev *fyne.KeyEvent) {
	if c.Disabled() {
		return
	}
	switch ev.Name {
	case fyne.KeySpace, fyne.KeyReturn, fyne.KeyEnter:
		c.Toggle()
	case fyne.KeyEscape:
		dismissTopOverlay(c)
	}
}

func (c *Checkbox) MouseIn(_ *desktop.MouseEvent) {
	if c.Disabled() {
		return
	}
	c.hovered = true
	c.Refresh()
}

func (c *Checkbox) MouseMoved(_ *desktop.MouseEvent) {}

func (c *Checkbox) MouseOut() {
	if !c.hovered && !c.pressed {
		return
	}
	c.hovered = false
	c.pressed = false
	c.Refresh()
}

func (c *Checkbox) MouseDown(_ *desktop.MouseEvent) {
	if c.Disabled() {
		return
	}
	c.pressed = true
	c.Refresh()
}

func (c *Checkbox) MouseUp(_ *desktop.MouseEvent) {
	if !c.pressed {
		return
	}
	c.pressed = false
	c.Refresh()
}

func (c *Checkbox) CreateRenderer() fyne.WidgetRenderer {
	rowBg := canvas.NewRectangle(color.Transparent)
	rowBg.CornerRadius = 0
	rowBg.StrokeWidth = 1

	box := canvas.NewRectangle(color.Transparent)
	box.CornerRadius = 0
	box.StrokeWidth = 1

	inner := canvas.NewRectangle(color.Transparent)
	inner.CornerRadius = 0

	labelTxt := canvas.NewText(c.Label, color.White)
	// labelTxt.TextStyle = fyne.TextStyle{Monospace: true}

	subTxt := canvas.NewText(c.SubLabel, color.White)
	subTxt.Alignment = fyne.TextAlignTrailing
	// subTxt.TextStyle = fyne.TextStyle{Monospace: true}

	r := &checkboxRenderer{
		cb:       c,
		rowBg:    rowBg,
		box:      box,
		inner:    inner,
		labelTxt: labelTxt,
		subTxt:   subTxt,
		objects:  []fyne.CanvasObject{rowBg, box, inner, labelTxt, subTxt},
	}
	r.Refresh()
	return r
}

type checkboxRenderer struct {
	cb       *Checkbox
	rowBg    *canvas.Rectangle
	box      *canvas.Rectangle
	inner    *canvas.Rectangle
	labelTxt *canvas.Text
	subTxt   *canvas.Text
	objects  []fyne.CanvasObject
}

const (
	cbPadX      float32 = 8
	cbPadY      float32 = 6
	cbBoxSize   float32 = 16
	cbInnerSize float32 = 8
	cbLabelGap  float32 = 10
	cbSubGap    float32 = 14
)

func (r *checkboxRenderer) MinSize() fyne.Size {
	textSize := r.cb.Theme().Size(theme.SizeNameText)
	subSize := max(textSize-2, 10)
	r.labelTxt.TextSize = textSize
	r.subTxt.TextSize = subSize

	w := cbPadX*2 + cbBoxSize
	h := cbBoxSize + cbPadY*2

	if r.cb.Label != "" {
		tm := fyne.MeasureText(r.cb.Label, textSize, r.labelTxt.TextStyle)
		w += cbLabelGap + tm.Width
		h = max(h, tm.Height+cbPadY*2)
	}
	if r.cb.SubLabel != "" {
		sm := fyne.MeasureText(r.cb.SubLabel, subSize, r.subTxt.TextStyle)
		w += cbSubGap + sm.Width
		h = max(h, sm.Height+cbPadY*2)
	}
	return fyne.NewSize(w, max(h, 30))
}

func (r *checkboxRenderer) Layout(size fyne.Size) {
	r.rowBg.Move(fyne.NewPos(0, 0))
	r.rowBg.Resize(size)

	boxX := cbPadX
	boxY := (size.Height - cbBoxSize) / 2
	r.box.Move(fyne.NewPos(boxX, boxY))
	r.box.Resize(fyne.NewSize(cbBoxSize, cbBoxSize))

	innerOff := (cbBoxSize - cbInnerSize) / 2
	r.inner.Move(fyne.NewPos(boxX+innerOff, boxY+innerOff))
	r.inner.Resize(fyne.NewSize(cbInnerSize, cbInnerSize))

	labelX := boxX + cbBoxSize + cbLabelGap
	availRight := max(size.Width-cbPadX, labelX)

	if r.cb.SubLabel != "" {
		r.subTxt.Show()
		sm := r.subTxt.MinSize()
		subX := max(availRight-sm.Width, labelX)
		r.subTxt.Move(fyne.NewPos(subX, (size.Height-sm.Height)/2))
		r.subTxt.Resize(fyne.NewSize(max(availRight-subX, 0), sm.Height))
		availRight = max(subX-cbSubGap, labelX)
	} else {
		r.subTxt.Hide()
	}

	if r.cb.Label != "" {
		r.labelTxt.Show()
		lm := r.labelTxt.MinSize()
		r.labelTxt.Move(fyne.NewPos(labelX, (size.Height-lm.Height)/2))
		r.labelTxt.Resize(fyne.NewSize(max(availRight-labelX, 0), lm.Height))
	} else {
		r.labelTxt.Hide()
	}
}

func (r *checkboxRenderer) Refresh() {
	th := r.cb.Theme()
	textSize := th.Size(theme.SizeNameText)

	inputBg := resolveColor(th, theme.ColorNameInputBackground, PaletteOriginal.InputBg)
	border := resolveColor(th, ColorNameBorder, PaletteOriginal.Border)
	accent := roleColor(th, r.cb.Role)
	fg := resolveColor(th, theme.ColorNameForeground, PaletteOriginal.Foreground)
	muted := resolveColor(th, ColorNameMuted, PaletteOriginal.Muted)
	disabled := resolveColor(th, ColorNameDisabled, PaletteOriginal.Disabled)

	r.labelTxt.Text = r.cb.Label
	r.labelTxt.TextSize = textSize
	r.subTxt.Text = r.cb.SubLabel
	r.subTxt.TextSize = max(textSize-2, 10)

	r.box.StrokeWidth = 1
	r.rowBg.FillColor = color.Transparent
	r.rowBg.StrokeColor = color.Transparent

	switch {
	case r.cb.Disabled():
		r.box.FillColor = withAlpha(inputBg, 0x80)
		r.box.StrokeColor = withAlpha(disabled, 0x88)
		r.inner.FillColor = disabled
		r.labelTxt.Color = disabled
		r.subTxt.Color = disabled
	default:
		if r.cb.pressed {
			r.rowBg.FillColor = withAlpha(accent, 0x22)
		} else if r.cb.hovered {
			r.rowBg.FillColor = withAlpha(accent, 0x10)
		} else if r.cb.focused {
			r.rowBg.FillColor = withAlpha(accent, 0x12)
		}

		if r.cb.focused {
			r.rowBg.StrokeColor = withAlpha(accent, 0x66)
			r.box.StrokeWidth = 2
		}

		if r.cb.Checked {
			r.box.FillColor = withAlpha(accent, 0x1e)
			r.box.StrokeColor = accent
			r.inner.FillColor = accent
			r.labelTxt.Color = fg
		} else {
			r.box.FillColor = inputBg
			if r.cb.hovered || r.cb.focused {
				r.box.StrokeColor = accent
			} else {
				r.box.StrokeColor = border
			}
			r.labelTxt.Color = fg
		}
		r.subTxt.Color = muted
	}

	if r.cb.Checked {
		r.inner.Show()
	} else {
		r.inner.Hide()
	}

	r.rowBg.Refresh()
	r.box.Refresh()
	r.inner.Refresh()
	r.labelTxt.Refresh()
	r.subTxt.Refresh()
}

func (r *checkboxRenderer) Objects() []fyne.CanvasObject { return r.objects }
func (r *checkboxRenderer) Destroy()                     {}
