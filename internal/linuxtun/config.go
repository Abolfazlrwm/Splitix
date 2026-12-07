//go:build linux

// Package linuxtun defines the restricted, versioned protocol shared by Splitix
// and its privileged Linux helper. The helper never accepts arbitrary sing-box JSON.
package linuxtun

import (
	"encoding/json"
	"fmt"
	"net/netip"
	"path/filepath"
	"strings"
)

const (
	HelperPath    = "/usr/lib/splitix/splitix-net-helper"
	EnginePath    = "/usr/bin/sing-box"
	InterfaceName = "splitix0"
	MaxRequest    = 64 * 1024
)

type Request struct {
	UID         uint32   `json:"uid"`
	ClientPath  string   `json:"clientPath"`
	SocksHost   string   `json:"socksHost"`
	SocksPort   int      `json:"socksPort"`
	Mode        string   `json:"mode"`
	Apps        []string `json:"apps"`
	MTU         int      `json:"mtu"`
	PrimaryDNS  string   `json:"primaryDNS"`
	BypassLAN   bool     `json:"bypassLAN"`
	BlockQUIC   bool     `json:"blockQUIC"`
	BlockIPv6   bool     `json:"blockIPv6"`
	CleanDNS    bool     `json:"cleanDNS"`
	StrictRoute bool     `json:"strictRoute"`
	Sniff       bool     `json:"sniff"`
}

func validApp(s string) bool {
	return s != "" && len(s) <= 4096 && !strings.ContainsAny(s, "\x00\r\n") &&
		(filepath.IsAbs(s) || (!strings.ContainsAny(s, "/\\") && s != "." && s != ".."))
}
func (r Request) Validate() error {
	if r.UID == 0 {
		return fmt.Errorf("a non-root desktop UID is required")
	}
	if !filepath.IsAbs(r.ClientPath) || !validApp(r.ClientPath) {
		return fmt.Errorf("invalid client executable path")
	}
	ip, err := netip.ParseAddr(r.SocksHost)
	if err != nil || !ip.Is4() || ip.IsUnspecified() || ip.IsMulticast() {
		return fmt.Errorf("SOCKS server must be a concrete IPv4 address")
	}
	if r.SocksPort < 1 || r.SocksPort > 65535 {
		return fmt.Errorf("invalid SOCKS port")
	}
	if r.Mode != "all" && r.Mode != "whitelist" && r.Mode != "blacklist" {
		return fmt.Errorf("invalid split mode")
	}
	if r.MTU < 1280 || r.MTU > 9000 {
		return fmt.Errorf("MTU must be between 1280 and 9000")
	}
	if len(r.Apps) > 256 {
		return fmt.Errorf("at most 256 routing rules are supported")
	}
	for _, app := range r.Apps {
		if !validApp(app) {
			return fmt.Errorf("invalid app rule %q", app)
		}
	}
	if r.CleanDNS {
		dns, err := netip.ParseAddr(r.PrimaryDNS)
		if err != nil || dns.IsUnspecified() || dns.IsMulticast() || dns.IsLoopback() {
			return fmt.Errorf("DNS must be a concrete resolver IP")
		}
	}
	return nil
}

// BuildConfig builds only the supported subset of sing-box 1.14+ configuration.
// Bypass paths include the embedded Xray process and a detected local SOCKS owner.
func BuildConfig(r Request, bypassPaths []string) ([]byte, error) {
	if err := r.Validate(); err != nil {
		return nil, err
	}
	rules := []map[string]any{{"process_path": append([]string{r.ClientPath}, bypassPaths...), "action": "route", "outbound": "direct"}}
	if r.BypassLAN {
		rules = append(rules, map[string]any{"ip_is_private": true, "action": "route", "outbound": "direct"})
	}
	if r.BlockIPv6 {
		rules = append(rules, map[string]any{"ip_version": 6, "action": "reject"})
	}
	if r.CleanDNS {
		// Only DNS packets actually captured by the TUN are intercepted. Local stubs
		// and application-encrypted DNS may bypass this; not a full DNS leak shield.
		// Place DNS before private-LAN bypass so captured LAN DNS can be intercepted.
		dnsRule := map[string]any{"port": 53, "action": "hijack-dns"}
		rules = append(rules[:1], append([]map[string]any{dnsRule}, rules[1:]...)...)
	}
	if r.Sniff {
		rules = append(rules, map[string]any{"action": "sniff"})
	}
	if r.BlockQUIC {
		rules = append(rules, map[string]any{"network": "udp", "port": 443, "action": "reject"})
	}
	final := "proxy"
	target := "direct"
	if r.Mode == "whitelist" {
		final = "direct"
		target = "proxy"
	}
	if r.Mode != "all" {
		names, paths := []string{}, []string{}
		seen := map[string]bool{}
		for _, app := range r.Apps {
			if seen[app] {
				continue
			}
			seen[app] = true
			if filepath.IsAbs(app) {
				paths = append(paths, app)
			} else {
				names = append(names, app)
			}
		}
		if len(paths) > 0 {
			rules = append(rules, map[string]any{"process_path": paths, "action": "route", "outbound": target})
		}
		if len(names) > 0 {
			rules = append(rules, map[string]any{"process_name": names, "action": "route", "outbound": target})
		}
	}
	config := map[string]any{
		"log": map[string]any{"level": "info", "timestamp": true},
		"inbounds": []map[string]any{{
			"type": "tun", "tag": "tun-in", "interface_name": InterfaceName,
			"address": []string{"172.31.246.1/30", "fd7a:5c1e:5a1a::1/126"},
			"mtu":     r.MTU, "auto_route": true, "auto_redirect": true, "strict_route": r.StrictRoute,
			"iproute2_table_index": 28620, "iproute2_rule_index": 28600,
			"dns_mode": "disabled", "include_uid": []uint32{r.UID}, "stack": "mixed",
		}},
		"outbounds": []map[string]any{
			{"type": "socks", "tag": "proxy", "server": r.SocksHost, "server_port": r.SocksPort, "version": "5"},
			{"type": "direct", "tag": "direct"},
		},
		"route": map[string]any{"rules": rules, "final": final, "auto_detect_interface": true, "find_process": true},
	}
	if r.CleanDNS {
		detour := "proxy"
		if r.Mode == "whitelist" && len(r.Apps) == 0 {
			detour = "direct"
		}
		config["dns"] = map[string]any{"servers": []map[string]any{{"type": "tcp", "tag": "resolver", "server": r.PrimaryDNS, "detour": detour}}, "final": "resolver"}
	}
	return json.MarshalIndent(config, "", "  ")
}
