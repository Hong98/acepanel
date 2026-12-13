package api

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"

	"github.com/libtnb/assert/check"
	"github.com/libtnb/assert/must"
)

func newTestAPI() *API {
	return NewAPI("3.0.0", "en")
}

func TestGetDecodesData(t *testing.T) {
	var query url.Values
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/version/intermediate" {
			http.NotFound(w, r)
			return
		}
		query = r.URL.Query()
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"message":"success","data":[{"version":"3.0.1","type":"stable"}]}`))
	}))
	defer srv.Close()
	api := NewAPI("3.0.0", "en", srv.URL)

	versions, err := get[Versions](api, "/version/intermediate", map[string]string{"start": "3.0.0", "channel": "stable"})
	must.NoError(t, err)
	check.DeepEqual(t, *versions, Versions{{Version: "3.0.1", Type: "stable"}})
	check.Equal(t, query.Get("start"), "3.0.0")
	check.Equal(t, query.Get("channel"), "stable")
	check.Equal(t, query.Get("locale"), "en")

	_, err = api.Apps()
	check.Error(t, err)
}

func newGitHubReleasesTestAPI(t *testing.T) (*API, *httptest.Server) {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`[
			{
				"tag_name": "v3.4.0-beta.1",
				"body": "Beta release",
				"draft": false,
				"prerelease": true,
				"created_at": "2026-12-13T00:00:00Z",
				"published_at": "2026-12-13T00:00:00Z",
				"assets": [
					{"name": "panel_3.4.0-beta.1_linux_amd64.zip", "browser_download_url": "https://example.com/beta-amd64.zip"},
					{"name": "panel_3.4.0-beta.1_linux_arm64.zip", "browser_download_url": "https://example.com/beta-arm64.zip"},
					{"name": "panel_3.4.0-beta.1_checksums.txt", "browser_download_url": "https://example.com/beta-checksums.txt"}
				]
			},
			{
				"tag_name": "v3.3.14-vi.4",
				"body": "Stable release",
				"draft": false,
				"prerelease": false,
				"created_at": "2026-12-12T00:00:00Z",
				"published_at": "2026-12-12T00:00:00Z",
				"assets": [
					{"name": "panel_3.3.14-vi.4_linux_amd64.zip", "browser_download_url": "https://example.com/stable-amd64.zip"},
					{"name": "panel_3.3.14-vi.4_linux_arm64.zip", "browser_download_url": "https://example.com/stable-arm64.zip"},
					{"name": "panel_3.3.14-vi.4_checksums.txt", "browser_download_url": "https://example.com/stable-checksums.txt"}
				]
			}
		]`))
	}))
	t.Cleanup(srv.Close)
	a := NewAPI("3.3.14-vi.3", "vi_VN")
	a.releaseBaseURL = srv.URL
	return a, srv
}

func TestGetLatestVersion(t *testing.T) {
	a, _ := newGitHubReleasesTestAPI(t)
	version, err := a.LatestVersion("stable")
	must.NoError(t, err)
	check.Equal(t, version.Version, "3.3.14-vi.4")
	check.NotEmpty(t, version.Downloads)
}

func TestGetIntermediateVersions(t *testing.T) {
	a, _ := newGitHubReleasesTestAPI(t)
	versions, err := a.IntermediateVersions("stable")
	must.NoError(t, err)
	check.Equal(t, len(*versions), 1)
	check.Equal(t, (*versions)[0].Version, "3.3.14-vi.4")
}

func TestGetVersions(t *testing.T) {
	a, _ := newGitHubReleasesTestAPI(t)
	stable, err := a.Versions("stable")
	must.NoError(t, err)
	check.Equal(t, len(*stable), 1)
	beta, err := a.Versions("beta")
	must.NoError(t, err)
	check.Equal(t, len(*beta), 1)
}

func TestGetCategories(t *testing.T) {
	categories, err := newTestAPI().Categories()
	must.NoError(t, err)
	check.NotEmpty(t, *categories)
}

func TestGetApps(t *testing.T) {
	apps, err := newTestAPI().Apps()
	must.NoError(t, err)
	check.NotEmpty(t, *apps)
}

func TestAppCallback(t *testing.T) {
	check.NoError(t, newTestAPI().AppCallback("nginx"))
}

func TestGetTemplates(t *testing.T) {
	templates, err := newTestAPI().Templates()
	must.NoError(t, err)
	check.NotEmpty(t, *templates)
}

func TestTemplateCallback(t *testing.T) {
	check.NoError(t, newTestAPI().TemplateCallback("nginx"))
}
