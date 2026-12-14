package ai

import "regexp"

// todoku: 新しいモデルは、温度などの「サンプリングの設定」や max_tokens を受け付けず、
// 送ると400で失敗する。本家1.4.2はこれを送るので、該当するモデルでは外す。
// （2026年12月の翻訳の比べ試験で使う Claude Haiku 5.5・GPT-6 Luna に合わせた）

// Claude：5世代以降（claude-haiku-5-5 など）と、Opus 4.7以降
var newClaudeModel = regexp.MustCompile(`^claude-(?:(?:opus|sonnet|haiku|fable)-(?:[5-9]|\d{2,})|opus-4-[7-9])`)

// OpenAI（直接つなぐときだけ。OpenRouter経由の "openai/..." は OpenRouter 側でそろえる）：
// GPT-5以降と o シリーズ
var newOpenAIModel = regexp.MustCompile(`^(?:gpt-(?:[5-9]|\d{2,})|o\d)`)

func rejectsSamplingParams(model string) bool { return newClaudeModel.MatchString(model) }

func openAIReasoningStyle(model string) bool { return newOpenAIModel.MatchString(model) }
