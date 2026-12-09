package main

import (
	"context"
	"crypto/sha256"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
)

func TestSyncPeriodicUpdateCheckerLifecycle(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	svc := &AppService{ctx: ctx}

	// Enabling with 0 clamps to default 4h and starts background ticker goroutine.
	svc.syncPeriodicUpdateChecker(true, 0)
	svc.updaterMu.Lock()
	firstCancel := svc.updaterCancel
	firstHours := svc.updaterHours
	svc.updaterMu.Unlock()
	if firstCancel == nil || firstHours != 4 {
		t.Fatalf("expected updaterCancel non-nil and 4h default, got cancel=%v hours=%d", firstCancel != nil, firstHours)
	}

	// Idempotent call with identical hours leaves loop untouched.
	svc.syncPeriodicUpdateChecker(true, 4)
	svc.updaterMu.Lock()
	if svc.updaterCancel == nil || svc.updaterHours != 4 {
		svc.updaterMu.Unlock()
		t.Fatalf("expected ticker preserved at 4h, got cancel=%v hours=%d", svc.updaterCancel != nil, svc.updaterHours)
	}
	svc.updaterMu.Unlock()

	// Updating interval from 4h to 12h swaps to the new interval cleanly.
	svc.syncPeriodicUpdateChecker(true, 12)
	svc.updaterMu.Lock()
	if svc.updaterCancel == nil || svc.updaterHours != 12 {
		svc.updaterMu.Unlock()
		t.Fatalf("expected ticker interval updated to 12h, got cancel=%v hours=%d", svc.updaterCancel != nil, svc.updaterHours)
	}
	svc.updaterMu.Unlock()

	// Disabling cancels and clears ticker loop cleanly.
	svc.syncPeriodicUpdateChecker(false, 12)
	svc.updaterMu.Lock()
	if svc.updaterCancel != nil || svc.updaterHours != 0 {
		svc.updaterMu.Unlock()
		t.Fatalf("expected updaterCancel cleared when disabled, got cancel=%v hours=%d", svc.updaterCancel != nil, svc.updaterHours)
	}
	svc.updaterMu.Unlock()

	// Re-enabling starts fresh loop at chosen hours without restarting app.
	svc.syncPeriodicUpdateChecker(true, 1)
	svc.updaterMu.Lock()
	if svc.updaterCancel == nil || svc.updaterHours != 1 {
		svc.updaterMu.Unlock()
		t.Fatalf("expected ticker restarted at 1h, got cancel=%v hours=%d", svc.updaterCancel != nil, svc.updaterHours)
	}
	svc.updaterMu.Unlock()

	svc.syncPeriodicUpdateChecker(false, 0)
}

func TestReleaseVersions(t *testing.T) {
	for _, tc := range []struct {
		tag, current string
		newer        bool
	}{
		{"v0.3.0", "0.2.3", true}, {"v0.10.0", "0.9.9", true}, {"v0.3.0", "0.3.0", false}, {"v0.2.3", "0.3.0", false},
	} {
		got, err := newerVersion(tc.tag, tc.current)
		if err != nil || got != tc.newer {
			t.Fatalf("%v: %v %v", tc, got, err)
		}
	}
	if _, err := newerVersion("v0.3.0-rc1", "0.2.3"); err == nil {
		t.Fatal("accepted prerelease")
	}
}

func TestSelectPackage(t *testing.T) {
	name := "splitix-0.3.0-2-x86_64.pkg.tar.zst"
	r := projectRelease{Tag: "v0.3.0", Assets: []releaseAsset{
		{Name: "splitix-0.3.0-1-aarch64.pkg.tar.zst", Size: 1},
		{Name: "splitix-0.3.0-3-x86_64.pkg.tar.zst", Size: 1},
		{Name: name, Size: 1}, {Name: name + ".sha256", Size: 100},
	}}
	got, err := selectPackage(r)
	if err != nil || got.Name != name {
		t.Fatalf("selected %v, %v", got, err)
	}
}

func TestVerifiedPackageDownload(t *testing.T) {
	const name = "splitix-0.3.0-1-x86_64.pkg.tar.zst"
	data := []byte("synthetic package test data")
	digest := fmt.Sprintf("%x", sha256.Sum256(data))
	for _, tc := range []struct {
		name, checksum, assetDigest string
		bad                         bool
	}{
		{"valid", digest + "  " + name + "\n", "sha256:" + digest, false},
		{"wrong filename", digest + "  different.pkg\n", "", true},
		{"wrong content hash", fmt.Sprintf("%064x", 0) + "  " + name + "\n", "", true},
		{"wrong API digest", digest + "  " + name + "\n", "sha256:" + fmt.Sprintf("%064x", 0), true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				switch r.URL.Path {
				case "/" + name:
					w.Write(data)
				case "/" + name + ".sha256":
					fmt.Fprint(w, tc.checksum)
				default:
					http.NotFound(w, r)
				}
			}))
			defer srv.Close()
			dir := t.TempDir()
			got, err := verifiedDownload(context.Background(), srv.Client(), srv.URL+"/", releaseAsset{Name: name, Size: int64(len(data)), Digest: tc.assetDigest}, dir)
			if tc.bad {
				if err == nil {
					t.Fatal("unverified package accepted")
				}
				if _, err := os.Stat(filepath.Join(dir, name)); !os.IsNotExist(err) {
					t.Fatal("unverified file retained")
				}
			} else {
				if err != nil {
					t.Fatal(err)
				}
				b, err := os.ReadFile(got)
				if err != nil || string(b) != string(data) {
					t.Fatalf("download mismatch: %v", err)
				}
			}
		})
	}
}
