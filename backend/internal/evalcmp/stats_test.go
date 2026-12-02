package evalcmp

import (
	"math"
	"testing"
)

func near(a, b float64) bool { return math.Abs(a-b) < 1e-9 }

func TestRanksWithTies(t *testing.T) {
	r := Ranks([]float64{10, 20, 20, 30})
	want := []float64{1, 2.5, 2.5, 4}
	for i := range want {
		if r[i] != want[i] {
			t.Fatalf("%v", r)
		}
	}
}

func TestSpearman(t *testing.T) {
	if s := Spearman([]float64{1, 2, 3, 4}, []float64{10, 20, 30, 400}); !near(s, 1) {
		t.Fatalf("monotonic => 1, got %v", s)
	}
	if s := Spearman([]float64{1, 2, 3, 4}, []float64{4, 3, 2, 1}); !near(s, -1) {
		t.Fatalf("reversed => -1, got %v", s)
	}
	if s := Spearman([]float64{1, 1, 1}, []float64{1, 2, 3}); !math.IsNaN(s) {
		t.Fatalf("constant series must be NaN, got %v", s)
	}
}

func TestMAEBias(t *testing.T) {
	a, b := []float64{80, 90}, []float64{70, 95}
	if !near(MAE(a, b), 7.5) || !near(Bias(a, b), 2.5) {
		t.Fatalf("%v %v", MAE(a, b), Bias(a, b))
	}
}

func TestPairwiseAccuracy(t *testing.T) {
	score := []float64{10, 50, 90, 20, 15, 80}
	tier := []int{1, 2, 3, 1, 2, 3}
	group := []string{"a", "a", "a", "b", "b", "b"}
	// task a perfectly ordered (3/3). task b: tier1=20 > tier2=15 is wrong; tier3 beats both -> 2/3
	if got := PairwiseAccuracy(score, tier, group); !near(got, 5.0/6.0) {
		t.Fatalf("got %v", got)
	}
	// pairs across groups are ignored
	if !math.IsNaN(PairwiseAccuracy([]float64{1, 2}, []int{1, 2}, []string{"a", "b"})) {
		t.Fatal("cross-group pairs must be ignored")
	}
}
