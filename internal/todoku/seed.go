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

var defaultFeeds = []models.Feed{
	{Title: "カルチョイズム", URL: "https://www.calcismo.com/feed", Category: DefaultCategory},
	{Title: "伊藤のnote", URL: "https://note.com/calcismo/rss", Category: DefaultCategory},
}

// SeedDefaultFeeds は、初めて起動したとき（フィードが1つもないとき）だけ、
// カルチョイズムと伊藤のnoteを登録する。外したあとに戻ってこないよう、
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
