package evalcmp

import (
	"fmt"
	"math"
	"sort"
	"strings"
	"time"
)

type ReportInput struct {
	StrongModel, FastModel string
	Runs                   int
	GoldenVersion          int
	Rows                   []Row
	Metrics                Metrics
	Checks                 []Check
	Pass                   bool
	Thresholds             Thresholds
	CostUSD                float64
	Failed                 int    // calls that failed after retries
	Stopped                string // non-empty if the run was cut short (e.g. cost cap)
	At                     time.Time
}

func f2(v float64) string {
	if math.IsNaN(v) {
		return "n/a"
	}
	return fmt.Sprintf("%.2f", v)
}

func f1(v float64) string {
	if math.IsNaN(v) {
		return "n/a"
	}
	return fmt.Sprintf("%.1f", v)
}

// Markdown renders the comparison as an Obsidian-friendly report.
func Markdown(in ReportInput) string {
	var b strings.Builder
	m := in.Metrics
	verdict := "❌ TIDAK LAYAK (jangan aktifkan tiering)"
	if in.Pass {
		verdict = "✅ LOLOS ambang awal (boleh dicoba terbatas)"
	}
	if m.N == 0 {
		verdict = "⚠️ TIDAK ADA DATA yang bisa dibandingkan"
	}

	fmt.Fprintf(&b, "---\ntitle: Evaluator Comparison\ntags: [nalar, eval]\ncreated: %s\n---\n\n", in.At.Format("2006-01-02"))
	fmt.Fprintf(&b, "# Perbandingan evaluator: `%s` vs `%s`\n\n", in.FastModel, in.StrongModel)
	fmt.Fprintf(&b, "**Verdict: %s**\n\n", verdict)
	fmt.Fprintf(&b, "- Golden set v%d, %d prompt dibandingkan, %d run per model, biaya evaluasi ≈ $%.4f\n", in.GoldenVersion, m.N, in.Runs, in.CostUSD)
	fmt.Fprintf(&b, "- Dibuat: %s\n", in.At.Format("2006-01-02 15:04"))
	if in.Failed > 0 {
		fmt.Fprintf(&b, "- ⚠️ %d panggilan gagal setelah retry; prompt terkait dikecualikan atau dihitung dari run yang berhasil.\n", in.Failed)
	}
	if in.Stopped != "" {
		fmt.Fprintf(&b, "- ⚠️ Dihentikan lebih awal: %s\n", in.Stopped)
	}

	b.WriteString("\n## Hasil per ambang\n\n| Pemeriksaan | Nilai | Ambang | Hasil |\n|---|---|---|---|\n")
	for _, c := range in.Checks {
		res := "✅"
		switch {
		case c.Skipped:
			res = "— (dilewati)"
		case !c.Pass:
			res = "❌"
		}
		fmt.Fprintf(&b, "| %s | %s | %s | %s |\n", c.Name, f2(c.Value), c.Threshold, res)
	}

	b.WriteString("\n## Metrik lain\n\n| Metrik | Nilai |\n|---|---|\n")
	fmt.Fprintf(&b, "| Spearman strong vs tier referensi | %s |\n", f2(m.SpearmanStrongTier))
	fmt.Fprintf(&b, "| Spearman fast vs tier referensi | %s |\n", f2(m.SpearmanFastTier))
	fmt.Fprintf(&b, "| Urutan tier benar, strong | %s |\n", f2(m.PairwiseStrong))
	fmt.Fprintf(&b, "| Bias fast − strong (poin) | %s |\n", f1(m.Bias))
	fmt.Fprintf(&b, "| Noise antar-run, strong (poin) | %s |\n", f1(m.RepeatStrong))

	// mean score by tier
	type agg struct {
		s, f float64
		n    int
	}
	byTier := map[int]*agg{}
	for _, r := range in.Rows {
		if len(r.Strong) == 0 || len(r.Fast) == 0 {
			continue
		}
		a := byTier[r.Tier]
		if a == nil {
			a = &agg{}
			byTier[r.Tier] = a
		}
		a.s += meanTotal(r.Strong)
		a.f += meanTotal(r.Fast)
		a.n++
	}
	tiers := make([]int, 0, len(byTier))
	for t := range byTier {
		tiers = append(tiers, t)
	}
	sort.Ints(tiers)
	b.WriteString("\n## Rata-rata skor per tier referensi\n\n| Tier | n | strong | fast |\n|---|---|---|---|\n")
	for _, t := range tiers {
		a := byTier[t]
		fmt.Fprintf(&b, "| %d | %d | %s | %s |\n", t, a.n, f1(a.s/float64(a.n)), f1(a.f/float64(a.n)))
	}

	if len(m.PerDimMAE) > 0 {
		keys := make([]string, 0, len(m.PerDimMAE))
		for k := range m.PerDimMAE {
			keys = append(keys, k)
		}
		sort.Slice(keys, func(i, j int) bool { return m.PerDimMAE[keys[i]] > m.PerDimMAE[keys[j]] })
		b.WriteString("\n## Selisih per dimensi (MAE fast vs strong)\n\n| Dimensi | MAE (poin) |\n|---|---|\n")
		for _, k := range keys {
			fmt.Fprintf(&b, "| %s | %s |\n", k, f2(m.PerDimMAE[k]))
		}
	}

	if gaps := BiggestGaps(in.Rows, 5); len(gaps) > 0 {
		b.WriteString("\n## Prompt dengan selisih terbesar\n\n| ID | Tier | strong | fast | Δ |\n|---|---|---|---|---|\n")
		for _, g := range gaps {
			fmt.Fprintf(&b, "| %s | %d | %s | %s | %+.1f |\n", g.ID, g.Tier, f1(g.Strong), f1(g.Fast), g.Fast-g.Strong)
		}
	}

	b.WriteString("\n## Rekomendasi\n\n")
	switch {
	case m.N == 0:
		b.WriteString("- Tidak ada data. Periksa kunci API, nama model, dan kuota, lalu jalankan ulang.\n")
	case in.Pass:
		b.WriteString("- Evaluator fast cukup selaras dengan strong pada golden set ini. Aktifkan bertahap (`ANTHROPIC_MODEL_FAST`) dan pantau halaman `/usage`.\n")
		if !math.IsNaN(m.Bias) && math.Abs(m.Bias) >= 2 {
			fmt.Fprintf(&b, "- Fast cenderung **%s** %.1f poin dibanding strong. `NALAR_TARGET_SCORE` (default 90) bekerja pada skala evaluator yang dipakai; pertimbangkan menggesernya sekitar %+.0f agar perilaku refinement setara.\n",
				map[bool]string{true: "lebih longgar", false: "lebih ketat"}[m.Bias > 0], math.Abs(m.Bias), m.Bias)
		}
	default:
		b.WriteString("- Jangan aktifkan tiering untuk evaluator. Lihat pemeriksaan yang gagal di atas; opsi: pakai model strong hanya untuk evaluator akhir, perbaiki instruksi evaluator, atau coba model lain.\n")
		if !math.IsNaN(m.Bias) && math.Abs(m.Bias) > in.Thresholds.MaxAbsBias {
			fmt.Fprintf(&b, "- Fast cenderung **%s** %.1f poin dibanding strong. Bias sebesar itu membuat ambang `NALAR_TARGET_SCORE` tidak setara antar-model, sehingga refinement bisa berhenti terlalu cepat atau terlalu lama.\n",
				map[bool]string{true: "lebih longgar", false: "lebih ketat"}[m.Bias > 0], math.Abs(m.Bias))
		}
	}

	b.WriteString("\n## Batasan (baca sebelum percaya hasil)\n\n")
	b.WriteString("- Tier referensi ditulis oleh asisten AI, **bukan** penilai manusia independen. Tinjau dan koreksi `backend/eval/golden.json` sebelum mengandalkan metrik \"vs tier\".\n")
	b.WriteString("- Ukuran sampel kecil (puluhan prompt, 8 tugas, Indonesia dan Inggris). Lolos di sini bukan jaminan di domain lain.\n")
	b.WriteString("- Ambang adalah heuristik awal, bukan standar. Sesuaikan dengan toleransi risiko Anda.\n")
	b.WriteString("- Yang diukur hanya konsistensi evaluator terhadap evaluator lain dan urutan tier, bukan kualitas output akhir AI.\n")
	return b.String()
}
