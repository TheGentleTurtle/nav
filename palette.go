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
	quickSave
	quickJump
	namedSave
	confirmReplace
	confirmDelete
	uninstallHelp
)

type panel struct {
	kind   toolMode
	input  string
	cursor int
	marks  bookmarks
	items  []choice
}

type choice struct{ label, key string }

var commands = []choice{
	{"Browse bookmarks", "b"}, {"Save named bookmark", "M"}, {"Set quick bookmark", "m"}, {"Jump to quick bookmark", "'"},
	{"Toggle preview pane", "p"}, {"Find in directory", "/"}, {"Toggle hidden files", "."}, {"Cycle sort order", "s"}, {"Refresh directory", "r"},
	{"Copy absolute path", "c"}, {"Copy filename", "filename"}, {"Copy relative path", "relative"}, {"Copy shell-quoted path", "quoted"},
	{"Open in default app", "o"}, {"Reveal in Finder", "R"}, {"Show directory tree", "t"},
	{"Go to home directory", "~"}, {"Go to parent directory", "h"}, {"Enter folder", "l"},
	{"First entry", "g"}, {"Last entry", "G"}, {"Page up", "pgup"}, {"Page down", "pgdown"},
	{"Move up", "k"}, {"Move down", "j"}, {"Move up ten rows", "K"}, {"Move down ten rows", "J"},
	{"Select highlighted entry", "enter"}, {"Select current directory", " "},
	{"Settings", ","}, {"Keyboard help", "?"}, {"Quit without selection", "q"},
}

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

// Extra single-key shortcuts cannot override a built-in key or text input.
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
		valid := target == ":" || target == "!"
		for _, c := range commands {
			if key == ":" || key == c.key {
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
	}
	m.panel = p
	return m, nil
}

func (p panel) choices() []choice {
	items := p.items
	if p.kind == bookmarkList {
		items = make([]choice, 0, len(p.marks))
		for name, path := range p.marks {
			items = append(items, choice{name + "   " + display(string(path)), name})
		}
		slices.SortFunc(items, func(a, b choice) int { return strings.Compare(a.key, b.key) })
	}
	if p.input == "" {
		return items
	}
	labels := make([]string, len(items))
	for i, item := range items {
		labels[i] = item.label
	}
	var found []choice
	for _, hit := range fuzzy.Find(p.input, labels) {
		found = append(found, items[hit.Index])
	}
	return found
}

func (m model) panelKey(k tea.KeyMsg) (tea.Model, tea.Cmd) {
	p := &m.panel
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
	if p.kind == quickSave || p.kind == quickJump {
		if k.Paste || k.Alt || !bookmarkName.MatchString(key) || len(key) != 1 {
			m.err = "Choose a letter or digit"
			return m, nil
		}
		p.input = key
		if p.kind == quickJump {
			return m.jumpMark(key)
		}
		return m.prepareMark()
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
	case "enter", "ctrl+d":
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
		if key == "ctrl+d" {
			if p.kind == bookmarkList {
				p.kind = confirmDelete
				p.input = id
			}
			return m, nil
		}
		if p.kind == bookmarkList {
			return m.jumpMark(id)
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

func (m model) prepareMark() (tea.Model, tea.Cmd) {
	if _, ok := m.panel.marks[m.panel.input]; ok {
		m.panel.kind = confirmReplace
		return m, nil
	}
	return m.commitMark()
}

func (m model) commitMark() (tea.Model, tea.Cmd) {
	name, path := m.panel.input, m.cwd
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
	m.flash = message
	return m, tea.Tick(2*time.Second, func(time.Time) tea.Msg { return clearFlashMsg{} })
}

func (m model) jumpMark(name string) (tea.Model, tea.Cmd) {
	path, err := m.panel.marks.target(name)
	if err != nil {
		m.err = err.Error()
		return m, nil
	}
	m.panel = panel{}
	cmd := m.navigate(path)
	return m, cmd
}

// Keep the command IDs stable for keys.json while showing arrow shortcuts.
func commandHint(key string) string {
	switch key {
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
			lines = append(lines, "New  "+tail(display(m.cwd), w-5))
		}
		hint = prompt
	case quickSave, quickJump, namedSave:
		prompt := "Bookmark current folder · press a letter"
		if p.kind == quickJump {
			prompt = "Jump to bookmark · press a letter"
		}
		if p.kind == namedSave {
			prompt = "Bookmark name  " + display(p.input) + "▏"
			hint = "Enter save  ·  Esc cancel"
		}
		lines = []string{pathStyle.Render(tail(display(m.cwd), w)), searchInput.Render(prompt)}
	default:
		title := "Commands"
		hint = "↑↓ move  ·  Enter run  ·  Esc cancel"
		if p.kind == bookmarkList {
			title = "Bookmarks"
			hint = "Enter jump  ·  Ctrl+D remove  ·  Esc cancel"
		}
		lines = append(lines, searchInput.Render(title+"  / "+display(p.input)+"▏"))
		items := p.choices()
		vh := max(1, m.height-2)
		start := max(0, min(p.cursor-vh/2, len(items)-vh))
		for i := start; i < min(len(items), start+vh); i++ {
			item := items[i]
			right := ""
			if p.kind == palette {
				right = commandHint(item.key)
			}
			label := columns(item.label, dimStyle.Render(right), w-2)
			if p.cursor == i {
				lines = append(lines, "> "+pathStyle.Render(label))
			} else {
				lines = append(lines, "  "+label)
			}
		}
		if len(items) == 0 {
			empty := "No matches"
			if p.kind == bookmarkList && len(p.marks) == 0 {
				empty = "No bookmarks yet · Esc then M to save"
			}
			lines = append(lines, empty)
		}
	}
	if m.err != "" {
		hint = "! " + display(m.err)
	}
	if p.kind != palette && p.kind != bookmarkList {
		// Keep the directory visible while prompting, including both paths
		// before an overwrite. Never interpret Enter as confirmation.
		m.panel = panel{}
		h := m.height
		m.height -= len(lines) + 1
		if m.height > 0 {
			m.fixOffset()
			lines = append(strings.Split(m.View(), "\n"), lines...)
		}
		lines = append(lines, searchInput.Render(hint))
		return frame(strings.Join(lines[max(0, len(lines)-h):], "\n"), w, h)
	}
	for len(lines) < m.height-1 {
		lines = append(lines, "")
	}
	lines = append(lines, dimStyle.Render(hint))
	return frame(strings.Join(lines[max(0, len(lines)-m.height):], "\n"), w, m.height)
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
