package keys

import (
	"strings"
	"testing"
)

func TestFormatDesktopEntry(t *testing.T) {
	entry := formatDesktopEntry(`/opt/my apps/$bin/"key-sender"\`)
	if !strings.Contains(entry, "[Desktop Entry]\n") {
		t.Fatalf("missing [Desktop Entry] header: %q", entry)
	}
	wantExec := `Exec="/opt/my apps/\$bin/\"key-sender\"\\"`
	if !strings.Contains(entry, wantExec) {
		t.Fatalf("entry missing expected Exec line %q:\n%s", wantExec, entry)
	}
	if !strings.Contains(entry, "X-GNOME-Autostart-enabled=true") {
		t.Fatalf("missing X-GNOME-Autostart-enabled=true:\n%s", entry)
	}
}

func TestIsDesktopEntryEnabled(t *testing.T) {
	tests := []struct {
		name    string
		content string
		want    bool
	}{
		{
			name:    "normal",
			content: "[Desktop Entry]\nName=MAIKeys\nX-GNOME-Autostart-enabled=true\n",
			want:    true,
		},
		{
			name:    "no flag defaults enabled",
			content: "[Desktop Entry]\nName=MAIKeys\n",
			want:    true,
		},
		{
			name:    "hidden true",
			content: "[Desktop Entry]\nHidden=true\n",
			want:    false,
		},
		{
			name:    "gnome disabled",
			content: "[Desktop Entry]\n  X-GNOME-Autostart-enabled=false  \n",
			want:    false,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := isDesktopEntryEnabled([]byte(tc.content)); got != tc.want {
				t.Errorf("isDesktopEntryEnabled() = %v, want %v", got, tc.want)
			}
		})
	}
}

func TestFormatLaunchAgentPlist(t *testing.T) {
	plist, err := formatLaunchAgentPlist("io.example.App&Test", "/Applications/A & <B>/key-sender")
	if err != nil {
		t.Fatalf("formatLaunchAgentPlist() error: %v", err)
	}
	if !strings.Contains(plist, "<string>io.example.App&amp;Test</string>") {
		t.Fatalf("label not XML-escaped:\n%s", plist)
	}
	if !strings.Contains(plist, "<string>/Applications/A &amp; &lt;B&gt;/key-sender</string>") {
		t.Fatalf("execPath not XML-escaped:\n%s", plist)
	}
	if !strings.Contains(plist, "<key>RunAtLoad</key>\n  <true/>") {
		t.Fatalf("missing RunAtLoad true:\n%s", plist)
	}
}
