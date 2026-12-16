package evaui

import (
	"fmt"
	"image/color"
	"math"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
)

// MeterTone controls the fill color of a Meter.
type MeterTone int

const (
	MeterToneAuto  MeterTone = iota // Derived from Low/High/Optimum thresholds (defaults to Amber)
	MeterToneMint                   // Force mint/nominal color
	MeterToneAmber                  // Force amber/warning color
	MeterToneAlert                  // Force red/critical color
	MeterToneMuted                  // Force muted/inactive color
)

// MeterSize controls the track thickness of a Meter.
type MeterSize int

const (
	MeterMedium MeterSize = iota // 14px track
	MeterSmall                   // 8px track
	MeterLarge                   // 20px track
)

// Meter is an EVA-UI horizontal gauge / progress bar supporting continuous or
// segmented cells, optional header legend/value, surrounding box, and threshold color shifts.
type Meter struct {
	widget.BaseWidget

	Value       float64
	Min         float64
	Max         float64
	Low         float64
	High        float64
	Optimum     float64
	Label       string
	ShowValue   bool
	FormatValue func(value, min, max float64) string
	Segments    int // <= 1 renders a continuous bar; >= 2 renders N discrete cells
	Ticks       int // Number of intervals below the track (0 disables ticks)
	Tone        MeterTone
	Thickness   MeterSize
	Box         bool
	ShowMarks   bool

	hasThresholds bool
}

// NewMeter constructs a horizontal meter ranging from 0 to 100.
func NewMeter(value float64) *Meter {
	m := &Meter{
		Value: value,
		Min:   0,
		Max:   100,
	}
	m.ExtendBaseWidget(m)
	return m
}

// SetValue updates the current reading and refreshes the gauge without reallocating cells.
func (m *Meter) SetValue(value float64) {
	if m.Value == value {
		return
	}
	m.Value = value
	m.Refresh()
}

// SetThresholds configures the Low, High, and Optimum bounds for automatic color shifting
// (Mint in the Optimum region, Amber in the adjacent region, Alert Red in the far region)
// and enables threshold markers on the track.
func (m *Meter) SetThresholds(low, high, optimum float64) {
	m.Low = low
	m.High = high
	m.Optimum = optimum
	m.hasThresholds = true
	m.ShowMarks = true
	m.Refresh()
}

func (m *Meter) fraction() float64 {
	span := m.Max - m.Min
	if span <= 0 {
		return 0
	}
	pct := (m.Value - m.Min) / span
	return max(0, min(1, pct))
}

func (m *Meter) formattedValue() string {
	if m.FormatValue != nil {
		return m.FormatValue(m.Value, m.Min, m.Max)
	}
	return fmt.Sprintf("%.0f%%", math.Round(m.fraction()*100))
}

func (m *Meter) resolvedTone() MeterTone {
	if m.Tone != MeterToneAuto {
		return m.Tone
	}

	activeThresholds := m.hasThresholds ||
		m.Low > m.Min ||
		(m.High > m.Min && m.High < m.Max) ||
		m.Optimum != 0
	if !activeThresholds {
		return MeterToneAmber
	}

	low := max(m.Min, min(m.Max, m.Low))
	high := m.High
	if high <= low && m.High == 0 && m.Max > 0 {
		high = m.Max
	}
	high = max(low, min(m.Max, high))

	opt := m.Optimum
	if !m.hasThresholds && m.Optimum == 0 && m.Low == 0 && m.High > 0 {
		opt = (m.Min + m.Max) / 2
	}

	region := func(v float64) int {
		switch {
		case v < low:
			return 0
		case v > high:
			return 2
		default:
			return 1
		}
	}

	dist := region(m.Value) - region(opt)
	if dist < 0 {
		dist = -dist
	}
	switch dist {
	case 0:
		return MeterToneMint
	case 1:
		return MeterToneAmber
	default:
		return MeterToneAlert
	}
}

func (m *Meter) trackHeight() float32 {
	switch m.Thickness {
	case MeterSmall:
		return 8
	case MeterLarge:
		return 20
	default:
		return 14
	}
}

func (m *Meter) CreateRenderer() fyne.WidgetRenderer {
	boxBg := canvas.NewRectangle(color.Transparent)
	boxBg.CornerRadius = 0
	boxBg.StrokeWidth = 1

	labelTxt := canvas.NewText("", color.White)
	labelTxt.TextStyle = fyne.TextStyle{Bold: true}

	valTxt := canvas.NewText("", color.White)
	valTxt.Alignment = fyne.TextAlignTrailing
	valTxt.TextStyle = fyne.TextStyle{Monospace: true, Bold: true}

	trackBg := canvas.NewRectangle(color.Transparent)
	trackBg.CornerRadius = 0
	trackBg.StrokeWidth = 1

	contFill := canvas.NewRectangle(color.Transparent)
	contFill.CornerRadius = 0

	lowMark := canvas.NewRectangle(color.Transparent)
	highMark := canvas.NewRectangle(color.Transparent)

	r := &meterRenderer{
		meter:    m,
		boxBg:    boxBg,
		labelTxt: labelTxt,
		valTxt:   valTxt,
		trackBg:  trackBg,
		contFill: contFill,
		lowMark:  lowMark,
		highMark: highMark,
	}
	r.Refresh()
	return r
}

type meterRenderer struct {
	meter    *Meter
	boxBg    *canvas.Rectangle
	labelTxt *canvas.Text
	valTxt   *canvas.Text
	trackBg  *canvas.Rectangle
	contFill *canvas.Rectangle
	cells    []*canvas.Rectangle
	ticks    []*canvas.Rectangle
	lowMark  *canvas.Rectangle
	highMark *canvas.Rectangle
	objects  []fyne.CanvasObject
}

const (
	meterBoxPadX   float32 = 10
	meterBoxPadY   float32 = 8
	meterHeaderGap float32 = 5
	meterCellGap   float32 = 2
	meterTickGap   float32 = 3
	meterTickH     float32 = 4
)

func (r *meterRenderer) hasHeader() bool {
	return r.meter.Label != "" || r.meter.ShowValue
}

func (r *meterRenderer) MinSize() fyne.Size {
	textSize := r.meter.Theme().Size(theme.SizeNameText)
	r.labelTxt.TextSize = textSize
	r.valTxt.TextSize = textSize

	var headerW, headerH float32
	if r.hasHeader() {
		if r.meter.Label != "" {
			headerW += fyne.MeasureText(r.meter.Label, textSize, r.labelTxt.TextStyle).Width
		}
		if r.meter.ShowValue {
			if headerW > 0 {
				headerW += 16
			}
			headerW += fyne.MeasureText(r.meter.formattedValue(), textSize, r.valTxt.TextStyle).Width
		}
		headerH = fyne.MeasureText("Mg", textSize, r.labelTxt.TextStyle).Height + meterHeaderGap
	}

	minTrackW := float32(140)
	if r.meter.Segments >= 2 {
		minTrackW = max(minTrackW, float32(r.meter.Segments)*8)
	}

	w := max(headerW, minTrackW)
	h := headerH + r.meter.trackHeight()
	if r.meter.Ticks > 0 {
		h += meterTickGap + meterTickH
	}
	if r.meter.Box {
		w += meterBoxPadX * 2
		h += meterBoxPadY * 2
	}
	return fyne.NewSize(w, h)
}

func (r *meterRenderer) Layout(size fyne.Size) {
	var padX, padY float32
	if r.meter.Box {
		r.boxBg.Show()
		r.boxBg.Move(fyne.NewPos(0, 0))
		r.boxBg.Resize(size)
		padX = meterBoxPadX
		padY = meterBoxPadY
	} else {
		r.boxBg.Hide()
	}

	innerW := max(size.Width-padX*2, 0)
	y := padY

	if r.hasHeader() {
		textSize := r.meter.Theme().Size(theme.SizeNameText)
		lineH := fyne.MeasureText("Mg", textSize, r.labelTxt.TextStyle).Height

		if r.meter.Label != "" {
			r.labelTxt.Show()
			r.labelTxt.Move(fyne.NewPos(padX, y))
			r.labelTxt.Resize(fyne.NewSize(innerW, lineH))
		} else {
			r.labelTxt.Hide()
		}

		if r.meter.ShowValue {
			r.valTxt.Show()
			r.valTxt.Move(fyne.NewPos(padX, y))
			r.valTxt.Resize(fyne.NewSize(innerW, lineH))
		} else {
			r.valTxt.Hide()
		}

		y += lineH + meterHeaderGap
	} else {
		r.labelTxt.Hide()
		r.valTxt.Hide()
	}

	trackH := r.meter.trackHeight()
	r.trackBg.Move(fyne.NewPos(padX, y))
	r.trackBg.Resize(fyne.NewSize(innerW, trackH))

	// Inset cells 2px inside the 1px track border for a crisp instrument bezel.
	const inset float32 = 2
	cellAreaX := padX + inset
	cellAreaY := y + inset
	cellAreaW := max(innerW-inset*2, 0)
	cellAreaH := max(trackH-inset*2, 0)

	if r.meter.Segments >= 2 && len(r.cells) == r.meter.Segments {
		r.contFill.Hide()
		n := float32(r.meter.Segments)
		totalGaps := meterCellGap * (n - 1)
		cellW := max((cellAreaW-totalGaps)/n, 1)
		for i, cell := range r.cells {
			cx := cellAreaX + float32(i)*(cellW+meterCellGap)
			cell.Move(fyne.NewPos(cx, cellAreaY))
			cell.Resize(fyne.NewSize(cellW, cellAreaH))
		}
	} else {
		r.contFill.Show()
		fillW := cellAreaW * float32(r.meter.fraction())
		r.contFill.Move(fyne.NewPos(cellAreaX, cellAreaY))
		r.contFill.Resize(fyne.NewSize(fillW, cellAreaH))
	}

	// Optional threshold markers along the track.
	span := r.meter.Max - r.meter.Min
	if r.meter.ShowMarks && span > 0 {
		if r.meter.Low > r.meter.Min && r.meter.Low < r.meter.Max {
			lx := padX + innerW*float32((r.meter.Low-r.meter.Min)/span)
			r.lowMark.Show()
			r.lowMark.Move(fyne.NewPos(lx, y+1))
			r.lowMark.Resize(fyne.NewSize(1, max(trackH-2, 0)))
		} else {
			r.lowMark.Hide()
		}
		if r.meter.High > r.meter.Min && r.meter.High < r.meter.Max {
			hx := padX + innerW*float32((r.meter.High-r.meter.Min)/span)
			r.highMark.Show()
			r.highMark.Move(fyne.NewPos(hx, y+1))
			r.highMark.Resize(fyne.NewSize(1, max(trackH-2, 0)))
		} else {
			r.highMark.Hide()
		}
	} else {
		r.lowMark.Hide()
		r.highMark.Hide()
	}

	// Optional interval tick marks under the track.
	if r.meter.Ticks > 0 && len(r.ticks) == r.meter.Ticks+1 {
		tickY := y + trackH + meterTickGap
		intervals := float32(r.meter.Ticks)
		for i, tick := range r.ticks {
			tx := padX + (innerW-1)*(float32(i)/intervals)
			tick.Move(fyne.NewPos(tx, tickY))
			tick.Resize(fyne.NewSize(1, meterTickH))
		}
	}
}

func (r *meterRenderer) Refresh() {
	th := r.meter.Theme()
	textSize := th.Size(theme.SizeNameText)

	panelBg := resolveColor(th, ColorNamePanel, PaletteOriginal.Panel)
	inputBg := resolveColor(th, theme.ColorNameInputBackground, PaletteOriginal.InputBg)
	border := resolveColor(th, ColorNameBorder, PaletteOriginal.Border)
	fg := resolveColor(th, theme.ColorNameForeground, PaletteOriginal.Foreground)
	muted := resolveColor(th, ColorNameMuted, PaletteOriginal.Muted)

	var activeColor color.Color
	switch r.meter.resolvedTone() {
	case MeterToneMint:
		activeColor = resolveColor(th, ColorNameMint, PaletteOriginal.Mint)
	case MeterToneAlert:
		activeColor = resolveColor(th, ColorNameAlert, PaletteOriginal.Alert)
	case MeterToneMuted:
		activeColor = muted
	default:
		activeColor = resolveColor(th, ColorNameAmber, PaletteOriginal.Amber)
	}

	r.boxBg.FillColor = panelBg
	r.boxBg.StrokeColor = border

	r.labelTxt.Text = r.meter.Label
	r.labelTxt.TextSize = textSize
	r.labelTxt.Color = fg

	r.valTxt.Text = r.meter.formattedValue()
	r.valTxt.TextSize = textSize
	r.valTxt.Color = activeColor

	r.trackBg.FillColor = inputBg
	r.trackBg.StrokeColor = withAlpha(border, 0x88)

	r.lowMark.FillColor = withAlpha(fg, 0xaa)
	r.highMark.FillColor = withAlpha(fg, 0xaa)

	wantCells := 0
	if r.meter.Segments >= 2 {
		wantCells = r.meter.Segments
	}
	wantTicks := 0
	if r.meter.Ticks > 0 {
		wantTicks = r.meter.Ticks + 1
	}

	rebuilt := false
	if len(r.cells) != wantCells {
		r.cells = make([]*canvas.Rectangle, wantCells)
		for i := range r.cells {
			c := canvas.NewRectangle(color.Transparent)
			c.CornerRadius = 0
			r.cells[i] = c
		}
		rebuilt = true
	}
	if len(r.ticks) != wantTicks {
		r.ticks = make([]*canvas.Rectangle, wantTicks)
		for i := range r.ticks {
			t := canvas.NewRectangle(color.Transparent)
			t.CornerRadius = 0
			r.ticks[i] = t
		}
		rebuilt = true
	}
	if rebuilt || len(r.objects) == 0 {
		r.rebuildObjects()
	}

	pct := r.meter.fraction()
	if wantCells > 0 {
		// 0% -> 0 blocks; for N=2: <=50% -> 1 block, >50% -> 2 blocks;
		// for N=4: <=25% -> 1, <=50% -> 2, <=75% -> 3, >75% -> 4.
		lit := 0
		if pct > 0 {
			lit = int(math.Ceil(pct*float64(wantCells) - 1e-9))
			lit = max(1, min(wantCells, lit))
		}
		dimFill := withAlpha(muted, 0x22)
		for i, cell := range r.cells {
			if i < lit {
				cell.FillColor = activeColor
			} else {
				cell.FillColor = dimFill
			}
			cell.Refresh()
		}
	} else {
		r.contFill.FillColor = activeColor
		r.contFill.Refresh()
	}

	tickColor := withAlpha(muted, 0x99)
	for _, tick := range r.ticks {
		tick.FillColor = tickColor
		tick.Refresh()
	}

	r.boxBg.Refresh()
	r.labelTxt.Refresh()
	r.valTxt.Refresh()
	r.trackBg.Refresh()
	r.lowMark.Refresh()
	r.highMark.Refresh()

	// Re-apply layout so continuous bar width or newly toggled header/box updates immediately.
	r.Layout(r.meter.Size())
}

func (r *meterRenderer) rebuildObjects() {
	r.objects = r.objects[:0]
	r.objects = append(r.objects, r.boxBg, r.labelTxt, r.valTxt, r.trackBg, r.contFill)
	for _, cell := range r.cells {
		r.objects = append(r.objects, cell)
	}
	r.objects = append(r.objects, r.lowMark, r.highMark)
	for _, tick := range r.ticks {
		r.objects = append(r.objects, tick)
	}
}

func (r *meterRenderer) Objects() []fyne.CanvasObject { return r.objects }
func (r *meterRenderer) Destroy()                     {}
