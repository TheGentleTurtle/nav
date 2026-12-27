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
	moveLesson:   {title: "Movement keys"},
	browseLesson: {title: "Practice folders"},
	jumpLesson: {
		"Move through long lists",
		"Shift+↑ and Shift+↓ jump ten rows. PgUp and PgDn move a screen at a time.",
		"Press Shift+↓ to jump down, then g to return to the top.",
	},
	previewLesson: {
		"Preview an item",
		"A preview shows text or folder contents beside the list.",
		"Press p to open the preview pane.",
	},
	sortLesson: {
		"Sort and show hidden files",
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
		"The command palette lets you find actions by name. It shows the commands available on this screen.",
		"Press : to open the command palette.",
	},
	marksLesson: {
		"Remember a folder",
		"A bookmark saves the current folder under a shortcut. Practice bookmarks disappear when you leave.",
		"Press m to assign a letter, or M to give the folder a name.",
	},
	actionsLesson: {
		"Copy a path or open a file",
		"Press c to copy the path, o to open the item or R to reveal it in Finder. The : menu has more copy options.",
		"Choose with ↑ ↓ and try c, o or R for a dry run.",
	},
	settingsLesson: {
		"Try a setting",
		"Settings control how nav looks and behaves. Changes here are temporary.",
		"Press , to open settings.",
	},
}

func (m model) currentLesson(g *guideState) lessonCard {
	card := lessons[g.page]
	switch {
	case g.page == previewLesson && m.preview:
		card.exercise = "Move with ↑ ↓ to preview another item. Press p to close."
	case g.page == treeLesson && m.mode == modeTree:
		card.description = "The tree shows folders inside folders. Press f for folders only or m to switch to Markdown."
		card.exercise = "Press → to add a level, ← to remove one. Scroll with ↑ ↓."
	case g.page == commandsLesson && m.panel.kind == palette:
		card.description = "In nav, Enter runs a command. In practice it moves to the next lesson."
		card.exercise = "Type copy to find the commands that copy text."
		if m.panel.input != "" {
			card.exercise = "Press ↑ or ↓ to highlight a command."
			items := m.panel.choices()
			if len(items) == 0 {
				card.exercise = "No matches. Press Ctrl+U to clear, then type copy."
			} else if m.panel.cursor < len(items) {
				switch items[m.panel.cursor].key {
				case "c":
					card.description = "An absolute path starts at the root and works from any folder."
				case "filename":
					card.description = "Copy filename gives you just the name, without its parent folders."
				case "relative":
					card.description = "A relative path starts in the folder you are browsing."
				case "quoted":
					card.description = "A shell-quoted path keeps spaces and punctuation together when pasted into a command."
				}
			}
		}
	case g.page == marksLesson && m.panel.kind == quickSave:
		card.exercise = "Press p to use that letter. In nav, 'p jumps back here."
	case g.page == marksLesson && m.panel.kind == namedSave:
		card.description = "A named bookmark works from your shell. For example, nav project jumps to the folder saved as project."
		card.exercise = "Type project to try a name."
	case g.page == settingsLesson && m.mode == modeSettings:
		card.description = "In nav, S asks to save changes and Esc cancels them."
		card.exercise = "Use ↑ ↓ to pick a setting, then ← → to change it."
	}
	return card
}

// The guide borrows the browser's live data but only dispatches an explicit
// set of read-only actions. On exit the original snapshot and cursor return.
type guideState struct {
	original   *model
	route      practiceRoute
	moveCursor int
	finale     guideFinale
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

func (m model) startGuide(page lesson) (tea.Model, tea.Cmd) {
	m.offerGuide = false
	m.pending = nil
	saved := m
	m.guide = &guideState{original: &saved, page: page}
	m.history = maps.Clone(m.history)
	m.preview = false
	m.filter, m.filtering = "", false
	m.entries, m.matchIndices = m.allEntries, nil
	m.narrowedQuery, m.narrowed = "", nil
	m.err, m.flash = "", ""
	m.fixOffset()
	m.detailID++ // ignore any outstanding request from the live listing
	return m, nil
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
		page = browseLesson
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
	if page <= browseLesson {
		m.detailID++
		return m, nil
	}
	if m.guide.standalone && m.stamp == nil {
		cmd := m.navigate(m.cwd)
		return m, cmd
	}
	cmd := m.details()
	return m, cmd
}

func (m model) guideKey(k tea.KeyMsg) (tea.Model, tea.Cmd) {
	g := m.guide
	key := k.String()
	if k.Paste || k.Alt {
		return m, nil
	}
	if g.finale.active() {
		return m.exitGuide()
	}
	// A burst of typed letters such as "enter" is text, never a special key.
	if k.Type == tea.KeyRunes && len(k.Runes) > 1 {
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
	case "shift+tab":
		return m.lessonAt(max(0, g.page-1))
	case "?":
		g.menu = true
		g.focus = int(g.page)
		return m, nil
	}
	if g.page == moveLesson {
		return m.movementKey(key, k)
	}
	if g.page == browseLesson {
		return m.routeKey(k)
	}
	if key == "enter" || key == "tab" {
		return m.lessonAt(g.page + 1)
	}
	if key == "text" {
		if g.page != commandsLesson && g.page != marksLesson {
			return m, nil
		}
		if m.panel.kind == closed {
			var cmds []tea.Cmd
			for _, r := range k.Runes {
				next, c := m.guideKey(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{r}})
				m = next.(model)
				cmds = append(cmds, c)
			}
			return m, tea.Batch(cmds...)
		}
	}
	if m.loading {
		return m, nil
	}
	m.err = ""
	// A practice key can never fall through into normal input handling.
	switch g.page {
	case jumpLesson, previewLesson, sortLesson:
		switch key {
		case "up", "down", "shift+up", "shift+down", "pgup", "pgdown",
			"j", "k", "g", "G", "J", "K", "end", "ctrl+n", "ctrl+p", "ctrl+u", "ctrl+d":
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
		if g.page == jumpLesson || key == "p" || key == "." || key == "s" || key == "r" {
			g.practiced[g.page] = true
		}
		g.feedback = ""
		return m.command(key)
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
				g.feedback = ""
				m.panel.kind = quickSave
			case "M":
				g.feedback = ""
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
			g.feedback = ""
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
