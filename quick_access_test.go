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
	step(&m, special(&m, tea.KeyRight)())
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

func TestBookmarkEnterChoosesAndExits(t *testing.T) {
	m := fixture(t)
	target := m.target()
	press(&m, "mbalp")
	if view := ansi.Strip(m.View()); !strings.Contains(view, "Enter cd") || !strings.Contains(view, "Shift+Enter / → Open") {
		t.Fatal(view)
	}
	step(&m, tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("enter"), Paste: true})
	special(&m, tea.KeyEnter)
	if m.quitting || m.panel.kind != bookmarkList {
		t.Fatal("paste or missing match selected a bookmark")
	}
	special(&m, tea.KeyCtrlU)
	if special(&m, tea.KeyEnter) == nil || !m.quitting || m.selected != target || m.cwd == target {
		t.Fatal("expected a shell selection", m.selected, m.cwd)
	}
}

func TestBookmarkStarTracksPathAndAliases(t *testing.T) {
	m := fixture(t)
	press(&m, "m")
	path := m.target()
	check(t, saveBookmark("extra", path, nil))
	m = initialModel()
	step(&m, m.Init()())
	for _, icons := range []bool{false, true} {
		m.config.NerdFont = icons
		press(&m, "/alp/")
		if view := ansi.Strip(m.View()); !strings.Contains(view, "alpha/ ★") || strings.Count(view, "★") != 1 {
			t.Fatal(view)
		}
		special(&m, tea.KeyEsc)
	}
	step(&m, special(&m, tea.KeyRight)())
	if !strings.Contains(ansi.Strip(m.View()), "~/root/alpha ★") {
		t.Fatal("missing current folder indicator", m.View())
	}
	for _, name := range []string{"alpha", "extra"} {
		press(&m, "b"+name)
		special(&m, tea.KeyCtrlD)
		press(&m, "y")
		if strings.Contains(m.View(), "★") != (name == "alpha") {
			t.Fatal("indicator should remain until the last alias is removed", m.View())
		}
	}
}

func TestBookmarkKeyboard(t *testing.T) {
	for _, input := range []string{"\x1b[13;2u", "\x1b[27;2;13~", "\n"} {
		m := fixture(t)
		target := m.target()
		press(&m, "m")
		var out strings.Builder
		ui := terminalBrowser{m, &out}
		next, _ := ui.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'b'}})
		key := []byte(input)
		if (&terminalInput{}).normalize(key) != 1 || key[0] != '\n' {
			t.Fatal("modified Enter was lost", input)
		}
		next, cmd := next.Update(tea.KeyMsg{Type: tea.KeyType(key[0])})
		if cmd == nil || out.String() != ansi.PushKittyKeyboard(ansi.KittyDisambiguateEscapeCodes)+ansi.PopKittyKeyboard(1) {
			t.Fatal("unbalanced keyboard mode", out.String())
		}
		next, _ = next.Update(cmd())
		got := next.(terminalBrowser)
		if got.cwd != target || got.quitting || got.selected != "" {
			t.Fatal("expected in-app browsing", got.View())
		}
	}
}

func TestTerminalInputProtectsPastes(t *testing.T) {
	var r terminalInput
	for _, input := range []string{"plain\r\x1b[C", "\x1b[200~\x1b[13;2u", "\x1b[100;5u\x1b[201~", "界\x1b[1;2B"} {
		b := []byte(input)
		if string(b[:r.normalize(b)]) != input {
			t.Fatal("modified input", input)
		}
	}
	b := []byte("a\x1b[13;2u\x1b[27u\x1b[99;5u\x1b[100;5u\x1b[117;5u")
	if got := string(b[:r.normalize(b)]); got != "a\n\x1b\x03\x04\x15" {
		t.Fatalf("unexpected key translation %q", got)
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

func TestRenameBookmarkFromPicker(t *testing.T) {
	m := fixture(t)
	path := m.target()
	check(t, saveBookmark("work", m.cwd, nil))
	press(&m, "mbalpha")
	special(&m, tea.KeyCtrlR)
	if !m.panel.edit.selected || m.panel.input != "alpha" || !strings.Contains(m.View(), "Rename bookmark") {
		t.Fatal(m.View())
	}
	press(&m, "work")
	special(&m, tea.KeyEnter)
	if m.err == "" || m.panel.kind != editName {
		t.Fatal("overwrote existing name")
	}
	special(&m, tea.KeyCtrlA)
	press(&m, "../bad")
	special(&m, tea.KeyEnter)
	if m.err == "" {
		t.Fatal("accepted path as alias")
	}
	special(&m, tea.KeyEsc)
	if m.panel.kind != bookmarkList {
		t.Fatal("lost picker")
	}
	special(&m, tea.KeyCtrlR)
	press(&m, "project")
	special(&m, tea.KeyEnter)
	if m.panel.kind != closed || !strings.Contains(m.flash, "nav project") || !strings.Contains(m.View(), "★") {
		t.Fatal(m.View())
	}
	if got, err := bookmarkTarget("project"); err != nil || got != path {
		t.Fatal(got, err)
	}
	if _, err := bookmarkTarget("alpha"); err == nil {
		t.Fatal("old name still exists")
	}
	if got, err := bookmarkTarget("work"); err != nil || got != m.cwd {
		t.Fatal(got, err)
	}
}

func TestStaleBookmarkPickerDoesNotJumpOrRename(t *testing.T) {
	m := fixture(t)
	press(&m, "mb")
	check(t, saveBookmark("alpha", m.cwd, []byte(m.target())))
	special(&m, tea.KeyEnter)
	if m.quitting || m.err == "" || m.panel.kind != bookmarkList {
		t.Fatal("stale jump")
	}
	special(&m, tea.KeyCtrlR)
	press(&m, "replaced")
	check(t, saveBookmark("alpha", m.target(), []byte(m.cwd)))
	special(&m, tea.KeyEnter)
	if m.err == "" || m.panel.kind != editName {
		t.Fatal("stale rename")
	}
	if path, err := bookmarkTarget("alpha"); err != nil || path != m.target() {
		t.Fatal(path, err)
	}
}
