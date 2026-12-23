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

// cp1252Byte は、Windows-1252 として読んだときの文字 → 元のバイト（0x80〜0xFF）。
var cp1252Byte = func() map[rune]byte {
	m := map[rune]byte{}
	for b := 0x80; b <= 0xFF; b++ {
		if r := charmap.Windows1252.DecodeByte(byte(b)); r != utf8.RuneError {
			m[r] = byte(b)
		} else {
			m[rune(b)] = byte(b) // 0x81・0x8D・0x8F・0x90・0x9D は、そのままの番号の文字として残ることがある
		}
	}
	return m
}()

// FixMojibake は、UTF-8 の文字を Windows-1252 として読んで化けた文字列（「BarÃ§a」「Â¿」「â€œ」）を元に戻す。
// 化けた並び（先頭の字 + 続きの字）ごとに、戻すと正しい UTF-8 の1文字になるときだけ直す。
// 「São」のように、もともと正しい文字は並びの形にならないので触らない。
// 化けたときに失われた文字（「Ã�」：Á・Í などのどれか分からない）は、そこだけ「�」として残す。
func FixMojibake(s string) string {
	if !strings.ContainsAny(s, "ÃÂâÅÆÇÐÑÒÓð") {
		return s
	}
	runes := []rune(s)
	var b strings.Builder
	for i := 0; i < len(runes); {
		lead, ok := cp1252Byte[runes[i]]
		need := 0
		switch {
		case ok && lead >= 0xC2 && lead <= 0xDF:
			need = 1
		case ok && lead >= 0xE0 && lead <= 0xEF:
			need = 2
		case ok && lead >= 0xF0 && lead <= 0xF4:
			need = 3
		}
		if need > 0 && i+need < len(runes) {
			raw := []byte{lead}
			for k := 1; k <= need; k++ {
				c, ok := cp1252Byte[runes[i+k]]
				if !ok || c < 0x80 || c > 0xBF {
					raw = nil
					break
				}
				raw = append(raw, c)
			}
			if raw != nil && utf8.Valid(raw) {
				b.Write(raw)
				i += need + 1
				continue
			}
			if lead == 0xC3 && runes[i+1] == utf8.RuneError {
				b.WriteRune(utf8.RuneError)
				i += 2
				continue
			}
		}
		b.WriteRune(runes[i])
		i++
	}
	return b.String()
}

var markdownHeading = regexp.MustCompile(`(?m)^#{1,6}\s+`)

// StripMarkdownDecoration は、訳にAIが付けた飾りの記号（**強調**・__強調__・行頭の # 見出し）を取る
// （todoku v0.3.6。Claude Haiku が見出しの訳を「**…**」で囲むことがあった）。
// 元の文に同じ記号があるときは、そのまま残す。
func StripMarkdownDecoration(source, translated string) string {
	out := translated
	for _, mark := range []string{"**", "__"} {
		if strings.Contains(out, mark) && !strings.Contains(source, mark) {
			out = strings.ReplaceAll(out, mark, "")
		}
	}
	if !markdownHeading.MatchString(source) {
		out = markdownHeading.ReplaceAllString(out, "")
	}
	if out != translated {
		out = strings.TrimSpace(out)
	}
	return out
}
