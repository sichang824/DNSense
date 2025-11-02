package ui

import (
	"fmt"
	"time"

	"dnsense/internal/config"
	"dnsense/internal/probe"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"
)

// TestsTab manages the DNS testing interface.
type TestsTab struct {
	servers       []probe.DNSServer
	serverList    *widget.List
	resultsTable  *widget.Table
	results       []probe.ServerStats
	progressBar   *widget.ProgressBar
	startButton   *widget.Button
	isRunning     bool
	roundsEntry   *widget.Entry
	timeoutEntry  *widget.Entry
	concurrency   *widget.Entry
}

// NewTestsTab creates the tests tab.
func NewTestsTab() *TestsTab {
	t := &TestsTab{
		servers: loadDefaultServers(),
		results: []probe.ServerStats{},
	}
	return t
}

// Build creates the UI layout.
func (t *TestsTab) Build() fyne.CanvasObject {
	// Left panel: Server list
	leftPanel := t.buildServerPanel()

	// Right panel: Test controls and results
	rightPanel := t.buildTestPanel()

	// Split layout
	split := container.NewHSplit(leftPanel, rightPanel)
	split.SetOffset(0.3)

	return split
}

func (t *TestsTab) buildServerPanel() fyne.CanvasObject {
	// Server list with better layout
	t.serverList = widget.NewList(
		func() int {
			return len(t.servers)
		},
		func() fyne.CanvasObject {
			indicator := NewStatusIndicator("offline")
			nameLabel := widget.NewLabel("Server Name")
			nameLabel.TextStyle = fyne.TextStyle{Bold: true}
			addrLabel := widget.NewLabel("0.0.0.0")
			avgLabel := widget.NewLabel("")
			avgLabel.TextStyle = fyne.TextStyle{Italic: true}
			
			// Use a stable HBox structure to avoid brittle container object indexing
			return container.NewHBox(
				container.NewPadded(indicator),
				container.NewVBox(
					nameLabel,
					addrLabel,
					avgLabel,
				),
			)
		},
		func(id widget.ListItemID, obj fyne.CanvasObject) {
			server := t.servers[id]
			root := obj.(*fyne.Container)
			
			// Get indicator from left padded container (HBox index 0)
			leftPadded := root.Objects[0].(*fyne.Container)
			indicator := leftPadded.Objects[0].(*StatusIndicator)
			
			// Get info container (HBox index 1)
			info := root.Objects[1].(*fyne.Container)
			nameLabel := info.Objects[0].(*widget.Label)
			addrLabel := info.Objects[1].(*widget.Label)
			avgLabel := info.Objects[2].(*widget.Label)
			
			// Update status indicator
			status := "offline"
			avgText := ""
			for _, r := range t.results {
				if r.Server.Address == server.Address {
					if r.SuccessRate >= 0.95 {
						status = "online"
					} else if r.SuccessRate >= 0.5 {
						status = "warning"
					} else {
						status = "error"
					}
					if r.SuccessRate > 0 {
						avgText = fmt.Sprintf("Avg: %.0fms", r.AvgMs)
					}
					break
				}
			}
			
			indicator.SetStatus(status)
			nameLabel.SetText(server.Name)
			addrLabel.SetText(server.Address)
			avgLabel.SetText(avgText)
		},
	)

	// Action buttons
	addBtn := widget.NewButton("Add", func() {
		t.showAddServerDialog()
	})
	removeBtn := widget.NewButton("Remove", func() {
		if len(t.servers) > 0 {
			// Remove last server for now (proper selection tracking to be added)
			t.servers = t.servers[:len(t.servers)-1]
			t.serverList.Refresh()
		}
	})

	buttons := container.NewHBox(addBtn, removeBtn)

	content := container.NewBorder(
		nil,
		buttons,
		nil, nil,
		t.serverList,
	)

	return widget.NewCard("DNS Servers", "", content)
}

func (t *TestsTab) buildTestPanel() fyne.CanvasObject {
	// Test configuration with proper Form widget
	t.roundsEntry = widget.NewEntry()
	t.roundsEntry.SetText("10")
	t.roundsEntry.SetPlaceHolder("10")

	t.timeoutEntry = widget.NewEntry()
	t.timeoutEntry.SetText("2")
	t.timeoutEntry.SetPlaceHolder("2")

	t.concurrency = widget.NewEntry()
	t.concurrency.SetText("4")
	t.concurrency.SetPlaceHolder("4")

	// Use Form widget directly
	configForm := widget.NewForm(
		widget.NewFormItem("Rounds", t.roundsEntry),
		widget.NewFormItem("Timeout (s)", t.timeoutEntry),
		widget.NewFormItem("Concurrency", t.concurrency),
	)

	// Start button
	t.startButton = widget.NewButton("▶ Start Test", func() {
		t.runTest()
	})
	t.startButton.Importance = widget.HighImportance

	// Progress bar
	t.progressBar = widget.NewProgressBar()
	t.progressBar.Hide()

	// Control panel with proper spacing
	controlPanel := container.NewVBox(
		widget.NewCard("Test Configuration", "", configForm),
		container.NewPadded(t.startButton),
		t.progressBar,
	)

	// Results table
	resultsCard := t.buildResultsTable()

	return container.NewBorder(
		controlPanel,
		nil, nil, nil,
		container.NewPadded(resultsCard),
	)
}

func (t *TestsTab) buildResultsTable() fyne.CanvasObject {
	headers := []string{"Server", "Success", "Avg", "P50", "P95", "Jitter"}

	t.resultsTable = widget.NewTable(
		func() (int, int) {
			return len(t.results) + 1, len(headers) // +1 for header row
		},
		func() fyne.CanvasObject {
			label := widget.NewLabel("Template")
			label.Alignment = fyne.TextAlignCenter
			return label
		},
		func(id widget.TableCellID, obj fyne.CanvasObject) {
			label := obj.(*widget.Label)
			
			// Header row
			if id.Row == 0 {
				label.TextStyle = fyne.TextStyle{Bold: true}
				label.Alignment = fyne.TextAlignCenter
				label.SetText(headers[id.Col])
				return
			}

			// Data rows
			if id.Row-1 >= len(t.results) {
				label.SetText("")
				return
			}

			stats := t.results[id.Row-1]
			switch id.Col {
			case 0:
				// Server column - left aligned, two lines
				label.Alignment = fyne.TextAlignLeading
				label.SetText(fmt.Sprintf("%s\n%s", stats.Server.Name, stats.Server.Address))
			case 1:
				// Success - center aligned
				label.Alignment = fyne.TextAlignCenter
				label.SetText(fmt.Sprintf("%.1f%%", stats.SuccessRate*100))
			case 2:
				// Avg - right aligned for numbers
				label.Alignment = fyne.TextAlignTrailing
				label.SetText(fmt.Sprintf("%.1fms", stats.AvgMs))
			case 3:
				label.Alignment = fyne.TextAlignTrailing
				label.SetText(fmt.Sprintf("%.1fms", stats.P50Ms))
			case 4:
				label.Alignment = fyne.TextAlignTrailing
				label.SetText(fmt.Sprintf("%.1fms", stats.P95Ms))
			case 5:
				label.Alignment = fyne.TextAlignTrailing
				label.SetText(fmt.Sprintf("%.1fms", stats.JitterMs))
			}
		},
	)

	// Set column widths for better layout
	t.resultsTable.SetColumnWidth(0, 180)  // Server name + address
	t.resultsTable.SetColumnWidth(1, 90)   // Success
	t.resultsTable.SetColumnWidth(2, 90)   // Avg
	t.resultsTable.SetColumnWidth(3, 90)   // P50
	t.resultsTable.SetColumnWidth(4, 90)   // P95
	t.resultsTable.SetColumnWidth(5, 90)   // Jitter

	return widget.NewCard("Test Results", "", t.resultsTable)
}

func (t *TestsTab) runTest() {
	if t.isRunning {
		return
	}

	if len(t.servers) == 0 {
		return
	}

	t.isRunning = true
	t.startButton.Disable()
	t.progressBar.Show()
	t.progressBar.SetValue(0)

	// Parse parameters
	rounds := 10
	fmt.Sscanf(t.roundsEntry.Text, "%d", &rounds)
	if rounds < 1 {
		rounds = 10
	}

	timeout := 2.0
	fmt.Sscanf(t.timeoutEntry.Text, "%f", &timeout)
	if timeout < 0.5 {
		timeout = 2.0
	}

	// Run test in background
	go func() {
		domains := config.DefaultDomains()
		results := probe.BatchQuery(
			t.servers,
			domains,
			"A",
			time.Duration(timeout*float64(time.Second)),
			rounds,
		)

		// Aggregate results
		statsMap := probe.AggregateByServer(results)
		var statsList []probe.ServerStats
		for _, stats := range statsMap {
			statsList = append(statsList, stats)
		}

		// Update UI
		t.results = statsList
		t.resultsTable.Refresh()
		t.serverList.Refresh()
		t.progressBar.SetValue(1.0)
		
		time.Sleep(500 * time.Millisecond)
		t.progressBar.Hide()
		t.startButton.Enable()
		t.isRunning = false
	}()
}

func (t *TestsTab) showAddServerDialog() {
	// Simple add dialog (to be enhanced)
	addressEntry := widget.NewEntry()
	addressEntry.SetPlaceHolder("1.1.1.1")
	
	nameEntry := widget.NewEntry()
	nameEntry.SetPlaceHolder("Cloudflare")

	// This is a simplified version - proper dialog implementation would use dialog.ShowCustom
	// For now, just add a default server
	t.servers = append(t.servers, probe.DNSServer{
		Address: "1.1.1.1",
		Name:    "New Server",
	})
	t.serverList.Refresh()
}

func loadDefaultServers() []probe.DNSServer {
	addresses := config.DefaultServers()
	names := []string{"Router", "AliDNS", "DNSPod", "Cloudflare", "Google"}
	
	servers := make([]probe.DNSServer, len(addresses))
	for i, addr := range addresses {
		name := "DNS Server"
		if i < len(names) {
			name = names[i]
		}
		servers[i] = probe.DNSServer{
			Address: addr,
			Name:    name,
		}
	}
	return servers
}

// GetResults returns current test results for other tabs.
func (t *TestsTab) GetResults() []probe.ServerStats {
	return t.results
}
