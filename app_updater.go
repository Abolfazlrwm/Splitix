package main

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"strconv"
	"strings"
	"time"

	"changeme/internal/storage"
)

const releaseAPI = "https://api.github.com/repos/Mohammadwh/Splitix/releases/latest"
const releaseDownload = "https://github.com/Mohammadwh/Splitix/releases/download/"
const updateCheckUnit = time.Hour
const maxPackageSize = 128 << 20

type releaseAsset struct {
	Name   string `json:"name"`
	Size   int64  `json:"size"`
	Digest string `json:"digest"`
}
type projectRelease struct {
	Tag        string         `json:"tag_name"`
	Name       string         `json:"name"`
	Body       string         `json:"body"`
	Published  string         `json:"published_at"`
	Draft      bool           `json:"draft"`
	Prerelease bool           `json:"prerelease"`
	Assets     []releaseAsset `json:"assets"`
}

var versionPattern = regexp.MustCompile("^v?([0-9]{1,6})[.]([0-9]{1,6})[.]([0-9]{1,6})$")

func versionParts(s string) ([3]int, error) {
	var result [3]int
	match := versionPattern.FindStringSubmatch(s)
	if match == nil {
		return result, errors.New("unsupported version format")
	}
	for i := range result {
		result[i], _ = strconv.Atoi(match[i+1])
	}
	return result, nil
}
func newerVersion(candidate, current string) (bool, error) {
	a, e := versionParts(candidate)
	if e != nil {
		return false, e
	}
	b, e := versionParts(current)
	if e != nil {
		return false, e
	}
	for i := 0; i < 3; i++ {
		if a[i] != b[i] {
			return a[i] > b[i], nil
		}
	}
	return false, nil
}
func updateClient(timeout time.Duration) *http.Client {
	return &http.Client{Timeout: timeout, CheckRedirect: func(req *http.Request, via []*http.Request) error {
		h := req.URL.Hostname()
		if len(via) > 8 || req.URL.Scheme != "https" || (h != "github.com" && h != "api.github.com" && !strings.HasSuffix(h, ".githubusercontent.com")) {
			return errors.New("unexpected update download redirect")
		}
		return nil
	}}
}
func fetchRelease(ctx context.Context, c *http.Client, api string) (projectRelease, error) {
	var r projectRelease
	req, e := http.NewRequestWithContext(ctx, "GET", api, nil)
	if e != nil {
		return r, e
	}
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("User-Agent", "Splitix/"+AppVersion)
	res, e := c.Do(req)
	if e != nil {
		return r, e
	}
	defer res.Body.Close()
	if res.StatusCode != 200 {
		return r, fmt.Errorf("GitHub update API returned HTTP %d", res.StatusCode)
	}
	if e = json.NewDecoder(io.LimitReader(res.Body, 2<<20)).Decode(&r); e != nil {
		return r, e
	}
	if r.Draft || r.Prerelease {
		return r, errors.New("no stable release available")
	}
	if _, e = versionParts(r.Tag); e != nil {
		return r, e
	}
	return r, nil
}

// Choose the Arch package and its exact matching checksum. Never trust arbitrary
// browser_download_url values or install an executable directly over system files.
func selectPackage(r projectRelease) (releaseAsset, error) {
	var result releaseAsset
	version := strings.TrimPrefix(r.Tag, "v")
	re := regexp.MustCompile("^splitix-" + regexp.QuoteMeta(version) + "-([0-9]{1,6})-x86_64[.]pkg[.]tar[.]zst$")
	best := -1
	names := map[string]bool{}
	for _, a := range r.Assets {
		names[a.Name] = true
	}
	for _, a := range r.Assets {
		m := re.FindStringSubmatch(a.Name)
		if m == nil || a.Size <= 0 || a.Size > maxPackageSize || !names[a.Name+".sha256"] {
			continue
		}
		n, _ := strconv.Atoi(m[1])
		if n > best {
			best = n
			result = a
		}
	}
	if best < 0 {
		return result, errors.New("release has no compatible checksummed Arch package")
	}
	return result, nil
}
func releaseInfo(r projectRelease, current string) (*UpdateInfo, error) {
	available, e := newerVersion(r.Tag, current)
	if e != nil {
		return nil, e
	}
	return &UpdateInfo{Available: available, Version: strings.TrimPrefix(r.Tag, "v"), Name: r.Name, Notes: r.Body, PublishedAt: r.Published, CurrentVersion: current}, nil
}

// Check periodically, but never install automatically or invoke a root command.
func (a *AppService) syncPeriodicUpdateChecker(enabled bool, hours int) {
	a.updaterMu.Lock()
	defer a.updaterMu.Unlock()
	hours = storage.NormalizeUpdateCheckHours(hours)
	if enabled && a.updaterCancel != nil && a.updaterHours == hours {
		return
	}
	if a.updaterCancel != nil {
		a.updaterCancel()
		a.updaterCancel = nil
	}
	a.updaterHours = 0
	if !enabled {
		return
	}
	parent := a.ctx
	if parent == nil {
		parent = context.Background()
	}
	ctx, cancel := context.WithCancel(parent)
	a.updaterCancel = cancel
	a.updaterHours = hours
	go a.periodicUpdateLoop(ctx, time.Duration(hours)*updateCheckUnit)
}
func (a *AppService) periodicUpdateLoop(ctx context.Context, interval time.Duration) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			check, cancel := context.WithTimeout(ctx, 20*time.Second)
			r, e := fetchRelease(check, updateClient(20*time.Second), releaseAPI)
			cancel()
			if e == nil && ctx.Err() == nil && a.app != nil {
				if info, e := releaseInfo(r, AppVersion); e == nil && info.Available {
					a.app.Event.Emit("splitix:update-available", *info)
				}
			}
		}
	}
}
func (a *AppService) CheckForUpdates() (*UpdateInfo, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	r, e := fetchRelease(ctx, updateClient(20*time.Second), releaseAPI)
	if e != nil {
		return nil, e
	}
	return releaseInfo(r, AppVersion)
}
func checksumExpected(text, name string) (string, error) {
	lines := strings.Split(strings.TrimSpace(text), "\n")
	if len(lines) != 1 {
		return "", errors.New("invalid checksum file")
	}
	f := strings.Fields(lines[0])
	if len(f) != 2 || strings.TrimPrefix(f[1], "*") != name {
		return "", errors.New("checksum filename mismatch")
	}
	b, e := hex.DecodeString(f[0])
	if e != nil || len(b) != sha256.Size {
		return "", errors.New("invalid SHA-256 checksum")
	}
	return strings.ToLower(f[0]), nil
}
func downloadURL(ctx context.Context, c *http.Client, u string) (*http.Response, error) {
	req, e := http.NewRequestWithContext(ctx, "GET", u, nil)
	if e != nil {
		return nil, e
	}
	req.Header.Set("User-Agent", "Splitix/"+AppVersion)
	res, e := c.Do(req)
	if e != nil {
		return nil, e
	}
	if res.StatusCode != 200 {
		res.Body.Close()
		return nil, fmt.Errorf("update download HTTP %d", res.StatusCode)
	}
	return res, nil
}
func verifiedDownload(ctx context.Context, c *http.Client, base string, asset releaseAsset, dir string) (string, error) {
	checksum, e := downloadURL(ctx, c, base+asset.Name+".sha256")
	if e != nil {
		return "", e
	}
	raw, e := io.ReadAll(io.LimitReader(checksum.Body, 4097))
	checksum.Body.Close()
	if e != nil || len(raw) > 4096 {
		return "", errors.New("invalid checksum response")
	}
	expected, e := checksumExpected(string(raw), asset.Name)
	if e != nil {
		return "", e
	}
	if asset.Digest != "" && asset.Digest != "sha256:"+expected {
		return "", errors.New("release asset digest mismatch")
	}
	res, e := downloadURL(ctx, c, base+asset.Name)
	if e != nil {
		return "", e
	}
	defer res.Body.Close()
	if res.ContentLength > maxPackageSize {
		return "", errors.New("update exceeds size limit")
	}
	file, e := os.CreateTemp(dir, ".download-")
	if e != nil {
		return "", e
	}
	tmp := file.Name()
	defer os.Remove(tmp)
	h := sha256.New()
	n, e := io.Copy(io.MultiWriter(file, h), io.LimitReader(res.Body, maxPackageSize+1))
	closeErr := file.Close()
	if e != nil || closeErr != nil || n != asset.Size || n > maxPackageSize || hex.EncodeToString(h.Sum(nil)) != expected {
		return "", errors.New("update size or SHA-256 verification failed")
	}
	target := filepath.Join(dir, asset.Name)
	if e = os.Rename(tmp, target); e != nil {
		return "", e
	}
	if e = os.WriteFile(target+".sha256", raw, 0600); e != nil {
		os.Remove(target)
		return "", e
	}
	return target, nil
}

// Compatibility method name: only downloads and verifies an Arch package.
// Installing must be a separate, explicit user action with pacman.
func (a *AppService) DownloadAndInstallUpdate() (string, error) {
	if runtime.GOOS != "linux" || runtime.GOARCH != "amd64" {
		return "", errors.New("download supported only on Linux x86_64")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 4*time.Minute)
	defer cancel()
	c := updateClient(4 * time.Minute)
	defer c.CloseIdleConnections()
	r, e := fetchRelease(ctx, c, releaseAPI)
	if e != nil {
		return "", e
	}
	info, e := releaseInfo(r, AppVersion)
	if e != nil {
		return "", e
	}
	if !info.Available {
		return "", errors.New("Splitix is already up to date")
	}
	asset, e := selectPackage(r)
	if e != nil {
		return "", e
	}
	cache, e := os.UserCacheDir()
	if e != nil {
		return "", e
	}
	parent := filepath.Join(cache, "splitix", "updates")
	if e = os.MkdirAll(parent, 0700); e != nil {
		return "", e
	}
	dir, e := os.MkdirTemp(parent, "release-")
	if e != nil {
		return "", e
	}
	path, e := verifiedDownload(ctx, c, releaseDownload+r.Tag+"/", asset, dir)
	if e != nil {
		_ = os.RemoveAll(dir)
		return "", e
	}
	return path, nil
}
func (a *AppService) RestartApp() error {
	return errors.New("close Splitix and install the verified package using pacman")
}
func (a *AppService) GetAppVersion() string { return AppVersion }
