package mcp

import (
	"context"
	"encoding/json"
	"strings"
	"testing"
	"time"
)

func call(t *testing.T, s *Server, body string) (int, map[string]any) {
	t.Helper()
	status, out := s.Dispatch(context.Background(), principal{"o", "u"}, []byte(body))
	var m map[string]any
	if out != nil {
		if err := json.Unmarshal(out, &m); err != nil {
			t.Fatalf("bad json: %s", out)
		}
	}
	return status, m
}

func TestInitializeNegotiatesVersion(t *testing.T) {
	s := &Server{}
	_, m := call(t, s, `{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2025-03-26"}}`)
	if m["result"].(map[string]any)["protocolVersion"] != "2025-03-26" {
		t.Fatalf("%v", m)
	}
	_, m = call(t, s, `{"jsonrpc":"2.0","id":2,"method":"initialize","params":{"protocolVersion":"1999-01-01"}}`)
	if m["result"].(map[string]any)["protocolVersion"] != supportedVersions[0] {
		t.Fatalf("%v", m)
	}
}

func TestNotificationsAndResponsesGet202(t *testing.T) {
	s := &Server{}
	if st, m := call(t, s, `{"jsonrpc":"2.0","method":"notifications/initialized"}`); st != 202 || m != nil {
		t.Fatalf("%d %v", st, m)
	}
	if st, _ := call(t, s, `{"jsonrpc":"2.0","id":3,"result":{}}`); st != 202 {
		t.Fatalf("%d", st)
	}
}

func TestToolsList(t *testing.T) {
	_, m := call(t, &Server{}, `{"jsonrpc":"2.0","id":1,"method":"tools/list"}`)
	tools := m["result"].(map[string]any)["tools"].([]any)
	if len(tools) != 6 {
		t.Fatalf("got %d tools", len(tools))
	}
	for _, x := range tools {
		tm := x.(map[string]any)
		if tm["inputSchema"].(map[string]any)["type"] != "object" {
			t.Fatalf("bad schema %v", tm["name"])
		}
	}
}

func TestErrors(t *testing.T) {
	s := &Server{}
	if st, _ := call(t, s, `not json`); st != 400 {
		t.Fatalf("parse error status %d", st)
	}
	_, m := call(t, s, `{"jsonrpc":"2.0","id":1,"method":"nope"}`)
	if m["error"].(map[string]any)["code"].(float64) != -32601 {
		t.Fatalf("%v", m)
	}
	_, m = call(t, s, `{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"rm_rf"}}`)
	if m["error"].(map[string]any)["code"].(float64) != -32602 {
		t.Fatalf("%v", m)
	}
}

func TestEvaluateToolAndValidation(t *testing.T) {
	s := &Server{}
	_, m := call(t, s, `{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"evaluate_prompt","arguments":{"prompt":"buat laporan"}}}`)
	r := m["result"].(map[string]any)
	if r["isError"] == true || !strings.Contains(r["content"].([]any)[0].(map[string]any)["text"].(string), `"total"`) {
		t.Fatalf("%v", r)
	}
	_, m = call(t, s, `{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"evaluate_prompt","arguments":{}}}`)
	if m["result"].(map[string]any)["isError"] != true {
		t.Fatalf("missing arg should be a tool error: %v", m)
	}
}

func TestOriginCheck(t *testing.T) {
	s := &Server{AllowedOrigins: []string{"http://localhost:5173"}}
	if !s.originAllowed("") || !s.originAllowed("http://localhost:5173") || s.originAllowed("https://evil.example") {
		t.Fatal("origin policy wrong")
	}
}

func TestRateLimiter(t *testing.T) {
	var r rateLimiter
	for i := 0; i < 3; i++ {
		if !r.allow("u", 3, time.Minute) {
			t.Fatal("blocked early")
		}
	}
	if r.allow("u", 3, time.Minute) || !r.allow("other", 3, time.Minute) {
		t.Fatal("limiter wrong")
	}
}

func TestTokenHashing(t *testing.T) {
	a, _ := newToken()
	b, _ := newToken()
	if a == b || !strings.HasPrefix(a, tokenPrefix) || hashToken(a) == a || len(hashToken(a)) != 64 {
		t.Fatal("token generation/hash wrong")
	}
}
