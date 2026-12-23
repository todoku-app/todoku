package todoku

import (
	"context"
	_ "embed"
	"encoding/json"
	"net/http"
	"strings"

	"MrRSS/internal/handlers/core"
	"MrRSS/internal/models"
)

// clubs.json は、クラブ別の定番セットの一覧。
// 今はアプリに入れたものを使う。あとでGitHubから最新を読みに行く形に変えるときは、
// loadClubSets だけを差し替えればよい。
//
//go:embed clubs.json
var clubsJSON []byte

// ClubFeed は、クラブのセットに入る媒体1つ。
type ClubFeed struct {
	Title string `json:"title"`
	URL   string `json:"url"`
}

// ClubSet は、1クラブ分のセット。
type ClubSet struct {
	ID    string     `json:"id"`
	Name  string     `json:"name"`
	Feeds []ClubFeed `json:"feeds"`
}

type clubFile struct {
	Version string    `json:"version"`
	Clubs   []ClubSet `json:"clubs"`
}

// クラブ選びが済んだかどうか、選んだクラブを、設定の表に置く。
const clubsPickedKey = "todoku_clubs_picked"
const clubsSelectedKey = "todoku_clubs_selected"

func loadClubSets() ([]ClubSet, error) {
	var f clubFile
	if err := json.Unmarshal(clubsJSON, &f); err != nil {
		return nil, err
	}
	return f.Clubs, nil
}

type clubView struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	Selected bool   `json:"selected"`
	Count    int    `json:"count"`
	// todoku v0.3.4：セットの媒体（AIがプロンプトから、見落とし防止の候補として読む）。
	// category は、登録したときに入るカテゴリ（クラブ名）
	Feeds []clubFeedView `json:"feeds"`
}

type clubFeedView struct {
	Title    string `json:"title"`
	URL      string `json:"url"`
	Category string `json:"category"`
}

// RegisterClubRoutes は、クラブ選びの窓口を足す。
//
//	GET  /api/todoku/clubs        一覧と、選び済みかどうかと、各クラブの媒体（名前・RSS・カテゴリ）
//	POST /api/todoku/clubs        {"ids":["inter",...]} 選んだクラブのセットを登録（空なら「選ばない」）
func RegisterClubRoutes(mux *http.ServeMux, h *core.Handler) {
	mux.HandleFunc("/api/todoku/clubs", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			handleGetClubs(h, w)
		case http.MethodPost:
			handlePickClubs(h, w, r)
		default:
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		}
	})
}

func selectedClubs(h *core.Handler) map[string]bool {
	raw, _ := h.DB.GetSetting(clubsSelectedKey)
	out := map[string]bool{}
	for _, id := range strings.Split(raw, ",") {
		if id = strings.TrimSpace(id); id != "" {
			out[id] = true
		}
	}
	return out
}

func handleGetClubs(h *core.Handler, w http.ResponseWriter) {
	sets, err := loadClubSets()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	picked, _ := h.DB.GetSetting(clubsPickedKey)
	selected := selectedClubs(h)
	views := make([]clubView, 0, len(sets))
	for _, c := range sets {
		v := clubView{ID: c.ID, Name: c.Name, Selected: selected[c.ID], Count: len(c.Feeds)}
		for _, f := range c.Feeds {
			v.Feeds = append(v.Feeds, clubFeedView{Title: f.Title, URL: f.URL, Category: c.Name})
		}
		views = append(views, v)
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]interface{}{"clubs": views, "picked": picked == "true"})
}

func handlePickClubs(h *core.Handler, w http.ResponseWriter, r *http.Request) {
	var req struct {
		IDs []string `json:"ids"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4096)).Decode(&req); err != nil {
		http.Error(w, "bad request", http.StatusBadRequest)
		return
	}
	sets, err := loadClubSets()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	existing := map[string]bool{}
	if feeds, err := h.DB.GetFeeds(); err == nil {
		for _, f := range feeds {
			existing[f.URL] = true
		}
	}
	selected := selectedClubs(h)
	var added []int64
	for _, id := range req.IDs {
		for _, c := range sets {
			if c.ID != id {
				continue
			}
			selected[c.ID] = true
			for _, cf := range c.Feeds {
				if existing[cf.URL] {
					continue
				}
				newID, err := h.DB.AddFeed(&models.Feed{Title: cf.Title, URL: cf.URL, Category: c.Name})
				if err == nil {
					existing[cf.URL] = true
					added = append(added, newID)
				}
			}
		}
	}
	ids := make([]string, 0, len(selected))
	for _, c := range sets {
		if selected[c.ID] {
			ids = append(ids, c.ID)
		}
	}
	_ = h.DB.SetSetting(clubsSelectedKey, strings.Join(ids, ","))
	_ = h.DB.SetSetting(clubsPickedKey, "true")
	if len(added) > 0 && h.Fetcher != nil {
		go h.Fetcher.FetchFeedsByIDs(context.Background(), added)
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]interface{}{"added": len(added)})
}
