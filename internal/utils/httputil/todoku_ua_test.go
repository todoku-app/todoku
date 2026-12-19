package httputil

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

// todoku v0.2.5：古いChromeを名乗ると 520 を返すサイト（Barça Universal）を真似る
func TestBrowserUserAgentIsNotRejectedAsOldChrome(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.Contains(r.UserAgent(), "Chrome/120.") {
			w.Header().Set("Server", "cloudflare")
			w.WriteHeader(520)
			return
		}
		_, _ = io.WriteString(w, "<rss></rss>")
	}))
	defer srv.Close()
	c, err := CreateHTTPClientWithUserAgent("", 5*time.Second, BrowserUserAgent)
	if err != nil {
		t.Fatal(err)
	}
	resp, err := c.Get(srv.URL)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		t.Fatalf("status %d", resp.StatusCode)
	}
}

// ブラウザを名乗って Cloudflare の 520 が返ったら、ふつうの取得でもう一度試す
func TestCloudflare520RetriesWithPlainAgent(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasPrefix(r.UserAgent(), "Mozilla/") {
			w.Header().Set("Server", "cloudflare")
			w.WriteHeader(520)
			return
		}
		_, _ = io.WriteString(w, "<rss></rss>")
	}))
	defer srv.Close()
	c, err := CreateHTTPClientWithUserAgent("", 5*time.Second, BrowserUserAgent)
	if err != nil {
		t.Fatal(err)
	}
	resp, err := c.Get(srv.URL)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		t.Fatalf("status %d", resp.StatusCode)
	}
}
