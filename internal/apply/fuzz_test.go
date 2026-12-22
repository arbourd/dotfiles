package apply

import (
	"bytes"
	"crypto/sha256"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/arbourd/dotfiles/internal/env/envtest"
	"github.com/arbourd/dotfiles/internal/history"
	"github.com/arbourd/dotfiles/internal/ui"
)

// Each layout byte selects the state of one copied file, modulo the number of states.
const (
	stateMissing = iota
	stateSource
	stateShipped
	stateEdited
	stateWrongMode
	stateEditedWrongMode
	stateSymlink
	stateDirectory
	stateCount
)

func addSeeds(f *testing.F, states int) {
	f.Helper()
	files := len(sourceFiles())
	mixed := make([]byte, files)
	for i := range mixed {
		mixed[i] = byte(i % states)
	}
	for _, newer := range []bool{false, true} {
		f.Add(mixed, "local edit\n", newer)
		for state := range states {
			f.Add(bytes.Repeat([]byte{byte(state)}, files), "local edit\n", newer)
		}
	}
	f.Add(bytes.Repeat([]byte{stateEdited}, files), "", false)
	f.Add(bytes.Repeat([]byte{stateEdited}, files), "\xff\x00", false)
}

// fuzzHome changes the sources when newer is true so that shipped copies become old versions.
func fuzzHome(t *testing.T, layout []byte, edit string, newer bool, states int) (*envtest.Env, *ui.UI) {
	t.Helper()
	e, u := emptyHome(t)
	files := sourceFiles()
	if newer {
		for _, f := range files {
			putTestFile(t, filepath.Join(u.Dir, f.src), string(mustRead(t, f.src))+"# newer version\n")
		}
	}
	for i, state := range layout[:min(len(layout), len(files))] {
		f := files[i]
		dst := filepath.Join(e.Home, f.dst)
		var data string
		mode := f.mode
		switch int(state) % states {
		case stateMissing:
			continue
		case stateSource:
			data = readTestFile(t, filepath.Join(u.Dir, f.src))
		case stateShipped:
			data = string(mustRead(t, f.src))
		case stateEdited:
			data = edit
		case stateWrongMode:
			data, mode = readTestFile(t, filepath.Join(u.Dir, f.src)), 0o400
		case stateEditedWrongMode:
			data, mode = edit, 0o400
		case stateSymlink:
			target := filepath.Join(e.Home, "linked", f.dst)
			putTestFile(t, target, edit)
			if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.Symlink(target, dst); err != nil {
				t.Fatal(err)
			}
			continue
		case stateDirectory:
			putTestFile(t, filepath.Join(dst, "nested"), edit)
			continue
		}
		putTestFile(t, dst, data)
		if err := os.Chmod(dst, mode); err != nil {
			t.Fatal(err)
		}
	}
	return e, u
}

func FuzzApplyForceIsStable(f *testing.F) {
	// Force cannot replace a directory.
	const states = stateDirectory
	addSeeds(f, states)
	f.Fuzz(func(t *testing.T, layout []byte, edit string, newer bool) {
		e, u := fuzzHome(t, layout, edit, newer, states)
		retired := filepath.Join(e.Home, ".claude/skills/git-get/SKILL.md")
		putTestFile(t, retired, readTestFile(t, "testdata/git-get.md"))
		if err := Apply(u, true); err != nil {
			t.Fatal(err)
		}
		again, err := plan(u.Dir, e.Home, false)
		if err != nil {
			t.Fatal(err)
		}
		if got, want := len(again.changes), plannedFiles(); got != want {
			t.Errorf("second plan has %d files, want %d", got, want)
		}
		for _, c := range again.changes {
			if c.action != keep {
				t.Errorf("%s: second plan = %v, want keep", c.dst, c.action)
			}
		}
		if len(again.stale) != 0 {
			t.Errorf("second plan removes %v", again.stale)
		}
		if _, err := os.Lstat(retired); !errors.Is(err, fs.ErrNotExist) {
			t.Errorf("retired skill still exists: %v", err)
		}
	})
}

type snapshot struct {
	mode fs.FileMode
	link string
	data string
}

func takeSnapshot(t *testing.T, path string) (snapshot, bool) {
	t.Helper()
	info, err := os.Lstat(path)
	if errors.Is(err, fs.ErrNotExist) {
		return snapshot{}, false
	}
	if err != nil {
		t.Fatal(err)
	}
	s := snapshot{mode: info.Mode()}
	switch {
	case info.IsDir():
		path = filepath.Join(path, "nested")
	case info.Mode().Type() == fs.ModeSymlink:
		if s.link, err = os.Readlink(path); err != nil {
			t.Fatal(err)
		}
	}
	s.data = readTestFile(t, path)
	return s, true
}

func FuzzApplyKeepsLocalEdits(f *testing.F) {
	addSeeds(f, stateCount)
	f.Fuzz(func(t *testing.T, layout []byte, edit string, newer bool) {
		e, u := fuzzHome(t, layout, edit, newer, stateCount)
		local := map[string]snapshot{}
		for _, f := range sourceFiles() {
			dst := filepath.Join(e.Home, f.dst)
			s, exists := takeSnapshot(t, dst)
			if !exists {
				continue
			}
			source := readTestFile(t, filepath.Join(u.Dir, f.src))
			shipped := s.data == source || history.Known(f.src, sha256.Sum256([]byte(s.data)))
			if !s.mode.IsRegular() || !shipped {
				local[f.dst] = s
			}
		}

		err := Apply(u, false)
		if len(local) == 0 {
			if err != nil {
				t.Errorf("Apply() = %v, want nil", err)
			}
			return
		}
		want := countNoun(len(local), "conflict") + "."
		if err == nil || !strings.HasPrefix(err.Error(), want) {
			t.Errorf("Apply() = %v, want prefix %q", err, want)
		}
		for dst, want := range local {
			if got, exists := takeSnapshot(t, filepath.Join(e.Home, dst)); !exists {
				t.Errorf("%s: apply removed local file", dst)
			} else if got != want {
				t.Errorf("%s: apply changed %+v to %+v", dst, want, got)
			}
		}
	})
}
