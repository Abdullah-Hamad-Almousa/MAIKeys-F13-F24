//go:build linux || freebsd

package keys

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

const unixAutostartDesktopFile = "key-sender.desktop"

type unixAutostartEnv struct {
	getenv      func(string) string
	userHomeDir func() (string, error)
	executable  func() (string, error)
}

func defaultUnixAutostartEnv() unixAutostartEnv {
	return unixAutostartEnv{
		getenv:      os.Getenv,
		userHomeDir: os.UserHomeDir,
		executable:  os.Executable,
	}
}

func (e unixAutostartEnv) desktopPath() (string, error) {
	configDir := strings.TrimSpace(e.getenv("XDG_CONFIG_HOME"))
	if configDir == "" {
		home, err := e.userHomeDir()
		if err != nil {
			return "", fmt.Errorf("resolve home directory: %w", err)
		}
		configDir = filepath.Join(home, ".config")
	}
	return filepath.Join(configDir, "autostart", unixAutostartDesktopFile), nil
}

func (e unixAutostartEnv) execPath() (string, error) {
	if appImage := strings.TrimSpace(e.getenv("APPIMAGE")); appImage != "" {
		return appImage, nil
	}
	exe, err := e.executable()
	if err != nil {
		return "", fmt.Errorf("resolve executable path: %w", err)
	}
	if resolved, err := filepath.EvalSymlinks(exe); err == nil && resolved != "" {
		return resolved, nil
	}
	return exe, nil
}

func getUnixAutostart(e unixAutostartEnv) AutostartStatus {
	if strings.TrimSpace(e.getenv("FLATPAK_ID")) != "" {
		return AutostartStatus{
			Supported: false,
			Enabled:   false,
			Reason:    "Manage startup apps in your desktop system settings for Flatpak",
		}
	}

	desktopPath, err := e.desktopPath()
	if err != nil {
		return AutostartStatus{
			Supported: false,
			Enabled:   false,
			Reason:    err.Error(),
		}
	}

	data, err := os.ReadFile(desktopPath)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return AutostartStatus{Supported: true, Enabled: false}
		}
		return AutostartStatus{Supported: true, Enabled: false, Reason: err.Error()}
	}

	return AutostartStatus{
		Supported: true,
		Enabled:   isDesktopEntryEnabled(data),
	}
}

func setUnixAutostart(e unixAutostartEnv, enabled bool) (AutostartStatus, error) {
	if strings.TrimSpace(e.getenv("FLATPAK_ID")) != "" {
		st := AutostartStatus{
			Supported: false,
			Enabled:   false,
			Reason:    "Manage startup apps in your desktop system settings for Flatpak",
		}
		return st, errors.New(st.Reason)
	}

	desktopPath, err := e.desktopPath()
	if err != nil {
		return AutostartStatus{Supported: false, Enabled: false, Reason: err.Error()}, err
	}

	if !enabled {
		if err := os.Remove(desktopPath); err != nil && !errors.Is(err, os.ErrNotExist) {
			return getUnixAutostart(e), fmt.Errorf("remove autostart entry: %w", err)
		}
		return AutostartStatus{Supported: true, Enabled: false}, nil
	}

	execPath, err := e.execPath()
	if err != nil {
		return getUnixAutostart(e), err
	}

	if err := os.MkdirAll(filepath.Dir(desktopPath), 0o755); err != nil {
		return getUnixAutostart(e), fmt.Errorf("create autostart directory: %w", err)
	}

	content := formatDesktopEntry(execPath)
	if err := os.WriteFile(desktopPath, []byte(content), 0o644); err != nil {
		return getUnixAutostart(e), fmt.Errorf("write autostart entry: %w", err)
	}

	return AutostartStatus{Supported: true, Enabled: true}, nil
}

func getPlatformAutostart() AutostartStatus {
	return getUnixAutostart(defaultUnixAutostartEnv())
}

func setPlatformAutostart(enabled bool) (AutostartStatus, error) {
	return setUnixAutostart(defaultUnixAutostartEnv(), enabled)
}
