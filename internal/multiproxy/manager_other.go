//go:build !linux

package multiproxy

import (
	"changeme/internal/core"
	"errors"
)

type Manager struct{}

func (*Manager) Start(string, int, int, string) error {
	return errors.New("native VPN profiles require Linux")
}
func (*Manager) Stop() error     { return nil }
func (*Manager) IsRunning() bool { return false }
func (*Manager) Traffic() (core.TrafficStats, error) {
	return core.TrafficStats{}, errors.New("native VPN profiles require Linux")
}
