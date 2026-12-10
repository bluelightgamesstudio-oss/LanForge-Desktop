// Package tui contains the Bubble Tea setup form and live proxy dashboard.
package tui

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/charmbracelet/bubbles/textinput"
	"github.com/charmbracelet/bubbles/viewport"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/lanforge/lanforge/config"
	"github.com/lanforge/lanforge/proxy"
)

// Theme holds the color palette for the TUI
type Theme struct {
	Name        string
	Primary     lipgloss.Color
	Secondary   lipgloss.Color
	Success     lipgloss.Color
	Warning     lipgloss.Color
	Error       lipgloss.Color
	Muted       lipgloss.Color
	Background  lipgloss.Color
	Surface     lipgloss.Color
	Border      lipgloss.Color
	BorderFocus lipgloss.Color
	Text        lipgloss.Color
	TextMuted   lipgloss.Color
}

var themes = map[string]Theme{
	"default": {
		Name:        "Default (Cyan)",
		Primary:     lipgloss.Color("51"),
		Secondary:   lipgloss.Color("141"),
		Success:     lipgloss.Color("46"),
		Warning:     lipgloss.Color("220"),
		Error:       lipgloss.Color("196"),
		Muted:       lipgloss.Color("244"),
		Background:  lipgloss.Color("234"),
		Surface:     lipgloss.Color("236"),
		Border:      lipgloss.Color("238"),
		BorderFocus: lipgloss.Color("51"),
		Text:        lipgloss.Color("255"),
		TextMuted:   lipgloss.Color("250"),
	},
	"green": {
		Name:        "Matrix Green",
		Primary:     lipgloss.Color("46"),
		Secondary:   lipgloss.Color("40"),
		Success:     lipgloss.Color("82"),
		Warning:     lipgloss.Color("220"),
		Error:       lipgloss.Color("196"),
		Muted:       lipgloss.Color("240"),
		Background:  lipgloss.Color("232"),
		Surface:     lipgloss.Color("234"),
		Border:      lipgloss.Color("236"),
		BorderFocus: lipgloss.Color("46"),
		Text:        lipgloss.Color("194"),
		TextMuted:   lipgloss.Color("106"),
	},
	"amber": {
		Name:        "Amber Terminal",
		Primary:     lipgloss.Color("214"),
		Secondary:   lipgloss.Color("178"),
		Success:     lipgloss.Color("154"),
		Warning:     lipgloss.Color("226"),
		Error:       lipgloss.Color("196"),
		Muted:       lipgloss.Color("244"),
		Background:  lipgloss.Color("232"),
		Surface:     lipgloss.Color("234"),
		Border:      lipgloss.Color("236"),
		BorderFocus: lipgloss.Color("214"),
		Text:        lipgloss.Color("229"),
		TextMuted:   lipgloss.Color("180"),
	},
	"rose": {
		Name:        "Rose Pine",
		Primary:     lipgloss.Color("168"),
		Secondary:   lipgloss.Color("139"),
		Success:     lipgloss.Color("114"),
		Warning:     lipgloss.Color("215"),
		Error:       lipgloss.Color("167"),
		Muted:       lipgloss.Color("244"),
		Background:  lipgloss.Color("235"),
		Surface:     lipgloss.Color("237"),
		Border:      lipgloss.Color("239"),
		BorderFocus: lipgloss.Color("168"),
		Text:        lipgloss.Color("223"),
		TextMuted:   lipgloss.Color("152"),
	},
	"dracula": {
		Name:        "Dracula",
		Primary:     lipgloss.Color("141"),
		Secondary:   lipgloss.Color("189"),
		Success:     lipgloss.Color("84"),
		Warning:     lipgloss.Color("220"),
		Error:       lipgloss.Color("203"),
		Muted:       lipgloss.Color("62"),
		Background:  lipgloss.Color("234"),
		Surface:     lipgloss.Color("235"),
		Border:      lipgloss.Color("62"),
		BorderFocus: lipgloss.Color("141"),
		Text:        lipgloss.Color("255"),
		TextMuted:   lipgloss.Color("109"),
	},
}

type screen int

const (
	setupScreen screen = iota
	dashboardScreen
	sessionDetailScreen
)

const (
	focusHost = iota
	focusRemotePort
	focusLocalPort
	focusVersion
	focusCustomVersion
	focusCustomProtocol
	focusInterface
	focusRecent
	focusStart
	focusCount
)

type versionOption struct {
	label           string
	version         string
	protocol        int
	auto            bool
	custom          bool
	manualProtocol  bool
}

var versionOptions = []versionOption{
	{label: "1.21.81 (Protocol 800)", version: "1.21.81", protocol: 800},
	{label: "1.21.80 (Protocol 800)", version: "1.21.80", protocol: 800},
	{label: "1.21.90 (Protocol 818)", version: "1.21.90", protocol: 818},
	{label: "1.21.70 (Protocol 795)", version: "1.21.70", protocol: 795},
	{label: "1.20.80 (Protocol 622)", version: "1.20.80", protocol: 622},
	{label: "1.26.60 (set protocol manually)", version: "1.26.60", custom: true, manualProtocol: true},
	{label: "Passthrough / Auto-fetch from remote", auto: true},
	{label: "Custom version / protocol", custom: true},
}

type proxyStartedMsg struct {
	proxy    *proxy.Proxy
	settings config.Settings
	err      error
}

type tickMsg time.Time

// Model is the root Bubble Tea model.
type Model struct {
	config       config.Config
	configPath   string
	screen       screen
	width        int
	height       int
	focus        int
	notice       string
	noticeLevel  string

	hostInput    textinput.Model
	remoteInput  textinput.Model
	localInput   textinput.Model
	versionInput textinput.Model
	protoInput   textinput.Model

	versionIndex   int
	interfaceIndex int
	recentIndex    int
	interfaces     []proxy.Interface

	proxy     *proxy.Proxy
	snapshot  proxy.Snapshot
	settings  config.Settings
	starting  bool
	logOffset int
	logFilter string
	logVP     viewport.Model
	selectedSessionKey string
	sessionDetailVP viewport.Model

	// Packet rate tracking
	lastPacketRate time.Time
	lastPacketsIn  uint64
	lastPacketsOut uint64
	packetsPerSec  float64

	// Theme support
	currentTheme string
	theme        Theme

	// Action bar
	actionBarFocus int
	showActionBar  bool
}

// New creates a model populated from the saved configuration.
func New(c config.Config, configPath string) *Model {
	c.Normalize()
	m := &Model{
		config:        c,
		configPath:    configPath,
		screen:        setupScreen,
		width:         100,
		height:        32,
		currentTheme:  "default",
		theme:         themes["default"],
		showActionBar: true,
	}
	m.hostInput = makeInput("play.example.com", c.Last.RemoteHost, 45)
	m.remoteInput = makeInput("19132", strconv.Itoa(c.Last.RemotePort), 12)
	m.localInput = makeInput("19132", strconv.Itoa(c.Last.LocalPort), 12)
	m.versionInput = makeInput("1.21.81", c.Last.Version, 24)
	m.protoInput = makeInput("800", strconv.Itoa(c.Last.Protocol), 12)

	m.interfaces = append(m.interfaces, proxy.Interface{Name: "All adapters / automatic", IP: ""})
	if list, err := proxy.Interfaces(); err == nil {
		m.interfaces = append(m.interfaces, list...)
	} else {
		m.setNotice("Adapter discovery: "+err.Error(), "warn")
	}
	for i, iface := range m.interfaces {
		if c.Last.InterfaceIP != "" && iface.IP == c.Last.InterfaceIP && (c.Last.InterfaceName == "" || iface.Name == c.Last.InterfaceName) {
			m.interfaceIndex = i
			break
		}
	}
	m.selectVersion(m.matchVersion(c.Last))
	m.focus = focusHost
	m.updateFocus()
	m.logVP = viewport.New(80, 20)
	m.sessionDetailVP = viewport.New(60, 20)
	return m
}

// SetNotice displays a non-fatal setup message.
func (m *Model) SetNotice(s string) { m.setNotice(s, "info") }

func (m *Model) setNotice(s, level string) {
	m.notice = s
	m.noticeLevel = level
}

// Init implements tea.Model.
func (m *Model) Init() tea.Cmd {
	return tea.Batch(textinput.Blink, tickCmd())
}

// Update implements tea.Model.
func (m *Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width, m.height = msg.Width, msg.Height
		m.resizeInputs()
		m.logVP.Width = max(20, m.width-6)
		m.logVP.Height = max(5, m.height-24)
		m.sessionDetailVP.Width = max(40, m.width-10)
		m.sessionDetailVP.Height = max(10, m.height-10)
		return m, nil
	case tea.KeyMsg:
		if msg.String() == "ctrl+c" {
			if m.proxy != nil {
				m.proxy.Stop()
			}
			return m, tea.Quit
		}
		switch m.screen {
		case setupScreen:
			return m.updateSetup(msg)
		case dashboardScreen:
			return m.updateDashboard(msg)
		case sessionDetailScreen:
			return m.updateSessionDetail(msg)
		}
	case proxyStartedMsg:
		m.starting = false
		if msg.proxy != nil && m.screen == setupScreen {
			msg.proxy.Stop()
			return m, nil
		}
		if msg.err != nil {
			m.screen = setupScreen
			m.setNotice("Could not start: "+msg.err.Error(), "error")
			return m, nil
		}
		m.proxy, m.settings = msg.proxy, msg.settings
		m.snapshot = m.proxy.Snapshot()
		m.logOffset = 0
		m.lastPacketRate = time.Now()
		m.lastPacketsIn = m.snapshot.PacketsIn
		m.lastPacketsOut = m.snapshot.PacketsOut
		return m, nil
	case tickMsg:
		if m.screen != dashboardScreen && m.screen != sessionDetailScreen {
			return m, tickCmd()
		}
		if m.proxy != nil {
			m.snapshot = m.proxy.Snapshot()
			m.updatePacketRate()
		}
		m.logVP.SetContent(m.filteredLogContent())
		return m, tickCmd()
	}
	return m, nil
}

func (m *Model) updatePacketRate() {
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

func (m *Model) filteredLogContent() string {
	var lines []string
	for _, entry := range m.snapshot.Logs {
		if m.logFilter != "all" && entry.Level != m.logFilter {
			continue
		}
		levelStyle := mutedStyle
		switch entry.Level {
		case "info":
			levelStyle = lipgloss.NewStyle().Foreground(cyan)
		case "warn":
			levelStyle = lipgloss.NewStyle().Foreground(yellow)
		case "error":
			levelStyle = lipgloss.NewStyle().Foreground(red)
		}
		line := fmt.Sprintf("%s  %s  %s",
			mutedStyle.Render(entry.Time.Format("15:04:05.000")),
			levelStyle.Render(fmt.Sprintf("%-5s", strings.ToUpper(entry.Level))),
			entry.Message)
		lines = append(lines, truncate(line, m.logVP.Width-2))
	}
	if len(lines) == 0 {
		return mutedStyle.Render("  No logs matching filter: " + m.logFilter)
	}
	return strings.Join(lines, "\n")
}

func (m *Model) updateSetup(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	// Let text inputs handle their own keys when focused
	if m.focus == focusHost || m.focus == focusRemotePort || m.focus == focusLocalPort ||
		m.focus == focusCustomVersion || m.focus == focusCustomProtocol {
		var cmd tea.Cmd
		switch m.focus {
		case focusHost:
			m.hostInput, cmd = m.hostInput.Update(msg)
		case focusRemotePort:
			m.remoteInput, cmd = m.remoteInput.Update(msg)
		case focusLocalPort:
			m.localInput, cmd = m.localInput.Update(msg)
		case focusCustomVersion:
			if versionOptions[m.versionIndex].custom {
				m.versionInput, cmd = m.versionInput.Update(msg)
			}
		case focusCustomProtocol:
			if versionOptions[m.versionIndex].custom {
				m.protoInput, cmd = m.protoInput.Update(msg)
			}
		}
		// Enter in text input = next field
		if msg.String() == "enter" {
			m.moveFocus(1)
			return m, cmd
		}
		return m, cmd
	}

	switch msg.String() {
	case "tab":
		m.moveFocus(1)
		return m, nil
	case "shift+tab":
		m.moveFocus(-1)
		return m, nil
	case "enter":
		if m.focus == focusStart {
			if m.canStart() {
				return m.beginStart()
			}
			m.setNotice("Fill all required fields first", "warn")
			return m, nil
		}
		if m.focus == focusRecent && len(m.config.Recent) > 0 {
			m.loadRecent(m.recentIndex)
			return m, nil
		}
		return m, nil
	case "up":
		switch m.focus {
		case focusVersion:
			m.selectVersion((m.versionIndex - 1 + len(versionOptions)) % len(versionOptions))
		case focusInterface:
			if m.interfaceIndex > 0 {
				m.interfaceIndex--
			}
		case focusRecent:
			if m.recentIndex > 0 {
				m.recentIndex--
			}
		default:
			m.moveFocus(-1)
		}
		return m, nil
	case "down":
		switch m.focus {
		case focusVersion:
			m.selectVersion((m.versionIndex + 1) % len(versionOptions))
		case focusInterface:
			if m.interfaceIndex < len(m.interfaces)-1 {
				m.interfaceIndex++
			}
		case focusRecent:
			if m.recentIndex < len(m.config.Recent)-1 {
				m.recentIndex++
			}
		default:
			m.moveFocus(1)
		}
		return m, nil
	case "left", "right":
		if m.focus == focusVersion {
			delta := -1
			if msg.String() == "right" {
				delta = 1
			}
			m.selectVersion((m.versionIndex + delta + len(versionOptions)) % len(versionOptions))
		}
		return m, nil
	case "f5":
		if m.canStart() {
			return m.beginStart()
		}
		m.setNotice("Fill all required fields first", "warn")
		return m, nil
	case "f2":
		m.refreshInterfaces()
		return m, nil
	case "f1":
		m.setNotice("Tab: next field  •  Shift+Tab: previous  •  ↑↓: select  •  ←→: cycle version  •  Enter: start/load  •  F5: start  •  F2: refresh  •  F1: help", "info")
		return m, nil
	}
	return m, nil
}

func (m *Model) updateDashboard(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "esc", "q":
		if m.proxy != nil {
			m.proxy.Stop()
		}
		m.proxy = nil
		m.screen = setupScreen
		m.starting = false
		m.setNotice("Proxy stopped. Settings are ready to edit.", "info")
		return m, nil
	case "s":
		if m.proxy != nil && m.snapshot.Running {
			m.proxy.Stop()
			m.snapshot = m.proxy.Snapshot()
			m.setNotice("Proxy stopped. Press R to restart.", "warn")
		}
		return m, nil
	case "r":
		if !m.starting {
			if m.proxy != nil {
				m.proxy.Stop()
			}
			return m.beginRestart()
		}
	case "t":
		m.cycleTheme()
		m.setNotice("Theme: "+m.theme.Name, "info")
		return m, nil
	case "up", "pgup":
		m.logOffset += 3
		if m.logOffset > len(m.snapshot.Logs) {
			m.logOffset = len(m.snapshot.Logs)
		}
		m.logVP.SetContent(m.filteredLogContent())
		return m, nil
	case "down", "pgdown":
		m.logOffset -= 3
		if m.logOffset < 0 {
			m.logOffset = 0
		}
		m.logVP.SetContent(m.filteredLogContent())
		return m, nil
	case "end":
		m.logOffset = 0
		m.logVP.SetContent(m.filteredLogContent())
		return m, nil
	case "f1", "f2", "f3", "f4":
		filters := map[string]string{"f1": "all", "f2": "info", "f3": "warn", "f4": "error"}
		if f, ok := filters[msg.String()]; ok {
			m.logFilter = f
			m.logOffset = 0
			m.logVP.SetContent(m.filteredLogContent())
			m.setNotice("Log filter: "+f, "info")
		}
		return m, nil
	case "tab":
		m.cycleSessionSelection(1)
		return m, nil
	case "shift+tab":
		m.cycleSessionSelection(-1)
		return m, nil
	case "left":
		if m.actionBarFocus > 0 {
			m.actionBarFocus--
		}
		return m, nil
	case "right":
		if m.actionBarFocus < 3 {
			m.actionBarFocus++
		}
		return m, nil
	case "enter":
		if m.showActionBar {
			return m.handleActionBarEnter()
		}
		if m.selectedSessionKey != "" {
			m.screen = sessionDetailScreen
			m.sessionDetailVP.SetContent(m.sessionDetailContent(m.selectedSessionKey))
			return m, nil
		}
	}
	return m, nil
}

func (m *Model) updateSessionDetail(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "esc", "q", "enter":
		m.screen = dashboardScreen
		m.selectedSessionKey = ""
		return m, nil
	case "up", "pgup":
		m.sessionDetailVP.ScrollUp(3)
	case "down", "pgdown":
		m.sessionDetailVP.ScrollDown(3)
	}
	return m, nil
}

func (m *Model) cycleSessionSelection(delta int) {
	sessions := m.sessionKeys()
	if len(sessions) == 0 {
		return
	}
	idx := 0
	for i, k := range sessions {
		if k == m.selectedSessionKey {
			idx = i
			break
		}
	}
	idx = (idx + delta + len(sessions)) % len(sessions)
	m.selectedSessionKey = sessions[idx]
}

func (m *Model) sessionDetailContent(key string) string {
	if m.proxy == nil {
		return "Proxy not running"
	}
	detail, ok := m.proxy.SessionDetail(key)
	if !ok {
		return "Session not found"
	}
	var b strings.Builder
	b.WriteString(titleStyle.Render("SESSION DETAIL"))
	b.WriteString("\n\n")
	b.WriteString(detail)
	b.WriteString("\n")
	b.WriteString(mutedStyle.Render("Press Esc/Enter to return  •  ↑↓/PgUp/PgDn to scroll"))
	return b.String()
}

func (m *Model) sessionKeys() []string {
	if m.proxy == nil {
		return nil
	}
	return m.proxy.SessionKeys()
}

func (m *Model) beginStart() (tea.Model, tea.Cmd) {
	s, err := m.formSettings()
	if err != nil {
		m.setNotice(err.Error(), "error")
		return m, nil
	}
	m.setNotice("", "info")
	m.settings = s
	m.config.Last = s
	m.config.Remember(s, time.Now().Unix())
	if err := config.Save(m.configPath, m.config); err != nil {
		m.setNotice("Settings could not be saved: "+err.Error(), "warn")
	}
	m.screen = dashboardScreen
	m.starting = true
	m.proxy = nil
	m.snapshot = proxy.Snapshot{Running: false, Target: s.RemoteHost, Version: s.Version, Protocol: s.Protocol}
	m.logOffset = 0
	m.logFilter = "all"
	return m, tea.Batch(startProxyCmd(s), tickCmd())
}

func (m *Model) beginRestart() (tea.Model, tea.Cmd) {
	m.proxy = nil
	m.starting = true
	m.logOffset = 0
	m.logFilter = "all"
	return m, startProxyCmd(m.settings)
}

func startProxyCmd(s config.Settings) tea.Cmd {
	return func() tea.Msg {
		p, err := proxy.Start(s)
		return proxyStartedMsg{proxy: p, settings: s, err: err}
	}
}

func tickCmd() tea.Cmd {
	return tea.Tick(250*time.Millisecond, func(t time.Time) tea.Msg { return tickMsg(t) })
}

func (m *Model) formSettings() (config.Settings, error) {
	s := m.config.Last
	s.RemoteHost = strings.TrimSpace(m.hostInput.Value())
	if s.RemoteHost == "" {
		return s, fmt.Errorf("Enter a remote server IP or domain")
	}
	var err error
	if s.RemotePort, err = parsePort(m.remoteInput.Value()); err != nil {
		return s, fmt.Errorf("Remote port: %v", err)
	}
	if s.LocalPort, err = parsePort(m.localInput.Value()); err != nil {
		return s, fmt.Errorf("Local bind port: %v", err)
	}
	option := versionOptions[m.versionIndex]
	s.AutoFetch = option.auto
	if option.auto {
		s.Version, s.Protocol = config.DefaultVersion, config.DefaultProtocol
	} else {
		s.Version = strings.TrimSpace(m.versionInput.Value())
		if s.Version == "" {
			return s, fmt.Errorf("Enter an advertised version")
		}
		s.Protocol, err = strconv.Atoi(strings.TrimSpace(m.protoInput.Value()))
		if err != nil || s.Protocol < 1 || s.Protocol > 65535 {
			return s, fmt.Errorf("Enter a valid custom protocol (1-65535); 1.26.60 requires a manual value")
		}
	}
	if len(m.interfaces) > 0 {
		selected := m.interfaces[m.interfaceIndex]
		s.InterfaceName, s.InterfaceIP = selected.Name, selected.IP
		if selected.IP == "" {
			s.InterfaceName = ""
		}
	}
	return s, nil
}

func parsePort(value string) (int, error) {
	p, err := strconv.Atoi(strings.TrimSpace(value))
	if err != nil || p < 1 || p > 65535 {
		return 0, fmt.Errorf("must be a number from 1 to 65535")
	}
	return p, nil
}

func (m *Model) moveFocus(delta int) {
	for i := 0; i < focusCount; i++ {
		m.focus = (m.focus + delta + focusCount) % focusCount
		if (m.focus == focusCustomVersion || m.focus == focusCustomProtocol) && !versionOptions[m.versionIndex].custom {
			continue
		}
		break
	}
	m.updateFocus()
}

func (m *Model) updateFocus() {
	m.hostInput.Blur()
	m.remoteInput.Blur()
	m.localInput.Blur()
	m.versionInput.Blur()
	m.protoInput.Blur()
	switch m.focus {
	case focusHost:
		m.hostInput.Focus()
	case focusRemotePort:
		m.remoteInput.Focus()
	case focusLocalPort:
		m.localInput.Focus()
	case focusCustomVersion:
		m.versionInput.Focus()
	case focusCustomProtocol:
		m.protoInput.Focus()
	}
}

func (m *Model) selectVersion(index int) {
	m.versionIndex = index
	option := versionOptions[index]
	if option.version != "" {
		m.versionInput.SetValue(option.version)
	}
	if option.manualProtocol {
		m.protoInput.SetValue("")
	} else if option.protocol != 0 {
		m.protoInput.SetValue(strconv.Itoa(option.protocol))
	}
}

func (m *Model) matchVersion(s config.Settings) int {
	if s.AutoFetch {
		for i, option := range versionOptions {
			if option.auto {
				return i
			}
		}
	}
	for i, option := range versionOptions {
		if !option.custom && !option.auto && option.version == s.Version && option.protocol == s.Protocol {
			return i
		}
	}
	return len(versionOptions) - 1
}

func (m *Model) loadRecent(index int) {
	if index < 0 || index >= len(m.config.Recent) {
		return
	}
	r := m.config.Recent[index]
	m.hostInput.SetValue(r.Host)
	m.remoteInput.SetValue(strconv.Itoa(r.Port))
	if r.LocalPort != 0 {
		m.localInput.SetValue(strconv.Itoa(r.LocalPort))
	}
	m.versionInput.SetValue(r.Version)
	m.protoInput.SetValue(strconv.Itoa(r.Protocol))
	m.selectVersion(m.matchVersion(config.Settings{Version: r.Version, Protocol: r.Protocol, AutoFetch: r.AutoFetch}))
	m.setNotice("Loaded "+r.Host+". Press Enter to forge the LAN server.", "info")
}

func (m *Model) refreshInterfaces() {
	selected := m.interfaces[m.interfaceIndex]
	list := []proxy.Interface{{Name: "All adapters / automatic", IP: ""}}
	if adapters, err := proxy.Interfaces(); err == nil {
		list = append(list, adapters...)
		m.interfaces = list
		m.interfaceIndex = 0
		for i, iface := range list {
			if iface == selected {
				m.interfaceIndex = i
				break
			}
		}
		m.setNotice("Network adapter list refreshed.", "info")
	} else {
		m.setNotice("Adapter discovery: "+err.Error(), "warn")
	}
}

func (m *Model) canStart() bool {
	host := strings.TrimSpace(m.hostInput.Value())
	if host == "" {
		return false
	}
	remotePort := strings.TrimSpace(m.remoteInput.Value())
	if _, err := strconv.Atoi(remotePort); err != nil || remotePort == "" {
		return false
	}
	localPort := strings.TrimSpace(m.localInput.Value())
	if _, err := strconv.Atoi(localPort); err != nil || localPort == "" {
		return false
	}
	opt := versionOptions[m.versionIndex]
	if opt.custom {
		version := strings.TrimSpace(m.versionInput.Value())
		proto := strings.TrimSpace(m.protoInput.Value())
		if version == "" || proto == "" {
			return false
		}
		if _, err := strconv.Atoi(proto); err != nil {
			return false
		}
	}
	return true
}

func (m *Model) resizeInputs() {
	width := m.width - 24
	if width > 48 {
		width = 48
	}
	if width < 16 {
		width = 16
	}
	m.hostInput.Width = width
	m.versionInput.Width = width
}

func (m *Model) cycleTheme() {
	themeNames := []string{"default", "green", "amber", "rose", "dracula"}
	currentIdx := 0
	for i, name := range themeNames {
		if name == m.currentTheme {
			currentIdx = i
			break
		}
	}
	nextIdx := (currentIdx + 1) % len(themeNames)
	m.currentTheme = themeNames[nextIdx]
	m.theme = themes[m.currentTheme]
}

func (m *Model) handleActionBarEnter() (tea.Model, tea.Cmd) {
	switch m.actionBarFocus {
	case 0: // Stop
		if m.proxy != nil && m.snapshot.Running {
			m.proxy.Stop()
			m.snapshot = m.proxy.Snapshot()
			m.setNotice("Proxy stopped. Press R to restart.", "warn")
		}
	case 1: // Restart
		if !m.starting {
			if m.proxy != nil {
				m.proxy.Stop()
			}
			return m.beginRestart()
		}
	case 2: // Theme
		m.cycleTheme()
		m.setNotice("Theme: "+m.theme.Name, "info")
	case 3: // Settings
		if m.proxy != nil {
			m.proxy.Stop()
		}
		m.proxy = nil
		m.screen = setupScreen
		m.starting = false
		m.setNotice("Proxy stopped. Settings are ready to edit.", "info")
	}
	return m, nil
}

func makeInput(placeholder, value string, width int) textinput.Model {
	input := textinput.New()
	input.Placeholder = placeholder
	input.SetValue(value)
	input.Width = width
	input.CharLimit = 253
	return input
}

func (m *Model) sessionInfos() []SessionInfo {
	if m.proxy == nil {
		return nil
	}
	keys := m.proxy.SessionKeys()
	if len(keys) == 0 {
		return nil
	}
	var infos []SessionInfo
	for _, key := range keys {
		detail, ok := m.proxy.SessionDetail(key)
		if !ok {
			continue
		}
		lines := strings.Split(detail, "\n")
		var client, upstream string
		var idle time.Duration
		for _, line := range lines {
			if strings.HasPrefix(line, "Client: ") {
				client = strings.TrimPrefix(line, "Client: ")
			} else if strings.HasPrefix(line, "Upstream: ") {
				upstream = strings.TrimPrefix(line, "Upstream: ")
			} else if strings.HasPrefix(line, "Last activity: ") {
				idleStr := strings.TrimPrefix(line, "Last activity: ")
				idleStr = strings.TrimSuffix(idleStr, " ago")
				if d, err := time.ParseDuration(idleStr); err == nil {
					idle = d
				}
			}
		}
		infos = append(infos, SessionInfo{
			Key:      key,
			Client:   client,
			Upstream: upstream,
			Idle:     idle,
			Selected: key == m.selectedSessionKey,
		})
	}
	return infos
}

type SessionInfo struct {
	Key      string
	Client   string
	Upstream string
	Idle     time.Duration
	Selected bool
}