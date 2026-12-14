package translation

import (
	"context"
	"reflect"
	"testing"
)

type engineTestCache map[string]string

func (c engineTestCache) GetCachedTranslation(hash, lang, provider string) (string, bool, error) {
	v, ok := c[hash+"|"+lang+"|"+provider]
	return v, ok, nil
}

func (c engineTestCache) SetCachedTranslation(hash, _, lang, translated, provider string) error {
	c[hash+"|"+lang+"|"+provider] = translated
	return nil
}

func TestTodokuCacheKnowsWhichEngineTranslated(t *testing.T) {
	cache := engineTestCache{}
	tr := &DynamicTranslator{cache: cache}
	ai := &aiProvider{translator: &AITranslator{Model: "gemini-3.5-flash-lite"}}
	h := hashText("Ciao")

	// 本家の古い保存分（モデル不明）
	cache[h+"|ja|ai"] = "古い訳"
	if got, engine, found, _ := tr.lookupCache(ai, "Ciao", "ja"); !found || got != "古い訳" || engine != "" {
		t.Fatalf("legacy: %q %q %v", got, engine, found)
	}
	// モデルごとの保存分
	cache[h+"|ja|ai:model:gemini-3.5-flash-lite"] = "新しい訳"
	if got, engine, found, _ := tr.lookupCache(ai, "Ciao", "ja"); !found || got != "新しい訳" || engine != "ai:gemini-3.5-flash-lite" {
		t.Fatalf("per model: %q %q %v", got, engine, found)
	}
	// ほかのモデルの訳は使わない（古い保存分にだけ戻る）
	other := &aiProvider{translator: &AITranslator{Model: "gpt-6-luna"}}
	if _, engine, _, _ := tr.lookupCache(other, "Ciao", "ja"); engine != "" {
		t.Fatalf("other model got %q", engine)
	}
	// Google翻訳の保存分は、いつもGoogle
	cache[h+"|ja|google"] = "グーグル訳"
	if _, engine, found, _ := tr.lookupCache(&googleProvider{}, "Ciao", "ja"); !found || engine != EngineGoogle {
		t.Fatalf("google: %q", engine)
	}
}

func TestTodokuEngineRecorder(t *testing.T) {
	ctx := WithEngineRecorder(context.Background())
	RecordEngine(ctx, "google")
	RecordEngine(ctx, "ai:x")
	RecordEngine(ctx, "google")
	if got := RecordedEngines(ctx); !reflect.DeepEqual(got, []string{"ai:x", "google"}) {
		t.Fatalf("got %v", got)
	}
	ResetEngines(ctx)
	if got := RecordedEngines(ctx); len(got) != 0 {
		t.Fatalf("reset: %v", got)
	}
	RecordEngine(context.Background(), "ignored") // 記録先が無くても落ちない
}
