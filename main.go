package main

import (
	"context"
	"flag"
	"fmt"
	"net"
	"os"
	"os/signal"
	"strconv"
	"syscall"
	"time"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/lanforge/lanforge/config"
	"github.com/lanforge/lanforge/proxy"
	"github.com/lanforge/lanforge/tui"
)

func main() {
	headless := flag.Bool("no-tui", false, "run in the terminal without the interactive TUI")
	host := flag.String("host", "", "remote Bedrock server IP or domain (required with -no-tui)")
	remotePort := flag.Int("port", config.DefaultPort, "remote server UDP port")
	localPort := flag.Int("bind", config.DefaultPort, "local LAN UDP port")
	version := flag.String("version", config.DefaultVersion, "advertised Bedrock version")
	protocol := flag.Int("protocol", config.DefaultProtocol, "advertised Bedrock protocol")
	auto := flag.Bool("auto", false, "pass through the remote version and protocol")
	ifaceIP := flag.String("interface", "", "local adapter IPv4 address used upstream")
	flag.Parse()

	configPath, err := config.Path()
	if err != nil {
		configPath = "config.json"
	}
	cfg, loadErr := config.Load(configPath)

	if *headless {
		if *host == "" {
			fmt.Fprintln(os.Stderr, "LanForge: -host is required with -no-tui")
			flag.Usage()
			os.Exit(2)
		}
		if err := runHeadless(config.Settings{
			RemoteHost: *host, RemotePort: *remotePort, LocalPort: *localPort,
			Version: *version, Protocol: *protocol, AutoFetch: *auto,
			InterfaceIP: *ifaceIP, ServerGUID: cfg.Last.ServerGUID,
		}); err != nil {
			fmt.Fprintln(os.Stderr, "LanForge:", err)
			os.Exit(1)
		}
		return
	}

	model := tui.New(cfg, configPath)
	if loadErr != nil {
		model.SetNotice(loadErr.Error())
	}
	program := tea.NewProgram(model, tea.WithAltScreen())
	if _, err := program.Run(); err != nil {
		fmt.Fprintln(os.Stderr, "LanForge TUI:", err)
		os.Exit(1)
	}
}

func runHeadless(s config.Settings) error {
	p, err := proxy.Start(s)
	if err != nil {
		return err
	}
	defer p.Stop()

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	fmt.Printf("LanForge listening on UDP %d -> %s\n", s.LocalPort, net.JoinHostPort(s.RemoteHost, strconv.Itoa(s.RemotePort)))
	fmt.Println("Press Ctrl+C to stop.")

	ticker := time.NewTicker(5 * time.Second)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return nil
		case <-ticker.C:
			snap := p.Snapshot()
			fmt.Printf("[%s] sessions=%d packets in/out=%d/%d version=%s (%d)\n",
				time.Now().Format("15:04:05"), snap.Sessions, snap.PacketsIn,
				snap.PacketsOut, snap.Version, snap.Protocol)
		}
	}
}
