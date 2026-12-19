package paywall

// todoku v0.2.5：会員限定（サブスク）の記事を見分ける（伊藤さん 2026-12-19）。
//
// 途中から会員向けになる記事を、そのまま訳すと読者が混乱するため、
//   - 一覧と記事の画面に「会員限定」と小さく出し、
//   - 記事の画面では、本文の代わりに媒体が無料で出している冒頭（説明文）だけを出し、
//     最後に「ここから先は会員限定です。続きは元の記事で（有料）」と案内する。
//   - 設定「会員限定の記事を一覧から外す」がオンなら、一覧から外す（初期値はオン＝外す。伊藤さん 2026-12-20。
//     オフにした人には「会員限定」の印だけを付ける）。
//
// 有料の壁を越えて本文を取る仕組みは作らない。会員限定と分かった記事では、
// ページの中に本文が入っていても（画面側で壁をかぶせる媒体がある）、その本文は使わない。
//
// 見分け方（2026-12-19 に各媒体のページで確かめた）：
//   - 共通：ページの構造化データ（JSON-LD）の "isAccessibleForFree": false。
//     Googleが有料記事の印として決めている書き方で、媒体が自分で付けている。
//     Gazzetta（G+）・Corriere dello Sport（Plus）で、会員限定の記事に付いていることを確かめた。
//   - Marca：ページの be_content_premium = "1"（無料の記事は "0"。会員限定の記事の実物はまだ確かめていない）
//   - Mundo Deportivo：ページの accessType が "abierto-…"（無料）以外
//     （無料の記事は "abierto-libre"。会員限定の記事の実物はまだ確かめていない）
//   - AS：会員限定の仕組みが見当たらない（調べた24本はすべて無料。印も無し）

import (
	"context"
	"database/sql"
	"html"
	"io"
	"log"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"sync"
	"time"

	"MrRSS/internal/database"
	"MrRSS/internal/utils/httputil"
)

var (
	reNotFreeJSONLD   = regexp.MustCompile(`"isAccessibleForFree"\s*:\s*(?:false|"(?i:false)")`)
	reMarcaPremium    = regexp.MustCompile(`be_content_premium\s*=\s*"1"`)
	reGodoAccessType  = regexp.MustCompile(`"accessType"\s*:\s*"([^"]*)"`)
	reMetaDescription = regexp.MustCompile(`(?is)<meta\s+[^>]*(?:property|name)\s*=\s*"(?:og:description|description)"[^>]*>`)
	reMetaContent     = regexp.MustCompile(`(?is)content\s*=\s*"([^"]*)"`)
)

// Detect は、記事のページ（HTML）が会員限定かどうかを見分ける。how は見分けた方法（記録用）。
func Detect(page, pageURL string) (paid bool, how string) {
	if reNotFreeJSONLD.MatchString(page) {
		return true, "jsonld"
	}
	host := hostOf(pageURL)
	switch {
	case hostIs(host, "marca.com"):
		if reMarcaPremium.MatchString(page) {
			return true, "marca"
		}
	case hostIs(host, "mundodeportivo.com"):
		if m := reGodoAccessType.FindStringSubmatch(page); m != nil {
			v := strings.ToLower(m[1])
			if v != "" && !strings.HasPrefix(v, "abierto") {
				return true, "mundodeportivo"
			}
		}
	}
	return false, ""
}

// Lead は、会員限定の記事で出してよい冒頭（媒体が検索や共有のために無料で出している説明文）。
func Lead(page string) string {
	for _, tag := range reMetaDescription.FindAllString(page, -1) {
		if m := reMetaContent.FindStringSubmatch(tag); m != nil {
			// 属性の中は文字参照（&#039; など）のままなので戻す。画面に出すときにもう一度だけ変換する
			if text := strings.TrimSpace(html.UnescapeString(m[1])); text != "" {
				return text
			}
		}
	}
	return ""
}

func hostOf(raw string) string {
	u, err := url.Parse(raw)
	if err != nil {
		return ""
	}
	return strings.ToLower(u.Hostname())
}

func hostIs(host, domain string) bool {
	return host == domain || strings.HasSuffix(host, "."+domain)
}

// 一覧に出る前に、ページを読んで確かめに行く媒体（会員限定の仕組みがあると分かっている媒体だけ）。
// ほかの媒体は、記事を開いて全文を取ったときに見分ける（印は、そのあと一覧にも出る）。
var paywallCheckDomains = []string{
	"gazzetta.it",
	"corrieredellosport.it",
	"tuttosport.com",
	"mundodeportivo.com",
	"marca.com",
	"as.com",
}

func shouldCheckBeforeOpening(articleURL string) bool {
	host := hostOf(articleURL)
	for _, d := range paywallCheckDomains {
		if hostIs(host, d) {
			return true
		}
	}
	return false
}

// ---- 記録 ----

var paywallTableOnce sync.Once

// EnsureTable は、見分けた結果を置く表を用意する（本家の表には手を入れない）。
func EnsureTable(db *database.DB) {
	paywallTableOnce.Do(func() {
		db.WaitForReady()
		_, err := db.Exec(`CREATE TABLE IF NOT EXISTS todoku_paywall (
			article_id INTEGER PRIMARY KEY,
			paid INTEGER NOT NULL,
			how TEXT NOT NULL DEFAULT '',
			hidden_by_todoku INTEGER NOT NULL DEFAULT 0,
			checked_at TEXT NOT NULL
		)`)
		if err != nil {
			log.Printf("todoku: could not create paywall table: %v", err)
		}
	})
}

// Record は、記事が会員限定かどうかを記録する。会員限定で「一覧から外す」設定なら、すぐ外す。
func Record(db *database.DB, articleID int64, paid bool, how string) {
	if articleID <= 0 {
		return
	}
	EnsureTable(db)
	_, err := db.Exec(`INSERT INTO todoku_paywall (article_id, paid, how, checked_at) VALUES (?, ?, ?, ?)
		ON CONFLICT(article_id) DO UPDATE SET paid = excluded.paid, how = excluded.how, checked_at = excluded.checked_at`,
		articleID, paid, how, time.Now().UTC().Format(time.RFC3339))
	if err != nil {
		log.Printf("todoku: could not record paywall: %v", err)
		return
	}
	SyncPaidHidden(db)
}

// PaidArticles は、渡した記事のうち会員限定と分かっているものを返す。
func PaidArticles(db *database.DB, ids []int64) map[int64]bool {
	result := map[int64]bool{}
	if len(ids) == 0 {
		return result
	}
	EnsureTable(db)
	for start := 0; start < len(ids); start += 500 {
		end := min(start+500, len(ids))
		args := make([]any, 0, end-start)
		marks := make([]string, 0, end-start)
		for _, id := range ids[start:end] {
			args = append(args, id)
			marks = append(marks, "?")
		}
		rows, err := db.Query(`SELECT article_id FROM todoku_paywall WHERE paid = 1 AND article_id IN (`+strings.Join(marks, ",")+`)`, args...)
		if err != nil {
			log.Printf("todoku: could not read paywall: %v", err)
			return result
		}
		for rows.Next() {
			var id int64
			if rows.Scan(&id) == nil {
				result[id] = true
			}
		}
		rows.Close()
	}
	return result
}

// SyncPaidHidden は、「会員限定の記事を一覧から外す」の設定に合わせて、記事を外す・戻す。
// 外すときは本家の「非表示」を使う（未読の数も合う）。todokuが外したものだけを覚えておき、
// 設定をオフにしたら、それだけを戻す（利用者が自分で非表示にした記事は戻さない）。
func SyncPaidHidden(db *database.DB) {
	EnsureTable(db)
	hide, _ := db.GetSetting("todoku_hide_paid_articles")
	tx, err := db.Begin()
	if err != nil {
		return
	}
	defer func() { _ = tx.Rollback() }()
	if hide == "true" {
		if _, err := tx.Exec(`UPDATE todoku_paywall SET hidden_by_todoku = 1
			WHERE paid = 1 AND hidden_by_todoku = 0
			AND article_id IN (SELECT id FROM articles WHERE is_hidden = 0)`); err != nil {
			return
		}
		if _, err := tx.Exec(`UPDATE articles SET is_hidden = 1
			WHERE is_hidden = 0 AND id IN (SELECT article_id FROM todoku_paywall WHERE hidden_by_todoku = 1)`); err != nil {
			return
		}
	} else {
		if _, err := tx.Exec(`UPDATE articles SET is_hidden = 0
			WHERE id IN (SELECT article_id FROM todoku_paywall WHERE hidden_by_todoku = 1)`); err != nil {
			return
		}
		if _, err := tx.Exec(`UPDATE todoku_paywall SET hidden_by_todoku = 0 WHERE hidden_by_todoku = 1`); err != nil {
			return
		}
	}
	_ = tx.Commit()
}

// ---- 一覧に出る前の確かめ ----

const (
	paywallCheckEvery   = 3 * time.Minute
	paywallCheckPerTurn = 30
	paywallMaxPageBytes = 2 << 20
)

// StartChecker は、会員限定の仕組みがある媒体の新しい記事を、少しずつ確かめる。
// 1回に30本まで、同時に2本まで。ページは2MBまでしか読まない。
func StartChecker(ctx context.Context, db *database.DB) {
	EnsureTable(db)
	client, err := httputil.CreateHTTPClientWithUserAgent("", 20*time.Second, httputil.BrowserUserAgent)
	if err != nil {
		client = &http.Client{Timeout: 20 * time.Second}
	}
	go func() {
		// 起動の直後は、媒体の更新を先に済ませる
		select {
		case <-ctx.Done():
			return
		case <-time.After(45 * time.Second):
		}
		ticker := time.NewTicker(paywallCheckEvery)
		defer ticker.Stop()
		for {
			checkPaywallTurn(ctx, db, client)
			SyncPaidHidden(db)
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
			}
		}
	}()
	// 設定（一覧から外す）を切り替えたら、すぐ一覧に反映する
	go func() {
		last, _ := db.GetSetting("todoku_hide_paid_articles")
		t := time.NewTicker(5 * time.Second)
		defer t.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-t.C:
			}
			if now, _ := db.GetSetting("todoku_hide_paid_articles"); now != last {
				last = now
				SyncPaidHidden(db)
			}
		}
	}()
}

type uncheckedArticle struct {
	id  int64
	url string
}

func checkPaywallTurn(ctx context.Context, db *database.DB, client *http.Client) {
	since := time.Now().Add(-72 * time.Hour)
	rows, err := db.QueryContext(ctx, `SELECT a.id, a.url FROM articles a
		LEFT JOIN todoku_paywall p ON p.article_id = a.id
		WHERE p.article_id IS NULL AND a.url != '' AND a.published_at >= ?
		ORDER BY a.published_at DESC LIMIT 400`, since)
	if err != nil {
		return
	}
	var todo []uncheckedArticle
	for rows.Next() {
		var a uncheckedArticle
		if rows.Scan(&a.id, &a.url) == nil && shouldCheckBeforeOpening(a.url) {
			todo = append(todo, a)
			if len(todo) >= paywallCheckPerTurn {
				break
			}
		}
	}
	rows.Close()
	if len(todo) == 0 {
		return
	}
	sem := make(chan struct{}, 2)
	var wg sync.WaitGroup
	for _, a := range todo {
		if ctx.Err() != nil {
			break
		}
		wg.Add(1)
		sem <- struct{}{}
		go func(a uncheckedArticle) {
			defer wg.Done()
			defer func() { <-sem }()
			page, err := fetchPage(ctx, client, a.url)
			if err != nil {
				return // 次の回にもう一度
			}
			paid, how := Detect(page, a.url)
			recordPaywallRow(db, a.id, paid, how)
		}(a)
	}
	wg.Wait()
}

func recordPaywallRow(db *database.DB, articleID int64, paid bool, how string) {
	_, err := db.Exec(`INSERT INTO todoku_paywall (article_id, paid, how, checked_at) VALUES (?, ?, ?, ?)
		ON CONFLICT(article_id) DO UPDATE SET paid = excluded.paid, how = excluded.how, checked_at = excluded.checked_at`,
		articleID, paid, how, time.Now().UTC().Format(time.RFC3339))
	if err != nil && err != sql.ErrNoRows {
		log.Printf("todoku: could not record paywall: %v", err)
	}
}

func fetchPage(ctx context.Context, client *http.Client, pageURL string) (string, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, pageURL, nil)
	if err != nil {
		return "", err
	}
	req.Header.Set("Accept", "text/html,application/xhtml+xml;q=0.9,*/*;q=0.8")
	resp, err := client.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return "", io.ErrUnexpectedEOF
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, paywallMaxPageBytes))
	if err != nil {
		return "", err
	}
	return string(body), nil
}
