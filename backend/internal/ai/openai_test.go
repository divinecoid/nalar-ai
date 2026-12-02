package ai

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
)

type openAITestTransport func(*http.Request) (*http.Response, error)

func (transport openAITestTransport) RoundTrip(r *http.Request) (*http.Response, error) {
	return transport(r)
}

func TestOpenAIComplete(t *testing.T) {
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer test-key" {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		var request struct {
			Model     string       `json:"model"`
			Messages  []messageDTO `json:"messages"`
			MaxTokens int          `json:"max_completion_tokens"`
		}
		if err := json.NewDecoder(r.Body).Decode(&request); err != nil ||
			r.Method != http.MethodPost || r.URL.Path != "/v1/chat/completions" ||
			request.Model != DefaultOpenAIModel || request.MaxTokens != 80 ||
			len(request.Messages) != 2 || request.Messages[0] != (messageDTO{Role: "system", Content: "instructions"}) ||
			request.Messages[1] != (messageDTO{Role: "user", Content: "prompt"}) {
			t.Errorf("unexpected request: %+v", request)
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		_, _ = w.Write([]byte(`{"model":"gpt-4o-mini-2024-07-18","choices":[{"message":{"content":"rewritten"}}],"usage":{"prompt_tokens":12,"completion_tokens":3}}`))
	})
	transport := openAITestTransport(func(r *http.Request) (*http.Response, error) {
		response := httptest.NewRecorder()
		handler.ServeHTTP(response, r)
		return response.Result(), nil
	})

	client := NewOpenAI("test-key", "", "")
	client.http.Transport = transport
	result, err := client.Complete(context.Background(), "instructions", "prompt", 80)
	if err != nil || result != (Completion{Text: "rewritten", Model: "gpt-4o-mini-2024-07-18", Usage: Usage{InputTokens: 12, OutputTokens: 3}}) {
		t.Fatalf("got %+v, %v", result, err)
	}
	client.key = "wrong-key"
	_, err = client.Complete(context.Background(), "", "prompt", 80)
	if !errors.Is(err, ErrUnauthorized) {
		t.Fatalf("expected unauthorized, got %v", err)
	}
}
