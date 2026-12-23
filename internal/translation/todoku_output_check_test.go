package translation

import (
	"context"
	"errors"
	"net/http"
	"reflect"
	"testing"
)

func TestLooksLikeAICommentaryCatchesRealLeaks(t *testing.T) {
	leaks := []struct{ src, out string }{
		{"Mejor con 10 que con 11", "より10の方がよい、11よりも。\n\nHmm, the source \"Mejor con 10 que con 11\" means \"Better with 10 than with 11.\" Natural Japanese: 「11よりも10の方が良い」."},
		{"Ruibal contra los problemas", "Ruibal contra los problemas\n\nWait, I should translate properly. The source is Spanish.\n\nルイバル対諸問題"},
		{"Il Borussia Dortmund segue il classe 2009 Ali Mahdi Maghlout dell'Inter: primi contatti", "ボルシアMG... no, correct: ボルシア・ドルトムント\n\nWait, I should be accurate: the source says \"Borussia Dortmund\"\n\nボルシア・ドルトムントが…"},
		{"Un año movido en el Atleti: las Copas, la Liga a tirones", "デ・ラ・ヴェガ... no, let me just translate.\n\n「アトレティの波乱に満ちた一年」"},
		{"Sirene italiane e inglesi per Ganiou", "サイレン\n\nLet me produce a proper translation.\n\nガニウに熱視線"},
	}
	for _, c := range leaks {
		if !LooksLikeAICommentary(c.src, c.out) {
			t.Errorf("missed leak: %q", c.out)
		}
	}
	clean := []struct{ src, out string }{
		{"Mejor con 10 que con 11", "11人より10人の方がいい"},
		{"Flick pone nota al equipo y admite que es bueno \"soñar con la Champions\"", "フリック、チームに評価を下し、「チャンピオンズリーグを夢見るのはいいことだ」と認める"},
		{"Wait for the derby: Inter ready", "Wait for the derby: インテルは準備万端"}, // 元の文にある言葉はそのまま
		{"Arsenal, Arteta: \"Here is what we need\"", "アーセナル、アルテタ「Here is what we need」"},
		{"OK il prezzo è giusto", "OK、価格は妥当"},
	}
	for _, c := range clean {
		if LooksLikeAICommentary(c.src, c.out) {
			t.Errorf("false alarm: %q", c.out)
		}
	}
}

func TestFixMojibakeOnlyRepairsObviousCases(t *testing.T) {
	cases := map[string]string{
		"El BarÃ§a es fÃºtbol total":    "El Barça es fútbol total",
		"Sergi SolÃ© RodrÃ­guez":        "Sergi Solé Rodríguez",
		"La mÃ¡scara de GarcÃ­a":        "La máscara de García",
		"El Barça es fútbol total":      "El Barça es fútbol total", // 化けていない
		"Ã‰xito":                        "Éxito",
		"Ãrbitro sin sentido Ãx":        "Ãrbitro sin sentido Ãx", // 戻すと正しくならないものは触らない
		"São Paulo e Â: titoli normali": "São Paulo e Â: titoli normali",
	}
	for in, want := range cases {
		if got := FixMojibake(in); got != want {
			t.Errorf("FixMojibake(%q) = %q, want %q", in, got, want)
		}
	}
}

// 独り言の混ざった訳を返すAIは飛ばして、次のAIで訳す
func TestChainSkipsAIThatThinksAloud(t *testing.T) {
	resetRest(t)
	chatty, _ := fakeAI(t, http.StatusOK, "より10の方がよい。\\n\\nHmm, the source means 'Better with 10'.")
	good, _ := fakeAI(t, http.StatusOK, "11人より10人の方がいい")
	chain := []*aiProvider{chainProvider(chatty.URL, "chatty"), chainProvider(good.URL, "good")}
	tr := &DynamicTranslator{cache: engineTestCache{}}
	ctx := WithEngineRecorder(context.Background())
	got, err := tr.translateChain(ctx, chain, "Mejor con 10 que con 11", "ja")
	if err != nil || got != "11人より10人の方がいい" {
		t.Fatalf("got %q err=%v", got, err)
	}
	if engines := RecordedEngines(ctx); !reflect.DeepEqual(engines, []string{"ai:good"}) {
		t.Fatalf("engines: %v", engines)
	}
	if _, err := chainProvider(chatty.URL, "chatty").translator.TranslateContext(context.Background(), "Mejor con 10 que con 11", "ja"); !errors.Is(err, ErrAICommentary) {
		t.Fatalf("single AI should report commentary, got %v", err)
	}
}

func TestFixMojibakeMixedText(t *testing.T) {
	cases := map[string]string{
		"â€œEl BarÃ§aâ€\u009d y la final":                  "“El Barça” y la final",
		"Gol de Ã‘oÃ±o — 2–1 😀 sabrÃ¡":                     "Gol de Ñoño — 2–1 😀 sabrá", // 正しい文字や絵文字が混ざっていても、化けた所だけ直す
		"Città, perché, già: São Paulo":                    "Città, perché, già: São Paulo",
		"Â¿Bellingham o Pedri? Y si Kroos tiene razÃ³n...": "¿Bellingham o Pedri? Y si Kroos tiene razón...",
		"soÃ±ar con la Champions, Â¡quÃ© bien!":            "soñar con la Champions, ¡qué bien!",
		"el caso JuliÃ¡n Ã\uFFFDlvarez":                    "el caso Julián \uFFFDlvarez",
		"la ðŸ”¥ final":                                    "la 🔥 final",
	}
	for in, want := range cases {
		if got := FixMojibake(in); got != want {
			t.Errorf("FixMojibake(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestStripMarkdownDecoration(t *testing.T) {
	cases := []struct{ src, in, want string }{
		{"Chivu: \"Nessuna scusa\"", "**キヴ監督「言い訳はしない」**", "キヴ監督「言い訳はしない」"},
		{"Inter batte il Milan", "**インテル**がミランに勝利", "インテルがミランに勝利"},
		{"Titolo", "# 見出し", "見出し"},
		{"Usa __init__ in Python", "Pythonで __init__ を使う", "Pythonで __init__ を使う"},
		{"Lautaro **gol**", "ラウタロ **ゴール**", "ラウタロ **ゴール**"},
		{"Juve 3-0", "ユーヴェ 3-0 #FCJuve", "ユーヴェ 3-0 #FCJuve"},
		{"Normale", "ふつうの訳", "ふつうの訳"},
	}
	for _, c := range cases {
		if got := StripMarkdownDecoration(c.src, c.in); got != c.want {
			t.Errorf("StripMarkdownDecoration(%q) = %q, want %q", c.in, got, c.want)
		}
	}
}
