package api

import (
	"fmt"
	"slices"
	"strings"
	"time"

	goversion "github.com/hashicorp/go-version"
	"github.com/libtnb/utils/env"
)

type Version struct {
	CreatedAt   time.Time         `json:"created_at"`
	UpdatedAt   time.Time         `json:"updated_at"`
	Type        string            `json:"type"`
	Version     string            `json:"version"`
	Description string            `json:"description"`
	Downloads   []VersionDownload `json:"downloads"`
}

type VersionDownload struct {
	URL      string `json:"url"`
	Arch     string `json:"arch"`
	Checksum string `json:"checksum"`
}

type Versions []Version

type githubRelease struct {
	TagName     string    `json:"tag_name"`
	Body        string    `json:"body"`
	Draft       bool      `json:"draft"`
	Prerelease  bool      `json:"prerelease"`
	CreatedAt   time.Time `json:"created_at"`
	PublishedAt time.Time `json:"published_at"`
	Assets      []struct {
		Name               string `json:"name"`
		BrowserDownloadURL string `json:"browser_download_url"`
	} `json:"assets"`
}

func (r *API) fetchGitHubReleases() ([]Version, error) {
	var releases []githubRelease
	resp, err := r.client.R().
		SetHeader("Accept", "application/vnd.github+json").
		SetQueryParam("per_page", "30").
		SetResult(&releases).
		Get(r.releaseBaseURL)
	if err != nil {
		return nil, err
	}
	if !resp.IsStatusSuccess() {
		return nil, fmt.Errorf("failed to get releases: %s", resp.String())
	}

	versions := make([]Version, 0, len(releases))
	for _, rel := range releases {
		if rel.Draft {
			continue
		}

		ver := strings.TrimPrefix(rel.TagName, "v")
		if ver == "" {
			continue
		}

		var checksumURL string
		for _, a := range rel.Assets {
			if strings.HasSuffix(a.Name, "checksums.txt") {
				checksumURL = a.BrowserDownloadURL
				break
			}
		}

		var downloads []VersionDownload
		for _, a := range rel.Assets {
			var arch string
			switch {
			case strings.HasSuffix(a.Name, "_linux_amd64.zip"):
				arch = "amd64"
			case strings.HasSuffix(a.Name, "_linux_arm64.zip"):
				arch = "arm64"
			default:
				continue
			}

			cs := checksumURL
			for _, ca := range rel.Assets {
				if ca.Name == a.Name+".sha256" {
					cs = ca.BrowserDownloadURL
					break
				}
			}

			downloads = append(downloads, VersionDownload{
				URL:      a.BrowserDownloadURL,
				Arch:     arch,
				Checksum: cs,
			})
		}

		updatedAt := rel.PublishedAt
		if updatedAt.IsZero() {
			updatedAt = rel.CreatedAt
		}

		typ := "stable"
		if rel.Prerelease {
			typ = "beta"
		}

		versions = append(versions, Version{
			CreatedAt:   rel.CreatedAt,
			UpdatedAt:   updatedAt,
			Type:        typ,
			Version:     ver,
			Description: rel.Body,
			Downloads:   downloads,
		})
	}

	return versions, nil
}

// LatestVersion 返回最新版本
func (r *API) LatestVersion(channel string) (*Version, error) {
	all, err := r.fetchGitHubReleases()
	if err != nil {
		return nil, err
	}

	arch := "amd64"
	if env.IsArm() {
		arch = "arm64"
	}

	for _, item := range all {
		if channel == "stable" && item.Type != "stable" {
			continue
		}
		item.Downloads = slices.DeleteFunc(item.Downloads, func(d VersionDownload) bool {
			return d.Arch != arch
		})
		return &item, nil
	}

	return nil, fmt.Errorf("no %s release found", channel)
}

// IntermediateVersions 返回当前版本之后的所有版本
func (r *API) IntermediateVersions(channel string) (*Versions, error) {
	all, err := r.fetchGitHubReleases()
	if err != nil {
		return nil, err
	}

	current, err := goversion.NewVersion(r.panelVersion)
	if err != nil {
		return nil, fmt.Errorf("invalid panel version %q: %w", r.panelVersion, err)
	}

	var result Versions
	for _, item := range all {
		if channel == "stable" && item.Type != "stable" {
			continue
		}
		v, err := goversion.NewVersion(item.Version)
		if err != nil {
			continue
		}
		if v.GreaterThan(current) {
			result = append(result, item)
		}
	}

	return &result, nil
}

// Versions 返回指定类型的全部版本，beta 不含稳定版
func (r *API) Versions(channel string) (*Versions, error) {
	all, err := r.fetchGitHubReleases()
	if err != nil {
		return nil, err
	}

	var result Versions
	for _, item := range all {
		if channel == "stable" && item.Type != "stable" {
			continue
		}
		if channel == "beta" && item.Type != "beta" {
			continue
		}
		result = append(result, item)
	}

	return &result, nil
}
