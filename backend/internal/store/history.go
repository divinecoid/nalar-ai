package store

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"time"

	"github.com/jackc/pgx/v5"

	"nalar-ai/backend/internal/skill"
)

const RubricVersion = "nalar-1"

var uuidRe = regexp.MustCompile(`^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$`)

// ValidID guards against malformed ids reaching Postgres (which would raise a 500).
func ValidID(id string) bool { return uuidRe.MatchString(id) }

func (s *Store) DefaultWorkspace(ctx context.Context, orgID string) (string, error) {
	var id string
	err := s.Pool.QueryRow(ctx, `SELECT id FROM workspaces WHERE organization_id=$1 ORDER BY created_at, id LIMIT 1`, orgID).Scan(&id)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", ErrNotFound
	}
	return id, err
}

// ---------- Prompt history ----------

type PromptRecord struct {
	Original    string
	Improved    string
	Provider    string
	Iterations  int
	Analysis    any
	Before      any
	After       any
	BeforeTotal int
	AfterTotal  int
}

func (s *Store) SavePrompt(ctx context.Context, orgID, userID, wsID string, r PromptRecord) (string, error) {
	analysis, _ := json.Marshal(r.Analysis)
	before, _ := json.Marshal(r.Before)
	after, _ := json.Marshal(r.After)
	title := []rune(r.Original)
	if len(title) > 80 {
		title = append(title[:80], '…')
	}
	tx, err := s.Pool.Begin(ctx)
	if err != nil {
		return "", err
	}
	defer tx.Rollback(ctx) //nolint:errcheck
	var id, vid string
	if err := tx.QueryRow(ctx, `
		INSERT INTO prompts(organization_id, workspace_id, created_by, original, title, provider, iterations, analysis, before_total, before_detail)
		VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9,$10) RETURNING id`,
		orgID, wsID, userID, r.Original, string(title), r.Provider, r.Iterations, analysis, r.BeforeTotal, before).Scan(&id); err != nil {
		return "", err
	}
	if err := tx.QueryRow(ctx, `INSERT INTO prompt_versions(organization_id, prompt_id, version, content) VALUES($1,$2,1,$3) RETURNING id`,
		orgID, id, r.Improved).Scan(&vid); err != nil {
		return "", err
	}
	if _, err := tx.Exec(ctx, `INSERT INTO prompt_evaluations(organization_id, prompt_version_id, rubric_version, total, detail) VALUES($1,$2,$3,$4,$5)`,
		orgID, vid, RubricVersion, r.AfterTotal, after); err != nil {
		return "", err
	}
	return id, tx.Commit(ctx)
}

type PromptSummary struct {
	ID          string    `json:"id"`
	Title       string    `json:"title"`
	BeforeTotal *int      `json:"before_total"`
	AfterTotal  int       `json:"after_total"`
	Provider    string    `json:"provider"`
	CreatedBy   string    `json:"created_by"`
	CreatedAt   time.Time `json:"created_at"`
}

func (s *Store) ListPrompts(ctx context.Context, orgID string, limit, offset int) ([]PromptSummary, error) {
	rows, err := s.Pool.Query(ctx, `
		SELECT p.id, p.title, p.before_total, e.total, p.provider, COALESCE(u.email,''), p.created_at
		FROM prompts p
		JOIN prompt_versions v ON v.prompt_id = p.id AND v.version = 1
		JOIN prompt_evaluations e ON e.prompt_version_id = v.id
		LEFT JOIN users u ON u.id = p.created_by
		WHERE p.organization_id = $1
		ORDER BY p.created_at DESC, p.id LIMIT $2 OFFSET $3`, orgID, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []PromptSummary{}
	for rows.Next() {
		var p PromptSummary
		if err := rows.Scan(&p.ID, &p.Title, &p.BeforeTotal, &p.AfterTotal, &p.Provider, &p.CreatedBy, &p.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	return out, rows.Err()
}

type PromptDetail struct {
	ID         string          `json:"id"`
	Original   string          `json:"original"`
	Improved   string          `json:"improved"`
	Provider   string          `json:"provider"`
	Iterations int             `json:"iterations"`
	Analysis   json.RawMessage `json:"analysis"`
	Before     json.RawMessage `json:"before"`
	After      json.RawMessage `json:"after"`
	CreatedBy  string          `json:"created_by"`
	CreatedAt  time.Time       `json:"created_at"`
	creatorID  string
}

func (s *Store) GetPrompt(ctx context.Context, orgID, id string) (*PromptDetail, error) {
	var d PromptDetail
	var creator *string
	err := s.Pool.QueryRow(ctx, `
		SELECT p.id, p.original, v.content, p.provider, p.iterations, COALESCE(p.analysis,'null'::jsonb), COALESCE(p.before_detail,'null'::jsonb),
		       e.detail, COALESCE(u.email,''), p.created_at, p.created_by
		FROM prompts p
		JOIN prompt_versions v ON v.prompt_id = p.id AND v.version = 1
		JOIN prompt_evaluations e ON e.prompt_version_id = v.id
		LEFT JOIN users u ON u.id = p.created_by
		WHERE p.organization_id = $1 AND p.id = $2`, orgID, id).
		Scan(&d.ID, &d.Original, &d.Improved, &d.Provider, &d.Iterations, &d.Analysis, &d.Before, &d.After, &d.CreatedBy, &d.CreatedAt, &creator)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	if creator != nil {
		d.creatorID = *creator
	}
	return &d, err
}

func (d *PromptDetail) CreatorID() string { return d.creatorID }

func (s *Store) DeletePrompt(ctx context.Context, orgID, id string) error {
	tag, err := s.Pool.Exec(ctx, `DELETE FROM prompts WHERE organization_id=$1 AND id=$2`, orgID, id)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

// ---------- Skill library ----------

type manifestFile struct {
	Path   string `json:"path"`
	SHA256 string `json:"sha256"`
}

type manifest struct {
	Name            string         `json:"name"`
	Version         string         `json:"version"`
	Source          string         `json:"source"`
	Files           []manifestFile `json:"files"`
	ContainsScripts bool           `json:"contains_scripts"`
	CreatedAt       time.Time      `json:"created_at"`
}

// SaveSkill stores a validated package as a new Skill (v1.0.0) or a new version of an existing one.
func (s *Store) SaveSkill(ctx context.Context, orgID, userID, wsID string, promptID *string, pkg skill.Package) (id, version string, err error) {
	if errs := skill.Validate(pkg); len(errs) > 0 {
		return "", "", fmt.Errorf("skill tidak valid: %v", errs)
	}
	tx, err := s.Pool.Begin(ctx)
	if err != nil {
		return "", "", err
	}
	defer tx.Rollback(ctx) //nolint:errcheck

	var count int
	err = tx.QueryRow(ctx, `SELECT id FROM skills WHERE workspace_id=$1 AND name=$2 FOR UPDATE`, wsID, pkg.Name).Scan(&id)
	switch {
	case errors.Is(err, pgx.ErrNoRows):
		if err = tx.QueryRow(ctx, `INSERT INTO skills(organization_id, workspace_id, source_prompt_id, name, description) VALUES($1,$2,$3,$4,$5) RETURNING id`,
			orgID, wsID, promptID, pkg.Name, pkg.Description).Scan(&id); err != nil {
			return "", "", err
		}
	case err != nil:
		return "", "", err
	default:
		if _, err = tx.Exec(ctx, `UPDATE skills SET description=$2, source_prompt_id=COALESCE($3, source_prompt_id) WHERE id=$1`, id, pkg.Description, promptID); err != nil {
			return "", "", err
		}
		if err = tx.QueryRow(ctx, `SELECT count(*) FROM skill_versions WHERE skill_id=$1`, id).Scan(&count); err != nil {
			return "", "", err
		}
	}
	version = fmt.Sprintf("1.%d.0", count)

	m := manifest{Name: pkg.Name, Version: version, Source: "nalar", ContainsScripts: skill.HasScripts(pkg), CreatedAt: time.Now().UTC()}
	for _, f := range pkg.Files {
		sum := sha256.Sum256([]byte(f.Content))
		m.Files = append(m.Files, manifestFile{Path: f.Path, SHA256: hex.EncodeToString(sum[:])})
	}
	mj, _ := json.Marshal(m)
	var vid string
	if err = tx.QueryRow(ctx, `INSERT INTO skill_versions(organization_id, skill_id, version, manifest, contains_scripts) VALUES($1,$2,$3,$4,$5) RETURNING id`,
		orgID, id, version, mj, m.ContainsScripts).Scan(&vid); err != nil {
		return "", "", err
	}
	for i, f := range pkg.Files {
		if _, err = tx.Exec(ctx, `INSERT INTO skill_files(skill_version_id, path, sha256, content) VALUES($1,$2,$3,$4)`, vid, f.Path, m.Files[i].SHA256, f.Content); err != nil {
			return "", "", err
		}
	}
	return id, version, tx.Commit(ctx)
}

type SkillSummary struct {
	ID              string    `json:"id"`
	Name            string    `json:"name"`
	Description     string    `json:"description"`
	LatestVersion   string    `json:"latest_version"`
	Versions        int       `json:"versions"`
	ContainsScripts bool      `json:"contains_scripts"`
	UpdatedAt       time.Time `json:"updated_at"`
}

func (s *Store) ListSkills(ctx context.Context, orgID string) ([]SkillSummary, error) {
	rows, err := s.Pool.Query(ctx, `
		SELECT k.id, k.name, k.description, lv.version, lv.contains_scripts, lv.created_at,
		       (SELECT count(*) FROM skill_versions WHERE skill_id = k.id)
		FROM skills k
		JOIN LATERAL (SELECT version, contains_scripts, created_at FROM skill_versions WHERE skill_id = k.id ORDER BY created_at DESC, id LIMIT 1) lv ON true
		WHERE k.organization_id = $1 ORDER BY lv.created_at DESC`, orgID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []SkillSummary{}
	for rows.Next() {
		var k SkillSummary
		if err := rows.Scan(&k.ID, &k.Name, &k.Description, &k.LatestVersion, &k.ContainsScripts, &k.UpdatedAt, &k.Versions); err != nil {
			return nil, err
		}
		out = append(out, k)
	}
	return out, rows.Err()
}

type SkillDetail struct {
	SkillSummary
	Files    []skill.File    `json:"files"`
	Manifest json.RawMessage `json:"manifest"`
}

// GetSkill returns the latest version with its files.
func (s *Store) GetSkill(ctx context.Context, orgID, id string) (*SkillDetail, error) {
	var d SkillDetail
	var vid string
	err := s.Pool.QueryRow(ctx, `
		SELECT k.id, k.name, k.description, lv.id, lv.version, lv.contains_scripts, lv.created_at, lv.manifest,
		       (SELECT count(*) FROM skill_versions WHERE skill_id = k.id)
		FROM skills k
		JOIN LATERAL (SELECT id, version, contains_scripts, created_at, manifest FROM skill_versions WHERE skill_id = k.id ORDER BY created_at DESC, id LIMIT 1) lv ON true
		WHERE k.organization_id = $1 AND k.id = $2`, orgID, id).
		Scan(&d.ID, &d.Name, &d.Description, &vid, &d.LatestVersion, &d.ContainsScripts, &d.UpdatedAt, &d.Manifest, &d.Versions)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	rows, err := s.Pool.Query(ctx, `SELECT path, COALESCE(content,'') FROM skill_files WHERE skill_version_id=$1 ORDER BY path`, vid)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	d.Files = []skill.File{}
	for rows.Next() {
		var f skill.File
		if err := rows.Scan(&f.Path, &f.Content); err != nil {
			return nil, err
		}
		d.Files = append(d.Files, f)
	}
	return &d, rows.Err()
}
