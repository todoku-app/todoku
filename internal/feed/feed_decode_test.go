package feed

import (
	"strings"
	"testing"

	"github.com/mmcdole/gofeed"
	"golang.org/x/text/encoding/simplifiedchinese"
)

func TestDecodeFeedBodyPrefersXMLDeclarationEncoding(t *testing.T) {
	xml := `<?xml version="1.0" encoding="gbk"?><rss><channel><title>创业邦</title></channel></rss>`
	gbkXML, err := simplifiedchinese.GBK.NewEncoder().String(xml)
	if err != nil {
		t.Fatalf("failed to encode test XML as GBK: %v", err)
	}

	decoded, err := decodeFeedBody([]byte(gbkXML), "text/xml; charset=utf-8")
	if err != nil {
		t.Fatalf("decodeFeedBody failed: %v", err)
	}

	if !strings.Contains(decoded, "创业邦") {
		t.Fatalf("expected GBK XML declaration to be honored, got: %q", decoded)
	}
	if !strings.Contains(decoded, `encoding="UTF-8"`) {
		t.Fatalf("expected decoded XML declaration to be normalized to UTF-8, got: %q", decoded)
	}

	parsed, err := gofeed.NewParser().ParseString(decoded)
	if err != nil {
		t.Fatalf("failed to parse decoded feed: %v", err)
	}
	if parsed.Title != "创业邦" {
		t.Fatalf("parsed title = %q, want %q", parsed.Title, "创业邦")
	}
}

// todoku v0.3.3：Mundo Deportivo のように、宣言も charset も無い UTF-8 のフィードを化けさせない
func TestDecodeFeedBodyDefaultsToUTF8WithoutCharset(t *testing.T) {
	body := []byte(`<rss><channel><item><title>El Barça es fútbol total</title><dc:creator>Sergi Solé Rodríguez</dc:creator></item></channel></rss>`)
	decoded, err := decodeFeedBody(body, "application/xml")
	if err != nil || !strings.Contains(decoded, "El Barça es fútbol total") || !strings.Contains(decoded, "Solé") {
		t.Fatalf("got %q, %v", decoded, err)
	}
	// 本当に Latin-1 で、UTF-8 として正しくない並びのフィードは、これまでどおり判定に回す
	latin1 := []byte("<rss><channel><title>Bar\xe7a</title></channel></rss>")
	decoded, _ = decodeFeedBody(latin1, "application/xml")
	if !strings.Contains(decoded, "Barça") {
		t.Fatalf("latin1 feed: %q", decoded)
	}
}
