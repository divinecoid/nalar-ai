package pipeline

import (
	"context"

	"nalar-ai/backend/internal/ai"
	"nalar-ai/backend/internal/evaluator"
)

// EvaluatePrompt scores a prompt with the exact independent-evaluator instructions the pipeline uses.
// Exported so evaluator models can be compared offline (see cmd/evalcmp) without running the full pipeline.
func EvaluatePrompt(ctx context.Context, llm ai.LLM, prompt string) (evaluator.Result, ai.Completion, error) {
	c, err := llm.Complete(ctx, sysEvaluate, wrap(prompt), 1500)
	if err != nil {
		return evaluator.Result{}, c, err
	}
	res, err := ParseEvaluation(c.Text)
	return res, c, err
}

// ParseEvaluation extracts and normalizes an evaluator response (clamps scores, recomputes the total).
func ParseEvaluation(text string) (evaluator.Result, error) {
	var ev evaluator.Result
	if err := ExtractJSON(text, &ev); err != nil {
		return ev, err
	}
	return evaluator.Normalize(ev), nil
}
