package ui

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"
)

// Run starts the Fyne application and main window.
func Run() error {
	application := app.NewWithID("io.dnsense.app")
	w := application.NewWindow("DnSense")
	w.Resize(fyne.NewSize(960, 640))

	testsTab := container.NewBorder(nil, nil, nil, nil, widget.NewLabel("Tests - Coming soon"))
	suggestionTab := container.NewBorder(nil, nil, nil, nil, widget.NewLabel("Suggestion - Coming soon"))
	systemTab := container.NewBorder(nil, nil, nil, nil, widget.NewLabel("System - Coming soon"))

	w.SetContent(container.NewAppTabs(
		container.NewTabItem("Tests", testsTab),
		container.NewTabItem("Suggestion", suggestionTab),
		container.NewTabItem("System", systemTab),
	))

	w.ShowAndRun()
	return nil
}
