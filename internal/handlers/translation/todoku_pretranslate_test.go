package translation

import (
	"context"
	"fmt"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"MrRSS/internal/handlers/core"
)

type countingTranslator struct{ calls atomic.Int32 }

func (c *countingTranslator) Translate(text, _ string) (string, error) {
	c.calls.Add(1)
	return "訳：" + text, nil
}

// v0.3.7：新しい媒体だけ、新しい順に10本を先に訳す。前から読んでいる媒体と古い記事は触らない
func TestPretranslateNewFeeds(t *testing.T) {
	db := setupDB(t)
	for k, v := range map[string]string{"translation_enabled": "true", "target_language": "ja", "translation_provider": "google"} {
		if err := db.SetSetting(k, v); err != nil {
			t.Fatal(err)
		}
	}
	addFeed := func(title string) int64 {
		res, err := db.Exec(`INSERT INTO feeds (title, url) VALUES (?, ?)`, title, "https://example.com/"+title)
		if err != nil {
			t.Fatal(err)
		}
		id, _ := res.LastInsertId()
		return id
	}
	addArticle := func(feed int64, i int, title, translated string) {
		if _, err := db.Exec(`INSERT INTO articles (feed_id, title, url, unique_id, published_at, translated_title) VALUES (?, ?, ?, ?, ?, ?)`,
			feed, title, fmt.Sprintf("https://example.com/%d/%d", feed, i), fmt.Sprintf("u%d-%d", feed, i),
			time.Date(2026, 12, 1, 0, i, 0, 0, time.UTC), translated); err != nil {
			t.Fatal(err)
		}
	}
	old := addFeed("前から読んでいる媒体")
	addArticle(old, 0, "Inter batte il Milan", "インテルがミランに勝利")
	addArticle(old, 1, "Napoli, vittoria", "")

	tr := &countingTranslator{}
	h := &core.Handler{DB: db, Translator: tr}
	ctx := context.Background()

	// 初めて動いたとき：前から読んでいる媒体は済みにして、訳さない
	if n, err := PretranslateNewFeeds(ctx, h); err != nil || n != 0 || tr.calls.Load() != 0 {
		t.Fatalf("first run n=%d err=%v calls=%d", n, err, tr.calls.Load())
	}

	// 新しく登録した媒体：12本のうち新しい10本だけ。日本語の見出しは訳さずそのまま
	fresh := addFeed("新しい媒体")
	for i := 0; i < 11; i++ {
		addArticle(fresh, i, fmt.Sprintf("Titolo %02d", i), "")
	}
	addArticle(fresh, 11, "三笘が先発", "")
	// 取り込みの直後に、一覧の表示で1本だけ訳されていても、新しい媒体のまま
	if _, err := db.Exec(`UPDATE articles SET translated_title = '表示で訳した' WHERE unique_id = ?`, fmt.Sprintf("u%d-9", fresh)); err != nil {
		t.Fatal(err)
	}
	n, err := PretranslateNewFeeds(ctx, h)
	if err != nil || n != 8 {
		t.Fatalf("new feed n=%d err=%v", n, err)
	}
	var translated, untouched, japanese string
	_ = db.QueryRow(`SELECT translated_title FROM articles WHERE unique_id = ?`, fmt.Sprintf("u%d-10", fresh)).Scan(&translated)
	_ = db.QueryRow(`SELECT COALESCE(translated_title,'') FROM articles WHERE unique_id = ?`, fmt.Sprintf("u%d-1", fresh)).Scan(&untouched)
	_ = db.QueryRow(`SELECT translated_title FROM articles WHERE unique_id = ?`, fmt.Sprintf("u%d-11", fresh)).Scan(&japanese)
	if translated != "訳：Titolo 10" || untouched != "" || japanese != "三笘が先発" {
		t.Fatalf("translated=%q untouched=%q japanese=%q", translated, untouched, japanese)
	}
	var oldUntouched string
	_ = db.QueryRow(`SELECT COALESCE(translated_title,'') FROM articles WHERE unique_id = ?`, fmt.Sprintf("u%d-1", old)).Scan(&oldUntouched)
	if oldUntouched != "" {
		t.Fatal("old feed was translated")
	}

	// 済んだ媒体は二度とやらない
	before := tr.calls.Load()
	if n, _ := PretranslateNewFeeds(ctx, h); n != 0 || tr.calls.Load() != before {
		t.Fatalf("second run n=%d", n)
	}
	raw, _ := db.GetSetting(pretranslatedKey)
	if !strings.Contains(","+raw+",", fmt.Sprintf(",%d,", fresh)) {
		t.Fatalf("done set %q", raw)
	}

	// 翻訳がオフなら何もしない
	_ = db.SetSetting("translation_enabled", "false")
	another := addFeed("もう1つ")
	addArticle(another, 0, "Titolo", "")
	if n, _ := PretranslateNewFeeds(ctx, h); n != 0 {
		t.Fatalf("disabled n=%d", n)
	}
}
