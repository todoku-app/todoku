package todoku

import (
	"log"
	"os"
	"path/filepath"

	"MrRSS/internal/database"
	"MrRSS/internal/translation"
)

// MigrateData033 は v0.3.3 の直しを、保存済みの記事に一度だけ当てる（印 todoku_migrated_0.3.3）。
//   - 文字化けした見出し・書いた人（「BarÃ§a」「SolÃ©」）を元に戻す。明らかに化けているものだけ
//   - AIの独り言が混ざった訳（見出しの訳と、保存した訳）を消す。次に開いたとき訳し直す
func MigrateData033(db *database.DB, dataDir string) {
	marker := filepath.Join(dataDir, "todoku_migrated_0.3.3")
	if _, err := os.Stat(marker); err == nil {
		return
	}
	fixedText, clearedTitles, clearedCache, err := repairData033(db)
	if err != nil {
		log.Printf("todoku: v0.3.3 repair failed: %v", err)
		return
	}
	log.Printf("todoku: v0.3.3 repair: %d titles/authors fixed, %d translated titles and %d saved translations cleared", fixedText, clearedTitles, clearedCache)
	if err := os.WriteFile(marker, []byte("1\n"), 0600); err != nil {
		log.Printf("todoku: could not write migration marker: %v", err)
	}
}

func repairData033(db *database.DB) (fixedText, clearedTitles, clearedCache int, err error) {
	type row struct {
		id                                  int64
		title, author, translation, summary string
	}
	var rows []row
	q, err := db.Query(`SELECT id, COALESCE(title,''), COALESCE(author,''), COALESCE(translated_title,''), COALESCE(original_summary,'') FROM articles
		WHERE title LIKE '%Ã%' OR title LIKE '%Â%' OR author LIKE '%Ã%' OR author LIKE '%Â%'
		   OR original_summary LIKE '%Ã%' OR original_summary LIKE '%Â%'
		   OR translated_title GLOB '*[A-Za-z][A-Za-z][A-Za-z]*'`)
	if err != nil {
		return 0, 0, 0, err
	}
	for q.Next() {
		var r row
		if q.Scan(&r.id, &r.title, &r.author, &r.translation, &r.summary) == nil {
			rows = append(rows, r)
		}
	}
	q.Close()
	for _, r := range rows {
		title, author, summary := translation.FixMojibake(r.title), translation.FixMojibake(r.author), translation.FixMojibake(r.summary)
		if title != r.title || author != r.author || summary != r.summary {
			if _, err := db.Exec(`UPDATE articles SET title = ?, author = ?, original_summary = ? WHERE id = ?`, title, author, summary, r.id); err != nil {
				return fixedText, clearedTitles, clearedCache, err
			}
			fixedText++
		}
		if r.translation != "" && translation.LooksLikeAICommentary(title, r.translation) {
			if _, err := db.Exec(`UPDATE articles SET translated_title = '' WHERE id = ?`, r.id); err != nil {
				return fixedText, clearedTitles, clearedCache, err
			}
			clearedTitles++
		}
	}
	// 本文（RSSに入っていた本文を保存したもの）も、化けていれば戻す
	type content struct {
		id   int64
		text string
	}
	var contents []content
	cq, err := db.Query(`SELECT article_id, content FROM article_contents WHERE content LIKE '%Ã%' OR content LIKE '%Â%'`)
	if err != nil {
		return fixedText, clearedTitles, clearedCache, err
	}
	for cq.Next() {
		var c content
		if cq.Scan(&c.id, &c.text) == nil {
			contents = append(contents, c)
		}
	}
	cq.Close()
	for _, c := range contents {
		if fixed := translation.FixMojibake(c.text); fixed != c.text {
			if _, err := db.Exec(`UPDATE article_contents SET content = ? WHERE article_id = ?`, fixed, c.id); err != nil {
				return fixedText, clearedTitles, clearedCache, err
			}
			fixedText++
		}
	}
	type cached struct {
		id             int64
		source, output string
	}
	var bad []int64
	c, err := db.Query(`SELECT id, source_text, translated_text FROM translation_cache WHERE provider LIKE 'ai:%'`)
	if err != nil {
		return fixedText, clearedTitles, clearedCache, err
	}
	for c.Next() {
		var e cached
		if c.Scan(&e.id, &e.source, &e.output) == nil && translation.LooksLikeAICommentary(e.source, e.output) {
			bad = append(bad, e.id)
		}
	}
	c.Close()
	for _, id := range bad {
		if _, err := db.Exec(`DELETE FROM translation_cache WHERE id = ?`, id); err != nil {
			return fixedText, clearedTitles, clearedCache, err
		}
		clearedCache++
	}
	return fixedText, clearedTitles, clearedCache, nil
}
