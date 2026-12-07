package tun

import (
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"syscall"
)

func GetRunningProcesses() ([]ProcessAppInfo, error) {
	entries, err := os.ReadDir("/proc")
	if err != nil {
		return nil, err
	}
	uid := uint32(os.Getuid())
	seen := make(map[string]bool)
	apps := make([]ProcessAppInfo, 0)
	for _, ent := range entries {
		pid, err := strconv.ParseUint(ent.Name(), 10, 32)
		if err != nil || pid == 0 || pid == uint64(os.Getpid()) {
			continue
		}
		dir := filepath.Join("/proc", ent.Name())
		info, err := os.Stat(dir)
		if err != nil {
			continue
		}
		st, ok := info.Sys().(*syscall.Stat_t)
		if !ok || st.Uid != uid {
			continue
		}
		exe, err := os.Readlink(filepath.Join(dir, "exe"))
		if err != nil || !filepath.IsAbs(exe) || strings.HasSuffix(exe, " (deleted)") || seen[exe] {
			continue
		}
		seen[exe] = true
		apps = append(apps, ProcessAppInfo{PID: uint32(pid), Name: filepath.Base(exe), Path: exe})
	}
	sort.Slice(apps, func(i, j int) bool { return apps[i].Path < apps[j].Path })
	return apps, nil
}
