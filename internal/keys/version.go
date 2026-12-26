package keys

import (
	"encoding/json"
	"fmt"
	"net/http"
	"runtime"
	"strings"
	"time"
)

// AppVersion is the installed application version, optionally overridden at build time via:
// -ldflags "-X key-sender/internal/keys.AppVersion=..."
var AppVersion = "0.2.2"

// AppWebsiteURL is the official application website URL.
const AppWebsiteURL = "https://www.modelai.website"

// ReleasesRepo is the GitHub owner/repo hosting release downloads.
const ReleasesRepo = "Abdullah-Hamad-Almousa/Linux-Key-F13-F24"

var (
	releasesAPIBaseURL = "https://api.github.com"
	releasesHTTPClient = &http.Client{Timeout: 10 * time.Second}
)

// VersionInfo describes the running application version, platform, and repository URLs.
type VersionInfo struct {
	Current     string
	OS          string
	Arch        string
	RepoURL     string
	ReleasesURL string
	WebsiteURL  string
}

// ReleaseAsset describes a downloadable file attached to a GitHub release.
type ReleaseAsset struct {
	Name        string
	DownloadURL string
	Size        int64
}

// ReleaseInfo describes a published GitHub release and its downloadable assets.
type ReleaseInfo struct {
	TagName     string
	Name        string
	Body        string
	PublishedAt string
	HTMLURL     string
	Prerelease  bool
	Assets      []ReleaseAsset
}

type githubReleaseDTO struct {
	TagName     string             `json:"tag_name"`
	Name        string             `json:"name"`
	Body        string             `json:"body"`
	PublishedAt string             `json:"published_at"`
	HTMLURL     string             `json:"html_url"`
	Draft       bool               `json:"draft"`
	Prerelease  bool               `json:"prerelease"`
	Assets      []githubAssetDTO   `json:"assets"`
}

type githubAssetDTO struct {
	Name               string `json:"name"`
	BrowserDownloadURL string `json:"browser_download_url"`
	Size               int64  `json:"size"`
}

func normalizeVersion(v string) string {
	trimmed := strings.TrimSpace(v)
	trimmed = strings.TrimPrefix(trimmed, "v")
	trimmed = strings.TrimPrefix(trimmed, "V")
	if trimmed == "" {
		return "0.2.2"
	}
	return trimmed
}

// AppInfo returns metadata about the currently running build and platform.
func (s *KeyService) AppInfo() VersionInfo {
	repoURL := "https://github.com/" + ReleasesRepo
	return VersionInfo{
		Current:     normalizeVersion(AppVersion),
		OS:          runtime.GOOS,
		Arch:        runtime.GOARCH,
		RepoURL:     repoURL,
		ReleasesURL: repoURL + "/releases",
		WebsiteURL:  AppWebsiteURL,
	}
}

// Releases fetches up to 10 published (non-draft) releases from GitHub.
func (s *KeyService) Releases() ([]ReleaseInfo, error) {
	url := strings.TrimRight(releasesAPIBaseURL, "/") + "/repos/" + ReleasesRepo + "/releases?per_page=10"
	req, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return nil, fmt.Errorf("create releases request: %w", err)
	}
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("User-Agent", "key-sender/"+normalizeVersion(AppVersion))

	resp, err := releasesHTTPClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("fetch releases: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("github releases API returned status %d", resp.StatusCode)
	}

	var raw []githubReleaseDTO
	if err := json.NewDecoder(resp.Body).Decode(&raw); err != nil {
		return nil, fmt.Errorf("decode releases response: %w", err)
	}

	releases := make([]ReleaseInfo, 0, len(raw))
	for _, item := range raw {
		if item.Draft {
			continue
		}
		assets := make([]ReleaseAsset, 0, len(item.Assets))
		for _, a := range item.Assets {
			assets = append(assets, ReleaseAsset{
				Name:        a.Name,
				DownloadURL: a.BrowserDownloadURL,
				Size:        a.Size,
			})
		}
		releases = append(releases, ReleaseInfo{
			TagName:     item.TagName,
			Name:        item.Name,
			Body:        item.Body,
			PublishedAt: item.PublishedAt,
			HTMLURL:     item.HTMLURL,
			Prerelease:  item.Prerelease,
			Assets:      assets,
		})
	}
	return releases, nil
}
