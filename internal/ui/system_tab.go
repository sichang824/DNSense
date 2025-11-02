package ui

import (
	"fmt"
	"runtime"
	"strings"

	"dnsense/internal/systemdns"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"
)

// SystemTab manages system DNS configuration.
type SystemTab struct {
	analysisTab    *AnalysisTab
	servicesList   *widget.List
	services       []ServiceInfo
	applyButton    *widget.Button
	restoreButton  *widget.Button
	snapshotButton *widget.Button
	primaryEntry   *widget.Entry
	secondaryEntry *widget.Entry
	tertiaryEntry  *widget.Entry
}

// ServiceInfo holds network service information.
type ServiceInfo struct {
	Name string
	DNS  []string
}

// NewSystemTab creates the system DNS tab.
func NewSystemTab(analysisTab *AnalysisTab) *SystemTab {
	return &SystemTab{
		analysisTab: analysisTab,
		services:    []ServiceInfo{},
	}
}

// Build creates the UI layout.
func (s *SystemTab) Build() fyne.CanvasObject {
	if runtime.GOOS != "darwin" {
		return container.NewCenter(
			widget.NewLabel("System DNS management is currently only supported on macOS"),
		)
	}

	// Services list
	servicesCard := s.buildServicesCard()

	// DNS configuration
	configCard := s.buildConfigCard()

	// Action buttons
	actionsCard := s.buildActionsCard()

	return container.NewVBox(
		servicesCard,
		configCard,
		actionsCard,
	)
}

func (s *SystemTab) buildServicesCard() fyne.CanvasObject {
	s.servicesList = widget.NewList(
		func() int {
			return len(s.services)
		},
		func() fyne.CanvasObject {
			nameLabel := widget.NewLabel("Service Name")
			nameLabel.TextStyle = fyne.TextStyle{Bold: true}
			dnsLabel := widget.NewLabel("DNS Servers")
			
			return container.NewVBox(
				nameLabel,
				dnsLabel,
			)
		},
		func(id widget.ListItemID, obj fyne.CanvasObject) {
			vbox := obj.(*fyne.Container)
			nameLabel := vbox.Objects[0].(*widget.Label)
			dnsLabel := vbox.Objects[1].(*widget.Label)
			
			service := s.services[id]
			dnsText := "DHCP"
			if len(service.DNS) > 0 {
				dnsText = strings.Join(service.DNS, ", ")
			}
			
			nameLabel.SetText(service.Name)
			dnsLabel.SetText(dnsText)
		},
	)

	refreshBtn := widget.NewButton("🔄 Refresh", func() {
		s.loadServices()
	})

	content := container.NewBorder(
		nil,
		container.NewPadded(refreshBtn),
		nil, nil,
		s.servicesList,
	)

	// Load services on creation
	s.loadServices()

	return widget.NewCard("Network Services", "", content)
}

func (s *SystemTab) buildConfigCard() fyne.CanvasObject {
	s.primaryEntry = widget.NewEntry()
	s.primaryEntry.SetPlaceHolder("1.1.1.1")

	s.secondaryEntry = widget.NewEntry()
	s.secondaryEntry.SetPlaceHolder("8.8.8.8")

	s.tertiaryEntry = widget.NewEntry()
	s.tertiaryEntry.SetPlaceHolder("119.29.29.29")

	loadRecommendationBtn := widget.NewButton("Load from Recommendation", func() {
		s.loadRecommendation()
	})

	form := widget.NewForm(
		widget.NewFormItem("Primary DNS", s.primaryEntry),
		widget.NewFormItem("Secondary DNS", s.secondaryEntry),
		widget.NewFormItem("Tertiary DNS", s.tertiaryEntry),
	)

	content := container.NewVBox(
		form,
		container.NewPadded(loadRecommendationBtn),
	)

	return widget.NewCard("DNS Configuration", "", content)
}

func (s *SystemTab) buildActionsCard() fyne.CanvasObject {
	s.applyButton = widget.NewButton("✓ Apply", func() {
		s.applyDNS()
	})
	s.applyButton.Importance = widget.HighImportance

	s.restoreButton = widget.NewButton("↶ Restore Backup", func() {
		s.restoreSnapshot()
	})

	s.snapshotButton = widget.NewButton("💾 Create Snapshot", func() {
		s.createSnapshot()
	})

	warningLabel := widget.NewLabel("⚠️  Requires Administrator Privileges")
	warningLabel.Importance = widget.WarningImportance
	warningLabel.Alignment = fyne.TextAlignCenter

	// Use GridWithColumns for even button spacing
	buttonGrid := container.NewGridWithColumns(3,
		s.applyButton,
		s.restoreButton,
		s.snapshotButton,
	)

	content := container.NewVBox(
		container.NewPadded(warningLabel),
		buttonGrid,
	)

	return widget.NewCard("Actions", "", content)
}

func (s *SystemTab) loadServices() {
	services, err := systemdns.ListNetworkServices()
	if err != nil {
		s.services = []ServiceInfo{{Name: "Error loading services", DNS: []string{}}}
		s.servicesList.Refresh()
		return
	}

	s.services = make([]ServiceInfo, 0, len(services))
	for _, service := range services {
		dns, _ := systemdns.GetServiceDNS(service)
		s.services = append(s.services, ServiceInfo{
			Name: service,
			DNS:  dns,
		})
	}

	s.servicesList.Refresh()
}

func (s *SystemTab) loadRecommendation() {
	rec := s.analysisTab.GetRecommendation()
	if rec == nil {
		return
	}

	if rec.Primary.Stats.Server.Address != "" {
		s.primaryEntry.SetText(rec.Primary.Stats.Server.Address)
	}
	if rec.Secondary.Stats.Server.Address != "" {
		s.secondaryEntry.SetText(rec.Secondary.Stats.Server.Address)
	}
	if rec.Tertiary.Stats.Server.Address != "" {
		s.tertiaryEntry.SetText(rec.Tertiary.Stats.Server.Address)
	}
}

func (s *SystemTab) applyDNS() {
	if len(s.services) == 0 {
		return
	}

	// Get DNS servers
	servers := []string{}
	if s.primaryEntry.Text != "" {
		servers = append(servers, s.primaryEntry.Text)
	}
	if s.secondaryEntry.Text != "" {
		servers = append(servers, s.secondaryEntry.Text)
	}
	if s.tertiaryEntry.Text != "" {
		servers = append(servers, s.tertiaryEntry.Text)
	}

	if len(servers) == 0 {
		return
	}

	// Apply to first active service (typically Wi-Fi)
	// In production, should allow user to select service
	for _, service := range s.services {
		if service.Name != "" && !strings.Contains(service.Name, "*") {
			err := systemdns.SetNameServers(service.Name, servers)
			if err != nil {
				// Show error dialog in production
				fmt.Printf("Error setting DNS: %v\n", err)
			} else {
				s.loadServices()
			}
			break
		}
	}
}

func (s *SystemTab) createSnapshot() {
	snapshot, err := systemdns.CaptureSnapshot()
	if err != nil {
		fmt.Printf("Error creating snapshot: %v\n", err)
		return
	}

	path := systemdns.DefaultSnapshotPath()
	err = systemdns.SaveSnapshot(snapshot, path)
	if err != nil {
		fmt.Printf("Error saving snapshot: %v\n", err)
		return
	}

	fmt.Printf("Snapshot saved to %s\n", path)
}

func (s *SystemTab) restoreSnapshot() {
	path := systemdns.DefaultSnapshotPath()
	snapshot, err := systemdns.LoadSnapshot(path)
	if err != nil {
		fmt.Printf("Error loading snapshot: %v\n", err)
		return
	}

	err = systemdns.RestoreSnapshot(snapshot)
	if err != nil {
		fmt.Printf("Error restoring snapshot: %v\n", err)
		return
	}

	s.loadServices()
	fmt.Println("Snapshot restored successfully")
}
