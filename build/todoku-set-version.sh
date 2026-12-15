#!/bin/bash
# todoku: アプリの版の番号を、1か所の指示でまとめて書き換える。
# 使い方：build/todoku-set-version.sh 0.2.2  （そのあと、同じ番号のタグ v0.2.2 を付ける）
set -euo pipefail
v="${1:?版の番号（例 0.2.2）を指定してください}"
[[ "$v" =~ ^[0-9]+\.[0-9]+\.[0-9]+$ ]] || { echo "形は 0.2.2 のように" >&2; exit 1; }
cd "$(dirname "$0")/.."
python3 - "$v" <<'PY'
import re, sys
v = sys.argv[1]
def sub(path, pattern, repl, count=1):
    s = open(path, encoding="utf-8").read()
    n = len(re.findall(pattern, s))
    if n < count:
        sys.exit(f"{path}: 書き換える所が見つからない（{pattern}）")
    open(path, "w", encoding="utf-8").write(re.sub(pattern, repl, s))
sub("internal/version/version.go", r'const Version = ".*?"', f'const Version = "{v}"')
for p in ("build/darwin/Info.plist", "build/darwin/Info.dev.plist"):
    sub(p, r'(<key>CFBundle(?:Short)?Version(?:String)?</key>\s*<string>)[^<]*(</string>)', rf'\g<1>{v}\g<2>', 2)
sub("build/darwin/Taskfile.yml", r'(<key>CFBundle(?:Short)?Version(?:String)?</key>\s*<string>)[^<]*(</string>)', rf'\g<1>{v}\g<2>', 2)
sub("build/config.yml", r'(\n  version: )"[^"]*"', rf'\g<1>"{v}"')
sub("build/windows/info.json", r'"(file_version|product_version)": "[^"]*"', rf'"\g<1>": "{v}.0"', 2)
sub("build/windows/info.json", r'"(FileVersion|ProductVersion)": "[^"]*"', rf'"\g<1>": "{v}"', 2)
sub("build/windows/nsis/wails_tools.nsh", r'!define INFO_PRODUCTVERSION "[^"]*"', f'!define INFO_PRODUCTVERSION "{v}"')
sub("build/windows/installer.nsi", r'!define APP_VERSION ".*?"', f'!define APP_VERSION "{v}"')
sub("build/windows/installer.nsi", r'!define APP_VERSION_NUMERIC ".*?"', f'!define APP_VERSION_NUMERIC "{v}.0"')
sub("frontend/package.json", r'("version": )"[^"]*"', rf'\g<1>"{v}"')
# package-lock.json は、先頭の2か所（このアプリ自身の番号）だけ
s = open("frontend/package-lock.json", encoding="utf-8").read()
s = re.sub(r'("version": )"[^"]*"', rf'\g<1>"{v}"', s, count=2)
open("frontend/package-lock.json", "w", encoding="utf-8").write(s)
print("版の番号を", v, "にしました")
PY
