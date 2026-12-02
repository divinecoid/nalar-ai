package ai

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

const DefaultOpenAIModel = "gpt-4o-mini"

type OpenAI struct {
	key, model, baseURL string
	http                *http.Client
}

func NewOpenAI(key, model, baseURL string) *OpenAI {
	if model == "" {
		model = DefaultOpenAIModel
	}
	if baseURL == "" {
		baseURL = "https://api.openai.com"
	}
	return &OpenAI{key: key, model: model, baseURL: strings.TrimRight(baseURL, "/"), http: &http.Client{Timeout: 90 * time.Second}}
}

func (a *OpenAI) Name() string { return "openai:" + a.model }

func (a *OpenAI) Complete(ctx context.Context, system, user string, maxTokens int) (Completion, error) {
	messages := make([]messageDTO, 0, 2)
	if system != "" {
		messages = append(messages, messageDTO{Role: "system", Content: system})
	}
	messages = append(messages, messageDTO{Role: "user", Content: user})
	body, _ := json.Marshal(struct {
		Model     string       `json:"model"`
		Messages  []messageDTO `json:"messages"`
		MaxTokens int          `json:"max_completion_tokens"`
	}{a.model, messages, maxTokens})
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, a.baseURL+"/v1/chat/completions", bytes.NewReader(body))
	if err != nil {
		return Completion{}, err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+a.key)
	resp, err := a.http.Do(req)
	if err != nil {
		return Completion{}, fmt.Errorf("openai: request gagal: %w", err)
	}
	defer resp.Body.Close()
	switch resp.StatusCode {
	case http.StatusUnauthorized, http.StatusForbidden:
		return Completion{}, ErrUnauthorized
	case http.StatusOK:
	default:
		return Completion{}, fmt.Errorf("openai: HTTP %d", resp.StatusCode)
	}
	var out struct {
		Model   string `json:"model"`
		Choices []struct {
			Message messageDTO `json:"message"`
		} `json:"choices"`
		Usage struct {
			Input  int `json:"prompt_tokens"`
			Output int `json:"completion_tokens"`
		} `json:"usage"`
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, 4<<20)).Decode(&out); err != nil {
		return Completion{}, fmt.Errorf("openai: respons tidak valid: %w", err)
	}
	result := Completion{Model: out.Model, Usage: Usage{InputTokens: out.Usage.Input, OutputTokens: out.Usage.Output}}
	if result.Model == "" {
		result.Model = a.model
	}
	if len(out.Choices) == 0 || strings.TrimSpace(out.Choices[0].Message.Content) == "" {
		return result, fmt.Errorf("openai: respons kosong")
	}
	result.Text = out.Choices[0].Message.Content
	return result, nil
}
