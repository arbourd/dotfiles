package apply

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/arbourd/dotfiles"
	"github.com/arbourd/dotfiles/internal/env/envtest"
	"github.com/arbourd/dotfiles/internal/ui"
)

const gitConfigPath = ".config/git/config"

func BenchmarkDiff(b *testing.B) {
	for _, workload := range []struct {
		name     string
		setup    func(*testing.B) (*envtest.Env, *ui.UI)
		editLine string
	}{
		{name: "home", setup: setupHomeDiffBenchmark, editLine: "-\tgpgsign = false"},
		{name: "large", setup: setupLargeDiffBenchmark, editLine: "-\tentry0100 = edited"},
	} {
		b.Run(workload.name, func(b *testing.B) {
			b.ReportAllocs()
			e, u := workload.setup(b)

			// Check that the fixture still produces a diff before timing it.
			e.Out.Reset()
			if err := Diff(u); err != nil {
				b.Fatal(err)
			}
			out := e.Out.String()
			if !strings.Contains(out, "\n@@ -") || !strings.Contains(out, "\n"+workload.editLine+"\n") {
				b.Fatalf("Diff() did not print a hunk and the edited line %q", workload.editLine)
			}

			for b.Loop() {
				e.Out.Reset()
				if err := Diff(u); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}

func setupHomeDiffBenchmark(b *testing.B) (*envtest.Env, *ui.UI) {
	b.Helper()
	e, u := setupDiffBenchmark(b, nil)

	gitConfig := filepath.Join(e.Home, gitConfigPath)
	data, err := os.ReadFile(gitConfig)
	if err != nil {
		b.Fatal(err)
	}
	const setting = "gpgsign = true"
	edited := strings.Replace(string(data), setting, "gpgsign = false", 1)
	if edited == string(data) {
		b.Fatalf("git config omitted %q", setting)
	}
	if err := os.WriteFile(gitConfig, []byte(edited), 0o644); err != nil {
		b.Fatal(err)
	}
	return e, u
}

func setupLargeDiffBenchmark(b *testing.B) (*envtest.Env, *ui.UI) {
	b.Helper()
	lines := make([]string, 2000)
	lines[0] = "[benchmark]"
	for i := 1; i < len(lines); i++ {
		lines[i] = fmt.Sprintf("\tentry%04d = original", i)
	}
	e, u := setupDiffBenchmark(b, []byte(strings.Join(lines, "\n")+"\n"))

	for i := 100; i < len(lines); i += 200 {
		lines[i] = fmt.Sprintf("\tentry%04d = edited", i)
	}
	// Separate the insertion and deletion so each hunk changes the line count.
	lines = slices.Insert(lines, 1400, "\tinserted = edited")
	lines = slices.Delete(lines, 1000, 1001)
	gitConfig := filepath.Join(e.Home, gitConfigPath)
	if err := os.WriteFile(gitConfig, []byte(strings.Join(lines, "\n")+"\n"), 0o644); err != nil {
		b.Fatal(err)
	}
	return e, u
}

// setupDiffBenchmark applies the dotfiles to a temporary home with an optional Git config override.
func setupDiffBenchmark(b *testing.B, gitConfig []byte) (*envtest.Env, *ui.UI) {
	b.Helper()
	e := envtest.New(b)
	dir := b.TempDir()
	if err := os.CopyFS(dir, dotfiles.FS); err != nil {
		b.Fatal(err)
	}
	if gitConfig != nil {
		if err := os.WriteFile(filepath.Join(dir, "config/git/config"), gitConfig, 0o644); err != nil {
			b.Fatal(err)
		}
	}
	u := ui.New(e.Env, dir, false)
	if err := Apply(u, false); err != nil {
		b.Fatal(err)
	}
	return e, u
}
