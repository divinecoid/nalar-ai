-- Per-call LLM metering. One row per LLM call; request_id groups the calls of one improve.
CREATE TABLE usage_events (
  id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  organization_id UUID NOT NULL REFERENCES organizations(id) ON DELETE CASCADE,
  user_id UUID REFERENCES users(id) ON DELETE SET NULL,
  request_id UUID NOT NULL,
  prompt_id UUID REFERENCES prompts(id) ON DELETE SET NULL,
  source TEXT NOT NULL DEFAULT 'byok' CHECK (source IN ('byok','managed')), -- who paid the provider
  channel TEXT NOT NULL DEFAULT 'web' CHECK (channel IN ('web','mcp')),
  stage TEXT NOT NULL,
  model TEXT NOT NULL,
  input_tokens INT NOT NULL CHECK (input_tokens >= 0),
  output_tokens INT NOT NULL CHECK (output_tokens >= 0),
  cost_usd NUMERIC(12,6),        -- NULL = model not in the price table (never guessed)
  price_version TEXT,
  succeeded BOOLEAN NOT NULL DEFAULT true, -- false when the improve failed after this call was made
  created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX usage_events_org_time ON usage_events (organization_id, created_at DESC);
CREATE INDEX usage_events_request ON usage_events (request_id);
