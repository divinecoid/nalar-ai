package store

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
)

type MCPToken struct {
	ID         string     `json:"id"`
	Name       string     `json:"name"`
	Hint       string     `json:"hint"`
	CreatedAt  time.Time  `json:"created_at"`
	ExpiresAt  time.Time  `json:"expires_at"`
	LastUsedAt *time.Time `json:"last_used_at"`
}

func (s *Store) CreateMCPToken(ctx context.Context, orgID, userID, name, hash, hint string, ttl time.Duration) (*MCPToken, error) {
	t := MCPToken{Name: name, Hint: hint}
	err := s.Pool.QueryRow(ctx, `
		INSERT INTO mcp_connections(organization_id, user_id, token_hash, name, hint, expires_at)
		VALUES($1,$2,$3,$4,$5, now() + $6::interval) RETURNING id, created_at, expires_at`,
		orgID, userID, hash, name, hint, fmt.Sprintf("%d seconds", int64(ttl.Seconds()))).Scan(&t.ID, &t.CreatedAt, &t.ExpiresAt)
	return &t, err
}

// ListMCPTokens returns the caller's own active tokens (never the secret or hash).
func (s *Store) ListMCPTokens(ctx context.Context, orgID, userID string) ([]MCPToken, error) {
	rows, err := s.Pool.Query(ctx, `
		SELECT id, name, hint, created_at, expires_at, last_used_at FROM mcp_connections
		WHERE organization_id=$1 AND user_id=$2 AND revoked_at IS NULL ORDER BY created_at DESC`, orgID, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []MCPToken{}
	for rows.Next() {
		var t MCPToken
		if err := rows.Scan(&t.ID, &t.Name, &t.Hint, &t.CreatedAt, &t.ExpiresAt, &t.LastUsedAt); err != nil {
			return nil, err
		}
		out = append(out, t)
	}
	return out, rows.Err()
}

func (s *Store) RevokeMCPToken(ctx context.Context, orgID, userID, id string) error {
	tag, err := s.Pool.Exec(ctx, `UPDATE mcp_connections SET revoked_at=now() WHERE id=$1 AND organization_id=$2 AND user_id=$3 AND revoked_at IS NULL`, id, orgID, userID)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

// LookupMCPToken resolves a token hash to its owner and records usage. Revoked/expired tokens do not resolve.
func (s *Store) LookupMCPToken(ctx context.Context, hash string) (orgID, userID string, err error) {
	err = s.Pool.QueryRow(ctx, `
		UPDATE mcp_connections SET last_used_at=now()
		WHERE token_hash=$1 AND revoked_at IS NULL AND expires_at > now()
		RETURNING organization_id, user_id`, hash).Scan(&orgID, &userID)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", "", ErrNotFound
	}
	return
}
