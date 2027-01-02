package main

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"
	"unicode"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/sahilm/fuzzy"
)

type nameResult struct{ err error }

// Retain only session-local renames. The original entry supplies both the
// exact bytes to restore and the identity to check before undoing a move.
type renameRecord struct {
	parent, original os.FileInfo
	current          string
}

func (m model) lastRename() int {
	if m.stamp != nil {
		for i := len(m.renames) - 1; i >= 0; i-- {
			if os.SameFile(m.renames[i].parent, m.stamp) {
				return i
			}
		}
	}
	return -1
}

func (m model) undoRename() (tea.Model, tea.Cmd) {
	i := m.lastRename()
	if i < 0 {
		m.err = "No rename to undo in this folder"
		return m, nil
	}
	record := m.renames[i]
	now, err := os.Lstat(filepath.Join(m.cwd, record.current))
	if err != nil || !os.SameFile(record.original, now) {
		m.err = "Can't undo · renamed item moved or changed"
		return m, nil
	}
	name := record.original.Name()
	m.panel = panel{kind: editName, input: name, cursor: len(name), edit: nameEdit{source: now, undo: true}}
	return m.submitName()
}

func checkName(name string) error {
	switch {
	case strings.TrimSpace(name) == "":
		return errors.New("Enter a name")
	case name == "." || name == ".." || strings.ContainsRune(name, '/'):
		return errors.New("Enter one name, without a path")
	}
	for _, r := range name {
		if unicode.IsControl(r) || unicode.Is(unicode.Bidi_Control, r) || r == '\u2028' || r == '\u2029' {
			return errors.New("Remove line breaks and control characters")
		}
	}
	return nil
}

// Bind both operations to the displayed directory, even if an ancestor is
// moved or replaced. The OS must reject existing destinations atomically.
func applyName(path string, stamp, source os.FileInfo, name string) error {
	if !filepath.IsLocal(name) || name == "." || name != filepath.Base(name) {
		return errors.New("Enter one name, without a path")
	}
	root, err := os.OpenRoot(path)
	if err != nil {
		return err
	}
	defer root.Close()
	dir, err := root.Open(".")
	if err != nil {
		return err
	}
	defer dir.Close()
	current, err := dir.Stat()
	if err != nil || stamp == nil || !os.SameFile(stamp, current) {
		return errors.New("Folder changed · Esc then r to refresh")
	}
	if source == nil {
		return root.Mkdir(name, 0777)
	}
	var links *fileEdit
	if source.IsDir() {
		links, err = linkedBookmarks(filepath.Join(path, source.Name()), filepath.Join(path, name))
		if err != nil {
			return fmt.Errorf("Check bookmarks before renaming · %v", err)
		}
	}
	return moveWithBookmarks(root, int(dir.Fd()), source, name, links)
}

func moveWithBookmarks(root *os.Root, fd int, source os.FileInfo, name string, links *fileEdit) error {
	now, err := root.Lstat(source.Name())
	if err != nil || !os.SameFile(source, now) || (!now.Mode().IsRegular() && !now.IsDir()) {
		return errors.New("Item changed · Esc then r to refresh")
	}
	if err := renameExclusive(fd, source.Name(), name); err != nil || links == nil {
		return err
	}
	if err := links.apply(); err != nil {
		// A concurrent edit or permissions change must never cause us to
		// overwrite another writer's bookmarks or a replacement folder.
		moved, statErr := root.Lstat(name)
		if statErr != nil || !os.SameFile(source, moved) || renameExclusive(fd, name, source.Name()) != nil {
			return fmt.Errorf("Check %q and bookmarks · couldn't roll back rename · %v", name, err)
		}
		return fmt.Errorf("Rename rolled back · couldn't update bookmarks · %v", err)
	}
	return nil
}

func (m model) submitName() (tea.Model, tea.Cmd) {
	source, name := m.panel.edit.source, m.panel.input
	if source != nil && name == source.Name() {
		m.panel = panel{}
		return m, nil
	}
	// Undo uses a basename returned by the OS, even for a pre-existing
	// filename containing e.g. newlines. User drafts must pass validation.
	if err := checkName(name); !m.panel.edit.undo && err != nil {
		m.err = err.Error()
		return m, nil
	}
	m.panel.edit.saving = true
	path, stamp := m.cwd, m.stamp
	return m, func() tea.Msg {
		return nameResult{applyName(path, stamp, source, name)}
	}
}

func (m model) finishName(result nameResult) (tea.Model, tea.Cmd) {
	if m.panel.kind != editName || !m.panel.edit.saving {
		return m, nil
	}
	m.panel.edit.saving = false
	if m.panel.edit.quit && result.err == nil {
		return m.quit("")
	}
	if err := result.err; err != nil {
		if m.panel.edit.undo {
			m.panel = panel{}
			m.err = "Can't undo · " + err.Error()
			if errors.Is(err, os.ErrExist) {
				m.err = "Can't undo · original name already taken"
			}
			return m, nil
		}
		m.panel.edit.quit = false
		switch {
		case errors.Is(err, os.ErrExist):
			m.err = "Name already taken · choose another"
		case errors.Is(err, os.ErrPermission):
			m.err = "Permission denied · check folder access"
		default:
			m.err = err.Error()
		}
		return m, nil
	}
	name := m.panel.input
	m.flash = "Created " + name
	if source := m.panel.edit.source; source != nil {
		if m.panel.edit.undo {
			i := m.lastRename()
			m.renames = slices.Delete(m.renames, i, i+1)
			m.flash = "Restored " + name
		} else {
			if len(m.renames) == 32 {
				m.renames = slices.Delete(m.renames, 0, 1)
			}
			m.renames = append(m.renames, renameRecord{m.stamp, source, name})
			m.flash = "Renamed to " + name + " · ⌘Z / Ctrl+Z undo"
		}
		if source.IsDir() {
			m.reloadMarks()
		}
		if m.anchor == source.Name() {
			m.anchor = name
		}
	}
	m.panel = panel{}
	// Reveal the result without changing saved preferences or losing a
	// search that still matches. Drop stale prefetches before reloading.
	if strings.HasPrefix(name, ".") {
		m.showHidden = true
	}
	m.cache, m.previewMemo = nil, nil
	m.clearDetails()
	m.history[m.cwd] = name
	m.newJob()
	m.loading = true
	// Only drop the current filter when the replacement listing arrives.
	// Esc or a failed scan must leave the visible snapshot consistent.
	refresh := m
	if m.filter != "" && len(fuzzy.Find(m.filter, []string{name})) == 0 {
		refresh.filter = ""
	}
	return m, tea.Batch(refresh.scan(m.cwd), tea.Tick(2*time.Second, func(time.Time) tea.Msg { return clearFlashMsg{} }))
}
