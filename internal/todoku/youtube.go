package todoku

import (
	"fmt"
	"html/template"
	"log"
	"net"
	"net/http"
	"regexp"
	"time"
)

// YouTubePlayerAddress は、アプリ内でYouTubeを再生するための小さなページの置き場所。
// YouTubeの埋め込み再生は「どのページから呼ばれたか（リファラー）」を求めるが、
// アプリの画面（wails://）からは送られず「エラー153」になる。
// そこで http://127.0.0.1 のページから埋め込むと、リファラーが付いて再生できる。
const YouTubePlayerAddress = "127.0.0.1:1236"

var youTubeID = regexp.MustCompile(`^[A-Za-z0-9_-]{11}$`)

var playerPage = template.Must(template.New("p").Parse(`<!DOCTYPE html>
<html lang="ja"><head><meta charset="utf-8">
<meta name="referrer" content="strict-origin-when-cross-origin">
<style>html,body{margin:0;height:100%;background:#000}iframe{border:0;width:100%;height:100%}</style>
</head><body>
<iframe src="https://www.youtube.com/embed/{{.}}" referrerpolicy="strict-origin-when-cross-origin"
 allow="accelerometer; autoplay; clipboard-write; encrypted-media; gyroscope; picture-in-picture; web-share"
 allowfullscreen></iframe>
</body></html>`))

// StartYouTubePlayer は再生用ページを返すだけの、ループバック専用のサーバーを立てる。
// 動画のIDだけを受け取り、ほかのページは返さない。
func StartYouTubePlayer() {
	mux := http.NewServeMux()
	mux.HandleFunc("/youtube", func(w http.ResponseWriter, r *http.Request) {
		id := r.URL.Query().Get("id")
		if !youTubeID.MatchString(id) {
			http.Error(w, "invalid video id", http.StatusBadRequest)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Header().Set("Referrer-Policy", "strict-origin-when-cross-origin")
		w.Header().Set("Content-Security-Policy", "default-src 'none'; frame-src https://www.youtube.com https://www.youtube-nocookie.com; style-src 'unsafe-inline'")
		_ = playerPage.Execute(w, id)
	})
	ln, err := net.Listen("tcp", YouTubePlayerAddress)
	if err != nil {
		log.Printf("todoku: YouTube player unavailable: %v", err)
		return
	}
	srv := &http.Server{Handler: mux, ReadHeaderTimeout: 5 * time.Second}
	go func() {
		if err := srv.Serve(ln); err != nil && err != http.ErrServerClosed {
			log.Printf("todoku: YouTube player stopped: %v", fmt.Sprint(err))
		}
	}()
}
