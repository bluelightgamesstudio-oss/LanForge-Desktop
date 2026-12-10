package proxy

import (
	"bytes"
	"encoding/binary"
	"net"
	"testing"
	"time"

	"github.com/lanforge/lanforge/config"
	"github.com/lanforge/lanforge/raknet"
)

func freeUDPPort(t *testing.T) int {
	t.Helper()
	c, err := net.ListenUDP("udp4", &net.UDPAddr{Port: 0})
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	return c.LocalAddr().(*net.UDPAddr).Port
}

func TestProxyRewritesHandshakeServerGUID(t *testing.T) {
	p := &Proxy{settings: config.Settings{ServerGUID: 0x0102030405060708}}
	for _, packet := range [][]byte{
		{0x03, 0, 0, 0, 0, 0, 0, 0, 1, 0xaa, 0xbb, 0xcc, 0xdd, 0xee, 0xff, 0x11, 0x22},
		{0x06, 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 0xaa, 0xbb, 0xcc, 0xdd, 0xee, 0xff, 0x11, 0x22},
		{0x08, 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 0xaa, 0xbb, 0xcc, 0xdd, 0xee, 0xff, 0x11, 0x22},
	} {
		p.rewriteServerGUID(packet)
		offset := 9
		if packet[0] != 0x03 {
			offset = 17
		}
		if got := binary.BigEndian.Uint64(packet[offset : offset+8]); got != 0x0102030405060708 {
			t.Fatalf("packet 0x%02x GUID=%x", packet[0], got)
		}
	}
}

func TestProxyDiscoveryAndRelay(t *testing.T) {
	remotePort := freeUDPPort(t)
	localPort := freeUDPPort(t)
	remote, err := net.ListenUDP("udp4", &net.UDPAddr{IP: net.IPv4(127, 0, 0, 1), Port: remotePort})
	if err != nil {
		t.Fatal(err)
	}
	defer remote.Close()

	done := make(chan struct{})
	go func() {
		defer close(done)
		buf := make([]byte, 2048)
		for {
			_ = remote.SetReadDeadline(time.Now().Add(3 * time.Second))
			n, client, err := remote.ReadFromUDP(buf)
			if err != nil {
				return
			}
			packet := append([]byte(nil), buf[:n]...)
			if raknet.IsUnconnectedPing(packet) {
				info := raknet.ServerInfo{
					MOTD: "remote", Protocol: 777, Version: "9.9.9", PlayerCount: 3, MaxPlayers: 20,
					ServerID: 999, SubMOTD: "test", GameMode: "Survival", GameModeID: 1,
					IPv4Port: remotePort, IPv6Port: remotePort,
				}
				_, _ = remote.WriteToUDP(raknet.BuildUnconnectedPong(time.Now().UnixMilli(), 999, info), client)
				continue
			}
			_, _ = remote.WriteToUDP(append([]byte{0xaa}, packet...), client)
		}
	}()

	p, err := Start(config.Settings{
		RemoteHost: "127.0.0.1", RemotePort: remotePort, LocalPort: localPort,
		Version: "1.21.81", Protocol: 800, ServerGUID: 12345678,
	})
	if err != nil {
		t.Fatal(err)
	}
	defer p.Stop()

	client, err := net.DialUDP("udp4", nil, &net.UDPAddr{IP: net.IPv4(127, 0, 0, 1), Port: localPort})
	if err != nil {
		t.Fatal(err)
	}
	defer client.Close()
	_ = client.SetDeadline(time.Now().Add(2 * time.Second))

	ping := raknet.BuildUnconnectedPing(987654, 111222333)
	if _, err := client.Write(ping); err != nil {
		t.Fatal(err)
	}
	buf := make([]byte, 2048)
	n, err := client.Read(buf)
	if err != nil {
		t.Fatal(err)
	}
	pong, err := raknet.ParseUnconnectedPong(buf[:n])
	if err != nil {
		t.Fatal(err)
	}
	if pong.Time != 987654 || int64(binary.BigEndian.Uint64(ping[1:9])) != 987654 {
		t.Fatalf("pong did not echo ping timestamp: %d", pong.Time)
	}
	if pong.Info.Protocol != 800 || pong.Info.Version != "1.21.81" || pong.Info.ServerID != 12345678 {
		t.Fatalf("spoofing failed: %+v", pong.Info)
	}

	payload := []byte{0x84, 0x12, 0x34, 0x56}
	if _, err := client.Write(payload); err != nil {
		t.Fatal(err)
	}
	n, err = client.Read(buf)
	if err != nil {
		t.Fatal(err)
	}
	want := append([]byte{0xaa}, payload...)
	if !bytes.Equal(buf[:n], want) {
		t.Fatalf("relayed packet mismatch: got %x want %x", buf[:n], want)
	}
	if sessions := p.Snapshot().Sessions; sessions != 1 {
		t.Fatalf("expected one session, got %d", sessions)
	}
}
