// Package ai holds LLM access. Anthropic is the primary implementation;
// the pipeline depends only on the LLM interface so other providers can be added.
package ai

import (
	"context"
	"fmt"
	"strings"
)

// Usage is the token accounting reported by the provider for one call.
type Usage struct{ InputTokens, OutputTokens int }

// Completion is one model response plus its metering data.
type Completion struct {
	Text  string
	Model string // model id actually used, as reported by the provider
	Usage Usage
}

// LLM is a minimal text-completion abstraction.
type LLM interface {
	Complete(ctx context.Context, system, user string, maxTokens int) (Completion, error)
	Name() string
}

// Skeleton builds a structured placeholder prompt without calling any LLM.
// Used by the offline mock improver when no API key is configured.
func Skeleton(raw string) (string, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return "", fmt.Errorf("prompt kosong")
	}
	return fmt.Sprintf(`<role>Pakar di bidang yang relevan dengan permintaan ini</role>
<context>[Lengkapi: latar belakang, audiens, situasi]</context>
<objective>%s</objective>
<inputs>[Lengkapi: data/file/informasi yang tersedia]</inputs>
<constraints>[Lengkapi: batasan, bahasa, scope, hal yang dilarang]</constraints>
<instructions>
1. Analisis permintaan dan identifikasi informasi yang kurang.
2. Ajukan klarifikasi bila ada ambiguitas.
3. Kerjakan secara bertahap.
</instructions>
<output_format>[Lengkapi: format, struktur, panjang hasil]</output_format>
<validation>Pastikan hasil sesuai tujuan dan batasan sebelum diserahkan.</validation>
<error_handling>Jika informasi tidak cukup, minta klarifikasi dan nyatakan asumsi.</error_handling>`, raw), nil
}
