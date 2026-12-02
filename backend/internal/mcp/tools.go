package mcp

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"nalar-ai/backend/internal/ai"
	"nalar-ai/backend/internal/aikeys"
	"nalar-ai/backend/internal/evaluator"
	"nalar-ai/backend/internal/skill"
	"nalar-ai/backend/internal/store"
)

type toolDef struct {
	Name        string         `json:"name"`
	Description string         `json:"description"`
	InputSchema map[string]any `json:"inputSchema"`
	Annotations map[string]any `json:"annotations,omitempty"`
}

func obj(props map[string]any, required ...string) map[string]any {
	s := map[string]any{"type": "object", "properties": props, "additionalProperties": false}
	if len(required) > 0 {
		s["required"] = required
	}
	return s
}

func str(desc string) map[string]any { return map[string]any{"type": "string", "description": desc} }

var toolDefs = []toolDef{
	{"improve_prompt", "Rewrite a vague prompt into a structured, enterprise-grade prompt (NALAR Framework) and score it. Uses the organization's active AI provider key; the result is saved to history.",
		obj(map[string]any{"prompt": str("The raw prompt to improve")}, "prompt"),
		map[string]any{"title": "Improve prompt", "readOnlyHint": false, "openWorldHint": true}},
	{"evaluate_prompt", "Quickly score a prompt against the 100-point NALAR rubric (offline heuristic, no LLM cost).",
		obj(map[string]any{"prompt": str("The prompt to score")}, "prompt"),
		map[string]any{"title": "Evaluate prompt", "readOnlyHint": true}},
	{"generate_skill", "Save an improved prompt as a reusable Claude Skill in the NALAR library. Same name creates a new version.",
		obj(map[string]any{
			"name":        str("kebab-case skill name, e.g. sales-report"),
			"description": str("When Claude should use this skill"),
			"prompt_id":   str("History id returned by improve_prompt (preferred)"),
			"prompt":      str("Prompt text, if no prompt_id"),
		}, "name", "description"),
		map[string]any{"title": "Generate skill", "readOnlyHint": false}},
	{"list_my_skills", "List Skills in the organization's NALAR library with latest versions.",
		obj(map[string]any{}), map[string]any{"title": "List skills", "readOnlyHint": true}},
	{"get_skill", "Get a Skill's files (SKILL.md etc.) from the library. Review any scripts before use.",
		obj(map[string]any{"skill_id": str("Skill id from list_my_skills")}, "skill_id"),
		map[string]any{"title": "Get skill", "readOnlyHint": true}},
	{"sync_skills", "Compare locally installed Skills against the library and report which need updating.",
		obj(map[string]any{"installed": map[string]any{
			"type": "array", "description": "Installed skills",
			"items": obj(map[string]any{"name": str("Skill name"), "version": str("Installed version")}, "name"),
		}}, "installed"),
		map[string]any{"title": "Sync skills", "readOnlyHint": true}},
}

type toolResult struct {
	Content []map[string]string `json:"content"`
	IsError bool                `json:"isError,omitempty"`
}

func text(s string) *toolResult {
	return &toolResult{Content: []map[string]string{{"type": "text", "text": s}}}
}

func toolErr(s string) *toolResult {
	r := text(s)
	r.IsError = true
	return r
}

func jsonText(v any) *toolResult {
	b, _ := json.MarshalIndent(v, "", "  ")
	return text(string(b))
}

func (s *Server) callTool(ctx context.Context, p principal, params json.RawMessage) (any, *rpcError) {
	var call struct {
		Name      string          `json:"name"`
		Arguments json.RawMessage `json:"arguments"`
	}
	if err := json.Unmarshal(params, &call); err != nil || call.Name == "" {
		return nil, &rpcError{-32602, "Invalid params"}
	}
	if len(call.Arguments) == 0 {
		call.Arguments = json.RawMessage("{}")
	}
	var res *toolResult
	switch call.Name {
	case "improve_prompt":
		res = s.improve(ctx, p, call.Arguments)
	case "evaluate_prompt":
		res = s.evaluate(call.Arguments)
	case "generate_skill":
		res = s.generateSkill(ctx, p, call.Arguments)
	case "list_my_skills":
		res = s.listSkills(ctx, p)
	case "get_skill":
		res = s.getSkill(ctx, p, call.Arguments)
	case "sync_skills":
		res = s.syncSkills(ctx, p, call.Arguments)
	default:
		return nil, &rpcError{-32602, "Unknown tool: " + call.Name}
	}
	return res, nil
}

func (s *Server) improve(ctx context.Context, p principal, args json.RawMessage) *toolResult {
	var in struct {
		Prompt string `json:"prompt"`
	}
	if json.Unmarshal(args, &in) != nil || strings.TrimSpace(in.Prompt) == "" {
		return toolErr("Argumen 'prompt' wajib diisi.")
	}
	if !s.rl.allow("improve:"+p.UserID, 20, time.Minute) {
		return toolErr("Terlalu banyak permintaan improve. Coba lagi sebentar lagi.")
	}
	out, err := s.Improver.Improve(ctx, p.OrgID, p.UserID, in.Prompt)
	switch {
	case errors.Is(err, aikeys.ErrNoKey):
		return toolErr("API key penyedia AI belum diatur. Minta owner/admin mengaturnya di NALAR → Settings.")
	case errors.Is(err, ai.ErrUnauthorized):
		return toolErr("API key penyedia AI ditolak. Perbarui di NALAR → Settings.")
	case err != nil:
		return toolErr("Gagal memproses prompt. Coba lagi.")
	}
	r := out.Result
	var sb strings.Builder
	fmt.Fprintf(&sb, "Skor: %d → %d/100 (%s)\n", r.Before.Total, r.After.Total, r.After.Label)
	if out.ID != "" {
		fmt.Fprintf(&sb, "History id: %s (gunakan sebagai prompt_id di generate_skill)\n", out.ID)
	}
	if r.Analysis != nil && len(r.Analysis.Ambiguities) > 0 {
		fmt.Fprintf(&sb, "Ambiguitas: %s\n", strings.Join(r.Analysis.Ambiguities, "; "))
	}
	sb.WriteString("\n--- Prompt hasil ---\n")
	sb.WriteString(r.Improved)
	return text(sb.String())
}

func (s *Server) evaluate(args json.RawMessage) *toolResult {
	var in struct {
		Prompt string `json:"prompt"`
	}
	if json.Unmarshal(args, &in) != nil || strings.TrimSpace(in.Prompt) == "" || len(in.Prompt) > 20000 {
		return toolErr("Argumen 'prompt' wajib diisi (maks 20.000 karakter).")
	}
	return jsonText(evaluator.Evaluate(in.Prompt))
}

func (s *Server) generateSkill(ctx context.Context, p principal, args json.RawMessage) *toolResult {
	var in struct {
		Name, Description, Prompt string
		PromptID                  string `json:"prompt_id"`
	}
	if json.Unmarshal(args, &in) != nil {
		return toolErr("Argumen tidak valid.")
	}
	content := in.Prompt
	var promptID *string
	if in.PromptID != "" {
		if !store.ValidID(in.PromptID) {
			return toolErr("prompt_id tidak valid.")
		}
		d, err := s.Store.GetPrompt(ctx, p.OrgID, in.PromptID)
		if err != nil {
			return toolErr("prompt_id tidak ditemukan.")
		}
		content, promptID = d.Improved, &in.PromptID
	}
	if strings.TrimSpace(content) == "" {
		return toolErr("Isi 'prompt_id' atau 'prompt'.")
	}
	pkg, err := skill.Generate(in.Name, in.Description, content)
	if err != nil {
		return toolErr(err.Error())
	}
	ws, err := s.Store.DefaultWorkspace(ctx, p.OrgID)
	if err != nil {
		return toolErr("Workspace tidak ditemukan.")
	}
	id, version, err := s.Store.SaveSkill(ctx, p.OrgID, p.UserID, ws, promptID, pkg)
	if err != nil {
		return toolErr("Gagal menyimpan Skill.")
	}
	s.Store.Audit(ctx, p.OrgID, p.UserID, "skill.save", pkg.Name+"@"+version+" via mcp")
	return jsonText(map[string]string{"skill_id": id, "name": pkg.Name, "version": version})
}

func (s *Server) listSkills(ctx context.Context, p principal) *toolResult {
	items, err := s.Store.ListSkills(ctx, p.OrgID)
	if err != nil {
		return toolErr("Gagal memuat daftar Skill.")
	}
	return jsonText(items)
}

func (s *Server) getSkill(ctx context.Context, p principal, args json.RawMessage) *toolResult {
	var in struct {
		SkillID string `json:"skill_id"`
	}
	if json.Unmarshal(args, &in) != nil || !store.ValidID(in.SkillID) {
		return toolErr("skill_id tidak valid.")
	}
	d, err := s.Store.GetSkill(ctx, p.OrgID, in.SkillID)
	if err != nil {
		return toolErr("Skill tidak ditemukan.")
	}
	var sb strings.Builder
	fmt.Fprintf(&sb, "Skill %s v%s", d.Name, d.LatestVersion)
	if d.ContainsScripts {
		sb.WriteString(" — PERINGATAN: berisi scripts/. Tinjau sebelum dijalankan; jangan dieksekusi otomatis.")
	}
	sb.WriteString("\n")
	for _, f := range d.Files {
		fmt.Fprintf(&sb, "\n=== %s ===\n%s\n", f.Path, f.Content)
	}
	return text(sb.String())
}

func (s *Server) syncSkills(ctx context.Context, p principal, args json.RawMessage) *toolResult {
	var in struct {
		Installed []struct{ Name, Version string } `json:"installed"`
	}
	if json.Unmarshal(args, &in) != nil || len(in.Installed) > 200 {
		return toolErr("Argumen 'installed' tidak valid.")
	}
	lib, err := s.Store.ListSkills(ctx, p.OrgID)
	if err != nil {
		return toolErr("Gagal memuat library.")
	}
	have := map[string]string{}
	for _, i := range in.Installed {
		have[i.Name] = i.Version
	}
	type row struct {
		Name      string `json:"name"`
		SkillID   string `json:"skill_id"`
		Installed string `json:"installed_version,omitempty"`
		Latest    string `json:"latest_version"`
		Status    string `json:"status"`
	}
	var rows []row
	for _, k := range lib {
		r := row{Name: k.Name, SkillID: k.ID, Latest: k.LatestVersion}
		switch v, ok := have[k.Name]; {
		case !ok:
			r.Status = "not_installed"
		case strings.TrimPrefix(v, "v") != k.LatestVersion:
			r.Status, r.Installed = "update_available", v
		default:
			r.Status, r.Installed = "up_to_date", v
		}
		rows = append(rows, r)
	}
	return jsonText(rows)
}
