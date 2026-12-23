package todoku

import (
	"log"
	"os"
	"path/filepath"

	"MrRSS/internal/database"
	"MrRSS/internal/feed"
)

// MigrateData034 は、保存済みの見出し・書いた人・見出しの訳に紛れた「&egrave;」「&#39;」「<p>」を、
// 一度だけ文字に戻す（印 todoku_migrated_0.3.4）。CdS・Tuttosport・DiMarzio など。
func MigrateData034(db *database.DB, dataDir string) {
	marker := filepath.Join(dataDir, "todoku_migrated_0.3.4")
	if _, err := os.Stat(marker); err == nil {
		return
	}
	n, err := repairData034(db)
	if err != nil {
		log.Printf("todoku: v0.3.4 repair failed: %v", err)
		return
	}
	log.Printf("todoku: v0.3.4 repair: %d articles fixed", n)
	if err := os.WriteFile(marker, []byte("1\n"), 0600); err != nil {
		log.Printf("todoku: could not write migration marker: %v", err)
	}
}

func repairData034(db *database.DB) (int, error) {
	type row struct {
		id                         int64
		title, author, translation string
	}
	var rows []row
	q, err := db.Query(`SELECT id, COALESCE(title,''), COALESCE(author,''), COALESCE(translated_title,'') FROM articles
		WHERE title GLOB '*&[a-zA-Z#]*;*' OR title GLOB '*<[a-zA-Z/]*>*'
		   OR author GLOB '*&[a-zA-Z#]*;*' OR author GLOB '*<[a-zA-Z/]*>*'
		   OR translated_title GLOB '*&[a-zA-Z#]*;*' OR translated_title GLOB '*<[a-zA-Z/]*>*'`)
	if err != nil {
		return 0, err
	}
	for q.Next() {
		var r row
		if err := q.Scan(&r.id, &r.title, &r.author, &r.translation); err != nil {
			q.Close()
			return 0, err
		}
		rows = append(rows, r)
	}
	q.Close()
	fixed := 0
	for _, r := range rows {
		t, a, tr := feed.CleanFeedText(r.title), feed.CleanFeedText(r.author), feed.CleanFeedText(r.translation)
		if t == r.title && a == r.author && tr == r.translation {
			continue
		}
		if _, err := db.Exec(`UPDATE articles SET title = ?, author = ?, translated_title = ? WHERE id = ?`, t, a, tr, r.id); err != nil {
			return fixed, err
		}
		fixed++
	}
	return fixed, nil
}
