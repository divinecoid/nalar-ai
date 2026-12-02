package ai

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

// ErrUnauthorized means Anthropic rejected the API key.
var ErrUnauthorized = errors.New("anthropic: API key ditolak")

type Anthropic struct {
	APIKey  string
	Model   string
	BaseURL string // default https://api.anthropic.com
	HTTP    *http.Client
}

func NewAnthropic(apiKey, model, baseURL string) *Anthropic {
	if baseURL == "" {
		baseURL = "https://api.anthropic.com"
	}
	return &Anthropic{APIKey: apiKey, Model: model, BaseURL: strings.TrimRight(baseURL, "/"),
		HTTP: &http.Client{Timeout: 90 * time.Second}}
}

func (a *Anthropic) Name() string { return "anthropic:" + a.Model }

type msgReq struct {
	Model     string       `json:"model"`
	MaxTokens int          `json:"max_tokens"`
	System    string       `json:"system,omitempty"`
	Messages  []messageDTO `json:"messages"`
}

type messageDTO struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type msgResp struct {
	Model string `json:"model"`
	Usage struct {
		InputTokens  int `json:"input_tokens"`
		OutputTokens int `json:"output_tokens"`
	} `json:"usage"`
	Content []struct {
		Type string `json:"type"`
		Text string `json:"text"`
	} `json:"content"`
	Error *struct {
		Type    string `json:"type"`
		Message string `json:"message"`
	} `json:"error"`
}

func (a *Anthropic) Complete(ctx context.Context, system, user string, maxTokens int) (Completion, error) {
	body, _ := json.Marshal(msgReq{Model: a.Model, MaxTokens: maxTokens, System: system,
		Messages: []messageDTO{{Role: "user", Content: user}}})
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, a.BaseURL+"/v1/messages", bytes.NewReader(body))
	if err != nil {
		return Completion{}, err
	}
	req.Header.Set("content-type", "application/json")
	req.Header.Set("x-api-key", a.APIKey)
	req.Header.Set("anthropic-version", "2023-06-01")

	resp, err := a.HTTP.Do(req)
	if err != nil {
		return Completion{}, fmt.Errorf("anthropic: request gagal: %w", err)
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(io.LimitReader(resp.Body, 4<<20))

	var out msgResp
	_ = json.Unmarshal(raw, &out)
	if resp.StatusCode == http.StatusUnauthorized || resp.StatusCode == http.StatusForbidden {
		return Completion{}, ErrUnauthorized
	}
	if resp.StatusCode != http.StatusOK {
		msg := resp.Status
		if out.Error != nil {
			msg = out.Error.Message
		}
		return Completion{}, fmt.Errorf("anthropic: %d %s", resp.StatusCode, msg) // never include the API key
	}
	var sb strings.Builder
	for _, c := range out.Content {
		if c.Type == "text" {
			sb.WriteString(c.Text)
		}
	}
	if sb.Len() == 0 {
		return Completion{}, fmt.Errorf("anthropic: respons kosong")
	}
	model := out.Model
	if model == "" {
		model = a.Model
	}
	return Completion{Text: sb.String(), Model: model, Usage: Usage{InputTokens: out.Usage.InputTokens, OutputTokens: out.Usage.OutputTokens}}, nil
}
