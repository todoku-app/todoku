package translation

import (
	"context"
	"sort"
	"sync"
)

// todoku: 全文翻訳の下に「何で訳したか」を出すため、1回の依頼で使った翻訳の担当を記録する。
// 値は "google"、"ai:<設定のモデル名>"、ほかの翻訳サービス名。"" は「不明」（古い保存分）。

const EngineGoogle = "google"

// 本家の保存分は、AIなら provider "ai" だけで、どのモデルの訳か分からない
const legacyAICacheName = "ai"

type engineRecorder struct {
	mu   sync.Mutex
	seen map[string]bool
}

type engineRecorderKey struct{}

// WithEngineRecorder returns a context that collects the engines used below it.
func WithEngineRecorder(ctx context.Context) context.Context {
	return context.WithValue(ctx, engineRecorderKey{}, &engineRecorder{seen: map[string]bool{}})
}

func recorderFrom(ctx context.Context) *engineRecorder {
	r, _ := ctx.Value(engineRecorderKey{}).(*engineRecorder)
	return r
}

// RecordEngine notes that an engine produced (part of) the answer.
func RecordEngine(ctx context.Context, engine string) {
	if r := recorderFrom(ctx); r != nil {
		r.mu.Lock()
		r.seen[engine] = true
		r.mu.Unlock()
	}
}

// ResetEngines forgets what was recorded, e.g. before replacing a failed AI answer with Google.
func ResetEngines(ctx context.Context) {
	if r := recorderFrom(ctx); r != nil {
		r.mu.Lock()
		r.seen = map[string]bool{}
		r.mu.Unlock()
	}
}

// RecordedEngines lists the engines recorded so far, sorted.
func RecordedEngines(ctx context.Context) []string {
	r := recorderFrom(ctx)
	if r == nil {
		return nil
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	out := make([]string, 0, len(r.seen))
	for e := range r.seen {
		out = append(out, e)
	}
	sort.Strings(out)
	return out
}

// AIEngine is the engine name of an AI model, as written in the settings.
func AIEngine(model string) string { return "ai:" + model }

func engineOf(p Provider) string {
	if ap, ok := p.(*aiProvider); ok {
		return AIEngine(ap.translator.Model)
	}
	return p.Name()
}

// cacheNameOf: AIの訳はモデルごとに分けて保存し、どのモデルの訳かを分かるようにする
func cacheNameOf(p Provider) string {
	if ap, ok := p.(*aiProvider); ok {
		return "ai:model:" + ap.translator.Model
	}
	return p.Name()
}

// lookupCache reads the cache and tells which engine made the saved translation.
func (t *DynamicTranslator) lookupCache(provider Provider, text, targetLang string) (string, string, bool, error) {
	hash := hashText(text)
	cached, found, err := t.cache.GetCachedTranslation(hash, targetLang, cacheNameOf(provider))
	if found && !HasEnglishLeak(text, cached, targetLang) {
		return cached, engineOf(provider), true, err
	}
	if _, ok := provider.(*aiProvider); ok {
		cached, found, err = t.cache.GetCachedTranslation(hash, targetLang, legacyAICacheName)
		if found && !HasEnglishLeak(text, cached, targetLang) {
			return cached, "", true, err
		}
	}
	return "", "", false, err
}
