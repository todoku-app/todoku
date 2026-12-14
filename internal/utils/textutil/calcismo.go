package textutil

import (
	"net/url"
	"regexp"
	"strings"

	"github.com/PuerkitoBio/goquery"
	"golang.org/x/net/html"
)

// todoku: カルチョイズム（calcismo.com）のマッチレポートは、サイト上ではJavaScriptで
// 「【tab:名前(:非表示|:初期表示)】」の目印からタブを組み立てている。RSSリーダーでは
// それが動かないため、目印・非表示のタブ・書きかけの文がそのまま出る。ここで取り除く。

var calcismoMarker = regexp.MustCompile(`^\s*【tab:([^:】]+?)(?::(非表示|初期表示))?】`)
var calcismoMarkerAny = regexp.MustCompile(`【tab:[^】]*】`)
var calcismoPlaceholder = regexp.MustCompile(`[（(][^（）()]{0,40}ここに書く[)）]`)
var calcismoHiddenText = regexp.MustCompile(`【tab:[^】]*:非表示】[^【]*`)
var calcismoLeadingBreaks = regexp.MustCompile(`^\s*(?:<br\s*/?>\s*)+`)
var calcismoSpaces = regexp.MustCompile(`[ \t　]{2,}`)

// IsCalcismoURL reports whether the article belongs to calcismo.com.
func IsCalcismoURL(raw string) bool {
	u, err := url.Parse(strings.TrimSpace(raw))
	if err != nil {
		return false
	}
	host := strings.ToLower(u.Hostname())
	return host == "calcismo.com" || strings.HasSuffix(host, ".calcismo.com")
}

// CleanCalcismoText removes tab markers, hidden tabs and placeholders from plain text.
func CleanCalcismoText(text string) string {
	text = calcismoHiddenText.ReplaceAllString(text, "")
	text = calcismoMarkerAny.ReplaceAllString(text, " ")
	text = calcismoPlaceholder.ReplaceAllString(text, "")
	return strings.TrimSpace(calcismoSpaces.ReplaceAllString(text, " "))
}

func cleanCalcismoDoc(doc *goquery.Document) {
	markers := doc.Find("p,h1,h2,h3,h4,h5,h6,div").FilterFunction(func(_ int, s *goquery.Selection) bool {
		return s.Children().Filter("p,div,h1,h2,h3,h4,h5,h6").Length() == 0 && calcismoMarker.MatchString(s.Text())
	})
	markers.Each(func(_ int, marker *goquery.Selection) {
		m := calcismoMarker.FindStringSubmatch(marker.Text())
		if m == nil {
			return
		}
		if m[2] == "非表示" {
			next := marker.Next()
			for next.Length() > 0 && !calcismoMarker.MatchString(next.Text()) {
				following := next.Next()
				next.Remove()
				next = following
			}
			marker.Remove()
			return
		}
		inner, _ := marker.Html()
		inner = calcismoMarkerAny.ReplaceAllString(inner, "")
		inner = calcismoLeadingBreaks.ReplaceAllString(inner, "")
		marker.SetHtml(inner)
		if strings.TrimSpace(marker.Text()) == "" && marker.Find("img,iframe,video").Length() == 0 {
			marker.Remove()
		}
	})
	// RSSの抜粋のように、目印が段落に分かれていない文にも当てる
	doc.Find("*").Contents().Each(func(_ int, n *goquery.Selection) {
		node := n.Get(0)
		if node.Type == html.TextNode && (strings.Contains(node.Data, "【tab:") || strings.Contains(node.Data, "ここに書く")) {
			node.Data = CleanCalcismoText(node.Data)
		}
	})
	doc.Find("p").Each(func(_ int, p *goquery.Selection) {
		text := strings.TrimSpace(p.Text())
		if text != "" && strings.TrimSpace(calcismoPlaceholder.ReplaceAllString(text, "")) == "" {
			p.Remove()
		}
	})
}
