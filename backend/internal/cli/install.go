package cli

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"nalar-ai/backend/internal/skill"
)

const markerFile = ".nalar.json"

// Marker records that a skill directory is managed by NALAR (so we never touch foreign skills).
type Marker struct {
	Name        string    `json:"name"`
	Version     string    `json:"version"`
	Server      string    `json:"server"`
	InstalledAt time.Time `json:"installed_at"`
	HasScripts  bool      `json:"has_scripts"`
}

type InstallOpts struct {
	Dir          string // skills directory, e.g. ~/.claude/skills
	Force        bool   // overwrite a directory not managed by NALAR
	AllowScripts bool   // permit Skills that ship scripts/
	Server       string
}

type manifest struct {
	Version string `json:"version"`
	Files   []struct {
		Path   string `json:"path"`
		SHA256 string `json:"sha256"`
	} `json:"files"`
}

func sha(s string) string {
	h := sha256.Sum256([]byte(s))
	return hex.EncodeToString(h[:])
}

// verify checks the downloaded package against its manifest and the NALAR Skill rules.
// It is deliberately strict: anything unexpected aborts before touching the disk.
func verify(d *SkillDetail) (manifest, error) {
	var m manifest
	if err := json.Unmarshal(d.Manifest, &m); err != nil || m.Version == "" {
		return m, errors.New("manifest paket tidak valid")
	}
	if m.Version != d.LatestVersion {
		return m, errors.New("versi manifest tidak cocok dengan versi paket")
	}
	want := map[string]string{}
	for _, f := range m.Files {
		want[f.Path] = f.SHA256
	}
	if len(want) != len(d.Files) {
		return m, errors.New("daftar file tidak cocok dengan manifest")
	}
	pkg := skill.Package{Name: d.Name, Description: d.Description}
	for _, f := range d.Files {
		if w, ok := want[f.Path]; !ok || w != sha(f.Content) {
			return m, fmt.Errorf("checksum tidak cocok untuk %s (paket rusak atau dimodifikasi)", f.Path)
		}
		pkg.Files = append(pkg.Files, skill.File{Path: f.Path, Content: f.Content})
	}
	if errs := skill.Validate(pkg); len(errs) > 0 {
		return m, fmt.Errorf("paket Skill tidak valid: %s", strings.Join(errs, "; "))
	}
	return m, nil
}

type InstallResult struct {
	Name, Version, Path string
	Updated             bool
}

// Install downloads, verifies and atomically installs one Skill by name.
func Install(ctx context.Context, c *Client, name string, o InstallOpts) (*InstallResult, error) {
	list, err := c.ListSkills(ctx)
	if err != nil {
		return nil, err
	}
	var id string
	for _, s := range list {
		if s.Name == name {
			id = s.ID
		}
	}
	if id == "" {
		return nil, fmt.Errorf("skill %q tidak ada di library. Lihat: nalar list", name)
	}
	d, err := c.GetSkill(ctx, id)
	if err != nil {
		return nil, err
	}
	if d.Name != name {
		return nil, errors.New("server mengembalikan Skill yang berbeda dari yang diminta")
	}
	if _, err := verify(d); err != nil {
		return nil, err
	}
	pkg := skill.Package{Files: make([]skill.File, len(d.Files))}
	for i, f := range d.Files {
		pkg.Files[i] = skill.File{Path: f.Path}
	}
	hasScripts := skill.HasScripts(pkg) // computed locally; never trust only the server flag
	if hasScripts && !o.AllowScripts {
		return nil, fmt.Errorf("skill %q berisi scripts/ yang dapat dijalankan Claude. Tinjau isinya di web, lalu ulangi dengan --allow-scripts jika Anda percaya", name)
	}

	target := filepath.Join(o.Dir, d.Name)
	updated := false
	if _, err := os.Stat(target); err == nil {
		if _, merr := readMarker(target); merr != nil && !o.Force {
			return nil, fmt.Errorf("%s sudah ada dan bukan dikelola NALAR. Gunakan --force untuk menimpa", target)
		}
		updated = true
	}

	if err := os.MkdirAll(o.Dir, 0o755); err != nil {
		return nil, err
	}
	tmp, err := os.MkdirTemp(o.Dir, ".nalar-tmp-")
	if err != nil {
		return nil, err
	}
	defer os.RemoveAll(tmp)

	for _, f := range d.Files {
		dst := filepath.Join(tmp, filepath.FromSlash(f.Path))
		if rel, err := filepath.Rel(tmp, dst); err != nil || strings.HasPrefix(rel, "..") {
			return nil, fmt.Errorf("path tidak aman: %s", f.Path)
		}
		if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
			return nil, err
		}
		if err := os.WriteFile(dst, []byte(f.Content), 0o644); err != nil { // never executable
			return nil, err
		}
	}
	mk, _ := json.MarshalIndent(Marker{Name: d.Name, Version: d.LatestVersion, Server: o.Server, InstalledAt: time.Now().UTC(), HasScripts: hasScripts}, "", "  ")
	if err := os.WriteFile(filepath.Join(tmp, markerFile), mk, 0o644); err != nil {
		return nil, err
	}

	// Swap in: move the old dir aside, rename the new one in, restore on failure.
	var old string
	if updated {
		old = target + ".old-" + randHex()
		if err := os.Rename(target, old); err != nil {
			return nil, err
		}
	}
	if err := os.Rename(tmp, target); err != nil {
		if old != "" {
			_ = os.Rename(old, target)
		}
		return nil, err
	}
	if old != "" {
		_ = os.RemoveAll(old)
	}
	return &InstallResult{Name: d.Name, Version: d.LatestVersion, Path: target, Updated: updated}, nil
}

func randHex() string {
	b := make([]byte, 4)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}

func readMarker(dir string) (*Marker, error) {
	b, err := os.ReadFile(filepath.Join(dir, markerFile))
	if err != nil {
		return nil, err
	}
	var m Marker
	if err := json.Unmarshal(b, &m); err != nil || m.Name == "" {
		return nil, errors.New("marker tidak valid")
	}
	return &m, nil
}

// Installed lists NALAR-managed skills in dir.
func Installed(dir string) ([]Marker, error) {
	ents, err := os.ReadDir(dir)
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var out []Marker
	for _, e := range ents {
		if !e.IsDir() || strings.HasPrefix(e.Name(), ".") {
			continue
		}
		if m, err := readMarker(filepath.Join(dir, e.Name())); err == nil && m.Name == e.Name() {
			out = append(out, *m)
		}
	}
	return out, nil
}

// Uninstall removes a NALAR-managed skill; it refuses anything without our marker.
func Uninstall(dir, name string) error {
	if name == "" || strings.ContainsAny(name, `/\`) || strings.HasPrefix(name, ".") {
		return errors.New("nama skill tidak valid")
	}
	target := filepath.Join(dir, name)
	m, err := readMarker(target)
	if err != nil || m.Name != name {
		return fmt.Errorf("%s tidak dikelola NALAR; tidak dihapus", target)
	}
	return os.RemoveAll(target)
}
