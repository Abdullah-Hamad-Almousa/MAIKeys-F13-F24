//go:build linux || freebsd

package keys

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestUnixAutostartEnableDisableAndEnvPrecedence(t *testing.T) {
	tmpDir := t.TempDir()
	envVars := map[string]string{
		"XDG_CONFIG_HOME": tmpDir,
	}
	env := unixAutostartEnv{
		getenv:      func(k string) string { return envVars[k] },
		userHomeDir: func() (string, error) { return tmpDir, nil },
		executable:  func() (string, error) { return "/usr/local/bin/key-sender", nil },
	}

	// Initially disabled.
	if st := getUnixAutostart(env); !st.Supported || st.Enabled {
		t.Fatalf("initial status = %+v, want Supported:true Enabled:false", st)
	}

	// Idempotent disable when file does not exist.
	if st, err := setUnixAutostart(env, false); err != nil || !st.Supported || st.Enabled {
		t.Fatalf("idempotent disable = (%+v, %v), want Supported:true Enabled:false err:nil", st, err)
	}

	// Enable writes desktop entry using executable path.
	if st, err := setUnixAutostart(env, true); err != nil || !st.Supported || !st.Enabled {
		t.Fatalf("enable = (%+v, %v), want Supported:true Enabled:true err:nil", st, err)
	}

	desktopPath := filepath.Join(tmpDir, "autostart", unixAutostartDesktopFile)
	data, err := os.ReadFile(desktopPath)
	if err != nil {
		t.Fatalf("read desktop entry: %v", err)
	}
	if !strings.Contains(string(data), `Exec="/usr/local/bin/key-sender"`) {
		t.Fatalf("unexpected desktop entry:\n%s", string(data))
	}

	// Get reflects enabled.
	if st := getUnixAutostart(env); !st.Supported || !st.Enabled {
		t.Fatalf("enabled status = %+v, want Supported:true Enabled:true", st)
	}

	// APPIMAGE takes precedence over os.Executable().
	envVars["APPIMAGE"] = "/home/user/Applications/MAIKeys.AppImage"
	if _, err := setUnixAutostart(env, true); err != nil {
		t.Fatalf("enable with APPIMAGE: %v", err)
	}
	data, err = os.ReadFile(desktopPath)
	if err != nil {
		t.Fatalf("read desktop entry (APPIMAGE): %v", err)
	}
	if !strings.Contains(string(data), `Exec="/home/user/Applications/MAIKeys.AppImage"`) {
		t.Fatalf("expected APPIMAGE exec path:\n%s", string(data))
	}

	// Disable removes desktop entry.
	if st, err := setUnixAutostart(env, false); err != nil || !st.Supported || st.Enabled {
		t.Fatalf("disable = (%+v, %v), want Supported:true Enabled:false err:nil", st, err)
	}
	if _, err := os.Stat(desktopPath); !os.IsNotExist(err) {
		t.Fatalf("expected desktop file removed, stat err = %v", err)
	}

	// FLATPAK_ID marks autostart unsupported.
	envVars["FLATPAK_ID"] = "io.github.abdullah_hamad_almousa.KeySender"
	if st := getUnixAutostart(env); st.Supported || st.Enabled || st.Reason == "" {
		t.Fatalf("flatpak get = %+v, want Supported:false Enabled:false non-empty Reason", st)
	}
	if st, err := setUnixAutostart(env, true); err == nil || st.Supported {
		t.Fatalf("flatpak set = (%+v, %v), want error and Supported:false", st, err)
	}
}
