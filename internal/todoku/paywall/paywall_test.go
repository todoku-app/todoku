package paywall

import (
	"path/filepath"
	"testing"
	"time"

	"MrRSS/internal/database"
	"MrRSS/internal/models"
)

// 2026-12-19 に各媒体のページから写した、見分けに使う部分
func TestDetect(t *testing.T) {
	cases := []struct {
		name, page, url string
		paid            bool
	}{
		{"Gazzetta G+", `{"isAccessibleForFree":false,"hasPart":{"@type":"WebPageElement","isAccessibleForFree":"False","cssSelector":".bck-freemium__wall"}}`, "https://www.gazzetta.it/Calciomercato/19-12-2026/a.shtml", true},
		{"Gazzetta video", `{"isAccessibleForFree":true}`, "https://video.gazzetta.it/x/", false},
		{"CdS Plus", `{"@type":"NewsArticle", "isAccessibleForFree": false, "hasPart": {}}`, "https://www.corrieredellosport.it/news/x", true},
		{"CdS free", `{"premium":"false"}`, "https://www.corrieredellosport.it/news/y", false},
		{"Marca free", `ueDataLayer.be_content_premium= "0";`, "https://www.marca.com/futbol/a.html", false},
		{"Marca premium", `ueDataLayer.be_content_premium= "1";`, "https://www.marca.com/futbol/b.html", true},
		{"MD free", `"accessType":"abierto-libre"`, "https://www.mundodeportivo.com/futbol/a.html", false},
		{"MD closed", `"accessType":"cerrado"`, "https://www.mundodeportivo.com/futbol/b.html", true},
		{"other site uses Marca words", `be_content_premium= "1"`, "https://example.com/a", false},
	}
	for _, c := range cases {
		if paid, _ := Detect(c.page, c.url); paid != c.paid {
			t.Errorf("%s: got %v", c.name, paid)
		}
	}
}

func TestLead(t *testing.T) {
	page := `<head><meta name="description" content=""><meta property="og:description" content="L&#039;ex ds racconta il &quot;mercato&quot;"></head>`
	if got := Lead(page); got != `L'ex ds racconta il "mercato"` {
		t.Fatalf("got %q", got)
	}
}

func TestHideAndRestorePaidArticles(t *testing.T) {
	dir := t.TempDir()
	db, err := database.NewDB(filepath.Join(dir, "rss.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if err := db.Init(); err != nil {
		t.Fatal(err)
	}
	feedID, err := db.AddFeed(&models.Feed{Title: "G", URL: "https://www.gazzetta.it/feed.xml"})
	if err != nil {
		t.Fatal(err)
	}
	now := time.Now()
	for i, u := range []string{"https://www.gazzetta.it/a", "https://www.gazzetta.it/b", "https://www.gazzetta.it/c"} {
		if _, err := db.Exec(`INSERT INTO articles (feed_id, title, url, published_at, unique_id) VALUES (?, ?, ?, ?, ?)`, feedID, u, u, now, u); err != nil {
			t.Fatal(err, i)
		}
	}
	ids := map[string]int64{}
	rows, _ := db.Query(`SELECT id, url FROM articles`)
	for rows.Next() {
		var id int64
		var u string
		_ = rows.Scan(&id, &u)
		ids[u] = id
	}
	rows.Close()
	a, b, c := ids["https://www.gazzetta.it/a"], ids["https://www.gazzetta.it/b"], ids["https://www.gazzetta.it/c"]
	// c は利用者が自分で非表示にした会員限定の記事
	_ = db.SetArticleHidden(c, true)
	// 「外さない（印だけ）」にした人
	_ = db.SetSetting("todoku_hide_paid_articles", "false")

	Record(db, a, true, "jsonld")
	Record(db, b, false, "")
	Record(db, c, true, "jsonld")
	if got := PaidArticles(db, []int64{a, b, c}); !got[a] || got[b] || !got[c] {
		t.Fatalf("paid %v", got)
	}
	hidden := func(id int64) bool {
		var h bool
		_ = db.QueryRow(`SELECT is_hidden FROM articles WHERE id = ?`, id).Scan(&h)
		return h
	}
	// オフ：印だけで、一覧からは外さない
	if hidden(a) || hidden(b) {
		t.Fatal("must not hide by default")
	}
	_ = db.SetSetting("todoku_hide_paid_articles", "true")
	SyncPaidHidden(db)
	if !hidden(a) || hidden(b) || !hidden(c) {
		t.Fatal("hide failed")
	}
	_ = db.SetSetting("todoku_hide_paid_articles", "false")
	SyncPaidHidden(db)
	if hidden(a) || hidden(b) {
		t.Fatal("restore failed")
	}
	if !hidden(c) {
		t.Fatal("article hidden by the reader must stay hidden")
	}
}

func TestHidePaidArticlesIsOnByDefault(t *testing.T) {
	dir := t.TempDir()
	db, err := database.NewDB(filepath.Join(dir, "rss.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if err := db.Init(); err != nil {
		t.Fatal(err)
	}
	if v, _ := db.GetSetting("todoku_hide_paid_articles"); v != "true" {
		t.Fatalf("default %q", v)
	}
}
