//go:build windows

package update

import (
	"fmt"
	"os"
	"os/exec"
	"strings"
	"syscall"
)

func relaunchMacAfterExit(string, string, string) error { return fmt.Errorf("not macOS") }

// relaunchWindowsAfterExit は、持ち運び版の todoku.exe を入れ替えたあと、今の todoku が終わるのを待って開き直す。
func relaunchWindowsAfterExit(exe string) error {
	quoted := "'" + strings.ReplaceAll(exe, "'", "''") + "'"
	script := fmt.Sprintf("Wait-Process -Id %d -Timeout 60 -ErrorAction SilentlyContinue; Start-Process -FilePath %s", os.Getpid(), quoted)
	cmd := exec.Command("powershell.exe", "-NoProfile", "-NonInteractive", "-WindowStyle", "Hidden", "-Command", script)
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: 0x00000008 | 0x00000200} // DETACHED_PROCESS | CREATE_NEW_PROCESS_GROUP
	return cmd.Start()
}
