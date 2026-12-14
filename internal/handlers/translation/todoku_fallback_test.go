package translation

import (
	"errors"
	"testing"

	translator "MrRSS/internal/translation"
)

// todoku: 上限（429）・エラー・空の答えは、どれも「失敗」としてGoogle翻訳に切り替える
func TestAITranslationFailed(t *testing.T) {
	cases := []struct {
		name       string
		err        error
		source, tr string
		want       bool
	}{
		{"rate limit", &translator.RateLimitError{}, "Ciao", "", true},
		{"error", errors.New("bad key"), "Ciao", "", true},
		{"empty answer", nil, "Ciao", "  ", true},
		{"ok", nil, "Ciao", "こんにちは", false},
		{"empty source", nil, "", "", false},
	}
	for _, c := range cases {
		if got := aiTranslationFailed(c.err, c.source, c.tr); got != c.want {
			t.Errorf("%s: got %v", c.name, got)
		}
	}
}
