package evaui

import (
	"image/color"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
)

// Button is a sharp-cornered, 1px-bordered button styled by semantic Role.
// When Solid is false (NewButton), it renders colored text on a tinted dark fill.
// When Solid is true (NewSolidButton), it renders black text on a solid accent fill.
type Button struct {
	widget.DisableableWidget

	Label      string
	Role       Role
	Solid      bool
	Compact    bool
	Borderless bool
	OnTapped   func()

	hovered bool
	pressed bool
	focused bool
}

var (
	_ fyne.Tappable     = (*Button)(nil)
	_ fyne.Focusable    = (*Button)(nil)
	_ fyne.Disableable  = (*Button)(nil)
	_ desktop.Hoverable = (*Button)(nil)
	_ desktop.Mouseable = (*Button)(nil)
)

// NewButton constructs a tinted EVA-UI button (accent foreground on translucent dark fill)
// for the given semantic role.
func NewButton(label string, role Role, onTapped func()) *Button {
	b := &Button{
		Label:    label,
		Role:     role,
		Solid:    false,
		OnTapped: onTapped,
	}
	b.ExtendBaseWidget(b)
	return b
}

// NewSolidButton constructs a high-emphasis inverted EVA-UI button (black foreground on
// solid accent fill) for the given semantic role.
func NewSolidButton(label string, role Role, onTapped func()) *Button {
	b := &Button{
		Label:    label,
		Role:     role,
		Solid:    true,
		OnTapped: onTapped,
	}
	b.ExtendBaseWidget(b)
	return b
}

// SetText updates the button label and refreshes only if changed.
func (b *Button) SetText(label string) {
	if b.Label == label {
		return
	}
	b.Label = label
	b.Refresh()
}

// SetRole updates the button's semantic role and refreshes only if changed.
func (b *Button) SetRole(role Role) {
	if b.Role == role {
		return
	}
	b.Role = role
	b.Refresh()
}

// SetSolid toggles between solid and tinted button weight and refreshes only if changed.
func (b *Button) SetSolid(solid bool) {
	if b.Solid == solid {
		return
	}
	b.Solid = solid
	b.Refresh()
}

func (b *Button) setBorderless(v bool) {
	if b.Borderless == v {
		return
	}
	b.Borderless = v
	b.Refresh()
}

func (b *Button) Tapped(_ *fyne.PointEvent) {
	if b.Disabled() {
		return
	}
	if b.OnTapped != nil {
		b.OnTapped()
	}
}

func (b *Button) FocusGained() {
	if b.Disabled() {
		return
	}
	b.focused = true
	b.Refresh()
	scrollFocusedIntoView(b)
}

func (b *Button) FocusLost() {
	if !b.focused && !b.pressed {
		return
	}
	b.focused = false
	b.pressed = false
	b.Refresh()
}

func (b *Button) TypedRune(_ rune) {}

func (b *Button) TypedKey(ev *fyne.KeyEvent) {
	if b.Disabled() {
		return
	}
	switch ev.Name {
	case fyne.KeySpace, fyne.KeyReturn, fyne.KeyEnter:
		b.Tapped(nil)
	case fyne.KeyEscape:
		dismissTopOverlay(b)
	}
}

func (b *Button) MouseIn(_ *desktop.MouseEvent) {
	if b.Disabled() {
		return
	}
	b.hovered = true
	b.Refresh()
}

func (b *Button) MouseMoved(_ *desktop.MouseEvent) {}

func (b *Button) MouseOut() {
	if !b.hovered && !b.pressed {
		return
	}
	b.hovered = false
	b.pressed = false
	b.Refresh()
}

func (b *Button) MouseDown(_ *desktop.MouseEvent) {
	if b.Disabled() {
		return
	}
	b.pressed = true
	b.Refresh()
}

func (b *Button) MouseUp(_ *desktop.MouseEvent) {
	if !b.pressed {
		return
	}
	b.pressed = false
	b.Refresh()
}

func (b *Button) CreateRenderer() fyne.WidgetRenderer {
	bg := canvas.NewRectangle(color.Transparent)
	bg.CornerRadius = 0
	bg.StrokeWidth = 1

	txt := canvas.NewText(b.Label, color.White)
	txt.Alignment = fyne.TextAlignCenter
	txt.TextStyle = fyne.TextStyle{Bold: true}

	r := &buttonRenderer{
		btn:     b,
		bg:      bg,
		txt:     txt,
		objects: []fyne.CanvasObject{bg, txt},
	}
	r.Refresh()
	return r
}

type buttonRenderer struct {
	btn     *Button
	bg      *canvas.Rectangle
	txt     *canvas.Text
	objects []fyne.CanvasObject
}

func (r *buttonRenderer) MinSize() fyne.Size {
	r.txt.TextSize = r.btn.Theme().Size(theme.SizeNameText)
	ts := fyne.MeasureText(r.btn.Label, r.txt.TextSize, r.txt.TextStyle)
	if r.btn.Compact {
		return fyne.NewSize(max(ts.Width+14, 28), max(ts.Height+8, 28))
	}
	return fyne.NewSize(max(ts.Width+24, 72), max(ts.Height+14, 32))
}

func (r *buttonRenderer) Layout(size fyne.Size) {
	r.bg.Move(fyne.NewPos(0, 0))
	r.bg.Resize(size)

	tm := r.txt.MinSize()
	r.txt.Move(fyne.NewPos(0, (size.Height-tm.Height)/2))
	r.txt.Resize(fyne.NewSize(size.Width, tm.Height))
}

func (r *buttonRenderer) Refresh() {
	th := r.btn.Theme()
	r.txt.Text = r.btn.Label
	r.txt.TextSize = th.Size(theme.SizeNameText)

	fill, border, fg := r.resolveColors(th)
	r.bg.FillColor = fill
	r.bg.StrokeColor = border
	switch {
	case r.btn.Borderless && !(r.btn.focused && !r.btn.Disabled()):
		r.bg.StrokeWidth = 0
		r.bg.StrokeColor = color.Transparent
	case r.btn.focused && !r.btn.Disabled():
		r.bg.StrokeWidth = 2
	default:
		r.bg.StrokeWidth = 1
	}
	r.txt.Color = fg

	r.bg.Refresh()
	r.txt.Refresh()
}

func (r *buttonRenderer) Objects() []fyne.CanvasObject { return r.objects }
func (r *buttonRenderer) Destroy()                     {}

func (r *buttonRenderer) resolveColors(th fyne.Theme) (fill, border, fg color.Color) {
	bgDark := resolveColor(th, theme.ColorNameBackground, PaletteOriginal.Background)
	panelBg := resolveColor(th, ColorNamePanel, PaletteOriginal.Panel)
	disabled := resolveColor(th, ColorNameDisabled, PaletteOriginal.Disabled)
	white := color.NRGBA{R: 0xff, G: 0xff, B: 0xff, A: 0xff}

	if r.btn.Disabled() {
		return withAlpha(panelBg, 0x80), withAlpha(disabled, 0x88), disabled
	}

	accent := roleColor(th, r.btn.Role)

	if r.btn.Solid {
		switch {
		case r.btn.pressed:
			return bgDark, accent, accent
		case r.btn.hovered:
			return blendColor(accent, white, 0.18), white, bgDark
		case r.btn.focused:
			return accent, white, bgDark
		default:
			return accent, accent, bgDark
		}
	}

	if r.btn.Role == RoleInformation {
		switch {
		case r.btn.pressed:
			return accent, accent, bgDark
		case r.btn.hovered:
			return withAlpha(white, 0x24), white, white
		case r.btn.focused:
			return withAlpha(white, 0x1c), white, white
		default:
			return withAlpha(accent, 0x14), accent, accent
		}
	}

	// Tinted-on-black buttons: RolePrimary (Amber), RoleSecondary (Mint), RoleAlternative (Blue), RoleAlert (Red).
	switch {
	case r.btn.pressed:
		return accent, accent, bgDark
	case r.btn.hovered:
		return withAlpha(accent, 0x38), accent, accent
	case r.btn.focused:
		return withAlpha(accent, 0x2c), accent, accent
	default:
		return withAlpha(accent, 0x1c), accent, accent
	}
}
