package store

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5"
)

type UsageEvent struct {
	OrgID, UserID, RequestID  string
	PromptID                  *string
	Source, Channel           string
	Stage, Model              string
	InputTokens, OutputTokens int
	CostUSD                   *float64
	PriceVersion              string
	Succeeded                 bool
}

// SaveUsage inserts all events of one improve in a single batch.
func (s *Store) SaveUsage(ctx context.Context, events []UsageEvent) error {
	if len(events) == 0 {
		return nil
	}
	b := &pgx.Batch{}
	for _, e := range events {
		b.Queue(`INSERT INTO usage_events(organization_id,user_id,request_id,prompt_id,source,channel,stage,model,input_tokens,output_tokens,cost_usd,price_version,succeeded)
			VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13)`,
			e.OrgID, e.UserID, e.RequestID, e.PromptID, e.Source, e.Channel, e.Stage, e.Model, e.InputTokens, e.OutputTokens, e.CostUSD, e.PriceVersion, e.Succeeded)
	}
	res := s.Pool.SendBatch(ctx, b)
	defer res.Close()
	for range events {
		if _, err := res.Exec(); err != nil {
			return err
		}
	}
	return nil
}

type UsageTotals struct {
	Improves      int     `json:"improves"`
	Calls         int     `json:"calls"`
	InputTokens   int64   `json:"input_tokens"`
	OutputTokens  int64   `json:"output_tokens"`
	CostUSD       float64 `json:"cost_usd"`
	UnpricedCalls int     `json:"unpriced_calls"` // calls whose model has no price: cost_usd is a lower bound
	FailedImprove int     `json:"failed_improves"`
}

type UsageByModel struct {
	Model        string  `json:"model"`
	Calls        int     `json:"calls"`
	InputTokens  int64   `json:"input_tokens"`
	OutputTokens int64   `json:"output_tokens"`
	CostUSD      float64 `json:"cost_usd"`
}

type UsageByDay struct {
	Day      time.Time `json:"day"`
	Improves int       `json:"improves"`
	CostUSD  float64   `json:"cost_usd"`
}

type UsageSummary struct {
	Days    int            `json:"days"`
	Totals  UsageTotals    `json:"totals"`
	ByModel []UsageByModel `json:"by_model"`
	ByDay   []UsageByDay   `json:"by_day"`
}

// Usage summarizes the last `days` days for an org. userID != "" restricts to one user.
func (s *Store) Usage(ctx context.Context, orgID, userID string, days int) (*UsageSummary, error) {
	var uid *string
	if userID != "" {
		uid = &userID
	}
	out := &UsageSummary{Days: days, ByModel: []UsageByModel{}, ByDay: []UsageByDay{}}
	const where = `organization_id=$1 AND created_at >= now() - make_interval(days => $2) AND ($3::uuid IS NULL OR user_id=$3::uuid)`

	err := s.Pool.QueryRow(ctx, `
		SELECT count(DISTINCT request_id), count(*), COALESCE(sum(input_tokens),0), COALESCE(sum(output_tokens),0),
		       COALESCE(sum(cost_usd),0)::float8, count(*) FILTER (WHERE cost_usd IS NULL),
		       count(DISTINCT request_id) FILTER (WHERE NOT succeeded)
		FROM usage_events WHERE `+where, orgID, days, uid).
		Scan(&out.Totals.Improves, &out.Totals.Calls, &out.Totals.InputTokens, &out.Totals.OutputTokens,
			&out.Totals.CostUSD, &out.Totals.UnpricedCalls, &out.Totals.FailedImprove)
	if err != nil {
		return nil, err
	}

	rows, err := s.Pool.Query(ctx, `
		SELECT model, count(*), sum(input_tokens), sum(output_tokens), COALESCE(sum(cost_usd),0)::float8
		FROM usage_events WHERE `+where+` GROUP BY model ORDER BY 5 DESC, 1`, orgID, days, uid)
	if err != nil {
		return nil, err
	}
	for rows.Next() {
		var m UsageByModel
		if err := rows.Scan(&m.Model, &m.Calls, &m.InputTokens, &m.OutputTokens, &m.CostUSD); err != nil {
			rows.Close()
			return nil, err
		}
		out.ByModel = append(out.ByModel, m)
	}
	rows.Close()

	rows, err = s.Pool.Query(ctx, `
		SELECT date_trunc('day', created_at), count(DISTINCT request_id), COALESCE(sum(cost_usd),0)::float8
		FROM usage_events WHERE `+where+` GROUP BY 1 ORDER BY 1 DESC`, orgID, days, uid)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var d UsageByDay
		if err := rows.Scan(&d.Day, &d.Improves, &d.CostUSD); err != nil {
			return nil, err
		}
		out.ByDay = append(out.ByDay, d)
	}
	return out, rows.Err()
}
