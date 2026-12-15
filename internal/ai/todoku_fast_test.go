package ai

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
)

func TestTodokuFastFallsBackToAcceptedEffort(t *testing.T) {
	var mu sync.Mutex
	var seen []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var body map[string]interface{}
		_ = json.NewDecoder(r.Body).Decode(&body)
		effort, _ := body["reasoning_effort"].(string)
		mu.Lock()
		seen = append(seen, effort)
		mu.Unlock()
		if effort == "none" {
			w.WriteHeader(http.StatusBadRequest)
			_, _ = w.Write([]byte(`{"error":{"message":"unsupported value: none"}}`))
			return
		}
		_, _ = w.Write([]byte(`{"choices":[{"message":{"content":"ok"}}]}`))
	}))
	defer srv.Close()
	fastChoice.Delete("openai|gpt-6-test")
	c := NewClient(ClientConfig{APIKey: "k", Endpoint: srv.URL + "/v1/chat/completions", Model: "gpt-6-test"})
	for i := 0; i < 2; i++ {
		res, err := c.RequestWithConfigContext(context.Background(), RequestConfig{UserPrompt: "x", Fast: true})
		if err != nil || res.Content != "ok" {
			t.Fatalf("request %d: %v %v", i, res, err)
		}
	}
	// 1回目：none（400）→ minimal（OK）。2回目は覚えた minimal から
	want := []string{"none", "minimal", "minimal"}
	if len(seen) != len(want) {
		t.Fatalf("seen %v", seen)
	}
	for i := range want {
		if seen[i] != want[i] {
			t.Fatalf("seen %v", seen)
		}
	}
}

func TestTodokuFastVariants(t *testing.T) {
	if v := fastVariants("gemini", "gemini-3.5-flash-lite"); len(v) != 3 || v[0].thinking["thinkingLevel"] != "minimal" {
		t.Fatalf("gemini 3.5: %v", v)
	}
	if v := fastVariants("gemini", "gemini-2.5-flash"); len(v) != 2 || v[0].thinking["thinkingBudget"] != 0 {
		t.Fatalf("gemini 2.5: %v", v)
	}
	if v := fastVariants("openai", "gpt-4o-mini"); v != nil {
		t.Fatalf("old openai models get nothing: %v", v)
	}
	if v := fastVariants("openai", "openai/gpt-6-luna"); v != nil {
		t.Fatalf("openrouter untouched: %v", v)
	}
	if v := fastVariants("anthropic", "claude-haiku-5-5"); v != nil {
		t.Fatalf("anthropic untouched: %v", v)
	}
}
