package ai

import (
	"context"
	"log"
	"regexp"
	"strconv"
	"strings"
	"sync"
)

// todoku: 翻訳のように「考える」必要がほとんど無い依頼を速くする。
// GPT-5以降（OpenAIに直接つなぐとき）とGemini 2.5以降は、指定しないと毎回考えてから答えるため遅い。
// 考える量を最小にする指定を送り、そのモデルが受け付けない（400）ときは、次の指定に変えて送り直す。
// 最後は何も指定しない（本家と同じ）。通った指定はモデルごとに覚えておき、次からはそれを使う。

type fastVariant struct {
	effort   string
	thinking map[string]interface{}
}

var (
	fastChoice  sync.Map // provider|model -> int（通った指定の番号）
	geminiMajor = regexp.MustCompile(`gemini-(\d+)(?:\.(\d+))?`)
)

func fastVariants(provider, model string) []fastVariant {
	switch provider {
	case "openai":
		if openAIReasoningStyle(model) {
			return []fastVariant{{effort: "none"}, {effort: "minimal"}, {effort: "low"}, {}}
		}
	case "gemini":
		level := fastVariant{thinking: map[string]interface{}{"thinkingLevel": "minimal"}}
		budget := fastVariant{thinking: map[string]interface{}{"thinkingBudget": 0}}
		if m := geminiMajor.FindStringSubmatch(model); m != nil {
			major, _ := strconv.Atoi(m[1])
			if major >= 3 {
				return []fastVariant{level, budget, {}}
			}
			if major == 2 && m[2] == "5" {
				return []fastVariant{budget, {}}
			}
			return nil
		}
		// gemini-flash-lite-latest など、番号の無い名前
		if strings.Contains(model, "gemini") {
			return []fastVariant{level, budget, {}}
		}
	}
	return nil
}

func isBadRequest(err error) bool {
	return err != nil && strings.Contains(err.Error(), "AI API HTTP 400")
}

func (c *Client) requestFast(ctx context.Context, config RequestConfig) (ResponseResult, error) {
	config.Fast = false
	model := config.Model
	if model == "" {
		model = c.config.Model
	}
	provider := DetectAPIProvider(c.config.Endpoint)
	variants := fastVariants(provider, model)
	if len(variants) == 0 || config.ReasoningEffort != "" || config.ThinkingConfig != nil {
		return c.RequestWithConfigContext(ctx, config)
	}
	key := provider + "|" + model
	start := 0
	if v, ok := fastChoice.Load(key); ok {
		start = v.(int)
	}
	var lastErr error
	for i := start; i < len(variants); i++ {
		attempt := config
		attempt.ReasoningEffort = variants[i].effort
		attempt.ThinkingConfig = variants[i].thinking
		result, err := c.RequestWithConfigContext(ctx, attempt)
		if err == nil {
			if _, known := fastChoice.Load(key); !known {
				log.Printf("todoku: 速い翻訳の指定 %s → reasoning_effort=%q thinking=%v", key, variants[i].effort, variants[i].thinking)
			}
			fastChoice.Store(key, i)
			return result, nil
		}
		lastErr = err
		if !isBadRequest(err) || ctx.Err() != nil {
			return result, err
		}
	}
	return ResponseResult{}, lastErr
}
