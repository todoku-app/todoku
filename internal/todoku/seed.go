// Package todoku はカルチョイズム版（todoku）の独自の初期設定を置く場所。
package todoku

import (
	"encoding/json"
	"log"
	"os"
	"path/filepath"
	"strings"

	"MrRSS/internal/database"
	"MrRSS/internal/models"
)

// 基本セット（伊藤さん決定 2026-12-14）：各媒体の得意分野だけ。試合速報やニュース全般は入れない。
const SerieACategory = "セリエA・移籍"
const VideoCategory = "動画"

// 読み物（伊藤さん決定 2026-12-21）：長文の分析・コラム・クラブ経営など、開いたときに驚きがあるもの
const ReadingCategory = "読み物"

var defaultFeeds = []models.Feed{
	// todoku v0.2.4：「カルチョイズム・伊藤」（カルチョイズムと伊藤のnote）は初期では入れない（伊藤さん 2026-12-15）
	// todoku v0.2.7：Gazzetta 移籍は会員限定がほとんどで、初期設定では一覧から消えるので外す。
	// DiMarzio Caffè は更新が止まっているので外す（伊藤さん 2026-12-21。登録済みの人のものは消さない）
	{Title: "CdS 移籍", URL: "https://www.corrieredellosport.it/rss/calcio/calcio-mercato", Category: SerieACategory},
	{Title: "TMW 主要", URL: "https://www.tuttomercatoweb.com/rss/?s=pp", Category: SerieACategory},
	{Title: "TMW 独占", URL: "https://www.tuttomercatoweb.com/rss/?s=esclusiva", Category: SerieACategory},
	{Title: "TMW 公式", URL: "https://www.tuttomercatoweb.com/rss/?s=ufficiale", Category: SerieACategory},
	{Title: "ANSA", URL: "https://www.ansa.it/sito/notizie/sport/calcio/calcio_rss.xml", Category: SerieACategory},
	{Title: "DiMarzio 移籍", URL: "https://www.gianlucadimarzio.com/rss/?section=2", Category: SerieACategory},
	{Title: "l'Ultimo Uomo", URL: "https://www.ultimouomo.com/feed", Category: ReadingCategory},
	{Title: "Rivista Undici", URL: "https://www.rivistaundici.com/feed/", Category: ReadingCategory},
	{Title: "Sportellate", URL: "https://www.sportellate.it/feed/", Category: ReadingCategory},
	{Title: "Contrasti", URL: "https://www.rivistacontrasti.it/feed/", Category: ReadingCategory},
	{Title: "Calcio e Finanza", URL: "https://www.calcioefinanza.it/feed/", Category: ReadingCategory},
	{Title: "セリエA公式", URL: "https://www.youtube.com/feeds/videos.xml?channel_id=UCBJeMCIeLQos7wacox4hmLQ", Category: VideoCategory},
	{Title: "Gazzetta 動画", URL: "https://www.youtube.com/feeds/videos.xml?channel_id=UCTqO84FIYftBhoKByK54l7A", Category: VideoCategory},
}

// SeedDefaultFeeds は、初めて起動したとき（フィードが1つもないとき）だけ、
// 基本セットを登録する。外したあとに戻ってこないよう、
// 一度登録したらデータの場所に印のファイルを置く。
func SeedDefaultFeeds(db *database.DB, dataDir string) {
	marker := filepath.Join(dataDir, "todoku_seeded")
	if _, err := os.Stat(marker); err == nil {
		return
	}
	feeds, err := db.GetFeeds()
	if err != nil {
		log.Printf("todoku: could not read feeds: %v", err)
		return
	}
	if len(feeds) == 0 {
		for i := range defaultFeeds {
			f := defaultFeeds[i]
			if _, err := db.AddFeed(&f); err != nil {
				log.Printf("todoku: could not add default feed %s: %v", f.URL, err)
			}
		}
	}
	seedDefaultRules(db)
	if err := os.WriteFile(marker, []byte("1\n"), 0600); err != nil {
		log.Printf("todoku: could not write seed marker: %v", err)
	}
}

// セリエA公式YouTubeは、試合ハイライトをイタリア語版と英語版の2本ずつ出している。
// イタリア語版は日本では再生できない（放映権の地域制限）ので、初回の設定で隠す。
// 見分け方（2026-12-14 時点）：イタリア語版の題名は「| HIGHLIGHTS | SERIE A ENILIVE 2026/27」と
// SERIE A が大文字、英語版は「| HIGHLIGHTS | Serie A 2026/27」。題名の付け方が変わると効かなくなる。
const defaultRules = `[{"id":1,"name":"セリエA公式：日本で見られないイタリア語版ハイライトを隠す","enabled":true,` +
	`"conditions":[{"id":1,"logic":"","negate":false,"field":"feed_name","operator":"contains","value":"","values":["セリエA公式"]},` +
	`{"id":2,"logic":"and","negate":false,"field":"article_title","operator":"regex","value":"\\| HIGHLIGHTS \\| SERIE A\\b","values":[]}],` +
	`"actions":["hide"],"position":0}]`

func seedDefaultRules(db *database.DB) {
	current, _ := db.GetSetting("rules")
	if current != "" && current != "[]" {
		return
	}
	if err := db.SetSetting("rules", defaultRules); err != nil {
		log.Printf("todoku: could not add default rules: %v", err)
	}
}

// MigrateSettings は、前の版で保存された設定のうち、todokuで既定を変えたものを一度だけ直す。
// v0.2.2：AIの使用量の上限（本家の既定2万トークン）は、画面から外したので0（上限なし）にする。
// 上限に届くとAIが黙って止まるため。無料枠や入金額の側で止まるので、費用が増えることはない。
func MigrateSettings(db *database.DB, dataDir string) {
	marker := filepath.Join(dataDir, "todoku_migrated_0.2.2")
	if _, err := os.Stat(marker); err == nil {
		return
	}
	if limit, _ := db.GetSetting("ai_usage_limit"); limit == "20000" {
		if err := db.SetSetting("ai_usage_limit", "0"); err != nil {
			log.Printf("todoku: could not update ai_usage_limit: %v", err)
			return
		}
	}
	if err := os.WriteFile(marker, []byte("1\n"), 0600); err != nil {
		log.Printf("todoku: could not write migration marker: %v", err)
	}
}

// v0.2.5 の初期設定（伊藤さん 2026-12-19、テスト中の友人の意見から）を、今の利用者にも一度だけ当てる。
//   - 左の「メディアギャラリー」は見えなくする
//   - AIの設定がある人は、記事右下のAIチャット欄をオンにする
//   - 記事右上のボタン：「元の記事を見る」「ブラウザで開く」「Xに投稿」「LINEで送る」は隠す（設定で戻せる）。
//     「この記事について話す」はボタンごと無くした
//
// 一度直したあとに利用者が戻した設定は変えない（印のファイル todoku_migrated_0.2.5）。
var hiddenByDefault025 = map[string]bool{"view": true, "browser": true, "shareX": true, "shareLine": true}

func MigrateSettings025(db *database.DB, dataDir string) {
	marker := filepath.Join(dataDir, "todoku_migrated_0.2.5")
	if _, err := os.Stat(marker); err == nil {
		return
	}
	if err := db.SetSetting("image_gallery_enabled", "false"); err != nil {
		log.Printf("todoku: could not update image_gallery_enabled: %v", err)
		return
	}
	if profiles, err := db.GetAllAIProfilesWithoutKeys(); err == nil && len(profiles) > 0 {
		if err := db.SetSetting("ai_chat_enabled", "true"); err != nil {
			log.Printf("todoku: could not update ai_chat_enabled: %v", err)
			return
		}
	}
	if raw, _ := db.GetSetting("article_toolbar_layout"); raw != "" {
		if updated, changed := hideToolbarButtons025(raw); changed {
			if err := db.SetSetting("article_toolbar_layout", updated); err != nil {
				log.Printf("todoku: could not update article_toolbar_layout: %v", err)
				return
			}
		}
	}
	if err := os.WriteFile(marker, []byte("1\n"), 0600); err != nil {
		log.Printf("todoku: could not write migration marker: %v", err)
	}
}

// MigrateSettings026 は v0.2.6 の初期値の変更を、今の利用者にも一度だけ当てる。
//   - 起動したとき新しい版を確かめて、あれば知らせる（update_check_enabled）をオンに
//
// 一度当てたら印のファイルを置き、あとで利用者が戻した値は変えない。
func MigrateSettings026(db *database.DB, dataDir string) {
	marker := filepath.Join(dataDir, "todoku_migrated_0.2.6")
	if _, err := os.Stat(marker); err == nil {
		return
	}
	if err := db.SetSetting("update_check_enabled", "true"); err != nil {
		log.Printf("todoku: could not update update_check_enabled: %v", err)
		return
	}
	if err := os.WriteFile(marker, []byte("1\n"), 0600); err != nil {
		log.Printf("todoku: could not write migration marker: %v", err)
	}
}

// ChatQuickPrompts031 は、AIチャットに最初から並べる質問ボタン（伊藤さん 2026-12-23）。
// 設定の初期値（settings_schema.json の ai_chat_quick_prompts）と同じ。
var ChatQuickPrompts031 = []string{"これまでの経緯は？", "出てくる人物について教えて", "ほかの媒体は何て言ってる？", "チームにとってどういう意味？"}

// MigrateSettings031 は、質問ボタンが空の今の利用者にも、一度だけ入れる。
// 自分でボタンを決めている人は変えない。あとで消した人にも、もう入れない（印 todoku_migrated_0.3.1）。
func MigrateSettings031(db *database.DB, dataDir string) {
	marker := filepath.Join(dataDir, "todoku_migrated_0.3.1")
	if _, err := os.Stat(marker); err == nil {
		return
	}
	if raw, _ := db.GetSetting("ai_chat_quick_prompts"); strings.TrimSpace(raw) == "" || strings.TrimSpace(raw) == "[]" {
		data, _ := json.Marshal(ChatQuickPrompts031)
		if err := db.SetSetting("ai_chat_quick_prompts", string(data)); err != nil {
			log.Printf("todoku: could not update ai_chat_quick_prompts: %v", err)
			return
		}
	}
	if err := os.WriteFile(marker, []byte("1\n"), 0600); err != nil {
		log.Printf("todoku: could not write migration marker: %v", err)
	}
}

// hideToolbarButtons025 は、保存済みのボタンの並び（利用者が並べ替えたもの）で、
// 初期で隠すことにしたボタンを隠し、「この記事について話す」（talk）を取り除く。
// 並びが空（[]）なら画面側の初期値が使われるので、変えない。
func hideToolbarButtons025(raw string) (string, bool) {
	var items []map[string]any
	if err := json.Unmarshal([]byte(raw), &items); err != nil || len(items) == 0 {
		return raw, false
	}
	changed := false
	out := make([]map[string]any, 0, len(items))
	for _, item := range items {
		id, _ := item["id"].(string)
		if id == "talk" {
			changed = true
			continue
		}
		if hiddenByDefault025[id] {
			if v, ok := item["visible"].(bool); !ok || v {
				item["visible"] = false
				changed = true
			}
		}
		out = append(out, item)
	}
	if !changed {
		return raw, false
	}
	b, err := json.Marshal(out)
	if err != nil {
		return raw, false
	}
	return string(b), true
}
