package pricing

import (
	"math"
	"testing"
)

func TestCost(t *testing.T) {
	c, ok := CostUSD("claude-sonnet-5-5", 3000, 2250)
	if !ok || math.Abs(c-0.0285) > 1e-9 {
		t.Fatalf("got %v %v", c, ok)
	}
}

func TestPrefixAndUnknown(t *testing.T) {
	if _, ok := Lookup("claude-haiku-5-5-20261001"); !ok {
		t.Fatal("dated id should match prefix")
	}
	if _, ok := CostUSD("gpt-x", 1, 1); ok {
		t.Fatal("unknown model must not be priced")
	}
}

func TestOverride(t *testing.T) {
	Override(map[string]Price{"custom-model": {In: 1, Out: 1}})
	if c, ok := CostUSD("custom-model", 1_000_000, 1_000_000); !ok || c != 2 {
		t.Fatalf("%v %v", c, ok)
	}
}
