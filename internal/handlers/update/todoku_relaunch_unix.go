//go:build !windows

package update

import (
	"os"
	"os/exec"
	"strconv"
	"syscall"
)

// macRelaunchScript は、todoku が終わるのを待って（最大60秒）、古い .app を消し、新しい版を開く。
// 試験のときなど MRRSS_DATA_DIR が付いていれば、同じ設定のまま実行ファイルを直接起こす
// （open で開くと、ふだんのデータで開いてしまうため）。
const macRelaunchScript = `pid="$1"; app="$2"; old="$3"; exe="$4"
i=0; while kill -0 "$pid" 2>/dev/null && [ $i -lt 300 ]; do sleep 0.2; i=$((i+1)); done
case "$old" in */.todoku-old-*.app) rm -rf "$old" ;; esac
if [ -n "$MRRSS_DATA_DIR" ]; then nohup "$app/Contents/MacOS/$exe" >/dev/null 2>&1 &
else /usr/bin/open "$app"; fi`

func relaunchMacAfterExit(bundle, backup, exeName string) error {
	cmd := exec.Command("/bin/sh", "-c", macRelaunchScript, "todoku-relaunch", strconv.Itoa(os.Getpid()), bundle, backup, exeName)
	cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
	if err := cmd.Start(); err != nil {
		return err
	}
	go func() { _ = cmd.Wait() }()
	return nil
}

func relaunchWindowsAfterExit(string) error { return nil }
