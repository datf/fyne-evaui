package evaui

import (
	"image/color"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
)

// Role selects the semantic border, fill, and text styling of a Button.
type Role int

const (
	RoleDefault Role = iota
	RolePrimary      // Amber directive action
	RoleConfirm      // Mint approval / ready action
	RoleAlert        // Red emergency / destructive action
	RoleGhost        // Subtle outline, transparent resting fill
)

// Button is a sharp-cornered, 1px-bordered button styled by semantic Role.
type Button struct {
	widget.DisableableWidget

	Label    string
	Role     Role
	OnTapped func()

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

// NewButton constructs an EVA-UI button for the given role.
func NewButton(label string, role Role, onTapped func()) *Button {
	b := &Button{
		Label:    label,
		Role:     role,
		OnTapped: onTapped,
	}
	b.ExtendBaseWidget(b)
	return b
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
	if r.btn.focused && !r.btn.Disabled() {
		r.bg.StrokeWidth = 2
	} else {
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
	amber := resolveColor(th, ColorNameAmber, PaletteOriginal.Amber)
	fgDefault := resolveColor(th, theme.ColorNameForeground, PaletteOriginal.Foreground)
	muted := resolveColor(th, ColorNameMuted, PaletteOriginal.Muted)

	if r.btn.Disabled() {
		return withAlpha(panelBg, 0x80), withAlpha(muted, 0x66), muted
	}

	var accent color.Color
	switch r.btn.Role {
	case RolePrimary:
		accent = amber
	case RoleConfirm:
		accent = resolveColor(th, ColorNameMint, PaletteOriginal.Mint)
	case RoleAlert:
		accent = resolveColor(th, ColorNameAlert, PaletteOriginal.Alert)
	case RoleGhost:
		accent = fgDefault
	default:
		accent = resolveColor(th, ColorNameBorder, PaletteOriginal.Border)
	}

	switch {
	case r.btn.pressed:
		return accent, accent, bgDark
	case r.btn.hovered:
		return withAlpha(accent, 0x38), accent, accent
	case r.btn.focused:
		if r.btn.Role == RoleDefault || r.btn.Role == RoleGhost {
			return withAlpha(amber, 0x22), amber, fgDefault
		}
		return withAlpha(accent, 0x2c), accent, accent
	case r.btn.Role == RoleGhost:
		return color.Transparent, withAlpha(accent, 0x55), accent
	case r.btn.Role == RoleDefault:
		return panelBg, accent, fgDefault
	default:
		return withAlpha(accent, 0x1c), accent, accent
	}
}
