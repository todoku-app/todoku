package translation

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"MrRSS/internal/ai"
)

// fakeAI answers like an OpenAI-style API. status != 200 answers with that error.
func fakeAI(t *testing.T, status int, content string) (*httptest.Server, *int32) {
	t.Helper()
	var calls int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		atomic.AddInt32(&calls, 1)
		_, _ = io.ReadAll(r.Body)
		w.Header().Set("Content-Type", "application/json")
		if status != http.StatusOK {
			w.WriteHeader(status)
			_, _ = io.WriteString(w, `{"error":{"message":"nope"}}`)
			return
		}
		body := strings.ReplaceAll(content, `"`, `\"`)
		_, _ = io.WriteString(w, `{"choices":[{"message":{"role":"assistant","content":"`+body+`"}}]}`)
	}))
	t.Cleanup(srv.Close)
	return srv, &calls
}

func chainProvider(url, model string) *aiProvider {
	return &aiProvider{translator: NewAITranslator("key-"+model, url+"/v1/chat/completions", model)}
}

func resetRest(t *testing.T) func(time.Duration) {
	t.Helper()
	now := time.Now()
	translationRest = &aiRest{until: map[string]time.Time{}, fails: map[string]int{}, now: func() time.Time { return now }}
	return func(d time.Duration) { now = now.Add(d) }
}

func TestParseAIOrderAndFirstComesFirst(t *testing.T) {
	if got := ParseAIOrder(" 3, 1,x,3,,0,2"); !reflect.DeepEqual(got, []int64{3, 1, 2}) {
		t.Fatalf("parse: %v", got)
	}
	if got := chainIDs(1, []int64{3, 1, 2}); !reflect.DeepEqual(got, []int64{1, 3, 2}) {
		t.Fatalf("first: %v", got)
	}
	if got := chainIDs(0, []int64{3, 2}); !reflect.DeepEqual(got, []int64{3, 2}) {
		t.Fatalf("no first: %v", got)
	}
}

func TestChainFallsToNextAIWhenFirstKeyIsBroken(t *testing.T) {
	resetRest(t)
	bad, badCalls := fakeAI(t, http.StatusUnauthorized, "")
	good, _ := fakeAI(t, http.StatusOK, "インテルが勝利")
	chain := []*aiProvider{chainProvider(bad.URL, "gpt-x"), chainProvider(good.URL, "claude-x")}
	tr := &DynamicTranslator{cache: engineTestCache{}}

	ctx := WithEngineRecorder(context.Background())
	got, err := tr.translateChain(ctx, chain, "L'Inter vince", "ja")
	if err != nil || got != "インテルが勝利" {
		t.Fatalf("got %q err=%v", got, err)
	}
	if engines := RecordedEngines(ctx); !reflect.DeepEqual(engines, []string{"ai:claude-x"}) {
		t.Fatalf("engines: %v", engines)
	}
	// 壊れたAPIキーのAIは休ませ、次は聞かずに2番目へ（待ち時間を延ばさない）
	before := atomic.LoadInt32(badCalls)
	if _, err := tr.translateChain(context.Background(), chain, "Il Milan pareggia", "ja"); err != nil {
		t.Fatal(err)
	}
	if atomic.LoadInt32(badCalls) != before {
		t.Fatalf("resting AI was asked again")
	}
}

func TestChainReturnsErrorWhenEveryAIFails(t *testing.T) {
	resetRest(t)
	a, _ := fakeAI(t, http.StatusUnauthorized, "")
	b, _ := fakeAI(t, http.StatusPaymentRequired, "")
	chain := []*aiProvider{chainProvider(a.URL, "a"), chainProvider(b.URL, "b")}
	tr := &DynamicTranslator{}
	if _, err := tr.translateChain(context.Background(), chain, "Ciao", "ja"); err == nil {
		t.Fatal("want an error so the caller switches to Google Translate")
	}
	// 全部休んでいるときは、すぐに返す
	start := time.Now()
	if _, err := tr.translateChain(context.Background(), chain, "Ciao", "ja"); err == nil || time.Since(start) > time.Second {
		t.Fatalf("err=%v took=%v", err, time.Since(start))
	}
}

func TestRestedAIComesBackAfterAWhile(t *testing.T) {
	advance := resetRest(t)
	p := chainProvider("http://127.0.0.1:1", "m")
	translationRest.failed(p, &RateLimitError{RetryAfter: time.Minute})
	if !translationRest.resting(p) {
		t.Fatal("rate limit should rest the AI")
	}
	advance(61 * time.Second)
	if translationRest.resting(p) {
		t.Fatal("should come back after a minute")
	}
	// 通信の失敗は、1回では休ませず、続けて2回で休ませる
	p = chainProvider("http://127.0.0.1:2", "n")
	netErr := io.ErrUnexpectedEOF
	translationRest.failed(p, netErr)
	if translationRest.resting(p) {
		t.Fatal("one network failure should not rest")
	}
	translationRest.failed(p, netErr)
	if !translationRest.resting(p) {
		t.Fatal("two failures in a row should rest")
	}
	translationRest.ok(p)
	if translationRest.resting(p) {
		t.Fatal("success clears the rest")
	}
}

func TestChainUsesSavedTranslationsInOrder(t *testing.T) {
	cache := engineTestCache{}
	first := &aiProvider{translator: &AITranslator{Model: "gpt-x"}}
	second := &aiProvider{translator: &AITranslator{Model: "claude-x"}}
	cache[hashText("Ciao")+"|ja|ai:model:claude-x"] = "やあ"
	tr := &DynamicTranslator{cache: cache}
	ctx := WithEngineRecorder(context.Background())
	got, found, err := tr.lookupChainCache(ctx, []*aiProvider{first, second}, "Ciao", "ja")
	if err != nil || !found || got != "やあ" || !reflect.DeepEqual(RecordedEngines(ctx), []string{"ai:claude-x"}) {
		t.Fatalf("%q %v %v %v", got, found, err, RecordedEngines(ctx))
	}
}

func TestBatchChainFillsMissingParagraphsWithNextAI(t *testing.T) {
	resetRest(t)
	bad, _ := fakeAI(t, http.StatusUnauthorized, "")
	good, _ := fakeAI(t, http.StatusOK, `{"segments":[{"id":0,"text":"第一段落"},{"id":1,"text":"第二段落"}]}`)
	chain := []*aiProvider{chainProvider(bad.URL, "gpt-x"), chainProvider(good.URL, "claude-x")}
	tr := &DynamicTranslator{}
	usage := ai.NewUsageTracker(chainSettings{})
	usage.SetMinInterval(0)
	results, complete, err := tr.translateBatchChain(context.Background(), chain, BatchContext{Title: "t"},
		[]string{"Primo paragrafo della notizia", "Secondo paragrafo della notizia"}, "ja", true, false, usage)
	if err != nil || !complete {
		t.Fatalf("complete=%v err=%v", complete, err)
	}
	if results[0].Text != "第一段落" || results[1].Engine != "ai:claude-x" {
		t.Fatalf("results: %+v", results)
	}
}

type chainSettings map[string]string

func (s chainSettings) GetSetting(k string) (string, error)        { return s[k], nil }
func (s chainSettings) SetSetting(k, v string) error               { return nil }
func (s chainSettings) GetEncryptedSetting(string) (string, error) { return "", nil }
