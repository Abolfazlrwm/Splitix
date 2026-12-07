package tun

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/http"
	"net/url"
	"os/exec"
	"runtime"
	"strconv"
	"strings"
	"time"
)

var proxyHealthTargets = []string{
	"https://cp.cloudflare.com/generate_204",
	"https://example.com/",
	"https://www.google.com/generate_204",
}

// CheckProxyInternet validates actual HTTPS traffic through SOCKS5. The proxy
// greeting is insufficient. Neither the Go client nor curl may fall back to
// direct access, and TLS certificates remain verified.
func CheckProxyInternet(ctx context.Context, host string, port int) error {
	return checkInternet(ctx, "socks5h", host, port)
}

func CheckHTTPProxyInternet(ctx context.Context, host string, port int) error {
	return checkInternet(ctx, "http", host, port)
}

func checkInternet(ctx context.Context, scheme, host string, port int) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if port < 1 || port > 65535 || host == "" {
		return fmt.Errorf("invalid local proxy endpoint")
	}
	// Start the fallback only if the independent Go probes fail. A short Go
	// deadline preserves time for curl on systems where TLS timing differs.
	goCtx, cancel := context.WithTimeout(ctx, 11*time.Second)
	err := checkProxyURLs(goCtx, scheme, host, port, proxyHealthTargets)
	cancel()
	if err == nil {
		return nil
	}
	if ctx.Err() != nil {
		return ctx.Err()
	}
	if runtime.GOOS == "linux" {
		if curlErr := checkProxyCurl(ctx, scheme, host, port, proxyHealthTargets); curlErr == nil {
			return nil
		} else if ctx.Err() == nil {
			return fmt.Errorf("Proxy HTTPS check failed: Go: %v; curl: %v", err, curlErr)
		}
	}
	return fmt.Errorf("Proxy HTTPS check failed: %w", err)
}

// Probe multiple independent destinations concurrently; one verified successful
// response is sufficient. Cancel pending probes immediately when one succeeds.
func checkProxyURLs(ctx context.Context, scheme, host string, port int, targets []string) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if len(targets) == 0 {
		return fmt.Errorf("no connectivity endpoints")
	}
	endpoint := &url.URL{Scheme: scheme, Host: net.JoinHostPort(host, strconv.Itoa(port))}
	tr := &http.Transport{
		Proxy:                 http.ProxyURL(endpoint),
		DialContext:           (&net.Dialer{Timeout: 5 * time.Second}).DialContext,
		TLSHandshakeTimeout:   10 * time.Second,
		ResponseHeaderTimeout: 10 * time.Second,
		DisableKeepAlives:     true,
	}
	defer tr.CloseIdleConnections()
	client := &http.Client{Transport: tr, Timeout: 11 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	return firstHealthy(ctx, targets, func(ctx context.Context, target string) error {
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, target, nil)
		if err != nil {
			return err
		}
		resp, err := client.Do(req)
		if err != nil {
			return err
		}
		resp.Body.Close()
		if resp.StatusCode >= 200 && resp.StatusCode < 300 {
			return nil
		}
		return fmt.Errorf("%s returned HTTP %d", req.URL.Host, resp.StatusCode)
	})
}

func firstHealthy(ctx context.Context, targets []string, probe func(context.Context, string) error) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if len(targets) == 0 {
		return fmt.Errorf("no connectivity endpoints")
	}
	child, cancel := context.WithCancel(ctx)
	defer cancel()
	results := make(chan error, len(targets))
	for _, target := range targets {
		go func(target string) { results <- probe(child, target) }(target)
	}
	var failures []error
	for range targets {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case err := <-results:
			if err == nil {
				return nil
			}
			failures = append(failures, err)
		}
	}
	return errors.Join(failures...)
}

func checkProxyCurl(ctx context.Context, scheme, host string, port int, targets []string) error {
	endpoint := (&url.URL{Scheme: scheme, Host: net.JoinHostPort(host, strconv.Itoa(port))}).String()
	return firstHealthy(ctx, targets, func(ctx context.Context, target string) error {
		// --disable must be the first argument so local .curlrc cannot override
		// proxy or TLS checks. No redirects, no insecure mode, no direct fallback.
		cmd := exec.CommandContext(ctx, "/usr/bin/curl", "--disable", "--noproxy", "", "--proxy", endpoint, "--proto", "=https", "--connect-timeout", "5", "--max-time", "11", "--silent", "--output", "/dev/null", "--write-out", "%{http_code}", target)
		b, err := cmd.Output()
		if err != nil {
			return fmt.Errorf("%s: %w", target, err)
		}
		status, e := strconv.Atoi(strings.TrimSpace(string(b)))
		if e != nil || status < 200 || status >= 300 {
			return fmt.Errorf("%s: HTTP %s", target, strings.TrimSpace(string(b)))
		}
		return nil
	})
}
