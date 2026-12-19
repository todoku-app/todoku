package core

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// todoku v0.2.5：会員限定の記事では、ページに本文が入っていても使わず、冒頭（説明文）だけを返す
func TestFullTextPaidArticleReturnsLeadOnly(t *testing.T) {
	h := fullTextHandler(t)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		fmt.Fprint(w, `<html><head><meta property="og:description" content="Corvino racconta il suo mercato">
<script type="application/ld+json">{"@type":"NewsArticle","isAccessibleForFree":false,"hasPart":{"@type":"WebPageElement","isAccessibleForFree":"False","cssSelector":".bck-freemium__wall"}}</script>
</head><body><article><h1>Intervista</h1><p>Testo riservato agli abbonati che non deve essere mostrato nel lettore, anche se la pagina lo contiene.</p></article></body></html>`)
	}))
	defer server.Close()
	content, access, err := h.FetchFullArticleAccess(context.Background(), server.URL+"/a", nil)
	if err != nil {
		t.Fatal(err)
	}
	if access == nil || !access.Paid || access.How != "jsonld" {
		t.Fatalf("access %+v", access)
	}
	if strings.Contains(content, "riservato") || !strings.Contains(content, "Corvino racconta") {
		t.Fatalf("content %s", content)
	}
}
