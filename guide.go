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
	previewLesson
	sortLesson
	treeLesson
	commandsLesson
	marksLesson
	actionsLesson
	settingsLesson
	finishLesson
)

type lessonCard struct{ title, description, exercise string }

var lessons = [...]lessonCard{
	{"Move through the list", "The header is your current folder. The counter tracks the highlighted row. J and K jump ten rows. PgUp and PgDn move a screen.", "Try j / k or ↑ ↓ to move, g / G for first / last."},
	{"Browse without leaving nav", "Right enters a folder. Left goes to its parent and remembers the row. ~ jumps home. Your shell stays put until you choose a destination.", "Try → or l on a folder, then ← or h to return."},
	{"Find a name", "Type a few letters in order. Use ↑ ↓ to pick a result. In normal use, / again keeps the matches and Esc clears them.", "Press / and type. Backspace edits, Ctrl+U clears."},
	{"Look inside", "The right pane shows text or folder contents. A wide window adds the parent. Press p again to hide the preview.", "Press p, then j or k to explore the preview."},
	{"Control what you see", "A dot toggles hidden entries. Sort by name, newest or largest with s. Press r for a fresh read. These changes stay in practice.", "Try . and s. Watch the top right of the list."},
	{"Explore a tree", "t opens the selected folder's tree. ← → change depth, f hides files, i skips ignored names, . shows hidden entries and m switches Markdown. Outside practice, c copies and S saves.", "Press t, then →, f or m. Use j / k to scroll."},
	{"Find a command", "Search the available actions by name. The menu changes in tree, settings and help. Normally Enter runs the selected command.", "Press : and type copy. Use ↑ ↓ to see the choices."},
	{"Remember a folder", "m then p saves this folder as p. Jump back with 'p. M saves a name like project for nav project. Browse with b. Replacing a name requires y.", "Try m then p, or M and a name. Nothing is saved."},
	{"Act on the selection", "c copies the path, o opens the item and R reveals it in Finder. The command menu also offers filename, relative and shell-quoted copies.", "Try c, o or R for a dry run. No apps will open."},
	{"Make it yours", "Open settings with a comma. Move with j / k, toggle with Space and cycle with ← →. Normally S asks to save and Esc cancels. ? opens help outside the guide.", "Press , and change a setting. This draft is temporary."},
	{"Choose where to land", "Enter chooses the highlighted folder. On a file it chooses the current folder unless Smart Enter is on. Space always chooses the current folder. q quits without changing directories.", "Replay with ! or nav --guide. Press ? in nav for keys."},
}

// The guide borrows the browser's live data but only dispatches an explicit
// set of read-only actions. On exit the original snapshot and cursor return.
type guideState struct {
	original   *model
	page       lesson
	menu       bool
	focus      int
	feedback   string
	practiced  [len(lessons)]bool
	standalone bool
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

func (m model) startGuide() (tea.Model, tea.Cmd) {
	m.offerGuide = false
	m.pending = nil
	saved := m
	m.guide = &guideState{original: &saved}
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
		case "enter":
			return m.lessonAt(lesson(g.focus))
		case "esc", "?":
			g.menu = false
		}
		return m, nil
	}
	switch key {
	case "esc":
		return m.exitGuide()
	case "enter", "tab":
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
	case moveLesson, browseLesson, previewLesson, sortLesson:
		switch key {
		case "j", "k", "up", "down", "g", "G", "J", "K", "pgup", "pgdown":
		case "l", "right", "h", "left", "~":
			if g.page != browseLesson {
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
		if g.page == browseLesson && (key == "l" || key == "right") && (len(m.entries) == 0 || (!m.entries[m.cursor].IsDir() && m.entries[m.cursor].Type()&os.ModeSymlink == 0)) {
			g.feedback = "Choose a folder ending in /, or try h for the parent."
			return m, nil
		}
		g.feedback = ""
		return m.command(key)
	case findLesson:
		if !m.filtering {
			if key != "/" {
				return m, nil
			}
			m.filtering = true
			return m, nil
		}
		if key == "up" || key == "down" {
			if !m.searching {
				return m.command(key)
			}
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
				g.feedback = "b lists saved folders. Ctrl+D asks to remove a name."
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
