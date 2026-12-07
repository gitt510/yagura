package ui

import (
	"flag"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/charmbracelet/lipgloss"

	"github.com/gitt510/yagura/internal/discover"
)

var update = flag.Bool("update", false, "rewrite the golden files under testdata")

// golden compares got with testdata/<name>.golden; go test -update rewrites it.
func golden(t *testing.T, name, got string) {
	t.Helper()
	path := filepath.Join("testdata", name+".golden")
	if *update {
		if err := os.WriteFile(path, []byte(got), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	want, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("%v (run go test ./internal/ui -update to create it)", err)
	}
	if got != string(want) {
		t.Errorf("%s differs from the golden file\n--- got\n%s\n--- want\n%s", name, got, want)
	}
}

// screen renders the whole board without color at a fixed size, before the
// first refresh lands, so the frame is the same on every run.
func screen(opts Options, failed []string, w, h int) string {
	m := newModel(opts)
	m.width, m.height = w, h
	m.failed = failed
	m.rebuild()
	return m.View()
}

var sampleRepos = []discover.Repo{{Group: "~/g", Base: "alpha"}, {Group: "~/g", Base: "beta"}}

func TestScreenWithNotices(t *testing.T) {
	golden(t, "notices", screen(Options{
		Repos:    sampleRepos,
		Roots:    2,
		Warnings: []string{"cannot resolve root: ~/dotfiles: no such file or directory"},
	}, []string{"~/g/beta"}, 72, 20))
}

// With nothing standing to report, the panel takes no room and a rule seats
// the status bar instead.
func TestScreenWithoutNotices(t *testing.T) {
	golden(t, "no-notices", screen(Options{Repos: sampleRepos, Roots: 1}, nil, 72, 14))
}

// Past maxNotices the panel folds the rest into one line, so its height stays
// fixed however many repos fail.
func TestNoticesFold(t *testing.T) {
	ns := make([]notice, 5)
	for i := range ns {
		ns[i] = notice{"warn", "n"}
	}
	lines := renderNotices(newTheme(false), ns, 40)
	if len(lines) != maxNotices+2 {
		t.Fatalf("panel is %d lines, want %d", len(lines), maxNotices+2)
	}
	if !strings.Contains(lines[maxNotices], "+3 more") {
		t.Errorf("fold line = %q, want +3 more", lines[maxNotices])
	}
	for i, l := range lines {
		if w := lipgloss.Width(l); w != 40 {
			t.Errorf("line %d is %d cells wide, want 40: %q", i, w, l)
		}
	}
}

// A notice longer than the panel is clipped inside the side borders rather
// than breaking the box.
func TestNoticesClip(t *testing.T) {
	lines := renderNotices(newTheme(false), []notice{{"warn", strings.Repeat("x", 100)}}, 30)
	for i, l := range lines {
		if w := lipgloss.Width(l); w != 30 {
			t.Errorf("line %d is %d cells wide, want 30: %q", i, w, l)
		}
	}
}

// The outcome of o is a reply to a key press: it flashes in the status bar,
// in place of the key hint, and stays out of the notices panel.
func TestOpenMsgFlashes(t *testing.T) {
	m := newModel(Options{Repos: sampleRepos})
	m.width, m.height = 72, 12
	m.openMsg, m.openErr = "tmux: no server", true
	if bar := m.statusBar(); !strings.Contains(bar, "tmux: no server") || strings.Contains(bar, "? help") {
		t.Errorf("status bar = %q, want the flash in place of the key hint", bar)
	}
	if ns := m.notices(); len(ns) != 0 {
		t.Errorf("notices = %v, want none for a flash", ns)
	}
}
