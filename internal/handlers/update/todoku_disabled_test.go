package update

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"testing"

	"MrRSS/internal/handlers/core"
)

// todoku: 本家の自動アップデートで改変が上書きされないよう、更新の取り込みは断る。
func TestTodokuUpdatesDisabled(t *testing.T) {
	if !todokuUpdatesDisabled {
		t.Skip("updates enabled")
	}
	h := &core.Handler{UpdateAuthorization: "capability"}
	for name, handle := range map[string]func(*core.Handler, http.ResponseWriter, *http.Request){
		"download": HandleDownloadUpdate,
		"install":  HandleInstallUpdate,
	} {
		req := httptest.NewRequest(http.MethodPost, "/update", bytes.NewReader([]byte(`{}`)))
		req.Header.Set("Authorization", "Bearer capability")
		w := httptest.NewRecorder()
		handle(h, w, req)
		if w.Code != http.StatusForbidden {
			t.Errorf("%s: want 403, got %d", name, w.Code)
		}
	}
}
