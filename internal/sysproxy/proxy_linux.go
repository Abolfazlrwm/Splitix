//go:build linux

package sysproxy

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"
)

const missingKDE = "__splitix_missing_proxy_key_89fdb3__"

type proxySetting struct {
	Backend string `json:"backend"`
	Schema  string `json:"schema,omitempty"`
	Key     string `json:"key"`
	Before  string `json:"before"`
	Applied string `json:"applied"`
}

type proxyJournal struct {
	Version  int            `json:"version"`
	Settings []proxySetting `json:"settings"`
}

var proxyMu sync.Mutex

func journalPath() (string, error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "splitix", "desktop-proxy-state.json"), nil
}

func runSetting(program string, args ...string) (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 4*time.Second)
	defer cancel()
	b, err := exec.CommandContext(ctx, program, args...).CombinedOutput()
	if err != nil {
		return "", fmt.Errorf("%s %s: %w", filepath.Base(program), args[0], err)
	}
	return strings.TrimRight(string(b), "\r\n"), nil
}

func (s proxySetting) read() (string, error) {
	if s.Backend == "gnome" {
		return runSetting("/usr/bin/gsettings", "get", s.Schema, s.Key)
	}
	if s.Backend == "kde" {
		return runSetting("/usr/bin/kreadconfig6", "--file", "kioslaverc", "--group", "Proxy Settings", "--key", s.Key, "--default", missingKDE)
	}
	return "", fmt.Errorf("unknown desktop proxy backend")
}

func (s proxySetting) write(value string) error {
	if s.Backend == "gnome" {
		_, err := runSetting("/usr/bin/gsettings", "set", s.Schema, s.Key, value)
		return err
	}
	if s.Backend == "kde" {
		args := []string{"--file", "kioslaverc", "--group", "Proxy Settings", "--key", s.Key, "--notify"}
		if value == missingKDE {
			args = append(args, "--delete", "")
		} else {
			args = append(args, value)
		}
		_, err := runSetting("/usr/bin/kwriteconfig6", args...)
		return err
	}
	return fmt.Errorf("unknown desktop proxy backend")
}

func desktopSettings(httpPort, socksPort int) []proxySetting {
	hp, sp := strconv.Itoa(httpPort), strconv.Itoa(socksPort)
	desktop := strings.ToLower(os.Getenv("XDG_CURRENT_DESKTOP"))
	gnome := !strings.Contains(desktop, "kde") && !strings.Contains(desktop, "plasma")
	kde := !strings.Contains(desktop, "gnome")
	var out []proxySetting
	g := func(schema, key, val string) {
		out = append(out, proxySetting{Backend: "gnome", Schema: "org.gnome.system.proxy" + schema, Key: key, Applied: val})
	}
	k := func(key, val string) { out = append(out, proxySetting{Backend: "kde", Key: key, Applied: val}) }
	if gnome {
		if _, err := runSetting("/usr/bin/gsettings", "get", "org.gnome.system.proxy", "mode"); err == nil {
			g(".http", "host", "'127.0.0.1'")
			g(".http", "port", hp)
			g(".http", "enabled", "true")
			g(".http", "use-authentication", "false")
			g(".https", "host", "'127.0.0.1'")
			g(".https", "port", hp)
			g(".socks", "host", "'127.0.0.1'")
			g(".socks", "port", sp)
			g("", "use-same-proxy", "false")
			g("", "ignore-hosts", "['localhost', '127.0.0.0/8', '::1']")
			g("", "mode", "'manual'")
		}
	}
	if kde {
		if _, err := exec.LookPath("kreadconfig6"); err == nil {
			if _, err := exec.LookPath("kwriteconfig6"); err == nil {
				k("httpProxy", "http://127.0.0.1:"+hp)
				k("httpsProxy", "http://127.0.0.1:"+hp)
				k("socksProxy", "socks://127.0.0.1:"+sp)
				k("NoProxyFor", "localhost,127.0.0.1,::1")
				k("ReversedException", "false")
				k("ProxyType", "1")
			}
		}
	}
	return out
}

func saveJournal(path string, j proxyJournal) error {
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		return err
	}
	b, err := json.MarshalIndent(j, "", "  ")
	if err != nil {
		return err
	}
	f, err := os.CreateTemp(filepath.Dir(path), ".proxy-state-")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	if _, err = f.Write(b); err != nil {
		f.Close()
		return err
	}
	if err = f.Sync(); err != nil {
		f.Close()
		return err
	}
	if err = f.Close(); err != nil {
		return err
	}
	return os.Rename(f.Name(), path)
}

// Restore only settings that still contain the value written by Splitix.
// Persist failed restorations so the next start can retry; preserve changes
// made by the user or another application during a proxy session.
func restoreLocked() error {
	path, err := journalPath()
	if err != nil {
		return err
	}
	b, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	var j proxyJournal
	if err = json.Unmarshal(b, &j); err != nil || j.Version != 1 {
		return fmt.Errorf("invalid Splitix desktop proxy recovery state")
	}
	var failed []proxySetting
	var errs []error
	for i := len(j.Settings) - 1; i >= 0; i-- {
		s := j.Settings[i]
		current, e := s.read()
		if e == nil && current == s.Applied && current != s.Before {
			e = s.write(s.Before)
		}
		if e != nil {
			failed = append([]proxySetting{s}, failed...)
			errs = append(errs, fmt.Errorf("%s/%s: %w", s.Backend, s.Key, e))
		}
	}
	if len(failed) > 0 {
		if e := saveJournal(path, proxyJournal{Version: 1, Settings: failed}); e != nil {
			errs = append(errs, e)
		}
		return errors.Join(errs...)
	}
	return os.Remove(path)
}

// SetProxyPorts changes only the current user's supported desktop settings.
// A recovery snapshot is saved before any change, including the previous proxy.
func SetProxyPorts(httpPort, socksPort int) error {
	proxyMu.Lock()
	defer proxyMu.Unlock()
	if os.Geteuid() == 0 {
		return fmt.Errorf("desktop proxy must be configured as the logged-in user")
	}
	if httpPort < 1 || httpPort > 65535 || socksPort < 1 || socksPort > 65535 || httpPort == socksPort {
		return fmt.Errorf("invalid HTTP/SOCKS proxy ports")
	}
	if err := restoreLocked(); err != nil {
		return fmt.Errorf("restore previous proxy: %w", err)
	}
	settings := desktopSettings(httpPort, socksPort)
	if len(settings) == 0 {
		return fmt.Errorf("no supported GNOME/KDE desktop proxy settings found; use Core mode and configure apps manually")
	}
	for i := range settings {
		v, err := settings[i].read()
		if err != nil {
			return err
		}
		settings[i].Before = v
		if settings[i].Backend == "gnome" {
			writable, err := runSetting("/usr/bin/gsettings", "writable", settings[i].Schema, settings[i].Key)
			if err != nil || writable != "true" {
				return fmt.Errorf("desktop proxy setting %s is not writable", settings[i].Key)
			}
		}
	}
	path, err := journalPath()
	if err != nil {
		return err
	}
	if err = saveJournal(path, proxyJournal{Version: 1, Settings: settings}); err != nil {
		return err
	}
	for _, s := range settings {
		if s.Before == s.Applied {
			continue
		}
		if err = s.write(s.Applied); err == nil {
			var current string
			current, err = s.read()
			if err == nil && current != s.Applied {
				err = fmt.Errorf("desktop rejected %s/%s", s.Backend, s.Key)
			}
		}
		if err != nil {
			return errors.Join(err, restoreLocked())
		}
	}
	return nil
}

func SetProxy(httpPort int) error { return SetProxyPorts(httpPort, 10808) }
func ClearProxy() error           { proxyMu.Lock(); defer proxyMu.Unlock(); return restoreLocked() }
func IsProxyEnabled() bool {
	proxyMu.Lock()
	defer proxyMu.Unlock()
	path, err := journalPath()
	if err != nil {
		return false
	}
	b, err := os.ReadFile(path)
	if err != nil {
		return false
	}
	var j proxyJournal
	if json.Unmarshal(b, &j) != nil || j.Version != 1 {
		return false
	}
	for _, s := range j.Settings {
		if s.Key == "mode" || s.Key == "ProxyType" {
			if v, e := s.read(); e == nil && v == s.Applied {
				return true
			}
		}
	}
	return false
}
