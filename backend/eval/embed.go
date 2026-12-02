// Package eval embeds the golden set used to validate evaluator models.
package eval

import (
	_ "embed"
	"encoding/json"
	"fmt"
)

//go:embed golden.json
var goldenJSON []byte

type Item struct {
	ID     string `json:"id"`
	Task   string `json:"task"`
	Lang   string `json:"lang"`
	Tier   int    `json:"tier"` // 1 (vague) .. 4 (fully structured): the author's reference ordering
	Prompt string `json:"prompt"`
}

type Set struct {
	Description string `json:"description"`
	Version     int    `json:"version"`
	Items       []Item `json:"items"`
}

// Parse decodes and validates a golden set (embedded default when data is nil).
func Parse(data []byte) (*Set, error) {
	if data == nil {
		data = goldenJSON
	}
	var s Set
	if err := json.Unmarshal(data, &s); err != nil {
		return nil, fmt.Errorf("golden set tidak valid: %w", err)
	}
	seen := map[string]bool{}
	for _, it := range s.Items {
		if it.ID == "" || it.Prompt == "" || it.Tier < 1 || it.Tier > 4 || seen[it.ID] {
			return nil, fmt.Errorf("item golden set tidak valid atau duplikat: %q", it.ID)
		}
		seen[it.ID] = true
	}
	if len(s.Items) < 8 {
		return nil, fmt.Errorf("golden set terlalu kecil (%d item)", len(s.Items))
	}
	return &s, nil
}
