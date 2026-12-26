package main

import (
	"fmt"
	"strings"
	"unicode"
	"unicode/utf8"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/sahilm/fuzzy"
)

// These folders exist only in the guide. Their names never reach the disk,
// the directory cache, or the shell's selected path.
type practiceFolder int

const (
	practiceRoot practiceFolder = iota
	practiceChild
	practiceSearch
)

const extraTopics = len(lessons) - int(jumpLesson)

type practiceRoute struct {
	folder  practiceFolder
	cursor  int
	done    int
	editing bool
	query   string
	hint    string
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

var practiceNames = []string{"Archive", "Documents", "Home", "Photos", "Projects"}

func (r practiceRoute) entries() []string {
	switch r.folder {
	case practiceRoot:
		return []string{"Enter this folder", "Find a folder by name", "More topics"}
	case practiceChild:
		return []string{"Go to the parent folder"}
	}
	if r.query == "" {
		return practiceNames
	}
	var names []string
	for _, hit := range fuzzy.Find(r.query, practiceNames) {
		names = append(names, hit.Str)
	}
	return names
}

func (r *practiceRoute) filter(query string) {
	r.query, r.cursor = query, 0
	if names := r.entries(); len(names) == 1 && names[0] == "Home" {
		r.done = max(r.done, 3)
	}
}

func (r *practiceRoute) typeQuery(text string) {
	for _, ch := range text {
		if ch == '/' {
			r.editing = !r.editing
		} else if r.editing && unicode.IsPrint(ch) && len(r.query) < 64 {
			r.filter(r.query + string(ch))
		}
	}
}

func (m model) routeKey(k tea.KeyMsg) (tea.Model, tea.Cmd) {
	g := m.guide
	r := &g.route
	r.hint = ""
	key := k.String()
	if r.folder == practiceSearch {
		switch {
		case k.Type == tea.KeyRunes && (r.editing || strings.HasPrefix(key, "/")):
			r.typeQuery(string(k.Runes))
			return m, nil
		case r.editing && k.Type == tea.KeySpace:
			r.typeQuery(" ")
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
	names := r.entries()
	switch key {
	case "up", "down", "k", "j":
		delta := 1
		if key == "up" || key == "k" {
			delta = -1
		}
		if len(names) > 0 {
			r.cursor = (r.cursor + delta + len(names)) % len(names)
		}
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
		r.folder = practiceRoot
	case "right", "l":
		if r.folder == practiceRoot {
			switch r.cursor {
			case 0:
				r.folder = practiceChild
				r.done = max(r.done, 1)
			case 1:
				if r.done >= 2 {
					r.folder, r.cursor = practiceSearch, 0
				} else {
					r.hint = "↑ then →  Open the first folder."
				}
			case 2:
				g.menu, g.focus = true, int(jumpLesson)
			}
		}
	case "enter":
		if r.folder == practiceSearch && r.done == 3 && len(names) > 0 && names[r.cursor] == "Home" {
			r.done = 4
			g.practiced[browseLesson] = true
			return m.startFinale()
		}
	}
	return m, nil
}

func (r practiceRoute) instruction(names []string) string {
	if r.hint != "" {
		return r.hint
	}
	switch r.folder {
	case practiceChild:
		return "←  Return to Practice"
	case practiceSearch:
		switch {
		case len(names) == 0 && !r.editing:
			return "/  Edit your search for Home"
		case len(names) == 0:
			return "Backspace edits, Ctrl+U clears."
		case r.done == 3 && names[r.cursor] == "Home":
			return "Enter  Choose Home and finish"
		case !r.editing:
			return "/  Search for Home"
		default:
			return "Type home to narrow the list."
		}
	}
	switch {
	case r.cursor == 2:
		return "→  Try more skills in your own folders"
	case r.cursor == 1 && r.done < 2:
		return "↑  Start with the first folder"
	case r.cursor == 1:
		return "→  Open the search exercise"
	case r.done >= 2:
		return "↓ then →  Open the next folder"
	default:
		return "→  Enter the highlighted folder"
	}
}

func (r practiceRoute) card(w, h, topics int) []string {
	box := w >= 36 && h >= 11
	if box {
		w, h = min(54, w-6), h-2
	}
	path := [...]string{"Practice/", "Practice/Enter this folder/", "Practice/Find a folder by name/"}[r.folder]
	names := r.entries()
	hint := r.instruction(names)
	if h < 4 {
		return []string{r.progress() + "  " + hint}
	}
	rows := []string{tourAccent.Render(columns(path, r.progress(), w))}
	if h >= 8 {
		filled := w * r.done / 4
		rows = append(rows, tourDone.Render(strings.Repeat("━", filled))+tourSoft.Render(strings.Repeat("─", w-filled)))
	}
	if r.folder == practiceSearch && (r.editing || r.query != "") {
		query := "/ " + display(r.query)
		if r.editing {
			query += "▏"
		}
		rows = append(rows, searchInput.Render(tail(query, w)))
	}
	footer := "↑↓ Move   ← Parent   ? Topics   Esc Exit"
	if w < 40 {
		footer = "↑↓ Move  ? Topics  Esc Exit"
	}
	timeline := h >= 10 && w >= 42
	room := h - len(rows) - 2
	if timeline {
		room--
	}
	room = max(1, room)
	start := max(0, min(r.cursor-room/2, len(names)-room))
	for i := start; i < min(len(names), start+room); i++ {
		mark, style, info := "  ", tourSoft, ""
		if r.folder == practiceRoot {
			switch {
			case i == 0 && r.done >= 2, i == 1 && r.done >= 3:
				info = "✓"
			case i == 2:
				info = fmt.Sprintf("%d/%d", topics, extraTopics)
			}
		}
		if i == r.cursor {
			mark, style = "› ", tourAccent
		}
		name := names[i] + "/"
		if r.folder == practiceChild {
			name = "../  " + names[i]
		}
		rows = append(rows, style.Render(columns(mark+name, info, w)))
	}
	if len(names) == 0 {
		rows = append(rows, tourSoft.Render("  No matching folders"))
	}
	// Keep the card anchored as folders open or search results narrow.
	for len(rows) < min(7, h-2) {
		rows = append(rows, "")
	}
	if timeline {
		var steps []string
		for i, label := range []string{"Open", "Return", "Search", "Choose"} {
			if r.done > i {
				steps = append(steps, tourDone.Render("✓ "+label))
			} else if i == r.done {
				steps = append(steps, tourAccent.Render("› "+label))
			} else {
				steps = append(steps, tourSoft.Render("· "+label))
			}
		}
		rows = append(rows, strings.Join(steps, "   "))
	}
	rows = append(rows, tourTitle.Render(hint), tourSoft.Render(footer))
	if box {
		return guideBox(rows, w)
	}
	return rows
}
