-- One provider key per organization; hint is a non-secret suffix for display.
ALTER TABLE ai_provider_configs
  ADD COLUMN key_hint TEXT NOT NULL DEFAULT '',
  ADD COLUMN updated_by UUID REFERENCES users(id),
  ADD COLUMN updated_at TIMESTAMPTZ NOT NULL DEFAULT now();

CREATE UNIQUE INDEX ai_provider_configs_org_provider ON ai_provider_configs (organization_id, provider);
