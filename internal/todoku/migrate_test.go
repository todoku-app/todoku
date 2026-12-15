package todoku

import (
	"path/filepath"
	"testing"

	"MrRSS/internal/database"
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
