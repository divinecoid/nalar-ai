// Package pricing converts token usage into USD cost. Prices are per 1 million tokens.
// Unknown models return ok=false: we never guess a price (cost stays NULL and is flagged).
package pricing

import (
	"sort"
	"strings"
	"sync"
)

// Version identifies the price table stored with each usage event, so old events can be re-priced.
// Bump it whenever the defaults change. Rates come from provider pricing pages.
const Version = "2026-12-02.1"

type Price struct{ In, Out float64 }

var (
	mu    sync.RWMutex
	table = map[string]Price{
		"claude-sonnet-5-5": {In: 2, Out: 10},
		"claude-haiku-5-5":  {In: 0.10, Out: 0.50}, // prompts <= 100K tokens
		"claude-opus-5-5":   {In: 4, Out: 20},
		"gpt-4o-mini":       {In: 0.15, Out: 0.60},
	}
)

// Override replaces or adds prices (e.g. from NALAR_PRICING_JSON) at startup.
func Override(m map[string]Price) {
	mu.Lock()
	defer mu.Unlock()
	for k, v := range m {
		table[k] = v
	}
}

// Lookup matches an exact id or the longest known prefix (ids may carry a date suffix).
func Lookup(model string) (Price, bool) {
	mu.RLock()
	defer mu.RUnlock()
	if p, ok := table[model]; ok {
		return p, true
	}
	keys := make([]string, 0, len(table))
	for k := range table {
		keys = append(keys, k)
	}
	sort.Slice(keys, func(i, j int) bool { return len(keys[i]) > len(keys[j]) })
	for _, k := range keys {
		if strings.HasPrefix(model, k) {
			return table[k], true
		}
	}
	return Price{}, false
}

func CostUSD(model string, in, out int) (float64, bool) {
	p, ok := Lookup(model)
	if !ok {
		return 0, false
	}
	return (float64(in)*p.In + float64(out)*p.Out) / 1_000_000, true
}
