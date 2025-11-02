package ui

import (
	"image/color"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
)

// Card is a container with rounded corners and semi-transparent background.
type Card struct {
	widget.BaseWidget
	Content fyne.CanvasObject
	Title   string
}

// NewCard creates a new card widget.
func NewCard(title string, content fyne.CanvasObject) *Card {
	card := &Card{
		Content: content,
		Title:   title,
	}
	card.ExtendBaseWidget(card)
	return card
}

// CreateRenderer implements fyne.Widget.
func (c *Card) CreateRenderer() fyne.WidgetRenderer {
	bg := canvas.NewRectangle(CardBackground(theme.VariantLight))
	bg.CornerRadius = 12
	bg.StrokeColor = color.NRGBA{R: 255, G: 255, B: 255, A: 46}
	bg.StrokeWidth = 1

	var titleLabel *widget.Label
	var content fyne.CanvasObject

	if c.Title != "" {
		titleLabel = widget.NewLabel(c.Title)
		titleLabel.TextStyle = fyne.TextStyle{Bold: true}
		content = container.NewBorder(
			container.NewPadded(titleLabel),
			nil, nil, nil,
			container.NewPadded(c.Content),
		)
	} else {
		content = container.NewPadded(c.Content)
	}

	return &cardRenderer{
		card:    c,
		bg:      bg,
		content: content,
		objects: []fyne.CanvasObject{bg, content},
	}
}

type cardRenderer struct {
	card    *Card
	bg      *canvas.Rectangle
	content fyne.CanvasObject
	objects []fyne.CanvasObject
}

func (r *cardRenderer) Layout(size fyne.Size) {
	r.bg.Resize(size)
	r.content.Resize(size)
}

func (r *cardRenderer) MinSize() fyne.Size {
	return r.content.MinSize().Add(fyne.NewSize(16, 16))
}

func (r *cardRenderer) Refresh() {
	r.bg.FillColor = CardBackground(fyne.CurrentApp().Settings().ThemeVariant())
	r.bg.Refresh()
	canvas.Refresh(r.card)
}

func (r *cardRenderer) Objects() []fyne.CanvasObject {
	return r.objects
}

func (r *cardRenderer) Destroy() {}

// StatusIndicator shows a colored circle for status.
type StatusIndicator struct {
	widget.BaseWidget
	Status string
}

// NewStatusIndicator creates a status indicator.
func NewStatusIndicator(status string) *StatusIndicator {
	si := &StatusIndicator{Status: status}
	si.ExtendBaseWidget(si)
	return si
}

// CreateRenderer implements fyne.Widget.
func (s *StatusIndicator) CreateRenderer() fyne.WidgetRenderer {
	circle := canvas.NewCircle(StatusColor(s.Status))
	circle.Resize(fyne.NewSize(12, 12))

	return &statusRenderer{
		indicator: s,
		circle:    circle,
		objects:   []fyne.CanvasObject{circle},
	}
}

type statusRenderer struct {
	indicator *StatusIndicator
	circle    *canvas.Circle
	objects   []fyne.CanvasObject
}

func (r *statusRenderer) Layout(size fyne.Size) {
	r.circle.Resize(fyne.NewSize(12, 12))
	r.circle.Move(fyne.NewPos((size.Width-12)/2, (size.Height-12)/2))
}

func (r *statusRenderer) MinSize() fyne.Size {
	return fyne.NewSize(12, 12)
}

func (r *statusRenderer) Refresh() {
	r.circle.FillColor = StatusColor(r.indicator.Status)
	r.circle.Refresh()
}

func (r *statusRenderer) Objects() []fyne.CanvasObject {
	return r.objects
}

func (r *statusRenderer) Destroy() {}

// SetStatus updates the status indicator.
func (s *StatusIndicator) SetStatus(status string) {
	s.Status = status
	s.Refresh()
}
