package main

import (
	"context"
	"fmt"
	"io/fs"
	"strings"
	"unicode"
	"unicode/utf8"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"
)

// These folders exist only in the guide. Their names never reach the disk,
// the directory cache, or the shell's selected path.
type practiceFolder string

const (
	practiceRoot   practiceFolder = ""
	practiceChild  practiceFolder = "Enter this folder"
	practiceSearch practiceFolder = "Find a folder by name"
	practiceTopics practiceFolder = "More topics"
)

const extraTopics = len(lessons) - int(jumpLesson)

type practiceRoute struct {
	folder  practiceFolder
	cursor  int
	offset  int
	done    int
	editing bool
	query   string
}

func (g *guideState) topicCount() int {
	n := 0
	for _, tried := range g.practiced[jumpLesson:] {
		if tried {
			n++
		}
	}
	return n
}

func (r practiceRoute) progress() string { return fmt.Sprintf("%d / 4", r.done) }

func (d practiceFolder) Name() string               { return string(d) }
func (d practiceFolder) IsDir() bool                { return true }
func (d practiceFolder) Type() fs.FileMode          { return fs.ModeDir }
func (d practiceFolder) Info() (fs.FileInfo, error) { return nil, fs.ErrInvalid }

var practiceFolders = map[practiceFolder][]fs.DirEntry{
	practiceRoot:   {practiceChild, practiceSearch, practiceTopics},
	practiceChild:  {practiceFolder("Go to the parent folder")},
	practiceSearch: {practiceFolder("Archive"), practiceFolder("Documents"), practiceFolder("Home"), practiceFolder("Photos"), practiceFolder("Projects")},
}

func (r practiceRoute) entries() ([]fs.DirEntry, [][]int) {
	return filterEntries(context.Background(), practiceFolders[r.folder], r.query)
}

// Give the renderer a detached listing. Never dispatch real commands,
// scans or detail requests against these display-only paths.
func (r practiceRoute) browser(live *model) model {
	path := "~/Practice"
	if r.folder != practiceRoot {
		path += "/" + r.folder.Name()
	}
	visible, hits := r.entries()
	b := model{
		width: live.width, height: live.height, config: live.config,
		sortMode: live.sortMode, showHidden: live.showHidden,
		cwd: path, allEntries: practiceFolders[r.folder], entries: visible,
		cursor: r.cursor, offset: r.offset, filter: r.query, filtering: r.editing, matchIndices: hits,
	}
	b.fixOffset()
	if len(visible) > 0 {
		folder := practiceFolder(visible[b.cursor].Name())
		count := len(practiceFolders[folder])
		if folder == practiceTopics {
			count = extraTopics
		}
		b.detail = itemCount(count)
	}
	return b
}

func (r *practiceRoute) filter(query string) {
	r.query, r.cursor, r.offset = query, 0, 0
	if entries, _ := r.entries(); len(entries) == 1 && entries[0].Name() == "Home" {
		r.done = max(r.done, 3)
	}
}

func (r *practiceRoute) typeQuery(text string) {
	query := r.query
	for _, ch := range text {
		if ch == '/' {
			r.editing = !r.editing
		} else if r.editing && unicode.IsPrint(ch) && len(query) < 64 {
			query += string(ch)
		}
	}
	if query != r.query {
		r.filter(query)
	}
}

func (m model) routeKey(k tea.KeyMsg) (tea.Model, tea.Cmd) {
	g := m.guide
	r := &g.route
	key := k.String()
	if r.folder == practiceSearch {
		switch {
		case k.Type == tea.KeyRunes && (r.editing || strings.HasPrefix(key, "/")):
			r.typeQuery(string(k.Runes))
			return m, nil
		case r.editing && k.Type == tea.KeySpace:
			r.typeQuery(" ")
			return m, nil
		case r.editing && key == "tab":
			r.editing = false
			return m, nil
		case r.editing && key == "backspace":
			_, size := utf8.DecodeLastRuneInString(r.query)
			r.filter(r.query[:len(r.query)-size])
			return m, nil
		case r.editing && key == "ctrl+u":
			r.filter("")
			return m, nil
		}
	}
	if k.Type == tea.KeyRunes && len(k.Runes) > 1 {
		return m, nil
	}
	b := r.browser(&m)
	if b.moveCursor(key) {
		b.fixOffset()
		r.cursor, r.offset = b.cursor, b.offset
		return m, nil
	}
	switch key {
	case "left", "h", "backspace":
		switch r.folder {
		case practiceRoot:
			return m.lessonAt(moveLesson)
		case practiceChild:
			r.done = max(r.done, 2)
			r.cursor = 0
		case practiceSearch:
			r.cursor = 1
			r.query, r.editing = "", false
		}
		r.folder, r.offset = practiceRoot, 0
	case "right", "l":
		if r.folder == practiceRoot {
			switch b.entries[b.cursor] {
			case practiceChild:
				r.folder, r.offset = practiceChild, 0
				r.done = max(r.done, 1)
			case practiceSearch:
				if r.done >= 2 {
					r.folder, r.cursor, r.offset = practiceSearch, 0, 0
				}
			case practiceTopics:
				g.menu, g.focus = true, int(jumpLesson)
			}
		}
	case "enter":
		if r.folder == practiceSearch && r.done == 3 && len(b.entries) > 0 && b.entries[b.cursor].Name() == "Home" {
			r.done = 4
			g.practiced[browseLesson] = true
			return m.startFinale()
		}
	}
	return m, nil
}

func (r practiceRoute) instruction(entries []fs.DirEntry) (full, short string) {
	switch r.folder {
	case practiceChild:
		return "←  Return to Practice", "← Back"
	case practiceSearch:
		switch {
		case len(entries) == 0 && !r.editing:
			return "/  Edit your search for Home", "/ Edit"
		case len(entries) == 0:
			return "Backspace edits, Ctrl+U clears.", "Ctrl+U"
		case r.done == 3 && entries[r.cursor].Name() == "Home":
			return "Enter  Choose Home and finish", "Enter ✓"
		case !r.editing:
			return "/  Search for Home", "/home"
		default:
			return "Type home to narrow the list.", "Type home"
		}
	}
	switch {
	case r.cursor == 2:
		return "→  Practice in your own folders", "→ Topics"
	case r.cursor == 1 && r.done < 2:
		return "↑ then →  Open the first folder", "↑ then →"
	case r.cursor == 1:
		return "→  Open the search exercise", "→ Open"
	case r.done >= 2:
		return "↓ then →  Open the next folder", "↓ then →"
	default:
		return "→  Enter the highlighted folder", "→ Open"
	}
}

func (r practiceRoute) hintBar(entries []fs.DirEntry, room, topics int) string {
	full, short := r.instruction(entries)
	prefix := r.progress() + "  "
	hint := prefix + full
	if ansi.StringWidth(hint) > room {
		hint = prefix + short
		if ansi.StringWidth(hint) > room {
			return short
		}
	}
	menu := fmt.Sprintf("  ? Topics %d/%d", topics, extraTopics)
	for _, suffix := range []string{menu + "  Esc Exit", "  Esc Exit"} {
		if ansi.StringWidth(hint+suffix) <= room {
			return hint + suffix
		}
	}
	return hint
}
