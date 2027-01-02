package main

import (
	"encoding/json"
	"fmt"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/sahilm/fuzzy"
)

type toolMode int

const (
	closed toolMode = iota
	palette
	bookmarkList
	quickJump
	namedSave
	confirmReplace
	confirmDelete
	uninstallHelp
	editName
)

type panel struct {
	kind   toolMode
	input  string
	cursor int
	marks  bookmarks
	dest   string
	items  []choice
	edit   nameEdit
}

type choice struct{ label, key string }

var browserGroups = []struct {
	title string
	items []choice
}{
	{"Files & folders", []choice{
		{"New folder", "n"}, {"Rename file or folder", "N"}, {"Undo rename", "ctrl+z"}, {"Enter folder", "l"},
		{"Go to parent directory", "h"}, {"Go to home directory", "~"},
	}},
	{"Actions", []choice{
		{"Copy absolute path", "c"}, {"Copy filename", "filename"}, {"Copy relative path", "relative"}, {"Copy shell-quoted path", "quoted"},
		{"Open in default app", "o"}, {"Reveal in Finder", "R"},
	}},
	{"View", []choice{
		{"Find in directory", "/"}, {"Toggle preview pane", "p"}, {"Show directory tree", "t"},
		{"Toggle hidden files", "."}, {"Cycle sort order", "s"}, {"Refresh directory", "r"},
	}},
	{"Bookmarks", []choice{
		{"Bookmark selected folder", "m"}, {"Browse bookmarks", "b"}, {"Save bookmark with a name", "M"},
	}},
	{"Navigation", []choice{
		{"Select highlighted entry", "enter"}, {"Select current directory", " "},
		{"First entry", "g"}, {"Last entry", "G"}, {"Page up", "pgup"}, {"Page down", "pgdown"},
		{"Move up", "k"}, {"Move down", "j"}, {"Move up ten rows", "K"}, {"Move down ten rows", "J"},
	}},
	{"System", []choice{
		{"Settings", ","}, {"Keyboard help", "?"}, {"Quit without selection", "q"},
	}},
}

var commands = func() []choice {
	var items []choice
	for _, group := range browserGroups {
		items = append(items, group.items...)
	}
	return items
}()

var treeCommands = []choice{
	{"Increase depth", "right"}, {"Decrease depth", "left"}, {"Toggle files", "f"}, {"Toggle hidden files", "."},
	{"Toggle ignored folders", "i"}, {"Switch ASCII / Markdown", "m"}, {"Copy tree", "c"}, {"Save tree", "S"},
	{"Rebuild tree", "r"}, {"First row", "g"}, {"Last row", "G"}, {"Page up", "pgup"}, {"Page down", "pgdown"}, {"Close tree", "esc"},
}

func panelChoices(mode viewMode) []choice {
	switch mode {
	case modeTree:
		return treeCommands
	case modeSettings:
		items := []choice{{"Save settings", "S"}, {"Close settings", "esc"}, {"Keyboard help", "?"}}
		for i, field := range settingsFields() {
			items = append(items, choice{field.label, "field-" + strconv.Itoa(i)})
		}
		return items
	case modeHelp:
		return []choice{{"First row", "g"}, {"Last row", "G"}, {"Page up", "pgup"}, {"Page down", "pgdown"}, {"Close help", "esc"}}
	}
	return commands
}

// Keep existing aliases on n and N. The palette always dispatches by ID.
func loadShortcuts() (map[string]string, error) {
	raw, err := readRegular(dataPath("keys.json"))
	if err != nil || raw == nil {
		return nil, err
	}
	var keys map[string]string
	if err = json.Unmarshal(raw, &keys); err != nil {
		return nil, err
	}
	for key, target := range keys {
		r, n := utf8.DecodeRuneInString(key)
		valid := target == ":" || target == "!" || target == "M" || target == "'"
		for _, c := range commands {
			if key == ":" || (key == c.key && key != "n" && key != "N" && key != "M") {
				return nil, fmt.Errorf("shortcut %q is already used", key)
			}
			if target == c.key {
				valid = true
			}
		}
		if !valid || n != len(key) || !unicode.IsGraphic(r) || unicode.IsSpace(r) || r == utf8.RuneError {
			return nil, fmt.Errorf("invalid shortcut %q", key)
		}
	}
	return keys, nil
}

func (m model) openPanel(kind toolMode) (tea.Model, tea.Cmd) {
	p := panel{kind: kind, items: panelChoices(m.mode)}
	if kind == palette {
		// This is a help topic, never a bindable or executable command.
		p.items = append(slices.Clone(p.items), choice{"How to uninstall nav", "uninstall-help"})
	} else {
		marks, _, err := readBookmarks()
		if err != nil {
			m.err = err.Error()
			return m, nil
		}
		p.marks = marks
		m.indexMarks(marks)
		if kind == namedSave {
			p.dest, err = m.bookmarkFolder()
			if err != nil {
				m.err = err.Error()
				return m, nil
			}
		}
	}
	m.panel = p
	return m, nil
}

func (p panel) choices() []choice {
	items := p.items
	if p.kind == bookmarkList {
		items = make([]choice, 0, len(p.marks))
		for name, path := range p.marks {
			// Search the path shown in the browser. The absolute HOME prefix
			// would make unrelated folders match the same short queries.
			items = append(items, choice{display(homePath(string(path))), name})
		}
		slices.SortFunc(items, func(a, b choice) int { return strings.Compare(a.key, b.key) })
	}
	if p.input == "" {
		return items
	}
	labels := make([]string, len(items))
	for i, item := range items {
		labels[i] = item.label
		if p.kind == bookmarkList {
			labels[i] = item.key + "   " + item.label
		}
		if p.kind == palette && len(p.input) >= 2 {
			query := strings.ToLower(p.input)
			// Keep :rename ahead of "Undo rename" even for short prefixes.
			if (item.key == "N" && strings.HasPrefix("rename", query)) ||
				(item.key == "n" && (strings.HasPrefix("mkdir", query) || strings.HasPrefix("create folder", query))) {
				labels[i] = p.input
			}
		}
	}
	var found []choice
	for _, hit := range fuzzy.Find(p.input, labels) {
		found = append(found, items[hit.Index])
	}
	return found
}

func (m model) panelKey(k tea.KeyMsg) (tea.Model, tea.Cmd) {
	p := &m.panel
	if p.kind == editName {
		return m.nameKey(k)
	}
	key := k.String()
	if k.Type == tea.KeyRunes && len(k.Runes) > 1 {
		key = "text"
	}
	m.err = ""
	if key == "esc" || key == "ctrl+k" {
		m.panel = panel{}
		return m, nil
	}
	if p.kind == uninstallHelp {
		return m, nil
	}
	if p.kind == confirmReplace || p.kind == confirmDelete {
		if k.Paste {
			return m, nil
		}
		switch key {
		case "y", "Y":
			return m.commitMark()
		case "n", "N":
			m.panel = panel{}
		}
		return m, nil
	}
	if p.kind == quickJump {
		if k.Paste || k.Alt || !bookmarkName.MatchString(key) || len(key) != 1 {
			m.err = "Choose a letter or digit"
			return m, nil
		}
		return m.openMark(key, false)
	}
	switch key {
	case "up", "ctrl+p", "down", "ctrl+n":
		if p.kind == namedSave {
			return m, nil
		}
		n := len(p.choices())
		if n > 0 {
			delta := 1
			if key == "up" || key == "ctrl+p" {
				delta = -1
			}
			p.cursor = (p.cursor + delta + n) % n
		}
	case "backspace":
		_, size := utf8.DecodeLastRuneInString(p.input)
		p.input = p.input[:len(p.input)-size]
		p.cursor = 0
	case "ctrl+u":
		p.input = ""
		p.cursor = 0
	case "enter", "ctrl+d", "right", "ctrl+j", "ctrl+r":
		if k.Paste || k.Alt || (p.kind != bookmarkList && key != "enter") {
			return m, nil
		}
		if p.kind == namedSave {
			if key == "enter" {
				return m.prepareMark()
			}
			return m, nil
		}
		items := p.choices()
		if p.cursor >= len(items) {
			return m, nil
		}
		id := items[p.cursor].key
		if key == "ctrl+r" {
			m.panel = panel{kind: editName, marks: p.marks, input: id, cursor: len(id),
				edit: nameEdit{alias: id, selected: true}}
			return m, nil
		}
		if key == "ctrl+d" {
			p.kind = confirmDelete
			p.input = id
			return m, nil
		}
		if p.kind == bookmarkList {
			return m.openMark(id, key == "enter")
		}
		if id == "uninstall-help" {
			m.panel = panel{kind: uninstallHelp}
			return m, nil
		}
		m.panel = panel{}
		switch m.mode {
		case modeTree:
			return m.updateTree(id)
		case modeHelp:
			return m.updateHelp(id)
		case modeSettings:
			if strings.HasPrefix(id, "field-") {
				m.settingsCursor, _ = strconv.Atoi(strings.TrimPrefix(id, "field-"))
				if settingsFields()[m.settingsCursor].kind == "action" {
					return m.updateSettings("enter")
				}
				return m, nil
			}
			return m.updateSettings(id)
		}
		return m.command(id)
	default:
		if k.Alt {
			return m, nil
		}
		if k.Type == tea.KeySpace {
			k.Runes = []rune{' '}
		}
		for _, r := range k.Runes {
			if unicode.IsPrint(r) && len(p.input) < 256 {
				p.input += string(r)
			}
		}
		p.cursor = 0
	}
	return m, nil
}

func (m model) markSelection() (tea.Model, tea.Cmd) {
	dest, err := m.bookmarkFolder()
	if err != nil {
		m.err = err.Error()
		return m, nil
	}
	marks, _, err := readBookmarks()
	if err != nil {
		m.err = err.Error()
		return m, nil
	}
	name, exists := marks.aliasFor(dest)
	if exists {
		return m.bookmarkNotice("Already saved · nav " + name + " · b to browse")
	}
	if err = saveBookmark(name, dest, nil); err != nil {
		m.err = err.Error()
		return m, nil
	}
	return m.bookmarkNotice("Saved · nav " + name + " · b to browse")
}

func (m model) prepareMark() (tea.Model, tea.Cmd) {
	if _, ok := m.panel.marks[m.panel.input]; ok {
		m.panel.kind = confirmReplace
		return m, nil
	}
	return m.commitMark()
}

func (m model) commitMark() (tea.Model, tea.Cmd) {
	name, path := m.panel.input, m.panel.dest
	message := "Saved bookmark " + name
	if m.panel.kind == confirmDelete {
		path = ""
		message = "Removed bookmark " + name
	}
	if err := saveBookmark(name, path, m.panel.marks[name]); err != nil {
		m.err = err.Error()
		return m, nil
	}
	m.panel = panel{}
	return m.bookmarkNotice(message)
}

func (m model) bookmarkNotice(message string) (tea.Model, tea.Cmd) {
	m.reloadMarks()
	m.flash = message
	return m, tea.Tick(2*time.Second, func(time.Time) tea.Msg { return clearFlashMsg{} })
}

func (m model) openMark(name string, choose bool) (tea.Model, tea.Cmd) {
	marks, _, err := readBookmarks()
	if err != nil {
		m.err = err.Error()
		return m, nil
	}
	if string(marks[name]) != string(m.panel.marks[name]) {
		m.panel.marks, m.panel.cursor = marks, 0
		m.indexMarks(marks)
		m.err = "Bookmark changed · choose again"
		return m, nil
	}
	path, err := marks.target(name)
	if err != nil {
		m.err = err.Error()
		return m, nil
	}
	m.panel = panel{}
	if choose {
		return m.quit(path)
	}
	cmd := m.navigate(path)
	return m, cmd
}

// Keep the command IDs stable for keys.json while showing arrow shortcuts.
func commandHint(key string) string {
	switch key {
	case "ctrl+z":
		return "Ctrl+Z"
	case "h", "left":
		return "←"
	case "j":
		return "↓"
	case "k":
		return "↑"
	case "l", "right":
		return "→"
	case "J":
		return "Shift+↓"
	case "K":
		return "Shift+↑"
	case " ":
		return "space"
	case "pgup", "pgdown", "enter", "esc":
		return key
	}
	if len(key) == 1 {
		return key
	}
	return ""
}

func (m model) panelView() string {
	p := m.panel
	w := m.width
	var lines []string
	hint := "Esc cancel"
	switch p.kind {
	case uninstallHelp:
		lines = []string{
			tourTitle.Render("Run in your shell after quitting nav"),
			tourAccent.Render("nav --uninstall --dry-run") + "   Preview changes",
			tourAccent.Render("nav --uninstall") + "             Remove exact wrappers and the Homebrew app",
			tourSoft.Render("Settings and bookmarks stay in ~/.config/nav."),
		}
		hint = "Esc back"
	case confirmReplace, confirmDelete:
		prompt := "Replace " + p.input + "?  y / n"
		lines = []string{"Old  " + tail(display(string(p.marks[p.input])), w-5)}
		if p.kind == confirmDelete {
			prompt = "Remove bookmark " + p.input + "?  y / n"
		} else {
			lines = append(lines, "New  "+tail(display(p.dest), w-5))
		}
		hint = prompt
	case quickJump:
		lines = []string{searchInput.Render("Jump to bookmark · press a letter")}
	case namedSave:
		hint = "Enter save  ·  Esc cancel"
		lines = []string{pathStyle.Render(tail(display(p.dest), w)), searchInput.Render("Bookmark name  " + display(p.input) + "▏")}
	case palette, bookmarkList:
		return m.menuView()
	case editName:
		return m.nameView()
	}
	if m.err != "" {
		hint = "! " + display(m.err)
	}
	return m.bottomPanel(lines, searchInput.Render(hint))
}

// Replace the status bar while keeping the selected entry in view.
func (m model) bottomPanel(lines []string, footer string) string {
	m.panel = panel{}
	m.err, m.flash = "", ""
	h := m.height
	m.height -= len(lines)
	if m.height > 1 {
		m.fixOffset()
		above := strings.Split(m.View(), "\n")
		lines = append(above[:min(len(above), m.height-1)], lines...)
	}
	lines = append(lines, footer)
	return frame(strings.Join(lines[max(0, len(lines)-h):], "\n"), m.width, h)
}

func copyValue(key, path, cwd string) string {
	switch key {
	case "filename":
		return filepath.Base(path)
	case "relative":
		if rel, err := filepath.Rel(cwd, path); err == nil {
			return rel
		}
	case "quoted":
		return "'" + strings.ReplaceAll(path, "'", "'\\''") + "'"
	}
	return path
}
