// Package todoku はカルチョイズム版（todoku）の独自の初期設定を置く場所。
package todoku

import (
	"log"
	"os"
	"path/filepath"

	"MrRSS/internal/database"
	"MrRSS/internal/models"
)

// DefaultCategory は最初から登録しておくカテゴリの名前。
const DefaultCategory = "カルチョイズム・伊藤"

// 基本セット（伊藤さん決定 2026-12-14）：各媒体の得意分野だけ。試合速報やニュース全般は入れない。
const SerieACategory = "セリエA・移籍"
const VideoCategory = "動画"

var defaultFeeds = []models.Feed{
	{Title: "カルチョイズム", URL: "https://www.calcismo.com/feed", Category: DefaultCategory},
	{Title: "伊藤のnote", URL: "https://note.com/calcismo/rss", Category: DefaultCategory},
	{Title: "Gazzetta 移籍", URL: "https://www.gazzetta.it/dynamic-feed/rss/section/Calciomercato.xml", Category: SerieACategory},
	{Title: "CdS 移籍", URL: "https://www.corrieredellosport.it/rss/calcio/calcio-mercato", Category: SerieACategory},
	{Title: "TMW 主要", URL: "https://www.tuttomercatoweb.com/rss/?s=pp", Category: SerieACategory},
	{Title: "TMW 独占", URL: "https://www.tuttomercatoweb.com/rss/?s=esclusiva", Category: SerieACategory},
	{Title: "TMW 公式", URL: "https://www.tuttomercatoweb.com/rss/?s=ufficiale", Category: SerieACategory},
	{Title: "ANSA", URL: "https://www.ansa.it/sito/notizie/sport/calcio/calcio_rss.xml", Category: SerieACategory},
	{Title: "DiMarzio 移籍", URL: "https://www.gianlucadimarzio.com/rss/?section=2", Category: SerieACategory},
	{Title: "DiMarzio Caffè", URL: "https://www.gianlucadimarzio.com/rss/?section=51", Category: SerieACategory},
	{Title: "セリエA公式", URL: "https://www.youtube.com/feeds/videos.xml?channel_id=UCBJeMCIeLQos7wacox4hmLQ", Category: VideoCategory},
	{Title: "Gazzetta 動画", URL: "https://www.youtube.com/feeds/videos.xml?channel_id=UCTqO84FIYftBhoKByK54l7A", Category: VideoCategory},
}

// SeedDefaultFeeds は、初めて起動したとき（フィードが1つもないとき）だけ、
// カルチョイズム・伊藤のnoteと基本セットを登録する。外したあとに戻ってこないよう、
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
