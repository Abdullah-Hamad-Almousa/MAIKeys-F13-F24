package keys

import (
	"net/http"
	"net/http/httptest"
	"runtime"
	"testing"
)

func TestNormalizeVersion(t *testing.T) {
	tests := []struct {
		in   string
		want string
	}{
		{"v1.2.3", "1.2.3"},
		{"V0.5.0", "0.5.0"},
		{"  v2.0.0  ", "2.0.0"},
		{"0.1.0", "0.1.0"},
		{"", "0.2.2"},
		{"   ", "0.2.2"},
		{"v", "0.2.2"},
	}
	for _, tc := range tests {
		if got := normalizeVersion(tc.in); got != tc.want {
			t.Errorf("normalizeVersion(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}
}

func TestKeyServiceAppInfo(t *testing.T) {
	orig := AppVersion
	t.Cleanup(func() { AppVersion = orig })

	AppVersion = "v1.4.2"
	svc := NewKeyService()
	info := svc.AppInfo()

	if info.Current != "1.4.2" {
		t.Fatalf("Current = %q, want %q", info.Current, "1.4.2")
	}
	if info.OS != runtime.GOOS {
		t.Fatalf("OS = %q, want %q", info.OS, runtime.GOOS)
	}
	if info.Arch != runtime.GOARCH {
		t.Fatalf("Arch = %q, want %q", info.Arch, runtime.GOARCH)
	}
	wantRepo := "https://github.com/" + ReleasesRepo
	if info.RepoURL != wantRepo {
		t.Fatalf("RepoURL = %q, want %q", info.RepoURL, wantRepo)
	}
	if info.ReleasesURL != wantRepo+"/releases" {
		t.Fatalf("ReleasesURL = %q, want %q", info.ReleasesURL, wantRepo+"/releases")
	}
	if info.WebsiteURL != AppWebsiteURL {
		t.Fatalf("WebsiteURL = %q, want %q", info.WebsiteURL, AppWebsiteURL)
	}
}

func TestKeyServiceReleasesSuccessFiltersDrafts(t *testing.T) {
	var gotAccept, gotUA, gotPath string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotAccept = r.Header.Get("Accept")
		gotUA = r.Header.Get("User-Agent")
		gotPath = r.URL.RequestURI()
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`[
			{
				"tag_name": "v0.2.0-draft",
				"name": "Draft",
				"draft": true,
				"prerelease": false,
				"assets": []
			},
			{
				"tag_name": "v0.1.0",
				"name": "Key Sender v0.1.0",
				"body": "Initial release",
				"published_at": "2026-12-20T12:00:00Z",
				"html_url": "https://github.com/Abdullah-Hamad-Almousa/Linux-Key-F13-F24/releases/tag/v0.1.0",
				"draft": false,
				"prerelease": false,
				"assets": [
					{
						"name": "key-sender-linux-x86_64.AppImage",
						"browser_download_url": "https://example.com/key-sender-linux-x86_64.AppImage",
						"size": 123456
					}
				]
			}
		]`))
	}))
	defer srv.Close()

	origBase := releasesAPIBaseURL
	origClient := releasesHTTPClient
	origVer := AppVersion
	t.Cleanup(func() {
		releasesAPIBaseURL = origBase
		releasesHTTPClient = origClient
		AppVersion = origVer
	})
	releasesAPIBaseURL = srv.URL
	releasesHTTPClient = srv.Client()
	AppVersion = "v0.1.0"

	svc := NewKeyService()
	releases, err := svc.Releases()
	if err != nil {
		t.Fatalf("Releases() unexpected error: %v", err)
	}
	if gotAccept != "application/vnd.github+json" {
		t.Errorf("Accept = %q, want application/vnd.github+json", gotAccept)
	}
	if gotUA != "key-sender/0.1.0" {
		t.Errorf("User-Agent = %q, want key-sender/0.1.0", gotUA)
	}
	wantPath := "/repos/" + ReleasesRepo + "/releases?per_page=10"
	if gotPath != wantPath {
		t.Errorf("path = %q, want %q", gotPath, wantPath)
	}
	if len(releases) != 1 {
		t.Fatalf("len(releases) = %d, want 1", len(releases))
	}
	if releases[0].TagName != "v0.1.0" || releases[0].Name != "Key Sender v0.1.0" {
		t.Errorf("unexpected release metadata: %+v", releases[0])
	}
	if len(releases[0].Assets) != 1 || releases[0].Assets[0].Size != 123456 {
		t.Errorf("unexpected assets: %+v", releases[0].Assets)
	}
}

func TestKeyServiceReleasesEmptyAndError(t *testing.T) {
	t.Run("empty", func(t *testing.T) {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`[]`))
		}))
		defer srv.Close()

		origBase, origClient := releasesAPIBaseURL, releasesHTTPClient
		t.Cleanup(func() {
			releasesAPIBaseURL = origBase
			releasesHTTPClient = origClient
		})
		releasesAPIBaseURL = srv.URL
		releasesHTTPClient = srv.Client()

		releases, err := NewKeyService().Releases()
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if len(releases) != 0 {
			t.Fatalf("len(releases) = %d, want 0", len(releases))
		}
	})

	t.Run("http_500", func(t *testing.T) {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			http.Error(w, "boom", http.StatusInternalServerError)
		}))
		defer srv.Close()

		origBase, origClient := releasesAPIBaseURL, releasesHTTPClient
		t.Cleanup(func() {
			releasesAPIBaseURL = origBase
			releasesHTTPClient = origClient
		})
		releasesAPIBaseURL = srv.URL
		releasesHTTPClient = srv.Client()

		if _, err := NewKeyService().Releases(); err == nil {
			t.Fatal("expected error for HTTP 500, got nil")
		}
	})
}
