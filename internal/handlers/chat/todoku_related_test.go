package chat

import (
	"context"
	"strings"
	"testing"
	"time"

	"MrRSS/internal/database"
	"MrRSS/internal/models"
)

func relatedDB(t *testing.T) *database.DB {
	t.Helper()
	db, err := database.NewDB(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	if err := db.Init(); err != nil {
		t.Fatal(err)
	}
	return db
}

func TestRecentReportsFindsRelatedArticlesFromOwnFeeds(t *testing.T) {
	db := relatedDB(t)
	now := time.Date(2026, 12, 23, 10, 0, 0, 0, time.UTC)
	tmw, _ := db.AddFeed(&models.Feed{Title: "TMW", URL: "https://example.org/tmw"})
	gds, _ := db.AddFeed(&models.Feed{Title: "Gazzetta", URL: "https://example.org/gds"})
	save := func(feed int64, title, summary string, ago time.Duration) int64 {
		a := &models.Article{FeedID: feed, Title: title, URL: "https://example.org/" + title, PublishedAt: now.Add(-ago), OriginalSummary: summary, HasValidPublishedTime: true}
		if err := db.SaveArticle(a); err != nil {
			t.Fatal(err)
		}
		got, err := db.GetArticleByURL(a.URL)
		if err != nil || got == nil {
			t.Fatalf("saved article missing: %v", err)
		}
		return got.ID
	}
	current := save(gds, "Inter, Chivu esonerato: Lautaro e Barella delusi", "<p>Il club ha deciso.</p>", time.Hour)
	save(tmw, "Chivu, l'Inter pensa a Thiago Motta per la panchina", "<b>Contatti</b> avviati con l'agente.", 3*24*time.Hour)
	save(gds, "Lautaro: il messaggio a Chivu dopo l'esonero", "", 2*24*time.Hour)
	save(tmw, "Chivu e l'Inter, la storia di un anno", "", 30*24*time.Hour)   // 古すぎる
	save(tmw, "Roma, Gasperini prepara la sfida al Napoli", "", 24*time.Hour) // 関係ない

	req := ChatRequest{ArticleID: current, ArticleContent: "<p>L'Inter ha esonerato Chivu dopo la sconfitta.</p>", Messages: []ChatMessage{{Role: "user", Content: "後任は誰になりそう？"}}}
	reports := findRecentReports(context.Background(), db, req, now)
	if len(reports) != 2 {
		t.Fatalf("want 2 related reports, got %+v", reports)
	}
	if !strings.Contains(reports[0].Title, "Lautaro") || !strings.Contains(reports[1].Title, "Thiago Motta") {
		t.Fatalf("not newest first: %+v", reports)
	}
	text := formatRecentReports(reports, now)
	for _, want := range []string{"最近の報道", "12月20日（3日前）・TMW：Chivu, l'Inter pensa a Thiago Motta", "Contatti avviati", "12月21日（2日前）・Gazzetta"} {
		if !strings.Contains(text, want) {
			t.Fatalf("missing %q in:\n%s", want, text)
		}
	}
	if strings.Contains(text, "<b>") || strings.Contains(text, "esonerato: Lautaro e Barella") {
		t.Fatalf("html or the current article leaked:\n%s", text)
	}
}

func TestRecentReportsEmptyWithoutMatches(t *testing.T) {
	db := relatedDB(t)
	req := ChatRequest{ArticleTitle: "Una giornata tranquilla", Messages: []ChatMessage{{Role: "user", Content: "要約して"}}}
	if got := findRecentReports(context.Background(), db, req, time.Now()); len(got) != 0 {
		t.Fatalf("got %+v", got)
	}
}
