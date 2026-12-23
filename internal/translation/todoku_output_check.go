package translation

// todoku v0.3.3：AIの訳に、AIの独り言（「Wait, I should…」「Hmm, the source … means …」など）が
// 混ざっていないかを確かめる。混ざっていたら、その訳は使わずに次のAI（最後はGoogle翻訳）へ回す。
// Claude Haiku などが、訳したあとに英語で考え直しを書き足すことがあった。

import (
	"errors"
	"regexp"
	"strings"
	"unicode/utf8"

	"golang.org/x/text/encoding/charmap"
)

// ErrAICommentary は、訳にAIの独り言が混ざっていたこと。
var ErrAICommentary = errors.New("translation contained AI commentary")

var (
	commentaryLineStart = regexp.MustCompile(`(?im)^\s*[*_"'“(]*\s*(wait\b|hmm+\b|let me\b|let's\b|i should\b|i'll\b|i will\b|i think\b|i need\b|actually,|okay,|ok,|note:|notes:|final( answer| translation| version)?\s*:|better( translation)?\s*:|translation\s*:|the source\b|source\s*:|here('s| is)\b|natural (japanese|chinese|korean|english)\b|keep (it|close|concise)\b|so the translation\b|alternatively\b|or maybe\b)`)
	commentaryPhrase    = regexp.MustCompile(`(?i)(the source (text |headline |sentence )?(says|is|means|reads)|\bmeans "|\bmeans “|natural japanese|i should translate|let me (produce|give|translate|try)|clean translation|final answer|proper translation|\blet me\b|(\.\.\.|…)\s*no,|\bno, (correct|wait|actually|let)\b|\bi should\b)`)
)

// LooksLikeAICommentary は、訳にAIの独り言らしい英語の文が混ざっているか。
// 元の文に同じ言い回しがある（英語の記事を訳すときなど）ときは、混ざっているとはみなさない。
func LooksLikeAICommentary(source, translated string) bool {
	src := strings.ToLower(source)
	for _, m := range commentaryLineStart.FindAllStringSubmatch(translated, -1) {
		if !strings.Contains(src, strings.ToLower(strings.TrimSpace(m[1]))) {
			return true
		}
	}
	for _, m := range commentaryPhrase.FindAllString(translated, -1) {
		if !strings.Contains(src, strings.ToLower(m)) {
			return true
		}
	}
	return false
}

// FixMojibake は、UTF-8 の文字を Windows-1252 として読んで化けた文字列（「BarÃ§a」）を元に戻す。
// 明らかに化けているもの（Ã・Â などのあとに続く並び）で、戻した結果が正しい UTF-8 になるときだけ直す。
func FixMojibake(s string) string {
	if !strings.ContainsAny(s, "ÃÂ") {
		return s
	}
	raw, err := charmap.Windows1252.NewEncoder().String(s)
	if err != nil {
		raw, err = charmap.ISO8859_1.NewEncoder().String(s)
		if err != nil {
			return s
		}
	}
	if !utf8.ValidString(raw) || raw == s || strings.Count(raw, "Ã") >= strings.Count(s, "Ã") && strings.Count(raw, "Â") >= strings.Count(s, "Â") {
		return s
	}
	return raw
}
