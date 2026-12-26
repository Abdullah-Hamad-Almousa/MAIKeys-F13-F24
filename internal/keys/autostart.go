package keys

import (
	"bytes"
	"encoding/xml"
	"strings"
)

// AutostartStatus reports whether login autostart is supported and currently enabled.
type AutostartStatus struct {
	Supported bool
	Enabled   bool
	Reason    string
}

// GetAutostart returns the current start-on-login state for the running platform.
func (s *KeyService) GetAutostart() AutostartStatus {
	return getPlatformAutostart()
}

// SetAutostart enables or disables start-on-login for the current user.
func (s *KeyService) SetAutostart(enabled bool) (AutostartStatus, error) {
	return setPlatformAutostart(enabled)
}

func quoteDesktopExec(execPath string) string {
	var b strings.Builder
	b.Grow(len(execPath) + 4)
	b.WriteByte('"')
	for i := 0; i < len(execPath); i++ {
		switch c := execPath[i]; c {
		case '\\', '"', '`', '$':
			b.WriteByte('\\')
			b.WriteByte(c)
		default:
			b.WriteByte(c)
		}
	}
	b.WriteByte('"')
	return b.String()
}

func formatDesktopEntry(execPath string) string {
	return "[Desktop Entry]\n" +
		"Type=Application\n" +
		"Version=1.0\n" +
		"Name=MAIKeys\n" +
		"Comment=Send F13-F24 virtual keyboard events\n" +
		"Exec=" + quoteDesktopExec(execPath) + "\n" +
		"Icon=key-sender\n" +
		"Terminal=false\n" +
		"Categories=Utility;\n" +
		"StartupNotify=false\n" +
		"X-GNOME-Autostart-enabled=true\n"
}

func isDesktopEntryEnabled(content []byte) bool {
	lines := strings.Split(string(content), "\n")
	for _, raw := range lines {
		line := strings.TrimSpace(raw)
		if line == "Hidden=true" || line == "X-GNOME-Autostart-enabled=false" {
			return false
		}
	}
	return true
}

func formatLaunchAgentPlist(label, execPath string) (string, error) {
	var escapedLabel, escapedExec bytes.Buffer
	if err := xml.EscapeText(&escapedLabel, []byte(label)); err != nil {
		return "", err
	}
	if err := xml.EscapeText(&escapedExec, []byte(execPath)); err != nil {
		return "", err
	}

	return `<?xml version="1.0" encoding="UTF-8"?>` + "\n" +
		`<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">` + "\n" +
		`<plist version="1.0">` + "\n" +
		`<dict>` + "\n" +
		`  <key>Label</key>` + "\n" +
		`  <string>` + escapedLabel.String() + `</string>` + "\n" +
		`  <key>ProgramArguments</key>` + "\n" +
		`  <array>` + "\n" +
		`    <string>` + escapedExec.String() + `</string>` + "\n" +
		`  </array>` + "\n" +
		`  <key>RunAtLoad</key>` + "\n" +
		`  <true/>` + "\n" +
		`  <key>KeepAlive</key>` + "\n" +
		`  <false/>` + "\n" +
		`</dict>` + "\n" +
		`</plist>` + "\n", nil
}
