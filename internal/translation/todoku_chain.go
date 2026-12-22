package translation

// todoku v0.3.0：翻訳のAIを順番に回す。
// 設定 todoku_translation_ai_order（AIの設定の番号をカンマでつないだもの）に2つ以上あれば、
// 1番目がだめなら2番目、3番目…と回り、全部だめならこれまでどおりGoogle翻訳（呼び出し側）。
// 1番目は、いつも「翻訳に使うAI」（ai_translation_profile_id）にそろえる。
// AIが1つだけの人（順番が空・1つ）は、これまでと同じ動き（そのAI→Google翻訳）。
//
// 待ち時間を延ばさないため、すぐ分かる失敗（APIキーの誤り・残高切れ・回数の上限など）は
// そのAIを数分休ませ、その間は聞かずに次へ回す。

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"strconv"
	"strings"
	"sync"
	"time"

	"MrRSS/internal/ai"
)

const AIOrderSetting = "todoku_translation_ai_order"

var errAllAICooling = errors.New("all translation AIs are resting after recent failures")

// ParseAIOrder reads "3,1,2" into profile IDs, skipping blanks, junk and repeats.
func ParseAIOrder(raw string) []int64 {
	var ids []int64
	seen := map[int64]bool{}
	for _, part := range strings.Split(raw, ",") {
		id, err := strconv.ParseInt(strings.TrimSpace(part), 10, 64)
		if err != nil || id <= 0 || seen[id] {
			continue
		}
		seen[id] = true
		ids = append(ids, id)
	}
	return ids
}

// chainIDs puts the selected translation AI first, then the rest of the saved order.
func chainIDs(first int64, order []int64) []int64 {
	ids := []int64{}
	if first > 0 {
		ids = append(ids, first)
	}
	for _, id := range order {
		if id != first {
			ids = append(ids, id)
		}
	}
	return ids
}

// createAIChain builds the providers for the saved order. It returns nil when
// fewer than two AIs are set, so the single-AI path stays exactly as before.
func (f *Factory) createAIChain() []*aiProvider {
	raw, _ := f.settingsProvider.GetSetting(AIOrderSetting)
	order := ParseAIOrder(raw)
	if len(order) == 0 {
		return nil
	}
	f.mu.RLock()
	profileProvider := f.profileProvider
	f.mu.RUnlock()
	if profileProvider == nil {
		return nil
	}
	var first int64
	if profile, err := profileProvider.GetProfileForFeature(ai.FeatureTranslation); err == nil && profile != nil {
		first = profile.ID
	}
	systemPrompt, _ := f.settingsProvider.GetSetting("ai_translation_prompt")
	var chain []*aiProvider
	for _, id := range chainIDs(first, order) {
		cfg, err := profileProvider.GetConfigForProfile(id)
		if err != nil || cfg == nil || cfg.Model == "" {
			continue // 消したAI
		}
		p := f.createAIProvider(&aiConfig{
			APIKey: cfg.APIKey, Endpoint: cfg.Endpoint, Model: cfg.Model,
			SystemPrompt: systemPrompt, CustomHeaders: cfg.CustomHeaders,
		})
		chain = append(chain, p.(*aiProvider))
	}
	if len(chain) < 2 {
		return nil
	}
	return chain
}

// ---- 休ませる仕組み ----

type aiRest struct {
	mu    sync.Mutex
	until map[string]time.Time
	fails map[string]int
	now   func() time.Time
}

var translationRest = &aiRest{until: map[string]time.Time{}, fails: map[string]int{}, now: time.Now}

func restKey(p *aiProvider) string {
	tr := p.translator
	sum := sha256.Sum256([]byte(tr.Endpoint + "\x00" + tr.Model + "\x00" + tr.APIKey))
	return hex.EncodeToString(sum[:8])
}

func (r *aiRest) resting(p *aiProvider) bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.now().Before(r.until[restKey(p)])
}

func (r *aiRest) ok(p *aiProvider) {
	r.mu.Lock()
	defer r.mu.Unlock()
	key := restKey(p)
	delete(r.fails, key)
	delete(r.until, key)
}

// restFor says how long to skip an AI after this error.
func restFor(err error, failsInARow int) time.Duration {
	if IsRateLimited(err) {
		return time.Minute
	}
	switch ai.ClassifyUserFacingError(err).Code {
	case ai.ErrorCodeAuthenticationFailed, ai.ErrorCodePaymentRequired,
		ai.ErrorCodeConfigurationInvalid, ai.ErrorCodeModelOrEndpointNotFound,
		ai.ErrorCodeUsageLimitReached:
		return 5 * time.Minute
	case ai.ErrorCodeRateLimited:
		return time.Minute
	}
	// 時間切れ・つながらないなどは、続けて2回だめなら休ませる
	if failsInARow >= 2 {
		return 3 * time.Minute
	}
	return 0
}

func (r *aiRest) failed(p *aiProvider, err error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	key := restKey(p)
	r.fails[key]++
	if d := restFor(err, r.fails[key]); d > 0 {
		r.until[key] = r.now().Add(d)
	}
}

// ---- 順番に訳す ----

// translateChain tries each AI in order. An empty answer for non-empty text counts as a failure.
func (t *DynamicTranslator) translateChain(ctx context.Context, chain []*aiProvider, text, targetLang string) (string, error) {
	var lastErr error = errAllAICooling
	for _, p := range chain {
		if translationRest.resting(p) {
			continue
		}
		var result string
		var err error
		if t.cache != nil {
			result, err = t.translateWithCache(ctx, p, text, targetLang)
		} else {
			var r *TranslationResult
			if r, err = p.Translate(ctx, text, targetLang); err == nil {
				result = r.Translated
				RecordEngine(ctx, engineOf(p))
			}
		}
		if ctx.Err() != nil {
			return "", ctx.Err()
		}
		if err == nil && strings.TrimSpace(result) == "" && strings.TrimSpace(text) != "" {
			err = errors.New("AI returned an empty translation")
		}
		if err == nil {
			translationRest.ok(p)
			return result, nil
		}
		translationRest.failed(p, err)
		lastErr = err
	}
	return "", lastErr
}

// lookupChainCache returns the first saved translation in the chain's order.
func (t *DynamicTranslator) lookupChainCache(ctx context.Context, chain []*aiProvider, text, targetLang string) (string, bool, error) {
	for _, p := range chain {
		cached, engine, found, err := t.lookupCache(p, text, targetLang)
		if err != nil {
			return "", false, err
		}
		if found {
			RecordEngine(ctx, engine)
			return cached, true, nil
		}
	}
	return "", false, nil
}

// getChain returns the AI order when translation uses AI and two or more AIs are lined up.
func (t *DynamicTranslator) getChain() []*aiProvider {
	t.mu.RLock()
	if t.chainLoaded {
		chain := t.cachedChain
		t.mu.RUnlock()
		return chain
	}
	t.mu.RUnlock()
	providerType, _ := t.getProviderType()
	if providerType != ProviderAI {
		return nil
	}
	chain := t.factory.createAIChain()
	t.mu.Lock()
	t.cachedChain, t.chainLoaded = chain, true
	t.mu.Unlock()
	return chain
}
