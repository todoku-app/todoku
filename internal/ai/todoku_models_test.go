package ai

import "testing"

func TestTodokuNewModelsDropUnsupportedParams(t *testing.T) {
	cfg := RequestConfig{Model: "claude-haiku-5-5", UserPrompt: "x", Temperature: 0.2, MaxTokens: 100}
	req, err := (&AnthropicHandler{}).BuildRequest(cfg)
	if err != nil || req["temperature"] != nil {
		t.Fatalf("haiku 5.5 should not get temperature: %v %v", req, err)
	}
	cfg.Model = "claude-haiku-4-5"
	req, _ = (&AnthropicHandler{}).BuildRequest(cfg)
	if req["temperature"] == nil {
		t.Fatal("haiku 4.5 keeps temperature")
	}
	o := RequestConfig{Model: "gpt-6-luna", UserPrompt: "x", Temperature: 0.2, MaxTokens: 100}
	r2, _ := NewOpenAIHandler().BuildRequest(o)
	if r2["temperature"] != nil || r2["max_tokens"] != nil || r2["max_completion_tokens"] != 100 {
		t.Fatalf("gpt-6-luna: %v", r2)
	}
	o.Model = "openai/gpt-6-luna" // OpenRouter経由はそのまま
	r3, _ := NewOpenAIHandler().BuildRequest(o)
	if r3["temperature"] == nil || r3["max_tokens"] != 100 {
		t.Fatalf("openrouter: %v", r3)
	}
	o.Model = "gemma-3"
	r4, _ := NewOpenAIHandler().BuildRequest(o)
	if r4["temperature"] == nil {
		t.Fatalf("other models keep temperature: %v", r4)
	}
}
