// Package config persists LanForge preferences beside the executable.
package config

import (
	"crypto/rand"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
)

const (
	DefaultVersion  = "1.21.81"
	DefaultProtocol = 800
	DefaultPort     = 19132
	maxRecent       = 10
)

// Settings contains everything required to launch a proxy.
type Settings struct {
	RemoteHost    string `json:"remoteHost"`
	RemotePort    int    `json:"remotePort"`
	LocalPort     int    `json:"localPort"`
	Version       string `json:"version"`
	Protocol      int    `json:"protocol"`
	AutoFetch     bool   `json:"autoFetch"`
	InterfaceName string `json:"interfaceName"`
	InterfaceIP   string `json:"interfaceIP"`
	ServerGUID    int64  `json:"serverGUID"`
}

// RecentServer is a quick-launch entry in the setup screen.
type RecentServer struct {
	Name      string `json:"name,omitempty"`
	Host      string `json:"host"`
	Port      int    `json:"port"`
	LocalPort int    `json:"localPort"`
	Version   string `json:"version"`
	Protocol  int    `json:"protocol"`
	AutoFetch bool   `json:"autoFetch"`
	LastUsed  int64  `json:"lastUsed"`
}

// Config is the on-disk JSON document.
type Config struct {
	Last   Settings       `json:"last"`
	Recent []RecentServer `json:"recentServers"`
}

// Default returns safe first-run defaults.
func Default() Config {
	return Config{Last: Settings{
		RemoteHost: "", RemotePort: DefaultPort, LocalPort: DefaultPort,
		Version: DefaultVersion, Protocol: DefaultProtocol,
		ServerGUID: newGUID(),
	}}
}

// Normalize fills missing values from older or hand-edited config files.
func (c *Config) Normalize() {
	if c.Last.RemotePort == 0 {
		c.Last.RemotePort = DefaultPort
	}
	if c.Last.LocalPort == 0 {
		c.Last.LocalPort = DefaultPort
	}
	if c.Last.Version == "" {
		c.Last.Version = DefaultVersion
	}
	if c.Last.Protocol == 0 && !c.Last.AutoFetch {
		c.Last.Protocol = DefaultProtocol
	}
	if c.Last.ServerGUID == 0 {
		c.Last.ServerGUID = newGUID()
	}
}

// Path returns the config.json location next to the running executable.
func Path() (string, error) {
	exe, err := os.Executable()
	if err != nil {
		return "", err
	}
	return filepath.Join(filepath.Dir(exe), "config.json"), nil
}

// Load reads config.json. A missing file is not an error.
func Load(path string) (Config, error) {
	c := Default()
	b, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return c, nil
	}
	if err != nil {
		return c, err
	}
	if err := json.Unmarshal(b, &c); err != nil {
		return Default(), fmt.Errorf("invalid config.json: %w", err)
	}
	c.Normalize()
	return c, nil
}

// Save atomically writes config.json.
func Save(path string, c Config) error {
	c.Normalize()
	b, err := json.MarshalIndent(c, "", "  ")
	if err != nil {
		return err
	}
	b = append(b, '\n')
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, b, 0600); err != nil {
		return err
	}
	if err := os.Rename(tmp, path); err != nil {
		_ = os.Remove(tmp)
		return err
	}
	return nil
}

// Remember inserts or updates a recent server and moves it to the front.
func (c *Config) Remember(s Settings, now int64) {
	entry := RecentServer{
		Host: s.RemoteHost, Port: s.RemotePort, LocalPort: s.LocalPort,
		Version: s.Version, Protocol: s.Protocol, AutoFetch: s.AutoFetch, LastUsed: now,
	}
	out := make([]RecentServer, 0, maxRecent)
	for _, r := range c.Recent {
		if r.Host == entry.Host && r.Port == entry.Port {
			continue
		}
		out = append(out, r)
	}
	c.Recent = append([]RecentServer{entry}, out...)
	if len(c.Recent) > maxRecent {
		c.Recent = c.Recent[:maxRecent]
	}
}

func newGUID() int64 {
	var b [8]byte
	if _, err := rand.Read(b[:]); err != nil {
		return 0x4c616e466f726765 // "LanForge"
	}
	v := int64(binary.BigEndian.Uint64(b[:]))
	if v == 0 {
		v = 0x4c616e466f726765
	}
	return v
}
