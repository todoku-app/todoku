package feed

import (
	"html"
	"regexp"
	"strings"
)

var feedTextTag = regexp.MustCompile(`</?[a-zA-Z][^<>]*>`)
var feedTextSpaces = regexp.MustCompile(`\s+`)

// CleanFeedText は、見出しや書いた人に紛れたHTMLを、ふつうの文字に戻す（todoku v0.3.4）。
// CdS・Tuttosport などは、見出しの CDATA に「&egrave;」「&#39;」「<p>」をそのまま入れてくる。
// 見出しは文字として表示するので、タグを外し、文字参照（&egrave; → è）を戻す。
func CleanFeedText(s string) string {
	if !strings.ContainsAny(s, "<&") {
		return s
	}
	s = feedTextTag.ReplaceAllString(s, " ")
	s = html.UnescapeString(s)
	s = strings.ReplaceAll(s, "\u00a0", " ")
	return strings.TrimSpace(feedTextSpaces.ReplaceAllString(s, " "))
}
