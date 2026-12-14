package translation

import (
	"strings"
)

// todoku: AI翻訳が「失敗した」とみなす条件。エラー（上限の429・通信の失敗など）か、
// 元の文があるのに訳が空のとき。どちらもGoogle翻訳に切り替える。
func aiTranslationFailed(err error, source, translated string) bool {
	if err != nil {
		return true
	}
	return strings.TrimSpace(source) != "" && strings.TrimSpace(translated) == ""
}
