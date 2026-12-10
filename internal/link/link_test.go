package link

import (
	"context"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/arbourd/dotfiles/internal/env/envtest"
	"github.com/arbourd/dotfiles/internal/install"
	"github.com/arbourd/dotfiles/internal/merge"
	"github.com/arbourd/dotfiles/internal/repo"
	"github.com/arbourd/dotfiles/internal/ui"
)

func repoRoot(t testing.TB) string {
	t.Helper()
	wd, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	return filepath.Dir(filepath.Dir(wd))
}

func setup(t *testing.T, dir string) (*ui.UI, *envtest.Env) {
	t.Helper()
	e := envtest.New(t)
	return ui.New(e.Env, dir, false), e
}

func runLink(t *testing.T, u *ui.UI) {
	t.Helper()
	if err := Link(context.Background(), u); err != nil {
		t.Fatalf("Link: %v", err)
	}
}

func assertLink(t *testing.T, link, target string) {
	t.Helper()
	got, err := os.Readlink(link)
	if err != nil {
		t.Fatalf("not a symlink: %s: %v", link, err)
	}
	if got != target {
		t.Errorf("%s -> %s, want %s", link, got, target)
	}
}

func perm(t *testing.T, p string) fs.FileMode {
	t.Helper()
	fi, err := os.Stat(p)
	if err != nil {
		t.Fatal(err)
	}
	return fi.Mode().Perm()
}

func TestLinkCreatesDotfileSymlinks(t *testing.T) {
	t.Parallel()
	d := repoRoot(t)
	u, e := setup(t, d)
	runLink(t, u)
	h := e.Home

	links := [][2]string{
		{".bash_profile", "config/sh/.shrc"},
		{".bashrc", "config/sh/.shrc"},
		{".zshrc", "config/sh/.shrc"},
		{".config/fish/config.fish", "config/sh/config.fish"},
		{".config/fish/fish_plugins", "config/sh/fish_plugins"},
		{"Library/Application Support/nushell/config.nu", "config/sh/config.nu"},
		{".config/ghostty/config", "config/ghostty/config"},
		{".config/git/config", "config/git/config"},
		{".config/git/gitignore", "config/git/gitignore"},
		{"Library/Application Support/lazygit/config.yml", "config/lazygit/config.yml"},
		{".gnupg/gpg-agent.conf", "config/gpg/gpg-agent.conf"},
		{".ssh/config", "config/ssh/config"},
		{".config/nvim/init.lua", "config/nvim/init.lua"},
		{".vim/vimrc", "config/vim/vimrc"},
		{".config/zed/settings.json", "config/zed/settings.json"},
	}
	for _, l := range links {
		assertLink(t, filepath.Join(h, l[0]), filepath.Join(d, l[1]))
	}
	fns, _ := filepath.Glob(filepath.Join(d, "config/sh/functions/*.fish"))
	for _, fn := range fns {
		assertLink(t, filepath.Join(h, ".config/fish/functions", filepath.Base(fn)), fn)
	}

	for _, dir := range []string{".gnupg", ".ssh"} {
		if got := perm(t, filepath.Join(h, dir)); got != 0o700 {
			t.Errorf("%s mode = %v", dir, got)
		}
	}
	for _, f := range []string{".config/fish/private.fish", ".config/git/private"} {
		if got := perm(t, filepath.Join(h, f)); got != 0o600 {
			t.Errorf("%s mode = %v", f, got)
		}
	}
	if !strings.Contains(e.Out.String(), "Run dot merge to merge settings") {
		t.Errorf("missing final log:\n%s", e.Out)
	}
}

func TestLinkIsIdempotentAndPreservesPrivateFiles(t *testing.T) {
	t.Parallel()
	d := repoRoot(t)
	u, e := setup(t, d)
	h := e.Home
	runLink(t, u)
	for _, f := range []string{".config/fish/private.fish", ".config/git/private"} {
		if err := os.WriteFile(filepath.Join(h, f), []byte("secret\n"), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	runLink(t, u)

	assertLink(t, filepath.Join(h, ".zshrc"), filepath.Join(d, "config/sh/.shrc"))
	assertLink(t, filepath.Join(h, ".claude/AGENTS.md"), filepath.Join(d, "config/agents/AGENTS.md"))
	if _, err := os.Stat(filepath.Join(d, "config/agents/claude/CLAUDE.md")); err == nil {
		assertLink(t, filepath.Join(h, ".claude/CLAUDE.md"), filepath.Join(d, "config/agents/claude/CLAUDE.md"))
	}
	for _, f := range []string{".config/fish/private.fish", ".config/git/private"} {
		b, _ := os.ReadFile(filepath.Join(h, f))
		if string(b) != "secret\n" {
			t.Errorf("%s = %q", f, b)
		}
	}
	if _, err := os.Lstat(filepath.Join(h, ".claude/skills/skills")); err == nil {
		t.Error("skills linked into itself")
	}
}

func touch(t *testing.T, p string, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

// A whole-dir skills alias into the layout before config/ dangles after the move.
// Linking must replace it with a real dir, not recreate skills/ inside the repo.
func TestLinkAgentsReplacesStaleSkillsAlias(t *testing.T) {
	t.Parallel()
	u, e := setup(t, "")
	h := e.Home
	m := filepath.Join(h, "repo-mock")
	u.Dir = m
	touch(t, filepath.Join(m, "config/agents/AGENTS.md"), "")
	touch(t, filepath.Join(m, "config/skills/skill-a/SKILL.md"), "")
	touch(t, filepath.Join(m, "config/skills/skill-b/SKILL.md"), "")
	if err := os.MkdirAll(filepath.Join(h, ".claude"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(filepath.Join(m, "skills"), filepath.Join(h, ".claude/skills")); err != nil {
		t.Fatal(err)
	}

	if err := linkAgents(u); err != nil {
		t.Fatal(err)
	}

	if fi, err := os.Lstat(filepath.Join(h, ".claude/skills")); err != nil || !fi.IsDir() {
		t.Errorf("~/.claude/skills is not a real dir: %v", err)
	}
	if _, err := os.Lstat(filepath.Join(m, "skills")); err == nil {
		t.Error("linking recreated skills/ inside the repo")
	}
	for _, s := range []string{"skill-a", "skill-b"} {
		assertLink(t, filepath.Join(h, ".claude/skills", s), filepath.Join(m, "config", "skills", s))
	}
}

func TestLinkAgentsCreatesSymlinksWithRenaming(t *testing.T) {
	t.Parallel()
	u, e := setup(t, "")
	h := e.Home
	m := filepath.Join(h, "repo-mock")
	u.Dir = m
	a := filepath.Join(m, "config", "agents")
	for _, f := range []string{"AGENTS.md", "claude/CLAUDE.md", "claude/statusline.nu", "codex/config.toml"} {
		touch(t, filepath.Join(a, f), "")
	}
	for _, f := range []string{"config/skills/skill-a/SKILL.md", "config/skills/skill-b/SKILL.md"} {
		touch(t, filepath.Join(m, f), "")
	}
	skipped := []string{"config/agents/claude/.DS_Store", "config/skills/README.md", "config/skills/.hidden/SKILL.md"}
	for _, f := range skipped {
		touch(t, filepath.Join(m, f), "")
	}
	touch(t, filepath.Join(a, "claude/settings.jsonc"), "{}\n")
	touch(t, filepath.Join(a, "claude/config.jsonc"), "{}\n")

	if err := linkAgents(u); err != nil {
		t.Fatal(err)
	}

	assertLink(t, filepath.Join(h, ".claude/statusline.nu"), filepath.Join(a, "claude/statusline.nu"))
	assertLink(t, filepath.Join(h, ".claude/CLAUDE.md"), filepath.Join(a, "claude/CLAUDE.md"))
	for _, f := range []string{".claude/settings.jsonc", ".claude/config.jsonc"} {
		if _, err := os.Lstat(filepath.Join(h, f)); err == nil {
			t.Errorf("%s should not be linked", f)
		}
	}
	for _, s := range []string{"skill-a", "skill-b"} {
		assertLink(t, filepath.Join(h, ".claude/skills", s), filepath.Join(m, "config", "skills", s))
		assertLink(t, filepath.Join(h, ".agents/skills", s), filepath.Join(m, "config", "skills", s))
	}
	for _, f := range []string{".claude/AGENTS.md", ".gemini/GEMINI.md", ".codex/AGENTS.md", ".pi/agent/AGENTS.md"} {
		assertLink(t, filepath.Join(h, f), filepath.Join(a, "AGENTS.md"))
	}
	err := filepath.WalkDir(h, func(p string, de fs.DirEntry, err error) error {
		if err != nil || de.Type()&fs.ModeSymlink == 0 {
			return err
		}
		target, _ := os.Readlink(p)
		for _, f := range skipped {
			if target == filepath.Join(m, f) || target == filepath.Join(m, filepath.Dir(f)) && filepath.Base(filepath.Dir(f)) == ".hidden" {
				t.Errorf("%s links to %s, which the filters should skip", p, target)
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

func TestCleanCoversEveryLinkedDirectory(t *testing.T) {
	t.Parallel()
	d := repoRoot(t)
	u, e := setup(t, d)
	h := e.Home

	// Every dir link writes into must be cleaned, or its stale links pile up.
	// Repo-wide links are cleaned from CleanDirs, agent links from CleanAgentDirs.
	runLink(t, u)
	links := 0
	err := filepath.WalkDir(h, func(p string, de fs.DirEntry, err error) error {
		if err != nil || de.Type()&fs.ModeSymlink == 0 {
			return err
		}
		target, err := os.Readlink(p)
		if err != nil || !strings.HasPrefix(target, d+"/") {
			return err
		}
		links++
		rel, _ := filepath.Rel(h, filepath.Dir(p))
		if rel == "." {
			rel = ""
		}
		lists := CleanDirs
		if strings.HasPrefix(target, filepath.Join(d, "config", "agents")+"/") {
			lists = CleanAgentDirs
		}
		if !slices.Contains(lists, rel) {
			t.Errorf("%s links into %q, which is not cleaned", target, rel)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if links < 20 {
		t.Fatalf("found %d links; did Link run?", links)
	}

	mkStale := func(dirs []string, target string) {
		for _, rel := range dirs {
			dir := filepath.Join(h, rel)
			if err := os.MkdirAll(dir, 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.Symlink(target, filepath.Join(dir, "stale")); err != nil {
				t.Fatal(err)
			}
			if err := os.Symlink("/nonexistent-outside-prefix", filepath.Join(dir, "dangling-external")); err != nil {
				t.Fatal(err)
			}
		}
	}
	mkStale(CleanDirs, filepath.Join(d, "nonexistent"))
	mkStale(CleanAgentDirs, filepath.Join(d, "agents/nonexistent"))

	if err := Clean(context.Background(), u); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(e.Out.String(), "removed") {
		t.Errorf("no removal reported:\n%s", e.Out)
	}
	for _, rel := range append(slices.Clone(CleanDirs), CleanAgentDirs...) {
		dir := filepath.Join(h, rel)
		if _, err := os.Lstat(filepath.Join(dir, "stale")); err == nil {
			t.Errorf("stale link survived in %s", dir)
		}
		if _, err := os.Lstat(filepath.Join(dir, "dangling-external")); err != nil {
			t.Errorf("external link removed in %s", dir)
		}
	}
}

// Link must clean stale links itself; paths.TestCleanDir covers the unit.
func TestLinkRemovesStaleLinks(t *testing.T) {
	t.Parallel()
	u, e := setup(t, "")
	h := e.Home
	m := filepath.Join(h, "repo-mock")
	u.Dir = m
	touch(t, filepath.Join(m, "config/sh/.shrc"), "")
	touch(t, filepath.Join(m, "config/agents/AGENTS.md"), "")
	stale := map[string]string{
		".ssh/stale":         filepath.Join(m, "config/ssh/gone"),
		".claude/skills/old": filepath.Join(m, "config/skills/gone"),
	}
	for rel, target := range stale {
		p := filepath.Join(h, rel)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.Symlink(target, p); err != nil {
			t.Fatal(err)
		}
	}
	runLink(t, u)

	for rel := range stale {
		if _, err := os.Lstat(filepath.Join(h, rel)); err == nil {
			t.Errorf("stale link %s survived Link", rel)
		}
	}
	assertLink(t, filepath.Join(h, ".zshrc"), filepath.Join(m, "config/sh/.shrc"))
}

func TestLinkDoesNotMergeSettings(t *testing.T) {
	t.Parallel()
	u, e := setup(t, "")
	h := e.Home
	m := filepath.Join(h, "repo-mock")
	u.Dir = m
	touch(t, filepath.Join(m, "config/agents/claude/config.jsonc"), "{}\n")
	touch(t, filepath.Join(m, "config/agents/claude/settings.jsonc"), "{\"theme\":\"dark\"}\n")
	touch(t, filepath.Join(m, "config/agents/codex/config.toml"), "")
	touch(t, filepath.Join(m, "config/sh/.shrc"), "")
	runLink(t, u)

	// dot merge owns these; linking them would let the app rewrite the repo.
	for _, f := range []string{".claude/settings.jsonc", ".claude/config.jsonc", ".claude/settings.json", ".codex/config.toml"} {
		if _, err := os.Lstat(filepath.Join(h, f)); err == nil {
			t.Errorf("%s exists", f)
		}
	}
	if len(e.Fake.Lines()) != 0 {
		t.Errorf("commands ran: %v", e.Fake.Lines())
	}
}

// snapshot maps HOME-relative symlink paths to targets, replacing the repo prefix with "REPO".
func snapshot(t *testing.T, home, repo string) map[string]string {
	t.Helper()
	out := map[string]string{}
	err := filepath.WalkDir(home, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.Type()&fs.ModeSymlink == 0 {
			return nil
		}
		target, err := os.Readlink(p)
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(home, p)
		out[rel] = strings.Replace(target, repo, "REPO", 1)
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return out
}

// TestSparseCloneHasEveryRuntimePath checks both directions of the sparse allowlist: everything
// dot uses is checked out, and everything checked out is used. It clones the committed tree
// (HEAD) of the enclosing repository, so it needs .git and ignores uncommitted files.
func TestSparseCloneHasEveryRuntimePath(t *testing.T) {
	t.Parallel()
	root := repoRoot(t)
	clone := filepath.Join(t.TempDir(), "dotfiles")
	git := func(args ...string) {
		t.Helper()
		if out, err := exec.Command("git", args...).CombinedOutput(); err != nil {
			t.Fatalf("git %s: %v\n%s", strings.Join(args, " "), err, out)
		}
	}
	git("clone", "-q", "--no-checkout", root, clone)
	git(append([]string{"-C", clone, "sparse-checkout", "set", "--no-cone"}, repo.SparsePatterns...)...)
	git("-C", clone, "checkout", "-q")

	sparseUI, sparse := setup(t, clone)
	runLink(t, sparseUI)
	fullUI, full := setup(t, root)
	runLink(t, fullUI)

	got, want := snapshot(t, sparse.Home, clone), snapshot(t, full.Home, root)
	for p := range want {
		if _, ok := got[p]; !ok {
			t.Errorf("%s is linked from the full repo but not from a sparse clone; allowlist it in repo.SparsePatterns", p)
		}
	}
	for p := range got {
		if _, err := os.Stat(filepath.Join(sparse.Home, p)); err != nil {
			t.Errorf("%s dangles in a sparse clone: %v", p, err)
		}
	}

	// Direction 1: every path dot uses is checked out.
	var sources []string
	for _, st := range append(slices.Clone(dotfileStepsA), dotfileStepsB...) {
		if st.entry != nil {
			sources = append(sources, st.entry.src)
		}
	}
	sources = append(sources, instructionsF)
	used := slices.Concat(sources, SourceDirs, merge.RepoFiles, install.RepoFiles)
	for _, p := range used {
		if _, err := os.Stat(filepath.Join(clone, p)); err != nil {
			t.Errorf("%s is used by dot but missing from a sparse clone: %v", p, err)
		}
	}

	// Direction 2: every checked-out file is used.
	err := filepath.WalkDir(clone, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(clone, p)
		if d.IsDir() {
			if rel == ".git" {
				return filepath.SkipDir
			}
			return nil
		}
		// A .gitkeep only keeps an empty source dir in Git.
		if slices.Contains(used, rel) || d.Name() == ".gitkeep" {
			return nil
		}
		// Files under SourceDirs count only if Link actually linked them (or the
		// skill dir holding them), so files its filters skip are flagged too.
		for _, target := range got {
			linked := strings.TrimPrefix(target, "REPO/")
			if rel == linked || strings.HasPrefix(rel, linked+"/") {
				return nil
			}
		}
		t.Errorf("%s is checked out in a sparse clone but dot never uses it", rel)
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

// Pins zsh dot's handling of paths with spaces.
func TestLinkHandlesPathsWithSpaces(t *testing.T) {
	t.Parallel()
	u, e := setup(t, "")
	repo := filepath.Join(e.Home, "path with spaces")
	u.Dir = repo
	touch(t, filepath.Join(repo, "config/sh/.shrc"), "")
	touch(t, filepath.Join(repo, "config/agents/codex/config.toml"), "")
	touch(t, filepath.Join(repo, "config/agents/claude/settings.jsonc"), "{}\n")
	runLink(t, u)

	assertLink(t, filepath.Join(e.Home, ".bash_profile"), filepath.Join(repo, "config/sh/.shrc"))
}

func TestLinkRemovesStaleCompletionLinks(t *testing.T) {
	t.Parallel()
	dir := filepath.Join(t.TempDir(), "repo")
	if err := os.Mkdir(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	u, e := setup(t, dir)
	for _, name := range []string{".config/fish/completions/dot.fish", ".local/share/bash-completion/completions/dot", ".zsh/completions/_dot"} {
		link := filepath.Join(e.Home, name)
		if err := os.MkdirAll(filepath.Dir(link), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.Symlink(filepath.Join(dir, "missing", filepath.Base(link)), link); err != nil {
			t.Fatal(err)
		}
		touch(t, filepath.Join(filepath.Dir(link), "keep"), "keep")
		if err := os.Symlink(filepath.Join(e.Home, "elsewhere"), filepath.Join(filepath.Dir(link), "unrelated")); err != nil {
			t.Fatal(err)
		}
	}
	runLink(t, u)
	for _, name := range []string{".config/fish/completions/dot.fish", ".local/share/bash-completion/completions/dot", ".zsh/completions/_dot"} {
		link := filepath.Join(e.Home, name)
		if _, err := os.Lstat(link); !os.IsNotExist(err) {
			t.Errorf("stale link %s still exists: %v", link, err)
		}
		if b, err := os.ReadFile(filepath.Join(filepath.Dir(link), "keep")); err != nil || string(b) != "keep" {
			t.Errorf("real file in %s: %q, %v", filepath.Dir(link), b, err)
		}
		assertLink(t, filepath.Join(filepath.Dir(link), "unrelated"), filepath.Join(e.Home, "elsewhere"))
	}
}
