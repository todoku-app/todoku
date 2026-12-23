package update

import (
	"bytes"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"MrRSS/internal/handlers/core"
)

// v0.3.5：取ってよいのは todoku の公開版のファイルだけ。本家MrRSSや、ほかの名前は断る
func TestTodokuUpdateOnlyFromTodokuReleases(t *testing.T) {
	h := &core.Handler{UpdateAuthorization: "capability"}
	for _, body := range []string{
		`{"download_url":"https://github.com/DevXDojo/MrRSS/releases/download/v1.4.5/todoku-mac.zip","asset_name":"todoku-mac.zip"}`,
		`{"download_url":"https://github.com/todoku-app/todoku/releases/download/v9.9.9/evil.zip","asset_name":"evil.zip"}`,
		`{"download_url":"http://github.com/todoku-app/todoku/releases/download/v9.9.9/todoku-mac.zip","asset_name":"todoku-mac.zip"}`,
	} {
		req := httptest.NewRequest(http.MethodPost, "/api/download-update", bytes.NewReader([]byte(body)))
		req.Header.Set("Authorization", "Bearer capability")
		w := httptest.NewRecorder()
		HandleDownloadUpdate(h, w, req)
		if w.Code != http.StatusBadRequest {
			t.Errorf("%s: want 400, got %d", body, w.Code)
		}
	}
	if _, err := parseOfficialAsset("https://github.com/todoku-app/todoku/releases/download/v0.3.6/todoku-mac.zip", "todoku-mac.zip"); err != nil {
		t.Fatal(err)
	}
}

// デスクトップのアプリには、この機械用のファイルか、入れ替えられない理由を返す
func TestTodokuUpdateCheckOffersAsset(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]interface{}{"tag_name": "v99.0.0", "assets": []map[string]string{
			{"name": "todoku-mac.zip", "browser_download_url": "https://github.com/todoku-app/todoku/releases/download/v99.0.0/todoku-mac.zip"},
			{"name": "todoku-windows-setup.exe", "browser_download_url": "https://github.com/todoku-app/todoku/releases/download/v99.0.0/todoku-windows-setup.exe"},
		}})
	}))
	defer srv.Close()
	old := todokuLatestReleaseAPI
	todokuLatestReleaseAPI = srv.URL
	defer func() { todokuLatestReleaseAPI = old }()
	w := httptest.NewRecorder()
	HandleCheckUpdates(&core.Handler{UpdateAuthorization: "capability"}, w, httptest.NewRequest(http.MethodGet, "/api/check-updates", nil))
	var got map[string]interface{}
	_ = json.Unmarshal(w.Body.Bytes(), &got)
	switch runtime.GOOS {
	case "darwin":
		// go test の実行ファイルは .app の中に無いので、入れ替えられない
		if got["install_blocked"] != "install_not_app" || got["download_url"] != nil {
			t.Fatalf("%v", got)
		}
	case "windows":
		if got["asset_name"] != "todoku-windows-setup.exe" {
			t.Fatalf("%v", got)
		}
	}
}

func TestMacBundleAndBlockedReason(t *testing.T) {
	if b, err := macBundleFromExecutable("/Applications/todoku.app/Contents/MacOS/todoku"); err != nil || b != "/Applications/todoku.app" {
		t.Fatalf("%q %v", b, err)
	}
	if _, err := macBundleFromExecutable("/usr/local/bin/todoku"); err == nil {
		t.Fatal("want error")
	}
	if r := macInstallBlockedReason("/private/var/folders/x/T/AppTranslocation/ABC/d/todoku.app"); r != "install_translocated" {
		t.Fatal(r)
	}
	if r := macInstallBlockedReason(filepath.Join(t.TempDir(), "missing", "todoku.app")); r != "install_not_writable" {
		t.Fatal(r)
	}
}

// fakeMacApp は、Info.plist と実行ファイルだけの .app を作り、アドホック署名する
func fakeMacApp(t *testing.T, dir, id, ver string) string {
	t.Helper()
	app := filepath.Join(dir, "todoku.app")
	if err := os.MkdirAll(filepath.Join(app, "Contents", "MacOS"), 0o755); err != nil {
		t.Fatal(err)
	}
	plist := `<?xml version="1.0" encoding="UTF-8"?><!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd"><plist version="1.0"><dict>
<key>CFBundleIdentifier</key><string>` + id + `</string><key>CFBundleShortVersionString</key><string>` + ver + `</string>
<key>CFBundleExecutable</key><string>todoku</string><key>CFBundlePackageType</key><string>APPL</string></dict></plist>`
	if err := os.WriteFile(filepath.Join(app, "Contents", "Info.plist"), []byte(plist), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(app, "Contents", "MacOS", "todoku"), []byte("#!/bin/sh\necho "+ver+"\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	if out, err := exec.Command("/usr/bin/codesign", "--force", "--sign", "-", app).CombinedOutput(); err != nil {
		t.Fatalf("codesign: %v %s", err, out)
	}
	return app
}

func zipApp(t *testing.T, app string) string {
	t.Helper()
	zip := filepath.Join(t.TempDir(), "todoku-mac.zip")
	if out, err := exec.Command("/usr/bin/ditto", "-c", "-k", "--keepParent", app, zip).CombinedOutput(); err != nil {
		t.Fatalf("ditto: %v %s", err, out)
	}
	return zip
}

func readVersion(t *testing.T, app string) string {
	return macPlistValue(filepath.Join(app, "Contents", "Info.plist"), "CFBundleShortVersionString")
}

func TestInstallMacAppUpdate(t *testing.T) {
	if runtime.GOOS != "darwin" {
		t.Skip("macOS only")
	}
	const id = "com.calcismo.todoku"
	apps := t.TempDir()
	current := fakeMacApp(t, apps, id, "0.0.1")

	// 入れ替えられる
	backup, err := installMacAppUpdate(t.Context(), zipApp(t, fakeMacApp(t, t.TempDir(), id, "99.0.0")), current)
	if err != nil {
		t.Fatal(err)
	}
	if readVersion(t, current) != "99.0.0" || readVersion(t, backup) != "0.0.1" || !strings.Contains(backup, ".todoku-old-") {
		t.Fatalf("current %s backup %s", readVersion(t, current), backup)
	}
	if out, err := exec.Command("/usr/bin/codesign", "--verify", "--deep", "--strict", current).CombinedOutput(); err != nil {
		t.Fatalf("signature after swap: %v %s", err, out)
	}
	if out, _ := exec.Command("/usr/bin/xattr", current).Output(); strings.Contains(string(out), "quarantine") {
		t.Fatal("quarantine attribute present")
	}
	entries, _ := os.ReadDir(apps)
	for _, e := range entries {
		if strings.HasPrefix(e.Name(), ".todoku-update-") {
			t.Fatalf("staging left: %s", e.Name())
		}
	}

	// 断るもの：ほかのアプリ、古い版、壊れた署名、zip でないもの。どれも今の .app はそのまま
	tampered := fakeMacApp(t, t.TempDir(), id, "99.1.0")
	_ = os.WriteFile(filepath.Join(tampered, "Contents", "MacOS", "todoku"), []byte("#!/bin/sh\necho evil\n"), 0o755)
	junk := filepath.Join(t.TempDir(), "todoku-mac.zip")
	_ = os.WriteFile(junk, []byte("<html>not a zip</html>"), 0o644)
	for name, zip := range map[string]string{
		"other app": zipApp(t, fakeMacApp(t, t.TempDir(), "com.example.other", "99.2.0")),
		"older":     zipApp(t, fakeMacApp(t, t.TempDir(), id, "0.0.0")),
		"tampered":  zipApp(t, tampered),
		"not zip":   junk,
	} {
		_, err := installMacAppUpdate(t.Context(), zip, current)
		var me *macInstallError
		if !errors.As(err, &me) || me.code != "install_verify_failed" {
			t.Errorf("%s: want install_verify_failed, got %v", name, err)
		}
		if readVersion(t, current) != "99.0.0" {
			t.Fatalf("%s: current app changed", name)
		}
	}
}
