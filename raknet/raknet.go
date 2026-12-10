// Package raknet implements the small portion of the RakNet offline protocol
// needed for Bedrock server discovery. Game traffic itself is relayed as raw UDP.
package raknet

import (
	"bytes"
	"context"
	"encoding/binary"
	"errors"
	"fmt"
	"net"
	"strconv"
	"strings"
	"time"
)

const (
	IDUnconnectedPing                = 0x01
	IDUnconnectedPingOpenConnections = 0x02
	IDUnconnectedPong                = 0x1c
)

// Magic is the RakNet offline message magic.
var Magic = []byte{0x00, 0xff, 0xff, 0x00, 0xfe, 0xfe, 0xfe, 0xfe, 0xfd, 0xfd, 0xfd, 0xfd, 0x12, 0x34, 0x56, 0x78}

// ServerInfo contains the fields advertised in a Bedrock unconnected pong.
type ServerInfo struct {
	MOTD        string
	Protocol    int
	Version     string
	PlayerCount int
	MaxPlayers  int
	ServerID    int64
	SubMOTD     string
	GameMode    string
	GameModeID  int
	IPv4Port    int
	IPv6Port    int
}

// Pong is a decoded RakNet unconnected pong.
type Pong struct {
	Time       int64
	ServerGUID int64
	Info       ServerInfo
}

// IsUnconnectedPing reports whether b is a valid RakNet discovery ping.
func IsUnconnectedPing(b []byte) bool {
	return len(b) >= 33 && (b[0] == IDUnconnectedPing || b[0] == IDUnconnectedPingOpenConnections) && bytes.Equal(b[9:25], Magic)
}

// BuildUnconnectedPing creates a standard RakNet discovery request.
func BuildUnconnectedPing(timestamp, clientGUID int64) []byte {
	b := make([]byte, 33)
	b[0] = IDUnconnectedPing
	binary.BigEndian.PutUint64(b[1:9], uint64(timestamp))
	copy(b[9:25], Magic)
	binary.BigEndian.PutUint64(b[25:33], uint64(clientGUID))
	return b
}

// BuildUnconnectedPong constructs a pong for the supplied ping timestamp.
func BuildUnconnectedPong(pingTime, serverGUID int64, info ServerInfo) []byte {
	ad := FormatAdvertisement(info)
	b := make([]byte, 35+len(ad))
	b[0] = IDUnconnectedPong
	binary.BigEndian.PutUint64(b[1:9], uint64(pingTime))
	binary.BigEndian.PutUint64(b[9:17], uint64(serverGUID))
	copy(b[17:33], Magic)
	binary.BigEndian.PutUint16(b[33:35], uint16(len(ad)))
	copy(b[35:], ad)
	return b
}

// ParseUnconnectedPong decodes a pong and its MCPE advertisement.
func ParseUnconnectedPong(b []byte) (Pong, error) {
	var p Pong
	if len(b) < 35 || b[0] != IDUnconnectedPong {
		return p, errors.New("not a RakNet unconnected pong")
	}
	if !bytes.Equal(b[17:33], Magic) {
		return p, errors.New("invalid RakNet offline magic")
	}
	p.Time = int64(binary.BigEndian.Uint64(b[1:9]))
	p.ServerGUID = int64(binary.BigEndian.Uint64(b[9:17]))
	n := int(binary.BigEndian.Uint16(b[33:35]))
	if len(b) < 35+n {
		return p, errors.New("truncated pong advertisement")
	}
	p.Info = ParseAdvertisement(string(b[35 : 35+n]))
	if p.Info.ServerID == 0 {
		p.Info.ServerID = p.ServerGUID
	}
	return p, nil
}

// ParseAdvertisement parses the semicolon-delimited MCPE server list string.
// Missing optional fields are tolerated because community servers often vary.
func ParseAdvertisement(s string) ServerInfo {
	parts := strings.Split(s, ";")
	info := ServerInfo{GameMode: "Survival", GameModeID: 1}
	if len(parts) > 1 {
		info.MOTD = parts[1]
	}
	if len(parts) > 2 {
		info.Protocol, _ = strconv.Atoi(parts[2])
	}
	if len(parts) > 3 {
		info.Version = parts[3]
	}
	if len(parts) > 4 {
		info.PlayerCount, _ = strconv.Atoi(parts[4])
	}
	if len(parts) > 5 {
		info.MaxPlayers, _ = strconv.Atoi(parts[5])
	}
	if len(parts) > 6 {
		info.ServerID, _ = strconv.ParseInt(parts[6], 10, 64)
	}
	if len(parts) > 7 {
		info.SubMOTD = parts[7]
	}
	if len(parts) > 8 && parts[8] != "" {
		info.GameMode = parts[8]
	}
	if len(parts) > 9 {
		info.GameModeID, _ = strconv.Atoi(parts[9])
	}
	if len(parts) > 10 {
		info.IPv4Port, _ = strconv.Atoi(parts[10])
	}
	if len(parts) > 11 {
		info.IPv6Port, _ = strconv.Atoi(parts[11])
	}
	return info
}

// FormatAdvertisement returns the exact field order expected by Bedrock.
func FormatAdvertisement(info ServerInfo) string {
	clean := func(s string) string {
		s = strings.ReplaceAll(s, ";", " ")
		s = strings.ReplaceAll(s, "\r", " ")
		return strings.ReplaceAll(s, "\n", " ")
	}
	if info.GameMode == "" {
		info.GameMode = "Survival"
	}
	if info.GameModeID == 0 {
		info.GameModeID = 1
	}
	return fmt.Sprintf("MCPE;%s;%d;%s;%d;%d;%d;%s;%s;%d;%d;%d;",
		clean(info.MOTD), info.Protocol, clean(info.Version), info.PlayerCount,
		info.MaxPlayers, info.ServerID, clean(info.SubMOTD), clean(info.GameMode),
		info.GameModeID, info.IPv4Port, info.IPv6Port)
}

// Query fetches a server's live discovery response. localIP may be nil; when
// set, the query socket is bound to that adapter.
func Query(ctx context.Context, remote *net.UDPAddr, localIP net.IP, clientGUID int64) (Pong, error) {
	var zero Pong
	conn, err := net.DialUDP("udp4", &net.UDPAddr{IP: localIP, Port: 0}, remote)
	if err != nil {
		return zero, err
	}
	defer conn.Close()

	stop := context.AfterFunc(ctx, func() { _ = conn.Close() })
	defer stop()
	deadline := time.Now().Add(3 * time.Second)
	if d, ok := ctx.Deadline(); ok && d.Before(deadline) {
		deadline = d
	}
	_ = conn.SetDeadline(deadline)
	if _, err = conn.Write(BuildUnconnectedPing(time.Now().UnixMilli(), clientGUID)); err != nil {
		return zero, err
	}
	buf := make([]byte, 4096)
	for {
		n, err := conn.Read(buf)
		if err != nil {
			return zero, err
		}
		if n == 0 || buf[0] != IDUnconnectedPong {
			continue
		}
		p, err := ParseUnconnectedPong(buf[:n])
		if err != nil {
			return zero, err
		}
		return p, nil
	}
}
