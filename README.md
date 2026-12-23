<img src="imgs/todoku-icon.png" alt="todoku" width="96" />

# todoku

海外サッカーのニュースを、日本語で。

todoku は、イタリアなど海外のサッカーニュースを日本語で読むための、パソコン用のニュースリーダー（RSSリーダー）です。
オープンソースのRSSリーダー「[MrRSS](https://github.com/DevXDojo/MrRSS)」（GPL-3.0）をもとに、カルチョイズムが日本語向けに作り直しました。

> todoku は MrRSS の改変版です。MrRSS の開発チームとは関係がありません。todoku についての質問や不具合は、MrRSS 側ではなく、このリポジトリの Issues へお願いします。

## できること

- 海外のニュースサイトやYouTubeの新着を集め、見出しと本文を日本語に訳して読む（標準は無料のGoogle翻訳。AIでの翻訳も選べる）
- 初回起動で、セリエA・移籍の主要媒体、読み物、動画をあらかじめ登録。好きなクラブ（インテル、ミラン、ユヴェントス、ナポリ、ローマ）を選ぶと、そのクラブの独占記事・論説・分析と公式動画が入る
- YouTubeの動画をアプリの中で再生（日本で見られない動画は、その旨を表示）
- 記事を X・LINE で共有

## 入れ方

[Releases](https://github.com/todoku-app/todoku/releases/latest) から、使っているパソコン用のファイルを取ってください。

| パソコン | ファイル |
|---|---|
| Mac（Intel・Apple シリコン） | `todoku-mac.zip` |
| Windows（インストールする） | `todoku-windows-setup.exe` |
| Windows（インストールしない持ち運び版） | `todoku-windows-portable.zip` |

- **Mac**：zip を開いて出てきた todoku を「アプリケーション」フォルダに移してから開きます（ほかの場所だと、アプリの中での更新が使えません）。Appleの確認を受けていないアプリのため、初回だけ次の手順が要ります。
  1. todoku を開くと「開けません」という確認が出るので、「完了」を押す
  2. 「システム設定 → プライバシーとセキュリティ」を開き、下の方の「このまま開く」を押す（止められてから1時間ほどしか出ません。見当たらなければ、もう一度 todoku を開いてから見直す）
  3. もう一度 todoku を開き、出た確認で「このまま開く」を押す
- **更新**：v0.3.5 から、「アップデートがあります」の画面で「今すぐアップデート」を押すだけで、新しい版に入れ替わって開き直します（Mac は「アプリケーション」に置いているとき）。「このまま開く」も要りません。
- **Windows**：初回に「WindowsによってPCが保護されました」と出ることがあります。このページから取ったファイルであることを確かめたうえで、「詳細情報 → 実行」で進めてください。

データは、Mac は `~/Library/Application Support/todoku`、Windows は `%APPDATA%\todoku` に保存されます（持ち運び版は todoku.exe の横の `data` フォルダ）。

## ライセンスと元のソフト

- ライセンスは、元の MrRSS と同じ **GPL-3.0** です（[LICENSE](LICENSE)）。
- 元のソフト：MrRSS（© 2026 MrRSS / DevXDojo）https://github.com/DevXDojo/MrRSS 。todoku は MrRSS v1.4.2 をもとにしています。
- MrRSS からの変更点は [NOTICE.md](NOTICE.md) にまとめています。変更の全体は、このリポジトリの履歴で、MrRSS v1.4.2（コミット 4900fdd）以降の差分として見られます。

## 組み立て方（開発する人向け）

Go・Node.js・[Task](https://taskfile.dev/)・Wails v3 が要ります。

```bash
cd frontend && npm ci && cd ..
task package   # Mac：build/bin/todoku.app
```

Windows 用は `task windows:build ARCH=amd64`。版の番号（例 `v0.1.0`）を付けて押し上げると、GitHub Actions が Mac版・Windows版を作り、Releases に下書きとして置きます（[.github/workflows/release.yml](.github/workflows/release.yml)）。
