package ui

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/theme"
)

// Run starts the Fyne application and main window.
func Run() error {
	application := app.NewWithID("io.dnsscout.app")
	
	// Apply glass theme
	application.Settings().SetTheme(NewGlassTheme(theme.VariantLight))
	
	w := application.NewWindow("DNS Scout")
	w.Resize(fyne.NewSize(1200, 800))
	w.CenterOnScreen()

	// Create tabs with dependencies
	testsTab := NewTestsTab()
	analysisTab := NewAnalysisTab(testsTab)
	systemTab := NewSystemTab(analysisTab)

	// Build tab content
	tabs := container.NewAppTabs(
		container.NewTabItem("Tests", testsTab.Build()),
		container.NewTabItem("Analysis", analysisTab.Build()),
		container.NewTabItem("System DNS", systemTab.Build()),
	)

	w.SetContent(tabs)
	w.ShowAndRun()
	return nil
}
