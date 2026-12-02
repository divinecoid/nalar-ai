// Package evalcmp compares two evaluator models on the golden set: does the cheap model
// rank, band and score prompts like the strong one? Pure functions, no I/O.
package evalcmp

import (
	"math"
	"sort"
)

// Ranks returns average ranks (1-based), assigning ties the mean of their positions.
func Ranks(x []float64) []float64 {
	idx := make([]int, len(x))
	for i := range idx {
		idx[i] = i
	}
	sort.SliceStable(idx, func(a, b int) bool { return x[idx[a]] < x[idx[b]] })
	r := make([]float64, len(x))
	for i := 0; i < len(idx); {
		j := i
		for j+1 < len(idx) && x[idx[j+1]] == x[idx[i]] {
			j++
		}
		avg := float64(i+j)/2 + 1
		for k := i; k <= j; k++ {
			r[idx[k]] = avg
		}
		i = j + 1
	}
	return r
}

// Pearson correlation; returns NaN when either series has zero variance.
func Pearson(x, y []float64) float64 {
	n := float64(len(x))
	if len(x) != len(y) || len(x) < 2 {
		return math.NaN()
	}
	var sx, sy float64
	for i := range x {
		sx += x[i]
		sy += y[i]
	}
	mx, my := sx/n, sy/n
	var num, dx, dy float64
	for i := range x {
		num += (x[i] - mx) * (y[i] - my)
		dx += (x[i] - mx) * (x[i] - mx)
		dy += (y[i] - my) * (y[i] - my)
	}
	if dx == 0 || dy == 0 {
		return math.NaN()
	}
	return num / math.Sqrt(dx*dy)
}

// Spearman rank correlation (Pearson on average ranks; handles ties).
func Spearman(x, y []float64) float64 { return Pearson(Ranks(x), Ranks(y)) }

// MAE is the mean absolute difference.
func MAE(a, b []float64) float64 {
	if len(a) != len(b) || len(a) == 0 {
		return math.NaN()
	}
	var s float64
	for i := range a {
		s += math.Abs(a[i] - b[i])
	}
	return s / float64(len(a))
}

// Bias is mean(a-b): positive means a scores higher than b on average.
func Bias(a, b []float64) float64 {
	if len(a) != len(b) || len(a) == 0 {
		return math.NaN()
	}
	var s float64
	for i := range a {
		s += a[i] - b[i]
	}
	return s / float64(len(a))
}

// PairwiseAccuracy: among pairs with different reference tiers, the share where the higher tier
// got the higher score. Ties count as half. groups restricts pairs to the same group (same task).
func PairwiseAccuracy(score []float64, tier []int, group []string) float64 {
	var good, total float64
	for i := range score {
		for j := i + 1; j < len(score); j++ {
			if group[i] != group[j] || tier[i] == tier[j] {
				continue
			}
			hi, lo := i, j
			if tier[j] > tier[i] {
				hi, lo = j, i
			}
			total++
			switch {
			case score[hi] > score[lo]:
				good++
			case score[hi] == score[lo]:
				good += 0.5
			}
		}
	}
	if total == 0 {
		return math.NaN()
	}
	return good / total
}
