package main

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"unicode/utf8"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"
)

func TestBookmarkConfirmation(t *testing.T) {
	m := fixture(t)
	root := m.target()
	press(&m, "Mp")
	special(&m, tea.KeyEnter)
	if got, err := bookmarkTarget("p"); err != nil || got != root {
		t.Fatalf("%q %v", got, err)
	}
	press(&m, "G")
	press(&m, "Mpy")
	special(&m, tea.KeyBackspace)
	special(&m, tea.KeyEnter)
	if m.panel.kind != confirmReplace || !strings.Contains(m.View(), "Replace p?") {
		t.Fatal(m.View())
	}
	special(&m, tea.KeyEnter)
	step(&m, tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("y"), Paste: true})
	press(&m, "n")
	if got, _ := bookmarkTarget("p"); got != root {
		t.Fatal("overwrote without confirmation")
	}
	press(&m, "Mp")
	special(&m, tea.KeyEnter)
	press(&m, "y")
	if got, _ := bookmarkTarget("p"); got != m.cwd {
		t.Fatal(got)
	}

	press(&m, "g")
	step(&m, special(&m, tea.KeyRight)())
	if m.cwd != root {
		t.Fatal(m.cwd)
	}
	press(&m, "'")
	cmd := press(&m, "p")
	step(&m, cmd())
	if m.cwd != filepath.Dir(root) {
		t.Fatal(m.cwd)
	}
	press(&m, "b")
	special(&m, tea.KeyCtrlD)
	special(&m, tea.KeyEsc)
	if _, err := bookmarkTarget("p"); err != nil {
		t.Fatal(err)
	}
	press(&m, "b")
	special(&m, tea.KeyCtrlD)
	press(&m, "y")
	if _, err := bookmarkTarget("p"); err == nil {
		t.Fatal("did not remove")
	}
}

func TestBookmarkSafety(t *testing.T) {
	m := fixture(t)
	press(&m, "M")
	press(&m, "project")
	special(&m, tea.KeyEnter)
	if got, err := bookmarkTarget("project"); err != nil || got != m.target() {
		t.Fatal(got, err)
	}
	if _, err := bookmarkTarget("proj"); err == nil {
		t.Fatal("unexpected fuzzy jump")
	}
	if err := saveBookmark("project", "/other", nil); err == nil {
		t.Fatal("stale save accepted")
	}
	for _, name := range []string{"--setup", "x/y", "a b", "", "x\n"} {
		if saveBookmark(name, m.cwd, nil) == nil {
			t.Fatal(name)
		}
	}
	rawPath := filepath.Join(m.cwd, "bad\n\x1b[31m")
	check(t, saveBookmark("odd", rawPath, nil))
	if got, err := bookmarkTarget("odd"); err != nil || got != rawPath {
		t.Fatal(got, err)
	}
	path := dataPath("bookmarks.json")
	check(t, os.WriteFile(path, []byte("corrupt"), 0600))
	if saveBookmark("a", m.cwd, nil) == nil || contents(t, path) != "corrupt" {
		t.Fatal("replaced corrupt bookmarks")
	}
}

func TestPaletteGolden(t *testing.T) {
	m := fixture(t)
	m.width, m.height = 46, 4
	special(&m, tea.KeyCtrlK)
	press(&m, "preview")
	got := ansi.Strip(m.View())
	want := "   nav   /  Commands                   1 / 1\n" +
		"  › preview▏\n" +
		"  › Toggle preview pane                    p\n" +
		"  ↑↓ Move    Enter Run             Esc Close"
	if got != want {
		t.Fatalf("got %q\nwant %q", got, want)
	}
	special(&m, tea.KeyEnter)
	if !m.preview || m.panel.kind != closed {
		t.Fatal(m.View())
	}
	special(&m, tea.KeyCtrlK)
	press(&m, "hidden")
	cmd := special(&m, tea.KeyEnter)
	step(&m, cmd())
	if !m.showHidden {
		t.Fatal("palette did not dispatch toggle")
	}
	special(&m, tea.KeyCtrlK)
	press(&m, "enter")
	if m.panel.kind != palette {
		t.Fatal("text executed command")
	}
	special(&m, tea.KeyEsc)
	if m.panel.kind != closed {
		t.Fatal("escape failed")
	}
}

func TestPreviewAndCache(t *testing.T) {
	m := fixture(t)
	m.width = 125
	if m.splitView() {
		t.Fatal("preview should start off")
	}
	load := press(&m, "p")
	step(&m, load())
	if !strings.Contains(m.View(), "child/") || !m.showParent() {
		t.Fatal(m.View())
	}
	if m.cache.lookup(m.target(), false, true).info == nil {
		t.Fatal("child was not prefetched")
	}
	old := m.details()()
	press(&m, "G")
	step(&m, old)
	if m.previewLines != nil {
		t.Fatal("stale preview")
	}
	check(t, os.WriteFile(m.target(), []byte("safe\x1b[2J\ntext"), 0600))
	step(&m, m.details()())
	if !strings.Contains(m.View(), "safe\\x1b[2J") {
		t.Fatal(m.View())
	}
	for _, w := range []int{71, 72, 117, 118, 160} {
		step(&m, tea.WindowSizeMsg{Width: w, Height: 12})
		if m.splitView() != (w >= 72) || m.showParent() != (w >= 118) {
			t.Fatal(w)
		}
		for _, s := range strings.Split(m.View(), "\n") {
			if ansi.StringWidth(s) > w {
				t.Fatal(w, s)
			}
		}
	}
	check(t, os.WriteFile(m.target(), []byte("abc\x00def"), 0600))
	if !strings.Contains(m.details()().(detailMsg).lines[0], "Binary") {
		t.Fatal("binary treated as text")
	}
	for i := range 30 {
		m.cache.remember(snapshot{path: fmt.Sprint(i), info: m.stamp})
	}
	if len(m.cache) != 8 {
		t.Fatal("cache bound")
	}
}

func TestLiveRefreshAndFilter(t *testing.T) {
	m := fixture(t)
	check(t, os.Mkdir(filepath.Join(m.cwd, "added"), 0700))
	step(&m, pollDirectory{path: m.cwd, info: nil})
	if !m.loading {
		t.Fatal("missed change")
	}
	step(&m, m.scan(m.cwd)())
	if len(m.entries) != 5 {
		t.Fatal(m.View())
	}
	press(&m, "/")
	press(&m, "a")
	press(&m, "l")
	fresh, hits := filterEntries(context.Background(), m.allEntries, "al")
	if !reflect.DeepEqual(fresh, m.entries) || !reflect.DeepEqual(hits, m.matchIndices) {
		t.Fatal("narrowed search changed order")
	}
	special(&m, tea.KeyBackspace)
	if len(m.entries) <= len(fresh) {
		t.Fatal("did not widen search")
	}
}

func TestCustomKeys(t *testing.T) {
	m := fixture(t)
	check(t, replaceFile(dataPath("keys.json"), nil, []byte(`{"v":"p"}`)))
	keys, err := loadShortcuts()
	check(t, err)
	m.shortcuts = keys
	press(&m, "v")
	if !m.preview {
		t.Fatal("shortcut failed")
	}
	press(&m, "/v")
	if m.filter != "v" {
		t.Fatal("shortcut intercepted text")
	}
	check(t, os.WriteFile(dataPath("keys.json"), []byte(`{".":"p"}`), 0600))
	if _, err := loadShortcuts(); err == nil {
		t.Fatal("replaced reserved key")
	}
}

func FuzzSafeDisplay(f *testing.F) {
	for _, s := range []string{"\xff", "\x1b[2J\r\na", "世界", "👩‍💻", "a\u202e"} {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, s string) {
		got := display(s)
		if !utf8.ValidString(got) || strings.ContainsAny(got, "\x1b\x00\n\r\t") {
			t.Fatalf("unsafe %q", got)
		}
	})
}

func TestContextCommands(t *testing.T) {
	m := fixture(t)
	press(&m, ",")
	special(&m, tea.KeyCtrlK)
	press(&m, "smart")
	special(&m, tea.KeyEnter)
	if m.settingsCursor != 5 || m.settingsChanged() {
		t.Fatal(m.View())
	}
	special(&m, tea.KeyEsc)
	cmd := press(&m, "t")
	step(&m, cmd())
	special(&m, tea.KeyCtrlK)
	press(&m, "markdown")
	cmd = special(&m, tea.KeyEnter)
	step(&m, cmd())
	if m.tree.format != "md" || m.mode != modeTree {
		t.Fatal(m.View())
	}
}

func TestBookmarkPromptBounds(t *testing.T) {
	m := fixture(t)
	press(&m, "Mp")
	special(&m, tea.KeyEnter)
	press(&m, "Mp")
	special(&m, tea.KeyEnter)
	for _, size := range [][2]int{{1, 1}, {10, 2}, {50, 8}, {100, 20}} {
		step(&m, tea.WindowSizeMsg{Width: size[0], Height: size[1]})
		lines := strings.Split(m.View(), "\n")
		if len(lines) > size[1] {
			t.Fatal(m.View())
		}
		if size[0] >= 50 && !strings.Contains(lines[len(lines)-1], "Replace p?") {
			t.Fatal(m.View())
		}
	}
}

func TestColonPalette(t *testing.T) {
	m := fixture(t)
	for _, mode := range []viewMode{modeNormal, modeTree, modeSettings, modeHelp} {
		m.mode = mode
		press(&m, ":")
		if m.panel.kind != palette {
			t.Fatalf("palette unavailable in mode %d", mode)
		}
		special(&m, tea.KeyEsc)
	}
	m.mode = modeNormal
	press(&m, "/:")
	if m.filter != ":" || m.panel.kind != closed {
		t.Fatal("colon intercepted during search")
	}
}

func TestMenuGroupsSearchAndScroll(t *testing.T) {
	m := fixture(t)
	press(&m, ":")
	for _, text := range []string{"Files & folders", "New folder", "Rename file or folder", "Actions", "Search commands"} {
		if !strings.Contains(ansi.Strip(m.View()), text) {
			t.Fatalf("missing %q in %s", text, m.View())
		}
	}
	for _, size := range [][2]int{{1, 1}, {12, 2}, {33, 5}, {44, 12}, {80, 24}, {125, 50}} {
		step(&m, tea.WindowSizeMsg{Width: size[0], Height: size[1]})
		for _, item := range m.panel.items {
			checkPanelBounds(t, m)
			if m.width >= 44 && !strings.Contains(ansi.Strip(m.View()), "› "+item.label) {
				t.Fatalf("lost selection %q\n%s", item.label, m.View())
			}
			special(&m, tea.KeyDown)
		}
	}
	for _, query := range []string{"new", "new folder", "mkdir", "create", "create folder", "rename"} {
		press(&m, query)
		view := ansi.Strip(m.View())
		if strings.Contains(view, "Files & folders") || strings.Contains(view, "Actions") {
			t.Fatal(view)
		}
		special(&m, tea.KeyEnter)
		if m.panel.kind != editName || (m.panel.edit.source != nil) != (query == "rename") {
			t.Fatal(query, view)
		}
		special(&m, tea.KeyEsc)
		press(&m, ":")
	}
}

func TestNameShortcutCompatibility(t *testing.T) {
	m := fixture(t)
	check(t, replaceFile(dataPath("keys.json"), nil, []byte(`{"n":"p","N":":","x":"n","X":"N"}`)))
	keys, err := loadShortcuts()
	check(t, err)
	m.shortcuts = keys
	press(&m, "nN")
	if !m.preview || m.panel.kind != palette {
		t.Fatal("lost old shortcuts")
	}
	press(&m, "rename")
	special(&m, tea.KeyEnter)
	if m.panel.edit.source == nil {
		t.Fatal("shortcut intercepted palette action", m.View())
	}
	special(&m, tea.KeyEsc)
	press(&m, "x")
	if m.panel.kind != editName || m.panel.edit.source != nil {
		t.Fatal(m.View())
	}
	special(&m, tea.KeyEsc)
	press(&m, "X")
	if m.panel.edit.source == nil {
		t.Fatal(m.View())
	}
}

func TestNameCommandsStayInBrowser(t *testing.T) {
	m := fixture(t)
	for _, mode := range []viewMode{modeTree, modeSettings, modeHelp} {
		for _, item := range panelChoices(mode) {
			if item.key == "n" || item.key == "N" {
				t.Fatal(mode, item)
			}
		}
	}
	next, _ := m.startGuide(commandsLesson)
	m = next.(model)
	press(&m, ":rename")
	special(&m, tea.KeyEnter)
	if m.panel.kind == editName || m.selected != "" {
		t.Fatal("practice dispatched a filesystem action")
	}
}
