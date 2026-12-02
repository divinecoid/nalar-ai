package skill

import "testing"

func TestGenerateValid(t *testing.T) {
	p, err := Generate("sales-report", "Buat laporan penjualan", "<role>Analyst</role>")
	if err != nil {
		t.Fatal(err)
	}
	if len(Validate(p)) != 0 {
		t.Fatal("expected valid")
	}
}

func TestValidateRejects(t *testing.T) {
	cases := map[string]Package{
		"bad name":  {Name: "Bad Name", Description: "x", Files: []File{{Path: "SKILL.md", Content: "---\nname: Bad Name\ndescription: x\n---\n"}}},
		"traversal": {Name: "ok", Description: "x", Files: []File{{Path: "SKILL.md", Content: "---\nname: ok\ndescription: x\n---\n"}, {Path: "../evil.sh", Content: "x"}}},
		"no skill":  {Name: "ok", Description: "x", Files: []File{{Path: "a.md", Content: "x"}}},
		"no fm":     {Name: "ok", Description: "x", Files: []File{{Path: "SKILL.md", Content: "hello"}}},
	}
	for n, p := range cases {
		if len(Validate(p)) == 0 {
			t.Errorf("%s: expected errors", n)
		}
	}
}

func TestHasScripts(t *testing.T) {
	if !HasScripts(Package{Files: []File{{Path: "scripts/validate.sh"}}}) {
		t.Fatal("expected scripts detected")
	}
}
