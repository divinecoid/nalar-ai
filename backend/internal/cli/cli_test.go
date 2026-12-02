package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

type fakeSkill struct {
	id, name, version string
	files             map[string]string
	badHash           bool
}

func (f fakeSkill) detail() map[string]any {
	var files []map[string]string
	var mf []map[string]string
	hasScripts := false
	for p, c := range f.files {
		files = append(files, map[string]string{"path": p, "content": c})
		h := sha(c)
		if f.badHash {
			h = strings.Repeat("0", 64)
		}
		mf = append(mf, map[string]string{"path": p, "sha256": h})
		if strings.HasPrefix(p, "scripts/") {
			hasScripts = true
		}
	}
	return map[string]any{
		"id": f.id, "name": f.name, "description": "desc", "latest_version": f.version, "contains_scripts": hasScripts,
		"files": files, "manifest": map[string]any{"version": f.version, "files": mf},
	}
}

func server(t *testing.T, skills ...*fakeSkill) *httptest.Server {
	t.Helper()
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer nalar_test" {
			w.WriteHeader(401)
			return
		}
		write := func(v any) { _ = json.NewEncoder(w).Encode(map[string]any{"data": v, "error": nil}) }
		if r.URL.Path == "/api/v1/cli/skills" {
			var items []any
			for _, s := range skills {
				items = append(items, map[string]any{"id": s.id, "name": s.name, "description": "desc", "latest_version": s.version})
			}
			write(map[string]any{"items": items})
			return
		}
		for _, s := range skills {
			if r.URL.Path == "/api/v1/cli/skills/"+s.id {
				write(s.detail())
				return
			}
		}
		w.WriteHeader(404)
	}))
}

const skillMD = "---\nname: sales-report\ndescription: >\n  desc\n---\n\n# x\n"

func TestInstallUpdateUninstall(t *testing.T) {
	sk := &fakeSkill{id: "1", name: "sales-report", version: "1.0.0", files: map[string]string{"SKILL.md": skillMD, "references/a.md": "ref"}}
	srv := server(t, sk)
	defer srv.Close()
	c := NewClient(srv.URL, "nalar_test")
	dir := t.TempDir()
	ctx := context.Background()

	r, err := Install(ctx, c, "sales-report", InstallOpts{Dir: dir, Server: srv.URL})
	if err != nil || r.Updated {
		t.Fatalf("install: %v %+v", err, r)
	}
	if b, _ := os.ReadFile(filepath.Join(dir, "sales-report", "references", "a.md")); string(b) != "ref" {
		t.Fatal("file not written")
	}
	ms, _ := Installed(dir)
	if len(ms) != 1 || ms[0].Version != "1.0.0" {
		t.Fatalf("installed=%v", ms)
	}

	sk.version = "1.1.0" // new version on server
	r, err = Install(ctx, c, "sales-report", InstallOpts{Dir: dir, Server: srv.URL})
	if err != nil || !r.Updated || r.Version != "1.1.0" {
		t.Fatalf("update: %v %+v", err, r)
	}
	if entries, _ := os.ReadDir(dir); len(entries) != 1 {
		t.Fatalf("leftover temp/old dirs: %v", entries)
	}

	if err := Uninstall(dir, "sales-report"); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(dir, "sales-report")); !os.IsNotExist(err) {
		t.Fatal("not removed")
	}
}

func TestRejectsChecksumMismatch(t *testing.T) {
	srv := server(t, &fakeSkill{id: "1", name: "sales-report", version: "1.0.0", files: map[string]string{"SKILL.md": skillMD}, badHash: true})
	defer srv.Close()
	dir := t.TempDir()
	_, err := Install(context.Background(), NewClient(srv.URL, "nalar_test"), "sales-report", InstallOpts{Dir: dir})
	if err == nil || !strings.Contains(err.Error(), "checksum") {
		t.Fatalf("err=%v", err)
	}
	if entries, _ := os.ReadDir(dir); len(entries) != 0 {
		t.Fatal("disk touched despite failure")
	}
}

func TestScriptsRequireOptIn(t *testing.T) {
	srv := server(t, &fakeSkill{id: "1", name: "sales-report", version: "1.0.0", files: map[string]string{"SKILL.md": skillMD, "scripts/run.sh": "echo hi"}})
	defer srv.Close()
	c := NewClient(srv.URL, "nalar_test")
	dir := t.TempDir()
	if _, err := Install(context.Background(), c, "sales-report", InstallOpts{Dir: dir}); err == nil || !strings.Contains(err.Error(), "--allow-scripts") {
		t.Fatalf("err=%v", err)
	}
	if _, err := Install(context.Background(), c, "sales-report", InstallOpts{Dir: dir, AllowScripts: true}); err != nil {
		t.Fatal(err)
	}
	fi, _ := os.Stat(filepath.Join(dir, "sales-report", "scripts", "run.sh"))
	if fi.Mode()&0o111 != 0 {
		t.Fatal("script must not be executable")
	}
}

func TestRefusesForeignDirectoryAndUninstall(t *testing.T) {
	srv := server(t, &fakeSkill{id: "1", name: "sales-report", version: "1.0.0", files: map[string]string{"SKILL.md": skillMD}})
	defer srv.Close()
	dir := t.TempDir()
	foreign := filepath.Join(dir, "sales-report")
	_ = os.MkdirAll(foreign, 0o755)
	_ = os.WriteFile(filepath.Join(foreign, "mine.txt"), []byte("keep"), 0o644)
	c := NewClient(srv.URL, "nalar_test")
	if _, err := Install(context.Background(), c, "sales-report", InstallOpts{Dir: dir}); err == nil {
		t.Fatal("overwrote a foreign skill without --force")
	}
	if err := Uninstall(dir, "sales-report"); err == nil {
		t.Fatal("uninstalled a foreign skill")
	}
	for _, bad := range []string{"../x", "a/b", ".hidden", ""} {
		if Uninstall(dir, bad) == nil {
			t.Fatalf("accepted %q", bad)
		}
	}
	if _, err := os.Stat(filepath.Join(foreign, "mine.txt")); err != nil {
		t.Fatal("foreign file lost")
	}
}

func TestUnknownSkillAndBadToken(t *testing.T) {
	srv := server(t)
	defer srv.Close()
	if _, err := Install(context.Background(), NewClient(srv.URL, "nalar_test"), "nope", InstallOpts{Dir: t.TempDir()}); err == nil {
		t.Fatal("expected not found")
	}
	if _, err := NewClient(srv.URL, "nalar_wrong").ListSkills(context.Background()); err == nil || !strings.Contains(err.Error(), "token ditolak") {
		t.Fatalf("err=%v", err)
	}
}

func TestNoRedirectFollowing(t *testing.T) {
	leaked := false
	evil := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { leaked = true }))
	defer evil.Close()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { http.Redirect(w, r, evil.URL, 302) }))
	defer srv.Close()
	_, _ = NewClient(srv.URL, "nalar_test").ListSkills(context.Background())
	if leaked {
		t.Fatal("followed redirect with token")
	}
}

func TestNormalizeServer(t *testing.T) {
	ok := map[string]string{"https://nalar.example.com/": "https://nalar.example.com", "http://localhost:8080": "http://localhost:8080"}
	for in, want := range ok {
		if got, err := NormalizeServer(in); err != nil || got != want {
			t.Errorf("%s -> %q %v", in, got, err)
		}
	}
	for _, bad := range []string{"http://nalar.example.com", "ftp://x", "https://u:p@x.com", "nalar", ""} {
		if _, err := NormalizeServer(bad); err == nil {
			t.Errorf("accepted %q", bad)
		}
	}
}

func TestRunHelpAndUnknown(t *testing.T) {
	var out, errb bytes.Buffer
	env := Env{In: strings.NewReader(""), Out: &out, Err: &errb}
	if Run(nil, env) != 0 || !strings.Contains(out.String(), "install <nama>") {
		t.Fatal("help")
	}
	t.Setenv("NALAR_SERVER", "http://localhost:1")
	t.Setenv("NALAR_TOKEN", "nalar_x")
	if Run([]string{"bogus"}, env) == 0 {
		t.Fatal("unknown command should fail")
	}
}
