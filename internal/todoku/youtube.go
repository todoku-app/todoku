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

// 再生できない動画（日本で見られない・埋め込み不可）は、真っ暗のままにせず案内を出す。
// YouTubeの埋め込みプレーヤーの「エラー」の知らせを受けて表示するだけで、制限を回避はしない。
var playerPage = template.Must(template.New("p").Parse(`<!DOCTYPE html>
<html lang="ja"><head><meta charset="utf-8">
<meta name="referrer" content="strict-origin-when-cross-origin">
<style>html,body{margin:0;height:100%;background:#000;color:#ddd;font-family:-apple-system,"Hiragino Sans","Yu Gothic UI",sans-serif}
#player,iframe{border:0;width:100%;height:100%}
#msg{display:none;position:absolute;inset:0;align-items:center;justify-content:center;text-align:center;padding:24px;line-height:1.8;font-size:15px}</style>
</head><body>
<div id="player"></div>
<div id="msg"><div>この動画は、ここでは再生できません。<br>日本では見られない動画か、埋め込みが許可されていない動画です。</div></div>
<script>
var videoId = {{.}};
function showMsg(){document.getElementById('player').style.display='none';document.getElementById('msg').style.display='flex';}
function onYouTubeIframeAPIReady(){
  new YT.Player('player',{videoId:videoId,playerVars:{origin:location.origin,playsinline:1},events:{onError:showMsg}});
}
</script>
<script src="https://www.youtube.com/iframe_api"></script>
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
		w.Header().Set("Content-Security-Policy", "default-src 'none'; frame-src https://www.youtube.com https://www.youtube-nocookie.com; script-src 'unsafe-inline' https://www.youtube.com https://s.ytimg.com; style-src 'unsafe-inline'")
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
