package cli

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"time"
)

type SkillSummary struct {
	ID              string `json:"id"`
	Name            string `json:"name"`
	Description     string `json:"description"`
	LatestVersion   string `json:"latest_version"`
	ContainsScripts bool   `json:"contains_scripts"`
}

type File struct {
	Path    string `json:"path"`
	Content string `json:"content"`
}

type SkillDetail struct {
	SkillSummary
	Files    []File          `json:"files"`
	Manifest json.RawMessage `json:"manifest"`
}

type Client struct {
	Base, Token string
	HTTP        *http.Client
}

func NewClient(base, token string) *Client {
	return &Client{Base: base, Token: token, HTTP: &http.Client{
		Timeout: 30 * time.Second,
		// Never follow redirects: the bearer token must only go to the configured server.
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}}
}

func (c *Client) get(ctx context.Context, path string, out any) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.Base+"/api/v1/cli"+path, nil)
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Bearer "+c.Token)
	resp, err := c.HTTP.Do(req)
	if err != nil {
		return fmt.Errorf("tidak dapat menghubungi server: %w", err)
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(io.LimitReader(resp.Body, 8<<20))
	if resp.StatusCode == http.StatusUnauthorized {
		return fmt.Errorf("token ditolak (kedaluwarsa/dicabut?). Jalankan: nalar login")
	}
	var env struct {
		Data  json.RawMessage `json:"data"`
		Error *struct {
			Message string `json:"message"`
		} `json:"error"`
	}
	if err := json.Unmarshal(body, &env); err != nil || resp.StatusCode != http.StatusOK {
		if env.Error != nil {
			return fmt.Errorf("server: %s", env.Error.Message)
		}
		return fmt.Errorf("respons server tidak valid (HTTP %d)", resp.StatusCode)
	}
	return json.Unmarshal(env.Data, out)
}

func (c *Client) ListSkills(ctx context.Context) ([]SkillSummary, error) {
	var d struct {
		Items []SkillSummary `json:"items"`
	}
	return d.Items, c.get(ctx, "/skills", &d)
}

func (c *Client) GetSkill(ctx context.Context, id string) (*SkillDetail, error) {
	var d SkillDetail
	if err := c.get(ctx, "/skills/"+url.PathEscape(id), &d); err != nil {
		return nil, err
	}
	return &d, nil
}
