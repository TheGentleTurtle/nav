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

func finishUndo(t *testing.T, m *model, cmd tea.Cmd, want string) {
	t.Helper()
	if cmd == nil || !m.panel.edit.undo || !m.panel.edit.saving {
		t.Fatal("undo didn't start", m.View())
	}
	refresh := step(m, cmd())
	if refresh == nil || !m.loading || m.panel.kind != closed {
		t.Fatal("undo failed", m.View())
	}
	step(m, refresh().(tea.BatchMsg)[0]())
	if m.err != "" || m.quitting || m.selected != "" || m.target() != filepath.Join(m.cwd, want) {
		t.Fatal("incorrect undo result", m.View())
	}
}

func TestRenameAndUndoKeepBookmarksLinked(t *testing.T) {
	m := fixture(t)
	old := m.target()
	sibling := old + "-copy"
	check(t, os.Mkdir(sibling, 0700))
	for name, path := range map[string]string{"a": old, "project": old, "sub": old + "/child", "other": sibling, "raw": old + "/a\xff\n"} {
		check(t, saveBookmark(name, path, nil))
	}
	verify := func(base string) {
		t.Helper()
		marks, _, err := readBookmarks()
		check(t, err)
		for name, path := range map[string]string{"a": base, "project": base, "sub": base + "/child", "other": sibling, "raw": base + "/a\xff\n"} {
			if string(marks[name]) != path {
				t.Fatalf("%s points to %q, want %q", name, marks[name], path)
			}
		}
		if dest, err := bookmarkTarget("sub"); err != nil || dest != base+"/child" || !m.saved[m.cwd][filepath.Base(base)] {
			t.Fatal(dest, err, m.View())
		}
	}
	press(&m, "NProjects")
	saveName(t, &m, "Projects")
	verify(m.target())
	if m.saved[m.cwd]["alpha"] {
		t.Fatal("stale star")
	}
	press(&m, "NProjects 2")
	saveName(t, &m, "Projects 2")
	verify(m.target())
	finishUndo(t, &m, special(&m, tea.KeyCtrlZ), "Projects")
	verify(m.target())
	press(&m, ":undo")
	finishUndo(t, &m, special(&m, tea.KeyEnter), "alpha")
	verify(old)
	if special(&m, tea.KeyCtrlZ) != nil || m.err == "" {
		t.Fatal("replayed empty undo stack")
	}
}

func TestUndoRestrictedToOriginalItemAndDirectory(t *testing.T) {
	m := fixture(t)
	press(&m, "Nmoved")
	saveName(t, &m, "moved")
	step(&m, special(&m, tea.KeyRight)())
	if special(&m, tea.KeyCtrlZ) != nil || m.err == "" {
		t.Fatal("undo from inside moved folder")
	}
	step(&m, special(&m, tea.KeyLeft)())
	check(t, os.WriteFile("alpha", []byte("unrelated"), 0600))
	step(&m, special(&m, tea.KeyCtrlZ)())
	if m.err == "" || m.panel.kind != closed || contents(t, "alpha") != "unrelated" {
		t.Fatal(m.View())
	}
	check(t, os.Rename("alpha", "other"))
	cmd := special(&m, tea.KeyCtrlZ)
	check(t, os.Rename("moved", "away"))
	check(t, os.Mkdir("moved", 0700))
	step(&m, cmd())
	if m.err == "" || special(&m, tea.KeyCtrlZ) != nil {
		t.Fatal("undid a different item")
	}
	if _, err := os.Lstat("alpha"); !os.IsNotExist(err) {
		t.Fatal("replacement was renamed")
	}
}

func TestUndoRestoresOriginalBytesAndEditedContents(t *testing.T) {
	m := fixture(t)
	press(&m, "/bad/Nclean")
	saveName(t, &m, "clean")
	finishUndo(t, &m, special(&m, tea.KeyCtrlZ), "bad\n\x1b[31m")
	if strings.Contains(ansi.Strip(m.View()), "bad\n") {
		t.Fatal("unsafe original name in view")
	}
	press(&m, "/a file/Nnote.md")
	saveName(t, &m, "note.md")
	check(t, os.WriteFile("note.md", []byte("edited"), 0600))
	finishUndo(t, &m, special(&m, tea.KeyCtrlZ), "a file")
	if contents(t, "a file") != "edited" {
		t.Fatal("lost edits")
	}
}

func TestRenameFailsClosedOnBadOrConcurrentBookmarks(t *testing.T) {
	m := fixture(t)
	press(&m, "m")
	file := dataPath("bookmarks.json")
	raw := contents(t, file)
	check(t, os.WriteFile(file, []byte("broken"), 0600))
	press(&m, "Nnew")
	step(&m, special(&m, tea.KeyEnter)())
	if m.err == "" || contents(t, file) != "broken" || m.lastRename() >= 0 {
		t.Fatal("ignored invalid bookmarks")
	}
	check(t, os.WriteFile(file, []byte(raw), 0600))
	from := m.target()
	edit, err := linkedBookmarks(from, filepath.Join(m.cwd, "new"))
	check(t, err)
	check(t, saveBookmark("concurrent", m.cwd, nil))
	before := contents(t, file)
	root, err := os.OpenRoot(m.cwd)
	check(t, err)
	defer root.Close()
	dir, err := root.Open(".")
	check(t, err)
	defer dir.Close()
	err = moveWithBookmarks(root, int(dir.Fd()), m.panel.edit.source, "new", edit)
	if err == nil || !strings.Contains(err.Error(), "rolled back") || contents(t, file) != before {
		t.Fatal(err)
	}
	if got, err := bookmarkTarget("alpha"); err != nil || got != from {
		t.Fatal("could not restore original", got, err)
	}
}

func TestCommandZModeAndPaste(t *testing.T) {
	m := fixture(t)
	press(&m, "Nrenamed")
	saveName(t, &m, "renamed")
	var out strings.Builder
	ui := terminalBrowser{m, &out}
	if !ui.modifiedKeys() {
		t.Fatal("Command+Z disabled after rename")
	}
	var input terminalInput
	for _, s := range []string{"\x1b[122;9u", "\x1b[122;5u", "\x1a"} {
		data := []byte(s)
		if got := string(data[:input.normalize(data)]); got != "\x1a" {
			t.Fatalf("lost undo key %q", got)
		}
	}
	paste := "\x1b[200~\x1b[122;9u\x1b[201~"
	data := []byte(paste)
	if string(data[:input.normalize(data)]) != paste {
		t.Fatal("paste activated undo")
	}
	next, cmd := ui.Update(tea.KeyMsg{Type: tea.KeyCtrlZ})
	if out.String() != ansi.PopKittyKeyboard(1) {
		t.Fatal("keyboard mode left active")
	}
	m = next.(terminalBrowser).model
	finishUndo(t, &m, cmd, "alpha")
}

func TestQuitWaitsForLinkedRename(t *testing.T) {
	m := fixture(t)
	press(&m, "mNnew")
	save := special(&m, tea.KeyEnter)
	if special(&m, tea.KeyCtrlC) != nil || m.quitting {
		t.Fatal("quit before link update")
	}
	if step(&m, save()) == nil || !m.quitting || m.selected != "" {
		t.Fatal("pending quit lost")
	}
	if got, err := bookmarkTarget("alpha"); err != nil || got != filepath.Join(m.cwd, "new") {
		t.Fatal(got, err)
	}
}

func TestUndoIgnoresCreationAndTextEditing(t *testing.T) {
	m := fixture(t)
	press(&m, "nempty")
	saveName(t, &m, "empty")
	if special(&m, tea.KeyCtrlZ) != nil {
		t.Fatal("undo attempted to remove folder")
	}
	press(&m, "Nkept")
	saveName(t, &m, "kept")
	press(&m, "Ndraft")
	if special(&m, tea.KeyCtrlZ) != nil || m.panel.input != "draft" {
		t.Fatal("undo while editing")
	}
	special(&m, tea.KeyEsc)
	press(&m, "/")
	if special(&m, tea.KeyCtrlZ) != nil || !m.filtering {
		t.Fatal("undo in search")
	}
	if _, err := os.Stat("kept"); err != nil {
		t.Fatal(err)
	}
}
