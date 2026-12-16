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

// DialogTone selects the border and accent color of a Dialog.
type DialogTone int

const (
	DialogToneDefault DialogTone = iota // Amber accent
	DialogToneConfirm                   // Mint accent
	DialogToneAlert                     // Red critical/alert accent
)

// Dialog displays an EVA-UI modal overlay with a big in-body title (no header bar),
// optional eyebrow/subtitle, custom content, and bottom action buttons.
type Dialog struct {
	Eyebrow     string // Optional small tag above the big title (e.g. "DIRECTIVE // 16")
	Title       string // Large bold title rendered directly inside the dialog body
	Subtitle    string // Optional wrapped description below the title
	Content     fyne.CanvasObject
	Actions     []fyne.CanvasObject
	Tone        DialogTone
	Dismissible bool    // Allows backdrop click, top-right X button, and Esc to close
	MinWidth    float32 // Minimum modal width (defaults to 420)
	OnDismiss   func()  // Fired whenever the dialog is closed via backdrop, X, Esc, or Hide()

	canvas         fyne.Canvas
	overlay        *dialogOverlay
	frame          *dialogFrame
	prevFocused    fyne.Focusable
	prevOnTypedKey func(*fyne.KeyEvent)
	shown          bool
}

// NewDialog constructs a dismissible EVA-UI modal dialog with a big in-body title.
func NewDialog(title string, content fyne.CanvasObject, actions ...fyne.CanvasObject) *Dialog {
	return &Dialog{
		Title:       title,
		Content:     content,
		Actions:     actions,
		Dismissible: true,
		MinWidth:    420,
	}
}

// NewConfirmDialog builds a ready-to-use confirmation or alert dialog.
// Cancel or dismiss invokes onResult(false); confirm invokes onResult(true).
func NewConfirmDialog(title, message, confirmLabel, cancelLabel string, role Role, onResult func(confirmed bool)) *Dialog {
	if confirmLabel == "" {
		confirmLabel = "CONFIRM"
	}
	if cancelLabel == "" {
		cancelLabel = "CANCEL"
	}

	var d *Dialog
	decided := false
	finish := func(ok bool) {
		if decided {
			return
		}
		decided = true
		d.Hide()
		if onResult != nil {
			onResult(ok)
		}
	}

	cancelBtn := NewButton(cancelLabel, RoleGhost, func() { finish(false) })
	confirmBtn := NewButton(confirmLabel, role, func() { finish(true) })

	tone := DialogToneDefault
	switch role {
	case RoleAlert:
		tone = DialogToneAlert
	case RoleConfirm:
		tone = DialogToneConfirm
	}

	d = &Dialog{
		Title:       title,
		Subtitle:    message,
		Actions:     []fyne.CanvasObject{cancelBtn, confirmBtn},
		Tone:        tone,
		Dismissible: role != RoleAlert,
		MinWidth:    420,
		OnDismiss: func() {
			if !decided {
				decided = true
				if onResult != nil {
					onResult(false)
				}
			}
		},
	}
	return d
}

// Show presents the dialog centered over cnv.
func (d *Dialog) Show(cnv fyne.Canvas) {
	if cnv == nil || d.shown {
		return
	}
	if d.MinWidth <= 0 {
		d.MinWidth = 420
	}

	d.canvas = cnv
	d.prevFocused = cnv.Focused()
	d.frame = newDialogFrame(d)
	d.overlay = newDialogOverlay(d)
	d.shown = true

	// Chain canvas OnTypedKey so Esc closes the dialog even if no child widget is focused.
	d.prevOnTypedKey = cnv.OnTypedKey()
	cnv.SetOnTypedKey(func(ev *fyne.KeyEvent) {
		if ev.Name == fyne.KeyEscape && cnv.Overlays().Top() == d.overlay {
			if d.Dismissible {
				d.Hide()
			}
			return
		}
		if d.prevOnTypedKey != nil {
			d.prevOnTypedKey(ev)
		}
	})

	cnv.Overlays().Add(d.overlay)
	d.overlay.Resize(cnv.Size())
	d.overlay.Refresh()

	// Move keyboard focus into the dialog's focus ring right away.
	cnv.FocusNext()
}

// Hide closes the dialog, restores prior key handlers and focus, and triggers OnDismiss.
func (d *Dialog) Hide() {
	if !d.shown {
		return
	}
	d.shown = false

	cnv := d.canvas
	prevFocus := d.prevFocused
	prevKey := d.prevOnTypedKey
	overlay := d.overlay

	d.canvas = nil
	d.prevFocused = nil
	d.prevOnTypedKey = nil
	d.overlay = nil
	d.frame = nil

	if cnv != nil {
		cnv.SetOnTypedKey(prevKey)
		if overlay != nil {
			cnv.Overlays().Remove(overlay)
		}
		if prevFocus != nil {
			if obj, ok := prevFocus.(fyne.CanvasObject); !ok || obj.Visible() {
				cnv.Focus(prevFocus)
			}
		}
	}

	if d.OnDismiss != nil {
		d.OnDismiss()
	}
}

// Visible reports whether the dialog is currently shown.
func (d *Dialog) Visible() bool {
	return d.shown
}

// Refresh updates the dialog's visuals if it is currently shown.
func (d *Dialog) Refresh() {
	if d.shown && d.overlay != nil {
		d.overlay.Refresh()
	}
}

// --- Escape Delegation for Child Focusable Controls ---

type escapableOverlay interface {
	handleEscape()
}

func dismissTopOverlay(obj fyne.CanvasObject) {
	cnv := fyne.CurrentApp().Driver().CanvasForObject(obj)
	if cnv == nil {
		return
	}
	if esc, ok := cnv.Overlays().Top().(escapableOverlay); ok {
		esc.handleEscape()
	}
}

// --- Modal Backdrop Overlay ---

type dialogOverlay struct {
	widget.BaseWidget
	dlg *Dialog
}

var (
	_ fyne.Tappable          = (*dialogOverlay)(nil)
	_ fyne.SecondaryTappable = (*dialogOverlay)(nil)
	_ escapableOverlay       = (*dialogOverlay)(nil)
)

func newDialogOverlay(dlg *Dialog) *dialogOverlay {
	o := &dialogOverlay{dlg: dlg}
	o.ExtendBaseWidget(o)
	return o
}

func (o *dialogOverlay) handleEscape() {
	if o.dlg != nil && o.dlg.Dismissible {
		o.dlg.Hide()
	}
}

func (o *dialogOverlay) Tapped(_ *fyne.PointEvent) {
	if o.dlg != nil && o.dlg.Dismissible {
		o.dlg.Hide()
	}
}

func (o *dialogOverlay) TappedSecondary(_ *fyne.PointEvent) {
	if o.dlg != nil && o.dlg.Dismissible {
		o.dlg.Hide()
	}
}

func (o *dialogOverlay) CreateRenderer() fyne.WidgetRenderer {
	scrim := canvas.NewRectangle(color.NRGBA{R: 0x04, G: 0x05, B: 0x08, A: 0xc4})
	r := &dialogOverlayRenderer{
		overlay: o,
		scrim:   scrim,
		objects: []fyne.CanvasObject{scrim, o.dlg.frame},
	}
	r.Refresh()
	return r
}

type dialogOverlayRenderer struct {
	overlay *dialogOverlay
	scrim   *canvas.Rectangle
	objects []fyne.CanvasObject
}

const dialogViewportMargin float32 = 24

func (r *dialogOverlayRenderer) MinSize() fyne.Size {
	if r.overlay.dlg.canvas != nil {
		return r.overlay.dlg.canvas.Size()
	}
	return fyne.NewSize(460, 260)
}

func (r *dialogOverlayRenderer) Layout(size fyne.Size) {
	r.scrim.Move(fyne.NewPos(0, 0))
	r.scrim.Resize(size)

	frame := r.overlay.dlg.frame
	if frame == nil {
		return
	}

	maxW := max(size.Width-dialogViewportMargin*2, 240)
	maxH := max(size.Height-dialogViewportMargin*2, 160)

	w := min(max(frame.preferredWidth(), r.overlay.dlg.MinWidth), maxW)
	fullH := frame.measureHeight(w)

	var h float32
	if fullH > maxH && r.overlay.dlg.Content != nil {
		frame.setScrollable(true)
		h = maxH
	} else {
		frame.setScrollable(false)
		h = min(fullH, maxH)
	}

	x := max((size.Width-w)/2, dialogViewportMargin)
	y := max((size.Height-h)/2, dialogViewportMargin)
	frame.Move(fyne.NewPos(x, y))
	frame.Resize(fyne.NewSize(w, h))
}

func (r *dialogOverlayRenderer) Refresh() {
	r.scrim.Refresh()
	if r.overlay.dlg.frame != nil {
		r.overlay.dlg.frame.Refresh()
	}
	r.Layout(r.overlay.Size())
}

func (r *dialogOverlayRenderer) Objects() []fyne.CanvasObject { return r.objects }
func (r *dialogOverlayRenderer) Destroy()                     {}

// --- Dialog Card Frame (Big In-Body Title, No Header Bar) ---

type dialogFrame struct {
	widget.BaseWidget

	dlg       *Dialog
	subtitle  *widget.Label
	closeBtn  *dialogCloseBtn
	scroll    *container.Scroll
	bodyObj   fyne.CanvasObject
	actionRow *fyne.Container
}

var (
	_ fyne.Tappable          = (*dialogFrame)(nil)
	_ fyne.SecondaryTappable = (*dialogFrame)(nil)
)

func newDialogFrame(dlg *Dialog) *dialogFrame {
	f := &dialogFrame{
		dlg:     dlg,
		bodyObj: dlg.Content,
	}
	if dlg.Subtitle != "" {
		lbl := widget.NewLabel(dlg.Subtitle)
		lbl.Wrapping = fyne.TextWrapWord
		f.subtitle = lbl
	}
	if dlg.Dismissible {
		f.closeBtn = newDialogCloseBtn(func() {
			dlg.Hide()
		})
	}
	if len(dlg.Actions) > 0 {
		f.actionRow = container.NewHBox(dlg.Actions...)
	}
	f.ExtendBaseWidget(f)
	return f
}

// Absorb clicks inside the dialog surface so they don't dismiss via the backdrop.
func (f *dialogFrame) Tapped(_ *fyne.PointEvent)          {}
func (f *dialogFrame) TappedSecondary(_ *fyne.PointEvent) {}

func (f *dialogFrame) titleSize() float32 {
	return f.Theme().Size(theme.SizeNameHeadingText)
}

func (f *dialogFrame) setScrollable(scrollable bool) {
	if f.dlg.Content == nil {
		f.bodyObj = nil
		return
	}
	if scrollable {
		if f.scroll == nil {
			f.scroll = container.NewVScroll(f.dlg.Content)
		}
		f.bodyObj = f.scroll
	} else {
		f.scroll = nil
		f.bodyObj = f.dlg.Content
	}
}

const (
	dlgPadX       float32 = 22
	dlgPadY       float32 = 20
	dlgEyebrowGap float32 = 4
	dlgSubGap     float32 = 6
	dlgBodyGap    float32 = 16
	dlgActionGap  float32 = 16
	dlgCloseSize  float32 = 28
)

func (f *dialogFrame) preferredWidth() float32 {
	th := f.Theme()
	baseSize := th.Size(theme.SizeNameText)

	var w float32
	if f.dlg.Title != "" {
		tw := fyne.MeasureText(f.dlg.Title, f.titleSize(), fyne.TextStyle{Bold: true}).Width
		if f.closeBtn != nil {
			tw += dlgCloseSize + 14
		}
		w = max(w, tw)
	}
	if f.dlg.Eyebrow != "" {
		ew := fyne.MeasureText(f.dlg.Eyebrow, max(baseSize-2, 10), fyne.TextStyle{Bold: true}).Width
		if f.closeBtn != nil {
			ew += dlgCloseSize + 14
		}
		w = max(w, ew)
	}
	if f.dlg.Content != nil {
		w = max(w, f.dlg.Content.MinSize().Width)
	}
	if f.actionRow != nil {
		w = max(w, f.actionRow.MinSize().Width)
	}
	return w + 2 + dlgPadX*2
}

func (f *dialogFrame) measureHeight(width float32) float32 {
	th := f.Theme()
	baseSize := th.Size(theme.SizeNameText)
	innerW := max(width-2-dlgPadX*2, 120)

	h := float32(1) + dlgPadY // top border + top padding

	topBlockH := float32(0)
	if f.dlg.Eyebrow != "" {
		eh := fyne.MeasureText(f.dlg.Eyebrow, max(baseSize-2, 10), fyne.TextStyle{Bold: true}).Height
		topBlockH += eh + dlgEyebrowGap
	}
	if f.dlg.Title != "" {
		thH := fyne.MeasureText(f.dlg.Title, f.titleSize(), fyne.TextStyle{Bold: true}).Height
		topBlockH += thH
	}
	if f.closeBtn != nil {
		topBlockH = max(topBlockH, dlgCloseSize)
	}
	h += topBlockH

	if f.subtitle != nil {
		// Pre-size wrapped label to innerW so MinSize returns accurate wrapped height.
		f.subtitle.Resize(fyne.NewSize(innerW, 1))
		h += dlgSubGap + f.subtitle.MinSize().Height
	}

	if f.dlg.Content != nil {
		h += dlgBodyGap + f.dlg.Content.MinSize().Height
	}

	if f.actionRow != nil {
		h += dlgActionGap + 1 + 14 + f.actionRow.MinSize().Height
	}

	h += dlgPadY + 1 // bottom padding + bottom border
	return h
}

func (f *dialogFrame) CreateRenderer() fyne.WidgetRenderer {
	bg := canvas.NewRectangle(color.Transparent)
	bg.CornerRadius = 0
	bg.StrokeWidth = 1

	eyebrow := canvas.NewText(f.dlg.Eyebrow, color.White)
	eyebrow.TextStyle = fyne.TextStyle{Bold: true}

	title := canvas.NewText(f.dlg.Title, color.White)
	title.TextStyle = fyne.TextStyle{Bold: true}
	title.TextSize = f.titleSize()

	actionRule := canvas.NewRectangle(color.Transparent)

	r := &dialogFrameRenderer{
		frame:      f,
		bg:         bg,
		eyebrow:    eyebrow,
		title:      title,
		actionRule: actionRule,
	}
	r.Refresh()
	return r
}

type dialogFrameRenderer struct {
	frame      *dialogFrame
	bg         *canvas.Rectangle
	eyebrow    *canvas.Text
	title      *canvas.Text
	actionRule *canvas.Rectangle
	objects    []fyne.CanvasObject
}

func (r *dialogFrameRenderer) MinSize() fyne.Size {
	w := max(r.frame.preferredWidth(), r.frame.dlg.MinWidth)
	return fyne.NewSize(w, r.frame.measureHeight(w))
}

func (r *dialogFrameRenderer) Layout(size fyne.Size) {
	r.bg.Move(fyne.NewPos(0, 0))
	r.bg.Resize(size)

	innerX := float32(1) + dlgPadX
	innerW := max(size.Width-2-dlgPadX*2, 0)
	y := float32(1) + dlgPadY

	// Reserve space on the right of the header block if the X close button is present.
	titleAreaW := innerW
	if r.frame.closeBtn != nil {
		titleAreaW = max(innerW-dlgCloseSize-12, 0)
		r.frame.closeBtn.Move(fyne.NewPos(innerX+innerW-dlgCloseSize, y))
		r.frame.closeBtn.Resize(fyne.NewSize(dlgCloseSize, dlgCloseSize))
	}

	topStart := y
	if r.frame.dlg.Eyebrow != "" {
		r.eyebrow.Show()
		em := r.eyebrow.MinSize()
		r.eyebrow.Move(fyne.NewPos(innerX, y))
		r.eyebrow.Resize(fyne.NewSize(titleAreaW, em.Height))
		y += em.Height + dlgEyebrowGap
	} else {
		r.eyebrow.Hide()
	}

	if r.frame.dlg.Title != "" {
		r.title.Show()
		tm := r.title.MinSize()
		r.title.Move(fyne.NewPos(innerX, y))
		r.title.Resize(fyne.NewSize(titleAreaW, tm.Height))
		y += tm.Height
	} else {
		r.title.Hide()
	}

	if r.frame.closeBtn != nil {
		y = max(y, topStart+dlgCloseSize)
	}

	if r.frame.subtitle != nil {
		y += dlgSubGap
		r.frame.subtitle.Resize(fyne.NewSize(innerW, 1))
		sh := r.frame.subtitle.MinSize().Height
		r.frame.subtitle.Move(fyne.NewPos(innerX, y))
		r.frame.subtitle.Resize(fyne.NewSize(innerW, sh))
		y += sh
	}

	// Pin the bottom action row and subtle divider above the bottom padding.
	bottomLimit := size.Height - 1 - dlgPadY
	if r.frame.actionRow != nil {
		am := r.frame.actionRow.MinSize()
		actY := bottomLimit - am.Height
		actW := min(am.Width, innerW)
		r.frame.actionRow.Move(fyne.NewPos(innerX+max(innerW-actW, 0), actY))
		r.frame.actionRow.Resize(fyne.NewSize(actW, am.Height))

		ruleY := actY - 14 - 1
		r.actionRule.Show()
		r.actionRule.Move(fyne.NewPos(innerX, ruleY))
		r.actionRule.Resize(fyne.NewSize(innerW, 1))

		bottomLimit = ruleY - dlgActionGap
	} else {
		r.actionRule.Hide()
	}

	if r.frame.bodyObj != nil {
		bodyY := y + dlgBodyGap
		bodyH := max(bottomLimit-bodyY, 0)
		r.frame.bodyObj.Move(fyne.NewPos(innerX, bodyY))
		r.frame.bodyObj.Resize(fyne.NewSize(innerW, bodyH))
	}
}

func (r *dialogFrameRenderer) Refresh() {
	th := r.frame.Theme()
	baseSize := th.Size(theme.SizeNameText)

	panelBg := resolveColor(th, ColorNamePanel, PaletteOriginal.Panel)
	fg := resolveColor(th, theme.ColorNameForeground, PaletteOriginal.Foreground)
	muted := resolveColor(th, ColorNameMuted, PaletteOriginal.Muted)

	var accent color.Color
	switch r.frame.dlg.Tone {
	case DialogToneAlert:
		accent = resolveColor(th, ColorNameAlert, PaletteOriginal.Alert)
	case DialogToneConfirm:
		accent = resolveColor(th, ColorNameMint, PaletteOriginal.Mint)
	default:
		accent = resolveColor(th, ColorNameAmber, PaletteOriginal.Amber)
	}

	r.bg.FillColor = panelBg
	r.bg.StrokeColor = accent

	r.eyebrow.Text = r.frame.dlg.Eyebrow
	r.eyebrow.TextSize = max(baseSize-2, 10)
	r.eyebrow.Color = accent

	r.title.Text = r.frame.dlg.Title
	r.title.TextSize = r.frame.titleSize()
	if r.frame.dlg.Tone == DialogToneAlert {
		r.title.Color = accent
	} else {
		r.title.Color = fg
	}

	r.actionRule.FillColor = withAlpha(muted, 0x55)

	// Object order determines both draw order and Tab focus traversal:
	// content first -> bottom actions -> close button last (so Tab lands straight on form inputs).
	r.objects = r.objects[:0]
	r.objects = append(r.objects, r.bg, r.eyebrow, r.title)
	if r.frame.subtitle != nil {
		r.objects = append(r.objects, r.frame.subtitle)
	}
	if r.frame.bodyObj != nil {
		r.objects = append(r.objects, r.frame.bodyObj)
	}
	r.objects = append(r.objects, r.actionRule)
	if r.frame.actionRow != nil {
		r.objects = append(r.objects, r.frame.actionRow)
	}
	if r.frame.closeBtn != nil {
		r.objects = append(r.objects, r.frame.closeBtn)
	}

	r.bg.Refresh()
	r.eyebrow.Refresh()
	r.title.Refresh()
	r.actionRule.Refresh()
	if r.frame.subtitle != nil {
		r.frame.subtitle.Refresh()
	}
	if r.frame.bodyObj != nil {
		r.frame.bodyObj.Refresh()
	}
	if r.frame.actionRow != nil {
		r.frame.actionRow.Refresh()
	}
	if r.frame.closeBtn != nil {
		r.frame.closeBtn.Refresh()
	}
}

func (r *dialogFrameRenderer) Objects() []fyne.CanvasObject { return r.objects }
func (r *dialogFrameRenderer) Destroy()                     {}

// --- Compact Square Top-Right Close Button (Vector X, Focusable) ---

type dialogCloseBtn struct {
	widget.BaseWidget

	onTapped func()
	hovered  bool
	pressed  bool
	focused  bool
}

var (
	_ fyne.Tappable     = (*dialogCloseBtn)(nil)
	_ fyne.Focusable    = (*dialogCloseBtn)(nil)
	_ desktop.Hoverable = (*dialogCloseBtn)(nil)
	_ desktop.Mouseable = (*dialogCloseBtn)(nil)
)

func newDialogCloseBtn(onTapped func()) *dialogCloseBtn {
	b := &dialogCloseBtn{onTapped: onTapped}
	b.ExtendBaseWidget(b)
	return b
}

func (b *dialogCloseBtn) Tapped(_ *fyne.PointEvent) {
	if b.onTapped != nil {
		b.onTapped()
	}
}

func (b *dialogCloseBtn) FocusGained() {
	b.focused = true
	b.Refresh()
}

func (b *dialogCloseBtn) FocusLost() {
	b.focused = false
	b.pressed = false
	b.Refresh()
}

func (b *dialogCloseBtn) TypedRune(_ rune) {}

func (b *dialogCloseBtn) TypedKey(ev *fyne.KeyEvent) {
	switch ev.Name {
	case fyne.KeySpace, fyne.KeyReturn, fyne.KeyEnter, fyne.KeyEscape:
		b.Tapped(nil)
	}
}

func (b *dialogCloseBtn) MouseIn(_ *desktop.MouseEvent) {
	b.hovered = true
	b.Refresh()
}

func (b *dialogCloseBtn) MouseMoved(_ *desktop.MouseEvent) {}

func (b *dialogCloseBtn) MouseOut() {
	b.hovered = false
	b.pressed = false
	b.Refresh()
}

func (b *dialogCloseBtn) MouseDown(_ *desktop.MouseEvent) {
	b.pressed = true
	b.Refresh()
}

func (b *dialogCloseBtn) MouseUp(_ *desktop.MouseEvent) {
	b.pressed = false
	b.Refresh()
}

func (b *dialogCloseBtn) CreateRenderer() fyne.WidgetRenderer {
	bg := canvas.NewRectangle(color.Transparent)
	bg.CornerRadius = 0
	bg.StrokeWidth = 1

	icon := &canvas.Image{FillMode: canvas.ImageFillContain}
	r := &dialogCloseBtnRenderer{
		btn:     b,
		bg:      bg,
		icon:    icon,
		objects: []fyne.CanvasObject{bg, icon},
	}
	r.Refresh()
	return r
}

type dialogCloseBtnRenderer struct {
	btn       *dialogCloseBtn
	bg        *canvas.Rectangle
	icon      *canvas.Image
	lastColor color.NRGBA
	objects   []fyne.CanvasObject
}

func (r *dialogCloseBtnRenderer) MinSize() fyne.Size {
	return fyne.NewSize(dlgCloseSize, dlgCloseSize)
}

func (r *dialogCloseBtnRenderer) Layout(size fyne.Size) {
	r.bg.Move(fyne.NewPos(0, 0))
	r.bg.Resize(size)

	const iconSize float32 = 12
	r.icon.Move(fyne.NewPos((size.Width-iconSize)/2, (size.Height-iconSize)/2))
	r.icon.Resize(fyne.NewSize(iconSize, iconSize))
}

func (r *dialogCloseBtnRenderer) Refresh() {
	th := r.btn.Theme()
	bgDark := resolveColor(th, theme.ColorNameBackground, PaletteOriginal.Background)
	amber := resolveColor(th, ColorNameAmber, PaletteOriginal.Amber)
	fg := resolveColor(th, theme.ColorNameForeground, PaletteOriginal.Foreground)
	muted := resolveColor(th, ColorNameMuted, PaletteOriginal.Muted)

	var glyphColor color.Color
	r.bg.StrokeWidth = 1
	switch {
	case r.btn.pressed:
		r.bg.FillColor = amber
		r.bg.StrokeColor = amber
		glyphColor = bgDark
	case r.btn.hovered:
		r.bg.FillColor = withAlpha(amber, 0x28)
		r.bg.StrokeColor = amber
		glyphColor = amber
	case r.btn.focused:
		r.bg.FillColor = withAlpha(amber, 0x1c)
		r.bg.StrokeColor = amber
		r.bg.StrokeWidth = 2
		glyphColor = fg
	default:
		r.bg.FillColor = color.Transparent
		r.bg.StrokeColor = withAlpha(muted, 0x66)
		glyphColor = muted
	}

	gc := color.NRGBAModel.Convert(glyphColor).(color.NRGBA)
	if r.icon.Resource == nil || gc != r.lastColor {
		r.lastColor = gc
		r.icon.Resource = crossSVG("eva-dialog-close.svg", gc)
	}

	r.bg.Refresh()
	r.icon.Refresh()
}

func (r *dialogCloseBtnRenderer) Objects() []fyne.CanvasObject { return r.objects }
func (r *dialogCloseBtnRenderer) Destroy()                     {}

func crossSVG(name string, c color.NRGBA) fyne.Resource {
	svg := fmt.Sprintf(
		`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 12 12">`+
			`<line x1="2.5" y1="2.5" x2="9.5" y2="9.5" stroke="#%02x%02x%02x" stroke-opacity="%.3f" stroke-width="1.5"/>`+
			`<line x1="9.5" y1="2.5" x2="2.5" y2="9.5" stroke="#%02x%02x%02x" stroke-opacity="%.3f" stroke-width="1.5"/>`+
			`</svg>`,
		c.R, c.G, c.B, float64(c.A)/255.0,
		c.R, c.G, c.B, float64(c.A)/255.0,
	)
	return fyne.NewStaticResource(name, []byte(svg))
}
