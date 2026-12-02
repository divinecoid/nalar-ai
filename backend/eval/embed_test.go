package eval

import "testing"

func TestEmbeddedGoldenSetIsValidAndBalanced(t *testing.T) {
	s, err := Parse(nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(s.Items) != 32 {
		t.Fatalf("items=%d", len(s.Items))
	}
	perTask := map[string]map[int]bool{}
	for _, it := range s.Items {
		if perTask[it.Task] == nil {
			perTask[it.Task] = map[int]bool{}
		}
		perTask[it.Task][it.Tier] = true
	}
	for task, tiers := range perTask {
		if len(tiers) != 4 {
			t.Errorf("task %s has tiers %v, want 4 distinct", task, tiers)
		}
	}
	// Prompt length must grow with tier within each task (sanity check on the author's reference ordering).
	byTask := map[string][4]int{}
	for _, it := range s.Items {
		a := byTask[it.Task]
		a[it.Tier-1] = len(it.Prompt)
		byTask[it.Task] = a
	}
	for task, l := range byTask {
		if !(l[0] < l[1] && l[1] < l[2] && l[2] < l[3]) {
			t.Errorf("task %s lengths not increasing with tier: %v", task, l)
		}
	}
}

func TestParseRejectsBad(t *testing.T) {
	for _, bad := range []string{`{`, `{"items":[]}`, `{"items":[{"id":"a","tier":9,"prompt":"x"}]}`} {
		if _, err := Parse([]byte(bad)); err == nil {
			t.Errorf("accepted %q", bad)
		}
	}
}
