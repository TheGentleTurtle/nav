package main

import (
	"errors"
	"os"
	"strings"
	"time"
	"unicode"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/sahilm/fuzzy"
)

type nameResult struct{ err error }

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
	if err := checkName(name); err != nil {
		return err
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
	now, err := root.Lstat(source.Name())
	if err != nil || !os.SameFile(source, now) || (!now.Mode().IsRegular() && !now.IsDir()) {
		return errors.New("Item changed · Esc then r to refresh")
	}
	return renameExclusive(int(dir.Fd()), source.Name(), name)
}

func (m model) submitName() (tea.Model, tea.Cmd) {
	source, name := m.panel.edit.source, m.panel.input
	if source != nil && name == source.Name() {
		m.panel = panel{}
		return m, nil
	}
	if err := checkName(name); err != nil {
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
	if err := result.err; err != nil {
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
		m.flash = "Renamed to " + name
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
	m.cache = nil
	m.detailID++
	m.detail, m.previewLines = "", nil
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
