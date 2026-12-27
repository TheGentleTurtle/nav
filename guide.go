package main

import (
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"strings"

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

type lessonCard struct {
	title string
	steps []instruction
}

var lessons = [...]lessonCard{
	moveLesson:   {title: "Movement keys"},
	browseLesson: {title: "Practice folders"},
	jumpLesson: {"Long lists", []instruction{
		{"Shift+↓", "Jump down ten rows"},
		{"g", "Return to the top"},
	}},
	previewLesson: {"Preview", []instruction{
		{"p", "Open the preview pane"},
		{"↓", "Preview the next item"},
	}},
	sortLesson: {"Hidden files and sorting", []instruction{
		{".", "Toggle hidden files"},
		{"s", "Change the sort order"},
	}},
	treeLesson: {"Folder tree", []instruction{
		{"t", "Show the folder tree"},
		{"→", "Show one more level"},
		{"←", "Go back one level"},
	}},
	commandsLesson: {"Command palette", []instruction{
		{":", "Open the command palette"},
		{"Type copy", "Find copy commands"},
		{"↓", "Highlight the next command"},
	}},
	marksLesson: {"Bookmarks", []instruction{
		{"m", "Bookmark this folder"},
		{"p", "Assign the letter p"},
		{"M", "Try a named bookmark"},
		{"Type project", "Name the bookmark"},
	}},
	actionsLesson: {"File actions", []instruction{
		{"c", "Copy the path (practice only)"},
		{"o", "Open the item (practice only)"},
		{"R", "Reveal it in Finder (practice only)"},
	}},
	settingsLesson: {"Settings", []instruction{
		{",", "Open settings"},
		{"↓", "Move to the next setting"},
		{"→", "Change it temporarily"},
	}},
}

func (g *guideState) finished() bool {
	return g.task == len(lessons[g.page].steps)
}

func (g *guideState) expects(action string) bool {
	return !g.finished() && lessons[g.page].steps[g.task].key == action
}

// Only a handled action can advance the current exercise. Keep completion
// marks separate so a topic can be replayed without losing its checkmark.
func (g *guideState) practice(action string) {
	if g.expects(action) {
		g.task++
		if g.finished() {
			g.practiced[g.page] = true
		}
	}
}

// The guide borrows the browser's live data but only dispatches an explicit
// set of read-only actions. On exit the original snapshot and cursor return.
type guideState struct {
	original   *model
	route      practiceRoute
	task       int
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
	if page == browseLesson && !m.guide.practiced[moveLesson] {
		page = moveLesson
	}
	m.guide.page, m.guide.task = page, 0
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
	// A burst of typed letters such as "enter" is text, never a special key.
	if k.Type == tea.KeyRunes && len(k.Runes) > 1 {
		key = "text"
	}
	if g.finale.active() {
		if key == "esc" || key == "q" {
			return m.exitGuide()
		}
		return m.finishPractice()
	}
	if g.route.step == routeComplete {
		if m.mode == modeHelp {
			return m.updateHelp(key)
		}
		switch key {
		case "?":
			m.helpFrom, m.mode, m.helpScroll = modeNormal, modeHelp, 0
		case "enter", "esc", "q":
			return m.exitGuide()
		}
		return m, nil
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
	if g.page <= browseLesson {
		return m.routeKey(k)
	}
	if key == "enter" || key == "tab" {
		if g.finished() {
			return m.lessonAt(g.page + 1)
		}
		return m, nil
	}
	if key == "text" {
		if g.page != commandsLesson && g.page != marksLesson {
			return m, nil
		}
		if m.panel.kind == closed || m.panel.kind == quickSave {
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
		case "shift+down", "J":
			g.practice("Shift+↓")
		case "down", "j", "ctrl+n":
			if m.preview {
				g.practice("↓")
			}
		case "g":
			g.practice("g")
		case "up", "shift+up", "pgup", "pgdown", "k", "G", "K", "end", "ctrl+p", "ctrl+u", "ctrl+d":
		case "p":
			if g.page != previewLesson {
				return m, nil
			}
			g.practice("p")
		case "s", ".", "r":
			if g.page != sortLesson {
				return m, nil
			}
			g.practice(key)
		default:
			return m, nil
		}
		return m.command(key)
	case treeLesson:
		if m.mode != modeTree {
			if key == "up" || key == "down" || key == "j" || key == "k" {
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
			g.practice("t")
			cmd := m.rebuildTree()
			return m, cmd
		}
		switch key {
		case "left":
			if m.tree.depth == 0 {
				return m, nil
			}
			g.practice("←")
		case "right":
			if m.tree.depth >= 3 {
				return m, nil
			}
			g.practice("→")
		case "f", "i", ".", "m", "j", "k", "up", "down", "g", "G", "pgup", "pgdown", "r":
		default:
			return m, nil
		}
		return m.updateTree(key)
	case commandsLesson:
		if m.panel.kind == closed {
			if key == ":" {
				g.practice(":")
				return m.openPanel(palette)
			}
			return m, nil
		}
		// Never dispatch a command from the practice palette.
		switch key {
		case "text", "backspace", "ctrl+u", "up", "ctrl+p", "down", "ctrl+n":
		default:
			if k.Type != tea.KeyRunes && k.Type != tea.KeySpace {
				return m, nil
			}
		}
		next, cmd := m.panelKey(k)
		if strings.EqualFold(next.(model).panel.input, "copy") {
			if key == "down" || key == "ctrl+n" {
				g.practice("↓")
			} else if key != "up" && key != "ctrl+p" {
				g.practice("Type copy")
			}
		}
		return next, cmd
	case marksLesson:
		switch m.panel.kind {
		case closed:
			if key == "m" && g.expects("m") {
				m.panel.kind = quickSave
				g.practice("m")
			} else if key == "M" && g.expects("M") {
				m.panel.kind = namedSave
				g.practice("M")
			}
		case quickSave:
			if key == "p" {
				g.feedback = "Jump back with 'p"
				m.panel = panel{}
				g.practice("p")
			}
		case namedSave:
			if g.finished() {
				return m, nil
			}
			if key == "ctrl+u" {
				m.panel.input = ""
			} else if key == "backspace" && len(m.panel.input) > 0 {
				m.panel.input = m.panel.input[:len(m.panel.input)-1]
			}
			for _, r := range k.Runes {
				if bookmarkName.MatchString(m.panel.input + string(r)) {
					m.panel.input += string(r)
				}
			}
			g.feedback = ""
			if m.panel.input == "project" {
				g.practice("Type project")
				g.feedback = "Jump here with nav project"
			}
		}
	case actionsLesson:
		if key == "up" || key == "down" || key == "j" || key == "k" {
			g.feedback = ""
			return m.command(key)
		}
		verbs := map[string]string{"o": "open", "c": "copy the path to", "R": "reveal"}
		if verb, ok := verbs[key]; ok {
			g.feedback = "Would " + verb + " " + display(filepath.Base(m.target()))
			g.practice(key)
		}
	case settingsLesson:
		if m.mode != modeSettings {
			if key == "," {
				m.mode = modeSettings
				m.settingsDraft = m.config
				m.settingsCursor = 0
				g.practice(",")
			}
			return m, nil
		}
		switch key {
		case "up", "down", "j", "k":
			if key == "down" || key == "j" {
				g.practice("↓")
			}
			return m.updateSettings(key)
		case " ", "left", "right":
			if settingsFields()[m.settingsCursor].kind != "action" {
				if key == "right" {
					g.practice("→")
				}
				return m.updateSettings(key)
			}
		}
	}
	return m, nil
}
