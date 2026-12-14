package translation

import (
	"context"
	"regexp"
	"strings"
	"unicode"
)

// todoku: Googleの無料翻訳は、イタリア語→英語→日本語と訳すため、長い段落でまれに
// 一部の文だけ途中の英語のまま返すことがある。日本語へ訳すときだけ、その英語の文を見つけて
// 訳し直す。それでも残る訳は保存しない（次に開いたとき訳し直す）。

// 英語にだけある短い語。イタリア語・スペイン語などとは重ならないものを選ぶ。
var englishMarkers = map[string]bool{
	"the": true, "is": true, "are": true, "was": true, "were": true, "has": true, "have": true,
	"had": true, "will": true, "would": true, "with": true, "that": true, "this": true,
	"they": true, "there": true, "he": true, "she": true, "his": true, "her": true, "of": true,
	"and": true, "to": true, "for": true, "it": true, "but": true, "not": true, "been": true,
	"from": true, "which": true, "who": true, "its": true, "their": true, "we": true, "our": true,
	"be": true, "also": true, "without": true,
}

var latinWord = regexp.MustCompile(`[A-Za-z']+`)

// 日本語の文字（ひらがな・カタカナ・漢字）と日本語の句読点で区切った、ラテン文字だけのかたまり。
var nonJapaneseRun = regexp.MustCompile(`[^\p{Hiragana}\p{Katakana}\p{Han}。、「」『』（）！？・ー]+`)

func isJapaneseTarget(targetLang string) bool {
	return strings.HasPrefix(strings.ToLower(targetLang), "ja")
}

func englishMarkerCount(text string) (markers, words int) {
	for _, w := range latinWord.FindAllString(text, -1) {
		words++
		if englishMarkers[strings.ToLower(strings.Trim(w, "'"))] {
			markers++
		}
	}
	return markers, words
}

// looksEnglish は、元の文章が英語かどうか。英語の記事なら、訳に英語が残っても直さない。
func looksEnglish(text string) bool {
	markers, words := englishMarkerCount(text)
	return words >= 5 && markers*100 >= words*15
}

// englishLeaks は、日本語への訳の中に残った英語の文を返す。
// チーム名や人名だけのラテン文字（例：AC Milan、Lautaro Martínez）は、英語の文と見なさない。
func englishLeaks(source, translated, targetLang string) []string {
	if !isJapaneseTarget(targetLang) || looksEnglish(source) {
		return nil
	}
	sourceWords := map[string]bool{}
	for _, w := range latinWord.FindAllString(source, -1) {
		sourceWords[strings.ToLower(w)] = true
	}
	var leaks []string
	for _, run := range nonJapaneseRun.FindAllString(translated, -1) {
		run = strings.TrimFunc(run, func(r rune) bool { return unicode.IsSpace(r) || r == '"' })
		markers, words := englishMarkerCount(run)
		if words >= 5 && markers >= 2 && !copiedFromSource(run, sourceWords) {
			leaks = append(leaks, run)
		}
	}
	return leaks
}

// HasEnglishLeak は、訳に英語の文が残っているかどうか。残っている訳は保存しない。
func HasEnglishLeak(source, translated, targetLang string) bool {
	return len(englishLeaks(source, translated, targetLang)) > 0
}

type freshTranslationKey struct{}

// WithFreshTranslation は、保存してある訳を使わずに訳し直すよう、翻訳に伝える（「翻訳し直す」ボタン）。
func WithFreshTranslation(ctx context.Context) context.Context {
	return context.WithValue(ctx, freshTranslationKey{}, true)
}

func freshTranslationRequested(ctx context.Context) bool {
	fresh, _ := ctx.Value(freshTranslationKey{}).(bool)
	return fresh
}

// copiedFromSource は、その英語が元の文章にもともと書いてあったもの（YouTubeの説明文の
// 英語の決まり文句など）かどうか。語の多くが元の文章にあれば、訳し漏れではない。
func copiedFromSource(run string, sourceWords map[string]bool) bool {
	total, found := 0, 0
	for _, w := range latinWord.FindAllString(run, -1) {
		if len(w) < 3 {
			continue
		}
		total++
		if sourceWords[strings.ToLower(w)] {
			found++
		}
	}
	return total > 0 && found*100 >= total*60
}
