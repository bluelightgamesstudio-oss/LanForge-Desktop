// Package gui provides a graphical interface for LanForge using Fyne.
package main

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/widget"

	"github.com/lanforge/lanforge/config"
	"github.com/lanforge/lanforge/proxy"
)

type guiModel struct {
	app        fyne.App
	window     fyne.Window
	config     config.Config
	configPath string

	// Setup widgets
	hostEntry     *widget.Entry
	remotePort    *widget.Entry
	localPort     *widget.Entry
	versionSelect *widget.Select
	customVersion *widget.Entry
	customProto   *widget.Entry
	adapterSelect *widget.Select
	recentList    *widget.List

	// Dashboard widgets
	statusLabel     *widget.Label
	targetLabel     *widget.Label
	versionLabel    *widget.Label
	sessionsLabel   *widget.Label
	packetsLabel    *widget.Label
	bandwidthLabel  *widget.Label
	listenerLabel   *widget.Label
	remoteInfo      *widget.Label
	sessionsList    *widget.List
	logView         *widget.Entry
	logFilter       *widget.Select

	// State
	proxy        *proxy.Proxy
	settings     config.Settings
	snapshot     proxy.Snapshot
	starting     bool
	logOffset    int
	selectedSess int
	interfaces   []proxy.Interface
	recentItems  []config.RecentServer

	// Packet rate
	lastPacketRate time.Time
	lastPacketsIn  uint64
	lastPacketsOut uint64
	packetsPerSec  float64

	// UI containers
	setupContainer     *fyne.Container
	dashboardContainer *fyne.Container
	currentScreen      string // "setup" or "dashboard"
}

type versionOption struct {
	label           string
	version         string
	protocol        int
	auto            bool
	custom          bool
	manualProtocol  bool
}

var versionOptions = []versionOption{
	{label: "1.21.81 (Protocol 800)", version: "1.21.81", protocol: 800, auto: false, custom: false, manualProtocol: false},
	{label: "1.21.80 (Protocol 800)", version: "1.21.80", protocol: 800, auto: false, custom: false, manualProtocol: false},
	{label: "1.21.90 (Protocol 818)", version: "1.21.90", protocol: 818, auto: false, custom: false, manualProtocol: false},
	{label: "1.21.70 (Protocol 795)", version: "1.21.70", protocol: 795, auto: false, custom: false, manualProtocol: false},
	{label: "1.20.80 (Protocol 622)", version: "1.20.80", protocol: 622, auto: false, custom: false, manualProtocol: false},
	{label: "1.26.60 (set protocol manually)", version: "1.26.60", protocol: 0, auto: false, custom: true, manualProtocol: true},
	{label: "Passthrough / Auto-fetch from remote", version: "", protocol: 0, auto: true, custom: false, manualProtocol: false},
	{label: "Custom version / protocol", version: "", protocol: 0, auto: false, custom: true, manualProtocol: false},
}

func main() {
	a := app.NewWithID("com.lanforge.gui")
	w := a.NewWindow("LanForge - Minecraft Bedrock LAN Proxy")
	w.Resize(fyne.NewSize(900, 700))
	w.SetMaster()

	m := &guiModel{
		app:            a,
		window:         w,
		configPath:     configPath(),
		currentScreen:  "setup",
	}
	m.loadConfig()
	m.initUI()
	m.showSetup()

	w.ShowAndRun()
}

func configPath() string {
	// Use current working directory for config
	return "config.json"
}

func (m *guiModel) loadConfig() {
	c, err := config.Load(m.configPath)
	if err != nil {
		c = config.Default()
	}
	m.config = c
	m.recentItems = c.Recent
}

func (m *guiModel) saveConfig() {
	if err := config.Save(m.configPath, m.config); err != nil {
		dialog.ShowError(fmt.Errorf("Failed to save config: %v", err), m.window)
	}
}

func (m *guiModel) initUI() {
	// Setup screen widgets
	m.hostEntry = widget.NewEntry()
	m.hostEntry.SetPlaceHolder("play.example.com")
	m.hostEntry.SetText(m.config.Last.RemoteHost)

	m.remotePort = widget.NewEntry()
	m.remotePort.SetPlaceHolder("19132")
	m.remotePort.SetText(strconv.Itoa(m.config.Last.RemotePort))

	m.localPort = widget.NewEntry()
	m.localPort.SetPlaceHolder("19132")
	m.localPort.SetText(strconv.Itoa(m.config.Last.LocalPort))

	versionLabels := make([]string, len(versionOptions))
	for i, v := range versionOptions {
		versionLabels[i] = v.label
	}
	m.versionSelect = widget.NewSelect(versionLabels, func(s string) {
		m.onVersionChange(s)
	})
	m.versionSelect.SetSelected(versionLabels[m.matchVersion(m.config.Last)])

	m.customVersion = widget.NewEntry()
	m.customVersion.SetPlaceHolder("1.21.81")
	m.customVersion.SetText(m.config.Last.Version)
	m.customVersion.Hide()

	m.customProto = widget.NewEntry()
	m.customProto.SetPlaceHolder("800")
	m.customProto.SetText(strconv.Itoa(m.config.Last.Protocol))
	m.customProto.Hide()

	m.adapterSelect = widget.NewSelect([]string{}, func(s string) {
		// Selection handled
	})
	m.refreshAdapters()

	m.recentList = widget.NewList(
		func() int { return len(m.recentItems) },
		func() fyne.CanvasObject {
			return widget.NewLabel("template")
		},
		func(id widget.ListItemID, o fyne.CanvasObject) {
			if id < len(m.recentItems) {
				r := m.recentItems[id]
				mode := "spoofed"
				if r.AutoFetch {
					mode = "auto"
				}
				o.(*widget.Label).SetText(fmt.Sprintf("%s:%d  [%s/%d • %s]", r.Host, r.Port, r.Version, r.Protocol, mode))
			}
		},
	)
	m.recentList.OnSelected = func(id widget.ListItemID) {
		if id < len(m.recentItems) {
			m.loadRecent(int(id))
		}
	}

	// Dashboard widgets
	m.statusLabel = widget.NewLabel("STOPPED")
	m.statusLabel.TextStyle = fyne.TextStyle{Bold: true}

	m.targetLabel = widget.NewLabel("Target: -")
	m.versionLabel = widget.NewLabel("Version: -")
	m.sessionsLabel = widget.NewLabel("Sessions: 0")
	m.packetsLabel = widget.NewLabel("Packets: 0 in / 0 out")
	m.bandwidthLabel = widget.NewLabel("Bandwidth: 0 B ↓ / 0 B ↑")
	m.listenerLabel = widget.NewLabel("Listener: UDP 0.0.0.0:19132")
	m.remoteInfo = widget.NewLabel("Remote: waiting...")
	m.remoteInfo.Wrapping = fyne.TextWrapWord

	m.sessionsList = widget.NewList(
		func() int { return 0 },
		func() fyne.CanvasObject { return widget.NewLabel("template") },
		func(id widget.ListItemID, o fyne.CanvasObject) {},
	)
	m.sessionsList.Hide()

	m.logView = widget.NewMultiLineEntry()
	m.logView.SetMinRowsVisible(15)
	m.logView.Disable()

	m.logFilter = widget.NewSelect([]string{"All", "Info", "Warn", "Error"}, func(s string) {
		m.refreshLog()
	})
	m.logFilter.SetSelected("All")
}

func (m *guiModel) refreshAdapters() {
	m.interfaces = []proxy.Interface{{Name: "All adapters / automatic", IP: ""}}
	if list, err := proxy.Interfaces(); err == nil {
		m.interfaces = append(m.interfaces, list...)
	}
	adapterLabels := make([]string, len(m.interfaces))
	for i, iface := range m.interfaces {
		label := iface.Name
		if iface.IP != "" {
			label += " (" + iface.IP + ")"
		}
		adapterLabels[i] = label
	}
	m.adapterSelect.Options = adapterLabels
	m.adapterSelect.Refresh()

	// Restore selection
	for i, iface := range m.interfaces {
		if m.config.Last.InterfaceIP != "" && iface.IP == m.config.Last.InterfaceIP {
			m.adapterSelect.SetSelectedIndex(i)
			break
		}
	}
}

func (m *guiModel) onVersionChange(label string) {
	if m.customVersion == nil || m.customProto == nil {
		return
	}
	for _, v := range versionOptions {
		if v.label == label {
			if v.custom {
				m.customVersion.Show()
				m.customProto.Show()
				if v.manualProtocol {
					m.customProto.SetText("")
				} else if v.protocol > 0 {
					m.customProto.SetText(strconv.Itoa(v.protocol))
				}
			} else {
				m.customVersion.Hide()
				m.customProto.Hide()
			}
			m.customVersion.Refresh()
			m.customProto.Refresh()
			break
		}
	}
}

func (m *guiModel) matchVersion(s config.Settings) int {
	if s.AutoFetch {
		for i, v := range versionOptions {
			if v.auto {
				return i
			}
		}
	}
	for i, v := range versionOptions {
		if !v.custom && !v.auto && v.version == s.Version && v.protocol == s.Protocol {
			return i
		}
	}
	return len(versionOptions) - 1
}

func (m *guiModel) loadRecent(index int) {
	if index < 0 || index >= len(m.recentItems) {
		return
	}
	r := m.recentItems[index]
	m.hostEntry.SetText(r.Host)
	m.remotePort.SetText(strconv.Itoa(r.Port))
	if r.LocalPort != 0 {
		m.localPort.SetText(strconv.Itoa(r.LocalPort))
	}
	m.customVersion.SetText(r.Version)
	m.customProto.SetText(strconv.Itoa(r.Protocol))
	m.versionSelect.SetSelected(versionOptions[m.matchVersion(config.Settings{Version: r.Version, Protocol: r.Protocol, AutoFetch: r.AutoFetch})].label)
	m.onVersionChange(m.versionSelect.Selected)
}

func (m *guiModel) canStart() bool {
	host := strings.TrimSpace(m.hostEntry.Text)
	if host == "" {
		return false
	}
	if _, err := strconv.Atoi(strings.TrimSpace(m.remotePort.Text)); err != nil {
		return false
	}
	if _, err := strconv.Atoi(strings.TrimSpace(m.localPort.Text)); err != nil {
		return false
	}
	// Check version
	for _, v := range versionOptions {
		if v.label == m.versionSelect.Selected {
			if v.custom {
				ver := strings.TrimSpace(m.customVersion.Text)
				proto := strings.TrimSpace(m.customProto.Text)
				if ver == "" || proto == "" {
					return false
				}
				if _, err := strconv.Atoi(proto); err != nil {
					return false
				}
			}
			break
		}
	}
	return true
}

func (m *guiModel) formSettings() (config.Settings, error) {
	s := m.config.Last
	s.RemoteHost = strings.TrimSpace(m.hostEntry.Text)
	if s.RemoteHost == "" {
		return s, fmt.Errorf("Enter a remote server IP or domain")
	}
	var err error
	if s.RemotePort, err = strconv.Atoi(strings.TrimSpace(m.remotePort.Text)); err != nil {
		return s, fmt.Errorf("Remote port: %v", err)
	}
	if s.LocalPort, err = strconv.Atoi(strings.TrimSpace(m.localPort.Text)); err != nil {
		return s, fmt.Errorf("Local bind port: %v", err)
	}

	for _, v := range versionOptions {
		if v.label == m.versionSelect.Selected {
			s.AutoFetch = v.auto
			if v.auto {
				s.Version, s.Protocol = config.DefaultVersion, config.DefaultProtocol
			} else {
				s.Version = strings.TrimSpace(m.customVersion.Text)
				if s.Version == "" {
					return s, fmt.Errorf("Enter an advertised version")
				}
				s.Protocol, err = strconv.Atoi(strings.TrimSpace(m.customProto.Text))
				if err != nil || s.Protocol < 1 || s.Protocol > 65535 {
					return s, fmt.Errorf("Enter a valid custom protocol (1-65535)")
				}
			}
			break
		}
	}

	if len(m.interfaces) > 0 && m.adapterSelect.SelectedIndex() >= 0 {
		selected := m.interfaces[m.adapterSelect.SelectedIndex()]
		s.InterfaceName, s.InterfaceIP = selected.Name, selected.IP
		if selected.IP == "" {
			s.InterfaceName = ""
		}
	}
	return s, nil
}

func (m *guiModel) showSetup() {
	m.currentScreen = "setup"

	startBtn := widget.NewButton("▶ START LAN PROXY", func() {
		if m.canStart() {
			m.beginStart()
		} else {
			dialog.ShowInformation("Missing Fields", "Please fill all required fields", m.window)
		}
	})
	startBtn.Importance = widget.HighImportance
	startBtn.Resize(fyne.NewSize(200, 50))

	refreshBtn := widget.NewButton("🔄 Refresh Adapters", func() {
		m.refreshAdapters()
	})

	form := &widget.Form{
		Items: []*widget.FormItem{
			{Text: "Remote Server IP / Domain", Widget: m.hostEntry, HintText: "play.example.com"},
			{Text: "Remote Port", Widget: m.remotePort, HintText: "19132"},
			{Text: "Local Bind Port", Widget: m.localPort, HintText: "19132"},
			{Text: "Version & Protocol", Widget: container.NewVBox(
				m.versionSelect,
				m.customVersion,
				m.customProto,
			)},
			{Text: "Network Adapter (for upstream)", Widget: m.adapterSelect},
			{Text: "Recent Servers", Widget: container.NewBorder(
				nil, nil, nil, refreshBtn,
				container.NewVScroll(m.recentList),
			)},
		},
		OnSubmit: func() {
			if m.canStart() {
				m.beginStart()
			}
		},
	}

	m.setupContainer = container.NewBorder(
		widget.NewLabelWithStyle("◆ LANFORGE — Minecraft Bedrock LAN Proxy", fyne.TextAlignCenter, fyne.TextStyle{Bold: true}),
		container.NewVBox(
			widget.NewSeparator(),
			startBtn,
		),
		nil, nil,
		container.NewScroll(form),
	)

	m.window.SetContent(m.setupContainer)
}

func (m *guiModel) showDashboard() {
	m.currentScreen = "dashboard"

	stopBtn := widget.NewButton("⏹ STOP", func() { m.stopProxy() })
	stopBtn.Importance = widget.DangerImportance

	restartBtn := widget.NewButton("⟳ RESTART", func() { m.restartProxy() })
	restartBtn.Importance = widget.HighImportance

	settingsBtn := widget.NewButton("⚙ SETTINGS", func() { m.backToSetup() })
	settingsBtn.Importance = widget.MediumImportance

	actionBar := container.NewHBox(
		layout.NewSpacer(),
		stopBtn,
		restartBtn,
		settingsBtn,
		layout.NewSpacer(),
	)

	// Status row
	statusRow := container.NewHBox(
		widget.NewLabelWithStyle("◆ LANFORGE", fyne.TextAlignLeading, fyne.TextStyle{Bold: true}),
		layout.NewSpacer(),
		m.statusLabel,
		widget.NewLabel("uptime: 0s"),
	)

	// Metric cards
	cards := container.NewGridWithColumns(3,
		m.makeCard("TARGET SERVER", m.targetLabel),
		m.makeCard("ADVERTISED VERSION", m.versionLabel),
		m.makeCard("ACTIVE SESSIONS", m.sessionsLabel),
		m.makeCard("PACKETS", m.packetsLabel),
		m.makeCard("BANDWIDTH", m.bandwidthLabel),
		m.makeCard("LOCAL LISTENER", m.listenerLabel),
	)

	// Remote info panel
	remotePanel := widget.NewCard("REMOTE SERVER INFO", "", container.NewVScroll(m.remoteInfo))

	// Sessions panel
	sessionsCard := widget.NewCard("ACTIVE SESSIONS", "Tab to select, Enter for details", container.NewVScroll(m.sessionsList))
	sessionsCard.Hide()

	// Log panel
	logCard := widget.NewCard("LIVE LOG", "", container.NewBorder(
		container.NewHBox(
			widget.NewLabel("Filter:"),
			m.logFilter,
			layout.NewSpacer(),
		),
		nil, nil, nil,
		container.NewVScroll(m.logView),
	))

	m.dashboardContainer = container.NewBorder(
		container.NewVBox(statusRow, widget.NewSeparator()),
		container.NewVBox(widget.NewSeparator(), actionBar),
		nil, nil,
		container.NewVScroll(container.NewVBox(
			cards,
			widget.NewSeparator(),
			remotePanel,
			widget.NewSeparator(),
			sessionsCard,
			widget.NewSeparator(),
			logCard,
		)),
	)

	m.window.SetContent(m.dashboardContainer)

	// Start update ticker
	go m.updateLoop()
}

func (m *guiModel) makeCard(title string, content *widget.Label) fyne.CanvasObject {
	return widget.NewCard(title, "", content)
}

func (m *guiModel) beginStart() {
	s, err := m.formSettings()
	if err != nil {
		dialog.ShowError(err, m.window)
		return
	}
	m.settings = s
	m.config.Last = s
	m.config.Remember(s, time.Now().Unix())
	m.saveConfig()

	m.starting = true
	m.statusLabel.SetText("STARTING...")
	m.statusLabel.Refresh()

	go func() {
		p, err := proxy.Start(s)
		if err != nil {
			m.app.SendNotification(&fyne.Notification{Title: "Error", Content: err.Error()})
			m.starting = false
			m.statusLabel.SetText("ERROR")
			m.statusLabel.Refresh()
			return
		}
		m.proxy = p
		m.app.SendNotification(&fyne.Notification{Title: "Started", Content: "Proxy is running"})
		m.starting = false
		m.showDashboard()
	}()
}

func (m *guiModel) stopProxy() {
	if m.proxy != nil {
		m.proxy.Stop()
		m.proxy = nil
	}
	m.snapshot = proxy.Snapshot{}
	m.updateDashboardUI()
}

func (m *guiModel) restartProxy() {
	if m.proxy != nil {
		m.proxy.Stop()
	}
	m.beginRestart()
}

func (m *guiModel) beginRestart() {
	m.starting = true
	m.statusLabel.SetText("RESTARTING...")
	m.statusLabel.Refresh()

	go func() {
		p, err := proxy.Start(m.settings)
		if err != nil {
			m.app.SendNotification(&fyne.Notification{Title: "Error", Content: err.Error()})
			m.starting = false
			m.statusLabel.SetText("ERROR")
			m.statusLabel.Refresh()
			return
		}
		m.proxy = p
		m.app.SendNotification(&fyne.Notification{Title: "Restarted", Content: "Proxy restarted"})
		m.starting = false
	}()
}

func (m *guiModel) backToSetup() {
	if m.proxy != nil {
		m.proxy.Stop()
		m.proxy = nil
	}
	m.showSetup()
}

func (m *guiModel) updateLoop() {
	ticker := time.NewTicker(250 * time.Millisecond)
	defer ticker.Stop()

	for range ticker.C {
		if m.proxy == nil {
			continue
		}
		m.snapshot = m.proxy.Snapshot()
		m.updatePacketRate()
		m.updateDashboardUI()
		if m.window != nil && m.window.Canvas() != nil {
			m.window.Canvas().Refresh(m.window.Canvas().Content())
		}
	}
}

func (m *guiModel) updatePacketRate() {
	now := time.Now()
	elapsed := now.Sub(m.lastPacketRate).Seconds()
	if elapsed >= 1.0 {
		inRate := float64(m.snapshot.PacketsIn-m.lastPacketsIn) / elapsed
		outRate := float64(m.snapshot.PacketsOut-m.lastPacketsOut) / elapsed
		m.packetsPerSec = inRate + outRate
		m.lastPacketRate = now
		m.lastPacketsIn = m.snapshot.PacketsIn
		m.lastPacketsOut = m.snapshot.PacketsOut
	}
}

func (m *guiModel) updateDashboardUI() {
	if m.currentScreen != "dashboard" {
		return
	}

	s := m.snapshot

	status := "STOPPED"
	if m.starting {
		status = "STARTING"
	} else if s.Running {
		if s.RemoteSeen {
			status = "ACTIVE / LISTENING"
		} else {
			status = "LISTENING"
		}
	}
	m.statusLabel.SetText("● " + status)
	m.statusLabel.Refresh()

	auto := "spoofed"
	if s.AutoFetch {
		auto = "auto/passthrough"
	}
	remoteStatus := "waiting for remote..."
	if s.RemoteSeen {
		remoteStatus = "remote MOTD online ✓"
	}

	m.targetLabel.SetText(s.Target)
	m.targetLabel.Refresh()

	m.versionLabel.SetText(fmt.Sprintf("%s  •  proto %d\n%s  •  %s", s.Version, s.Protocol, auto, remoteStatus))
	m.versionLabel.Refresh()

	m.sessionsLabel.SetText(fmt.Sprintf("%d  •  idle timeout 30s", s.Sessions))
	m.sessionsLabel.Refresh()

	m.packetsLabel.SetText(fmt.Sprintf("In: %s  Out: %s\nRate: %.1f pkt/s", formatCount(s.PacketsIn), formatCount(s.PacketsOut), m.packetsPerSec))
	m.packetsLabel.Refresh()

	m.bandwidthLabel.SetText(fmt.Sprintf("↓ %s  ↑ %s", formatBytes(s.BytesIn), formatBytes(s.BytesOut)))
	m.bandwidthLabel.Refresh()

	m.listenerLabel.SetText(fmt.Sprintf("UDP 0.0.0.0:%d\nadapter: %s", s.ListenPort, s.Interface))
	m.listenerLabel.Refresh()

	// Remote server info
	if s.RemoteSeen {
		remoteText := fmt.Sprintf("MOTD: %s\n", s.RemoteMOTD)
		if s.RemoteSubMOTD != "" {
			remoteText += fmt.Sprintf("Sub-MOTD: %s\n", s.RemoteSubMOTD)
		}
		remoteText += fmt.Sprintf("Players: %d / %d\n", s.RemotePlayers, s.RemoteMaxPlayers)
		remoteText += fmt.Sprintf("Game Mode: %s (ID: %d)\n", s.RemoteGameMode, s.RemoteGameModeID)
		remoteText += fmt.Sprintf("Version: %s (proto %d)\n", s.RemoteVersion, s.RemoteProtocol)
		remoteText += fmt.Sprintf("Server ID: %d", s.RemoteServerID)
		m.remoteInfo.SetText(remoteText)
	} else {
		m.remoteInfo.SetText("Waiting for remote server response...")
	}
	m.remoteInfo.Refresh()

	// Sessions
	m.updateSessionsList()

	// Logs
	m.refreshLog()
}

func (m *guiModel) updateSessionsList() {
	if m.proxy == nil {
		m.sessionsList.Hide()
		return
	}
	keys := m.proxy.SessionKeys()
	if len(keys) == 0 {
		m.sessionsList.Hide()
		return
	}
	m.sessionsList.Length = func() int { return len(keys) }
	m.sessionsList.UpdateItem = func(id widget.ListItemID, o fyne.CanvasObject) {
		if id < len(keys) {
			if detail, ok := m.proxy.SessionDetail(keys[id]); ok {
				o.(*widget.Label).SetText(fmt.Sprintf("%s  →  %s", detail, ""))
			}
		}
	}
	m.sessionsList.Refresh()
	m.sessionsList.Show()
}

func (m *guiModel) refreshLog() {
	if m.proxy == nil {
		return
	}
	filter := m.logFilter.Selected
	var lines []string
	for _, entry := range m.snapshot.Logs {
		if filter != "All" && strings.ToLower(entry.Level) != strings.ToLower(filter) {
			continue
		}
		level := strings.ToUpper(entry.Level)
		lines = append(lines, fmt.Sprintf("%s  %-5s  %s", entry.Time.Format("15:04:05"), level, entry.Message))
	}
	m.logView.SetText(strings.Join(lines, "\n"))
	m.logView.CursorRow = len(lines) - 1
	m.logView.Refresh()
}

func formatCount(n uint64) string {
	if n >= 1_000_000 {
		return fmt.Sprintf("%.2fM", float64(n)/1_000_000)
	}
	if n >= 1_000 {
		return fmt.Sprintf("%.1fk", float64(n)/1_000)
	}
	return fmt.Sprint(n)
}

func formatBytes(n uint64) string {
	const unit = 1024
	if n < unit {
		return fmt.Sprintf("%d B", n)
	}
	div, exp := uint64(unit), 0
	for x := n / unit; x >= unit; x /= unit {
		div *= unit
		exp++
	}
	return fmt.Sprintf("%.1f %ciB", float64(n)/float64(div), "KMGTPE"[exp])
}