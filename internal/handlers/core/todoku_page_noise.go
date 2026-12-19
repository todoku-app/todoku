package core

import (
	"strings"

	"github.com/PuerkitoBio/goquery"
)

// todoku v0.2.5：同じURLに次の記事を積み上げていくページ（Mundo Deportivo など）では、
// ページの最後に「Cargando siguiente contenido...」（次のコンテンツを読み込み中…）という
// 読み込み中の札が残り、全文取得の本文が、訳すと「次のコンテンツを読み込み中…」で終わっていた。
// 読者には意味が分からないので、本文を取り出す前に、
//   - 読み込み中の札と、コメント欄を開くボタン（「Mostrar comentarios」）を取り除き、
//   - 記事（見出しh1を持つ article）が2本以上並んでいたら、最初の1本だけを残す。

// 読み込み中の札・コメント欄のボタンの目印（Mundo Deportivo・La Vanguardia は同じ作り）
const pageNoiseSelector = "#infinite-loading, .infinite-loading, [id^='infinite-scroll'], .c-detail__comments"

// 文字だけで見分ける札（ほかの媒体でも使われる言い回し）。小文字にして、前後の空白と「.」「…」を除いて比べる。
var pageNoisePhrases = map[string]bool{
	"cargando siguiente contenido": true,
	"cargando más contenido":       true,
	"cargando":                     true,
	"mostrar comentarios":          true,
	"loading next article":         true,
	"loading next story":           true,
	"loading more":                 true,
	"caricamento in corso":         true,
	"caricamento":                  true,
}

func normalizeNoiseText(text string) string {
	return strings.Trim(strings.ToLower(strings.Join(strings.Fields(text), " ")), " .…")
}

// keepFirstStackedArticle は、記事（見出しh1を持ち、ほかの article の中にない article）が
// 2本以上並んでいたら、最初の1本だけを残す。本文を取り出す前に使う。
func keepFirstStackedArticle(doc *goquery.Document) {
	articles := doc.Find("article").FilterFunction(func(_ int, s *goquery.Selection) bool {
		return s.Find("h1").Length() > 0 && s.ParentsFiltered("article").Length() == 0
	})
	if articles.Length() > 1 {
		articles.Slice(1, goquery.ToEnd).Remove()
	}
}

// removePageNoise は、取り出したあとの本文から、読み込み中の札とコメント欄のボタンを取り除く。
// （取り出す前に消すと、短い記事で本文の選び方が変わり、動画の説明文まで落ちることがあったため、後で消す）
func removePageNoise(content string) string {
	if strings.TrimSpace(content) == "" {
		return content
	}
	doc, err := goquery.NewDocumentFromReader(strings.NewReader(content))
	if err != nil {
		return content
	}
	removed := doc.Find(pageNoiseSelector).Remove().Length()
	doc.Find("p, div, span, button").Each(func(_ int, s *goquery.Selection) {
		if s.Children().Length() > 0 {
			return
		}
		if pageNoisePhrases[normalizeNoiseText(s.Text())] {
			s.Remove()
			removed++
		}
	})
	if removed == 0 {
		return content
	}
	out, err := doc.Find("body").Html()
	if err != nil {
		return content
	}
	return out
}
