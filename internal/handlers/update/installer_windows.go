package update

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"

	"golang.org/x/sys/windows"
)

// NSIS requires administrator privileges. CreateProcess cannot show a UAC
// prompt when MrRSS is running as a standard user.
func startWindowsInstaller(ctx context.Context, path, digest string) error {
	return launchInstaller(ctx, path, digest, windows.ShellExecute)
}

type shellExecute func(windows.Handle, *uint16, *uint16, *uint16, *uint16, int32) error

func launchInstaller(ctx context.Context, path, digest string, launch shellExecute) error {
	// todoku：公開版の名前は todoku-windows-setup.exe（本家の名前も受け付ける）
	base := strings.ToLower(filepath.Base(path))
	if base != todokuWindowsSetupAsset && !strings.HasSuffix(base, "-windows-"+runtime.GOARCH+"-installer.exe") {
		return fmt.Errorf("wrong Windows installer type")
	}
	file, err := windows.UTF16PtrFromString(path)
	if err != nil {
		return err
	}
	// Block writes and deletion between the final digest check and elevation.
	handle, err := windows.CreateFile(file, windows.GENERIC_READ, windows.FILE_SHARE_READ, nil, windows.OPEN_EXISTING, windows.FILE_ATTRIBUTE_NORMAL, 0)
	if err != nil {
		return err
	}
	defer windows.CloseHandle(handle)
	if err := verifyUpdateDigest(ctx, path, digest); err != nil {
		return err
	}
	verb, _ := windows.UTF16PtrFromString("runas")
	// todoku v0.3.5：/S で画面を出さずに入れ、終わったら入れた todoku を開き直す（installer.nsi）。
	// 「このアプリがデバイスに変更を加えることを許可しますか」は、これまでどおり出る
	args, _ := windows.UTF16PtrFromString(fmt.Sprintf("/S /MRRSS_PID=%d", os.Getpid()))
	return launch(0, verb, file, args, nil, windows.SW_SHOWNORMAL)
}
