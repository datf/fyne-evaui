package evaui

import (
	"fmt"
	"image/color"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
)

// AlertVariant selects the severity, color scheme, and left-rail width of an Alert.
type AlertVariant int

const (
	AlertWarning     AlertVariant = iota // Amber (Primary) thick border + 8px left rail
	AlertNominal                         // Mint (Secondary) thick border + 8px left rail
	AlertAlternative                     // Blue (Alternative) thick border + 8px left rail
	AlertDanger                          // Alert-red thick border + extra-wide 16px hazard rail
	AlertInfo                            // Grey (Information) thick border + 8px left rail
)

// Alert is an EVA-UI status/emergency banner with a thick outer border, a heavy
// left rail (extra-wide on AlertDanger), a big bold title with no header chrome,
// and a normal-font, normal-color wrapped message.
type Alert struct {
	widget.BaseWidget

	Title     string       // Big bold title rendered directly on the alert surface
	Message   string       // Body message always rendered in normal text color & normal font
	Tag       string       // Optional small uppercase eyebrow above Title
	Variant   AlertVariant // Visual severity variant
	SolidRail bool         // When true, AlertDanger uses a solid 16px rail instead of hazard stripes
	OnDismiss func()       // Optional close callback; when non-nil, renders a top-right X button
}

// NewAlert constructs an EVA-UI alert banner.
func NewAlert(variant AlertVariant, title, message string) *Alert {
	a := &Alert{
		Variant: variant,
		Title:   title,
		Message: message,
	}
	a.ExtendBaseWidget(a)
	return a
}

// SetContent updates the alert title and message and refreshes it.
func (a *Alert) SetContent(title, message string) {
	a.Title = title
	a.Message = message
	a.Refresh()
}

// SetVariant changes the alert severity variant and refreshes it.
func (a *Alert) SetVariant(variant AlertVariant) {
	if a.Variant == variant {
		return
	}
	a.Variant = variant
	a.Refresh()
}

func (a *Alert) railWidth() float32 {
	if a.Variant == AlertDanger {
		return alertDangerRailW
	}
	return alertStandardRailW
}

func (a *Alert) CreateRenderer() fyne.WidgetRenderer {
	bg := canvas.NewRectangle(color.Transparent)
	bg.CornerRadius = 0

	railRect := canvas.NewRectangle(color.Transparent)
	railRect.CornerRadius = 0

	hazardImg := &canvas.Image{FillMode: canvas.ImageFillStretch}

	outerBorder := canvas.NewRectangle(color.Transparent)
	outerBorder.CornerRadius = 0
	outerBorder.StrokeWidth = alertOuterBorderW

	tagTxt := canvas.NewText(a.Tag, color.White)
	tagTxt.TextStyle = fyne.TextStyle{Bold: true}

	closeBtn := newDialogCloseBtn(func() {
		if a.OnDismiss != nil {
			a.OnDismiss()
		}
	})

	r := &alertRenderer{
		alert:       a,
		bg:          bg,
		railRect:    railRect,
		hazardImg:   hazardImg,
		outerBorder: outerBorder,
		tagTxt:      tagTxt,
		closeBtn:    closeBtn,
	}
	r.Refresh()
	return r
}

type hazardRailKey struct {
	w, h   int
	accent color.NRGBA
	bg     color.NRGBA
}

type alertRenderer struct {
	alert       *Alert
	bg          *canvas.Rectangle
	railRect    *canvas.Rectangle
	hazardImg   *canvas.Image
	outerBorder *canvas.Rectangle
	tagTxt      *canvas.Text
	titleTexts  []*canvas.Text
	msgTexts    []*canvas.Text
	closeBtn    *dialogCloseBtn

	accentColor  color.NRGBA
	bgDarkColor  color.NRGBA
	fgColor      color.Color
	lastHazard   hazardRailKey
	objects      []fyne.CanvasObject
}

const (
	alertOuterBorderW  float32 = 2
	alertStandardRailW float32 = 8
	alertDangerRailW   float32 = 16
	alertPadLeft       float32 = 16
	alertPadRight      float32 = 16
	alertPadY          float32 = 14
	alertTagGap        float32 = 3
	alertTitleGap      float32 = 6
	alertLineGap       float32 = 3
	alertFallbackW     float32 = 460
)

func (r *alertRenderer) titleSize() float32 {
	return r.alert.Theme().Size(theme.SizeNameSubHeadingText) + 5
}

func (r *alertRenderer) msgSize() float32 {
	return r.alert.Theme().Size(theme.SizeNameText)
}

func (r *alertRenderer) tagSize() float32 {
	return max(r.alert.Theme().Size(theme.SizeNameCaptionText)-2, 10)
}

func (r *alertRenderer) textWidthFor(totalW float32) float32 {
	rightReserve := alertPadRight + alertOuterBorderW
	return max(totalW-r.alert.railWidth()-alertPadLeft-rightReserve, 80)
}

func (r *alertRenderer) titleWidthFor(totalW float32) float32 {
	w := r.textWidthFor(totalW)
	if r.alert.OnDismiss != nil {
		w = max(w-dlgCloseSize-10, 60)
	}
	return w
}

func (r *alertRenderer) MinSize() fyne.Size {
	refW := r.alert.Size().Width
	if refW <= 0 {
		refW = alertFallbackW
	}

	titleStyle := fyne.TextStyle{Bold: true}
	msgStyle := fyne.TextStyle{}
	tSize := r.titleSize()
	mSize := r.msgSize()

	titleLines := wrapTextLines(r.alert.Title, r.titleWidthFor(refW), tSize, titleStyle)
	msgLines := wrapTextLines(r.alert.Message, r.textWidthFor(refW), mSize, msgStyle)

	h := alertOuterBorderW*2 + alertPadY*2

	topBlockH := float32(0)
	if r.alert.Tag != "" {
		tagH := fyne.MeasureText(r.alert.Tag, r.tagSize(), titleStyle).Height
		topBlockH += tagH + alertTagGap
	}
	if len(titleLines) > 0 {
		lineH := fyne.MeasureText("Mg", tSize, titleStyle).Height
		topBlockH += float32(len(titleLines))*lineH + float32(len(titleLines)-1)*alertLineGap
	}
	if r.alert.OnDismiss != nil {
		topBlockH = max(topBlockH, dlgCloseSize)
	}
	h += topBlockH

	if len(msgLines) > 0 {
		if topBlockH > 0 {
			h += alertTitleGap
		}
		lineH := fyne.MeasureText("Mg", mSize, msgStyle).Height
		h += float32(len(msgLines))*lineH + float32(len(msgLines)-1)*alertLineGap
	}

	return fyne.NewSize(220, max(h, 54))
}

func (r *alertRenderer) Layout(size fyne.Size) {
	if size.Width <= 0 || size.Height <= 0 {
		return
	}

	r.bg.Move(fyne.NewPos(0, 0))
	r.bg.Resize(size)

	r.outerBorder.Move(fyne.NewPos(0, 0))
	r.outerBorder.Resize(size)

	railW := r.alert.railWidth()
	if r.alert.Variant == AlertDanger && !r.alert.SolidRail {
		r.railRect.Hide()
		r.hazardImg.Show()
		r.hazardImg.Move(fyne.NewPos(0, 0))
		r.hazardImg.Resize(fyne.NewSize(railW, size.Height))
		r.syncHazardSVG(railW, size.Height)
	} else {
		r.hazardImg.Hide()
		r.railRect.Show()
		r.railRect.Move(fyne.NewPos(0, 0))
		r.railRect.Resize(fyne.NewSize(railW, size.Height))
	}

	textX := railW + alertPadLeft
	textW := r.textWidthFor(size.Width)
	titleW := r.titleWidthFor(size.Width)
	y := alertOuterBorderW + alertPadY

	if r.alert.OnDismiss != nil {
		r.closeBtn.Show()
		r.closeBtn.Move(fyne.NewPos(size.Width-alertOuterBorderW-alertPadRight-dlgCloseSize, y))
		r.closeBtn.Resize(fyne.NewSize(dlgCloseSize, dlgCloseSize))
	} else {
		r.closeBtn.Hide()
	}

	r.syncTextLines(titleW, textW)

	topStart := y
	if r.alert.Tag != "" {
		r.tagTxt.Show()
		tm := r.tagTxt.MinSize()
		r.tagTxt.Move(fyne.NewPos(textX, y))
		r.tagTxt.Resize(fyne.NewSize(titleW, tm.Height))
		y += tm.Height + alertTagGap
	} else {
		r.tagTxt.Hide()
	}

	titleStyle := fyne.TextStyle{Bold: true}
	if len(r.titleTexts) > 0 {
		lineH := fyne.MeasureText("Mg", r.titleSize(), titleStyle).Height
		for i, tt := range r.titleTexts {
			tt.Move(fyne.NewPos(textX, y))
			tt.Resize(fyne.NewSize(titleW, lineH))
			y += lineH
			if i < len(r.titleTexts)-1 {
				y += alertLineGap
			}
		}
	}

	if r.alert.OnDismiss != nil {
		y = max(y, topStart+dlgCloseSize)
	}

	msgStyle := fyne.TextStyle{}
	if len(r.msgTexts) > 0 {
		if y > topStart {
			y += alertTitleGap
		}
		lineH := fyne.MeasureText("Mg", r.msgSize(), msgStyle).Height
		for i, mt := range r.msgTexts {
			mt.Move(fyne.NewPos(textX, y))
			mt.Resize(fyne.NewSize(textW, lineH))
			y += lineH
			if i < len(r.msgTexts)-1 {
				y += alertLineGap
			}
		}
	}
}

func (r *alertRenderer) Refresh() {
	th := r.alert.Theme()

	bgDark := resolveColor(th, theme.ColorNameBackground, PaletteOriginal.Background)
	panelBg := resolveColor(th, ColorNamePanel, PaletteOriginal.Panel)
	fg := resolveColor(th, theme.ColorNameForeground, PaletteOriginal.Foreground)
	amber := resolveColor(th, ColorNameAmber, PaletteOriginal.Amber)
	mint := resolveColor(th, ColorNameMint, PaletteOriginal.Mint)
	blue := resolveColor(th, ColorNameBlue, PaletteOriginal.Blue)
	alert := resolveColor(th, ColorNameAlert, PaletteOriginal.Alert)
	info := resolveColor(th, ColorNameInfo, PaletteOriginal.Info)

	var accent color.Color = amber
	var fillBg color.Color = blendColor(panelBg, amber, 0.05)

	switch r.alert.Variant {
	case AlertNominal:
		accent = mint
		fillBg = blendColor(panelBg, mint, 0.04)
	case AlertAlternative:
		accent = blue
		fillBg = blendColor(panelBg, blue, 0.05)
	case AlertDanger:
		accent = alert
		fillBg = blendColor(panelBg, alert, 0.08)
	case AlertInfo:
		accent = info
		fillBg = blendColor(panelBg, info, 0.04)
	}

	r.accentColor = color.NRGBAModel.Convert(accent).(color.NRGBA)
	r.bgDarkColor = color.NRGBAModel.Convert(bgDark).(color.NRGBA)
	r.fgColor = fg

	r.bg.FillColor = fillBg
	r.railRect.FillColor = accent
	r.outerBorder.StrokeColor = accent
	r.outerBorder.StrokeWidth = alertOuterBorderW

	r.tagTxt.Text = r.alert.Tag
	r.tagTxt.TextSize = r.tagSize()
	r.tagTxt.Color = withAlpha(accent, 0xcc)

	refW := r.alert.Size().Width
	if refW <= 0 {
		refW = alertFallbackW
	}
	r.syncTextLines(r.titleWidthFor(refW), r.textWidthFor(refW))

	r.bg.Refresh()
	r.railRect.Refresh()
	r.outerBorder.Refresh()
	r.tagTxt.Refresh()
	r.closeBtn.Refresh()

	if sz := r.alert.Size(); sz.Width > 0 && sz.Height > 0 {
		r.Layout(sz)
	}
}

func (r *alertRenderer) syncTextLines(titleW, textW float32) {
	titleStyle := fyne.TextStyle{Bold: true}
	msgStyle := fyne.TextStyle{}
	tSize := r.titleSize()
	mSize := r.msgSize()

	tLines := wrapTextLines(r.alert.Title, titleW, tSize, titleStyle)
	mLines := wrapTextLines(r.alert.Message, textW, mSize, msgStyle)

	rebuilt := len(r.titleTexts) != len(tLines) || len(r.msgTexts) != len(mLines) || len(r.objects) == 0
	if len(r.titleTexts) != len(tLines) {
		r.titleTexts = make([]*canvas.Text, len(tLines))
		for i := range r.titleTexts {
			t := canvas.NewText("", r.accentColor)
			t.TextStyle = titleStyle
			r.titleTexts[i] = t
		}
	}
	if len(r.msgTexts) != len(mLines) {
		r.msgTexts = make([]*canvas.Text, len(mLines))
		for i := range r.msgTexts {
			t := canvas.NewText("", r.fgColor)
			t.TextStyle = msgStyle
			r.msgTexts[i] = t
		}
	}

	for i, line := range tLines {
		tt := r.titleTexts[i]
		tt.Text = line
		tt.TextSize = tSize
		tt.Color = r.accentColor
		tt.Refresh()
	}
	for i, line := range mLines {
		mt := r.msgTexts[i]
		mt.Text = line
		mt.TextSize = mSize
		mt.Color = r.fgColor
		mt.Refresh()
	}

	if rebuilt {
		r.objects = r.objects[:0]
		// Z-order: uniform bg -> left rail (solid or hazard) -> thick 2px outer border -> text -> optional close button.
		r.objects = append(r.objects, r.bg, r.railRect, r.hazardImg, r.outerBorder, r.tagTxt)
		for _, tt := range r.titleTexts {
			r.objects = append(r.objects, tt)
		}
		for _, mt := range r.msgTexts {
			r.objects = append(r.objects, mt)
		}
		r.objects = append(r.objects, r.closeBtn)
	}
}

func (r *alertRenderer) syncHazardSVG(w, h float32) {
	iw, ih := int(w+0.5), int(h+0.5)
	if iw <= 0 || ih <= 0 {
		return
	}
	key := hazardRailKey{
		w:      iw,
		h:      ih,
		accent: r.accentColor,
		bg:     r.bgDarkColor,
	}
	if key == r.lastHazard && r.hazardImg.Resource != nil {
		return
	}
	r.lastHazard = key
	r.hazardImg.Resource = hazardRailSVG(float32(iw), float32(ih), r.accentColor, r.bgDarkColor)
	r.hazardImg.Refresh()
}

func (r *alertRenderer) Objects() []fyne.CanvasObject { return r.objects }
func (r *alertRenderer) Destroy()                     {}

// --- Word Wrapping & Diagonal Hazard Rail SVG ---

func wrapTextLines(text string, maxW, textSize float32, style fyne.TextStyle) []string {
	if text == "" {
		return nil
	}
	if maxW <= 20 {
		return strings.Split(text, "\n")
	}

	paragraphs := strings.Split(text, "\n")
	out := make([]string, 0, len(paragraphs))
	for _, para := range paragraphs {
		if para == "" {
			out = append(out, "")
			continue
		}
		words := strings.Fields(para)
		if len(words) == 0 {
			out = append(out, "")
			continue
		}
		cur := words[0]
		for _, word := range words[1:] {
			candidate := cur + " " + word
			if fyne.MeasureText(candidate, textSize, style).Width <= maxW {
				cur = candidate
			} else {
				out = append(out, cur)
				cur = word
			}
		}
		out = append(out, cur)
	}
	return out
}

type pt2 struct{ x, y float32 }

func clipHalfPlane(poly []pt2, eval func(pt2) float32) []pt2 {
	if len(poly) == 0 {
		return nil
	}
	out := make([]pt2, 0, len(poly)+1)
	prev := poly[len(poly)-1]
	prevVal := eval(prev)
	for _, curr := range poly {
		currVal := eval(curr)
		if currVal >= 0 {
			if prevVal < 0 {
				t := prevVal / (prevVal - currVal)
				out = append(out, pt2{
					x: prev.x + t*(curr.x-prev.x),
					y: prev.y + t*(curr.y-prev.y),
				})
			}
			out = append(out, curr)
		} else if prevVal >= 0 {
			t := prevVal / (prevVal - currVal)
			out = append(out, pt2{
				x: prev.x + t*(curr.x-prev.x),
				y: prev.y + t*(curr.y-prev.y),
			})
		}
		prev = curr
		prevVal = currVal
	}
	return out
}

// hazardRailSVG builds crisp 45-degree diagonal hazard stripes using pure SVG polygons
// (avoiding SVG <pattern>/<clipPath> for full compatibility with Fyne's oksvg renderer).
func hazardRailSVG(w, h float32, accent, bg color.NRGBA) fyne.Resource {
	const (
		stripeW float32 = 7
		period  float32 = 14
	)

	rect := []pt2{{0, 0}, {w, 0}, {w, h}, {0, h}}
	var b strings.Builder
	fmt.Fprintf(
		&b,
		`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 %.1f %.1f">`+
			`<rect x="0" y="0" width="%.1f" height="%.1f" fill="#%02x%02x%02x" fill-opacity="%.3f"/>`,
		w, h, w, h, bg.R, bg.G, bg.B, float64(bg.A)/255.0,
	)

	for c0 := float32(0); c0 < w+h; c0 += period {
		c1 := c0 + stripeW
		poly := clipHalfPlane(rect, func(p pt2) float32 { return p.x + p.y - c0 })
		poly = clipHalfPlane(poly, func(p pt2) float32 { return c1 - (p.x + p.y) })
		if len(poly) < 3 {
			continue
		}
		b.WriteString(`<polygon points="`)
		for i, p := range poly {
			if i > 0 {
				b.WriteByte(' ')
			}
			fmt.Fprintf(&b, "%.2f,%.2f", p.x, p.y)
		}
		fmt.Fprintf(
			&b,
			`" fill="#%02x%02x%02x" fill-opacity="%.3f"/>`,
			accent.R, accent.G, accent.B, float64(accent.A)/255.0,
		)
	}
	b.WriteString(`</svg>`)

	name := fmt.Sprintf(
		"eva-hazard-%dx%d-%02x%02x%02x%02x-%02x%02x%02x%02x.svg",
		int(w), int(h),
		accent.R, accent.G, accent.B, accent.A,
		bg.R, bg.G, bg.B, bg.A,
	)
	return fyne.NewStaticResource(name, []byte(b.String()))
}
