package main

import (
	"fmt"
	"maps"
	"os"
	"path/filepath"

	tea "github.com/charmbracelet/bubbletea"
)

type lesson int

const (
	moveLesson lesson = iota
	browseLesson
	findLesson
	finishLesson

	// Extra topics are available from the picker after the short introduction.
	jumpLesson
	previewLesson
	sortLesson
	treeLesson
	commandsLesson
	marksLesson
	actionsLesson
	settingsLesson
)

type lessonCard struct{ title, description, exercise string }

var lessons = [...]lessonCard{
	moveLesson: {title: "Movement keys"},
	browseLesson: {
		"Open a folder",
		"A slash (/) marks a folder. Watch the path above the list change as you move. Practice leaves your shell in place.",
		"Choose with ↑ ↓. Press → to enter or ← to go up.",
	},
	findLesson: {
		"Find a name",
		"Type a few letters in order to narrow the list. They can be anywhere in the name.",
		"Press / and type part of a name you see above.",
	},
	finishLesson: {
		"Choose where to land",
		"After practice, choose a folder with ↑ ↓.\nEnter   Go to the highlighted folder\nSpace   Go to the folder shown at the top\nq       Quit without changing folders",
		"Press Enter to finish or ? to explore more topics.",
	},
	jumpLesson: {
		"Move through long lists",
		"Shift+↑ or Shift+↓ jumps ten rows. PgUp and PgDn move a screen at a time. Use g for the first row and G for the last.",
		"Try Shift+↓, then g to return to the top.",
	},
	previewLesson: {
		"Look inside",
		"Preview text or folder contents beside the list. Press p again to hide the preview.",
		"Press p, then use ↑ ↓ to preview different items.",
	},
	sortLesson: {
		"Change the list",
		"Press s to sort by name, newest or largest. The top right shows the current order. Press r to refresh.",
		"Press . to show hidden names, then s to sort.",
	},
	treeLesson: {
		"Explore a tree",
		"See nested folders in one view. If you highlight a file, the tree starts in the current folder.",
		"Pick a folder with ↑ ↓, then press t.",
	},
	commandsLesson: {
		"Find a command",
		"Search for an action by name. Each screen has its own commands. Outside practice, Enter runs the highlighted one.",
		"Type :copy and use ↑ ↓ to see the choices.",
	},
	marksLesson: {
		"Remember a folder",
		"Press m then p to bookmark this folder. Jump back with 'p. For a longer name, press M and type project. In your shell, nav project goes straight there.",
		"Try m then p, or M and a name. Nothing is saved.",
	},
	actionsLesson: {
		"Act on the selection",
		"Press c to copy the path, o to open the item or R to reveal it in Finder. The : menu has more copy options.",
		"Choose with ↑ ↓ and try c, o or R for a dry run.",
	},
	settingsLesson: {
		"Make it yours",
		"Use ↑ ↓ to pick a setting and ← → to change it. Outside practice, S asks to save and Esc cancels.",
		"Press , then try ↓ and →. Changes here are temporary.",
	},
}

// Show the next useful action in the context of the live folder.
func (m model) currentLesson(g *guideState) lessonCard {
	card := lessons[g.page]
	switch g.page {
	case browseLesson:
		switch {
		case len(m.entries) == 0:
			card.exercise = "This folder is empty. Press ← to go up one level."
		case m.cwd != g.startFolder && filepath.Dir(m.cwd) == g.startFolder:
			card.exercise = "Press ← to return. Your folder will stay highlighted."
		case !m.entries[m.cursor].IsDir() && m.entries[m.cursor].Type()&os.ModeSymlink == 0:
			card.exercise = "Use ↑ ↓ to find a folder ending in /, or ← to go up."
		}
	case findLesson:
		switch {
		case len(m.allEntries) == 0:
			card.exercise = "No names here. Press Shift+Tab to try another folder."
		case m.searching:
			card.exercise = "Finding matches…"
		case m.filtering && m.filter == "":
			card.exercise = "Type a few letters from a name above."
		case m.filtering && len(m.entries) == 0:
			card.exercise = "No matches. Try Backspace or Ctrl+U to start over."
		case m.filtering:
			card.exercise = "Use ↑ ↓ to pick a match. Press / to keep the results."
		case m.filter != "":
			card.exercise = "Press / to edit. In normal use, Esc resets the list."
		}
	case treeLesson:
		if m.mode == modeTree {
			card.description = "Press f for folders only, i to toggle ignored names, . for hidden names and m for Markdown. Outside practice, c copies and S saves."
			card.exercise = "→ adds a level. ← removes one. Scroll with ↑ ↓."
		}
	}
	return card
}

// The guide borrows the browser's live data but only dispatches an explicit
// set of read-only actions. On exit the original snapshot and cursor return.
type guideState struct {
	original    *model
	startFolder string
	page        lesson
	menu        bool
	focus       int
	feedback    string
	practiced   [len(lessons)]bool
	standalone  bool
}

func guideUnseen() bool {
	path := dataPath("guide-seen")
	if !filepath.IsAbs(path) {
		return false
	}
	_, err := os.Lstat(path)
	return os.IsNotExist(err)
}

func markGuideSeen() error {
	path := dataPath("guide-seen")
	if !filepath.IsAbs(path) {
		return fmt.Errorf("missing home directory")
	}
	err := replaceFile(path, nil, []byte("1\n"))
	if os.IsExist(err) {
		return nil
	}
	return err
}

func (m model) startGuide(page lesson) (tea.Model, tea.Cmd) {
	m.offerGuide = false
	m.pending = nil
	saved := m
	m.guide = &guideState{original: &saved, startFolder: m.cwd, page: page}
	m.history = maps.Clone(m.history)
	m.preview = false
	m.filter, m.filtering = "", false
	m.entries, m.matchIndices = m.allEntries, nil
	m.narrowedQuery, m.narrowed = "", nil
	m.err, m.flash = "", ""
	m.fixOffset()
	cmd := m.details()
	return m, cmd
}

func (m model) exitGuide() (tea.Model, tea.Cmd) {
	if m.cancel != nil {
		m.cancel()
	}
	if m.guide.standalone {
		return m, tea.Quit
	}
	saved := *m.guide.original
	saved.width, saved.height = m.width, m.height
	saved.detailID = m.detailID
	saved.job, saved.cancel = nil, nil
	saved.flash = ""
	saved.fixOffset()
	cmd := saved.details()
	return saved, cmd
}

func (m model) lessonAt(page lesson) (tea.Model, tea.Cmd) {
	if page >= lesson(len(lessons)) {
		return m.exitGuide()
	}
	if m.cancel != nil {
		m.cancel()
	}
	if m.loading {
		m.showHidden, m.sortMode = m.previousHidden, m.previousSort
	}
	m.loading, m.searching = false, false
	m.job, m.cancel = nil, nil
	m.treeCache, m.treeViews, m.treeLines, m.treeOutput = nil, nil, nil, ""
	m.guide.page = page
	m.guide.startFolder = m.cwd
	m.guide.menu = false
	m.guide.feedback = ""
	m.mode, m.panel = modeNormal, panel{}
	m.preview = false
	m.filter, m.filtering = "", false
	m.narrowedQuery, m.narrowed = "", nil
	m.entries, m.matchIndices = m.allEntries, nil
	m.err = ""
	m.fixOffset()
	cmd := m.details()
	return m, cmd
}

func (m model) guideKey(k tea.KeyMsg) (tea.Model, tea.Cmd) {
	g := m.guide
	key := k.String()
	if k.Paste || k.Alt {
		return m, nil
	}
	if k.Type == tea.KeyRunes && len(k.Runes) > 1 && g.page != findLesson && g.page != commandsLesson && g.page != marksLesson {
		return m, nil
	}
	if m.loading && g.standalone && m.stamp == nil && key != "esc" {
		return m, nil
	}
	if k.Type == tea.KeyRunes && len(k.Runes) > 1 {
		if (g.page == marksLesson && m.panel.kind == closed) || (g.page == findLesson && !m.filtering) || (g.page == commandsLesson && m.panel.kind == closed) {
			var cmds []tea.Cmd
			for _, r := range k.Runes {
				next, c := m.guideKey(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{r}})
				m = next.(model)
				cmds = append(cmds, c)
			}
			return m, tea.Batch(cmds...)
		}
		key = "text"
	}
	if g.menu {
		switch key {
		case "up", "k":
			g.focus = (g.focus + len(lessons) - 1) % len(lessons)
		case "down", "j":
			g.focus = (g.focus + 1) % len(lessons)
		case "right", "enter":
			return m.lessonAt(lesson(g.focus))
		case "left", "esc", "?":
			g.menu = false
		}
		return m, nil
	}
	switch key {
	case "esc":
		return m.exitGuide()
	case "enter", "tab":
		if g.page == finishLesson {
			return m.exitGuide()
		}
		return m.lessonAt(g.page + 1)
	case "shift+tab":
		return m.lessonAt(max(0, g.page-1))
	case "?":
		g.menu = true
		g.focus = int(g.page)
		return m, nil
	}
	if m.loading {
		return m, nil
	}
	m.err = ""
	// A practice key can never fall through into normal input handling.
	switch g.page {
	case moveLesson, browseLesson, jumpLesson, previewLesson, sortLesson:
		switch key {
		case "up", "down", "shift+up", "shift+down", "pgup", "pgdown",
			"j", "k", "g", "G", "J", "K", "end", "ctrl+n", "ctrl+p", "ctrl+u", "ctrl+d":
		case "l", "right", "h", "left", "backspace", "home", "~":
			if g.page != moveLesson && g.page != browseLesson {
				return m, nil
			}
		case "p":
			if g.page != previewLesson {
				return m, nil
			}
		case "s", ".", "r":
			if g.page != sortLesson {
				return m, nil
			}
		default:
			return m, nil
		}
		g.practiced[g.page] = true
		if (key == "l" || key == "right") && (len(m.entries) == 0 || (!m.entries[m.cursor].IsDir() && m.entries[m.cursor].Type()&os.ModeSymlink == 0)) {
			g.feedback = "Pick a folder or use ← to go up."
			return m, nil
		}
		g.feedback = ""
		return m.command(key)
	case findLesson:
		if key == "up" || key == "down" {
			if !m.searching {
				return m.command(key)
			}
			return m, nil
		}
		if !m.filtering {
			if key != "/" {
				return m, nil
			}
			m.filtering = true
			return m, nil
		}
		if key == "/" {
			m.filtering = false
			return m, nil
		}
		if key == "backspace" || key == "ctrl+u" || k.Type == tea.KeyRunes || k.Type == tea.KeySpace {
			g.practiced[g.page] = true
			// Treat all printable input as a query, even shortcut characters.
			m.guide = nil
			next, cmd := m.key(k)
			m = next.(model)
			m.guide = g
			return m, cmd
		}
	case treeLesson:
		if m.mode != modeTree {
			if key == "up" || key == "down" {
				return m.command(key)
			}
			if key != "t" {
				return m, nil
			}
			m.mode = modeTree
			root := m.cwd
			if len(m.entries) > 0 && m.entries[m.cursor].IsDir() {
				root = m.target()
			}
			m.tree = treeOptionsFromConfig(root, defaultConfig())
			g.practiced[g.page] = true
			cmd := m.rebuildTree()
			return m, cmd
		}
		switch key {
		case "left":
			if m.tree.depth == 0 {
				return m, nil
			}
		case "right":
			if m.tree.depth >= 3 {
				return m, nil
			}
		case "f", "i", ".", "m", "j", "k", "up", "down", "g", "G", "pgup", "pgdown", "r":
		default:
			return m, nil
		}
		return m.updateTree(key)
	case commandsLesson:
		if m.panel.kind == closed {
			if key == ":" {
				g.practiced[g.page] = true
				return m.openPanel(palette)
			}
			return m, nil
		}
		if key != "ctrl+k" {
			return m.panelKey(k)
		}
	case marksLesson:
		if m.panel.kind == closed {
			switch key {
			case "m":
				m.panel.kind = quickSave
			case "M":
				m.panel.kind = namedSave
			case "b":
				g.feedback = "In nav, ↑ ↓ picks a bookmark. Ctrl+D asks to remove it."
			default:
				return m, nil
			}
		} else if m.panel.kind == quickSave {
			if len(key) == 1 && bookmarkName.MatchString(key) {
				g.feedback = fmt.Sprintf("Would save %s as %s. Jump with '%s.", display(filepath.Base(m.cwd)), key, key)
				m.panel = panel{}
			}
		} else {
			if key == "backspace" && len(m.panel.input) > 0 {
				m.panel.input = m.panel.input[:len(m.panel.input)-1]
			}
			for _, r := range k.Runes {
				if bookmarkName.MatchString(m.panel.input + string(r)) {
					m.panel.input += string(r)
				}
			}
			if m.panel.input != "" {
				g.feedback = "Your shell shortcut would be nav " + m.panel.input
			}
		}
		g.practiced[g.page] = true
	case actionsLesson:
		if key == "up" || key == "down" {
			g.feedback = ""
			return m.command(key)
		}
		verbs := map[string]string{"o": "open", "c": "copy the path to", "R": "reveal"}
		if verb, ok := verbs[key]; ok {
			g.feedback = "Would " + verb + " " + display(filepath.Base(m.target()))
			g.practiced[g.page] = true
		}
	case settingsLesson:
		if m.mode != modeSettings {
			if key == "," {
				m.mode = modeSettings
				m.settingsDraft = m.config
				m.settingsCursor = 0
				g.practiced[g.page] = true
			}
			return m, nil
		}
		switch key {
		case "up", "down", "j", "k":
			return m.updateSettings(key)
		case " ", "left", "right":
			if settingsFields()[m.settingsCursor].kind != "action" {
				return m.updateSettings(key)
			}
		}
	}
	return m, nil
}
