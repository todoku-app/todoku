package core

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// todoku v0.2.5：Mundo Deportivo のように、記事の後ろに「読み込み中」の札と次の記事が積み上がるページ
func TestFullTextDropsInfiniteLoadingAndStackedArticles(t *testing.T) {
	h := fullTextHandler(t)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		fmt.Fprint(w, `<html><body><main id="main-container">
<article class="o-section"><h1>Primer artículo</h1>
<p>El FC Barcelona tiene la oportunidad este sábado de cerrar el año de la mejor de las maneras ante la Real Sociedad en el Spotify Camp Nou, con una ventaja muy cómoda sobre sus perseguidores.</p>
<p>Indagando más en las fechas, el Barça ha despedido once veces el año jugando un 21 de diciembre y cinco el día 22, según los datos del club.</p>
<div class="c-detail__comments spotim-open"> Mostrar comentarios </div></article>
<article class="o-section"><h1>Segundo artículo</h1><p>Este es otro artículo distinto que no debe aparecer en el cuerpo del primero, aunque esté en la misma página.</p></article>
<div id="infinite-loading" class="container infinite-loading">Cargando siguiente contenido...</div>
</main></body></html>`)
	}))
	defer server.Close()
	content, err := h.FetchFullArticleContentContext(context.Background(), server.URL+"/a", nil)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(content, "cerrar el año") {
		t.Fatalf("missing body: %s", content)
	}
	for _, bad := range []string{"Cargando siguiente contenido", "Mostrar comentarios", "Segundo artículo"} {
		if strings.Contains(content, bad) {
			t.Errorf("%q should be removed: %s", bad, content)
		}
	}
}

func TestRemovePageNoiseKeepsOrdinaryText(t *testing.T) {
	in := `<p>Cargando el autobús, los jugadores viajaron a Madrid.</p><p id="infinite-loading">Cargando siguiente contenido...</p>`
	out := removePageNoise(in)
	if !strings.Contains(out, "Cargando el autobús") || strings.Contains(out, "siguiente contenido") {
		t.Fatal(out)
	}
}
