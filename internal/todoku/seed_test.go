package todoku

import (
	"encoding/json"
	"regexp"
	"testing"
)

func TestDefaultRuleMatchesItalianHighlightsOnly(t *testing.T) {
	var rules []struct {
		Conditions []struct {
			Field, Operator, Value string
		}
	}
	if err := json.Unmarshal([]byte(defaultRules), &rules); err != nil {
		t.Fatal(err)
	}
	re := regexp.MustCompile(rules[0].Conditions[1].Value)
	hide := []string{
		"McTominay Risponde a Pulisic! | NAPOLI-MILAN | HIGHLIGHTS | SERIE A ENILIVE 2026/27",
		"Zaccagni Eroe dal Dischetto | LAZIO-ROMA | HIGHLIGHTS | SERIE A ENILIVE 2026/27",
	}
	keep := []string{
		"Pulisic and McTominay Share the Glory | NAPOLI-MILAN | HIGHLIGHTS | Serie A 2026/27",
		"REMUNTADA COMO | From 0-1 to 2-1 UNCUT | Serie A ENILIVE 2026/27",
		"14 GOALS IN 14 GAMES FOR MALEN 😱",
	}
	for _, s := range hide {
		if !re.MatchString(s) {
			t.Errorf("should hide: %s", s)
		}
	}
	for _, s := range keep {
		if re.MatchString(s) {
			t.Errorf("should keep: %s", s)
		}
	}
}

func TestClubSetsLoad(t *testing.T) {
	sets, err := loadClubSets()
	if err != nil {
		t.Fatal(err)
	}
	if len(sets) != 5 { // コモは v0.2.7 で外した（伊藤さん 2026-12-21）
		t.Fatalf("want 5 clubs, got %d", len(sets))
	}
	for _, c := range sets {
		if c.ID == "" || c.Name == "" || len(c.Feeds) == 0 {
			t.Errorf("incomplete club: %+v", c)
		}
	}
}

func TestDefaultFeedsHaveNoCalcismoCategory(t *testing.T) {
	if len(defaultFeeds) != 13 {
		t.Fatalf("基本セットは13媒体（セリエA・移籍6、読み物5、動画2）: %d", len(defaultFeeds))
	}
	for _, f := range defaultFeeds {
		if f.Category != SerieACategory && f.Category != VideoCategory && f.Category != ReadingCategory {
			t.Errorf("想定外のカテゴリ: %s %s", f.Title, f.Category)
		}
	}
}
