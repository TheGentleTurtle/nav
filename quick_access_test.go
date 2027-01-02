package main

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"
)

func TestBookmarkSelectedFolderAndBrowse(t *testing.T) {
	m := fixture(t)
	original := m.cwd
	target := m.target()
	press(&m, "m")
	if path, err := bookmarkTarget("alpha"); err != nil || path != target || m.panel.kind != closed || m.selected != "" || m.cwd != original {
		t.Fatal(path, err, m.View())
	}
	before := contents(t, dataPath("bookmarks.json"))
	press(&m, "m")
	if !strings.Contains(m.flash, "Already saved") || contents(t, dataPath("bookmarks.json")) != before {
		t.Fatal(m.View())
	}
	press(&m, "p")
	if !m.preview {
		t.Fatal("bookmark intercepted the next command")
	}
	press(&m, "Gm")
	if path, err := bookmarkTarget("root"); err != nil || path != original {
		t.Fatal(path, err)
	}
	press(&m, "balp")
	if got := ansi.Strip(m.View()); !strings.Contains(got, "~/root/alpha") || !strings.Contains(got, "nav alpha") {
		t.Fatal(got)
	}
	step(&m, special(&m, tea.KeyEnter)())
	if m.cwd != target || m.selected != "" {
		t.Fatal(m.View())
	}
	press(&m, "broot")
	special(&m, tea.KeyCtrlD)
	special(&m, tea.KeyEnter)
	if _, err := bookmarkTarget("root"); err != nil {
		t.Fatal("Enter removed a mark")
	}
	press(&m, "y")
	if _, err := bookmarkTarget("root"); err == nil {
		t.Fatal("mark still present")
	}
	if _, err := os.Stat(original); err != nil {
		t.Fatal(err)
	}
}

func TestBookmarkAliasesAndMissingTargets(t *testing.T) {
	m := fixture(t)
	check(t, saveBookmark("alpha", m.cwd, nil))
	press(&m, "m")
	if dest, err := bookmarkTarget("alpha-2"); err != nil || dest != m.target() {
		t.Fatal(dest, err)
	}
	if dest, _ := bookmarkTarget("alpha"); dest != m.cwd {
		t.Fatal("overwrote original")
	}
	marks, _, err := readBookmarks()
	check(t, err)
	for _, name := range []string{"__", "👩‍💻", "世界", "-test", "a\nb", "x\xff", strings.Repeat("ab", 55)} {
		key, exists := marks.aliasFor("/" + name)
		if !bookmarkName.MatchString(key) || exists {
			t.Fatal(name, key)
		}
	}
	press(&m, "/unmatched/")
	press(&m, "m")
	if m.err == "" {
		t.Fatal("no matches saved parent")
	}
	special(&m, tea.KeyEsc)
	check(t, os.Rename("alpha", "gone"))
	press(&m, "m")
	if m.err == "" {
		t.Fatal("missing item saved parent")
	}
	press(&m, "balpha-2")
	special(&m, tea.KeyEnter)
	if m.err == "" || m.panel.kind != bookmarkList {
		t.Fatal("unavailable bookmark closed picker")
	}
}

func TestBookmarkSearchUsesDisplayedPath(t *testing.T) {
	home := filepath.Join(t.TempDir(), "invisible-prefix")
	t.Setenv("HOME", home)
	p := panel{kind: bookmarkList, marks: bookmarks{
		"work": []byte(filepath.Join(home, "Documents", "Projects")),
		"here": []byte(filepath.Join(home, "Books")),
	}}
	for _, query := range []string{"work", "~/Documents", "projects"} {
		p.input = query
		if choices := p.choices(); len(choices) != 1 || choices[0].key != "work" {
			t.Fatal(query, choices)
		}
	}
	p.input = "invisible-prefix"
	if len(p.choices()) != 0 {
		t.Fatal("search matched the hidden home prefix")
	}
}

func TestBookmarkDirectoryLinkAndEmptyPreview(t *testing.T) {
	m := fixture(t)
	m.width = 120
	check(t, os.Symlink("alpha/child", "linked"))
	step(&m, press(&m, "r")())
	press(&m, "/linked/")
	press(&m, "m")
	if path, err := bookmarkTarget("linked"); err != nil || path != filepath.Join(m.cwd, "linked") {
		t.Fatal(path, err)
	}
	step(&m, press(&m, "p")())
	if !strings.Contains(m.View(), "→ alpha/child") {
		t.Fatal("preview followed link", m.View())
	}
	cmd := step(&m, special(&m, tea.KeyRight)())
	if cmd == nil || len(m.entries) > 0 {
		t.Fatal(m.View())
	}
	step(&m, cmd())
	if m.parentFocus < 0 || len(m.previewLines) != 0 || !strings.Contains(m.View(), "linked") {
		t.Fatal("empty folder lost parent listing", m.View())
	}
}

func TestPreviewBurstAndInvalidation(t *testing.T) {
	m := fixture(t)
	m.width = 128
	early := press(&m, "p")
	late := special(&m, tea.KeyDown)
	if early() != nil {
		t.Fatal("superseded preview started I/O")
	}
	step(&m, late())
	if m.detail != "0 items" || len(m.previewMemo) != 1 {
		t.Fatal(m.View())
	}
	step(&m, special(&m, tea.KeyUp)())
	if !strings.Contains(m.View(), "child/") {
		t.Fatal(m.View())
	}
	check(t, os.Mkdir("alpha/extra", 0700))
	step(&m, press(&m, "r")())
	step(&m, m.details()())
	if m.detail != "2 items" || !strings.Contains(m.View(), "extra/") {
		t.Fatal(m.View())
	}
	for i := range 12 {
		check(t, os.Mkdir(fmt.Sprintf("dir-%d", i), 0700))
		m.acceptPreview(m.readPreview(context.Background(), filepath.Join(m.cwd, fmt.Sprintf("dir-%d", i)), m.detailID))
	}
	if len(m.previewMemo) != 8 {
		t.Fatal("unbounded memo", len(m.previewMemo))
	}
}

func TestPreviewSampleNeverBecomesAListing(t *testing.T) {
	m := fixture(t)
	for i := range 1004 {
		check(t, os.WriteFile(filepath.Join("alpha", fmt.Sprint(i)), nil, 0600))
	}
	cmd := press(&m, "p")
	step(&m, cmd())
	if m.detail != "1000+ items" || len(m.previewLines) > 201 || !strings.Contains(m.View(), "First 1,000") {
		t.Fatal(m.View())
	}
	if m.cache.lookup(m.target(), false, true).entries != nil {
		t.Fatal("partial sample cached as full")
	}
	step(&m, special(&m, tea.KeyRight)())
	if len(m.entries) != 1005 {
		t.Fatal("hidden by partial sample", len(m.entries))
	}
}

func TestSearchLabelAndNarrowCursor(t *testing.T) {
	m := fixture(t)
	press(&m, "/")
	if !strings.Contains(ansi.Strip(m.View()), "Search: ▏") {
		t.Fatal(m.View())
	}
	step(&m, tea.WindowSizeMsg{Width: 40, Height: 3})
	if view := ansi.Strip(m.View()); !strings.Contains(view, "alpha") || !strings.Contains(view, "Search: ▏") {
		t.Fatal(view)
	}
	press(&m, strings.Repeat("界", 30))
	for _, width := range []int{13, 23, 52, 121} {
		step(&m, tea.WindowSizeMsg{Width: width, Height: 8})
		checkPanelBounds(t, m)
		if !strings.Contains(ansi.Strip(m.View()), "Search: ") || !strings.Contains(m.View(), "▏") {
			t.Fatal(width, m.View())
		}
	}
}
