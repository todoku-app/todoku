package todoku

import (
	"log"
	"os"
	"path/filepath"

	"MrRSS/internal/database"
	"MrRSS/internal/translation"
)

// MigrateData036 は、保存済みの見出しの訳と保存した訳から、AIが付けた「**…**」などの飾りの記号を
// 一度だけ取る（印 todoku_migrated_0.3.6）。
func MigrateData036(db *database.DB, dataDir string) {
	marker := filepath.Join(dataDir, "todoku_migrated_0.3.6")
	if _, err := os.Stat(marker); err == nil {
		return
	}
	n, err := repairData036(db)
	if err != nil {
		log.Printf("todoku: v0.3.6 repair failed: %v", err)
		return
	}
	log.Printf("todoku: v0.3.6 repair: %d translations fixed", n)
	if err := os.WriteFile(marker, []byte("1\n"), 0600); err != nil {
		log.Printf("todoku: could not write migration marker: %v", err)
	}
}

func repairData036(db *database.DB) (int, error) {
	type row struct {
		id       int64
		src, out string
	}
	collect := func(query string) ([]row, error) {
		q, err := db.Query(query)
		if err != nil {
			return nil, err
		}
		defer q.Close()
		var rows []row
		for q.Next() {
			var r row
			if err := q.Scan(&r.id, &r.src, &r.out); err != nil {
				return nil, err
			}
			rows = append(rows, r)
		}
		return rows, q.Err()
	}
	fixed := 0
	for _, target := range []struct{ query, update string }{
		{`SELECT id, COALESCE(title,''), translated_title FROM articles WHERE translated_title LIKE '%**%' OR translated_title LIKE '%#%' OR translated_title LIKE '%\_\_%' ESCAPE '\'`,
			`UPDATE articles SET translated_title = ? WHERE id = ?`},
		{`SELECT id, source_text, translated_text FROM translation_cache WHERE provider LIKE 'ai:%' AND (translated_text LIKE '%**%' OR translated_text LIKE '%#%' OR translated_text LIKE '%\_\_%' ESCAPE '\')`,
			`UPDATE translation_cache SET translated_text = ? WHERE id = ?`},
	} {
		rows, err := collect(target.query)
		if err != nil {
			return fixed, err
		}
		for _, r := range rows {
			clean := translation.StripMarkdownDecoration(r.src, r.out)
			if clean == r.out || clean == "" {
				continue
			}
			if _, err := db.Exec(target.update, clean, r.id); err != nil {
				return fixed, err
			}
			fixed++
		}
	}
	return fixed, nil
}
