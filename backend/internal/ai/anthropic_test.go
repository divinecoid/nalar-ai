package ai

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestAnthropicComplete(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/messages" || r.Header.Get("x-api-key") != "k" || r.Header.Get("anthropic-version") == "" {
			http.Error(w, "bad request", 400)
			return
		}
		var in msgReq
		_ = json.NewDecoder(r.Body).Decode(&in)
		if in.Model != "m" || in.System != "sys" || in.Messages[0].Content != "hi" {
			http.Error(w, "bad body", 400)
			return
		}
		_, _ = w.Write([]byte(`{"model":"m-1","usage":{"input_tokens":12,"output_tokens":3},"content":[{"type":"text","text":"hello"}]}`))
	}))
	defer srv.Close()

	out, err := NewAnthropic("k", "m", srv.URL).Complete(context.Background(), "sys", "hi", 10)
	if err != nil || out.Text != "hello" || out.Model != "m-1" || out.Usage.InputTokens != 12 || out.Usage.OutputTokens != 3 {
		t.Fatalf("out=%+v err=%v", out, err)
	}
}

func TestAnthropicErrorDoesNotLeakKey(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(401)
		_, _ = w.Write([]byte(`{"error":{"type":"authentication_error","message":"invalid x-api-key"}}`))
	}))
	defer srv.Close()

	_, err := NewAnthropic("SECRET-KEY", "m", srv.URL).Complete(context.Background(), "", "hi", 10)
	if err == nil || strings.Contains(err.Error(), "SECRET-KEY") {
		t.Fatalf("err=%v", err)
	}
}
