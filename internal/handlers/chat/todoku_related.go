package chat

// todoku v0.3.1：AIチャットで、todokuに届いている最近の関連記事を探して渡す。
// ネットは見に行かない。使うのは、RSSで届いた見出しと短い説明だけ（会員限定の本文は使わない）。

import (
	"context"
	"fmt"
	"html"
	"regexp"
	"sort"
	"strings"
	"time"
	"unicode/utf8"

	"MrRSS/internal/database"
)

const (
	recentReportDays     = 14
	recentReportMax      = 6
	recentReportSummary  = 280 // 1件の説明の上限（文字）
	recentReportTermsMax = 10
	recentReportScanMax  = 400
)

type recentReport struct {
	ID          int64
	Feed        string
	Title       string
	Translated  string
	Summary     string
	PublishedAt time.Time
	score       int
	matched     int
}

var (
	tagPattern      = regexp.MustCompile(`<[^>]*>`)
	spacePattern    = regexp.MustCompile(`\s+`)
	latinWord       = regexp.MustCompile(`[\p{Lu}][\p{L}'’\-]+(?: [\p{Lu}][\p{L}'’\-]+)*`)
	katakanaWord    = regexp.MustCompile(`[\p{Katakana}ー・]{3,}`)
	commonWords     = map[string]bool{}
	commonWordsList = "Dopo Della Delle Degli Nella Nelle Negli Alla Alle Agli Dalla Dalle Questo Questa Quello Quella Anche Ecco Come Perché Ieri Oggi Domani Serie Calcio Squadra Partita Campionato Mercato Gazzetta Corriere Sport Notizie Video Foto Live Ufficiale Ufficiali Allenatore Presidente Tifosi Stagione Gennaio Febbraio Marzo Aprile Maggio Giugno Luglio Agosto Settembre Ottobre Novembre Dicembre Lunedì Martedì Mercoledì Giovedì Venerdì Sabato Domenica Champions League Coppa Italia Europa Conference Mondiale Nazionale Juventus Inter Milan Napoli Roma"
)

func init() {
	for _, w := range strings.Fields(commonWordsList) {
		commonWords[strings.ToLower(w)] = true
	}
}

// クラブ名は大事な手がかりなので、ありふれた語の一覧からは外して数える
var clubWords = map[string]bool{"juventus": true, "inter": true, "milan": true, "napoli": true, "roma": true}

func plainText(s string) string {
	s = html.UnescapeString(tagPattern.ReplaceAllString(s, " "))
	return strings.TrimSpace(spacePattern.ReplaceAllString(s, " "))
}

func clipRunes(s string, n int) string {
	if utf8.RuneCountInString(s) <= n {
		return s
	}
	r := []rune(s)
	return strings.TrimSpace(string(r[:n])) + "…"
}

// relatedTerms は、人名・クラブ名などの手がかりを拾う（大文字で始まる語。「Real Madrid」のように続く語は1つにまとめる）。
// 見出しと質問の語は重く、本文は出てくる回数ぶん足す。質問のカタカナ（「エンドリック」など）は、日本語の見出しと照らす。
// 日本語の見出し（機械翻訳）のカタカナは、同じ名前を二重に数えてしまうので使わない。
func relatedTerms(title, content, question string) map[string]int {
	weights := map[string]int{}
	addLatin := func(text string, weight, capEach int) {
		count := map[string]int{}
		for _, phrase := range latinWord.FindAllString(text, -1) {
			words := strings.Fields(phrase)
			for len(words) > 0 && commonWords[strings.ToLower(strings.Trim(words[0], "'’-"))] && !clubWords[strings.ToLower(words[0])] {
				words = words[1:]
			}
			for len(words) > 0 && commonWords[strings.ToLower(strings.Trim(words[len(words)-1], "'’-"))] && !clubWords[strings.ToLower(words[len(words)-1])] {
				words = words[:len(words)-1]
			}
			if len(words) == 0 {
				continue
			}
			w := strings.Trim(strings.Join(words, " "), "'’-")
			if utf8.RuneCountInString(w) < 4 && !clubWords[strings.ToLower(w)] {
				continue
			}
			if count[w] < capEach {
				count[w]++
				weights[w] += weight
			}
		}
	}
	addLatin(title, 3, 1)
	addLatin(question, 3, 1)
	addLatin(clipRunes(plainText(content), 4000), 1, 5)
	for _, w := range katakanaWord.FindAllString(question, -1) {
		w = strings.Trim(w, "・ー")
		if utf8.RuneCountInString(w) >= 3 {
			weights[w] += 3
		}
	}
	// 本文に1回だけ出てくる語は、手がかりとして弱いので外す
	for k, v := range weights {
		if v < 2 {
			delete(weights, k)
		}
	}
	type kv struct {
		k string
		v int
	}
	list := make([]kv, 0, len(weights))
	for k, v := range weights {
		list = append(list, kv{k, v})
	}
	sort.Slice(list, func(i, j int) bool {
		if list[i].v != list[j].v {
			return list[i].v > list[j].v
		}
		return list[i].k < list[j].k
	})
	out := map[string]int{}
	for i, e := range list {
		if i >= recentReportTermsMax {
			break
		}
		out[e.k] = e.v
	}
	return out
}

// headlineHas は、見出しにその語があるか。ラテン文字は大文字・小文字も合わせる（文頭の「Rischio」が「a rischio」に当たらないように）。
// カタカナは日本語の見出しと照らす。
func headlineHas(r recentReport, term string) bool {
	return strings.Contains(r.Title, term) || strings.Contains(r.Translated, term)
}

// findRecentReports は、todokuに届いている最近の記事から、関係の深いものを探す。
func findRecentReports(ctx context.Context, db *database.DB, req ChatRequest, now time.Time) []recentReport {
	if db == nil {
		return nil
	}
	title := req.ArticleTitle
	question := ""
	for i := len(req.Messages) - 1; i >= 0; i-- {
		if req.Messages[i].Role == "user" {
			question = req.Messages[i].Content
			break
		}
	}
	var currentURL string
	if req.ArticleID > 0 {
		if a, err := db.GetArticleByIDContext(ctx, req.ArticleID); err == nil && a != nil {
			title = a.Title + " " + a.TranslatedTitle
			currentURL = a.URL
		}
	}
	terms := relatedTerms(title, req.ArticleContent, question)
	if len(terms) == 0 {
		return nil
	}
	var where []string
	var args []any
	for term := range terms {
		where = append(where, "a.title LIKE ? OR a.translated_title LIKE ?")
		args = append(args, "%"+term+"%", "%"+term+"%")
	}
	query := `SELECT a.id, COALESCE(f.title,''), COALESCE(a.title,''), COALESCE(a.translated_title,''), COALESCE(a.original_summary,''), a.published_at, COALESCE(a.url,'')
		FROM articles a LEFT JOIN feeds f ON f.id = a.feed_id
		WHERE a.is_hidden = 0 AND a.id != ? AND (` + strings.Join(where, " OR ") + `)
		ORDER BY a.published_at DESC LIMIT ?`
	args = append([]any{req.ArticleID}, args...)
	args = append(args, recentReportScanMax)
	rows, err := db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil
	}
	defer rows.Close()
	cutoff := now.AddDate(0, 0, -recentReportDays)
	seen := map[string]bool{}
	var candidates []recentReport
	for rows.Next() {
		var r recentReport
		var url string
		var published any
		if rows.Scan(&r.ID, &r.Feed, &r.Title, &r.Translated, &r.Summary, &published, &url) != nil {
			continue
		}
		r.PublishedAt = parseDBTime(published)
		if r.PublishedAt.IsZero() || r.PublishedAt.Before(cutoff) || r.PublishedAt.After(now.Add(24*time.Hour)) {
			continue
		}
		if url != "" && url == currentURL {
			continue
		}
		r.Title = plainText(r.Title)
		r.Translated = plainText(r.Translated)
		key := strings.ToLower(r.Title)
		if seen[key] {
			continue
		}
		seen[key] = true
		r.Summary = plainText(r.Summary)
		candidates = append(candidates, r)
	}
	// 見出しに当たった手がかりの数が多い記事ほど関係が深い。同じなら手がかりの重さ、新しさの順
	var found []recentReport
	for _, r := range candidates {
		for term, w := range terms {
			if headlineHas(r, term) {
				r.matched++
				r.score += w
			}
		}
		if r.matched == 0 {
			continue
		}
		r.Summary = clipRunes(r.Summary, recentReportSummary)
		found = append(found, r)
	}
	sort.SliceStable(found, func(i, j int) bool {
		if found[i].matched != found[j].matched {
			return found[i].matched > found[j].matched
		}
		if found[i].score != found[j].score {
			return found[i].score > found[j].score
		}
		return found[i].PublishedAt.After(found[j].PublishedAt)
	})
	// 手がかりが2つ以上当たる記事が3件以上あれば、1つしか当たらない記事（「Milan」だけ、など）は入れない
	strong := 0
	for _, r := range found {
		if r.matched >= 2 {
			strong++
		}
	}
	if strong >= 3 {
		found = found[:strong]
	}
	if len(found) > recentReportMax {
		found = found[:recentReportMax]
	}
	sort.SliceStable(found, func(i, j int) bool { return found[i].PublishedAt.After(found[j].PublishedAt) })
	return found
}

func parseDBTime(v any) time.Time {
	switch t := v.(type) {
	case time.Time:
		return t
	case string:
		for _, layout := range []string{time.RFC3339Nano, "2006-01-02 15:04:05.999999999-07:00", "2006-01-02 15:04:05.999999999", "2006-01-02 15:04:05", "2006-01-02T15:04:05"} {
			if parsed, err := time.Parse(layout, t); err == nil {
				return parsed
			}
		}
	case []byte:
		return parseDBTime(string(t))
	}
	return time.Time{}
}

func daysAgo(t, now time.Time) string {
	d := int(now.Sub(t).Hours() / 24)
	if d <= 0 {
		return "今日"
	}
	return fmt.Sprintf("%d日前", d)
}

// formatRecentReports は、AIに渡す「最近の報道」の一覧を作る。
func formatRecentReports(reports []recentReport, now time.Time) string {
	var b strings.Builder
	b.WriteString(recentReportsHeader)
	for i, r := range reports {
		r.PublishedAt = r.PublishedAt.In(now.Location())
		fmt.Fprintf(&b, "\n[R%d] %d月%d日（%s）・%s：%s", i+1, int(r.PublishedAt.Month()), r.PublishedAt.Day(), daysAgo(r.PublishedAt, now), clipRunes(r.Feed, 60), clipRunes(r.Title, 200))
		if r.Translated != "" && r.Translated != r.Title {
			fmt.Fprintf(&b, "（日本語の見出し：%s）", clipRunes(r.Translated, 120))
		}
		if r.Summary != "" && !strings.EqualFold(r.Summary, r.Title) {
			b.WriteString(" — " + r.Summary)
		}
	}
	return b.String()
}
