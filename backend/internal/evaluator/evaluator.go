// Package evaluator scores prompts against the NALAR Framework (100-point rubric).
// This is a deterministic heuristic baseline. The LLM-based independent evaluator
// plugs in later behind the same Result contract.
package evaluator

import "strings"

type Dimension struct {
	Key      string `json:"key"`
	Score    int    `json:"score"`
	Max      int    `json:"max"`
	Feedback string `json:"feedback"`
}

type Result struct {
	Total       int         `json:"total"`
	Label       string      `json:"label"`
	Dimensions  []Dimension `json:"dimensions"`
	Missing     []string    `json:"missing"`
	Suggestions []string    `json:"suggestions"`
}

type rule struct {
	key      string
	max      int
	markers  []string // any marker found => full credit; also checks XML tag
	feedback string
}

var rules = []rule{
	{"role", 10, []string{"<role>", "you are", "sebagai", "peran"}, "Tentukan role dan keahlian AI."},
	{"context", 15, []string{"<context>", "context", "konteks", "latar", "audiens", "audience"}, "Tambahkan konteks dan audiens."},
	{"objective", 15, []string{"<objective>", "objective", "tujuan", "goal"}, "Nyatakan tujuan secara spesifik."},
	{"inputs", 10, []string{"<inputs>", "input", "data", "file"}, "Definisikan input/data yang tersedia."},
	{"constraints", 10, []string{"<constraints>", "constraint", "batasan", "jangan", "hanya", "must", "harus"}, "Tentukan batasan dan scope."},
	{"execution", 15, []string{"<instructions>", "langkah", "step", "1.", "workflow"}, "Berikan langkah kerja."},
	{"output", 10, []string{"<output_format>", "format", "output", "tabel", "table", "json"}, "Spesifikasikan format output."},
	{"validation", 10, []string{"<validation>", "validasi", "verify", "pastikan", "kriteria"}, "Tambahkan kriteria validasi."},
	{"safety", 5, []string{"<error_handling>", "jika tidak", "if unclear", "error", "klarifikasi", "asumsi"}, "Tentukan penanganan kasus tak terduga."},
}

func Evaluate(prompt string) Result {
	p := strings.ToLower(prompt)
	res := Result{}
	for _, r := range rules {
		hit := false
		for _, m := range r.markers {
			if strings.Contains(p, m) {
				hit = true
				break
			}
		}
		d := Dimension{Key: r.key, Max: r.max}
		if hit {
			d.Score, d.Feedback = r.max, "OK"
		} else {
			res.Missing = append(res.Missing, r.key)
			res.Suggestions = append(res.Suggestions, r.feedback)
			d.Feedback = r.feedback
		}
		res.Total += d.Score
		res.Dimensions = append(res.Dimensions, d)
	}
	// Very short prompts cannot be enterprise ready regardless of keyword hits.
	if len([]rune(strings.TrimSpace(prompt))) < 80 && res.Total > 40 {
		res.Total = 40
		res.Suggestions = append(res.Suggestions, "Prompt terlalu singkat; tambahkan detail.")
	}
	res.Label = Label(res.Total)
	return res
}

// Normalize makes an externally produced result (e.g. from an LLM) trustworthy:
// it keeps only known rubric dimensions, clamps each score to [0,max], fills
// missing dimensions with 0, and recomputes the total and label. The LLM's own
// claimed total is never trusted.
func Normalize(in Result) Result {
	byKey := map[string]Dimension{}
	for _, d := range in.Dimensions {
		byKey[d.Key] = d
	}
	out := Result{Missing: in.Missing, Suggestions: in.Suggestions}
	for _, r := range rules {
		d := byKey[r.key]
		d.Key, d.Max = r.key, r.max
		if d.Score < 0 {
			d.Score = 0
		}
		if d.Score > r.max {
			d.Score = r.max
		}
		out.Total += d.Score
		out.Dimensions = append(out.Dimensions, d)
	}
	out.Label = Label(out.Total)
	return out
}

func Label(total int) string {
	switch {
	case total >= 90:
		return "enterprise_ready"
	case total >= 75:
		return "good"
	case total >= 50:
		return "needs_work"
	default:
		return "weak"
	}
}
