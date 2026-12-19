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

// CardTone controls the border, divider, and emphasis styling of a Card.
type CardTone int

const (
	CardToneDefault  CardTone = iota // Neutral border, alert-red divider (SOUND ONLY monolith)
	CardToneSpeaking                 // Mint divider & status label (active voice speaker)
	CardToneAmber                    // Amber directive / pinned participant
	CardToneAlert                    // Alert red warning / connection issue
	CardToneMuted                    // Dimmed muted / offline state
)

// Card is an EVA-UI monolith tile designed for camera-off voice participants and
// status monoliths. Top and bottom labels remain fixed-size while CenterText
// scales reactively to stay centered and vertically even in square or rectangular panes.
type Card struct {
	widget.DisableableWidget

	TopLabel          string // Small dim text at top (e.g. peer ID / hash)
	CenterText        string // Large reactive 1-2+ character monogram or number
	BottomLabel       string // Normal-sized bold label at bottom (e.g. "SOUND ONLY")
	Outlined          bool   // Hollow outlined CenterText (true by default)
	HideDivider       bool   // Omit the horizontal rule above BottomLabel
	Tone              CardTone
	OnTapped          func()
	OnSecondaryTapped func(*fyne.PointEvent)

	hovered bool
	pressed bool
	focused bool
}

var (
	_ fyne.Tappable          = (*Card)(nil)
	_ fyne.SecondaryTappable = (*Card)(nil)
	_ fyne.Focusable         = (*Card)(nil)
	_ fyne.Disableable       = (*Card)(nil)
	_ desktop.Hoverable      = (*Card)(nil)
	_ desktop.Mouseable      = (*Card)(nil)
)

// NewCard constructs a monolith Card with hollow outlined CenterText enabled by default.
func NewCard(topLabel, centerText, bottomLabel string) *Card {
	c := &Card{
		TopLabel:    topLabel,
		CenterText:  centerText,
		BottomLabel: bottomLabel,
		Outlined:    true,
	}
	c.ExtendBaseWidget(c)
	return c
}

// SetTone updates the card's visual tone and refreshes it.
func (c *Card) SetTone(tone CardTone) {
	if c.Tone == tone {
		return
	}
	c.Tone = tone
	c.Refresh()
}

// SetLabels updates the card's top, center, and bottom text in one refresh.
func (c *Card) SetLabels(topLabel, centerText, bottomLabel string) {
	c.TopLabel = topLabel
	c.CenterText = centerText
	c.BottomLabel = bottomLabel
	c.Refresh()
}

func (c *Card) Tapped(_ *fyne.PointEvent) {
	if c.Disabled() {
		return
	}
	if cnv := fyne.CurrentApp().Driver().CanvasForObject(c); cnv != nil {
		cnv.Focus(c)
	}
	if c.OnTapped != nil {
		c.OnTapped()
	}
}

func (c *Card) TappedSecondary(ev *fyne.PointEvent) {
	if c.Disabled() {
		return
	}
	if c.OnSecondaryTapped != nil {
		c.OnSecondaryTapped(ev)
	}
}

func (c *Card) FocusGained() {
	if c.Disabled() {
		return
	}
	c.focused = true
	c.Refresh()
	scrollFocusedIntoView(c)
}

func (c *Card) FocusLost() {
	if !c.focused && !c.pressed {
		return
	}
	c.focused = false
	c.pressed = false
	c.Refresh()
}

func (c *Card) TypedRune(_ rune) {}

func (c *Card) TypedKey(ev *fyne.KeyEvent) {
	if c.Disabled() {
		return
	}
	switch ev.Name {
	case fyne.KeySpace, fyne.KeyReturn, fyne.KeyEnter:
		if c.OnTapped != nil {
			c.OnTapped()
		}
	case fyne.KeyEscape:
		dismissTopOverlay(c)
	}
}

func (c *Card) MouseIn(_ *desktop.MouseEvent) {
	if c.Disabled() {
		return
	}
	c.hovered = true
	c.Refresh()
}

func (c *Card) MouseMoved(_ *desktop.MouseEvent) {}

func (c *Card) MouseOut() {
	if !c.hovered && !c.pressed {
		return
	}
	c.hovered = false
	c.pressed = false
	c.Refresh()
}

func (c *Card) MouseDown(_ *desktop.MouseEvent) {
	if c.Disabled() || c.OnTapped == nil {
		return
	}
	c.pressed = true
	c.Refresh()
}

func (c *Card) MouseUp(_ *desktop.MouseEvent) {
	if !c.pressed {
		return
	}
	c.pressed = false
	c.Refresh()
}

func (c *Card) CreateRenderer() fyne.WidgetRenderer {
	bg := canvas.NewRectangle(color.Transparent)
	bg.CornerRadius = 0
	bg.StrokeWidth = 1

	topTxt := canvas.NewText(c.TopLabel, color.White)
	topTxt.Alignment = fyne.TextAlignCenter
	// topTxt.TextStyle = fyne.TextStyle{Monospace: true}

	var outlines [8]*canvas.Text
	for i := range outlines {
		t := canvas.NewText(c.CenterText, color.White)
		t.Alignment = fyne.TextAlignCenter
		t.TextStyle = fyne.TextStyle{Bold: true}
		outlines[i] = t
	}

	centerTxt := canvas.NewText(c.CenterText, color.White)
	centerTxt.Alignment = fyne.TextAlignCenter
	centerTxt.TextStyle = fyne.TextStyle{Bold: true}

	rule := canvas.NewRectangle(color.Transparent)
	rule.CornerRadius = 0

	bottomTxt := canvas.NewText(c.BottomLabel, color.White)
	bottomTxt.Alignment = fyne.TextAlignCenter
	bottomTxt.TextStyle = fyne.TextStyle{Bold: true}

	objs := make([]fyne.CanvasObject, 0, 13)
	objs = append(objs, bg, topTxt)
	for _, o := range outlines {
		objs = append(objs, o)
	}
	objs = append(objs, centerTxt, rule, bottomTxt)

	r := &cardRenderer{
		card:      c,
		bg:        bg,
		topTxt:    topTxt,
		outlines:  outlines,
		centerTxt: centerTxt,
		rule:      rule,
		bottomTxt: bottomTxt,
		objects:   objs,
	}
	r.Refresh()
	return r
}

var cardOutlineDirs = [8][2]float32{
	{-1, 0}, {1, 0}, {0, -1}, {0, 1},
	{-0.707, -0.707}, {0.707, -0.707}, {-0.707, 0.707}, {0.707, 0.707},
}

type cardRenderer struct {
	card           *Card
	bg             *canvas.Rectangle
	topTxt         *canvas.Text
	outlines       [8]*canvas.Text
	centerTxt      *canvas.Text
	rule           *canvas.Rectangle
	bottomTxt      *canvas.Text
	lastCenterSize float32
	lastCenterText string
	objects        []fyne.CanvasObject
}

const (
	cardMinCenterSize float32 = 22
	cardMaxCenterSize float32 = 160
	cardRuleH         float32 = 1.5
)

func (r *cardRenderer) MinSize() fyne.Size {
	th := r.card.Theme()
	baseSize := th.Size(theme.SizeNameText)
	topSize := max(baseSize-2, 10)

	var minW float32 = 136
	if r.card.BottomLabel != "" {
		bw := fyne.MeasureText(r.card.BottomLabel, baseSize, r.bottomTxt.TextStyle).Width + 28
		minW = max(minW, min(bw, 220))
	}
	if r.card.TopLabel != "" {
		tw := fyne.MeasureText(r.card.TopLabel, topSize, r.topTxt.TextStyle).Width + 28
		minW = max(minW, min(tw, 220))
	}
	return fyne.NewSize(minW, 120)
}

func (r *cardRenderer) Layout(size fyne.Size) {
	if size.Width <= 0 || size.Height <= 0 {
		return
	}

	r.bg.Move(fyne.NewPos(0, 0))
	r.bg.Resize(size)

	// Symmetric padding scales smoothly with the pane while keeping compact floors.
	padX := clampFloat32(size.Width*0.08, 12, 26)
	padY := clampFloat32(size.Height*0.09, 10, 22)
	innerW := max(size.Width-padX*2, 0)

	// 1. Top dim label (fixed size)
	midTop := padY
	if r.card.TopLabel != "" {
		r.topTxt.Show()
		tm := r.topTxt.MinSize()
		r.topTxt.Move(fyne.NewPos(padX, padY))
		r.topTxt.Resize(fyne.NewSize(innerW, tm.Height))
		midTop = padY + tm.Height
	} else {
		r.topTxt.Hide()
	}

	// 2. Bottom label (fixed size) and horizontal divider above it
	midBottom := size.Height - padY
	if r.card.BottomLabel != "" {
		r.bottomTxt.Show()
		bm := r.bottomTxt.MinSize()
		bottomY := size.Height - padY - bm.Height
		r.bottomTxt.Move(fyne.NewPos(padX, bottomY))
		r.bottomTxt.Resize(fyne.NewSize(innerW, bm.Height))

		if !r.card.HideDivider {
			ruleGap := clampFloat32(size.Height*0.055, 7, 14)
			ruleY := bottomY - ruleGap - cardRuleH
			r.rule.Show()
			r.rule.Move(fyne.NewPos(padX, ruleY))
			r.rule.Resize(fyne.NewSize(innerW, cardRuleH))
			midBottom = ruleY
		} else {
			r.rule.Hide()
			midBottom = bottomY
		}
	} else {
		r.bottomTxt.Hide()
		r.rule.Hide()
	}

	// 3. Reactive middle text centered evenly inside [midTop, midBottom]
	if r.card.CenterText == "" {
		r.centerTxt.Hide()
		for _, o := range r.outlines {
			o.Hide()
		}
		return
	}

	availH := max(midBottom-midTop, 16)
	availW := max(innerW, 20)

	const refSize float32 = 100
	refM := fyne.MeasureText(r.card.CenterText, refSize, r.centerTxt.TextStyle)
	targetSize := cardMinCenterSize
	if refM.Width > 0 && refM.Height > 0 {
		// Leave balanced breathing room above and below (~14% each side) and keep
		// multi-character monograms inside narrow tiles.
		byH := refSize * (availH * 0.72) / refM.Height
		byW := refSize * (availW * 0.84) / refM.Width
		targetSize = clampFloat32(min(byH, byW), cardMinCenterSize, cardMaxCenterSize)
	}

	sizeChanged := math.Abs(float64(targetSize-r.lastCenterSize)) > 0.5 || r.lastCenterText != r.card.CenterText
	if sizeChanged {
		r.lastCenterSize = targetSize
		r.lastCenterText = r.card.CenterText
		r.centerTxt.TextSize = targetSize
		r.centerTxt.Refresh()
		for _, o := range r.outlines {
			o.TextSize = targetSize
			if r.card.Outlined {
				o.Refresh()
			}
		}
	}

	cm := fyne.MeasureText(r.card.CenterText, targetSize, r.centerTxt.TextStyle)
	centerY := midTop + (availH-cm.Height)/2

	r.centerTxt.Show()
	r.centerTxt.Move(fyne.NewPos(0, centerY))
	r.centerTxt.Resize(fyne.NewSize(size.Width, cm.Height))

	if r.card.Outlined {
		stroke := clampFloat32(targetSize*0.028, 1.0, 2.2)
		for i, o := range r.outlines {
			dx := cardOutlineDirs[i][0] * stroke
			dy := cardOutlineDirs[i][1] * stroke
			o.Show()
			o.Move(fyne.NewPos(dx, centerY+dy))
			o.Resize(fyne.NewSize(size.Width, cm.Height))
		}
	} else {
		for _, o := range r.outlines {
			o.Hide()
		}
	}
}

func (r *cardRenderer) Refresh() {
	th := r.card.Theme()
	baseSize := th.Size(theme.SizeNameText)

	bgDark := resolveColor(th, theme.ColorNameBackground, PaletteOriginal.Background)
	fg := resolveColor(th, theme.ColorNameForeground, PaletteOriginal.Foreground)
	muted := resolveColor(th, ColorNameMuted, PaletteOriginal.Muted)
	amber := resolveColor(th, ColorNameAmber, PaletteOriginal.Amber)
	mint := resolveColor(th, ColorNameMint, PaletteOriginal.Mint)
	alert := resolveColor(th, ColorNameAlert, PaletteOriginal.Alert)

	fillBg := bgDark
	var borderColor color.Color = withAlpha(fg, 0x66)
	ruleColor := alert
	topColor := muted
	centerAccent := fg
	bottomColor := fg
	strokeW := float32(1)

	switch r.card.Tone {
	case CardToneSpeaking:
		fillBg = blendColor(bgDark, mint, 0.04)
		ruleColor = mint
		centerAccent = fg
		bottomColor = mint
	case CardToneAmber:
		fillBg = blendColor(bgDark, amber, 0.04)
		borderColor = amber
		ruleColor = amber
		centerAccent = amber
		bottomColor = amber
	case CardToneAlert:
		fillBg = blendColor(bgDark, alert, 0.05)
		borderColor = alert
		ruleColor = alert
		centerAccent = alert
		bottomColor = alert
	case CardToneMuted:
		borderColor = withAlpha(muted, 0x55)
		ruleColor = withAlpha(muted, 0x66)
		centerAccent = muted
		bottomColor = muted
	}

	switch {
	case r.card.Disabled():
		disabled := resolveColor(th, ColorNameDisabled, PaletteOriginal.Disabled)
		borderColor = withAlpha(disabled, 0x88)
		ruleColor = withAlpha(disabled, 0x88)
		topColor = disabled
		centerAccent = disabled
		bottomColor = disabled
		strokeW = 1
	case r.card.pressed:
		fillBg = blendColor(fillBg, amber, 0.10)
		borderColor = amber
	case r.card.focused:
		if r.card.Tone == CardToneDefault || r.card.Tone == CardToneMuted || r.card.Tone == CardToneSpeaking {
			borderColor = amber
		}
		strokeW = 2
	case r.card.hovered && r.card.OnTapped != nil:
		if r.card.Tone == CardToneDefault || r.card.Tone == CardToneSpeaking {
			borderColor = withAlpha(fg, 0xbb)
		}
		fillBg = blendColor(fillBg, borderColor, 0.05)
	}

	r.bg.FillColor = fillBg
	r.bg.StrokeColor = borderColor
	r.bg.StrokeWidth = strokeW

	r.topTxt.Text = r.card.TopLabel
	r.topTxt.TextSize = max(baseSize-2, 10)
	r.topTxt.Color = topColor

	r.rule.FillColor = ruleColor

	r.bottomTxt.Text = r.card.BottomLabel
	r.bottomTxt.TextSize = baseSize
	r.bottomTxt.Color = bottomColor

	r.centerTxt.Text = r.card.CenterText
	if r.card.Outlined {
		r.centerTxt.Color = fillBg
		for _, o := range r.outlines {
			o.Text = r.card.CenterText
			o.Color = centerAccent
			o.Refresh()
		}
	} else {
		r.centerTxt.Color = centerAccent
	}

	r.bg.Refresh()
	r.topTxt.Refresh()
	r.centerTxt.Refresh()
	r.rule.Refresh()
	r.bottomTxt.Refresh()

	// Recalculate reactive CenterText size and layout immediately on label/state changes.
	r.Layout(r.card.Size())
}

func (r *cardRenderer) Objects() []fyne.CanvasObject { return r.objects }
func (r *cardRenderer) Destroy()                     {}

func clampFloat32(v, lo, hi float32) float32 {
	return max(lo, min(hi, v))
}
