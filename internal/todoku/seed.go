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
	{Title: "ガゼッタ（移籍）", URL: "https://www.gazzetta.it/dynamic-feed/rss/section/Calciomercato.xml", Category: SerieACategory},
	{Title: "コリエレ・デッロ・スポルト（移籍）", URL: "https://www.corrieredellosport.it/rss/calcio/calcio-mercato", Category: SerieACategory},
	{Title: "トゥット・メルカート・ウェブ（主要記事）", URL: "https://www.tuttomercatoweb.com/rss/?s=pp", Category: SerieACategory},
	{Title: "トゥット・メルカート・ウェブ（独占）", URL: "https://www.tuttomercatoweb.com/rss/?s=esclusiva", Category: SerieACategory},
	{Title: "トゥット・メルカート・ウェブ（公式発表）", URL: "https://www.tuttomercatoweb.com/rss/?s=ufficiale", Category: SerieACategory},
	{Title: "ANSA（カルチョ）", URL: "https://www.ansa.it/sito/notizie/sport/calcio/calcio_rss.xml", Category: SerieACategory},
	{Title: "ディ・マルツィオ（移籍）", URL: "https://www.gianlucadimarzio.com/rss/?section=2", Category: SerieACategory},
	{Title: "ディ・マルツィオ（Caffè Di Marzio）", URL: "https://www.gianlucadimarzio.com/rss/?section=51", Category: SerieACategory},
	{Title: "セリエA公式（YouTube）", URL: "https://www.youtube.com/feeds/videos.xml?channel_id=UCBJeMCIeLQos7wacox4hmLQ", Category: VideoCategory},
	{Title: "ガゼッタ（YouTube）", URL: "https://www.youtube.com/feeds/videos.xml?channel_id=UCTqO84FIYftBhoKByK54l7A", Category: VideoCategory},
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
	if err := os.WriteFile(marker, []byte("1\n"), 0600); err != nil {
		log.Printf("todoku: could not write seed marker: %v", err)
	}
}
