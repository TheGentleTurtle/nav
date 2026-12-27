package main

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"
)

// Drive the write and fresh scan separately, without waiting for flash timers.
func saveName(t *testing.T, m *model, want string) {
	t.Helper()
	save := special(m, tea.KeyEnter)
	if save == nil || !m.panel.edit.saving || special(m, tea.KeyEnter) != nil {
		t.Fatal("expected a single write", m.View())
	}
	reload := step(m, save())
	if !m.loading || reload == nil || m.panel.kind != closed {
		t.Fatal("expected refresh", m.View())
	}
	step(m, reload().(tea.BatchMsg)[0]())
	if m.err != "" || m.selected != "" || m.target() != filepath.Join(m.cwd, want) {
		t.Fatal("wrong selection", m.View())
	}
}

func TestNewFolderAndRename(t *testing.T) {
	m := fixture(t)
	root := m.cwd
	press(&m, "n")
	if !strings.Contains(m.View(), "alpha/") || !strings.Contains(m.View(), "New folder") {
		t.Fatal(m.View())
	}
	press(&m, "draft")
	special(&m, tea.KeyEsc)
	if _, err := os.Stat("draft"); !os.IsNotExist(err) {
		t.Fatal("cancel created a folder")
	}
	press(&m, "n")
	name := " - $HOME '世界' 👩‍💻 "
	step(&m, tea.KeyMsg{Type: tea.KeyRunes, Paste: true, Runes: []rune(name)})
	saveName(t, &m, name)
	if m.cwd != root || !m.entries[m.cursor].IsDir() {
		t.Fatal(m.View())
	}
	step(&m, special(&m, tea.KeyRight)())
	if m.cwd != filepath.Join(root, name) {
		t.Fatal(m.cwd)
	}
	press(&m, "N")
	if m.panel.kind != closed || m.err == "" {
		t.Fatal("attempted to rename cwd in an empty folder")
	}
	step(&m, special(&m, tea.KeyLeft)())
	press(&m, "Nv1.2")
	saveName(t, &m, "v1.2")
	press(&m, "NRelease")
	saveName(t, &m, "Release")
	special(&m, tea.KeyEnter)
	if m.selected != filepath.Join(root, "Release") {
		t.Fatal("Enter did not select the renamed folder")
	}
}

func TestRenameDocument(t *testing.T) {
	m := fixture(t)
	check(t, os.WriteFile("notes.v1.md", []byte("intact"), 0600))
	step(&m, press(&m, "r")())
	press(&m, "/notes/")
	press(&m, "N")
	if m.panel.input != "notes.v1.md" || m.panel.cursor != len("notes.v1") {
		t.Fatal(m.View())
	}
	if special(&m, tea.KeyEnter) != nil || m.panel.kind != closed {
		t.Fatal("unchanged name should close without writing")
	}
	press(&m, "Nnotes-draft")
	saveName(t, &m, "notes-draft.md")
	if m.filter != "notes" || contents(t, m.target()) != "intact" {
		t.Fatal(m.View())
	}
	press(&m, "N")
	special(&m, tea.KeyRight)
	press(&m, "2")
	special(&m, tea.KeyEnd)
	special(&m, tea.KeyBackspace)
	special(&m, tea.KeyBackspace)
	press(&m, "txt")
	saveName(t, &m, "notes-draft2.txt")
	press(&m, "N")
	special(&m, tea.KeyCtrlA)
	press(&m, ".env")
	saveName(t, &m, ".env")
	if m.filter != "" || !m.showHidden || m.config.ShowHidden || contents(t, m.target()) != "intact" {
		t.Fatal(m.View())
	}
	press(&m, "Nreadme")
	saveName(t, &m, "readme")
}

func TestNameInputAndBounds(t *testing.T) {
	m := fixture(t)
	press(&m, "n")
	for _, name := range []string{"", "  ", ".", "..", "/tmp", "../outside", "a/b", "a\x00b", "line\nnext", "\x1b[2J", "a\u202eb"} {
		special(&m, tea.KeyCtrlU)
		step(&m, tea.KeyMsg{Type: tea.KeyRunes, Paste: true, Runes: []rune(name)})
		if special(&m, tea.KeyEnter) != nil || m.err == "" || m.panel.input != name || m.panel.kind != editName {
			t.Fatalf("accepted %q", name)
		}
	}
	special(&m, tea.KeyCtrlU)
	press(&m, "abc👩‍💻e\u0301")
	special(&m, tea.KeyLeft)
	special(&m, tea.KeyBackspace)
	special(&m, tea.KeyDelete)
	special(&m, tea.KeyHome)
	press(&m, "語")
	if m.panel.input != "語abc" {
		t.Fatal(m.panel.input)
	}
	press(&m, strings.Repeat("界", 80))
	for _, size := range [][2]int{{1, 1}, {11, 2}, {26, 7}, {74, 8}, {130, 14}} {
		step(&m, tea.WindowSizeMsg{Width: size[0], Height: size[1]})
		checkPanelBounds(t, m)
	}
	special(&m, tea.KeyEsc)
	press(&m, "/nN")
	if m.filter != "nN" || m.panel.kind != closed {
		t.Fatal("name shortcuts intercepted search")
	}
}

func TestNameConflictsAndRetry(t *testing.T) {
	m := fixture(t)
	for _, keys := range []string{"nalpha", "na file", "Na file", "N世界"} {
		press(&m, keys)
		step(&m, special(&m, tea.KeyEnter)())
		if m.err == "" || m.panel.kind != editName || m.panel.input != keys[1:] || m.panel.edit.saving {
			t.Fatal("lost draft", m.View())
		}
		special(&m, tea.KeyEsc)
	}
	if contents(t, "a file") != "123" {
		t.Fatal("overwrote existing file")
	}
	press(&m, "Nconflict")
	save := special(&m, tea.KeyEnter)
	check(t, os.Symlink("missing", "conflict"))
	step(&m, save())
	if to, err := os.Readlink("conflict"); err != nil || to != "missing" || m.err == "" {
		t.Fatal("overwrote a dangling link", m.View())
	}
	press(&m, "-fixed")
	saveName(t, &m, "conflict-fixed")
	if _, err := os.Stat("conflict-fixed/child"); err != nil {
		t.Fatal(err)
	}
	press(&m, "/conflict/")
	if filepath.Base(m.target()) != "conflict" {
		t.Fatal(m.View())
	}
	press(&m, "N")
	if m.panel.kind != closed || m.err == "" {
		t.Fatal("accepted symlink", m.View())
	}
}

func TestNameStaleSourceOrParent(t *testing.T) {
	m := fixture(t)
	press(&m, "Nnew")
	save := special(&m, tea.KeyEnter)
	check(t, os.Rename("alpha", "moved"))
	check(t, os.Mkdir("alpha", 0700))
	step(&m, save())
	if m.err == "" || m.panel.input != "new" {
		t.Fatal("renamed replacement", m.View())
	}
	special(&m, tea.KeyEsc)
	press(&m, "nnew")
	save = special(&m, tea.KeyEnter)
	check(t, os.Rename(m.cwd, m.cwd+"-moved"))
	check(t, os.Mkdir(m.cwd, 0700))
	step(&m, save())
	if m.err == "" {
		t.Fatal("missed parent replacement")
	}
	for _, dir := range []string{m.cwd, m.cwd + "-moved"} {
		if _, err := os.Stat(filepath.Join(dir, "new")); !errors.Is(err, os.ErrNotExist) {
			t.Fatal("unexpected write", dir)
		}
	}
}

func checkPanelBounds(t *testing.T, m model) {
	t.Helper()
	lines := strings.Split(m.View(), "\n")
	if len(lines) > m.height {
		t.Fatal(m.View())
	}
	for _, line := range lines {
		if ansi.StringWidth(line) > m.width {
			t.Fatal(m.width, line)
		}
	}
}

func TestNameCancelledRefresh(t *testing.T) {
	m := fixture(t)
	press(&m, "/alpha/nother")
	reload := step(&m, special(&m, tea.KeyEnter)())
	special(&m, tea.KeyEsc)
	step(&m, reload().(tea.BatchMsg)[0]())
	if m.filter != "alpha" || len(m.entries) != 1 || m.entries[0].Name() != "alpha" {
		t.Fatal("cancel left a filtered list without its query", m.View())
	}
	if _, err := os.Stat("other"); err != nil {
		t.Fatal(err)
	}
}

func TestRenameRawSourceAndFileCollision(t *testing.T) {
	m := fixture(t)
	check(t, os.WriteFile("other", []byte("unrelated"), 0600))
	step(&m, press(&m, "r")())
	press(&m, "/a file/Nother")
	step(&m, special(&m, tea.KeyEnter)())
	if m.err == "" || contents(t, "other") != "unrelated" || contents(t, "a file") != "123" {
		t.Fatal("rename clobbered file", m.View())
	}
	special(&m, tea.KeyEsc)
	special(&m, tea.KeyEsc)
	press(&m, "/bad/N")
	if !strings.Contains(ansi.Strip(m.View()), "bad\\n\\x1b[31m") {
		t.Fatal("unsafe source display", m.View())
	}
	press(&m, "clean")
	saveName(t, &m, "clean")
	if _, err := os.Stat("bad\n\x1b[31m"); !os.IsNotExist(err) {
		t.Fatal("source was not renamed")
	}
}
