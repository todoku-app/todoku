package update

import (
	"encoding/json"
	"log"
	"net/http"
	"strings"
	"time"

	"MrRSS/internal/handlers/core"
	"MrRSS/internal/handlers/response"
)

// todoku: 「アップデートを確認」は、本家MrRSSではなく todoku の公開版（Latest）を見る。
// 新しい版があっても自動では入れない（download_url を返さない）。
// 画面には「手動でダウンロード」が出て、todokuのReleasesのページが開く。
var todokuLatestReleaseAPI = "https://api.github.com/repos/todoku-app/todoku/releases/latest"

const todokuReleasesPage = "https://github.com/todoku-app/todoku/releases/latest"

func todokuCheckUpdates(h *core.Handler, w http.ResponseWriter, currentVersion string) {
	fail := func(kind string) {
		response.JSON(w, map[string]interface{}{"current_version": currentVersion, "error": kind})
	}
	client, err := createUpdateHTTPClient(h, 30*time.Second)
	if err != nil {
		fail("error_checking_updates")
		return
	}
	resp, err := client.Get(todokuLatestReleaseAPI)
	if err != nil {
		log.Printf("todoku update check failed: %v", err)
		if isNetworkError(err) {
			fail("network_error")
		} else {
			fail("error_checking_updates")
		}
		return
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		log.Printf("todoku update check: GitHub status %d", resp.StatusCode)
		fail("fetch_failed")
		return
	}
	var release struct {
		TagName    string `json:"tag_name"`
		HTMLURL    string `json:"html_url"`
		Draft      bool   `json:"draft"`
		Prerelease bool   `json:"prerelease"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(nil, resp.Body, 1<<20)).Decode(&release); err != nil || release.TagName == "" || release.Draft || release.Prerelease {
		fail("fetch_failed")
		return
	}
	latest := strings.TrimPrefix(release.TagName, "v")
	response.JSON(w, map[string]interface{}{
		"current_version": currentVersion,
		"latest_version":  latest,
		"has_update":      compareVersions(latest, currentVersion) > 0,
		"release_url":     todokuReleasesPage,
	})
}
