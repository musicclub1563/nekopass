package release

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestVersionComparison(t *testing.T) {
	for _, c := range []struct {
		target, current string
		want            bool
	}{{"v0.10.0", "v0.9.0", true}, {"v1.0.0", "v0.99.0", true}, {"v0.10.0", "v0.10.0", false}, {"v0.9.0", "v0.10.0", false}, {"v0.10.0", "dev", true}, {"evil", "v0.9.0", false}} {
		if Newer(c.target, c.current) != c.want {
			t.Fatal(c)
		}
	}
}
func TestLatestRequiresCompleteOfficialAssets(t *testing.T) {
	for _, bad := range []string{"", "missing", "foreign", "draft", "prerelease", "invalid-tag"} {
		t.Run(bad, func(t *testing.T) {
			version := "v0.10.0"
			var assets []map[string]string
			for _, name := range []string{"nekopass-agent-linux-amd64", "nekopass-agent-linux-arm64", "nekopass-panel-linux-amd64.tar.gz", "nekopass-panel-linux-arm64.tar.gz", "install-agent.sh", "install-panel.sh"} {
				assets = append(assets, map[string]string{"name": name, "browser_download_url": DownloadBase + "/" + version + "/" + name})
			}
			if bad == "missing" {
				assets = assets[1:]
			}
			if bad == "foreign" {
				assets[0]["browser_download_url"] = "https://evil.example/file"
			}
			if bad == "invalid-tag" {
				version = "../oops"
			}
			s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				json.NewEncoder(w).Encode(map[string]any{"tag_name": version, "assets": assets, "draft": bad == "draft", "prerelease": bad == "prerelease"})
			}))
			defer s.Close()
			c := &Client{HTTP: s.Client(), API: s.URL}
			info, err := c.Latest(context.Background())
			if (err == nil) != (bad == "") {
				t.Fatalf("unexpected release validity %v", err)
			}
			if err == nil && info.Version != version {
				t.Fatal("version lost")
			}
		})
	}
}

// A tag GitHub is still packaging stays usable once the CNB mirror has every
// missing asset, so a slow GitHub build no longer blocks updates.
func TestLatestAcceptsMirrorWhileGitHubAssetsLag(t *testing.T) {
	version := "v0.21.0"
	var assets []map[string]string
	for _, name := range releaseAssets[1:] {
		assets = append(assets, map[string]string{"name": name, "browser_download_url": DownloadBase + "/" + version + "/" + name})
	}
	api := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		json.NewEncoder(w).Encode(map[string]any{"tag_name": version, "assets": assets})
	}))
	defer api.Close()
	mirror := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodHead || !strings.HasPrefix(r.URL.Path, "/"+version+"/") {
			http.NotFound(w, r)
			return
		}
		w.WriteHeader(http.StatusFound)
	}))
	defer mirror.Close()
	client := &Client{HTTP: api.Client(), API: api.URL, Mirror: mirror.URL}
	info, err := client.Latest(context.Background())
	if err != nil {
		t.Fatalf("mirror release rejected: %v", err)
	}
	if info.Version != version {
		t.Fatal("version lost")
	}
}

func TestLatestRejectsMirrorMissingAssets(t *testing.T) {
	version := "v0.21.0"
	var assets []map[string]string
	for _, name := range releaseAssets[1:] {
		assets = append(assets, map[string]string{"name": name, "browser_download_url": DownloadBase + "/" + version + "/" + name})
	}
	api := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		json.NewEncoder(w).Encode(map[string]any{"tag_name": version, "assets": assets})
	}))
	defer api.Close()
	mirror := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.NotFound(w, r)
	}))
	defer mirror.Close()
	client := &Client{HTTP: api.Client(), API: api.URL, Mirror: mirror.URL}
	if _, err := client.Latest(context.Background()); err == nil {
		t.Fatal("incomplete mirror release accepted")
	}
}
