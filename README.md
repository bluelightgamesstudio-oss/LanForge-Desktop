# LanForge

LanForge is a lightweight Windows-focused Minecraft Bedrock LAN proxy. It listens on UDP (default `19132`), answers Bedrock LAN discovery broadcasts, and relays RakNet traffic to a remote Bedrock server. It is similar to jhead/phantom, with a full-screen terminal UI written in Go with Bubble Tea.

LanForge does not translate Minecraft protocols and cannot make a newer client connect to an older incompatible server. Version/protocol spoofing changes what clients see during LAN discovery; the actual server and client must still be protocol-compatible.

## Features

- Interactive terminal dashboard for Windows, macOS and Linux
- Remote Bedrock server target with live discovery/MOTD refresh
- Version/protocol spoofing, including `1.21.81 (Protocol 800)` and `1.21.80 (Protocol 800)`
- Passthrough/auto-fetch mode for the remote version and protocol
- Custom version string and protocol integer
- Network adapter selection for upstream traffic
- Per-client UDP NAT sessions and automatic idle cleanup after 30 seconds
- Live sessions, packet counters, bandwidth totals, logs and remote status
- `config.json` persistence and recent-server quick launch
- Headless CLI mode for scripts and servers

## Build

Requirements: Go 1.23 or newer.

On Windows, double-click or run:

```bat
build.bat
```

Or build manually:

```powershell
go build -trimpath -ldflags="-s -w" -o LanForge.exe .
```

For Linux or macOS:

```bash
go build -trimpath -ldflags="-s -w" -o LanForge .
```

Cross-compile a Windows release from another platform:

```powershell
$env:GOOS="windows"; $env:GOARCH="amd64"; $env:CGO_ENABLED="0"
go build -trimpath -ldflags="-s -w" -o LanForge.exe .
```

## Run with the TUI

1. Sign in to the same LAN as the console, phone or tablet that will join.
2. Run `LanForge.exe`.
3. Enter the remote server domain or IP address and its UDP port, normally `19132`.
4. Choose the advertised version:
   - **Passthrough / Auto-fetch** uses the remote response unchanged.
   - **1.21.81 / 800** is the default spoof target.
   - **1.26.60** requires manually entering its protocol number.
   - **Custom** accepts any non-empty version string and protocol integer.
5. Select the local adapter to use for upstream traffic, or leave it on automatic mode.
6. Press `Enter` or `F5` to start.
7. On PlayStation, Xbox, Switch, Android, iOS or Windows, open the world/server browser and choose the LAN entry advertised by this PC.

Keys:

| Context | Key | Action |
|---|---|---|
| Setup | `Tab` / `Shift+Tab` | Move between fields |
| Setup | `↑` / `↓`, `←` / `→` | Select version/adapter/recent server |
| Setup | `Enter` / `F5` | Start or load selected recent server |
| Setup | `F2` | Refresh adapter list |
| Dashboard | `S` | Stop proxy |
| Dashboard | `R` | Restart proxy |
| Dashboard | `↑` / `↓`, `PgUp` / `PgDn` | Scroll logs |
| Dashboard | `End` | Return to live log tail |
| Dashboard/Setup | `Esc` / `Q` | Dashboard: stop and return to setup |
| Anywhere | `Ctrl+C` | Stop and quit |

## Headless mode

```powershell
LanForge.exe -no-tui -host play.example.com -port 19132 -bind 19132
```

Passthrough mode:

```powershell
LanForge.exe -no-tui -host play.example.com -auto
```

Other flags:

```text
-version 1.21.81   Advertised Minecraft Bedrock version
-protocol 800      Advertised protocol integer
-interface 192.168.1.42   IPv4 address of the upstream adapter
```

## Windows Firewall

Allow inbound UDP traffic on the local bind port so consoles and mobile devices can discover and join:

```powershell
netsh advfirewall firewall add rule name="LanForge UDP 19132" dir=in action=allow protocol=UDP localport=19132
```

Delete it later with:

```powershell
netsh advfirewall firewall delete rule name="LanForge UDP 19132"
```

Outbound UDP access is normally allowed by default. If the upstream server uses another port, allow that outbound port too. If Windows asks whether Go or LanForge may access private networks on first launch, allow Private networks.

## Configuration

`config.json` is created next to the executable. It stores the last used settings, a stable LAN server GUID, and the ten most recent servers. The TUI can edit and relaunch all saved settings directly.

A typical file looks like:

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
  "recentServers": []
}
```

## Notes and troubleshooting

- All devices must be on the same broadcast-capable LAN. Client isolation on guest Wi-Fi blocks LAN discovery.
- The local bind port must be free. `LanForge.exe -bind 19132` is the normal default.
- If LAN discovery works but the connection times out, allow LanForge through Windows Firewall and inspect the dashboard log.
- Some routers multicast/broadcast between VLANs but block wireless-to-wired client-to-client traffic. Disable guest isolation or use the wired network.
- Version spoofing does not bypass server-side protocol checks or Xbox/Microsoft authentication.
- LanForge forwards RakNet discovery and raw UDP traffic; it is not a Bedrock server implementation and does not translate login packets.

## Development

```powershell
go fmt ./...
go test ./...
go build ./...
```

The module path is `github.com/lanforge/lanforge`.
