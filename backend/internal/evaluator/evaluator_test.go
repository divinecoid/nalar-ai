package evaluator

import "testing"

func TestWeakPrompt(t *testing.T) {
	r := Evaluate("Buatkan laporan penjualan dari Excel.")
	if r.Total >= 50 {
		t.Fatalf("expected weak, got %d", r.Total)
	}
}

func TestNormalizeClampsAndRecomputes(t *testing.T) {
	r := Normalize(Result{Total: 999, Dimensions: []Dimension{
		{Key: "role", Score: 50}, {Key: "context", Score: -5}, {Key: "bogus", Score: 10},
	}})
	if r.Total != 10 || len(r.Dimensions) != 9 || r.Label != "weak" {
		t.Fatalf("got total=%d dims=%d label=%s", r.Total, len(r.Dimensions), r.Label)
	}
}

func TestStructuredPrompt(t *testing.T) {
	p := `<role>Analyst</role><context>Laporan bulanan untuk manajemen</context><objective>Ringkas penjualan</objective>
<inputs>file xlsx</inputs><constraints>hanya data file</constraints><instructions>1. validasi</instructions>
<output_format>tabel</output_format><validation>pastikan total cocok</validation><error_handling>klarifikasi</error_handling>`
	r := Evaluate(p)
	if r.Total != 100 || r.Label != "enterprise_ready" {
		t.Fatalf("got %d %s", r.Total, r.Label)
	}
}
