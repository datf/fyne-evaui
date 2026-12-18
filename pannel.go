package evaui

import (
	"image/color"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
)

// Panel frames content in a 1px sharp border styled by its semantic Role,
// with an optional subtle role-tinted gradient title bar.
type Panel struct {
	widget.BaseWidget

	Title     string
	Role      Role
	Content   fyne.CanvasObject
	Tight     bool
	NoPadding bool
}

// NewPanel wraps content inside an EVA-UI bordered panel styled for the given Role.
func NewPanel(title string, role Role, content fyne.CanvasObject) *Panel {
	p := &Panel{
		Title:   title,
		Role:    role,
		Content: content,
	}
	p.ExtendBaseWidget(p)
	return p
}

// SetRole updates the panel's semantic role and refreshes its border and header.
func (p *Panel) SetRole(role Role) {
	if p.Role == role {
		return
	}
	p.Role = role
	p.Refresh()
}

// SetTitle updates the panel's title text and refreshes it.
func (p *Panel) SetTitle(title string) {
	if p.Title == title {
		return
	}
	p.Title = title
	p.Refresh()
}

func (p *Panel) CreateRenderer() fyne.WidgetRenderer {
	bg := canvas.NewRectangle(color.Transparent)
	bg.CornerRadius = 0
	bg.StrokeWidth = 1

	grad := canvas.NewHorizontalGradient(color.Transparent, color.Transparent)
	rule := canvas.NewRectangle(color.Transparent)

	title := canvas.NewText(p.Title, color.White)
	title.TextStyle = fyne.TextStyle{Bold: true}

	objs := []fyne.CanvasObject{bg, grad, title, rule}
	if p.Content != nil {
		objs = append(objs, p.Content)
	}

	r := &panelRenderer{
		panel:   p,
		bg:      bg,
		grad:    grad,
		rule:    rule,
		title:   title,
		objects: objs,
	}
	r.Refresh()
	return r
}

type panelRenderer struct {
	panel   *Panel
	bg      *canvas.Rectangle
	grad    *canvas.LinearGradient
	rule    *canvas.Rectangle
	title   *canvas.Text
	objects []fyne.CanvasObject
}

const (
	panelPadding      float32 = 12
	panelTightPadding float32 = 4
)

func (r *panelRenderer) bodyPadding() float32 {
	if r.panel.NoPadding {
		return 0
	}
	if r.panel.Tight {
		return panelTightPadding
	}
	return panelPadding
}

func (r *panelRenderer) MinSize() fyne.Size {
	var cw, ch float32
	if r.panel.Content != nil {
		cm := r.panel.Content.MinSize()
		cw, ch = cm.Width, cm.Height
	}

	pad := r.bodyPadding()
	w := cw + 2 + 2*pad
	h := ch + 2 + 2*pad

	if r.panel.Title != "" {
		tm := fyne.MeasureText(r.panel.Title, r.title.TextSize, r.title.TextStyle)
		w = max(w, tm.Width+24)
		h += r.headerHeight() + 1
	}
	return fyne.NewSize(w, h)
}

func (r *panelRenderer) headerHeight() float32 {
	ts := r.panel.Theme().Size(theme.SizeNameText)
	th := fyne.MeasureText("Mg", ts, r.title.TextStyle).Height
	return max(th+10, 28)
}

func (r *panelRenderer) Layout(size fyne.Size) {
	r.bg.Move(fyne.NewPos(0, 0))
	r.bg.Resize(size)

	innerW := max(size.Width-2, 0)
	bodyTop := float32(1)

	if r.panel.Title != "" {
		r.grad.Show()
		r.title.Show()
		r.rule.Show()

		r.grad.Move(fyne.NewPos(1, 1))
		r.grad.Resize(fyne.NewSize(innerW, r.headerHeight()))

		tm := r.title.MinSize()
		r.title.Move(fyne.NewPos(10, 1+(r.headerHeight()-tm.Height)/2))
		r.title.Resize(fyne.NewSize(max(innerW-20, 0), tm.Height))

		r.rule.Move(fyne.NewPos(1, 1+r.headerHeight()))
		r.rule.Resize(fyne.NewSize(innerW, 1))

		bodyTop = 1 + r.headerHeight() + 1
	} else {
		r.grad.Hide()
		r.title.Hide()
		r.rule.Hide()
	}

	if r.panel.Content != nil {
		pad := r.bodyPadding()
		r.panel.Content.Move(fyne.NewPos(1+pad, bodyTop+pad))
		r.panel.Content.Resize(fyne.NewSize(
			max(size.Width-2-2*pad, 0),
			max(size.Height-bodyTop-1-2*pad, 0),
		))
	}
}

func (r *panelRenderer) Refresh() {
	th := r.panel.Theme()
	panelBg := resolveColor(th, ColorNamePanel, PaletteOriginal.Panel)
	accent := roleColor(th, r.panel.Role)

	r.bg.FillColor = panelBg
	r.bg.StrokeColor = accent
	r.grad.StartColor = blendColor(panelBg, accent, 0.14)
	r.grad.EndColor = panelBg
	r.rule.FillColor = accent

	r.title.Text = r.panel.Title
	r.title.TextSize = th.Size(theme.SizeNameText)
	r.title.Color = accent

	r.bg.Refresh()
	r.grad.Refresh()
	r.rule.Refresh()
	r.title.Refresh()
	if r.panel.Content != nil {
		r.panel.Content.Refresh()
	}
}

func (r *panelRenderer) Objects() []fyne.CanvasObject { return r.objects }
func (r *panelRenderer) Destroy()                     {}
