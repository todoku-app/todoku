package todoku

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"

	"MrRSS/internal/database"
	"MrRSS/internal/handlers/core"
)

func clubServer(t *testing.T) (*httptest.Server, *database.DB) {
	t.Helper()
	db, err := database.NewDB(filepath.Join(t.TempDir(), "rss.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	if err := db.Init(); err != nil {
		t.Fatal(err)
	}
	mux := http.NewServeMux()
	RegisterClubRoutes(mux, &core.Handler{DB: db})
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	return srv, db
}

type clubsResp struct {
	Picked bool `json:"picked"`
	Clubs  []struct {
		ID    string `json:"id"`
		Count int    `json:"count"`
		Name  string `json:"name"`
		Feeds []struct {
			Title, URL, Category string
		} `json:"feeds"`
	} `json:"clubs"`
}

func getClubs(t *testing.T, url string) clubsResp {
	t.Helper()
	res, err := http.Get(url)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	var out clubsResp
	if err := json.NewDecoder(res.Body).Decode(&out); err != nil {
		t.Fatal(err)
	}
	return out
}

// v0.3.4：AIが見落とし防止の候補として、各クラブのセットの媒体（名前・RSS・カテゴリ）を読める
func TestClubsListsFeedsForAI(t *testing.T) {
	srv, _ := clubServer(t)
	got := getClubs(t, srv.URL+"/api/todoku/clubs")
	if len(got.Clubs) != 5 || got.Picked {
		t.Fatalf("list: %+v", got)
	}
	for _, c := range got.Clubs {
		if c.Count == 0 || len(c.Feeds) != c.Count {
			t.Fatalf("club %s: count %d feeds %d", c.ID, c.Count, len(c.Feeds))
		}
		for _, f := range c.Feeds {
			if f.Title == "" || f.URL == "" || f.Category != c.Name {
				t.Fatalf("club %s feed: %+v", c.ID, f)
			}
		}
	}
}

// 設定の「クラブのおすすめセットを追加」を2回押しても、同じ媒体は重ねて登録しない
func TestClubSetsAreNotAddedTwice(t *testing.T) {
	srv, db := clubServer(t)
	post := func() {
		res, err := http.Post(srv.URL+"/api/todoku/clubs", "application/json", bytes.NewBufferString(`{"ids":["inter"]}`))
		if err != nil {
			t.Fatal(err)
		}
		res.Body.Close()
	}
	post()
	first, _ := db.GetFeeds()
	post()
	second, _ := db.GetFeeds()
	if len(first) == 0 || len(first) != len(second) {
		t.Fatalf("feeds %d then %d", len(first), len(second))
	}
}

// v0.3.4：保存済みの見出しの「&egrave;」「<p>」を一度だけ文字に戻す。ふつうの見出しは触らない
func TestRepairData034(t *testing.T) {
	_, db := clubServer(t)
	res, err := db.Exec(`INSERT INTO feeds (title, url) VALUES ('CdS', 'https://example.com/rss')`)
	if err != nil {
		t.Fatal(err)
	}
	fid, _ := res.LastInsertId()
	ins := func(uid, title, tr string) {
		if _, err := db.Exec(`INSERT INTO articles (feed_id, title, url, unique_id, translated_title) VALUES (?, ?, ?, ?, ?)`, fid, title, "https://example.com/"+uid, uid, tr); err != nil {
			t.Fatal(err)
		}
	}
	ins("a", "Gittens alla Roma? La chiave &egrave; Kon&eacute;", "ギッテンス")
	ins("b", "<p>Licina, il progetto &egrave; chiaro &ldquo;Juve&rdquo;&hellip;</p><br/><strong>x</strong>", "<p>リチーナ</p>")
	ins("c", "Barça ¿Qué pasó? AT&T", "バルサ")
	n, err := repairData034(db)
	if err != nil || n != 2 {
		t.Fatalf("fixed %d, err %v", n, err)
	}
	got := map[string][2]string{}
	q, _ := db.Query(`SELECT unique_id, title, translated_title FROM articles`)
	for q.Next() {
		var u, ti, tr string
		_ = q.Scan(&u, &ti, &tr)
		got[u] = [2]string{ti, tr}
	}
	q.Close()
	if got["a"][0] != "Gittens alla Roma? La chiave è Koné" || got["b"] != [2]string{"Licina, il progetto è chiaro “Juve”… x", ""} || got["c"][0] != "Barça ¿Qué pasó? AT&T" {
		t.Fatalf("got %+v", got)
	}
}

// v0.3.6：保存済みの見出しの訳から「**…**」を一度だけ取る。元の見出しにあるものは残す
func TestRepairData036(t *testing.T) {
	_, db := clubServer(t)
	res, _ := db.Exec(`INSERT INTO feeds (title, url) VALUES ('X', 'https://example.com/rss')`)
	fid, _ := res.LastInsertId()
	ins := func(uid, title, tr string) {
		if _, err := db.Exec(`INSERT INTO articles (feed_id, title, url, unique_id, translated_title) VALUES (?, ?, ?, ?, ?)`, fid, title, "https://example.com/"+uid, uid, tr); err != nil {
			t.Fatal(err)
		}
	}
	ins("a", "Chivu: nessuna scusa", "**キヴ監督「言い訳はしない」**")
	ins("b", "Lautaro **gol**", "ラウタロ **ゴール**")
	ins("c", "Juve 3-0", "ユーヴェ 3-0")
	if n, err := repairData036(db); err != nil || n != 1 {
		t.Fatalf("fixed %d, err %v", n, err)
	}
	var a, b string
	_ = db.QueryRow(`SELECT translated_title FROM articles WHERE unique_id='a'`).Scan(&a)
	_ = db.QueryRow(`SELECT translated_title FROM articles WHERE unique_id='b'`).Scan(&b)
	if a != "キヴ監督「言い訳はしない」" || b != "ラウタロ **ゴール**" {
		t.Fatalf("a=%q b=%q", a, b)
	}
}
