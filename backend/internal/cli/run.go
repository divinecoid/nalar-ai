package cli

import (
	"bufio"
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"text/tabwriter"
	"time"

	"golang.org/x/term"
)

const Version = "0.1.0"

const usage = `nalar — pasang Skill NALAR AI ke Claude Code

Perintah:
  login --server <url>        simpan server & token (token dari Web → Settings → Akses MCP)
  logout                      hapus kredensial tersimpan
  list                        daftar Skill di library + status instalasi
  install <nama>              pasang Skill   [--project] [--dir D] [--force] [--allow-scripts]
  status                      Skill terpasang dan apakah ada update
  update [nama]               perbarui Skill terpasang  [--project] [--dir D] [--allow-scripts]
  uninstall <nama>            hapus Skill yang dikelola NALAR  [--project] [--dir D] [--yes]
  version

Default lokasi: ~/.claude/skills (personal). --project memakai ./.claude/skills.
Env: NALAR_SERVER, NALAR_TOKEN (menimpa file konfigurasi).`

type Env struct {
	In  io.Reader
	Out io.Writer
	Err io.Writer
}

type common struct {
	project, force, allowScripts, yes bool
	dir, server                       string
}

func newFlags(name string, c *common, env Env) *flag.FlagSet {
	fs := flag.NewFlagSet(name, flag.ContinueOnError)
	fs.SetOutput(env.Err)
	fs.BoolVar(&c.project, "project", false, "pakai ./.claude/skills")
	fs.BoolVar(&c.force, "force", false, "timpa direktori yang bukan dikelola NALAR")
	fs.BoolVar(&c.allowScripts, "allow-scripts", false, "izinkan Skill yang berisi scripts/")
	fs.BoolVar(&c.yes, "yes", false, "lewati konfirmasi")
	fs.StringVar(&c.dir, "dir", "", "direktori skills kustom")
	fs.StringVar(&c.server, "server", "", "URL server NALAR")
	return fs
}

// parse supports flags before or after positional args.
func parse(fs *flag.FlagSet, args []string) ([]string, error) {
	var pos []string
	for len(args) > 0 {
		if err := fs.Parse(args); err != nil {
			return nil, err
		}
		args = fs.Args()
		if len(args) > 0 {
			pos = append(pos, args[0])
			args = args[1:]
		}
	}
	return pos, nil
}

func skillsDir(c common) (string, error) {
	switch {
	case c.dir != "":
		return filepath.Abs(c.dir)
	case c.project:
		return filepath.Abs(filepath.Join(".claude", "skills"))
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, ".claude", "skills"), nil
}

// Run executes the CLI and returns the process exit code.
func Run(args []string, env Env) int {
	if len(args) == 0 || args[0] == "-h" || args[0] == "--help" || args[0] == "help" {
		fmt.Fprintln(env.Out, usage)
		return 0
	}
	if err := dispatch(args[0], args[1:], env); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return 0
		}
		fmt.Fprintln(env.Err, "Error:", err)
		return 1
	}
	return 0
}

func dispatch(cmd string, args []string, env Env) error {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	var c common
	fs := newFlags(cmd, &c, env)
	pos, err := parse(fs, args)
	if err != nil {
		return err
	}
	switch cmd {
	case "version":
		fmt.Fprintln(env.Out, "nalar", Version)
		return nil
	case "login":
		return login(ctx, c, env)
	case "logout":
		if err := DeleteConfig(); err != nil {
			return err
		}
		fmt.Fprintln(env.Out, "Kredensial dihapus.")
		return nil
	}

	cfg, err := LoadConfig()
	if err != nil {
		return err
	}
	cl := NewClient(cfg.Server, cfg.Token)
	dir, err := skillsDir(c)
	if err != nil {
		return err
	}
	opts := InstallOpts{Dir: dir, Force: c.force, AllowScripts: c.allowScripts, Server: cfg.Server}

	switch cmd {
	case "list":
		return list(ctx, cl, dir, env)
	case "install":
		if len(pos) != 1 {
			return errors.New("pemakaian: nalar install <nama>")
		}
		r, err := Install(ctx, cl, pos[0], opts)
		if err != nil {
			return err
		}
		fmt.Fprintf(env.Out, "✓ %s v%s terpasang di %s\n  Mulai ulang/refresh sesi Claude Code agar Skill terbaca.\n", r.Name, r.Version, r.Path)
		return nil
	case "status":
		return status(ctx, cl, dir, env)
	case "update":
		return update(ctx, cl, dir, pos, opts, env)
	case "uninstall":
		if len(pos) != 1 {
			return errors.New("pemakaian: nalar uninstall <nama>")
		}
		if !c.yes && !confirm(env, fmt.Sprintf("Hapus skill %q dari %s?", pos[0], dir)) {
			return errors.New("dibatalkan")
		}
		if err := Uninstall(dir, pos[0]); err != nil {
			return err
		}
		fmt.Fprintf(env.Out, "✓ %s dihapus.\n", pos[0])
		return nil
	}
	fmt.Fprintln(env.Err, usage)
	return fmt.Errorf("perintah tidak dikenal: %s", cmd)
}

func confirm(env Env, q string) bool {
	fmt.Fprintf(env.Out, "%s [y/N] ", q)
	line, _ := bufio.NewReader(env.In).ReadString('\n')
	a := strings.ToLower(strings.TrimSpace(line))
	return a == "y" || a == "yes"
}

func login(ctx context.Context, c common, env Env) error {
	server := c.server
	if server == "" {
		server = os.Getenv("NALAR_SERVER")
	}
	if server == "" {
		return errors.New("pemakaian: nalar login --server <url>")
	}
	server, err := NormalizeServer(server)
	if err != nil {
		return err
	}
	token := os.Getenv("NALAR_TOKEN")
	if token == "" {
		fmt.Fprint(env.Out, "Token (nalar_…): ")
		if f, ok := env.In.(*os.File); ok && term.IsTerminal(int(f.Fd())) {
			b, err := term.ReadPassword(int(f.Fd())) // no echo
			fmt.Fprintln(env.Out)
			if err != nil {
				return err
			}
			token = string(b)
		} else {
			line, _ := bufio.NewReader(env.In).ReadString('\n')
			token = line
		}
	}
	token = strings.TrimSpace(token)
	if !strings.HasPrefix(token, "nalar_") {
		return errors.New("format token tidak dikenali (harus diawali nalar_)")
	}
	if _, err := NewClient(server, token).ListSkills(ctx); err != nil { // validate before saving
		return err
	}
	if err := SaveConfig(Config{Server: server, Token: token}); err != nil {
		return err
	}
	fmt.Fprintln(env.Out, "✓ Login berhasil. Coba: nalar list")
	return nil
}

func list(ctx context.Context, cl *Client, dir string, env Env) error {
	skills, err := cl.ListSkills(ctx)
	if err != nil {
		return err
	}
	have := installedMap(dir)
	tw := tabwriter.NewWriter(env.Out, 0, 4, 2, ' ', 0)
	fmt.Fprintln(tw, "NAMA\tVERSI\tSTATUS\tCATATAN")
	for _, s := range skills {
		st, note := "belum terpasang", ""
		if m, ok := have[s.Name]; ok {
			st = "terpasang v" + m.Version
			if m.Version != s.LatestVersion {
				st = "update tersedia (v" + m.Version + ")"
			}
		}
		if s.ContainsScripts {
			note = "berisi scripts"
		}
		fmt.Fprintf(tw, "%s\tv%s\t%s\t%s\n", s.Name, s.LatestVersion, st, note)
	}
	return tw.Flush()
}

func installedMap(dir string) map[string]Marker {
	m := map[string]Marker{}
	ms, _ := Installed(dir)
	for _, x := range ms {
		m[x.Name] = x
	}
	return m
}

func status(ctx context.Context, cl *Client, dir string, env Env) error {
	ms, err := Installed(dir)
	if err != nil {
		return err
	}
	if len(ms) == 0 {
		fmt.Fprintf(env.Out, "Belum ada Skill NALAR terpasang di %s\n", dir)
		return nil
	}
	skills, err := cl.ListSkills(ctx)
	if err != nil {
		return err
	}
	latest := map[string]string{}
	for _, s := range skills {
		latest[s.Name] = s.LatestVersion
	}
	sort.Slice(ms, func(i, j int) bool { return ms[i].Name < ms[j].Name })
	for _, m := range ms {
		switch l, ok := latest[m.Name]; {
		case !ok:
			fmt.Fprintf(env.Out, "%s v%s — tidak ada lagi di library\n", m.Name, m.Version)
		case l != m.Version:
			fmt.Fprintf(env.Out, "%s v%s — update tersedia: v%s\n", m.Name, m.Version, l)
		default:
			fmt.Fprintf(env.Out, "%s v%s — terbaru\n", m.Name, m.Version)
		}
	}
	return nil
}

func update(ctx context.Context, cl *Client, dir string, names []string, o InstallOpts, env Env) error {
	ms, err := Installed(dir)
	if err != nil {
		return err
	}
	skills, err := cl.ListSkills(ctx)
	if err != nil {
		return err
	}
	latest := map[string]string{}
	for _, s := range skills {
		latest[s.Name] = s.LatestVersion
	}
	want := map[string]bool{}
	for _, n := range names {
		want[n] = true
	}
	done, failed := 0, 0
	for _, m := range ms {
		if len(want) > 0 && !want[m.Name] {
			continue
		}
		if l, ok := latest[m.Name]; !ok || l == m.Version {
			continue
		}
		r, err := Install(ctx, cl, m.Name, o)
		if err != nil {
			fmt.Fprintf(env.Err, "✗ %s: %v\n", m.Name, err)
			failed++
			continue
		}
		fmt.Fprintf(env.Out, "✓ %s v%s → v%s\n", m.Name, m.Version, r.Version)
		done++
	}
	if done == 0 && failed == 0 {
		fmt.Fprintln(env.Out, "Semua Skill sudah terbaru.")
	}
	if failed > 0 {
		return fmt.Errorf("%d skill gagal diperbarui", failed)
	}
	return nil
}
