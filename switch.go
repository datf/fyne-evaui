package evaui

import (
	"image/color"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
)

// SwitchTone selects the active accent color of a Switch.
type SwitchTone int

const (
	SwitchToneDefault SwitchTone = iota // Amber when ON
	SwitchToneConfirm                   // Mint when ON
	SwitchToneAlert                     // Red when ON
)

// Switch is an EVA-UI sharp-cornered binary toggle switch with a rectangular track,
// sliding square thumb, optional primary/secondary labels, and keyboard navigation.
type Switch struct {
	widget.DisableableWidget

	Label     string
	SubLabel  string // Optional muted secondary caption beneath Label
	Checked   bool
	Tone      SwitchTone
	OnChanged func(bool)

	hovered bool
	pressed bool
	focused bool
}

var (
	_ fyne.Tappable     = (*Switch)(nil)
	_ fyne.Focusable    = (*Switch)(nil)
	_ fyne.Disableable  = (*Switch)(nil)
	_ desktop.Hoverable = (*Switch)(nil)
	_ desktop.Mouseable = (*Switch)(nil)
)

// NewSwitch constructs a binary EVA-UI toggle switch. Pass "" for a bare switch.
func NewSwitch(label string, onChanged func(bool)) *Switch {
	s := &Switch{
		Label:     label,
		OnChanged: onChanged,
	}
	s.ExtendBaseWidget(s)
	return s
}

// SetChecked updates the toggle state and fires OnChanged if it changed.
func (s *Switch) SetChecked(checked bool) {
	if s.Checked == checked {
		return
	}
	s.Checked = checked
	s.Refresh()
	if s.OnChanged != nil {
		s.OnChanged(checked)
	}
}

// Toggle flips the switch state.
func (s *Switch) Toggle() {
	s.SetChecked(!s.Checked)
}

func (s *Switch) Tapped(_ *fyne.PointEvent) {
	if s.Disabled() {
		return
	}
	if cnv := fyne.CurrentApp().Driver().CanvasForObject(s); cnv != nil {
		cnv.Focus(s)
	}
	s.Toggle()
}

func (s *Switch) FocusGained() {
	if s.Disabled() {
		return
	}
	s.focused = true
	s.Refresh()
}

func (s *Switch) FocusLost() {
	if !s.focused && !s.pressed {
		return
	}
	s.focused = false
	s.pressed = false
	s.Refresh()
}

func (s *Switch) TypedRune(_ rune) {}

func (s *Switch) TypedKey(ev *fyne.KeyEvent) {
	if s.Disabled() {
		return
	}
	switch ev.Name {
	case fyne.KeySpace, fyne.KeyReturn, fyne.KeyEnter:
		s.Toggle()
	case fyne.KeyRight:
		s.SetChecked(true)
	case fyne.KeyLeft:
		s.SetChecked(false)
	case fyne.KeyEscape:
		dismissTopOverlay(s)
	}
}

func (s *Switch) MouseIn(_ *desktop.MouseEvent) {
	if s.Disabled() {
		return
	}
	s.hovered = true
	s.Refresh()
}

func (s *Switch) MouseMoved(_ *desktop.MouseEvent) {}

func (s *Switch) MouseOut() {
	if !s.hovered && !s.pressed {
		return
	}
	s.hovered = false
	s.pressed = false
	s.Refresh()
}

func (s *Switch) MouseDown(_ *desktop.MouseEvent) {
	if s.Disabled() {
		return
	}
	s.pressed = true
	s.Refresh()
}

func (s *Switch) MouseUp(_ *desktop.MouseEvent) {
	if !s.pressed {
		return
	}
	s.pressed = false
	s.Refresh()
}

func (s *Switch) CreateRenderer() fyne.WidgetRenderer {
	rowBg := canvas.NewRectangle(color.Transparent)
	rowBg.CornerRadius = 0
	rowBg.StrokeWidth = 1

	track := canvas.NewRectangle(color.Transparent)
	track.CornerRadius = 0
	track.StrokeWidth = 1

	// Subtle vertical index tick on the ON side of the track.
	onMark := canvas.NewRectangle(color.Transparent)
	onMark.CornerRadius = 0

	thumb := canvas.NewRectangle(color.Transparent)
	thumb.CornerRadius = 0

	labelTxt := canvas.NewText(s.Label, color.White)
	labelTxt.TextStyle = fyne.TextStyle{Bold: true}

	subTxt := canvas.NewText(s.SubLabel, color.White)
	// subTxt.TextStyle = fyne.TextStyle{Monospace: true}

	r := &switchRenderer{
		sw:       s,
		rowBg:    rowBg,
		track:    track,
		onMark:   onMark,
		thumb:    thumb,
		labelTxt: labelTxt,
		subTxt:   subTxt,
		objects:  []fyne.CanvasObject{rowBg, labelTxt, subTxt, track, onMark, thumb},
	}
	r.Refresh()
	return r
}

type switchRenderer struct {
	sw       *Switch
	rowBg    *canvas.Rectangle
	track    *canvas.Rectangle
	onMark   *canvas.Rectangle
	thumb    *canvas.Rectangle
	labelTxt *canvas.Text
	subTxt   *canvas.Text
	objects  []fyne.CanvasObject
}

const (
	swPadX      float32 = 8
	swPadY      float32 = 6
	swTrackW    float32 = 44
	swTrackH    float32 = 22
	swThumbSize float32 = 14
	swLabelGap  float32 = 16
	swSubGap    float32 = 2
)

func (r *switchRenderer) hasText() bool {
	return r.sw.Label != "" || r.sw.SubLabel != ""
}

func (r *switchRenderer) MinSize() fyne.Size {
	if !r.hasText() {
		return fyne.NewSize(swTrackW, swTrackH)
	}

	textSize := r.sw.Theme().Size(theme.SizeNameText)
	subSize := max(textSize-2, 10)
	r.labelTxt.TextSize = textSize
	r.subTxt.TextSize = subSize

	var textW, textH float32
	if r.sw.Label != "" {
		lm := fyne.MeasureText(r.sw.Label, textSize, r.labelTxt.TextStyle)
		textW = max(textW, lm.Width)
		textH += lm.Height
	}
	if r.sw.SubLabel != "" {
		sm := fyne.MeasureText(r.sw.SubLabel, subSize, r.subTxt.TextStyle)
		textW = max(textW, sm.Width)
		if textH > 0 {
			textH += swSubGap
		}
		textH += sm.Height
	}

	w := swPadX*2 + textW + swLabelGap + swTrackW
	h := max(textH+swPadY*2, swTrackH+swPadY*2)
	return fyne.NewSize(w, max(h, 34))
}

func (r *switchRenderer) Layout(size fyne.Size) {
	var trackX, trackY float32

	if r.hasText() {
		r.rowBg.Show()
		r.rowBg.Move(fyne.NewPos(0, 0))
		r.rowBg.Resize(size)

		trackX = max(size.Width-swPadX-swTrackW, swPadX)
		trackY = (size.Height - swTrackH) / 2

		textW := max(trackX-swPadX-swLabelGap, 0)
		var lm, sm fyne.Size
		var blockH float32
		if r.sw.Label != "" {
			lm = r.labelTxt.MinSize()
			blockH += lm.Height
		}
		if r.sw.SubLabel != "" {
			sm = r.subTxt.MinSize()
			if blockH > 0 {
				blockH += swSubGap
			}
			blockH += sm.Height
		}

		y := (size.Height - blockH) / 2
		if r.sw.Label != "" {
			r.labelTxt.Show()
			r.labelTxt.Move(fyne.NewPos(swPadX, y))
			r.labelTxt.Resize(fyne.NewSize(textW, lm.Height))
			y += lm.Height + swSubGap
		} else {
			r.labelTxt.Hide()
		}
		if r.sw.SubLabel != "" {
			r.subTxt.Show()
			r.subTxt.Move(fyne.NewPos(swPadX, y))
			r.subTxt.Resize(fyne.NewSize(textW, sm.Height))
		} else {
			r.subTxt.Hide()
		}
	} else {
		r.rowBg.Hide()
		r.labelTxt.Hide()
		r.subTxt.Hide()
		trackX = max((size.Width-swTrackW)/2, 0)
		trackY = max((size.Height-swTrackH)/2, 0)
	}

	r.track.Move(fyne.NewPos(trackX, trackY))
	r.track.Resize(fyne.NewSize(swTrackW, swTrackH))

	// Place a subtle vertical bar inside the left half of the track (visible when ON).
	const markH float32 = 8
	r.onMark.Move(fyne.NewPos(trackX+10, trackY+(swTrackH-markH)/2))
	r.onMark.Resize(fyne.NewSize(2, markH))

	inset := (swTrackH - swThumbSize) / 2
	thumbX := trackX + inset
	if r.sw.Checked {
		thumbX = trackX + swTrackW - inset - swThumbSize
	}
	r.thumb.Move(fyne.NewPos(thumbX, trackY+inset))
	r.thumb.Resize(fyne.NewSize(swThumbSize, swThumbSize))
}

func (r *switchRenderer) Refresh() {
	th := r.sw.Theme()
	textSize := th.Size(theme.SizeNameText)

	inputBg := resolveColor(th, theme.ColorNameInputBackground, PaletteOriginal.InputBg)
	border := resolveColor(th, ColorNameBorder, PaletteOriginal.Border)
	fg := resolveColor(th, theme.ColorNameForeground, PaletteOriginal.Foreground)
	muted := resolveColor(th, ColorNameMuted, PaletteOriginal.Muted)

	var accent color.Color
	switch r.sw.Tone {
	case SwitchToneConfirm:
		accent = resolveColor(th, ColorNameMint, PaletteOriginal.Mint)
	case SwitchToneAlert:
		accent = resolveColor(th, ColorNameAlert, PaletteOriginal.Alert)
	default:
		accent = resolveColor(th, ColorNameAmber, PaletteOriginal.Amber)
	}

	r.labelTxt.Text = r.sw.Label
	r.labelTxt.TextSize = textSize
	r.subTxt.Text = r.sw.SubLabel
	r.subTxt.TextSize = max(textSize-2, 10)

	r.track.StrokeWidth = 1
	r.rowBg.FillColor = color.Transparent
	r.rowBg.StrokeColor = color.Transparent

	switch {
	case r.sw.Disabled():
		r.track.FillColor = withAlpha(inputBg, 0x80)
		r.track.StrokeColor = withAlpha(muted, 0x66)
		r.thumb.FillColor = withAlpha(muted, 0x88)
		r.onMark.FillColor = color.Transparent
		r.labelTxt.Color = muted
		r.subTxt.Color = withAlpha(muted, 0x88)
	default:
		if r.sw.pressed {
			r.rowBg.FillColor = withAlpha(accent, 0x22)
		} else if r.sw.hovered {
			r.rowBg.FillColor = withAlpha(accent, 0x10)
		} else if r.sw.focused {
			r.rowBg.FillColor = withAlpha(accent, 0x12)
		}

		if r.sw.focused {
			r.rowBg.StrokeColor = withAlpha(accent, 0x66)
			r.track.StrokeWidth = 2
		}

		if r.sw.Checked {
			r.track.FillColor = withAlpha(accent, 0x24)
			r.track.StrokeColor = accent
			r.thumb.FillColor = accent
			r.onMark.FillColor = withAlpha(accent, 0x99)
			r.labelTxt.Color = fg
		} else {
			r.track.FillColor = inputBg
			if r.sw.hovered || r.sw.focused {
				r.track.StrokeColor = accent
				r.thumb.FillColor = fg
			} else {
				r.track.StrokeColor = border
				r.thumb.FillColor = muted
			}
			r.onMark.FillColor = color.Transparent
			r.labelTxt.Color = fg
		}
		r.subTxt.Color = muted
	}

	r.rowBg.Refresh()
	r.track.Refresh()
	r.onMark.Refresh()
	r.thumb.Refresh()
	r.labelTxt.Refresh()
	r.subTxt.Refresh()

	// Re-apply layout so thumb moves immediately between OFF (left) and ON (right).
	r.Layout(r.sw.Size())
}

func (r *switchRenderer) Objects() []fyne.CanvasObject { return r.objects }
func (r *switchRenderer) Destroy()                     {}

