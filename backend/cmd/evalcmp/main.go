// evalcmp compares a cheap evaluator model against a strong one on the golden set and
// reports whether the cheap model is safe to use for pipeline tiering.
//
//	go run ./cmd/evalcmp -dry-run
//	go run ./cmd/evalcmp -email you@company.com -strong claude-sonnet-5-5 -fast claude-haiku-5-5
//
// The Anthropic key is NOT taken from the environment or a flag: it is the key that account's
// organization saved in the web app (Settings), read from the database and decrypted in memory
// with NALAR_ENCRYPTION_KEY. Use the same DATABASE_URL / NALAR_ENCRYPTION_KEY as the server.
package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"nalar-ai/backend/eval"
	"nalar-ai/backend/internal/ai"
	"nalar-ai/backend/internal/aikeys"
	"nalar-ai/backend/internal/config"
	"nalar-ai/backend/internal/crypto"
	"nalar-ai/backend/internal/evalcmp"
	"nalar-ai/backend/internal/evaluator"
	"nalar-ai/backend/internal/pipeline"
	"nalar-ai/backend/internal/pricing"
	"nalar-ai/backend/internal/store"
)

type job struct {
	item  eval.Item
	run   int
	model string
	fast  bool
}

type rawResult struct {
	ID           string             `json:"id"`
	Model        string             `json:"model"`
	Run          int                `json:"run"`
	Total        float64            `json:"total"`
	Dims         map[string]float64 `json:"dims"`
	InputTokens  int                `json:"input_tokens"`
	OutputTokens int                `json:"output_tokens"`
	CostUSD      float64            `json:"cost_usd"`
}

func main() {
	var (
		strong  = flag.String("strong", envOr("ANTHROPIC_MODEL", "claude-sonnet-5-5"), "strong evaluator model")
		fast    = flag.String("fast", "claude-haiku-5-5", "cheap evaluator model to validate")
		email   = flag.String("email", "", "account whose organization key (saved in the web app) is used")
		runs    = flag.Int("runs", 2, "runs per prompt per model (>=2 measures run-to-run noise)")
		conc    = flag.Int("concurrency", 4, "parallel requests")
		maxCost = flag.Float64("max-cost", 3.0, "abort when actual spend exceeds this many USD")
		golden  = flag.String("golden", "", "path to a golden set JSON (default: embedded)")
		outDir  = flag.String("out", "eval-report", "output directory")
		dryRun  = flag.Bool("dry-run", false, "estimate calls and cost, then exit without calling the API")
		baseURL = flag.String("base-url", os.Getenv("ANTHROPIC_BASE_URL"), "API base URL (testing)")
		th      = evalcmp.DefaultThresholds()
	)
	flag.Float64Var(&th.MinSpearmanFS, "min-spearman", th.MinSpearmanFS, "threshold")
	flag.Float64Var(&th.MinBandAgree, "min-band-agree", th.MinBandAgree, "threshold")
	flag.Float64Var(&th.MaxAbsBias, "max-bias", th.MaxAbsBias, "threshold (points)")
	flag.Float64Var(&th.MaxMAE, "max-mae", th.MaxMAE, "threshold (points)")
	flag.Parse()

	if err := run(*strong, *fast, *email, *runs, *conc, *maxCost, *golden, *outDir, *dryRun, *baseURL, th); err != nil {
		fmt.Fprintln(os.Stderr, "Error:", err)
		os.Exit(1)
	}
}

func envOr(k, d string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return d
}

// keyFromDB loads the organization's Anthropic key (saved via the web app) for the account with this email.
func keyFromDB(ctx context.Context, email string) (string, error) {
	if strings.TrimSpace(email) == "" {
		return "", errors.New("-email wajib diisi: akun yang organisasinya sudah menyimpan API key di Settings")
	}
	dbURL, encKey, err := config.LoadStorage()
	if err != nil {
		return "", err
	}
	box, err := crypto.New(encKey)
	if err != nil {
		return "", err
	}
	db, err := store.Connect(ctx, dbURL)
	if err != nil {
		return "", err
	}
	defer db.Pool.Close()
	u, err := db.UserByEmail(ctx, strings.ToLower(strings.TrimSpace(email)))
	if err != nil {
		return "", fmt.Errorf("akun %q tidak ditemukan", email)
	}
	key, err := (&aikeys.Service{Store: db, Box: box}).APIKey(ctx, u.OrgID)
	if errors.Is(err, aikeys.ErrNoKey) {
		return "", errors.New("organisasi akun ini belum menyimpan Anthropic API key. Atur di web: Settings → Anthropic API key")
	}
	if err != nil {
		return "", errors.New("gagal mendekripsi API key (NALAR_ENCRYPTION_KEY berbeda dengan yang dipakai server?)")
	}
	return key, nil
}

func run(strongModel, fastModel, email string, runs, conc int, maxCost float64, goldenPath, outDir string, dry bool, baseURL string, th evalcmp.Thresholds) error {
	if runs < 1 || runs > 5 {
		return errors.New("-runs harus 1..5")
	}
	if conc < 1 || conc > 16 {
		return errors.New("-concurrency harus 1..16")
	}
	if strongModel == fastModel {
		return errors.New("-strong dan -fast harus model yang berbeda")
	}
	for _, m := range []string{strongModel, fastModel} {
		if _, ok := pricing.Lookup(m); !ok {
			return fmt.Errorf("model %q tidak ada di tabel harga; batas biaya tidak bisa ditegakkan (tambahkan di internal/pricing)", m)
		}
	}
	var data []byte
	if goldenPath != "" {
		b, err := os.ReadFile(goldenPath)
		if err != nil {
			return err
		}
		data = b
	}
	set, err := eval.Parse(data)
	if err != nil {
		return err
	}

	// Estimate cost: ~500 tokens of evaluator instructions + prompt (~1 token / 3 chars) in, ~650 out.
	var estCost float64
	var calls int
	for _, it := range set.Items {
		in := 500 + len([]rune(it.Prompt))/3
		for _, m := range []string{strongModel, fastModel} {
			c, _ := pricing.CostUSD(m, in, 650)
			estCost += c * float64(runs)
			calls += runs
		}
	}
	fmt.Printf("Golden set v%d: %d prompt × %d run × 2 model = %d panggilan. Estimasi biaya ≈ $%.3f (batas $%.2f)\n",
		set.Version, len(set.Items), runs, calls, estCost, maxCost)
	if dry {
		fmt.Println("Dry-run: tidak ada panggilan API dibuat.")
		return nil
	}
	if estCost > maxCost {
		return fmt.Errorf("estimasi $%.3f melebihi -max-cost $%.2f", estCost, maxCost)
	}
	key, err := keyFromDB(context.Background(), email)
	if err != nil {
		return err
	}

	llms := map[string]ai.LLM{
		strongModel: ai.NewAnthropic(key, strongModel, baseURL),
		fastModel:   ai.NewAnthropic(key, fastModel, baseURL),
	}

	var jobs []job
	for _, it := range set.Items {
		for r := 0; r < runs; r++ {
			jobs = append(jobs, job{it, r, strongModel, false}, job{it, r, fastModel, true})
		}
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	var (
		mu      sync.Mutex
		results []rawResult
		spent   float64
		failed  int
		stopped string
		wg      sync.WaitGroup
	)
	ch := make(chan job)
	for w := 0; w < conc; w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := range ch {
				if ctx.Err() != nil {
					continue
				}
				res, comp, err := evaluateWithRetry(ctx, llms[j.model], j.item.Prompt)
				mu.Lock()
				switch {
				case errors.Is(err, ai.ErrUnauthorized):
					stopped = "API key ditolak Anthropic"
					cancel()
				case err != nil:
					failed++
				default:
					cost, _ := pricing.CostUSD(comp.Model, comp.Usage.InputTokens, comp.Usage.OutputTokens)
					spent += cost
					dims := map[string]float64{}
					for _, d := range res.Dimensions {
						dims[d.Key] = float64(d.Score)
					}
					results = append(results, rawResult{j.item.ID, j.model, j.run, float64(res.Total), dims,
						comp.Usage.InputTokens, comp.Usage.OutputTokens, cost})
					if spent > maxCost && stopped == "" {
						stopped = fmt.Sprintf("batas biaya $%.2f tercapai", maxCost)
						cancel()
					}
				}
				mu.Unlock()
			}
		}()
	}
	for _, j := range jobs {
		ch <- j
	}
	close(ch)
	wg.Wait()

	// Assemble rows.
	byID := map[string]*evalcmp.Row{}
	var order []string
	for _, it := range set.Items {
		byID[it.ID] = &evalcmp.Row{ID: it.ID, Task: it.Task, Tier: it.Tier}
		order = append(order, it.ID)
	}
	for _, r := range results {
		row := byID[r.ID]
		run := evalcmp.Run{Total: r.Total, Dims: r.Dims}
		if r.Model == fastModel {
			row.Fast = append(row.Fast, run)
		} else {
			row.Strong = append(row.Strong, run)
		}
	}
	rows := make([]evalcmp.Row, 0, len(order))
	for _, id := range order {
		rows = append(rows, *byID[id])
	}

	m := evalcmp.Compute(rows)
	checks, pass := evalcmp.Judge(m, th)
	if stopped != "" {
		pass = false // an incomplete run is never a pass
	}
	report := evalcmp.Markdown(evalcmp.ReportInput{
		StrongModel: strongModel, FastModel: fastModel, Runs: runs, GoldenVersion: set.Version,
		Rows: rows, Metrics: m, Checks: checks, Pass: pass, Thresholds: th,
		CostUSD: spent, Failed: failed, Stopped: stopped, At: time.Now(),
	})

	if err := os.MkdirAll(outDir, 0o755); err != nil {
		return err
	}
	rawJSON, _ := json.MarshalIndent(results, "", "  ")
	if err := os.WriteFile(filepath.Join(outDir, "results.json"), rawJSON, 0o644); err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(outDir, "report.md"), []byte(report), 0o644); err != nil {
		return err
	}
	verdict := "TIDAK LAYAK"
	if m.N == 0 {
		verdict = "TIDAK ADA DATA"
	}
	if pass {
		verdict = "LOLOS ambang awal"
	}
	fmt.Printf("Selesai: %d hasil, %d gagal, biaya aktual ≈ $%.4f. Verdict: %s\nLaporan: %s\n",
		len(results), failed, spent, verdict, filepath.Join(outDir, "report.md"))
	if stopped != "" {
		fmt.Println("Peringatan: dihentikan lebih awal:", stopped)
	}
	return nil
}

// evaluateWithRetry retries transient failures twice; an invalid key is returned immediately.
func evaluateWithRetry(ctx context.Context, llm ai.LLM, prompt string) (res evaluator.Result, comp ai.Completion, err error) {
	for attempt := 0; attempt < 3; attempt++ {
		res, comp, err = pipeline.EvaluatePrompt(ctx, llm, prompt)
		if err == nil || errors.Is(err, ai.ErrUnauthorized) || ctx.Err() != nil {
			return
		}
		select {
		case <-ctx.Done():
			return
		case <-time.After(time.Duration(attempt+1) * 2 * time.Second):
		}
	}
	return
}
