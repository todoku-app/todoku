package update

import (
	"encoding/json"
	"log"
	"net/http"
	"runtime"
	"strings"
	"time"

	"MrRSS/internal/handlers/core"
	"MrRSS/internal/handlers/response"
	"MrRSS/internal/utils/fileutil"
)

// todoku: 「アップデートを確認」は、本家MrRSSではなく todoku の公開版（Latest）を見る。
// v0.3.5 から、デスクトップのアプリなら、この機械に合うファイル（download_url・asset_name）も返し、
// 「今すぐアップデート」でアプリの中で入れ替えられる。入れ替えられない置き場所（Macで
// 「アプリケーション」に移していない、書き込めない）のときは install_blocked を返し、
// 画面は理由と「GitHubで見る」を出す。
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
		Assets     []struct {
			Name string `json:"name"`
			URL  string `json:"browser_download_url"`
		} `json:"assets"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(nil, resp.Body, 1<<20)).Decode(&release); err != nil || release.TagName == "" || release.Draft || release.Prerelease {
		fail("fetch_failed")
		return
	}
	latest := strings.TrimPrefix(release.TagName, "v")
	result := map[string]interface{}{
		"current_version": currentVersion,
		"latest_version":  latest,
		"has_update":      compareVersions(latest, currentVersion) > 0,
		"release_url":     todokuReleasesPage,
	}
	if h != nil && h.UpdateAuthorization != "" {
		want := todokuAssetForThisMachine()
		for _, a := range release.Assets {
			if want == "" || a.Name != want {
				continue
			}
			if _, err := parseOfficialAsset(a.URL, a.Name); err != nil {
				break
			}
			if reason := todokuInstallBlocked(); reason != "" {
				result["install_blocked"] = reason
				break
			}
			result["download_url"] = a.URL
			result["asset_name"] = a.Name
		}
	}
	response.JSON(w, result)
}

// todoku の公開版のファイル名（.github/workflows/release.yml で付ける名前）
const (
	todokuMacAsset             = "todoku-mac.zip"
	todokuWindowsSetupAsset    = "todoku-windows-setup.exe"
	todokuWindowsPortableAsset = "todoku-windows-portable.zip"
)

func todokuAssetAllowed(name string) bool {
	return name == todokuMacAsset || name == todokuWindowsSetupAsset || name == todokuWindowsPortableAsset
}

// この機械で入れ替えに使うファイル。Linux など、用意していないときは ""。
func todokuAssetForThisMachine() string {
	switch runtime.GOOS {
	case "darwin":
		return todokuMacAsset
	case "windows":
		if fileutil.IsPortableMode() {
			return todokuWindowsPortableAsset
		}
		return todokuWindowsSetupAsset
	}
	return ""
}

// todokuInstallBlocked は、アプリの中で入れ替えられないときの理由を返す（入れ替えられるなら ""）。
func todokuInstallBlocked() string {
	if runtime.GOOS != "darwin" {
		return ""
	}
	bundle, err := currentMacAppBundle()
	if err != nil {
		return "install_not_app"
	}
	return macInstallBlockedReason(bundle)
}
