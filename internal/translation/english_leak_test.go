package translation

import (
	"io"
	"net/http"
	"strings"
	"testing"
)

func TestEnglishLeaks(t *testing.T) {
	src := "Il campione turco è la chiave del benessere nerazzurro. Purtroppo si infortuna spesso e salterà anche la gara di oggi contro il Torino."
	leaky := "彼はインテルの本当の問題だ。 The Turkish champion is the key to the Nerazzurri's well-being.強さ、調和。 Unfortunately, he is often injured and will also miss today's match against Torino.彼の筋肉は。"
	if got := englishLeaks(src, leaky, "ja"); len(got) != 2 {
		t.Fatalf("want 2 leaks, got %d: %q", len(got), got)
	}
	clean := "ラウタロ・マルティネス（Lautaro Martínez）とAC Milanの試合。Serie A Enilive 2026/27。"
	if HasEnglishLeak(src, clean, "ja") {
		t.Errorf("names only should not count: %q", englishLeaks(src, clean, "ja"))
	}
	if HasEnglishLeak(src, leaky, "en") {
		t.Error("non-Japanese target must be ignored")
	}
	enSrc := "Lautaro scored twice and he is now the top scorer of the league, which is great for the club."
	if HasEnglishLeak(enSrc, "ラウタロは2得点。 he is now the top scorer of the league.", "ja") {
		t.Error("English source must be ignored")
	}
}

func TestGoogleRetranslatesEnglishLeak(t *testing.T) {
	src := "Il campione turco è la chiave del benessere nerazzurro. Purtroppo si infortuna spesso e salterà anche la gara di oggi contro il Torino."
	leak := "Unfortunately, he is often injured and will also miss today's match against Torino."
	translator := NewGoogleFreeTranslatorWithDB(&mockSettingsProvider{settings: map[string]string{}})
	translator.client.Transport = rtFunc(func(r *http.Request) (*http.Response, error) {
		body := `[[["トルコの王者はネラッズーリの鍵だ。` + leak + `","x"]]]`
		if r.URL.Query().Get("q") == leak {
			body = `[[["残念ながら彼はよく怪我をし、今日のトリノ戦も欠場する。","x"]]]`
		}
		return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(body))}, nil
	})
	out, err := translator.Translate(src, "ja")
	if err != nil || HasEnglishLeak(src, out, "ja") || !strings.Contains(out, "トリノ戦") {
		t.Fatalf("leak not fixed: %q %v", out, err)
	}
}
