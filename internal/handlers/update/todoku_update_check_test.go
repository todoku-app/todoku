package update

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"MrRSS/internal/version"
)

func TestTodokuUpdateCheckLooksAtTodokuReleases(t *testing.T) {
	for _, tc := range []struct {
		tag  string
		want bool
	}{{"v99.0.0", true}, {"v" + version.Version, false}, {"v0.0.1", false}} {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			_ = json.NewEncoder(w).Encode(map[string]interface{}{"tag_name": tc.tag, "html_url": "x"})
		}))
		old := todokuLatestReleaseAPI
		todokuLatestReleaseAPI = srv.URL
		w := httptest.NewRecorder()
		HandleCheckUpdates(nil, w, httptest.NewRequest(http.MethodGet, "/api/check-updates", nil))
		todokuLatestReleaseAPI = old
		srv.Close()
		var got map[string]interface{}
		if err := json.Unmarshal(w.Body.Bytes(), &got); err != nil {
			t.Fatal(err)
		}
		if got["has_update"] != tc.want || got["download_url"] != nil || got["error"] != nil {
			t.Fatalf("%s: %v", tc.tag, got)
		}
	}
}
