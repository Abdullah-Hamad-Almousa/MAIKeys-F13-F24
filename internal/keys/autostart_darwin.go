//go:build darwin

package keys

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
)

const darwinLaunchAgentLabel = "io.github.abdullah_hamad_almousa.KeySender"

func darwinLaunchAgentPath() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("resolve home directory: %w", err)
	}
	return filepath.Join(home, "Library", "LaunchAgents", darwinLaunchAgentLabel+".plist"), nil
}

func getPlatformAutostart() AutostartStatus {
	plistPath, err := darwinLaunchAgentPath()
	if err != nil {
		return AutostartStatus{Supported: false, Enabled: false, Reason: err.Error()}
	}

	if _, err := os.Stat(plistPath); err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return AutostartStatus{Supported: true, Enabled: false}
		}
		return AutostartStatus{Supported: true, Enabled: false, Reason: err.Error()}
	}

	return AutostartStatus{Supported: true, Enabled: true}
}

func setPlatformAutostart(enabled bool) (AutostartStatus, error) {
	plistPath, err := darwinLaunchAgentPath()
	if err != nil {
		return AutostartStatus{Supported: false, Enabled: false, Reason: err.Error()}, err
	}

	if !enabled {
		if err := os.Remove(plistPath); err != nil && !errors.Is(err, os.ErrNotExist) {
			return getPlatformAutostart(), fmt.Errorf("remove LaunchAgent plist: %w", err)
		}
		return AutostartStatus{Supported: true, Enabled: false}, nil
	}

	exe, err := os.Executable()
	if err != nil {
		return getPlatformAutostart(), fmt.Errorf("resolve executable path: %w", err)
	}
	if resolved, err := filepath.EvalSymlinks(exe); err == nil && resolved != "" {
		exe = resolved
	}

	plist, err := formatLaunchAgentPlist(darwinLaunchAgentLabel, exe)
	if err != nil {
		return getPlatformAutostart(), fmt.Errorf("format LaunchAgent plist: %w", err)
	}

	if err := os.MkdirAll(filepath.Dir(plistPath), 0o755); err != nil {
		return getPlatformAutostart(), fmt.Errorf("create LaunchAgents directory: %w", err)
	}
	if err := os.WriteFile(plistPath, []byte(plist), 0o644); err != nil {
		return getPlatformAutostart(), fmt.Errorf("write LaunchAgent plist: %w", err)
	}

	return AutostartStatus{Supported: true, Enabled: true}, nil
}
