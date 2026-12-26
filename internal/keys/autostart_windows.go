//go:build windows

package keys

import (
	"errors"
	"fmt"
	"os"
	"strings"

	"golang.org/x/sys/windows/registry"
)

const (
	winRunKeyPath   = `Software\Microsoft\Windows\CurrentVersion\Run`
	winRunValueName = "MAIKeys"
)

func getPlatformAutostart() AutostartStatus {
	k, err := registry.OpenKey(registry.CURRENT_USER, winRunKeyPath, registry.QUERY_VALUE)
	if err != nil {
		if errors.Is(err, registry.ErrNotExist) {
			return AutostartStatus{Supported: true, Enabled: false}
		}
		return AutostartStatus{Supported: true, Enabled: false, Reason: err.Error()}
	}
	defer k.Close()

	val, _, err := k.GetStringValue(winRunValueName)
	if err != nil {
		if errors.Is(err, registry.ErrNotExist) {
			return AutostartStatus{Supported: true, Enabled: false}
		}
		return AutostartStatus{Supported: true, Enabled: false, Reason: err.Error()}
	}

	if strings.TrimSpace(val) == "" {
		return AutostartStatus{Supported: true, Enabled: false}
	}

	return AutostartStatus{Supported: true, Enabled: true}
}

func setPlatformAutostart(enabled bool) (AutostartStatus, error) {
	if enabled {
		exe, err := os.Executable()
		if err != nil {
			return getPlatformAutostart(), fmt.Errorf("resolve executable path: %w", err)
		}
		k, _, err := registry.CreateKey(registry.CURRENT_USER, winRunKeyPath, registry.SET_VALUE)
		if err != nil {
			return getPlatformAutostart(), fmt.Errorf("open Run registry key: %w", err)
		}
		defer k.Close()

		if err := k.SetStringValue(winRunValueName, `"`+exe+`"`); err != nil {
			return getPlatformAutostart(), fmt.Errorf("set Run registry value: %w", err)
		}
		return AutostartStatus{Supported: true, Enabled: true}, nil
	}

	k, err := registry.OpenKey(registry.CURRENT_USER, winRunKeyPath, registry.SET_VALUE)
	if err != nil {
		if errors.Is(err, registry.ErrNotExist) {
			return AutostartStatus{Supported: true, Enabled: false}, nil
		}
		return getPlatformAutostart(), fmt.Errorf("open Run registry key: %w", err)
	}
	defer k.Close()

	if err := k.DeleteValue(winRunValueName); err != nil && !errors.Is(err, registry.ErrNotExist) {
		return getPlatformAutostart(), fmt.Errorf("delete Run registry value: %w", err)
	}
	return AutostartStatus{Supported: true, Enabled: false}, nil
}
