package main

import (
	"bytes"
	"context"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"
	"unicode/utf8"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"
)

// Immutable, name-sorted snapshots. The UI owns the cache and only accepts
// prefetches from the current selection. Manual reloads bypass it.
type snapshot struct {
	path            string
	info            os.FileInfo
	hidden, folders bool
	entries         []os.DirEntry
}

type dirCache []snapshot

func (c dirCache) lookup(path string, hidden, folders bool) snapshot {
	for _, s := range c {
		if s.path == path && s.hidden == hidden && s.folders == folders {
			return s
		}
	}
	return snapshot{}
}

func (c *dirCache) remember(s snapshot) {
	if s.info == nil || len(s.entries) > 20000 {
		return
	}
	next := dirCache{s}
	count := len(s.entries)
	for _, old := range *c {
		if old.path == s.path {
			continue
		}
		if len(next) >= 8 || count+len(old.entries) > 20000 {
			break
		}
		next = append(next, old)
		count += len(old.entries)
	}
	*c = next
}

func sameDirectory(a, b os.FileInfo) bool {
	return a != nil && b != nil && os.SameFile(a, b) && a.ModTime() == b.ModTime() && a.Mode() == b.Mode()
}

type pollDirectory struct {
	path string
	info os.FileInfo
}

func watchDirectory(path string) tea.Cmd {
	return tea.Tick(2*time.Second, func(time.Time) tea.Msg {
		info, _ := os.Stat(path)
		return pollDirectory{path, info}
	})
}

func (m model) splitView() bool { return m.preview && m.width >= 72 && m.height >= 6 }

func (m model) showParent() bool {
	return m.splitView() && m.width >= 118 && filepath.Dir(m.cwd) != m.cwd
}

// Partial samples are eligible for display reuse only. They must never
// become a directory listing, even if the timestamp is unchanged.
type previewRecord struct {
	path            string
	info            os.FileInfo
	hidden, folders bool
	lines           []string
	text            string
}

func (m *model) acceptPreview(v detailMsg) {
	if v.record.info != nil {
		next := []previewRecord{v.record}
		for _, old := range m.previewMemo {
			if len(next) == 8 {
				break
			}
			if old.path != v.record.path {
				next = append(next, old)
			}
		}
		m.previewMemo = next
	}
	m.cache.remember(v.child)
	if v.parent.path == "" {
		return
	}
	m.cache.remember(v.parent)
	m.parent, m.parentFocus = v.parent, -1
	for i, e := range v.parent.entries {
		if e.Name() == filepath.Base(m.cwd) {
			m.parentFocus = i
			break
		}
	}
}

func (m model) sampleDirectory(ctx context.Context, path string, info os.FileInfo) (snapshot, int, error) {
	if cached := m.cache.lookup(path, m.showHidden, m.foldersOnTop); sameDirectory(cached.info, info) {
		return cached, len(cached.entries), nil
	}
	f, err := os.Open(path)
	if err != nil {
		return snapshot{}, 0, err
	}
	defer f.Close()
	opened, err := f.Stat()
	if err != nil || !os.SameFile(opened, info) {
		return snapshot{}, 0, os.ErrInvalid
	}
	batch, err := f.ReadDir(1001)
	if err != nil && err != io.EOF {
		return snapshot{}, 0, err
	}
	entries := batch[:0]
	for _, e := range batch[:min(len(batch), 1000)] {
		if m.showHidden || !strings.HasPrefix(e.Name(), ".") {
			entries = append(entries, e)
		}
	}
	if err = sortEntries(ctx, entries, sortName, m.foldersOnTop); err != nil {
		return snapshot{}, 0, err
	}
	if len(batch) > 1000 {
		info = nil
	}
	count := len(entries)
	if info == nil {
		count = len(batch)
	}
	return snapshot{path, info, m.showHidden, m.foldersOnTop, entries}, count, nil
}

func previewFile(path string, info os.FileInfo) []string {
	if !info.Mode().IsRegular() {
		return []string{"Special file · no preview"}
	}
	f, err := os.Open(path)
	if err != nil {
		return []string{"Unreadable file"}
	}
	defer f.Close()
	opened, err := f.Stat()
	if err != nil || !os.SameFile(info, opened) {
		return []string{"File changed"}
	}
	const limit = 16 << 10
	data, err := io.ReadAll(io.LimitReader(f, limit+1))
	if err != nil {
		return []string{"Read failed"}
	}
	if len(data) == 0 {
		return []string{"Empty file"}
	}
	more := len(data) > limit
	if more {
		data = data[:limit]
		for i := 0; i < 3 && !utf8.Valid(data); i++ {
			data = data[:len(data)-1]
		}
	}
	if bytes.IndexByte(data, 0) >= 0 || !utf8.Valid(data) {
		return []string{"Binary file · " + humanSize(info.Size())}
	}
	text := strings.ReplaceAll(string(data), "\r\n", "\n")
	lines := strings.SplitN(strings.TrimSuffix(text, "\n"), "\n", 201)
	if len(lines) > 200 {
		lines = lines[:200]
		more = true
	}
	for i, s := range lines {
		lines[i] = display(strings.ReplaceAll(s, "\t", "    "))
	}
	if more {
		lines = append(lines, "…")
	}
	return lines
}

func (m model) readPreview(ctx context.Context, path string, id uint64) detailMsg {
	r := detailMsg{id: id}
	if m.showParent() && m.parent.path == "" {
		dir := filepath.Dir(m.cwd)
		if info, err := os.Stat(dir); err == nil {
			r.parent, _, _ = m.sampleDirectory(ctx, dir, info)
		}
	}
	if ctx.Err() != nil || len(m.entries) == 0 {
		return r
	}
	info, err := os.Lstat(path)
	if err != nil {
		r.text, r.lines = "unavailable", []string{"Item unavailable"}
		return r
	}
	if info.Mode()&os.ModeSymlink != 0 {
		r.text = "link"
		r.lines = []string{"Link unavailable"}
		if dest, err := os.Readlink(path); err == nil {
			r.lines = []string{"→ " + display(dest)}
		}
		return r
	}
	if !info.IsDir() {
		// Keep file contents out of the session cache.
		r.text, r.lines = fileDetail(info), previewFile(path, info)
		return r
	}
	for _, old := range m.previewMemo {
		if old.path == path && old.hidden == m.showHidden && old.folders == m.foldersOnTop && sameDirectory(old.info, info) {
			r.text, r.lines = old.text, old.lines
			return r
		}
	}
	s, count, err := m.sampleDirectory(ctx, path, info)
	if err != nil {
		r.text, r.lines = "unavailable", []string{"Unreadable folder"}
		return r
	}
	r.text = itemCount(count)
	if count > 1000 {
		r.text = "1000+ items"
	}
	if s.info == nil {
		r.lines = append(r.lines, "First 1,000 entries…")
	} else {
		r.child = s
	}
	for _, e := range s.entries[:min(200, len(s.entries))] {
		r.lines = append(r.lines, previewName(e))
	}
	if len(r.lines) == 0 {
		r.lines = []string{"Empty folder"}
	}
	r.record = previewRecord{path, info, m.showHidden, m.foldersOnTop, r.lines, r.text}
	return r
}

func previewName(e os.DirEntry) string {
	name := display(e.Name())
	if e.IsDir() {
		name += "/"
	} else if e.Type()&os.ModeSymlink != 0 {
		name += " →"
	}
	return name
}

func padCell(s string, w int) string {
	s = clip(s, w)
	return s + strings.Repeat(" ", max(0, w-ansi.StringWidth(s)))
}

// Combine only visible rows. The command and search bars retain full width.
func (m model) composePanes(lines []string, vh, left, center int) {
	sep := dimStyle.Render(" │ ")
	right := m.width - left - center - 3
	start := 0
	if left > 0 {
		right -= 3
		start = max(0, m.parentFocus-vh/2)
	}
	label := "Preview"
	if len(m.entries) > 0 {
		label = display(m.entries[m.cursor].Name())
	}
	for i := 0; i <= vh; i++ {
		var a, b string
		if i == 0 {
			a = dimStyle.Render(tail(display(filepath.Base(filepath.Dir(m.cwd)))+"/", left))
			b = searchInput.Render(clip(label, right))
		} else {
			j := start + i - 1
			if j < len(m.parent.entries) {
				a = previewName(m.parent.entries[j])
				if j == m.parentFocus {
					a = searchInput.Render("> " + a)
				}
			}
			if i <= len(m.previewLines) {
				b = m.previewLines[i-1]
			} else if i == 1 && len(m.previewLines) == 0 && len(m.entries) > 0 {
				b = dimStyle.Render("…")
			}
		}
		row := padCell(lines[i], center) + sep + clip(b, right)
		if left > 0 {
			row = padCell(a, left) + sep + row
		}
		lines[i] = row
	}
}
