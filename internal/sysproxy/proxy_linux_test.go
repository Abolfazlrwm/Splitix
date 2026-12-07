//go:build linux

package sysproxy

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Run this integration test in a fresh dbus-run-session with a temporary
// XDG_CONFIG_HOME. Never mutate the logged-in user's actual desktop settings.
func TestDesktopProxyRoundTrip(t *testing.T) {
	if os.Getenv("SPLITIX_PROXY_TEST_ISOLATED") != "1" {
		t.Skip("requires isolated D-Bus/config directory")
	}
	dir := os.Getenv("XDG_CONFIG_HOME")
	if !strings.HasPrefix(dir, "/tmp/splitix-proxy-test.") {
		t.Fatal("unsafe integration-test config directory")
	}
	t.Setenv("XDG_CURRENT_DESKTOP", "Hyprland")
	settings := desktopSettings(18089, 18088)
	backends := map[string]bool{}
	for _, s := range settings {
		backends[s.Backend] = true
	}
	if !backends["gnome"] || !backends["kde"] {
		t.Fatalf("missing test backend: %v", backends)
	}
	// Start from a non-default pre-existing desktop proxy.
	g := proxySetting{Backend: "gnome", Schema: "org.gnome.system.proxy.http", Key: "host"}
	if err := g.write("'old-proxy.invalid'"); err != nil {
		t.Fatal(err)
	}
	k := proxySetting{Backend: "kde", Key: "httpProxy"}
	if err := k.write("http://old-proxy.invalid:3128"); err != nil {
		t.Fatal(err)
	}
	before := map[string]string{}
	for _, s := range settings {
		v, e := s.read()
		if e != nil {
			t.Fatal(e)
		}
		before[s.Backend+"/"+s.Schema+"/"+s.Key] = v
	}
	if e := SetProxyPorts(18089, 18088); e != nil {
		t.Fatal(e)
	}
	if !IsProxyEnabled() {
		t.Fatal("proxy not reported enabled")
	}
	for _, s := range settings {
		v, e := s.read()
		if e != nil || v != s.Applied {
			t.Fatalf("%s/%s: expected %q, got %q (%v)", s.Backend, s.Key, s.Applied, v, e)
		}
	}
	if e := ClearProxy(); e != nil {
		t.Fatal(e)
	}
	for _, s := range settings {
		v, e := s.read()
		if e != nil || v != before[s.Backend+"/"+s.Schema+"/"+s.Key] {
			t.Fatalf("restore %s/%s: %q %v", s.Backend, s.Key, v, e)
		}
	}
	if IsProxyEnabled() {
		t.Fatal("proxy still marked enabled")
	}
	if _, err := os.Stat(filepath.Join(dir, "splitix", "desktop-proxy-state.json")); !os.IsNotExist(err) {
		t.Fatal("recovery journal remains")
	}
	// Do not overwrite another application's subsequent edit.
	if err := SetProxyPorts(18089, 18088); err != nil {
		t.Fatal(err)
	}
	if err := g.write("'new-proxy.invalid'"); err != nil {
		t.Fatal(err)
	}
	if err := ClearProxy(); err != nil {
		t.Fatal(err)
	}
	v, e := g.read()
	if e != nil || v != "'new-proxy.invalid'" {
		t.Fatalf("external edit overwritten: %q %v", v, e)
	}
}
