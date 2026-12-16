package evaui

import (
	"fmt"
	"image"
	"image/color"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
)

// CornerMask selects which corners of a Badge are cut at a 45-degree angle.
type CornerMask uint8

const (
	CornerNone CornerMask = 0
	CornerTopLeft CornerMask = 1 << iota
	CornerTopRight
	CornerBottomRight
	CornerBottomLeft
	CornerAll = CornerTopLeft | CornerTopRight | CornerBottomRight | CornerBottomLeft
)

// BadgeVariant selects the visual status styling of a Badge.
type BadgeVariant int

const (
	BadgeAmber     BadgeVariant = iota // Amber border/text on tinted dark fill
	BadgeBlue                          // Blue data / pattern status
	BadgeMint                          // Mint nominal / online status
	BadgeEmergency                     // Alert-red border/text on dark alert fill
	BadgeRedPlate                      // Solid alert-red fill with high-contrast text
	BadgeMonolith                      // Neutral dark plate with crisp light border/text
)

// Badge is a compact, sharp EVA-UI label with optional flush left image and
// configurable 45-degree chamfered corners.
type Badge struct {
	widget.BaseWidget

	Text              string
	Variant           BadgeVariant
	CutCorners        CornerMask
	Chamfer           float32       // Diagonal cut size in dp (defaults to 8)
	Icon              fyne.Resource // Optional left icon/image resource
	Image             image.Image   // Optional decoded left image (takes precedence over Icon)
	OnTapped          func()
	OnSecondaryTapped func(*fyne.PointEvent)

	hovered bool
	pressed bool
}

var (
	_ fyne.Tappable          = (*Badge)(nil)
	_ fyne.SecondaryTappable = (*Badge)(nil)
	_ desktop.Hoverable      = (*Badge)(nil)
	_ desktop.Mouseable      = (*Badge)(nil)
)

// NewBadge constructs an EVA-UI badge with default CornerTopRight chamfering.
func NewBadge(text string, variant BadgeVariant) *Badge {
	b := &Badge{
		Text:       text,
		Variant:    variant,
		CutCorners: CornerTopRight,
		Chamfer:    8,
	}
	b.ExtendBaseWidget(b)
	return b
}

// SetText updates the badge text and refreshes it.
func (b *Badge) SetText(text string) {
	if b.Text == text {
		return
	}
	b.Text = text
	b.Refresh()
}

// SetCutCorners updates which corners are chamfered and refreshes the badge.
func (b *Badge) SetCutCorners(mask CornerMask) {
	if b.CutCorners == mask {
		return
	}
	b.CutCorners = mask
	b.Refresh()
}

func (b *Badge) Tapped(_ *fyne.PointEvent) {
	if b.OnTapped != nil {
		b.OnTapped()
	}
}

func (b *Badge) TappedSecondary(ev *fyne.PointEvent) {
	if b.OnSecondaryTapped != nil {
		b.OnSecondaryTapped(ev)
	}
}

func (b *Badge) MouseIn(_ *desktop.MouseEvent) {
	if b.OnTapped == nil {
		return
	}
	b.hovered = true
	b.Refresh()
}

func (b *Badge) MouseMoved(_ *desktop.MouseEvent) {}

func (b *Badge) MouseOut() {
	if !b.hovered && !b.pressed {
		return
	}
	b.hovered = false
	b.pressed = false
	b.Refresh()
}

func (b *Badge) MouseDown(_ *desktop.MouseEvent) {
	if b.OnTapped == nil {
		return
	}
	b.pressed = true
	b.Refresh()
}

func (b *Badge) MouseUp(_ *desktop.MouseEvent) {
	if !b.pressed {
		return
	}
	b.pressed = false
	b.Refresh()
}

func (b *Badge) hasImage() bool {
	return b.Image != nil || b.Icon != nil
}

func (b *Badge) chamferSize() float32 {
	if b.Chamfer <= 0 {
		return 8
	}
	return b.Chamfer
}

func (b *Badge) CreateRenderer() fyne.WidgetRenderer {
	frame := &canvas.Image{FillMode: canvas.ImageFillStretch}
	iconImg := &canvas.Image{FillMode: canvas.ImageFillContain}

	txt := canvas.NewText(b.Text, color.White)
	txt.TextStyle = fyne.TextStyle{Bold: true}

	r := &badgeRenderer{
		badge:   b,
		frame:   frame,
		iconImg: iconImg,
		txt:     txt,
		objects: []fyne.CanvasObject{frame, iconImg, txt},
	}
	r.Refresh()
	return r
}

type badgeFrameKey struct {
	w, h    int
	corners CornerMask
	chamfer int
	fill    color.NRGBA
	border  color.NRGBA
}

type badgeRenderer struct {
	badge   *Badge
	frame   *canvas.Image
	iconImg *canvas.Image
	txt     *canvas.Text

	fillColor   color.NRGBA
	borderColor color.NRGBA
	lastKey     badgeFrameKey
	objects     []fyne.CanvasObject
}

const (
	badgePadY         float32 = 2
	badgeTextPadLeft  float32 = 7
	badgeTextPadRight float32 = 8
)

func (r *badgeRenderer) textSize() float32 {
	return max(r.badge.Theme().Size(theme.SizeNameText)-1, 11)
}

func (r *badgeRenderer) leftChamfer() float32 {
	if r.badge.CutCorners&(CornerTopLeft|CornerBottomLeft) != 0 {
		return r.badge.chamferSize()
	}
	return 0
}

func (r *badgeRenderer) rightChamfer() float32 {
	if r.badge.CutCorners&(CornerTopRight|CornerBottomRight) != 0 {
		return r.badge.chamferSize()
	}
	return 0
}

func (r *badgeRenderer) MinSize() fyne.Size {
	ts := r.textSize()
	r.txt.TextSize = ts

	tm := fyne.MeasureText(r.badge.Text, ts, r.txt.TextStyle)
	lineH := tm.Height
	if lineH <= 0 {
		lineH = fyne.MeasureText("Mg", ts, r.txt.TextStyle).Height
	}

	h := max(lineH+badgePadY*2+2, 20)
	innerH := max(h-2, 0)

	leftCut := r.leftChamfer()
	rightCut := r.rightChamfer()

	var w float32 = 2 // 1px left + 1px right border
	if r.badge.hasImage() {
		// Image sits flush inside the left border (after any left chamfer) with
		// zero padding/border between image and text padding.
		w += leftCut + innerH
		if r.badge.Text != "" {
			w += badgeTextPadLeft + tm.Width + badgeTextPadRight + rightCut*0.75
		} else {
			w += rightCut
		}
	} else {
		w += leftCut*0.75 + badgeTextPadLeft + tm.Width + badgeTextPadRight + rightCut*0.75
	}

	return fyne.NewSize(max(w, h), h)
}

func (r *badgeRenderer) Layout(size fyne.Size) {
	if size.Width <= 0 || size.Height <= 0 {
		return
	}

	r.frame.Move(fyne.NewPos(0, 0))
	r.frame.Resize(size)
	r.syncFrameSVG(size)

	innerH := max(size.Height-2, 0)
	leftCut := r.leftChamfer()
	rightCut := r.rightChamfer()

	textStartX := float32(1) + leftCut*0.75 + badgeTextPadLeft
	if r.badge.hasImage() {
		imgX := float32(1) + leftCut
		r.iconImg.Show()
		r.iconImg.Move(fyne.NewPos(imgX, 1))
		r.iconImg.Resize(fyne.NewSize(innerH, innerH))
		textStartX = imgX + innerH + badgeTextPadLeft
	} else {
		r.iconImg.Hide()
	}

	if r.badge.Text != "" {
		r.txt.Show()
		tm := r.txt.MinSize()
		rightInset := float32(1) + badgeTextPadRight + rightCut*0.75
		availW := max(size.Width-textStartX-rightInset, 0)
		r.txt.Move(fyne.NewPos(textStartX, (size.Height-tm.Height)/2))
		r.txt.Resize(fyne.NewSize(availW, tm.Height))
	} else {
		r.txt.Hide()
	}
}

func (r *badgeRenderer) Refresh() {
	th := r.badge.Theme()
	r.txt.Text = r.badge.Text
	r.txt.TextSize = r.textSize()

	fill, border, fg := r.resolveColors(th)
	r.fillColor = color.NRGBAModel.Convert(fill).(color.NRGBA)
	r.borderColor = color.NRGBAModel.Convert(border).(color.NRGBA)
	r.txt.Color = fg

	if r.badge.Image != nil {
		r.iconImg.Image = r.badge.Image
		r.iconImg.Resource = nil
		r.iconImg.Show()
		r.iconImg.Refresh()
	} else if r.badge.Icon != nil {
		r.iconImg.Resource = r.badge.Icon
		r.iconImg.Image = nil
		r.iconImg.Show()
		r.iconImg.Refresh()
	} else {
		r.iconImg.Image = nil
		r.iconImg.Resource = nil
		r.iconImg.Hide()
	}

	sz := r.badge.Size()
	if sz.Width <= 0 || sz.Height <= 0 {
		sz = r.MinSize()
	}
	r.syncFrameSVG(sz)
	r.txt.Refresh()
	r.Layout(r.badge.Size())
}

func (r *badgeRenderer) syncFrameSVG(size fyne.Size) {
	w := int(size.Width + 0.5)
	h := int(size.Height + 0.5)
	if w <= 0 || h <= 0 {
		return
	}

	chamfer := int(r.badge.chamferSize() + 0.5)
	key := badgeFrameKey{
		w:       w,
		h:       h,
		corners: r.badge.CutCorners,
		chamfer: chamfer,
		fill:    r.fillColor,
		border:  r.borderColor,
	}
	if key == r.lastKey && r.frame.Resource != nil {
		return
	}
	r.lastKey = key
	r.frame.Resource = chamferedBoxSVG(float32(w), float32(h), r.badge.CutCorners, float32(chamfer), r.fillColor, r.borderColor)
	r.frame.Refresh()
}

func (r *badgeRenderer) resolveColors(th fyne.Theme) (fill, border, fg color.Color) {
	bgDark := resolveColor(th, theme.ColorNameBackground, PaletteOriginal.Background)
	panelBg := resolveColor(th, ColorNamePanel, PaletteOriginal.Panel)
	amber := resolveColor(th, ColorNameAmber, PaletteOriginal.Amber)
	blue := resolveColor(th, ColorNameBlue, PaletteOriginal.Blue)
	mint := resolveColor(th, ColorNameMint, PaletteOriginal.Mint)
	alert := resolveColor(th, ColorNameAlert, PaletteOriginal.Alert)
	alertLift := resolveColor(th, ColorNameAlertLift, PaletteOriginal.AlertLift)
	fgDefault := resolveColor(th, theme.ColorNameForeground, PaletteOriginal.Foreground)
	borderDefault := resolveColor(th, ColorNameBorder, PaletteOriginal.Border)

	switch r.badge.Variant {
	case BadgeBlue:
		fill, border, fg = withAlpha(blue, 0x22), blue, blue
	case BadgeMint:
		fill, border, fg = withAlpha(mint, 0x20), mint, mint
	case BadgeEmergency:
		fill, border, fg = alertLift, alert, alert
	case BadgeRedPlate:
		fill, border, fg = alert, alert, bgDark
	case BadgeMonolith:
		fill, border, fg = panelBg, withAlpha(fgDefault, 0x66), fgDefault
	default: // BadgeAmber
		fill, border, fg = withAlpha(amber, 0x1e), amber, amber
		_ = borderDefault
	}

	if r.badge.OnTapped != nil {
		switch {
		case r.badge.pressed:
			if r.badge.Variant == BadgeRedPlate {
				return fgDefault, fgDefault, bgDark
			}
			return border, border, bgDark
		case r.badge.hovered:
			return blendColor(fill, border, 0.22), border, fg
		}
	}
	return fill, border, fg
}

func (r *badgeRenderer) Objects() []fyne.CanvasObject { return r.objects }
func (r *badgeRenderer) Destroy()                     {}

// chamferedBoxSVG renders a crisp 1px-stroked polygon with optional 45-degree corner cuts.
func chamferedBoxSVG(w, h float32, corners CornerMask, chamfer float32, fill, border color.NRGBA) fyne.Resource {
	const inset float32 = 0.5
	x0, y0 := inset, inset
	x1, y1 := max(w-inset, inset+1), max(h-inset, inset+1)

	maxC := min((y1-y0)*0.65, (x1-x0)*0.45)
	c := clampFloat32(chamfer, 0, max(maxC, 0))

	type pt struct{ x, y float32 }
	pts := make([]pt, 0, 8)

	if corners&CornerTopLeft != 0 && c > 0 {
		pts = append(pts, pt{x0, y0 + c}, pt{x0 + c, y0})
	} else {
		pts = append(pts, pt{x0, y0})
	}

	if corners&CornerTopRight != 0 && c > 0 {
		pts = append(pts, pt{x1 - c, y0}, pt{x1, y0 + c})
	} else {
		pts = append(pts, pt{x1, y0})
	}

	if corners&CornerBottomRight != 0 && c > 0 {
		pts = append(pts, pt{x1, y1 - c}, pt{x1 - c, y1})
	} else {
		pts = append(pts, pt{x1, y1})
	}

	if corners&CornerBottomLeft != 0 && c > 0 {
		pts = append(pts, pt{x0 + c, y1}, pt{x0, y1 - c})
	} else {
		pts = append(pts, pt{x0, y1})
	}

	var b strings.Builder
	for i, p := range pts {
		if i > 0 {
			b.WriteByte(' ')
		}
		fmt.Fprintf(&b, "%.2f,%.2f", p.x, p.y)
	}

	// Encode visual state in the resource name so Fyne's SVG cache never collides across badges.
	name := fmt.Sprintf(
		"eva-badge-%dx%d-c%d-s%d-%02x%02x%02x%02x-%02x%02x%02x%02x.svg",
		int(w), int(h), corners, int(c),
		fill.R, fill.G, fill.B, fill.A,
		border.R, border.G, border.B, border.A,
	)

	svg := fmt.Sprintf(
		`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 %.1f %.1f">`+
			`<polygon points="%s" fill="#%02x%02x%02x" fill-opacity="%.3f" stroke="#%02x%02x%02x" stroke-opacity="%.3f" stroke-width="1" stroke-linejoin="miter"/>`+
			`</svg>`,
		w, h,
		b.String(),
		fill.R, fill.G, fill.B, float64(fill.A)/255.0,
		border.R, border.G, border.B, float64(border.A)/255.0,
	)
	return fyne.NewStaticResource(name, []byte(svg))
}
