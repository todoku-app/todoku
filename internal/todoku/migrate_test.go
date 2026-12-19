package todoku

import (
	"path/filepath"
	"testing"

	"MrRSS/internal/database"
	"MrRSS/internal/models"
)

func TestMigrateSettingsLiftsOldUsageLimitOnce(t *testing.T) {
	dir := t.TempDir()
	db, err := database.NewDB(filepath.Join(dir, "rss.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if err := db.Init(); err != nil {
		t.Fatal(err)
	}
	_ = db.SetSetting("ai_usage_limit", "20000")
	MigrateSettings(db, dir)
	if v, _ := db.GetSetting("ai_usage_limit"); v != "0" {
		t.Fatalf("got %q", v)
	}
	// 一度直したら、読者があとで決めた値は変えない
	_ = db.SetSetting("ai_usage_limit", "20000")
	MigrateSettings(db, dir)
	if v, _ := db.GetSetting("ai_usage_limit"); v != "20000" {
		t.Fatalf("second run changed it: %q", v)
	}
}

func TestMigrateSettings025(t *testing.T) {
	dir := t.TempDir()
	db, err := database.NewDB(filepath.Join(dir, "rss.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if err := db.Init(); err != nil {
		t.Fatal(err)
	}
	_ = db.SetSetting("image_gallery_enabled", "true")
	_ = db.SetSetting("ai_chat_enabled", "false")
	_ = db.SetSetting("article_toolbar_layout",
		`[{"id":"view","visible":true},{"id":"talk","visible":true},{"id":"favorite","visible":true},{"id":"shareX"}]`)
	if _, err := db.CreateAIProfile(&models.AIProfile{Name: "Gemini", Endpoint: "https://example.com", Model: "m"}); err != nil {
		t.Fatal(err)
	}
	MigrateSettings025(db, dir)
	if v, _ := db.GetSetting("image_gallery_enabled"); v != "false" {
		t.Fatalf("gallery %q", v)
	}
	if v, _ := db.GetSetting("ai_chat_enabled"); v != "true" {
		t.Fatalf("chat %q", v)
	}
	want := `[{"id":"view","visible":false},{"id":"favorite","visible":true},{"id":"shareX","visible":false}]`
	if v, _ := db.GetSetting("article_toolbar_layout"); v != want {
		t.Fatalf("toolbar %s", v)
	}
	// 一度直したら、読者があとで戻した値は変えない
	_ = db.SetSetting("image_gallery_enabled", "true")
	MigrateSettings025(db, dir)
	if v, _ := db.GetSetting("image_gallery_enabled"); v != "true" {
		t.Fatalf("second run changed it: %q", v)
	}
}

func TestMigrateSettings025WithoutAI(t *testing.T) {
	dir := t.TempDir()
	db, err := database.NewDB(filepath.Join(dir, "rss.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if err := db.Init(); err != nil {
		t.Fatal(err)
	}
	_ = db.SetSetting("ai_chat_enabled", "false")
	_ = db.SetSetting("article_toolbar_layout", "[]")
	MigrateSettings025(db, dir)
	if v, _ := db.GetSetting("ai_chat_enabled"); v != "false" {
		t.Fatalf("chat %q", v)
	}
	if v, _ := db.GetSetting("article_toolbar_layout"); v != "[]" {
		t.Fatalf("toolbar %q", v)
	}
}

func TestMigrateSettings026(t *testing.T) {
	dir := t.TempDir()
	db, err := database.NewDB(filepath.Join(dir, "rss.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if err := db.Init(); err != nil {
		t.Fatal(err)
	}
	_ = db.SetSetting("update_check_enabled", "false")
	MigrateSettings026(db, dir)
	if v, _ := db.GetSetting("update_check_enabled"); v != "true" {
		t.Fatalf("update check %q", v)
	}
	// 一度当てたら、利用者があとでオフにした値は変えない
	_ = db.SetSetting("update_check_enabled", "false")
	MigrateSettings026(db, dir)
	if v, _ := db.GetSetting("update_check_enabled"); v != "false" {
		t.Fatalf("second run changed it: %q", v)
	}
}
