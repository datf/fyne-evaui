package evaui

import (
	"image/color"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
)

type groupAttachable interface {
	setBorderless(bool)
}

// InputGroup attaches optional Leading and Trailing controls flush to a flexible
// Center widget (such as TextArea or widget.Entry) inside one shared sharp border
// styled by Role. Leading and Trailing maintain their widths while stretching
// vertically to match Center's height as it grows.
type InputGroup struct {
	widget.BaseWidget

	Leading       fyne.CanvasObject
	Center        fyne.CanvasObject
	Trailing      fyne.CanvasObject
	Role          Role    // Semantic role for the shared outer border (defaults to RolePrimary)
	LeadingWidth  float32 // Optional fixed width for Leading (0 uses Leading.MinSize().Width)
	TrailingWidth float32 // Optional fixed width for Trailing (0 uses Trailing.MinSize().Width)
	MinHeight     float32 // Minimum overall height (defaults to 40)
	BorderWidth   float32 // Resting outer border thickness in dp (defaults to 1)

	centerFocused bool
	centerInner   fyne.CanvasObject
	centerWrap    fyne.CanvasObject
}

var _ fyne.Tappable = (*InputGroup)(nil)

// NewInputGroup constructs an attached [Leading | Center | Trailing] control bar.
// Leading or Trailing may be nil. Any attachable Leading/Trailing control (such as
// Button or Select) is automatically set borderless so it sits flush inside the frame.
func NewInputGroup(leading, center, trailing fyne.CanvasObject) *InputGroup {
	g := &InputGroup{
		Leading:     leading,
		Center:      center,
		Trailing:    trailing,
		MinHeight:   40,
		BorderWidth: 1,
	}

	if a, ok := leading.(groupAttachable); ok {
		a.setBorderless(true)
	}
	if a, ok := trailing.(groupAttachable); ok {
		a.setBorderless(true)
	}

	if center != nil {
		// Override Entry's input background to match the group surface while preserving
		// SizeNameInputBorder and ColorNamePrimary so Fyne's blinking cursor stays visible.
		// Clipping the outer border thickness hides Entry's native border cleanly in all states.
		themed := container.NewThemeOverride(center, &groupCenterTheme{})
		g.centerInner = container.New(&groupCenterClipLayout{}, themed)
		g.centerWrap = container.NewClip(g.centerInner)
		if ta, ok := center.(*TextArea); ok {
			prevFocus := ta.OnFocusChanged
			ta.OnFocusChanged = func(focused bool) {
				g.centerFocused = focused
				g.Refresh()
				if prevFocus != nil {
					prevFocus(focused)
				}
			}
			prevHeight := ta.OnHeightChanged
			ta.OnHeightChanged = func() {
				g.Refresh()
				refreshEnclosingLayout(g)
				if prevHeight != nil {
					prevHeight()
				}
			}
		}
	}

	g.ExtendBaseWidget(g)
	return g
}

// SetRole updates the semantic role used for the shared outer border.
func (g *InputGroup) SetRole(role Role) {
	if g.Role == role {
		return
	}
	g.Role = role
	g.Refresh()
}

// Tapped forwards clicks on vertical margins around Center to focus Center.
func (g *InputGroup) Tapped(_ *fyne.PointEvent) {
	if f, ok := g.Center.(fyne.Focusable); ok {
		if cnv := fyne.CurrentApp().Driver().CanvasForObject(g); cnv != nil {
			cnv.Focus(f)
		}
	}
}

func (g *InputGroup) borderSize() float32 {
	if g.BorderWidth <= 0 {
		return 1
	}
	return g.BorderWidth
}

func (g *InputGroup) minHeight() float32 {
	if g.MinHeight <= 0 {
		return 40
	}
	return g.MinHeight
}

func (g *InputGroup) resolvedLeadingWidth() float32 {
	if g.Leading == nil {
		return 0
	}
	if g.LeadingWidth > 0 {
		return snapPx(g.LeadingWidth)
	}
	return ceilPx(g.Leading.MinSize().Width)
}

func (g *InputGroup) resolvedTrailingWidth() float32 {
	if g.Trailing == nil {
		return 0
	}
	if g.TrailingWidth > 0 {
		return snapPx(g.TrailingWidth)
	}
	return ceilPx(g.Trailing.MinSize().Width)
}

func (g *InputGroup) CreateRenderer() fyne.WidgetRenderer {
	r := &inputGroupRenderer{
		group:        g,
		bg:           canvas.NewRectangle(color.Transparent),
		divLeft:      canvas.NewRectangle(color.Transparent),
		divRight:     canvas.NewRectangle(color.Transparent),
		borderTop:    canvas.NewRectangle(color.Transparent),
		borderBottom: canvas.NewRectangle(color.Transparent),
		borderLeft:   canvas.NewRectangle(color.Transparent),
		borderRight:  canvas.NewRectangle(color.Transparent),
	}
	r.rebuildObjects()
	r.Refresh()
	return r
}

type inputGroupRenderer struct {
	group        *InputGroup
	bg           *canvas.Rectangle
	divLeft      *canvas.Rectangle
	divRight     *canvas.Rectangle
	borderTop    *canvas.Rectangle
	borderBottom *canvas.Rectangle
	borderLeft   *canvas.Rectangle
	borderRight  *canvas.Rectangle
	objects      []fyne.CanvasObject
}

const inputGroupDivW float32 = 1

func (r *inputGroupRenderer) rebuildObjects() {
	r.objects = r.objects[:0]
	r.objects = append(r.objects, r.bg)
	if r.group.Leading != nil {
		r.objects = append(r.objects, r.group.Leading, r.divLeft)
	}
	if r.group.centerWrap != nil {
		r.objects = append(r.objects, r.group.centerWrap)
	}
	if r.group.Trailing != nil {
		r.objects = append(r.objects, r.divRight, r.group.Trailing)
	}
	r.objects = append(r.objects, r.borderTop, r.borderBottom, r.borderLeft, r.borderRight)
}

func (r *inputGroupRenderer) MinSize() fyne.Size {
	bw := r.group.borderSize()
	var w float32 = bw * 2
	var h float32 = r.group.minHeight() - bw*2

	if r.group.Leading != nil {
		w += r.group.resolvedLeadingWidth() + inputGroupDivW
		h = max(h, r.group.Leading.MinSize().Height)
	}
	if r.group.centerInner != nil {
		cm := r.group.centerInner.MinSize()
		w += max(cm.Width, 80)
		h = max(h, cm.Height)
	}
	if r.group.Trailing != nil {
		w += inputGroupDivW + r.group.resolvedTrailingWidth()
		h = max(h, r.group.Trailing.MinSize().Height)
	}

	return fyne.NewSize(ceilPx(w), ceilPx(h+bw*2))
}

func (r *inputGroupRenderer) Layout(size fyne.Size) {
	w := snapPx(size.Width)
	h := snapPx(size.Height)
	if w <= 0 || h <= 0 {
		return
	}

	bw := r.group.borderSize()
	frameW := bw
	if r.group.centerFocused {
		frameW = max(bw, 2)
	}
	innerY := bw
	innerH := max(h-bw*2, 0)

	r.bg.Move(fyne.NewPos(0, 0))
	r.bg.Resize(fyne.NewSize(w, h))

	// Crisp 0-stroke GPU quads for the shared outer frame.
	// On focus, frameW expands inward without shifting child geometry.
	r.borderTop.Move(fyne.NewPos(0, 0))
	r.borderTop.Resize(fyne.NewSize(w, frameW))

	r.borderBottom.Move(fyne.NewPos(0, max(h-frameW, 0)))
	r.borderBottom.Resize(fyne.NewSize(w, frameW))

	r.borderLeft.Move(fyne.NewPos(0, frameW))
	r.borderLeft.Resize(fyne.NewSize(frameW, max(h-frameW*2, 0)))

	r.borderRight.Move(fyne.NewPos(max(w-frameW, 0), frameW))
	r.borderRight.Resize(fyne.NewSize(frameW, max(h-frameW*2, 0)))

	leftX := bw
	rightX := max(w-bw, bw)

	if r.group.Leading != nil {
		lw := min(r.group.resolvedLeadingWidth(), max(rightX-leftX, 0))
		r.group.Leading.Move(fyne.NewPos(leftX, innerY))
		r.group.Leading.Resize(fyne.NewSize(lw, innerH))
		leftX += lw

		r.divLeft.Show()
		r.divLeft.Move(fyne.NewPos(leftX, innerY))
		r.divLeft.Resize(fyne.NewSize(inputGroupDivW, innerH))
		leftX += inputGroupDivW
	} else {
		r.divLeft.Hide()
	}

	if r.group.Trailing != nil {
		tw := min(r.group.resolvedTrailingWidth(), max(rightX-leftX, 0))
		tx := max(rightX-tw, leftX)
		r.group.Trailing.Move(fyne.NewPos(tx, innerY))
		r.group.Trailing.Resize(fyne.NewSize(tw, innerH))

		dx := max(tx-inputGroupDivW, leftX)
		r.divRight.Show()
		r.divRight.Move(fyne.NewPos(dx, innerY))
		r.divRight.Resize(fyne.NewSize(inputGroupDivW, innerH))
		rightX = dx
	} else {
		r.divRight.Hide()
	}

	if r.group.centerWrap != nil && r.group.centerInner != nil {
		cw := max(rightX-leftX, 0)
		cmH := ceilPx(r.group.centerInner.MinSize().Height)
		if cmH > 0 && cmH < innerH {
			// Vertically center single-line inputs when controls are taller than one row.
			cy := innerY + snapPx((innerH-cmH)/2)
			r.group.centerWrap.Move(fyne.NewPos(leftX, cy))
			r.group.centerWrap.Resize(fyne.NewSize(cw, cmH))
		} else {
			r.group.centerWrap.Move(fyne.NewPos(leftX, innerY))
			r.group.centerWrap.Resize(fyne.NewSize(cw, innerH))
		}
	}
}

func (r *inputGroupRenderer) Refresh() {
	th := r.group.Theme()
	bgDark := resolveColor(th, theme.ColorNameBackground, PaletteOriginal.Background)
	accent := roleColor(th, r.group.Role)
	info := resolveColor(th, ColorNameInfo, PaletteOriginal.Info)

	outerColor := accent
	divColor := withAlpha(info, 0x44)

	r.bg.FillColor = bgDark
	r.divLeft.FillColor = divColor
	r.divRight.FillColor = divColor
	r.borderTop.FillColor = outerColor
	r.borderBottom.FillColor = outerColor
	r.borderLeft.FillColor = outerColor
	r.borderRight.FillColor = outerColor

	r.bg.Refresh()
	r.divLeft.Refresh()
	r.divRight.Refresh()
	r.borderTop.Refresh()
	r.borderBottom.Refresh()
	r.borderLeft.Refresh()
	r.borderRight.Refresh()

	if r.group.Leading != nil {
		r.group.Leading.Refresh()
	}
	if r.group.centerWrap != nil {
		r.group.centerWrap.Refresh()
	}
	if r.group.Trailing != nil {
		r.group.Trailing.Refresh()
	}
	r.Layout(r.group.Size())
}

func (r *inputGroupRenderer) Objects() []fyne.CanvasObject { return r.objects }
func (r *inputGroupRenderer) Destroy()                     {}

// --- Dynamic Theme Override & Border-Clipping Wrapper for Embedded Entry ---

type groupCenterClipLayout struct{}

func (l *groupCenterClipLayout) borderBleed() float32 {
	var th fyne.Theme
	if a := fyne.CurrentApp(); a != nil {
		th = a.Settings().Theme()
	}
	if th == nil {
		th = theme.DefaultTheme()
	}
	return max(ceilPx(th.Size(theme.SizeNameInputBorder)), 1)
}

func (l *groupCenterClipLayout) MinSize(objs []fyne.CanvasObject) fyne.Size {
	if len(objs) == 0 {
		return fyne.NewSize(0, 0)
	}
	bleed := l.borderBleed()
	m := objs[0].MinSize()
	return fyne.NewSize(max(m.Width-bleed*2, 0), max(m.Height-bleed*2, 0))
}

func (l *groupCenterClipLayout) Layout(objs []fyne.CanvasObject, size fyne.Size) {
	if len(objs) == 0 {
		return
	}
	bleed := l.borderBleed()
	objs[0].Move(fyne.NewPos(-bleed, -bleed))
	objs[0].Resize(fyne.NewSize(size.Width+bleed*2, size.Height+bleed*2))
}

type groupCenterTheme struct{}

func (t *groupCenterTheme) base() fyne.Theme {
	if a := fyne.CurrentApp(); a != nil {
		if th := a.Settings().Theme(); th != nil {
			return th
		}
	}
	return theme.DefaultTheme()
}

func (t *groupCenterTheme) Color(name fyne.ThemeColorName, variant fyne.ThemeVariant) color.Color {
	switch name {
	case theme.ColorNameInputBorder:
		return color.Transparent
	case theme.ColorNameInputBackground:
		return t.base().Color(theme.ColorNameBackground, variant)
	default:
		return t.base().Color(name, variant)
	}
}

func (t *groupCenterTheme) Font(style fyne.TextStyle) fyne.Resource {
	return t.base().Font(style)
}

func (t *groupCenterTheme) Icon(name fyne.ThemeIconName) fyne.Resource {
	return t.base().Icon(name)
}

func (t *groupCenterTheme) Size(name fyne.ThemeSizeName) float32 {
	// Keep SizeNameInputBorder intact because Fyne uses it as the Entry cursor width.
	return t.base().Size(name)
}

// --- Auto-Growing Multi-Line Chat TextArea ---

// TextArea is an auto-growing multi-line widget.Entry that starts at MinRows
// (default 1), expands vertically up to MaxRows (default 6), then scrolls internally.
// When SubmitOnEnter is true, Enter invokes OnSubmit while Shift+Enter inserts a newline.
type TextArea struct {
	widget.Entry

	MinRows         int
	MaxRows         int
	SubmitOnEnter   bool
	AllowTab        bool // When false (default), Tab advances focus instead of inserting '\t'
	OnSubmit        func(string)
	OnFocusChanged  func(bool)
	OnHeightChanged func()

	currentRows int
	shiftHeld   bool
	lastWidth   float32
}

var _ desktop.Keyable = (*TextArea)(nil)

// NewTextArea constructs a single-line-starting auto-growing chat composer entry.
func NewTextArea(placeholder string) *TextArea {
	ta := &TextArea{
		MinRows:       1,
		MaxRows:       6,
		SubmitOnEnter: true,
		currentRows:   1,
	}
	ta.MultiLine = true
	ta.Wrapping = fyne.TextWrapWord
	ta.PlaceHolder = placeholder
	ta.SetMinRowsVisible(1)
	ta.ExtendBaseWidget(ta)
	return ta
}

// AcceptsTab reports whether Tab inserts a literal tab character instead of
// advancing keyboard focus to the next widget.
func (t *TextArea) AcceptsTab() bool {
	return t.AllowTab
}

func (t *TextArea) SetText(text string) {
	t.Entry.SetText(text)
	t.syncRows()
}

func (t *TextArea) Resize(size fyne.Size) {
	widthChanged := size.Width > 0 && size.Width != t.lastWidth
	t.lastWidth = size.Width
	t.Entry.Resize(size)
	if widthChanged {
		t.syncRows()
	}
}

func (t *TextArea) FocusGained() {
	t.Entry.FocusGained()
	scrollFocusedIntoView(t)
	if t.OnFocusChanged != nil {
		t.OnFocusChanged(true)
	}
}

func (t *TextArea) FocusLost() {
	t.shiftHeld = false
	t.Entry.FocusLost()
	if t.OnFocusChanged != nil {
		t.OnFocusChanged(false)
	}
}

func (t *TextArea) KeyDown(ev *fyne.KeyEvent) {
	if ev.Name == desktop.KeyShiftLeft || ev.Name == desktop.KeyShiftRight {
		t.shiftHeld = true
	}
}

func (t *TextArea) KeyUp(ev *fyne.KeyEvent) {
	if ev.Name == desktop.KeyShiftLeft || ev.Name == desktop.KeyShiftRight {
		t.shiftHeld = false
	}
}

func (t *TextArea) TypedRune(r rune) {
	t.Entry.TypedRune(r)
	t.syncRows()
}

func (t *TextArea) TypedKey(ev *fyne.KeyEvent) {
	if t.SubmitOnEnter && (ev.Name == fyne.KeyReturn || ev.Name == fyne.KeyEnter) && !t.shiftHeld {
		if t.OnSubmit != nil {
			t.OnSubmit(t.Text)
		}
		return
	}
	if ev.Name == fyne.KeyEscape {
		dismissTopOverlay(t)
		return
	}
	t.Entry.TypedKey(ev)
	t.syncRows()
}

func (t *TextArea) TypedShortcut(s fyne.Shortcut) {
	t.Entry.TypedShortcut(s)
	t.syncRows()
}

func (t *TextArea) syncRows() {
	minR := max(t.MinRows, 1)
	maxR := max(t.MaxRows, minR)

	th := t.Theme()
	pad := th.Size(theme.SizeNameInnerPadding)*2 + th.Size(theme.SizeNamePadding)*2
	availW := max(t.Size().Width-pad, 60)

	rows := countWrappedRows(t.Text, availW, th.Size(theme.SizeNameText), t.TextStyle)
	rows = max(minR, min(maxR, rows))

	if rows == t.currentRows {
		return
	}
	t.currentRows = rows
	t.SetMinRowsVisible(rows)
	if t.OnHeightChanged != nil {
		t.OnHeightChanged()
	} else {
		refreshEnclosingLayout(t)
	}
}

func countWrappedRows(text string, maxW, textSize float32, style fyne.TextStyle) int {
	if text == "" {
		return 1
	}
	paragraphs := strings.Split(text, "\n")
	if maxW <= 20 {
		return max(len(paragraphs), 1)
	}

	total := 0
	for _, para := range paragraphs {
		if para == "" {
			total++
			continue
		}
		words := strings.Fields(para)
		if len(words) == 0 {
			total++
			continue
		}
		cur := ""
		for _, w := range words {
			candidate := w
			if cur != "" {
				candidate = cur + " " + w
			}
			if fyne.MeasureText(candidate, textSize, style).Width <= maxW {
				cur = candidate
				continue
			}
			if cur != "" {
				total++
				cur = ""
			}
			// Account for unbroken long strings (e.g. URLs) wrapping across multiple lines.
			wordW := fyne.MeasureText(w, textSize, style).Width
			if wordW > maxW {
				extra := int(wordW / maxW)
				total += extra
			}
			cur = w
		}
		total++
	}
	return max(total, 1)
}

// refreshEnclosingLayout re-runs layout on the active canvas/overlay when a child's
// MinSize height changes (e.g. when TextArea grows from 1 row to 2 rows).
func refreshEnclosingLayout(obj fyne.CanvasObject) {
	a := fyne.CurrentApp()
	if a == nil {
		return
	}
	cnv := a.Driver().CanvasForObject(obj)
	if cnv == nil {
		return
	}
	if top := cnv.Overlays().Top(); top != nil {
		top.Refresh()
		return
	}
	if root := cnv.Content(); root != nil {
		root.Refresh()
	}
}
