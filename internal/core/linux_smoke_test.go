//go:build linux

package core

import (
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"
	"time"
)

func TestEmbeddedXrayLocalSOCKSAndHTTP(t *testing.T) {
	target := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { fmt.Fprint(w, "splitix-local-smoke") }))
	defer target.Close()
	// Reserve distinct ephemeral ports until configuration is ready.
	socks, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	httpIn, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		socks.Close()
		t.Fatal(err)
	}
	sp, hp := socks.Addr().(*net.TCPAddr).Port, httpIn.Addr().(*net.TCPAddr).Port
	cfg := fmt.Sprintf(`{"log":{"loglevel":"error"},"inbounds":[{"listen":"127.0.0.1","port":%d,"protocol":"socks","settings":{"auth":"noauth","udp":true}},{"listen":"127.0.0.1","port":%d,"protocol":"http"}],"outbounds":[{"protocol":"freedom","tag":"direct"}]}`, sp, hp)
	socks.Close()
	httpIn.Close()
	manager := NewXrayManager()
	if err := manager.Start(cfg); err != nil {
		t.Fatal(err)
	}
	defer manager.Stop()
	for _, proxy := range []string{fmt.Sprintf("socks5://127.0.0.1:%d", sp), fmt.Sprintf("http://127.0.0.1:%d", hp)} {
		t.Run(proxy[:5], func(t *testing.T) {
			u, _ := url.Parse(proxy)
			transport := &http.Transport{Proxy: http.ProxyURL(u)}
			defer transport.CloseIdleConnections()
			client := http.Client{Transport: transport, Timeout: 3 * time.Second}
			resp, err := client.Get(target.URL)
			if err != nil {
				t.Fatal(err)
			}
			defer resp.Body.Close()
			b, err := io.ReadAll(resp.Body)
			if err != nil || string(b) != "splitix-local-smoke" {
				t.Fatalf("unexpected response %q (%v)", b, err)
			}
		})
	}
	if err := manager.Stop(); err != nil {
		t.Fatal(err)
	}
	if manager.IsRunning() {
		t.Fatal("engine still running after stop")
	}
}
