// Package proxy implements a Bedrock LAN discovery responder and UDP NAT relay.
package proxy

import (
	"context"
	"encoding/binary"
	"errors"
	"fmt"
	"net"
	"runtime/debug"
	"sort"
	"strconv"
	"sync"
	"sync/atomic"
	"time"

	"github.com/lanforge/lanforge/config"
	"github.com/lanforge/lanforge/raknet"
)

const (
	sessionIdleTimeout = 30 * time.Second
	refreshInterval    = 5 * time.Second
	maxLogs            = 250
)

// LogEntry is one dashboard log line.
type LogEntry struct {
	Time    time.Time
	Level   string
	Message string
}

// Snapshot is an immutable view of proxy activity for the TUI or CLI.
type Snapshot struct {
	Running    bool
	Target     string
	ListenPort int
	Interface  string
	Version    string
	Protocol   int
	AutoFetch  bool
	RemoteSeen bool
	Sessions   int
	PacketsIn  uint64
	PacketsOut uint64
	BytesIn    uint64
	BytesOut   uint64
	Started    time.Time
	Uptime     time.Duration
	Logs       []LogEntry

	// Remote server info (from RakNet discovery)
	RemoteMOTD       string
	RemoteSubMOTD    string
	RemotePlayers    int
	RemoteMaxPlayers int
	RemoteGameMode   string
	RemoteGameModeID int
	RemoteServerID   int64
	RemoteVersion    string
	RemoteProtocol   int
}

// Proxy owns the listener and all per-client upstream sockets.
type Proxy struct {
	settings config.Settings
	target   string
	remote   *net.UDPAddr
	localIP  net.IP
	listener *net.UDPConn
	started  time.Time

	ctx     context.Context
	cancel  context.CancelFunc
	wg      sync.WaitGroup
	once    sync.Once
	running atomic.Bool

	mu       sync.RWMutex
	sessions map[string]*session

	advMu        sync.RWMutex
	adv          raknet.ServerInfo
	remoteSeen   bool
	remoteWarned bool

	logMu sync.RWMutex
	logs  []LogEntry

	packetsIn  atomic.Uint64
	packetsOut atomic.Uint64
	bytesIn    atomic.Uint64
	bytesOut   atomic.Uint64
}

type session struct {
	key      string
	client   *net.UDPAddr
	upstream *net.UDPConn
	last     atomic.Int64
	proxy    *Proxy
	once     sync.Once
}

// Start resolves the target, binds the LAN listener and starts all workers.
func Start(settings config.Settings) (*Proxy, error) {
	if settings.RemoteHost == "" {
		return nil, errors.New("remote server is required")
	}
	if settings.RemotePort < 1 || settings.RemotePort > 65535 || settings.LocalPort < 1 || settings.LocalPort > 65535 {
		return nil, errors.New("ports must be between 1 and 65535")
	}
	if !settings.AutoFetch && (settings.Protocol < 1 || settings.Version == "") {
		return nil, errors.New("a version and protocol are required when spoofing")
	}
	if settings.ServerGUID == 0 {
		settings.ServerGUID = 0x4c616e466f726765
	}

	target := net.JoinHostPort(settings.RemoteHost, strconv.Itoa(settings.RemotePort))
	remote, err := net.ResolveUDPAddr("udp4", target)
	if err != nil {
		return nil, fmt.Errorf("resolve %s: %w", target, err)
	}
	var localIP net.IP
	if settings.InterfaceIP != "" {
		localIP = net.ParseIP(settings.InterfaceIP)
		if localIP == nil || localIP.To4() == nil {
			return nil, fmt.Errorf("invalid adapter IPv4 address %q", settings.InterfaceIP)
		}
		localIP = localIP.To4()
	}

	// A wildcard listener is intentional: Windows generally delivers limited and
	// directed broadcast datagrams only to wildcard-bound sockets. The selected
	// adapter is still used for every upstream connection.
	listener, err := net.ListenUDP("udp4", &net.UDPAddr{IP: net.IPv4zero, Port: settings.LocalPort})
	if err != nil {
		return nil, fmt.Errorf("listen on UDP %d: %w", settings.LocalPort, err)
	}
	_ = listener.SetReadBuffer(4 << 20)
	_ = listener.SetWriteBuffer(4 << 20)

	ctx, cancel := context.WithCancel(context.Background())
	p := &Proxy{
		settings: settings, target: target, remote: remote, localIP: localIP,
		listener: listener, started: time.Now(), ctx: ctx, cancel: cancel,
		sessions: make(map[string]*session),
	}
	p.adv = raknet.ServerInfo{
		MOTD:     "LanForge - " + settings.RemoteHost,
		Protocol: settings.Protocol, Version: settings.Version,
		MaxPlayers: 20, ServerID: settings.ServerGUID,
		SubMOTD: "LAN Proxy", GameMode: "Survival", GameModeID: 1,
		IPv4Port: settings.LocalPort, IPv6Port: settings.LocalPort,
	}
	if p.adv.Protocol == 0 {
		p.adv.Protocol = config.DefaultProtocol
	}
	if p.adv.Version == "" {
		p.adv.Version = config.DefaultVersion
	}
	p.running.Store(true)
	p.log("info", "Listening on 0.0.0.0:"+strconv.Itoa(settings.LocalPort)+" -> "+target)
	if settings.InterfaceName != "" || settings.InterfaceIP != "" {
		p.log("info", "Upstream adapter: "+interfaceLabel(settings))
	}
	if settings.AutoFetch {
		p.log("info", "Version passthrough enabled; querying remote server")
	} else {
		p.log("info", fmt.Sprintf("Advertising %s (protocol %d)", settings.Version, settings.Protocol))
	}

	p.launch("LAN listener", p.listenLoop, true)
	p.launch("session cleanup", p.cleanupLoop, false)
	p.launch("remote refresh", p.refreshLoop, false)
	p.launch("initial remote query", p.refreshRemote, false)
	return p, nil
}

// Stop closes the listener and every upstream socket. It is safe to call twice.
func (p *Proxy) Stop() {
	if p == nil {
		return
	}
	p.once.Do(func() {
		p.running.Store(false)
		p.cancel()
		_ = p.listener.Close()
		p.mu.Lock()
		for _, s := range p.sessions {
			_ = s.upstream.Close()
		}
		p.sessions = make(map[string]*session)
		p.mu.Unlock()
		p.log("info", "Proxy stopped")
	})
	p.wg.Wait()
}

// Snapshot returns current counters and a copy of the recent log ring.
func (p *Proxy) Snapshot() Snapshot {
	if p == nil {
		return Snapshot{}
	}
	p.advMu.RLock()
	adv, seen := p.adv, p.remoteSeen
	p.advMu.RUnlock()
	p.logMu.RLock()
	logs := append([]LogEntry(nil), p.logs...)
	p.logMu.RUnlock()
	p.mu.RLock()
	n := len(p.sessions)
	p.mu.RUnlock()
	s := Snapshot{
		Running: p.running.Load(), Target: p.target, ListenPort: p.settings.LocalPort,
		Interface: interfaceLabel(p.settings), Version: adv.Version, Protocol: adv.Protocol,
		AutoFetch: p.settings.AutoFetch, RemoteSeen: seen, Sessions: n,
		PacketsIn: p.packetsIn.Load(), PacketsOut: p.packetsOut.Load(),
		BytesIn: p.bytesIn.Load(), BytesOut: p.bytesOut.Load(), Started: p.started,
		Logs: logs,

		// Remote server info
		RemoteMOTD:       adv.MOTD,
		RemoteSubMOTD:    adv.SubMOTD,
		RemotePlayers:    adv.PlayerCount,
		RemoteMaxPlayers: adv.MaxPlayers,
		RemoteGameMode:   adv.GameMode,
		RemoteGameModeID: adv.GameModeID,
		RemoteServerID:   adv.ServerID,
		RemoteVersion:    adv.Version,
		RemoteProtocol:   adv.Protocol,
	}
	if s.Running {
		s.Uptime = time.Since(p.started).Round(time.Second)
	} else if len(logs) > 0 {
		s.Uptime = logs[len(logs)-1].Time.Sub(p.started).Round(time.Second)
	}
	return s
}

// SessionDetail returns detailed info about a specific session.
func (p *Proxy) SessionDetail(key string) (string, bool) {
	p.mu.RLock()
	s, ok := p.sessions[key]
	p.mu.RUnlock()
	if !ok {
		return "", false
	}
	idle := time.Since(time.Unix(0, s.last.Load())).Round(time.Second)
	remaining := sessionIdleTimeout - idle
	if remaining < 0 {
		remaining = 0
	}
	return fmt.Sprintf("Client: %s\nUpstream: %s\nLast activity: %s ago\nIdle timeout in: %s\n",
		key, s.upstream.LocalAddr().String(), idle, remaining.Round(time.Second)), true
}

// SessionKeys returns a list of all active session keys.
func (p *Proxy) SessionKeys() []string {
	p.mu.RLock()
	defer p.mu.RUnlock()
	keys := make([]string, 0, len(p.sessions))
	for k := range p.sessions {
		keys = append(keys, k)
	}
	return keys
}

// launch starts a supervised worker and converts unexpected panics into logs.
// The worker function is responsible for calling p.wg.Done() on exit.
func (p *Proxy) launch(name string, fn func(), stopOnPanic bool) {
	p.wg.Add(1)
	go func() {
		defer func() {
			if r := recover(); r != nil {
				p.log("error", fmt.Sprintf("panic in %s: %v\n%s", name, r, debug.Stack()))
				if stopOnPanic {
					p.running.Store(false)
					p.cancel()
				}
			}
		}()
		fn()
	}()
}

func (p *Proxy) listenLoop() {
	defer p.wg.Done()
	buf := make([]byte, 65535)
	for {
		_ = p.listener.SetReadDeadline(time.Now().Add(500 * time.Millisecond))
		n, client, err := p.listener.ReadFromUDP(buf)
		if err != nil {
			if p.ctx.Err() != nil || isTimeoutError(err) {
				if p.ctx.Err() != nil {
					return
				}
				continue
			}
			p.log("error", "LAN listener: "+err.Error())
			p.running.Store(false)
			p.cancel()
			return
		}
		if n <= 0 {
			continue
		}
		p.packetsIn.Add(1)
		p.bytesIn.Add(uint64(n))

		if raknet.IsUnconnectedPing(buf[:n]) {
			p.respondToPing(buf[:n], client)
			continue
		}

		// Copy before the reusable read buffer is overwritten.
		packet := make([]byte, n)
		copy(packet, buf[:n])
		s, err := p.getOrCreateSession(client)
		if err != nil {
			p.log("error", "Session "+client.String()+": "+err.Error())
			continue
		}
		s.last.Store(time.Now().UnixNano())
		if _, err := s.upstream.Write(packet); err != nil {
			p.log("warn", "Upstream write "+client.String()+": "+err.Error())
			p.removeSession(s)
			continue
		}
		p.packetsOut.Add(1)
		p.bytesOut.Add(uint64(n))
	}
}

func (p *Proxy) respondToPing(packet []byte, client *net.UDPAddr) {
	pingTime := time.Now().UnixMilli()
	if len(packet) >= 9 {
		pingTime = int64(binary.BigEndian.Uint64(packet[1:9]))
	}
	p.advMu.RLock()
	adv := p.adv
	p.advMu.RUnlock()
	adv.ServerID = p.settings.ServerGUID
	adv.IPv4Port, adv.IPv6Port = p.settings.LocalPort, p.settings.LocalPort
	pong := raknet.BuildUnconnectedPong(pingTime, p.settings.ServerGUID, adv)
	if _, err := p.listener.WriteToUDP(pong, client); err != nil {
		if p.ctx.Err() == nil {
			p.log("warn", "Pong to "+client.String()+": "+err.Error())
		}
		return
	}
	p.packetsOut.Add(1)
	p.bytesOut.Add(uint64(len(pong)))
}

func (p *Proxy) getOrCreateSession(client *net.UDPAddr) (*session, error) {
	key := client.String()
	p.mu.RLock()
	s := p.sessions[key]
	p.mu.RUnlock()
	if s != nil {
		return s, nil
	}

	upstream, err := net.DialUDP("udp4", &net.UDPAddr{IP: p.localIP, Port: 0}, p.remote)
	if err != nil {
		return nil, err
	}
	_ = upstream.SetReadBuffer(2 << 20)
	_ = upstream.SetWriteBuffer(2 << 20)
	s = &session{key: key, client: cloneUDPAddr(client), upstream: upstream, proxy: p}
	s.last.Store(time.Now().UnixNano())

	p.mu.Lock()
	if existing := p.sessions[key]; existing != nil {
		p.mu.Unlock()
		_ = upstream.Close()
		return existing, nil
	}
	if p.ctx.Err() != nil {
		p.mu.Unlock()
		_ = upstream.Close()
		return nil, errors.New("proxy is stopping")
	}
	p.sessions[key] = s
	p.mu.Unlock()
	p.log("info", "New client "+key+" (upstream UDP "+strconv.Itoa(upstream.LocalAddr().(*net.UDPAddr).Port)+")")
	p.wg.Add(1)
	go s.readLoop()
	return s, nil
}

func (s *session) readLoop() {
	defer s.proxy.wg.Done()
	buf := make([]byte, 65535)
	for {
		_ = s.upstream.SetReadDeadline(time.Now().Add(500 * time.Millisecond))
		n, err := s.upstream.Read(buf)
		if err != nil {
			if s.proxy.ctx.Err() != nil || isTimeoutError(err) {
				if s.proxy.ctx.Err() != nil {
					return
				}
				continue
			}
			s.proxy.log("warn", "Client "+s.key+" upstream closed: "+err.Error())
			s.proxy.removeSession(s)
			return
		}
		if n <= 0 {
			continue
		}
		s.last.Store(time.Now().UnixNano())
		packet := buf[:n]
		s.proxy.rewriteServerGUID(packet)
		if _, err := s.proxy.listener.WriteToUDP(packet, s.client); err != nil {
			if s.proxy.ctx.Err() == nil {
				s.proxy.log("warn", "Client write "+s.key+": "+err.Error())
			}
			continue
		}
		s.proxy.packetsIn.Add(1)
		s.proxy.bytesIn.Add(uint64(n))
		s.proxy.packetsOut.Add(1)
		s.proxy.bytesOut.Add(uint64(n))
	}
}

func (p *Proxy) cleanupLoop() {
	defer p.wg.Done()
	ticker := time.NewTicker(5 * time.Second)
	defer ticker.Stop()
	for {
		select {
		case <-p.ctx.Done():
			return
		case <-ticker.C:
			cutoff := time.Now().Add(-sessionIdleTimeout).UnixNano()
			p.mu.RLock()
			idle := make([]*session, 0)
			for _, s := range p.sessions {
				if s.last.Load() < cutoff {
					idle = append(idle, s)
				}
			}
			p.mu.RUnlock()
			for _, s := range idle {
				p.log("info", "Idle session expired: "+s.key)
				p.removeSession(s)
			}
		}
	}
}

func (p *Proxy) removeSession(s *session) {
	s.once.Do(func() {
		p.mu.Lock()
		if p.sessions[s.key] == s {
			delete(p.sessions, s.key)
		}
		p.mu.Unlock()
		_ = s.upstream.Close()
	})
}

func (p *Proxy) refreshLoop() {
	defer p.wg.Done()
	ticker := time.NewTicker(refreshInterval)
	defer ticker.Stop()
	for {
		select {
		case <-p.ctx.Done():
			return
		case <-ticker.C:
			p.refreshRemote()
		}
	}
}

func (p *Proxy) refreshRemote() {
	defer p.wg.Done()
	ctx, cancel := context.WithTimeout(p.ctx, 3*time.Second)
	defer cancel()
	pong, err := raknet.Query(ctx, p.remote, p.localIP, p.settings.ServerGUID)
	if err != nil {
		if p.ctx.Err() == nil {
			p.advMu.Lock()
			shouldWarn := !p.remoteSeen && !p.remoteWarned
			if shouldWarn {
				p.remoteWarned = true
			}
			p.advMu.Unlock()
			if shouldWarn {
				p.log("warn", "Remote discovery unavailable: "+err.Error())
			}
		}
		return
	}
	info := pong.Info
	if info.MOTD == "" {
		info.MOTD = p.settings.RemoteHost
	}
	if !p.settings.AutoFetch {
		info.Protocol = p.settings.Protocol
		info.Version = p.settings.Version
	}
	info.ServerID = p.settings.ServerGUID
	info.IPv4Port, info.IPv6Port = p.settings.LocalPort, p.settings.LocalPort
	p.advMu.Lock()
	first := !p.remoteSeen
	p.adv, p.remoteSeen, p.remoteWarned = info, true, false
	p.advMu.Unlock()
	if first {
		p.log("info", fmt.Sprintf("Remote online: %d/%d players; advertising %s (%d)",
			info.PlayerCount, info.MaxPlayers, info.Version, info.Protocol))
	}
}

func (p *Proxy) log(level, message string) {
	p.logMu.Lock()
	p.logs = append(p.logs, LogEntry{Time: time.Now(), Level: level, Message: message})
	if len(p.logs) > maxLogs {
		copy(p.logs, p.logs[len(p.logs)-maxLogs:])
		p.logs = p.logs[:maxLogs]
	}
	p.logMu.Unlock()
}

func (p *Proxy) rewriteServerGUID(packet []byte) {
	var offset int
	switch packet[0] {
	case 0x03: // connected Pong: version and server GUID follow the ID and timestamp.
		offset = 9
	case 0x06, 0x08: // Open Connection Reply 1/2: offline magic then server GUID.
		offset = 17
	default:
		return
	}
	if len(packet) < offset+8 {
		return
	}
	binary.BigEndian.PutUint64(packet[offset:offset+8], uint64(p.settings.ServerGUID))
}

// Interfaces returns usable non-loopback IPv4 adapters sorted by name.
func Interfaces() ([]Interface, error) {
	interfaces, err := net.Interfaces()
	if err != nil {
		return nil, err
	}
	var result []Interface
	for _, iface := range interfaces {
		if iface.Flags&net.FlagUp == 0 || iface.Flags&net.FlagLoopback != 0 {
			continue
		}
		addrs, err := iface.Addrs()
		if err != nil {
			continue
		}
		for _, addr := range addrs {
			var ip net.IP
			switch a := addr.(type) {
			case *net.IPNet:
				ip = a.IP
			case *net.IPAddr:
				ip = a.IP
			}
			if ip == nil || ip.IsLoopback() || ip.To4() == nil {
				continue
			}
			result = append(result, Interface{Name: iface.Name, IP: ip.To4().String()})
		}
	}
	sort.SliceStable(result, func(i, j int) bool {
		if result[i].Name == result[j].Name {
			return result[i].IP < result[j].IP
		}
		return result[i].Name < result[j].Name
	})
	return result, nil
}

// Interface describes a selectable local network adapter.
type Interface struct {
	Name string
	IP   string
}

func isTimeoutError(err error) bool {
	var netErr net.Error
	return errors.As(err, &netErr) && netErr.Timeout()
}

func cloneUDPAddr(a *net.UDPAddr) *net.UDPAddr {
	return &net.UDPAddr{IP: append(net.IP(nil), a.IP...), Port: a.Port, Zone: a.Zone}
}

func interfaceLabel(s config.Settings) string {
	if s.InterfaceIP == "" {
		return "Automatic"
	}
	if s.InterfaceName == "" {
		return s.InterfaceIP
	}
	return s.InterfaceName + " (" + s.InterfaceIP + ")"
}
