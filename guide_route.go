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

// Progress is independent of the current folder. A detour never awards
// credit or discards a step the user has already completed.
type practiceStep int

const (
	moveDown practiceStep = iota
	moveUp
	openFirst
	returnToRoot
	highlightSearch
	openSearch
	startSearch
	typeHome
	chooseHome
	routeComplete
)

type practiceRoute struct {
	folder  practiceFolder
	cursor  int
	offset  int
	step    practiceStep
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

func (r practiceRoute) progress() string {
	return fmt.Sprintf("%d / %d", min(r.step+1, routeComplete), routeComplete)
}

func (r *practiceRoute) complete(step practiceStep) {
	if r.step == step {
		r.step++
	}
}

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
	if strings.EqualFold(query, "home") {
		r.complete(typeHome)
	}
}

func (r *practiceRoute) typeQuery(text string) {
	query := r.query
	for _, ch := range text {
		if ch == '/' {
			r.editing = !r.editing
			if r.editing {
				r.complete(startSearch)
			}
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
	// Revisiting the movement reference must leave a search in progress alone.
	if g.page == moveLesson && g.practiced[moveLesson] {
		if k.Type == tea.KeyEnter || k.Type == tea.KeyTab {
			return m.lessonAt(browseLesson)
		}
		return m, nil
	}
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
		// A fast sequence of Vim keys may arrive in a single terminal
		// read. Only replay movement, never treat arbitrary text as keys.
		moves, query, search := strings.Cut(key, "/")
		if strings.Trim(moves, "hjkl") != "" {
			return m, nil
		}
		for _, move := range moves {
			next, _ := m.routeKey(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{move}})
			m = next.(model)
			if g.menu {
				return m, nil
			}
		}
		if search && r.folder == practiceSearch {
			r.typeQuery("/" + query)
		}
		return m, nil
	}
	b := r.browser(&m)
	if b.moveCursor(key) {
		b.fixOffset()
		r.cursor, r.offset = b.cursor, b.offset
		if r.folder == practiceRoot {
			switch key {
			case "down", "j", "ctrl+n":
				if r.cursor == 1 {
					r.complete(moveDown)
					r.complete(highlightSearch)
				}
			case "up", "k", "ctrl+p":
				if r.cursor == 0 && r.step == moveUp {
					r.complete(moveUp)
					g.practiced[moveLesson] = true
					g.page = browseLesson
				}
			}
		}
		return m, nil
	}
	switch key {
	case "left", "h", "backspace":
		switch r.folder {
		case practiceRoot:
			return m, nil
		case practiceChild:
			r.complete(returnToRoot)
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
				r.complete(openFirst)
				r.folder, r.offset = practiceChild, 0
			case practiceSearch:
				r.complete(openSearch)
				r.folder, r.cursor, r.offset = practiceSearch, 0, 0
			case practiceTopics:
				g.menu, g.focus = true, int(jumpLesson)
			}
		}
	case "enter":
		if r.folder == practiceSearch && r.step == chooseHome && strings.EqualFold(r.query, "home") &&
			len(b.entries) > 0 && b.entries[b.cursor].Name() == "Home" {
			r.complete(chooseHome)
			g.practiced[browseLesson] = true
			return m.startFinale()
		}
	}
	return m, nil
}

type instruction struct{ key, action string }

func (i instruction) render(room int) string {
	if ansi.StringWidth(i.key)+2 > room {
		return tourAccent.Render(i.key)
	}
	key := tourKey.Render(" " + i.key + " ")
	space := room - ansi.StringWidth(key) - 1
	action := i.action
	if ansi.StringWidth(action) > space {
		// Keep a usable verb on small terminals without clipping a word.
		action, _, _ = strings.Cut(action, " ")
		if ansi.StringWidth(action) > space {
			return key
		}
	}
	return key + " " + tourTitle.Render(action)
}

func (r practiceRoute) instruction() instruction {
	switch {
	case r.folder == practiceChild:
		return instruction{"←", "Go back to Practice"}
	case r.folder == practiceSearch:
		switch {
		case r.step < startSearch:
			return instruction{"←", "Return to Practice first"}
		case r.step == chooseHome && strings.EqualFold(r.query, "home"):
			return instruction{"Enter", "Choose Home (practice only)"}
		case !r.editing:
			return instruction{"/", "Search this folder"}
		case r.query == "":
			return instruction{"Type home", "Filter by name"}
		}
		if rest, ok := strings.CutPrefix("home", strings.ToLower(r.query)); ok {
			return instruction{"Type “" + rest + "”", "Finish the search"}
		}
		return instruction{"Backspace", "Remove the typo"}
	case r.step == moveUp:
		if r.cursor == 0 {
			return instruction{"↓", "Return to the second row"}
		}
		return instruction{"↑", "Move back to the first row"}
	case r.step <= highlightSearch:
		if r.cursor == 2 {
			return instruction{"↓", "Wrap to the first row"}
		}
		if r.cursor == 1 {
			return instruction{"↑", "Return to the first row"}
		}
		switch r.step {
		case moveDown:
			return instruction{"↓", "Move down one row"}
		case highlightSearch:
			return instruction{"↓", "Select “Find a folder by name”"}
		default:
			return instruction{"→", "Open the highlighted folder"}
		}
	case r.cursor == 0:
		return instruction{"↓", "Select “Find a folder by name”"}
	case r.cursor == 2:
		return instruction{"↑", "Select “Find a folder by name”"}
	default:
		return instruction{"→", "Open this folder"}
	}
}

func (g *guideState) hintBar(room int) string {
	r := g.route
	prompt := r.instruction()
	prefix := tourSoft.Render(r.progress()) + "   "
	if ansi.StringWidth(prefix+prompt.key)+2 > room {
		prefix = ""
	}
	hint := prefix + prompt.render(room-ansi.StringWidth(prefix))
	controls := "? Topics   Esc Exit"
	if g.page == moveLesson || r.folder != practiceRoot {
		controls = "Esc Exit"
	} else if r.folder == practiceRoot && r.cursor == 2 {
		controls = fmt.Sprintf("→ More topics %d/%d   Esc Exit", g.topicCount(), extraTopics)
	}
	if ansi.StringWidth(hint)+ansi.StringWidth(controls)+4 <= room {
		hint += tourSoft.Render("    " + controls)
	} else if ansi.StringWidth(hint)+12 <= room {
		hint += tourSoft.Render("    Esc Exit")
	}
	return hint
}
