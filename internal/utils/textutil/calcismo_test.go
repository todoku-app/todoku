package textutil

import (
	"os"
	"strings"
	"testing"
)

func TestCalcismoText(t *testing.T) {
	txt := CleanCalcismoText("【tab:概要・みどころ:非表示】 (試合のポイント・見どころをここに書く) 【tab:スタメン】 インテルの先発 [&#8230;]")
	if txt != "インテルの先発 [&#8230;]" {
		t.Fatalf("text: %q", txt)
	}
}

func TestCalcismoOtherSitesUntouched(t *testing.T) {
	other := PrepareArticleContent("<p>【tab:スタメン】</p><p>x</p>", "https://example.com/a")
	if !strings.Contains(other, "【tab:") {
		t.Fatalf("other sites must be untouched")
	}
}

func TestCalcismoSample(t *testing.T) {
	path := os.Getenv("CALCISMO_SAMPLE")
	if path == "" {
		t.Skip("no sample")
	}
	raw, _ := os.ReadFile(path)
	s := string(raw)
	i := strings.Index(s, `<div class="post_content">`)
	body := s[i:]
	if len(body) > 40000 {
		body = body[:40000]
	}
	out := PrepareArticleContent(body, "https://calcismo.com/italy/inter/49670/")
	if out2 := os.Getenv("CALCISMO_OUT"); out2 != "" {
		_ = os.WriteFile(out2, []byte(out), 0o644)
	}
	if strings.Contains(out, "【tab:") || strings.Contains(out, "ここに書く") {
		t.Fatalf("markers left")
	}
	for _, want := range []string{"インテルの先発", "インテルは12月13日", "TuttoMercatoWeb：5", "アバーテ"} {
		if !strings.Contains(out, want) {
			t.Fatalf("missing %s", want)
		}
	}
	if out2 := os.Getenv("CALCISMO_OUT"); out2 != "" {
		_ = os.WriteFile(out2, []byte(out), 0o644)
	}
}

func TestCalcismoDescription(t *testing.T) {
	out := PrepareArticleContent(`<p><img src="https://calcismo.com/a.jpg"></p>【tab:概要・みどころ:非表示】 (試合のポイント・見どころをここに書く) 【tab:スタメン】 インテルの先発`, "https://calcismo.com/italy/inter/1/")
	if strings.Contains(out, "【tab:") || strings.Contains(out, "ここに書く") || !strings.Contains(out, "インテルの先発") {
		t.Fatalf("desc: %s", out)
	}
}
