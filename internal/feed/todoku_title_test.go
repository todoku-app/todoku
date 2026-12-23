package feed

import "testing"

func TestCleanFeedText(t *testing.T) {
	cases := map[string]string{
		"Gittens alla Roma? La chiave &egrave; Kon&eacute;. D&rsquo;Amico":      "Gittens alla Roma? La chiave è Koné. D’Amico",
		"L&#39;obiettivo di Carnevali: &quot;Mi auguro una Juve migliore&quot;": "L'obiettivo di Carnevali: \"Mi auguro una Juve migliore\"",
		"<p>Licina, il progetto per il futuro &egrave; chiaro</p>":              "Licina, il progetto per il futuro è chiaro",
		"Serie A: la Fiorentina ko ed è contestazione&nbsp;":                    "Serie A: la Fiorentina ko ed è contestazione",
		"Barça 3-0 ¿Qué pasó? ¡Victoria! mañana":                                "Barça 3-0 ¿Qué pasó? ¡Victoria! mañana",
		"Inter <3 Milan, 2 < 3": "Inter <3 Milan, 2 < 3",
		"AT&T Stadium":          "AT&T Stadium",
		"":                      "",
	}
	for in, want := range cases {
		if got := CleanFeedText(in); got != want {
			t.Errorf("CleanFeedText(%q) = %q, want %q", in, got, want)
		}
	}
}
