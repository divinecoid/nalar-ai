package evalcmp

import (
	"math"
	"testing"
)

func run(total float64) []Run {
	return []Run{{Total: total, Dims: map[string]float64{"role": total / 10}}}
}

// aligned builds two models that agree closely and order tiers correctly.
func aligned() []Row {
	var rows []Row
	for _, task := range []string{"a", "b", "c"} {
		for tier, s := range []float64{20, 50, 75, 95} {
			rows = append(rows, Row{ID: task, Task: task, Tier: tier + 1, Strong: run(s), Fast: run(s + 1)})
		}
	}
	return rows
}

func TestComputeAndJudgePass(t *testing.T) {
	m := Compute(aligned())
	if m.N != 12 || m.SpearmanFastStrong < 0.99 || m.PairwiseFast != 1 || math.Abs(m.Bias-1) > 1e-9 || m.BandAgreement != 1 {
		t.Fatalf("%+v", m)
	}
	if !math.IsNaN(m.RepeatFast) {
		t.Fatal("single run => repeatability NaN")
	}
	checks, pass := Judge(m, DefaultThresholds())
	if !pass {
		t.Fatalf("expected pass: %+v", checks)
	}
	skipped := 0
	for _, c := range checks {
		if c.Skipped {
			skipped++
		}
	}
	if skipped != 1 {
		t.Fatalf("only repeatability should be skipped, got %d", skipped)
	}
}

func TestJudgeFailsOnLenientFastModel(t *testing.T) {
	rows := aligned()
	for i := range rows {
		rows[i].Fast = run(rows[i].Strong[0].Total + 15) // systematically +15
	}
	m := Compute(rows)
	if _, pass := Judge(m, DefaultThresholds()); pass || m.Bias < 14 {
		t.Fatalf("lenient fast model must fail on bias/MAE: %+v", m)
	}
}

func TestJudgeFailsWhenFastCannotRank(t *testing.T) {
	rows := aligned()
	for i := range rows {
		rows[i].Fast = run(60) // constant => no ranking ability
	}
	if _, pass := Judge(Compute(rows), DefaultThresholds()); pass {
		t.Fatal("constant scorer must fail")
	}
}

func TestSkipsRowsMissingAModel(t *testing.T) {
	rows := append(aligned(), Row{ID: "x", Task: "a", Tier: 1, Strong: run(10)})
	if m := Compute(rows); m.N != 12 {
		t.Fatalf("N=%d", m.N)
	}
	if m := Compute(nil); m.N != 0 {
		t.Fatal("empty must not panic")
	}
	if _, pass := Judge(Compute(nil), DefaultThresholds()); pass {
		t.Fatal("no data must not pass")
	}
}

func TestRepeatability(t *testing.T) {
	rows := aligned()
	rows[0].Fast = []Run{{Total: 40}, {Total: 50}}
	m := Compute(rows)
	if math.IsNaN(m.RepeatFast) || m.RepeatFast <= 0 {
		t.Fatalf("%v", m.RepeatFast)
	}
}
