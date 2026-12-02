// Package skill generates and validates Claude Skill packages deterministically
// (no LLM): frontmatter, name rules, size limits, and path safety.
package skill

import (
	"fmt"
	"path"
	"regexp"
	"strings"
)

const (
	MaxFileBytes  = 256 * 1024
	MaxTotalBytes = 2 * 1024 * 1024
	MaxFiles      = 50
)

var nameRe = regexp.MustCompile(`^[a-z0-9]+(-[a-z0-9]+)*$`)

type File struct {
	Path    string `json:"path"`
	Content string `json:"content"`
}

type Package struct {
	Name        string `json:"name"`
	Description string `json:"description"`
	Files       []File `json:"files"`
}

// Generate builds a minimal valid Skill from an improved prompt.
func Generate(name, description, improvedPrompt string) (Package, error) {
	md := fmt.Sprintf("---\nname: %s\ndescription: >\n  %s\n---\n\n# %s\n\n%s\n",
		name, strings.ReplaceAll(strings.TrimSpace(description), "\n", " "), name, strings.TrimSpace(improvedPrompt))
	p := Package{Name: name, Description: description, Files: []File{{Path: "SKILL.md", Content: md}}}
	if errs := Validate(p); len(errs) > 0 {
		return p, fmt.Errorf("skill tidak valid: %s", strings.Join(errs, "; "))
	}
	return p, nil
}

// Validate returns all problems found; empty means valid.
func Validate(p Package) []string {
	var errs []string
	if !nameRe.MatchString(p.Name) || len(p.Name) > 64 {
		errs = append(errs, "name harus kebab-case (a-z, 0-9, '-'), maks 64 karakter")
	}
	if strings.TrimSpace(p.Description) == "" {
		errs = append(errs, "description wajib diisi")
	}
	if len(p.Files) == 0 || len(p.Files) > MaxFiles {
		errs = append(errs, fmt.Sprintf("jumlah file harus 1..%d", MaxFiles))
	}
	total, hasSkill := 0, false
	for _, f := range p.Files {
		clean := path.Clean(f.Path)
		if clean != f.Path || strings.HasPrefix(clean, "/") || strings.HasPrefix(clean, "..") || strings.Contains(f.Path, "\\") {
			errs = append(errs, "path tidak aman: "+f.Path)
		}
		if len(f.Content) > MaxFileBytes {
			errs = append(errs, "file terlalu besar: "+f.Path)
		}
		total += len(f.Content)
		if f.Path == "SKILL.md" {
			hasSkill = true
			errs = append(errs, validateFrontmatter(f.Content, p.Name)...)
		}
	}
	if total > MaxTotalBytes {
		errs = append(errs, "total ukuran paket melebihi batas")
	}
	if !hasSkill {
		errs = append(errs, "SKILL.md wajib ada")
	}
	return errs
}

// HasScripts reports whether the package ships executable content that needs user approval.
func HasScripts(p Package) bool {
	for _, f := range p.Files {
		if strings.HasPrefix(f.Path, "scripts/") {
			return true
		}
	}
	return false
}

func validateFrontmatter(md, name string) []string {
	if !strings.HasPrefix(md, "---\n") {
		return []string{"SKILL.md harus diawali frontmatter '---'"}
	}
	end := strings.Index(md[4:], "\n---")
	if end < 0 {
		return []string{"frontmatter SKILL.md tidak ditutup"}
	}
	fm := md[4 : 4+end]
	var errs []string
	if !strings.Contains(fm, "name: "+name) {
		errs = append(errs, "frontmatter name tidak cocok dengan nama Skill")
	}
	if !strings.Contains(fm, "description:") {
		errs = append(errs, "frontmatter description hilang")
	}
	return errs
}
