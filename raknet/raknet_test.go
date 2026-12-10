package raknet

import "testing"

func TestUnconnectedPingRoundTrip(t *testing.T) {
	ping := BuildUnconnectedPing(123456789, 987654321)
	if !IsUnconnectedPing(ping) {
		t.Fatal("generated ping was not recognized")
	}
	if got := int64(ping[1]); got != 0 { // Most significant timestamp byte.
		t.Fatalf("unexpected timestamp high byte %d", got)
	}
}

func TestPongRoundTripAndSpoofedAdvertisement(t *testing.T) {
	info := ServerInfo{
		MOTD: "LanForge Test", Protocol: 800, Version: "1.21.81",
		PlayerCount: 4, MaxPlayers: 20, ServerID: 424242,
		SubMOTD: "LAN", GameMode: "Survival", GameModeID: 1,
		IPv4Port: 19132, IPv6Port: 19132,
	}
	buf := BuildUnconnectedPong(555, info.ServerID, info)
	pong, err := ParseUnconnectedPong(buf)
	if err != nil {
		t.Fatal(err)
	}
	if pong.Time != 555 || pong.ServerGUID != info.ServerID {
		t.Fatalf("wrong pong header: %+v", pong)
	}
	if pong.Info.Protocol != 800 || pong.Info.Version != "1.21.81" || pong.Info.PlayerCount != 4 {
		t.Fatalf("wrong advertised info: %+v", pong.Info)
	}
}

func TestAdvertisementSanitizesSeparators(t *testing.T) {
	info := ServerInfo{MOTD: "a;b\nc", Protocol: 800, Version: "1.21", PlayerCount: 0, MaxPlayers: 20, ServerID: 1, GameMode: "Survival", GameModeID: 1}
	got := ParseAdvertisement(FormatAdvertisement(info))
	if got.MOTD != "a b c" {
		t.Fatalf("MOTD was not sanitized: %q", got.MOTD)
	}
}
