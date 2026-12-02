-- Personal access tokens for MCP clients (Claude Code / Desktop). Only the SHA-256 hash is stored.
ALTER TABLE mcp_connections
  ADD COLUMN name TEXT NOT NULL DEFAULT '',
  ADD COLUMN hint TEXT NOT NULL DEFAULT '',
  ADD COLUMN last_used_at TIMESTAMPTZ,
  ADD COLUMN expires_at TIMESTAMPTZ NOT NULL DEFAULT (now() + interval '90 days');

CREATE UNIQUE INDEX mcp_connections_token_hash ON mcp_connections (token_hash);
