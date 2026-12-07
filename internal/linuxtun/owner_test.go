//go:build linux

package linuxtun

import (
	"net"
	"os"
	"slices"
	"testing"
)

func TestLocalListenerPaths(t *testing.T) {
	l, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer l.Close()
	path, err := os.Readlink("/proc/self/exe")
	if err != nil {
		t.Fatal(err)
	}
	paths, err := LocalListenerPaths(uint32(os.Getuid()), l.Addr().(*net.TCPAddr).Port)
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Contains(paths, path) {
		t.Fatalf("socket owner not detected: %v", paths)
	}
}
