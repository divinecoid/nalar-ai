package prompt

import (
	"context"
	"crypto/rand"
	"fmt"
	"log"
	"time"

	"nalar-ai/backend/internal/pipeline"
	"nalar-ai/backend/internal/pricing"
	"nalar-ai/backend/internal/store"
)

// Service runs the improve pipeline with the organization's own key, records history,
// and meters every LLM call. Shared by the REST handler and the MCP server.
type Service struct {
	Keys    Resolver
	Store   *store.Store // optional; nil disables history and metering
	Channel string       // "web" (default) or "mcp"
	Source  string       // who pays the provider: "byok" (default) or "managed"
}

// UsageSummary is what one improve consumed. CostUSD is nil when any call used an unpriced model.
type UsageSummary struct {
	InputTokens  int      `json:"input_tokens"`
	OutputTokens int      `json:"output_tokens"`
	Calls        int      `json:"calls"`
	CostUSD      *float64 `json:"cost_usd"`
}

type Output struct {
	ID     string // history id; empty if persistence failed
	Result *pipeline.Result
	Usage  UsageSummary
}

// Improve returns aikeys.ErrNoKey / ai.ErrUnauthorized unchanged so callers can map them.
func (s Service) Improve(ctx context.Context, orgID, userID, raw string) (*Output, error) {
	improver, err := s.Keys.ImproverFor(ctx, orgID)
	if err != nil {
		return nil, err
	}
	ictx, cancel := context.WithTimeout(ctx, 3*time.Minute)
	defer cancel()
	res, err := improver.Improve(ictx, raw)
	requestID := newUUID()

	if err != nil {
		// Tokens were consumed even though the improve failed: still meter them.
		s.recordUsage(orgID, userID, requestID, nil, res, false)
		return nil, err
	}
	out := &Output{Result: res, Usage: summarize(res.Calls)}
	if s.Store == nil {
		return out, nil
	}
	// A storage failure must not lose the user's result.
	var promptID *string
	ws, err := s.Store.DefaultWorkspace(ctx, orgID)
	if err == nil {
		out.ID, err = s.Store.SavePrompt(ctx, orgID, userID, ws, store.PromptRecord{
			Original: res.Original, Improved: res.Improved, Provider: res.Provider, Iterations: res.Iterations,
			Analysis: res.Analysis, Before: res.Before, After: res.After,
			BeforeTotal: res.Before.Total, AfterTotal: res.After.Total,
		})
	}
	if err != nil {
		log.Printf("save history failed: %v", err)
	}
	if out.ID != "" {
		promptID = &out.ID
	}
	s.recordUsage(orgID, userID, requestID, promptID, res, true)
	return out, nil
}

func summarize(calls []pipeline.Call) UsageSummary {
	u := UsageSummary{Calls: len(calls)}
	cost, priced := 0.0, true
	for _, c := range calls {
		u.InputTokens += c.InputTokens
		u.OutputTokens += c.OutputTokens
		if v, ok := pricing.CostUSD(c.Model, c.InputTokens, c.OutputTokens); ok {
			cost += v
		} else {
			priced = false
		}
	}
	if priced && len(calls) > 0 {
		u.CostUSD = &cost
	}
	return u
}

func (s Service) recordUsage(orgID, userID, requestID string, promptID *string, res *pipeline.Result, ok bool) {
	if s.Store == nil || res == nil || len(res.Calls) == 0 {
		return
	}
	channel, source := s.Channel, s.Source
	if channel == "" {
		channel = "web"
	}
	if source == "" {
		source = "byok"
	}
	events := make([]store.UsageEvent, 0, len(res.Calls))
	for _, c := range res.Calls {
		e := store.UsageEvent{
			OrgID: orgID, UserID: userID, RequestID: requestID, PromptID: promptID,
			Source: source, Channel: channel, Stage: c.Stage, Model: c.Model,
			InputTokens: c.InputTokens, OutputTokens: c.OutputTokens, PriceVersion: pricing.Version, Succeeded: ok,
		}
		if v, priced := pricing.CostUSD(c.Model, c.InputTokens, c.OutputTokens); priced {
			e.CostUSD = &v
		}
		events = append(events, e)
	}
	// Detached context: the request context may already be cancelled or timed out.
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := s.Store.SaveUsage(ctx, events); err != nil {
		log.Printf("save usage failed (org=%s request=%s): %v", orgID, requestID, err)
	}
}

func newUUID() string {
	b := make([]byte, 16)
	_, _ = rand.Read(b)
	b[6] = (b[6] & 0x0f) | 0x40 // v4
	b[8] = (b[8] & 0x3f) | 0x80
	return fmt.Sprintf("%x-%x-%x-%x-%x", b[0:4], b[4:6], b[6:8], b[8:10], b[10:])
}
