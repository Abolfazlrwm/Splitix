//go:build linux

package main

import (
	"encoding/json"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"changeme/internal/storage"
	"changeme/internal/sysproxy"
)

// Live regression test. Use a separate D-Bus session and temporary config
// directory; the live desktop session and original profile must not be changed.
func TestLocalAndSystemProxyModes(t *testing.T) {
	source := os.Getenv("SPLITIX_PROXY_TEST_PROFILE")
	if source == "" {
		t.Skip("requires explicit live test profile")
	}
	dir := os.Getenv("XDG_CONFIG_HOME")
	if !strings.HasPrefix(dir, "/tmp/splitix-proxy-live.") || os.Getenv("SPLITIX_PROXY_TEST_ISOLATED") != "1" {
		t.Fatal("requires isolated test configuration")
	}
	if filepath.Clean(source) == filepath.Join(dir, "splitix", "config.json") {
		t.Fatal("profile must not be the test output")
	}
	data, err := os.ReadFile(source)
	if err != nil {
		t.Fatal("could not load test profile")
	}
	var saved struct {
		Profiles []storage.Profile `json:"profiles"`
		Settings storage.Settings  `json:"settings"`
	}
	if json.Unmarshal(data, &saved) != nil || len(saved.Profiles) == 0 {
		t.Fatal("missing test profile")
	}
	profile := saved.Profiles[0]
	for _, p := range saved.Profiles {
		if p.ID == saved.Settings.SelectedProfileID {
			profile = p
			break
		}
	}
	a := NewAppService()
	defer a.store.Flush()
	defer a.Disconnect()
	if err := a.store.AddProfiles([]storage.Profile{profile}); err != nil {
		t.Fatal("could not add test profile")
	}
	var listeners []net.Listener
	var ports []int
	for i := 0; i < 3; i++ {
		l, e := net.Listen("tcp4", "127.0.0.1:0")
		if e != nil {
			t.Fatal(e)
		}
		listeners = append(listeners, l)
		ports = append(ports, l.Addr().(*net.TCPAddr).Port)
	}
	for _, l := range listeners {
		l.Close()
	}
	s := a.store.GetSettings()
	s.SocksPort = ports[0]
	s.HttpPort = ports[1]
	a.apiPort = ports[2]
	s.PrimaryDNS = saved.Settings.PrimaryDNS
	s.SecondaryDNS = saved.Settings.SecondaryDNS
	if a.store.UpdateSettings(s) != nil {
		t.Fatal("test settings failed")
	}
	t.Setenv("XDG_CURRENT_DESKTOP", "Hyprland")
	snapshot := func() string {
		t.Helper()
		var b strings.Builder
		for _, schema := range []string{"org.gnome.system.proxy", "org.gnome.system.proxy.http", "org.gnome.system.proxy.https", "org.gnome.system.proxy.socks"} {
			out, e := exec.Command("/usr/bin/gsettings", "list-recursively", schema).Output()
			if e != nil {
				t.Fatal("GNOME settings unavailable")
			}
			b.Write(out)
		}
		out, e := exec.Command("/usr/bin/kreadconfig6", "--file", "kioslaverc", "--group", "Proxy Settings", "--dump").Output()
		if e != nil {
			t.Fatal("KDE settings unavailable")
		}
		b.Write(out)
		return b.String()
	}
	before := snapshot()
	assertLocal := func() {
		t.Helper()
		if !a.connected || a.activeMode != "proxy" || !a.xrayMgr.IsRunning() {
			t.Fatal("local proxy did not connect")
		}
		if a.tunMgr.IsRunning() {
			t.Fatal("local proxy activated TUN")
		}
		if sysproxy.IsProxyEnabled() {
			t.Fatal("local proxy enabled desktop-wide proxy")
		}
		if snapshot() != before {
			t.Fatal("local proxy changed desktop settings")
		}
		if _, e := os.Stat(filepath.Join(dir, "splitix", "desktop-proxy-state.json")); !os.IsNotExist(e) {
			t.Fatal("local mode left a desktop recovery journal")
		}
	}
	if e := a.Connect(profile.ID, "proxy"); e != nil {
		t.Fatal("local proxy connection failed: ", e)
	}
	assertLocal()
	t.Log("Local Proxy connected; GNOME/KDE unchanged; no TUN")
	if e := a.Connect(profile.ID, "system_proxy"); e != nil {
		t.Fatal("explicit system proxy connection failed: ", e)
	}
	if !sysproxy.IsProxyEnabled() || snapshot() == before {
		t.Fatal("explicit system proxy did not activate")
	}
	t.Log("Explicit System Proxy enabled desktop settings")
	if e := a.Connect(profile.ID, "proxy"); e != nil {
		t.Fatal("switch back to local proxy failed: ", e)
	}
	assertLocal()
	t.Log("Switching to Local Proxy restored original desktop settings")
	if e := a.Disconnect(); e != nil {
		t.Fatal("disconnect failed: ", e)
	}
	if snapshot() != before || sysproxy.IsProxyEnabled() || a.xrayMgr.IsRunning() {
		t.Fatal("disconnect did not restore baseline")
	}
	t.Log("Disconnect preserved original desktop settings")
}
