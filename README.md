# LanForge

**Minecraft Bedrock LAN Proxy** — Broadcast any remote Bedrock server to your local network so consoles, phones, tablets, and PCs can join via "LAN Games" / "Friends" tab.

## Features

- **LAN Discovery** — Responds to RakNet Unconnected Ping broadcasts (255.255.255.255:19132 and subnet broadcast) so Bedrock clients see the server in their LAN list
- **Transparent Relay** — Forwards all RakNet packets bidirectionally between local clients and the remote server with per-session UDP NAT
- **Version/Protocol Spoofing** — Advertise any version/protocol (e.g., `1.21.81` / `800`, `1.21.90` / `818`, `1.26.60` / custom) or passthrough the remote server's real values
- **Adapter Selection** — Choose which network interface (Wi-Fi, Ethernet, Hotspot) handles upstream traffic; discovery listens on all adapters
- **Session Management** — Automatic per-client upstream connections, 30-second idle cleanup, stable Server GUID for client compatibility
- **Live MOTD Refresh** — Queries the remote server every 5s for current player count, MOTD, and game mode
- **Persistent Config** — Saves last used settings, recent servers, and stable Server GUID to `config.json` next to the binary
- **Headless Mode** — Run without UI for scripts/servers: `LanForge.exe -no-tui -host play.example.com`

## Screenshots

### TUI (Terminal UI)
```
┌─────────────────────────────────────────────────────────────┐
│  ◆ LANFORGE                    ● ACTIVE / LISTENING         │
│  uptime 2m 15s                                              │
├──────────────┬──────────────────┬───────────────────────────┤
│ TARGET       │ ADVERTISED VER   │ ACTIVE SESSIONS           │
│ SERVER       │ 1.21.81 • proto 800 │ 3  •  idle timeout 30s  │
│ play.mc.com  │ auto/passthrough │                           │
│              │ remote MOTD ✓    │                           │
├──────────────┼──────────────────┼───────────────────────────┤
│ PACKETS      │ BANDWIDTH        │ LOCAL LISTENER            │
│ In: 1.2k     │ ↓ 450 KiB  ↑ 1.2 │ UDP 0.0.0.0:19132         │
│ Out: 3.4k    │ MiB              │ adapter: Wi-Fi (192.168..)│
│ Rate: 45/s   │                  │                           │
├──────────────┴──────────────────┴───────────────────────────┤
│ REMOTE SERVER INFO                                           │
│ MOTD:        Welcome to My Server!                           │
│ Players:     12 / 50                                         │
│ Game Mode:   Survival (ID: 0)                                │
│ Version:     1.21.81 (proto 800)                             │
├─────────────────────────────────────────────────────────────┤
│ ACTIVE SESSIONS  (Tab to select, Enter for details)          │
│ ▸ 192.168.1.42:54321  →  192.168.1.100:49152  (idle 2s)     │
│   192.168.1.43:12345  →  192.168.1.100:49153  (idle 15s)    │
├─────────────────────────────────────────────────────────────┤
│ LIVE LOG  •  Filter: ALL  •  LIVE                            │
│ 15:04:05  INFO   New client 192.168.1.42:54321              │
│ 15:04:05  INFO   Remote online: 12/50 players               │
│ 15:04:10  INFO   Idle session expired: 192.168.1.44:...     │
├─────────────────────────────────────────────────────────────┤
│  [ STOP ]  [ RESTART ]  [ THEME ]  [ SETTINGS ]             │
└─────────────────────────────────────────────────────────────┘
```

### GUI (Graphical Interface)
- **Setup Tab** — Form with all fields, version dropdown, adapter selector, recent servers list
- **Dashboard Tab** — Real-time status cards, remote server info, sessions table, live log with level filter
- **Buttons** — Start/Stop/Restart/Settings with proper state management
- **Cross-platform** — Windows, macOS, Linux (via Fyne)

## Quick Start

### Windows (Pre-built)
1. Download `LanForge.exe` from [Releases](https://github.com/bluelightgamesstudio-oss/LanForge-Desktop/releases)
2. Run `LanForge.exe`
3. Enter remote server IP/domain (e.g., `play.example.com`)
4. Press **Tab/Enter** to navigate, **F5** or **Enter** on Start to launch
5. Allow Windows Firewall prompt for UDP 19132
6. On client device: "Add Server" → use **this PC's LAN IP** and port **19132**

### Linux (Pre-built)
1. Download `LanForge-linux-amd64` or `LanForge-linux-arm64` from [Releases](https://github.com/bluelightgamesstudio-oss/LanForge-Desktop/releases)
2. Make executable and run:
   ```bash
   chmod +x LanForge-linux-amd64
   ./LanForge-linux-amd64
   ```
3. Enter remote server IP/domain, navigate with Tab/Enter, press F5 to start
4. Allow UDP 19132 through firewall (see [Linux Firewall](#linux-firewall) below)
5. On client device: "Add Server" → use **this PC's LAN IP** and port **19132**

### macOS (Pre-built)
1. Download `LanForge-darwin-amd64` (Intel) or `LanForge-darwin-arm64` (Apple Silicon) from [Releases](https://github.com/bluelightgamesstudio-oss/LanForge-Desktop/releases)
2. Make executable and run:
   ```bash
   chmod +x LanForge-darwin-arm64
   ./LanForge-darwin-arm64
   ```
3. If macOS blocks it ("cannot be opened because the developer cannot be verified"):
   ```bash
   xattr -d com.apple.quarantine LanForge-darwin-arm64
   ```
4. Enter remote server IP/domain, navigate with Tab/Enter, press F5 to start
5. Allow incoming connections when prompted by macOS firewall
6. On client device: "Add Server" → use **this PC's LAN IP** and port **19132**

### Android (Pre-built)

#### Option A: TUI in Termux (Recommended)
1. Install **Termux** from [F-Droid](https://f-droid.org/packages/com.termux/) or [GitHub](https://github.com/termux/termux-app/releases)
2. In Termux:
   ```bash
   pkg update && pkg install -y git golang
   ```
3. Download `LanForge-android-arm64` from [Releases](https://github.com/bluelightgamesstudio-oss/LanForge-Desktop/releases) and copy to device:
   ```bash
   # On PC
   adb push LanForge-android-arm64 /data/local/tmp/
   # In Termux
   cp /data/local/tmp/LanForge-android-arm64 $PREFIX/bin/lanforge
   chmod +x $PREFIX/bin/lanforge
   ```
4. Run in Termux:
   ```bash
   lanforge
   # Or headless:
   lanforge -no-tui -host play.example.com -auto
   ```
5. Allow network permission when prompted by Android

#### Option B: GUI App (APK)
1. Download `LanForge.apk` from [Releases](https://github.com/bluelightgamesstudio-oss/LanForge-Desktop/releases)
2. Install on Android (enable "Install unknown apps" for your file manager)
3. Open **LanForge** app
2. Enter remote server IP/domain and port
3. Tap **Start**
4. Allow network permission when prompted
5. On client device: "Add Server" → use **this device's LAN IP** and port **19132**

> **Notes:**
> - Requires Android 7.0+ (API 24+) and ARM64 device
> - Default port 19132 may require root (use `-bind 19133` and port forward if not rooted)
> - Termux version requires `termux-wake-lock` to keep running in background
> - GUI APK built via GitHub Actions on tag push

### Build from Source
```bash
# Requires Go 1.23+
git clone https://github.com/bluelightgamesstudio-oss/LanForge-Desktop.git
cd LanForge-Desktop

# TUI version (terminal) - all platforms
go build -trimpath -ldflags="-s -w" -o LanForge .

# Windows
GOOS=windows GOARCH=amd64 go build -trimpath -ldflags="-s -w" -o LanForge.exe .

# Linux x86_64
GOOS=linux GOARCH=amd64 CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o LanForge-linux-amd64 .

# Linux ARM64
GOOS=linux GOARCH=arm64 CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o LanForge-linux-arm64 .

# macOS Intel
GOOS=darwin GOARCH=amd64 CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o LanForge-darwin-amd64 .

# macOS Apple Silicon
GOOS=darwin GOARCH=arm64 CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o LanForge-darwin-arm64 .

# GUI version (requires CGO, build on target platform)
go build -trimpath -ldflags="-s -w" -o LanForge-GUI ./gui
```

### Headless / Server
```bash
LanForge.exe -no-tui -host play.example.com -port 19132 -bind 19132 -auto
# -auto = passthrough remote version/protocol
# -version 1.21.81 -protocol 800 = spoof specific version
```

## Configuration

Settings are saved to `config.json` next to the executable:
```json
{
  "last": {
    "remoteHost": "play.example.com",
    "remotePort": 19132,
    "localPort": 19132,
    "version": "1.21.81",
    "protocol": 800,
    "autoFetch": false,
    "interfaceName": "Wi-Fi",
    "interfaceIP": "192.168.1.42",
    "serverGUID": 1234567890123456
  },
  "recentServers": [
    {"host": "play.example.com", "port": 19132, "version": "1.21.81", "protocol": 800, "autoFetch": false, "lastUsed": 1700000000}
  ]
}
```

## Keyboard Shortcuts (TUI)

| Key | Setup Screen | Dashboard |
|-----|--------------|-----------|
| `Tab` / `Shift+Tab` | Next / Previous field | Select session |
| `Enter` | Next field / Start / Load recent | Activate action button / Session detail |
| `↑` / `↓` | Select version / adapter / recent | Scroll log |
| `←` / `→` | **Cycle version presets** | **Navigate action bar** |
| `F5` | Start proxy | — |
| `F2` | Refresh network adapters | — |
| `F1` | Show help | — |
| `S` | — | **Stop proxy** |
| `R` | — | **Restart proxy** |
| `T` | — | Cycle theme (5 themes) |
| `F1`–`F4` | — | Log filter: All/Info/Warn/Error |
| `Esc` / `Q` | — | Back to settings |

### Action Bar (Dashboard bottom)
`[ STOP ]  [ RESTART ]  [ THEME ]  [ SETTINGS ]`
- `←` / `→` to highlight, `Enter` to activate

## Quick Launch Reference

| Platform | Binary | Command |
|----------|--------|---------|
| **Windows (TUI)** | `LanForge.exe` | Double-click or `LanForge.exe` |
| **Windows (GUI)** | `LanForge-GUI.exe` | Double-click |
| **Linux x86_64** | `LanForge-linux-amd64` | `chmod +x LanForge-linux-amd64 && ./LanForge-linux-amd64` |
| **Linux ARM64** | `LanForge-linux-arm64` | `chmod +x LanForge-linux-arm64 && ./LanForge-linux-arm64` |
| **macOS Intel** | `LanForge-darwin-amd64` | `chmod +x LanForge-darwin-amd64 && ./LanForge-darwin-amd64` |
| **macOS Apple Silicon** | `LanForge-darwin-arm64` | `chmod +x LanForge-darwin-arm64 && ./LanForge-darwin-arm64` |
| **Android (Termux)** | `LanForge-android-arm64` | Copy to `$PREFIX/bin/lanforge`, run `lanforge` |
| **Android (APK)** | `LanForge.apk` | Install APK, tap app icon |

### Headless / Server Mode (All Platforms)
```bash
# TUI headless
LanForge -no-tui -host play.example.com -auto

# With custom settings
LanForge -no-tui -host play.example.com -port 19132 -bind 19132 -version 1.21.81 -protocol 800
```

### Common Flags
| Flag | Description |
|------|-------------|
| `-no-tui` | Run without TUI (headless) |
| `-host` | Remote server IP/domain (required with `-no-tui`) |
| `-port` | Remote server port (default: 19132) |
| `-bind` | Local bind port (default: 19132) |
| `-version` | Advertised version (default: 1.21.81) |
| `-protocol` | Advertised protocol (default: 800) |
| `-auto` | Passthrough remote version/protocol |
| `-interface` | Local adapter IPv4 for upstream |

## Windows Firewall

Allow inbound UDP so clients can discover and connect:
```powershell
# Run as Administrator
netsh advfirewall firewall add rule name="LanForge UDP 19132" dir=in action=allow protocol=UDP localport=19132
```

## Linux Firewall

### UFW (Ubuntu/Debian/Mint)
```bash
sudo ufw allow 19132/udp
sudo ufw reload
```

### firewalld (Fedora/RHEL/CentOS)
```bash
sudo firewall-cmd --permanent --add-port=19132/udp
sudo firewall-cmd --reload
```

### iptables (manual)
```bash
sudo iptables -A INPUT -p udp --dport 19132 -j ACCEPT
sudo ip6tables -A INPUT -p udp --dport 19132 -j ACCEPT
```

### nftables (modern)
```bash
sudo nft add rule inet filter input udp dport 19132 accept
```

## macOS Firewall

1. Open **System Settings** → **Network** → **Firewall**
2. Click **Options** → **+** → Select `LanForge-darwin-arm64` (or wherever you saved it)
3. Set to **Allow incoming connections**

Or via command line:
```bash
# Allow the binary (replace with actual path)
sudo /usr/libexec/ApplicationFirewall/socketfilterfw --add /path/to/LanForge-darwin-arm64
sudo /usr/libexec/ApplicationFirewall/socketfilterfw --unblockapp /path/to/LanForge-darwin-arm64

# Enable firewall if not already
sudo /usr/libexec/ApplicationFirewall/socketfilterfw --setglobalstate on
```

When you first run LanForge, macOS will also prompt: **"Do you want the application 'LanForge' to accept incoming network connections?"** — click **Allow**.

## Architecture

```
┌─────────────┐     UDP 19132      ┌─────────────┐     UDP      ┌─────────────┐
│  Bedrock    │ ◄─────────────────► │   LanForge  │ ◄──────────► │   Remote    │
│  Client     │   RakNet Ping/Pong  │   (TUI/GUI) │   Relay      │   Bedrock   │
│  (Console/  │   + Game Packets    │             │              │   Server    │
│   Phone)    │                     │             │              │             │
└─────────────┘                     └─────────────┘              └─────────────┘
        ▲                                 ▲
        │ discovers via broadcast         │ queries remote every 5s
        │ (255.255.255.255:19132)         │ for MOTD/players
        └─────────────────────────────────┘
```

- **Discovery**: LanForge listens on `0.0.0.0:19132` for broadcasts, responds with spoofed Pong
- **Relay**: Each client gets a dedicated upstream UDP socket to the remote server
- **Spoofing**: Version/protocol in Pong can differ from remote (client sees advertised values)
- **GUID**: Stable Server GUID prevents "server changed" disconnects

## Requirements

- Go 1.23+ (for building)
- Windows 10/11, macOS, or Linux
- Network: All devices on same broadcast-capable LAN (no client isolation)

## License

MIT License — see [LICENSE](LICENSE)

## Credits

- Inspired by [jhead/phantom](https://github.com/jhead/phantom)
- RakNet protocol implementation based on Bedrock specification
- TUI: [Bubble Tea](https://github.com/charmbracelet/bubbletea) + [Lipgloss](https://github.com/charmbracelet/lipgloss)
- GUI: [Fyne](https://fyne.io/)