package evalcmp

import (
	"strings"
	"testing"
	"time"
)

func input(rows []Row) ReportInput {
	m := Compute(rows)
	checks, pass := Judge(m, DefaultThresholds())
	return ReportInput{StrongModel: "strong", FastModel: "fast", Runs: 1, GoldenVersion: 1, Rows: rows,
		Metrics: m, Checks: checks, Pass: pass, Thresholds: DefaultThresholds(), At: time.Now()}
}

func TestMarkdownTablesAreWellFormed(t *testing.T) {
	md := Markdown(input(aligned()))
	if !strings.Contains(md, "LOLOS") {
		t.Fatal("expected pass verdict")
	}
	// Every table row in the checks table must have exactly 4 cells (5 pipes) — a stray '|' in a name breaks it.
	in, seen := false, 0
	for _, l := range strings.Split(md, "\n") {
		if strings.HasPrefix(l, "| Pemeriksaan") {
			in = true
			continue
		}
		if in && strings.HasPrefix(l, "|---") {
			continue
		}
		if in && strings.HasPrefix(l, "|") {
			if strings.Count(l, "|") != 5 {
				t.Fatalf("malformed row: %q", l)
			}
			seen++
			continue
		}
		in = false
	}
	if seen != 7 {
		t.Fatalf("rows=%d", seen)
	}
}

func TestMarkdownFailAndNoData(t *testing.T) {
	rows := aligned()
	for i := range rows {
		rows[i].Fast = run(rows[i].Strong[0].Total + 20)
	}
	md := Markdown(input(rows))
	if !strings.Contains(md, "TIDAK LAYAK") || !strings.Contains(md, "lebih longgar") {
		t.Fatalf("fail report missing verdict/bias advice:\n%s", md)
	}
	if !strings.Contains(Markdown(input(nil)), "TIDAK ADA DATA") {
		t.Fatal("empty input must say no data")
	}
}

func TestMarkdownStoppedRunIsFlagged(t *testing.T) {
	in := input(aligned())
	in.Stopped = "batas biaya tercapai"
	if !strings.Contains(Markdown(in), "Dihentikan lebih awal") {
		t.Fatal("stopped run must be flagged")
	}
}
