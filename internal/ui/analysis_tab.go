package ui

import (
	"fmt"

	"dnsense/internal/recommend"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"
)

// AnalysisTab manages the recommendation interface.
type AnalysisTab struct {
	testsTab        *TestsTab
	latencySlider   *widget.Slider
	stabilitySlider *widget.Slider
	localitySlider  *widget.Slider
	primaryCard     *fyne.Container
	secondaryCard   *fyne.Container
	tertiaryCard    *fyne.Container
	applyButton     *widget.Button
	recommendation  *recommend.Recommendation
}

// NewAnalysisTab creates the analysis tab.
func NewAnalysisTab(testsTab *TestsTab) *AnalysisTab {
	return &AnalysisTab{
		testsTab: testsTab,
	}
}

// Build creates the UI layout.
func (a *AnalysisTab) Build() fyne.CanvasObject {
	// Weight sliders
	weightsCard := a.buildWeightsCard()

	// Recommendation cards
	a.primaryCard = a.buildRecommendationCard("🥇 Primary Recommendation", nil)
	a.secondaryCard = a.buildRecommendationCard("🥈 Backup", nil)
	a.tertiaryCard = a.buildRecommendationCard("🥉 Tertiary", nil)

	// Apply button
	a.applyButton = widget.NewButton("✓ Apply to System", func() {
		// To be implemented with system DNS integration
	})
	a.applyButton.Importance = widget.HighImportance
	a.applyButton.Disable()

	recommendations := container.NewVBox(
		a.primaryCard,
		a.secondaryCard,
		a.tertiaryCard,
		a.applyButton,
	)

	return container.NewBorder(
		weightsCard,
		nil, nil, nil,
		container.NewPadded(
			widget.NewCard("Recommendations", "", recommendations),
		),
	)
}

func (a *AnalysisTab) buildWeightsCard() fyne.CanvasObject {
	defaultWeights := recommend.DefaultWeights()

	// Latency slider with label
	a.latencySlider = widget.NewSlider(0, 1)
	a.latencySlider.Value = defaultWeights.Latency
	a.latencySlider.Step = 0.1
	latencyLabel := widget.NewLabel(fmt.Sprintf("%.0f%%", defaultWeights.Latency*100))
	latencyLabel.Alignment = fyne.TextAlignTrailing
	a.latencySlider.OnChanged = func(v float64) {
		latencyLabel.SetText(fmt.Sprintf("%.0f%%", v*100))
	}

	// Stability slider with label
	a.stabilitySlider = widget.NewSlider(0, 1)
	a.stabilitySlider.Value = defaultWeights.Stability
	a.stabilitySlider.Step = 0.1
	stabilityLabel := widget.NewLabel(fmt.Sprintf("%.0f%%", defaultWeights.Stability*100))
	stabilityLabel.Alignment = fyne.TextAlignTrailing
	a.stabilitySlider.OnChanged = func(v float64) {
		stabilityLabel.SetText(fmt.Sprintf("%.0f%%", v*100))
	}

	// Locality slider with label
	a.localitySlider = widget.NewSlider(0, 1)
	a.localitySlider.Value = defaultWeights.Locality
	a.localitySlider.Step = 0.1
	localityLabel := widget.NewLabel(fmt.Sprintf("%.0f%%", defaultWeights.Locality*100))
	localityLabel.Alignment = fyne.TextAlignTrailing
	a.localitySlider.OnChanged = func(v float64) {
		localityLabel.SetText(fmt.Sprintf("%.0f%%", v*100))
	}

	// Recalculate button
	recalcBtn := widget.NewButton("🔄 Recalculate", func() {
		a.recalculate()
	})

	// Use Form-like layout with GridWrap for sliders
	content := container.NewVBox(
		container.NewGridWithColumns(2,
			widget.NewLabel("Latency"),
			latencyLabel,
		),
		a.latencySlider,
		container.NewGridWithColumns(2,
			widget.NewLabel("Stability"),
			stabilityLabel,
		),
		a.stabilitySlider,
		container.NewGridWithColumns(2,
			widget.NewLabel("Locality"),
			localityLabel,
		),
		a.localitySlider,
		container.NewPadded(recalcBtn),
	)

	return widget.NewCard("Scoring Weights", "", content)
}

func (a *AnalysisTab) buildRecommendationCard(title string, scored *recommend.ScoredServer) *fyne.Container {
	if scored == nil {
		emptyLabel := widget.NewLabel("No recommendation available")
		emptyLabel.Alignment = fyne.TextAlignCenter
		hintLabel := widget.NewLabel("Run tests first to generate recommendations")
		hintLabel.Alignment = fyne.TextAlignCenter
		
		return container.NewVBox(
			widget.NewLabelWithStyle(title, fyne.TextAlignLeading, fyne.TextStyle{Bold: true}),
			container.NewPadded(emptyLabel),
			hintLabel,
		)
	}

	// Server name and score in a grid
	nameLabel := widget.NewLabel(scored.Stats.Server.Name)
	nameLabel.TextStyle = fyne.TextStyle{Bold: true}
	
	scoreLabel := widget.NewLabel(fmt.Sprintf("Score: %.1f", scored.Score))
	scoreLabel.Alignment = fyne.TextAlignTrailing
	scoreLabel.TextStyle = fyne.TextStyle{Bold: true}
	
	addrLabel := widget.NewLabel(scored.Stats.Server.Address)
	addrLabel.TextStyle = fyne.TextStyle{Italic: true}
	
	// Metrics in a clean format
	metricsGrid := container.NewGridWithColumns(3,
		widget.NewLabel(fmt.Sprintf("Avg: %.1fms", scored.Stats.AvgMs)),
		widget.NewLabel(fmt.Sprintf("P95: %.1fms", scored.Stats.P95Ms)),
		widget.NewLabel(fmt.Sprintf("Success: %.1f%%", scored.Stats.SuccessRate*100)),
	)
	
	reasonLabel := widget.NewLabel("• " + scored.Reason)
	reasonLabel.Wrapping = fyne.TextWrapWord

	content := container.NewVBox(
		container.NewGridWithColumns(2, nameLabel, scoreLabel),
		addrLabel,
		widget.NewSeparator(),
		metricsGrid,
		reasonLabel,
	)

	return container.NewVBox(
		widget.NewLabelWithStyle(title, fyne.TextAlignLeading, fyne.TextStyle{Bold: true}),
		container.NewPadded(content),
	)
}

func (a *AnalysisTab) recalculate() {
	results := a.testsTab.GetResults()
	if len(results) == 0 {
		return
	}

	weights := recommend.Weights{
		Latency:   a.latencySlider.Value,
		Stability: a.stabilitySlider.Value,
		Locality:  a.localitySlider.Value,
	}

	a.recommendation = recommend.GenerateRecommendation(results, weights)
	a.updateRecommendationCards()
}

func (a *AnalysisTab) updateRecommendationCards() {
	if a.recommendation == nil {
		return
	}

	// Update primary
	if a.recommendation.Primary.Stats.Server.Address != "" {
		a.primaryCard.Objects = a.buildRecommendationCard("🥇 Primary Recommendation", &a.recommendation.Primary).Objects
		a.primaryCard.Refresh()
	}

	// Update secondary
	if a.recommendation.Secondary.Stats.Server.Address != "" {
		a.secondaryCard.Objects = a.buildRecommendationCard("🥈 Backup", &a.recommendation.Secondary).Objects
		a.secondaryCard.Refresh()
	}

	// Update tertiary
	if a.recommendation.Tertiary.Stats.Server.Address != "" {
		a.tertiaryCard.Objects = a.buildRecommendationCard("🥉 Tertiary", &a.recommendation.Tertiary).Objects
		a.tertiaryCard.Refresh()
	}

	a.applyButton.Enable()
}

// GetRecommendation returns the current recommendation.
func (a *AnalysisTab) GetRecommendation() *recommend.Recommendation {
	return a.recommendation
}
