package tui

import (
	"fmt"
	"strings"
	"time"

	"github.com/charmbracelet/lipgloss"
)

type keyHint struct {
	key, desc string
}

var (
	cyan   = lipgloss.Color("51")
	purple = lipgloss.Color("141")
	green  = lipgloss.Color("46")
	yellow = lipgloss.Color("220")
	red    = lipgloss.Color("196")
	muted  = lipgloss.Color("244")
	white  = lipgloss.Color("255")

	titleStyle      = lipgloss.NewStyle().Bold(true).Foreground(cyan)
	subtitleStyle   = lipgloss.NewStyle().Foreground(muted)
	focusedStyle    = lipgloss.NewStyle().Foreground(cyan).Bold(true)
	normalStyle     = lipgloss.NewStyle().Foreground(white)
	mutedStyle      = lipgloss.NewStyle().Foreground(muted)
	selectedStyle   = lipgloss.NewStyle().Foreground(purple).Bold(true)
	helpStyle       = lipgloss.NewStyle().Foreground(muted).MarginTop(1)
	noticeStyle     = lipgloss.NewStyle().Foreground(yellow)
	errorStyle      = lipgloss.NewStyle().Foreground(red).Bold(true)
	panelStyle      = lipgloss.NewStyle().Border(lipgloss.RoundedBorder()).BorderForeground(muted).Padding(0, 1)
	focusPanelStyle = lipgloss.NewStyle().Border(lipgloss.RoundedBorder()).BorderForeground(cyan).Padding(0, 1)
	inputStyle      = lipgloss.NewStyle().Border(lipgloss.NormalBorder()).BorderForeground(muted).Padding(0, 1).Foreground(white)
	focusInputStyle = lipgloss.NewStyle().Border(lipgloss.NormalBorder()).BorderForeground(cyan).Padding(0, 1).Foreground(white)
)

// View implements tea.Model.
func (m *Model) View() string {
	if m.width <= 0 || m.height <= 0 {
		return "LanForge is starting..."
	}
	if m.screen == dashboardScreen {
		return m.dashboardView()
	}
	return m.setupView()
}

func (m *Model) setupView() string {
	var b strings.Builder
	b.WriteString(titleStyle.Render("  ◆ LANFORGE"))
	b.WriteString(subtitleStyle.Render("  Minecraft Bedrock LAN Proxy\n"))
	b.WriteString(subtitleStyle.Render("  Broadcast any remote Bedrock server to consoles, phones and PCs on your LAN.\n\n"))

	connection := strings.Join([]string{
		m.fieldLabel("Remote server IP / domain", m.focus == focusHost),
		m.hostInput.View(),
		m.fieldLabel("Remote port", m.focus == focusRemotePort),
		m.remoteInput.View(),
		m.fieldLabel("Local bind port", m.focus == focusLocalPort),
		m.localInput.View(),
	}, "\n")

	versionLines := make([]string, 0, len(versionOptions)+4)
	for i, option := range versionOptions {
		prefix := "  "
		style := normalStyle
		if i == m.versionIndex {
			prefix = "▸ "
			style = selectedStyle
		}
		if m.focus == focusVersion && i == m.versionIndex {
			style = focusedStyle
		}
		label := option.label
		if !option.auto && !option.custom && option.protocol > 0 {
			label += " " + mutedStyle.Render(fmt.Sprintf("[proto %d]", option.protocol))
		}
		versionLines = append(versionLines, style.Render(prefix+label))
	}
	if versionOptions[m.versionIndex].custom {
		versionLines = append(versionLines,
			m.fieldLabel("Custom advertised version", m.focus == focusCustomVersion),
			m.versionInput.View(),
			m.fieldLabel("Custom protocol integer", m.focus == focusCustomProtocol),
			m.protoInput.View(),
		)
	}
	versionPanel := strings.Join(versionLines, "\n")

	adapterLines := []string{mutedStyle.Render("Used for upstream traffic; discovery listens on all adapters.")}
	start, end := listWindow(m.interfaceIndex, len(m.interfaces), 6)
	if start > 0 {
		adapterLines = append(adapterLines, mutedStyle.Render("  ▲ more above"))
	}
	for i := start; i < end; i++ {
		iface := m.interfaces[i]
		label := iface.Name
		if iface.IP != "" {
			label += "  " + iface.IP
		}
		if iface.IP == "" {
			label += "  (auto)"
		}
		adapterLines = append(adapterLines, m.listItem(label, i == m.interfaceIndex, m.focus == focusInterface))
	}
	if end < len(m.interfaces) {
		adapterLines = append(adapterLines, mutedStyle.Render("  ▼ more below"))
	}

	recentLines := make([]string, 0, 7)
	if len(m.config.Recent) == 0 {
		recentLines = append(recentLines, mutedStyle.Render("No saved servers yet."))
	} else {
		start, end := listWindow(m.recentIndex, len(m.config.Recent), 5)
		for i := start; i < end; i++ {
			r := m.config.Recent[i]
			mode := "spoofed"
			if r.AutoFetch {
				mode = "auto"
			}
			label := fmt.Sprintf("%s:%d  [%s/%d • %s]", r.Host, r.Port, r.Version, r.Protocol, mode)
			recentLines = append(recentLines, m.listItem(label, i == m.recentIndex, m.focus == focusRecent))
		}
	}
	recentLines = append(recentLines, mutedStyle.Render("Enter to load selected server"))

	startLabel := "  [ START LAN PROXY ]  "
	if m.focus == focusStart {
		startLabel = lipgloss.NewStyle().Background(cyan).Foreground(lipgloss.Color("0")).Bold(true).Padding(0, 2).Render(startLabel)
	} else if m.canStart() {
		startLabel = lipgloss.NewStyle().Border(lipgloss.RoundedBorder()).BorderForeground(green).Foreground(green).Bold(true).Padding(0, 2).Render("  ▶ START LAN PROXY ▶  ")
	} else {
		startLabel = lipgloss.NewStyle().Border(lipgloss.NormalBorder()).BorderForeground(cyan).Foreground(cyan).Padding(0, 2).Render(startLabel)
	}

	contentWidth := m.width - 4
	if contentWidth < 36 {
		contentWidth = 36
	}
	var content string
	if m.width >= 104 {
		left := lipgloss.JoinVertical(lipgloss.Left,
			m.renderPanel("CONNECTION", connection, m.focus <= focusLocalPort),
			m.renderPanel("VERSION & PROTOCOL", versionPanel, m.focus >= focusVersion && m.focus <= focusCustomProtocol),
		)
		right := lipgloss.JoinVertical(lipgloss.Left,
			m.renderPanel("NETWORK ADAPTER (F2 refresh)", strings.Join(adapterLines, "\n"), m.focus == focusInterface),
			m.renderPanel("RECENT SERVERS", strings.Join(recentLines, "\n"), m.focus == focusRecent),
		)
		content = lipgloss.JoinHorizontal(lipgloss.Top, left, "   ", right)
	} else {
		content = lipgloss.JoinVertical(lipgloss.Left,
			m.renderPanel("CONNECTION", connection, m.focus <= focusLocalPort),
			m.renderPanel("VERSION & PROTOCOL", versionPanel, m.focus >= focusVersion && m.focus <= focusCustomProtocol),
			m.renderPanel("NETWORK ADAPTER (F2 refresh)", strings.Join(adapterLines, "\n"), m.focus == focusInterface),
			m.renderPanel("RECENT SERVERS", strings.Join(recentLines, "\n"), m.focus == focusRecent),
		)
	}
	b.WriteString(content)
	b.WriteString("\n")
	b.WriteString(lipgloss.PlaceHorizontal(contentWidth, lipgloss.Center, startLabel))
	if m.notice != "" {
		b.WriteString("\n")
		var noticeSt lipgloss.Style
		switch m.noticeLevel {
		case "error":
			noticeSt = errorStyle
		case "warn":
			noticeSt = lipgloss.NewStyle().Foreground(yellow).Bold(true)
		default:
			noticeSt = noticeStyle
		}
		b.WriteString(noticeSt.Render("  " + m.notice))
	}
	b.WriteString("\n" + helpStyle.Render("  Tab: next  •  Shift+Tab: prev  •  ↑↓: select  •  ←→: cycle version  •  Enter: start/load  •  F5: start  •  F2: refresh  •  F1: help  •  Ctrl+C: quit"))
	return b.String()
}

func (m *Model) dashboardView() string {
	s := m.snapshot
	var b strings.Builder
	status, statusColor := "STOPPED", red
	if m.starting {
		status, statusColor = "STARTING", yellow
	} else if s.Running {
		if s.RemoteSeen {
			status, statusColor = "ACTIVE / LISTENING", green
		} else {
			status, statusColor = "LISTENING (waiting for remote)", muted
		}
	}
	b.WriteString(titleStyle.Render("  ◆ LANFORGE"))
	b.WriteString("  ")
	b.WriteString(lipgloss.NewStyle().Foreground(statusColor).Bold(true).Render("● "+status))
	b.WriteString(subtitleStyle.Render(fmt.Sprintf("   uptime %s\n\n", formatDuration(s.Uptime))))

	auto := "spoofed"
	if s.AutoFetch {
		auto = "auto/passthrough"
	}
	remoteStatus := "waiting for remote..."
	if s.RemoteSeen {
		remoteStatus = "remote MOTD online ✓"
	}
	cardW := m.cardWidth()
	cards := []string{
		m.metricCard("TARGET SERVER", s.Target, cardW),
		m.metricCard("ADVERTISED VERSION", fmt.Sprintf("%s  •  proto %d\n%s  •  %s", s.Version, s.Protocol, auto, remoteStatus), cardW),
		m.metricCard("ACTIVE SESSIONS", fmt.Sprintf("%d  •  idle timeout 30s", s.Sessions), cardW),
		m.metricCard("PACKETS", fmt.Sprintf("In: %s  Out: %s\nRate: %.1f pkt/s", formatCount(s.PacketsIn), formatCount(s.PacketsOut), m.packetsPerSec), cardW),
		m.metricCard("BANDWIDTH", fmt.Sprintf("↓ %s  ↑ %s", formatBytes(s.BytesIn), formatBytes(s.BytesOut)), cardW),
		m.metricCard("LOCAL LISTENER", fmt.Sprintf("UDP 0.0.0.0:%d\nadapter: %s", s.ListenPort, s.Interface), cardW),
	}
	if m.width >= 100 {
		for i := 0; i < len(cards); i += 3 {
			b.WriteString(lipgloss.JoinHorizontal(lipgloss.Top, cards[i], " ", cards[i+1], " ", cards[i+2]) + "\n")
		}
	} else {
		for _, card := range cards {
			b.WriteString(card + "\n")
		}
	}

	if s.RemoteSeen {
		b.WriteString("\n")
		b.WriteString(m.remoteServerInfo())
	}

	if s.Sessions > 0 {
		b.WriteString("\n")
		b.WriteString(m.sessionsPanel())
	}

	logHeight := m.logHeight()
	b.WriteString("\n")
	b.WriteString(m.logPanel(logHeight))

	if m.showActionBar {
		b.WriteString("\n")
		b.WriteString(m.actionBar())
	}

	b.WriteString("\n" + helpStyle.Render("  S: stop  •  R: restart  •  T: theme  •  Esc/Q: settings  •  ←/→: action bar  •  ↑↓/PgUp/PgDn: scroll log  •  End: live tail  •  F1-F4: filter  •  Tab: select session  •  Enter: detail/action  •  Ctrl+C: quit"))
	if m.notice != "" {
		b.WriteString("\n" + noticeStyle.Render("  "+m.notice))
	}
	return b.String()
}

func (m *Model) remoteServerInfo() string {
	s := m.snapshot
	var lines []string
	lines = append(lines, normalStyle.Render("  MOTD:        ")+focusedStyle.Render(s.RemoteMOTD))
	if s.RemoteSubMOTD != "" {
		lines = append(lines, normalStyle.Render("  Sub-MOTD:    ")+focusedStyle.Render(s.RemoteSubMOTD))
	}
	lines = append(lines, normalStyle.Render("  Players:     ")+lipgloss.NewStyle().Foreground(green).Render(fmt.Sprintf("%d / %d", s.RemotePlayers, s.RemoteMaxPlayers)))
	lines = append(lines, normalStyle.Render("  Game Mode:   ")+focusedStyle.Render(fmt.Sprintf("%s (ID: %d)", s.RemoteGameMode, s.RemoteGameModeID)))
	lines = append(lines, normalStyle.Render("  Version:     ")+focusedStyle.Render(fmt.Sprintf("%s (proto %d)", s.RemoteVersion, s.RemoteProtocol)))
	lines = append(lines, normalStyle.Render("  Server ID:   ")+mutedStyle.Render(fmt.Sprintf("%d", s.RemoteServerID)))
	return m.renderPanel("REMOTE SERVER INFO", strings.Join(lines, "\n"), false)
}

func (m *Model) metricCard(title, value string, width int) string {
	if width < 24 {
		width = 24
	}
	return lipgloss.NewStyle().Border(lipgloss.RoundedBorder()).BorderForeground(muted).Padding(0, 1).Width(width).Render(
		mutedStyle.Render(" "+title+" ") + "\n" + normalStyle.Render(value),
	)
}

func (m *Model) cardWidth() int {
	if m.width >= 100 {
		return (m.width - 12) / 3
	}
	return m.width - 4
}

func (m *Model) sessionsPanel() string {
	infos := m.sessionInfos()
	if len(infos) == 0 {
		return ""
	}
	var lines []string
	lines = append(lines, focusedStyle.Render(" ACTIVE SESSIONS  (Tab to select, Enter for details)"))
	lines = append(lines, "")
	for _, info := range infos {
		prefix := "  "
		style := normalStyle
		if info.Selected {
			prefix = "▸ "
			style = focusedStyle
		}
		line := fmt.Sprintf("%s%s  →  %s  (idle %s)", prefix, info.Client, info.Upstream, info.Idle.Round(time.Second))
		lines = append(lines, style.Render(truncate(line, m.width-6)))
	}
	return m.renderPanel("", strings.Join(lines, "\n"), false)
}

func (m *Model) logHeight() int {
	h := m.height - 20
	if m.width < 100 {
		h = m.height - 28
	}
	if s := m.snapshot; s.RemoteSeen || s.Running {
		h -= 9
	}
	if len(m.sessionInfos()) > 0 {
		h -= 8
	}
	if h < 6 {
		h = 6
	}
	if h > 24 {
		h = 24
	}
	return h
}

func (m *Model) logPanel(height int) string {
	filterLabels := map[string]string{"all": "ALL", "info": "INFO", "warn": "WARN", "error": "ERROR"}
	filterLabel := filterLabels[m.logFilter]
	if filterLabel == "" {
		filterLabel = "ALL"
	}
	scroll := "LIVE"
	if m.logOffset > 0 {
		scroll = fmt.Sprintf("PAUSED (-%d)", m.logOffset)
	}
	title := fmt.Sprintf("LIVE LOG  •  Filter: %s  •  %s", filterLabel, scroll)
	return m.renderPanel(title, m.logVP.View(), false)
}

func (m *Model) renderPanel(title, body string, focused bool) string {
	style := panelStyle
	if focused {
		style = focusPanelStyle
	}
	if title != "" {
		return style.Width(max(20, m.width/3-2)).Render(focusedStyle.Render(" "+title+" ") + "\n" + body)
	}
	return style.Width(m.width - 6).Render(body)
}

func (m *Model) fieldLabel(label string, focused bool) string {
	if focused {
		return focusedStyle.Render("▸ " + label)
	}
	return mutedStyle.Render("  " + label)
}

func (m *Model) listItem(label string, selected, focused bool) string {
	prefix := "  "
	style := normalStyle
	if selected {
		prefix = "▸ "
		style = selectedStyle
	}
	if selected && focused {
		style = focusedStyle
	}
	return style.Render(prefix + truncate(label, 52))
}

func listWindow(index, length, size int) (int, int) {
	if length <= size {
		return 0, length
	}
	start := index - size/2
	if start < 0 {
		start = 0
	}
	if start+size > length {
		start = length - size
	}
	return start, start + size
}

func formatDuration(d time.Duration) string {
	if d <= 0 {
		return "0s"
	}
	h := int(d.Hours())
	min := int(d.Minutes()) % 60
	s := int(d.Seconds()) % 60
	if h > 0 {
		return fmt.Sprintf("%dh %02dm %02ds", h, min, s)
	}
	return fmt.Sprintf("%dm %02ds", min, s)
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

func truncate(s string, width int) string {
	if width < 1 || lipgloss.Width(s) <= width {
		return s
	}
	r := []rune(s)
	if len(r) <= width {
		return s
	}
	return string(r[:max(0, width-1)]) + "…"
}

func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}

func (m *Model) actionBar() string {
	if !m.showActionBar {
		return ""
	}
	running := m.snapshot.Running && !m.starting

	stopBtn := "  STOP  "
	restartBtn := "  RESTART  "
	themeBtn := "  THEME  "
	settingsBtn := "  SETTINGS  "

	// Disabled styles
	if !running {
		stopBtn = mutedStyle.Render("  STOP  ")
	} else {
		stopBtn = lipgloss.NewStyle().Background(red).Foreground(lipgloss.Color("0")).Bold(true).Padding(0, 2).Render(stopBtn)
	}

	if !running && !m.starting {
		restartBtn = mutedStyle.Render("  RESTART  ")
	} else {
		restartBtn = lipgloss.NewStyle().Background(yellow).Foreground(lipgloss.Color("0")).Bold(true).Padding(0, 2).Render(restartBtn)
	}

	themeBtn = lipgloss.NewStyle().Background(cyan).Foreground(lipgloss.Color("0")).Bold(true).Padding(0, 2).Render(themeBtn)
	settingsBtn = lipgloss.NewStyle().Background(purple).Foreground(lipgloss.Color("0")).Bold(true).Padding(0, 2).Render(settingsBtn)

	actions := []string{stopBtn, restartBtn, themeBtn, settingsBtn}
	if m.actionBarFocus >= 0 && m.actionBarFocus < len(actions) {
		actions[m.actionBarFocus] = lipgloss.NewStyle().
			Background(cyan).
			Foreground(lipgloss.Color("0")).
			Bold(true).
			Padding(0, 2).
			Render(strings.TrimSpace(actions[m.actionBarFocus]))
	}

	bar := lipgloss.JoinHorizontal(lipgloss.Center, "  ", actions[0], "  ", actions[1], "  ", actions[2], "  ", actions[3], "  ")
	return lipgloss.NewStyle().Background(lipgloss.Color("236")).Padding(0, 1).Width(m.width - 4).Render(bar)
}