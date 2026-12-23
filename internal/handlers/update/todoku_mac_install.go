package update

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"MrRSS/internal/version"
)

// todoku v0.3.5：Mac で、アプリの中から新しい版に入れ替える。
//
//  1. todoku-mac.zip（公開版の SHA-256 と照合済み）を、今の todoku.app と同じフォルダの
//     一時フォルダに展開する（ditto。Mac の標準の道具で、署名やアイコンもそのまま）
//  2. 中の .app を確かめる：1つだけ、同じアプリ（CFBundleIdentifier）、今より新しい版、
//     実行ファイルがある、署名が壊れていない（codesign --verify）
//  3. 今の todoku.app を隠し名前に移し、新しい .app を同じ名前に置く（同じフォルダ内の改名なので
//     一瞬で入れ替わる）。置けなければ元に戻す
//  4. アプリを終えたあと、新しい todoku.app を開き直し、古い方を消す（relaunchMacAfterExit）
//
// アプリが自分で取ったファイルには、ブラウザで取ったときの「隔離の印」が付かないので、
// 入れ替えたあとに「このまま開く」は要らない。

// currentMacAppBundle は、動いている todoku.app の場所を返す。
func currentMacAppBundle() (string, error) {
	exe, err := os.Executable()
	if err != nil {
		return "", err
	}
	if resolved, err := filepath.EvalSymlinks(exe); err == nil {
		exe = resolved
	}
	return macBundleFromExecutable(exe)
}

func macBundleFromExecutable(exe string) (string, error) {
	macos := filepath.Dir(exe)
	contents := filepath.Dir(macos)
	bundle := filepath.Dir(contents)
	if filepath.Base(macos) != "MacOS" || filepath.Base(contents) != "Contents" || !strings.HasSuffix(bundle, ".app") {
		return "", fmt.Errorf("not running from an app bundle")
	}
	return bundle, nil
}

// macInstallBlockedReason は、その場所の .app を入れ替えられないときの理由を返す。
//   - install_translocated：ダウンロードのフォルダなどから直接開いていて、Mac が仮の場所で動かしている
//   - install_not_writable：フォルダに書き込めない（ほかの利用者の「アプリケーション」など）
func macInstallBlockedReason(bundle string) string {
	if strings.Contains(bundle, "/AppTranslocation/") {
		return "install_translocated"
	}
	parent := filepath.Dir(bundle)
	probe, err := os.CreateTemp(parent, ".todoku-write-check-*")
	if err != nil {
		return "install_not_writable"
	}
	probe.Close()
	_ = os.Remove(probe.Name())
	if f, err := os.OpenFile(filepath.Join(bundle, "Contents", "Info.plist"), os.O_WRONLY, 0); err != nil {
		return "install_not_writable"
	} else {
		f.Close()
	}
	return ""
}

// macInstallError は、画面に出す理由（error_code）付きの失敗。
type macInstallError struct {
	code string
	err  error
}

func (e *macInstallError) Error() string { return e.code + ": " + e.err.Error() }

func macFail(code string, format string, a ...interface{}) error {
	return &macInstallError{code: code, err: fmt.Errorf(format, a...)}
}

func macPlistValue(plist, key string) string {
	out, err := exec.Command("/usr/bin/plutil", "-extract", key, "raw", "-o", "-", plist).Output()
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(out))
}

// installMacAppUpdate は、zip の中の新しい .app で bundle を入れ替え、退避した古い .app の場所を返す。
func installMacAppUpdate(ctx context.Context, zipPath, bundle string) (string, error) {
	if reason := macInstallBlockedReason(bundle); reason != "" {
		return "", macFail(reason, "cannot replace %s", bundle)
	}
	parent := filepath.Dir(bundle)
	staging, err := os.MkdirTemp(parent, ".todoku-update-")
	if err != nil {
		return "", macFail("install_not_writable", "staging: %v", err)
	}
	defer os.RemoveAll(staging)

	if out, err := exec.CommandContext(ctx, "/usr/bin/ditto", "-x", "-k", zipPath, staging).CombinedOutput(); err != nil {
		return "", macFail("install_verify_failed", "unzip: %v %s", err, out)
	}
	entries, err := os.ReadDir(staging)
	if err != nil {
		return "", macFail("install_verify_failed", "read staging: %v", err)
	}
	var apps []string
	for _, e := range entries {
		if strings.HasPrefix(e.Name(), ".") || strings.HasPrefix(e.Name(), "__MACOSX") {
			continue
		}
		if !e.IsDir() || !strings.HasSuffix(e.Name(), ".app") {
			return "", macFail("install_verify_failed", "unexpected entry %q", e.Name())
		}
		apps = append(apps, filepath.Join(staging, e.Name()))
	}
	if len(apps) != 1 {
		return "", macFail("install_verify_failed", "want one app, got %d", len(apps))
	}
	newApp := apps[0]
	if info, err := os.Lstat(newApp); err != nil || info.Mode()&os.ModeSymlink != 0 {
		return "", macFail("install_verify_failed", "app is not a folder")
	}

	oldPlist := filepath.Join(bundle, "Contents", "Info.plist")
	newPlist := filepath.Join(newApp, "Contents", "Info.plist")
	id := macPlistValue(oldPlist, "CFBundleIdentifier")
	if id == "" || macPlistValue(newPlist, "CFBundleIdentifier") != id {
		return "", macFail("install_verify_failed", "bundle identifier differs")
	}
	newVersion := macPlistValue(newPlist, "CFBundleShortVersionString")
	if newVersion == "" || compareVersions(newVersion, version.Version) <= 0 {
		return "", macFail("install_verify_failed", "version %q is not newer than %s", newVersion, version.Version)
	}
	exeName := macPlistValue(newPlist, "CFBundleExecutable")
	if exeName == "" || strings.ContainsAny(exeName, "/\\") {
		return "", macFail("install_verify_failed", "no executable name")
	}
	exeInfo, err := os.Lstat(filepath.Join(newApp, "Contents", "MacOS", exeName))
	if err != nil || !exeInfo.Mode().IsRegular() || exeInfo.Mode().Perm()&0o111 == 0 {
		return "", macFail("install_verify_failed", "executable missing")
	}
	if out, err := exec.CommandContext(ctx, "/usr/bin/codesign", "--verify", "--deep", "--strict", newApp).CombinedOutput(); err != nil {
		return "", macFail("install_verify_failed", "codesign: %v %s", err, out)
	}

	backup, err := os.MkdirTemp(parent, ".todoku-old-")
	if err != nil {
		return "", macFail("install_not_writable", "backup: %v", err)
	}
	_ = os.Remove(backup)
	backup += ".app"
	if err := os.Rename(bundle, backup); err != nil {
		return "", macFail("install_not_writable", "move old app: %v", err)
	}
	if err := os.Rename(newApp, bundle); err != nil {
		if restoreErr := os.Rename(backup, bundle); restoreErr != nil {
			return "", macFail("install_failed", "put new app: %v; restore failed: %v (old app is at %s)", err, restoreErr, backup)
		}
		return "", macFail("install_failed", "put new app: %v", err)
	}
	return backup, nil
}
