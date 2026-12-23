package translation

import (
	"context"
	"database/sql"
	"log"
	"strconv"
	"strings"
	"time"

	"MrRSS/internal/handlers/core"
	"MrRSS/internal/translation"
)

// todoku v0.3.7：新しく登録した媒体の見出しを、先に日本語にしておく（伊藤さん 2026-12-24）。
//
// もとの MrRSS は、一覧に表示された見出しだけを訳す（費用と回数の節約）。そのため登録した直後は
// 外国語の見出しが並ぶ。新しい媒体だけ、新しい順に10本を先にまとめて訳す。
//   - 訳し方は表示のときと同じ順番（AIの順→Google翻訳）。AIはまとめて1回で頼むので、
//     媒体1つにつき呼び出しはおおむね1回（Gemini の無料枠の回数にも収まる）
//   - 古い記事は、これまでどおり表示されたときに訳す
//   - 翻訳がオフの人には何もしない
//   - 済んだ媒体は設定（todoku_pretranslated_feeds）に覚えておき、二度とやらない
const (
	pretranslatedKey     = "todoku_pretranslated_feeds"
	pretranslatePerFeed  = 10
	pretranslateInterval = time.Minute
	pretranslateGap      = 5 * time.Second // AIを続けて呼ぶときの間（無料枠の1分あたりの回数に配慮）
)

// InitTodokuPretranslate は、起動してすぐ（記事を取りに行く前に）一度だけ呼ぶ。
// 初めてのとき、すでに訳した見出しがある媒体は、もう読んでいる媒体なので済みにする
// （アップデートしたときに、今ある媒体を全部訳し直さないため）。新しく入れた人は記事がまだ無いので、全部が対象。
// 取り込みのあとだと、表示で1本訳されただけの新しい媒体まで済みになってしまうので、ここで決める。
func InitTodokuPretranslate(db pretranslateDB) error {
	if raw, _ := db.GetSetting(pretranslatedKey); raw != "" {
		return nil
	}
	done := map[int64]bool{0: true} // 0 は「初めて」が済んだ印（feed_id 0 は無い）
	rows, err := db.Query(`SELECT DISTINCT feed_id FROM articles WHERE COALESCE(translated_title,'') <> ''`)
	if err != nil {
		return err
	}
	for rows.Next() {
		var id int64
		if rows.Scan(&id) == nil {
			done[id] = true
		}
	}
	rows.Close()
	return db.SetSetting(pretranslatedKey, formatIDSet(done))
}

type pretranslateDB interface {
	GetSetting(key string) (string, error)
	SetSetting(key, value string) error
	Query(query string, args ...any) (*sql.Rows, error)
}

// RunTodokuPretranslate は、アプリが動いているあいだ、1分ごとに新しい媒体を見る。
func RunTodokuPretranslate(ctx context.Context, h *core.Handler) {
	select {
	case <-ctx.Done():
		return
	case <-time.After(20 * time.Second): // 起動直後の取得を待つ
	}
	ticker := time.NewTicker(pretranslateInterval)
	defer ticker.Stop()
	for {
		if n, err := PretranslateNewFeeds(ctx, h); err != nil {
			log.Printf("todoku: pretranslate: %v", err)
		} else if n > 0 {
			log.Printf("todoku: pretranslated %d headlines of new feeds", n)
		}
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}

func parseIDSet(raw string) map[int64]bool {
	set := map[int64]bool{}
	for _, part := range strings.Split(raw, ",") {
		if id, err := strconv.ParseInt(strings.TrimSpace(part), 10, 64); err == nil {
			set[id] = true
		}
	}
	return set
}

func formatIDSet(set map[int64]bool) string {
	ids := make([]string, 0, len(set))
	for id := range set {
		ids = append(ids, strconv.FormatInt(id, 10))
	}
	return strings.Join(ids, ",")
}

type pendingTitle struct {
	id    int64
	title string
}

// PretranslateNewFeeds は、まだ済んでいない媒体の、新しい見出し10本を訳す。訳した本数を返す。
func PretranslateNewFeeds(ctx context.Context, h *core.Handler) (int, error) {
	if h == nil || h.DB == nil || h.Translator == nil {
		return 0, nil
	}
	if enabled, _ := h.DB.GetSetting("translation_enabled"); enabled != "true" {
		return 0, nil
	}
	target, _ := h.DB.GetSetting("target_language")
	if target == "" {
		return 0, nil
	}

	raw, _ := h.DB.GetSetting(pretranslatedKey)
	if raw == "" {
		// InitTodokuPretranslate がまだ（テストなど）
		if err := InitTodokuPretranslate(h.DB); err != nil {
			return 0, err
		}
		raw, _ = h.DB.GetSetting(pretranslatedKey)
	}
	done := parseIDSet(raw)

	feeds, err := h.DB.Query(`SELECT id, title FROM feeds WHERE id IN (SELECT DISTINCT feed_id FROM articles) ORDER BY id`)
	if err != nil {
		return 0, err
	}
	type feedRow struct {
		id    int64
		title string
	}
	var todo []feedRow
	for feeds.Next() {
		var f feedRow
		if feeds.Scan(&f.id, &f.title) == nil && !done[f.id] {
			todo = append(todo, f)
		}
	}
	feeds.Close()

	total := 0
	for i, f := range todo {
		if ctx.Err() != nil {
			return total, ctx.Err()
		}
		if i > 0 {
			select {
			case <-ctx.Done():
				return total, ctx.Err()
			case <-time.After(pretranslateGap):
			}
		}
		n, err := pretranslateFeed(ctx, h, f.id, f.title, target)
		total += n
		if err != nil {
			// 上限などで止まったときは、済みにせず、次の回にやり直す
			return total, err
		}
		done[f.id] = true
		if err := h.DB.SetSetting(pretranslatedKey, formatIDSet(done)); err != nil {
			return total, err
		}
	}
	return total, nil
}

func pretranslateFeed(ctx context.Context, h *core.Handler, feedID int64, feedTitle, target string) (int, error) {
	// 新しい順の10本のうち、まだ訳していないもの
	rows, err := h.DB.Query(`SELECT id, title FROM (
		SELECT id, title, translated_title FROM articles
		WHERE feed_id = ? AND COALESCE(is_hidden,0) = 0 AND TRIM(COALESCE(title,'')) <> ''
		ORDER BY published_at DESC LIMIT ?)
		WHERE COALESCE(translated_title,'') = ''`, feedID, pretranslatePerFeed)
	if err != nil {
		return 0, err
	}
	var pending []pendingTitle
	for rows.Next() {
		var p pendingTitle
		if rows.Scan(&p.id, &p.title) == nil {
			pending = append(pending, p)
		}
	}
	rows.Close()

	detector := translation.GetLanguageDetector()
	var texts []string
	var targets []pendingTitle
	for _, p := range pending {
		if !detector.ShouldTranslate(p.title, target) {
			_ = h.DB.UpdateArticleTranslation(p.id, p.title) // もう日本語
			continue
		}
		texts = append(texts, p.title)
		targets = append(targets, p)
	}
	if len(texts) == 0 {
		return 0, nil
	}

	results := make([]string, len(texts))
	// AIなら、まとめて1回で頼む（順番どおりにAIを回し、だめなら下で1本ずつ）
	if dyn, ok := h.Translator.(*translation.DynamicTranslator); ok && (h.AITracker == nil || !h.AITracker.IsLimitReached()) {
		batchCtx := translation.BatchContext{
			Title:   feedTitle,
			Heading: "Separate news headlines from this source. Translate each headline on its own as a headline.",
		}
		res, _, err := dyn.TranslateArticleBatch(ctx, batchCtx, texts, target, false, false, h.AITracker)
		if ctx.Err() != nil {
			return 0, ctx.Err()
		}
		if err != nil {
			log.Printf("todoku: pretranslate batch for feed %d fell back: %v", feedID, err)
		}
		for i := range res {
			if i < len(results) && !res[i].Failed && res[i].Text != "" {
				results[i] = res[i].Text
			}
		}
	}
	// 残りは1本ずつ。AIを使う設定なら、AIの上限や失敗のあとなので Google翻訳（表示のときと同じ）。
	// AIを使わない設定なら、選んである翻訳で
	var single translation.Translator = h.Translator
	if provider, _ := h.DB.GetSetting("translation_provider"); provider == "ai" {
		single = translation.NewGoogleFreeTranslatorWithDB(h.DB)
	}
	for i, text := range texts {
		if results[i] != "" {
			continue
		}
		value, err := translation.TranslateMarkdownPreservingStructureContext(ctx, text, single, target)
		if ctx.Err() != nil {
			return 0, ctx.Err()
		}
		if err != nil {
			if translation.IsRateLimited(err) {
				break
			}
			continue
		}
		results[i] = value
	}

	n := 0
	for i, p := range targets {
		value := strings.TrimSpace(results[i])
		if value == "" || translation.LooksLikeAICommentary(p.title, value) {
			continue
		}
		// 表示のときに訳した分と重ならないよう、まだ空のときだけ入れる
		res, err := h.DB.Exec(`UPDATE articles SET translated_title = ? WHERE id = ? AND COALESCE(translated_title,'') = ''`, value, p.id)
		if err != nil {
			return n, err
		}
		if c, _ := res.RowsAffected(); c > 0 {
			n++
		}
	}
	return n, nil
}
