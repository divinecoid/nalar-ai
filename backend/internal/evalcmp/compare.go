package evalcmp

import (
	"fmt"
	"math"
	"sort"

	"nalar-ai/backend/internal/evaluator"
)

// Run is one evaluator response for one prompt.
type Run struct {
	Total float64
	Dims  map[string]float64
}

// Row holds every successful run of both models for one golden prompt.
type Row struct {
	ID, Task string
	Tier     int
	Strong   []Run
	Fast     []Run
}

type Metrics struct {
	N                  int // prompts with at least one successful run for BOTH models
	SpearmanFastStrong float64
	SpearmanStrongTier float64
	SpearmanFastTier   float64
	MAE                float64 // mean |fast - strong| in score points
	Bias               float64 // mean (fast - strong); positive = fast model is more lenient
	BandAgreement      float64 // share of prompts where both land in the same quality band
	PairwiseStrong     float64 // ordering accuracy vs the author's tier ordering, within each task
	PairwiseFast       float64
	RepeatStrong       float64 // mean |run1-run2| per prompt (NaN when only one run)
	RepeatFast         float64
	PerDimMAE          map[string]float64
}

func meanTotal(rs []Run) float64 {
	var s float64
	for _, r := range rs {
		s += r.Total
	}
	return s / float64(len(rs))
}

func meanDim(rs []Run, k string) float64 {
	var s float64
	for _, r := range rs {
		s += r.Dims[k]
	}
	return s / float64(len(rs))
}

// repeat: average, over prompts with >=2 runs, of the mean absolute pairwise difference between runs.
func repeat(rows []Row, pick func(Row) []Run) float64 {
	var sum float64
	var n int
	for _, r := range rows {
		rs := pick(r)
		if len(rs) < 2 {
			continue
		}
		var d float64
		var pairs int
		for i := range rs {
			for j := i + 1; j < len(rs); j++ {
				d += math.Abs(rs[i].Total - rs[j].Total)
				pairs++
			}
		}
		sum += d / float64(pairs)
		n++
	}
	if n == 0 {
		return math.NaN()
	}
	return sum / float64(n)
}

// Compute derives all metrics; rows lacking runs for either model are skipped.
func Compute(all []Row) Metrics {
	var rows []Row
	for _, r := range all {
		if len(r.Strong) > 0 && len(r.Fast) > 0 {
			rows = append(rows, r)
		}
	}
	m := Metrics{N: len(rows), PerDimMAE: map[string]float64{}}
	if len(rows) == 0 {
		return m
	}
	strong, fast := make([]float64, len(rows)), make([]float64, len(rows))
	tier, group := make([]float64, len(rows)), make([]string, len(rows))
	tierInt := make([]int, len(rows))
	same := 0
	for i, r := range rows {
		strong[i], fast[i] = meanTotal(r.Strong), meanTotal(r.Fast)
		tier[i], tierInt[i], group[i] = float64(r.Tier), r.Tier, r.Task
		if evaluator.Label(int(math.Round(strong[i]))) == evaluator.Label(int(math.Round(fast[i]))) {
			same++
		}
	}
	m.SpearmanFastStrong = Spearman(fast, strong)
	m.SpearmanStrongTier = Spearman(strong, tier)
	m.SpearmanFastTier = Spearman(fast, tier)
	m.MAE, m.Bias = MAE(fast, strong), Bias(fast, strong)
	m.BandAgreement = float64(same) / float64(len(rows))
	m.PairwiseStrong = PairwiseAccuracy(strong, tierInt, group)
	m.PairwiseFast = PairwiseAccuracy(fast, tierInt, group)
	m.RepeatStrong = repeat(rows, func(r Row) []Run { return r.Strong })
	m.RepeatFast = repeat(rows, func(r Row) []Run { return r.Fast })

	keys := map[string]bool{}
	for _, r := range rows {
		for _, run := range append(append([]Run{}, r.Strong...), r.Fast...) {
			for k := range run.Dims {
				keys[k] = true
			}
		}
	}
	for k := range keys {
		var s float64
		for _, r := range rows {
			s += math.Abs(meanDim(r.Fast, k) - meanDim(r.Strong, k))
		}
		m.PerDimMAE[k] = s / float64(len(rows))
	}
	return m
}

// Thresholds are starting heuristics, not validated standards. Tune them to your risk tolerance.
type Thresholds struct {
	MinSpearmanFS   float64 // fast vs strong rank agreement
	MinBandAgree    float64
	MaxAbsBias      float64
	MaxMAE          float64
	MinPairwiseFast float64 // fast model must order tiers correctly...
	MaxPairwiseDrop float64 // ...and not be much worse than the strong model
	MaxRepeat       float64 // run-to-run noise of the fast model, in points
}

func DefaultThresholds() Thresholds {
	return Thresholds{MinSpearmanFS: 0.85, MinBandAgree: 0.70, MaxAbsBias: 5, MaxMAE: 8, MinPairwiseFast: 0.90, MaxPairwiseDrop: 0.05, MaxRepeat: 6}
}

type Check struct {
	Name      string
	Value     float64
	Threshold string
	Pass      bool
	Skipped   bool // metric unavailable (e.g. only one run for repeatability)
}

// Judge turns metrics into pass/fail checks. Overall pass requires every non-skipped check to pass
// and at least one comparable prompt.
func Judge(m Metrics, th Thresholds) ([]Check, bool) {
	ge := func(name string, v, min float64) Check {
		return Check{Name: name, Value: v, Threshold: fmt.Sprintf("≥ %.2f", min), Pass: !math.IsNaN(v) && v >= min}
	}
	le := func(name string, v, max float64) Check {
		c := Check{Name: name, Value: v, Threshold: fmt.Sprintf("≤ %.2f", max), Pass: !math.IsNaN(v) && v <= max}
		if math.IsNaN(v) {
			c.Skipped, c.Pass = true, true
		}
		return c
	}
	checks := []Check{
		ge("Korelasi peringkat fast vs strong (Spearman)", m.SpearmanFastStrong, th.MinSpearmanFS),
		ge("Kesamaan band mutu (fast = strong)", m.BandAgreement, th.MinBandAgree),
		le("Selisih absolut rata-rata, MAE (poin)", m.MAE, th.MaxMAE),
		le("Bias absolut fast − strong (poin)", math.Abs(m.Bias), th.MaxAbsBias),
		ge("Urutan tier benar (fast)", m.PairwiseFast, th.MinPairwiseFast),
		le("Penurunan urutan tier vs strong", m.PairwiseStrong-m.PairwiseFast, th.MaxPairwiseDrop),
		le("Noise antar-run fast (poin)", m.RepeatFast, th.MaxRepeat),
	}
	pass := m.N > 0
	for _, c := range checks {
		if !c.Pass {
			pass = false
		}
	}
	return checks, pass
}

type Gap struct {
	ID           string
	Tier         int
	Strong, Fast float64
}

// BiggestGaps lists the prompts where the two models disagree most.
func BiggestGaps(rows []Row, n int) []Gap {
	var g []Gap
	for _, r := range rows {
		if len(r.Strong) == 0 || len(r.Fast) == 0 {
			continue
		}
		g = append(g, Gap{r.ID, r.Tier, meanTotal(r.Strong), meanTotal(r.Fast)})
	}
	sort.Slice(g, func(i, j int) bool { return math.Abs(g[i].Fast-g[i].Strong) > math.Abs(g[j].Fast-g[j].Strong) })
	if len(g) > n {
		g = g[:n]
	}
	return g
}
