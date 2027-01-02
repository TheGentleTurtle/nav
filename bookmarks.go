package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

// Paths are byte strings. JSON encodes []byte losslessly, even on filesystems
// where the filename is not valid UTF-8.
type bookmarks map[string][]byte

// Index by directory and raw entry name. Drawing a star should cost two
// map lookups, with no I/O, path construction, or changes to the listing.
func (m *model) indexMarks(marks bookmarks) {
	m.saved = make(map[string]map[string]bool)
	for _, raw := range marks {
		path := filepath.Clean(string(raw))
		dir := filepath.Dir(path)
		if m.saved[dir] == nil {
			m.saved[dir] = make(map[string]bool)
		}
		m.saved[dir][filepath.Base(path)] = true
	}
}

func (m *model) reloadMarks() {
	// Unreadable bookmarks must not prevent ordinary navigation. The
	// bookmark commands report errors and refuse to overwrite bad data.
	marks, _, _ := readBookmarks()
	m.indexMarks(marks)
}

var bookmarkName = regexp.MustCompile("^[a-zA-Z0-9][a-zA-Z0-9_.-]{0,63}$")
var invalidBookmarkName = errors.New("use 1–64 letters or digits, with . - _ allowed after the first")

func dataPath(name string) string { return filepath.Join(filepath.Dir(configPath()), name) }

func readBookmarks() (bookmarks, []byte, error) {
	raw, err := readRegular(dataPath("bookmarks.json"))
	if err != nil {
		return nil, nil, err
	}
	marks := bookmarks{}
	if raw != nil {
		if json.Unmarshal(raw, &marks) != nil || marks == nil {
			return nil, nil, fmt.Errorf("invalid bookmarks.json")
		}
		for name, b := range marks {
			if !bookmarkName.MatchString(name) || !filepath.IsAbs(string(b)) || strings.ContainsRune(string(b), 0) {
				return nil, nil, fmt.Errorf("invalid bookmark %q", name)
			}
		}
	}
	return marks, raw, nil
}

func bookmarkTarget(name string) (string, error) {
	marks, _, err := readBookmarks()
	if err != nil {
		return "", err
	}
	return marks.target(name)
}

func (marks bookmarks) target(name string) (string, error) {
	path, ok := marks[name]
	if !ok {
		return "", fmt.Errorf("no bookmark %q · press b in nav to browse", name)
	}
	info, err := os.Stat(string(path))
	if err != nil {
		if os.IsNotExist(err) {
			return "", fmt.Errorf("folder missing · select its new location and use M to relink %s", name)
		}
		return "", err
	}
	if !info.IsDir() {
		return "", fmt.Errorf("bookmark %q no longer points to a folder", name)
	}
	return string(path), nil
}

func saveBookmark(name, path string, expected []byte) error {
	if !bookmarkName.MatchString(name) {
		return invalidBookmarkName
	}
	marks, raw, err := readBookmarks()
	if err != nil {
		return err
	}
	if string(marks[name]) != string(expected) {
		return fmt.Errorf("bookmark changed · reopen bookmarks")
	}
	if path == "" {
		delete(marks, name)
	} else {
		if !filepath.IsAbs(path) || strings.IndexByte(path, 0) >= 0 {
			return fmt.Errorf("expected absolute bookmark path")
		}
		marks[name] = []byte(path)
	}
	return marks.save(raw)
}

func (marks bookmarks) edit(raw []byte) (*fileEdit, error) {
	data, err := json.MarshalIndent(marks, "", "  ")
	if err != nil {
		return nil, err
	}
	return &fileEdit{dataPath("bookmarks.json"), raw, append(data, '\n')}, nil
}

func (marks bookmarks) save(raw []byte) error {
	edit, err := marks.edit(raw)
	if err != nil {
		return err
	}
	return edit.apply()
}

func renameBookmark(from, to string, expected []byte) error {
	if !bookmarkName.MatchString(to) {
		return invalidBookmarkName
	}
	marks, raw, err := readBookmarks()
	if err != nil {
		return err
	}
	if marks[from] == nil || string(marks[from]) != string(expected) {
		return fmt.Errorf("bookmark changed · reopen bookmarks")
	}
	if from == to {
		return nil
	}
	if marks[to] != nil {
		return fmt.Errorf("name already taken · choose another")
	}
	marks[to] = marks[from]
	delete(marks, from)
	return marks.save(raw)
}

// Prepare a single conditional replacement before moving the directory.
// Match whole path components, keeping all aliases and raw descendant bytes.
func linkedBookmarks(from, to string) (*fileEdit, error) {
	marks, raw, err := readBookmarks()
	if err != nil {
		return nil, err
	}
	changed := false
	for name, b := range marks {
		path := string(b)
		if path == from || strings.HasPrefix(path, from+string(filepath.Separator)) {
			marks[name] = []byte(to + path[len(from):])
			changed = true
		}
	}
	if !changed {
		return nil, nil
	}
	if strings.HasPrefix(dataPath("bookmarks.json"), from+string(filepath.Separator)) {
		return nil, fmt.Errorf("folder contains the active bookmark file")
	}
	return marks.edit(raw)
}

// Match Enter's destination, including directory links. Never silently
// bookmark the parent if a highlighted directory disappeared.
func (m model) bookmarkFolder() (string, error) {
	if len(m.entries) == 0 && m.filter != "" {
		return "", fmt.Errorf("No match · Esc to clear the search")
	}
	target := m.target()
	info, err := os.Stat(target)
	if err != nil {
		return "", err
	}
	if info.IsDir() {
		return target, nil
	}
	if len(m.entries) == 0 || m.entries[m.cursor].IsDir() {
		return "", fmt.Errorf("Folder changed · r to refresh")
	}
	return m.cwd, nil
}

// Derive a shell-friendly alias without changing how paths are stored.
// Keep both entries when two different folders have the same basename.
func (marks bookmarks) aliasFor(path string) (string, bool) {
	var existing string
	for name, saved := range marks {
		if string(saved) == path && (existing == "" || name < existing) {
			existing = name
		}
	}
	if existing != "" {
		return existing, true
	}
	var slug strings.Builder
	separator := false
	for _, r := range strings.ToLower(filepath.Base(path)) {
		if !(r >= 'a' && r <= 'z' || r >= '0' && r <= '9') {
			separator = slug.Len() > 0
			continue
		}
		if separator {
			slug.WriteByte('-')
			separator = false
		}
		slug.WriteRune(r)
		if slug.Len() >= 62 {
			break
		}
	}
	base := slug.String()
	if base == "" {
		base = "folder"
	}
	name := base
	for i := 2; marks[name] != nil; i++ {
		suffix := fmt.Sprintf("-%d", i)
		name = base[:min(len(base), 64-len(suffix))] + suffix
	}
	return name, false
}
