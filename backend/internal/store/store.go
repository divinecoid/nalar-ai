// Package store is the PostgreSQL access layer (pgx).
package store

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"sort"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

var (
	ErrNotFound   = errors.New("not found")
	ErrEmailTaken = errors.New("email sudah terdaftar")
)

type Store struct{ Pool *pgxpool.Pool }

func Connect(ctx context.Context, url string) (*Store, error) {
	pool, err := pgxpool.New(ctx, url)
	if err != nil {
		return nil, err
	}
	if err := pool.Ping(ctx); err != nil {
		return nil, fmt.Errorf("tidak bisa terhubung ke database: %w", err)
	}
	return &Store{Pool: pool}, nil
}

// Migrate applies unapplied *.sql files in lexical order, each in a transaction.
func (s *Store) Migrate(ctx context.Context, fsys fs.FS) error {
	if _, err := s.Pool.Exec(ctx, `CREATE TABLE IF NOT EXISTS schema_migrations (version TEXT PRIMARY KEY, applied_at TIMESTAMPTZ NOT NULL DEFAULT now())`); err != nil {
		return err
	}
	files, err := fs.Glob(fsys, "*.sql")
	if err != nil {
		return err
	}
	sort.Strings(files)
	for _, f := range files {
		var done bool
		if err := s.Pool.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM schema_migrations WHERE version=$1)`, f).Scan(&done); err != nil {
			return err
		}
		if done {
			continue
		}
		sql, err := fs.ReadFile(fsys, f)
		if err != nil {
			return err
		}
		tx, err := s.Pool.Begin(ctx)
		if err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, string(sql)); err != nil {
			_ = tx.Rollback(ctx)
			return fmt.Errorf("migrasi %s gagal: %w", f, err)
		}
		if _, err := tx.Exec(ctx, `INSERT INTO schema_migrations(version) VALUES($1)`, f); err != nil {
			_ = tx.Rollback(ctx)
			return err
		}
		if err := tx.Commit(ctx); err != nil {
			return err
		}
	}
	return nil
}

type User struct {
	ID, Email, Name, PasswordHash string
	OrgID, Role                   string
}

// CreateUserWithOrg creates user + personal organization + owner membership + default workspace atomically.
func (s *Store) CreateUserWithOrg(ctx context.Context, email, name, hash string) (uid, oid string, err error) {
	tx, err := s.Pool.Begin(ctx)
	if err != nil {
		return "", "", err
	}
	defer tx.Rollback(ctx) //nolint:errcheck
	if err = tx.QueryRow(ctx, `INSERT INTO users(email,name,password_hash) VALUES($1,$2,$3) RETURNING id`, email, name, hash).Scan(&uid); err != nil {
		var pg *pgconn.PgError
		if errors.As(err, &pg) && pg.Code == "23505" {
			return "", "", ErrEmailTaken
		}
		return "", "", err
	}
	orgName := name
	if orgName == "" {
		orgName = email
	}
	if err = tx.QueryRow(ctx, `INSERT INTO organizations(name) VALUES($1) RETURNING id`, orgName).Scan(&oid); err != nil {
		return "", "", err
	}
	if _, err = tx.Exec(ctx, `INSERT INTO organization_members(organization_id,user_id,role) VALUES($1,$2,'owner')`, oid, uid); err != nil {
		return "", "", err
	}
	if _, err = tx.Exec(ctx, `INSERT INTO workspaces(organization_id,name) VALUES($1,'Default')`, oid); err != nil {
		return "", "", err
	}
	return uid, oid, tx.Commit(ctx)
}

// UserByEmail returns the user with their first (oldest) organization membership.
func (s *Store) UserByEmail(ctx context.Context, email string) (*User, error) {
	var u User
	err := s.Pool.QueryRow(ctx, `
		SELECT u.id, u.email, u.name, COALESCE(u.password_hash,''), m.organization_id, m.role
		FROM users u JOIN organization_members m ON m.user_id = u.id
		WHERE u.email = $1 ORDER BY m.organization_id LIMIT 1`, email).
		Scan(&u.ID, &u.Email, &u.Name, &u.PasswordHash, &u.OrgID, &u.Role)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	return &u, err
}

// MemberRole returns the user's role in the org (authoritative, read from DB each time).
func (s *Store) MemberRole(ctx context.Context, orgID, userID string) (string, error) {
	var role string
	err := s.Pool.QueryRow(ctx, `SELECT role FROM organization_members WHERE organization_id=$1 AND user_id=$2`, orgID, userID).Scan(&role)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", ErrNotFound
	}
	return role, err
}

type ProviderKey struct {
	Provider  string
	Encrypted []byte
	Hint      string
	UpdatedAt time.Time
}

func (s *Store) SaveProviderKey(ctx context.Context, orgID, userID, provider string, enc []byte, hint string) error {
	_, err := s.Pool.Exec(ctx, `
		INSERT INTO ai_provider_configs(organization_id, provider, encrypted_api_key, key_hint, updated_by, updated_at)
		VALUES($1,$2,$3,$4,$5,now())
		ON CONFLICT (organization_id, provider)
		DO UPDATE SET encrypted_api_key=EXCLUDED.encrypted_api_key, key_hint=EXCLUDED.key_hint, updated_by=EXCLUDED.updated_by, updated_at=now()`,
		orgID, provider, enc, hint, userID)
	return err
}

func (s *Store) GetProviderKey(ctx context.Context, orgID, provider string) (*ProviderKey, error) {
	var k ProviderKey
	err := s.Pool.QueryRow(ctx, `
		SELECT provider, encrypted_api_key, key_hint, updated_at FROM ai_provider_configs
		WHERE organization_id=$1 AND provider IN ('anthropic', 'openai') AND ($2='' OR provider=$2)
		ORDER BY updated_at DESC, provider LIMIT 1`,
		orgID, provider).Scan(&k.Provider, &k.Encrypted, &k.Hint, &k.UpdatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	return &k, err
}

func (s *Store) DeleteProviderKey(ctx context.Context, orgID, provider string) error {
	_, err := s.Pool.Exec(ctx, `DELETE FROM ai_provider_configs WHERE organization_id=$1 AND provider=$2`, orgID, provider)
	return err
}

// Audit records an action; secrets must never be passed in target/meta.
func (s *Store) Audit(ctx context.Context, orgID, userID, action, target string) {
	_, _ = s.Pool.Exec(ctx, `INSERT INTO audit_logs(organization_id,user_id,action,target) VALUES($1,$2,$3,$4)`, orgID, userID, action, strings.TrimSpace(target))
}
