package main

import (
	"context"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	tea "github.com/charmbracelet/bubbletea"
)

type clearFlashMsg struct{}

type sortMode int

const (
	sortName sortMode = iota
	sortModified
	sortSize
)

func (s sortMode) label() string {
	switch s {
	case sortModified:
		return "mod"
	case sortSize:
		return "size"
	}
	return "name"
}

// --- File navigator model ---

type viewMode int

const (
	modeNormal viewMode = iota
	modeSettings
	modeTree
	modeHelp
)

type model struct {
	guide         *guideState
	offerGuide    bool
	cache         dirCache
	stamp         os.FileInfo
	watching      bool
	saved         map[string]map[string]bool
	parent        snapshot
	parentFocus   int
	narrowed      []os.DirEntry
	narrowedQuery string
	panel         panel
	renames       []renameRecord
	shortcuts     map[string]string
	preview       bool
	previewLines  []string
	previewMemo   []previewRecord
	stopPreview   context.CancelFunc
	previewSlots  chan struct{}
	cwd           string
	entries       []os.DirEntry
	cursor        int
	offset        int
	height        int
	width         int
	err           string
	selected      string
	quitting      bool
	showHidden    bool
	history       map[string]string
	filter        string
	filtering     bool
	allEntries    []os.DirEntry
	flash         string

	mode         viewMode
	sortMode     sortMode
	foldersOnTop bool
	config       Config

	settingsCursor int
	settingsDraft  Config

	treeCache    *treeCache
	treeViews    []treeView
	tree         treeOptions
	treeOutput   string
	treeCount    int
	treeTrunc    bool
	treeHitLimit bool
	treeMaxDepth int
	treeScroll   int

	helpScroll int

	settingsConfirming    bool
	settingsConfirmAction string // "save" or "cancel"

	matchIndices       [][]int
	treeLines          []string
	helpFrom           viewMode
	job                context.Context
	cancel             context.CancelFunc
	loading, searching bool
	pending            []tea.KeyMsg
	detail             string
	detailID           uint64
	anchor             string
	previousSort       sortMode
	previousHidden     bool
}

func initialModel() model {
	m := browserDefaults()
	m.reloadMarks()
	m.newJob()
	m.loading = true
	return m
}

func browserDefaults() model {
	cwd, err := os.Getwd()
	if err != nil {
		cwd = "/"
	}
	cfg := loadConfig()
	keys, keyErr := loadShortcuts()
	var warning string
	if keyErr != nil {
		warning = "keys.json: " + keyErr.Error()
	}
	sortM := parseSortMode(cfg.SortMode)
	return model{
		cwd: cwd, shortcuts: keys, err: warning,
		history:        make(map[string]string),
		height:         24,
		width:          80,
		showHidden:     cfg.ShowHidden,
		previousHidden: cfg.ShowHidden,
		previousSort:   sortM,
		sortMode:       sortM,
		foldersOnTop:   cfg.FoldersOnTop,
		config:         cfg,
	}
}

func (m model) Init() tea.Cmd {
	if !m.loading {
		return nil
	}
	return m.scan(m.cwd)
}

func (m *model) saveHistory() {
	if len(m.entries) > 0 && m.cursor < len(m.entries) {
		m.history[m.cwd] = m.entries[m.cursor].Name()
	}
}

func (m *model) restoreCursor() {
	if name, ok := m.history[m.cwd]; ok {
		for i, e := range m.entries {
			if e.Name() == name {
				m.cursor = i
				return
			}
		}
	}
	m.cursor = 0
}

func (m model) totalItems() int { return len(m.entries) }

func (m model) viewportHeight() int {
	reserved := 2
	if m.filtering || m.filter != "" {
		reserved++
	}
	h := m.height - reserved
	if h < 1 {
		h = 1
	}
	return h
}

func (m *model) fixOffset() {
	vh := m.viewportHeight()
	total := m.totalItems()
	if m.cursor >= total {
		m.cursor = total - 1
	}
	if m.cursor < 0 {
		m.cursor = 0
	}
	if total <= vh {
		m.offset = 0
		return
	}
	margin := min(scrolloff, (vh-1)/2)
	if m.cursor-m.offset < margin {
		m.offset = m.cursor - margin
	}
	if m.cursor-m.offset >= vh-margin {
		m.offset = m.cursor - vh + margin + 1
	}
	if m.offset < 0 {
		m.offset = 0
	}
	if m.offset > total-vh {
		m.offset = total - vh
	}
}

func openInDefaultApp(path string) error {
	return exec.Command("open", path).Run()
}

func revealInFinder(path string) error {
	return exec.Command("open", "-R", path).Run()
}

// copyToClipboard writes s to the macOS clipboard via pbcopy.
// pbcopy interprets stdin via the locale env vars. POSIX precedence is
// LC_ALL > LC_CTYPE > LANG — so we must override LC_ALL, otherwise an
// inherited non-POSIX LC_ALL (e.g. a CLDR identifier from macOS Settings)
// makes pbcopy fall back to MacRoman and mangle UTF-8 box-drawing chars.
func copyToClipboard(s string) error {
	cmd := exec.Command("pbcopy")
	cmd.Env = append(os.Environ(),
		"LC_ALL=en_US.UTF-8",
		"LC_CTYPE=UTF-8",
		"LANG=en_US.UTF-8",
	)
	cmd.Stdin = strings.NewReader(s)
	return cmd.Run()
}

// Only the active job may publish a snapshot. Never mutate the visible
// directory until its replacement has been read successfully.
type listing struct {
	stamp        os.FileInfo
	candidates   []os.DirEntry
	job          context.Context
	path         string
	query        string
	all, visible []os.DirEntry
	hits         [][]int
	err          error
}

func (m *model) newJob() {
	if m.cancel != nil {
		m.cancel()
	}
	m.job, m.cancel = context.WithCancel(context.Background())
}

func (m model) scan(path string) tea.Cmd {
	ctx, hidden, mode, folders := m.job, m.showHidden, m.sortMode, m.foldersOnTop
	query := ""
	if path == m.cwd {
		query = m.filter
	}
	cached := m.cache.lookup(path, hidden, folders)
	reuse := path != m.cwd && mode == sortName
	return func() tea.Msg {
		stamp, _ := os.Stat(path)
		var all []os.DirEntry
		var err error
		if reuse && sameDirectory(stamp, cached.info) {
			all = cached.entries
		} else {
			all, err = loadDir(ctx, path, hidden, mode, folders)
		}
		visible, hits, candidates := filterSnapshot(ctx, all, query)
		return listing{job: ctx, path: path, query: query, all: all, visible: visible, hits: hits, err: err, stamp: stamp, candidates: candidates}
	}
}

func (m *model) navigate(path string) tea.Cmd {
	m.newJob()
	m.loading = true
	m.err = ""
	m.saveHistory()
	if path == filepath.Dir(m.cwd) && path != m.cwd {
		m.history[path] = filepath.Base(m.cwd)
	}
	return m.scan(path)
}

func (m *model) search() tea.Cmd {
	m.newJob()
	m.searching = false
	m.cursor, m.offset = 0, 0
	ctx, all, q := m.job, m.allEntries, m.filter
	source := all
	if m.narrowedQuery != "" && strings.HasPrefix(q, m.narrowedQuery) {
		source = m.narrowed
	}
	if q == "" || len(all) < 2048 {
		m.entries, m.matchIndices, m.narrowed = filterSnapshot(ctx, source, q)
		m.narrowedQuery = q
		return m.details()
	}
	m.entries, m.matchIndices = nil, nil
	m.clearDetails()
	m.searching = true
	return func() tea.Msg {
		select {
		case <-ctx.Done():
			return nil
		case <-time.After(25 * time.Millisecond):
		}
		visible, hits, candidates := filterSnapshot(ctx, source, q)
		return listing{job: ctx, all: all, visible: visible, hits: hits, candidates: candidates}
	}
}

type detailMsg struct {
	record        previewRecord
	lines         []string
	child, parent snapshot
	id            uint64
	text          string
}

type detailRequest uint64

func (m *model) clearDetails() {
	if m.stopPreview != nil {
		m.stopPreview()
		m.stopPreview = nil
	}
	m.detailID++
	m.detail, m.previewLines = "", nil
}

func (m *model) details() tea.Cmd {
	m.clearDetails()
	if len(m.entries) == 0 && (!m.showParent() || m.parent.path != "") {
		return nil
	}
	id := m.detailID
	if m.splitView() {
		// Start visible content immediately. Limit simultaneous filesystem
		// reads and discard superseded work before it can enter the queue.
		if m.previewSlots == nil {
			m.previewSlots = make(chan struct{}, 2)
		}
		ctx, cancel := context.WithCancel(context.Background())
		m.stopPreview = cancel
		view, path := *m, m.target()
		return func() tea.Msg {
			select {
			case <-ctx.Done():
				return nil
			case view.previewSlots <- struct{}{}:
				defer func() { <-view.previewSlots }()
			}
			if ctx.Err() != nil {
				return nil
			}
			return view.readPreview(ctx, path, id)
		}
	}
	return tea.Tick(100*time.Millisecond, func(time.Time) tea.Msg { return detailRequest(id) })
}

func detailFor(path string) string {
	info, err := os.Stat(path)
	if err != nil {
		return "unavailable"
	}
	if !info.IsDir() {
		return fileDetail(info)
	}
	f, err := os.Open(path)
	if err != nil {
		return "unavailable"
	}
	defer f.Close()
	names, err := f.Readdirnames(1001)
	if err != nil && len(names) == 0 && err != io.EOF {
		return "unavailable"
	}
	if len(names) > 1000 {
		return "1000+ items"
	}
	return itemCount(len(names))
}

func fileDetail(info os.FileInfo) string {
	if info.Mode().IsRegular() && info.Mode().Perm()&0111 != 0 {
		return "executable · " + humanSize(info.Size())
	}
	return humanSize(info.Size())
}

func itemCount(n int) string {
	if n == 1 {
		return "1 item"
	}
	return fmt.Sprintf("%d items", n)
}

type actionResult struct {
	message string
	err     error
	quit    bool
}

func action(message string, fn func() error) tea.Cmd {
	return func() tea.Msg { return actionResult{message, fn(), false} }
}

// tea.Quit runs asynchronously. Freeze the result now so buffered keys
// cannot change the selected path or run actions while the UI shuts down.
func (m model) quit(path string) (tea.Model, tea.Cmd) {
	m.selected, m.quitting, m.pending = path, true, nil
	if m.cancel != nil {
		m.cancel()
	}
	if m.stopPreview != nil {
		m.stopPreview()
	}
	return m, tea.Quit
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	if m.quitting {
		return m, nil
	}
	var cmd tea.Cmd
	switch v := msg.(type) {
	case nameResult:
		return m.finishName(v)
	case finaleTick:
		return m.updateFinale(v)
	case finaleListing:
		return m.acceptFinaleListing(v)
	case pollDirectory:
		if m.guide == nil && v.path == m.cwd && !sameDirectory(v.info, m.stamp) && m.mode == modeNormal && m.panel.kind == closed && !m.loading && !m.searching && !m.filtering && m.err == "" {
			reload := m.navigate(m.cwd)
			cmd = tea.Batch(reload, watchDirectory(m.cwd))
		} else {
			cmd = watchDirectory(m.cwd)
		}
	case tea.WindowSizeMsg:
		wasSplit, wasParent := m.splitView(), m.showParent()
		m.width, m.height = max(0, v.Width), max(0, v.Height)
		if wasSplit != m.splitView() || wasParent != m.showParent() {
			cmd = m.details()
		}
		m.treeScroll = min(m.treeScroll, m.treeMaxScroll())
		if m.helpScroll > 0 {
			if m.mode == modeHelp {
				m.helpScroll = scrollHelp("", m.helpScroll, len(m.renderedHelpLines()), max(1, m.height-2))
			} else if m.guide != nil && m.guide.route.step == routeComplete {
				m.helpScroll = scrollHelp("", m.helpScroll, len(m.keyboardReference(false)), m.referenceHeight())
			}
		}
	case listing:
		if m.job == nil || m.job != v.job {
			return m, nil
		}
		m.loading, m.searching = false, false
		m.cancel()
		m.job = nil
		if v.err != nil {
			m.sortMode, m.showHidden = m.previousSort, m.previousHidden
			m.err = v.err.Error()
			m.pending = nil
			return m, nil
		}
		m.entries, m.allEntries, m.matchIndices = v.visible, v.all, v.hits
		if v.path != "" {
			m.stamp = v.stamp
			if m.sortMode == sortName {
				m.cache.remember(snapshot{v.path, v.stamp, m.showHidden, m.foldersOnTop, v.all})
			}
			m.parent = snapshot{}
			m.parentFocus = -1
			if v.path != m.cwd || v.query != m.filter {
				m.filter = v.query
				m.filtering = false
				m.anchor = ""
			}
			m.previousSort, m.previousHidden = m.sortMode, m.showHidden
			m.cwd = v.path
			m.restoreCursor()
		}
		m.narrowed, m.narrowedQuery = v.candidates, m.filter
		cmd = m.details()
		if !m.watching {
			m.watching = true
			cmd = tea.Batch(cmd, watchDirectory(m.cwd))
		}
		// Replay typeahead against the new snapshot. A second navigation
		// takes ownership of the remaining keys until its snapshot arrives.
		var cmds []tea.Cmd
		queued := m.pending
		m.pending = nil
		for i, k := range queued {
			if m.loading {
				m.pending = append(m.pending, queued[i:]...)
				break
			}
			next, c := m.key(k)
			m = next.(model)
			cmds = append(cmds, c)
			if m.quitting {
				break
			}
		}
		cmd = tea.Batch(append(cmds, cmd)...)
	case treeProgress:
		if m.mode == modeTree && v.job == m.job {
			m.treeLines = v.lines
			m.treeCount = v.count
			cmd = v.next
		}
	case treeReady:
		if m.mode == modeTree && v.job == m.job {
			m.acceptTree(v.result)
		}
	case detailRequest:
		if uint64(v) == m.detailID && !m.splitView() && len(m.entries) > 0 {
			path := m.target()
			cmd = func() tea.Msg { return detailMsg{id: uint64(v), text: detailFor(path)} }
		}
	case detailMsg:
		if v.id == m.detailID {
			m.detail = v.text
			m.previewLines = v.lines
			m.acceptPreview(v)
		}
	case actionResult:
		if v.err != nil {
			m.err = v.err.Error()
		} else if v.quit {
			return m.quit("")
		} else {
			m.flash = v.message
			cmd = tea.Tick(2*time.Second, func(time.Time) tea.Msg { return clearFlashMsg{} })
		}
	case clearFlashMsg:
		m.flash = ""
	case tea.KeyMsg:
		next, c := m.key(v)
		m = next.(model)
		cmd = c
	}
	m.fixOffset()
	return m, cmd
}

func (m model) target() string {
	if len(m.entries) == 0 {
		return m.cwd
	}
	return filepath.Join(m.cwd, m.entries[m.cursor].Name())
}

func (m model) key(k tea.KeyMsg) (tea.Model, tea.Cmd) {
	key := k.String()
	if m.panel.edit.saving && key == "ctrl+c" {
		// Finish both the filesystem and bookmark operations before exiting.
		m.panel.edit.quit = true
		return m, nil
	}
	if key != "ctrl+c" && m.guide != nil {
		return m.guideKey(k)
	}
	if key != "ctrl+c" && m.panel.kind != closed {
		return m.panelKey(k)
	}
	if k.Paste && !m.filtering {
		return m, nil
	}
	if k.Type == tea.KeyRunes && len(k.Runes) > 1 {
		if m.filtering {
			key = "text"
		} else if !k.Alt {
			var cmds []tea.Cmd
			for _, r := range k.Runes {
				next, c := m.key(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{r}})
				m = next.(model)
				cmds = append(cmds, c)
				if m.panel.kind == confirmReplace || m.panel.kind == confirmDelete || m.quitting || (r == 'q' && !m.filtering && m.panel.kind == closed) {
					break
				}
			}
			return m, tea.Batch(cmds...)
		}
	}
	if key == "ctrl+c" {
		return m.quit("")
	}
	m.err = ""
	if key == "ctrl+k" {
		key = ":"
	}
	if key == ":" && m.mode != modeNormal && !m.settingsConfirming {
		return m.openPanel(palette)
	}
	switch m.mode {
	case modeTree:
		return m.updateTree(key)
	case modeHelp:
		return m.updateHelp(key)
	case modeSettings:
		return m.updateSettings(key)
	}
	quit := key == "q" && !m.filtering && (!m.loading || len(m.pending) == 0)
	// Leave typeahead in order while the initial listing loads. In particular,
	// keys after a queued Tab must be handled by practice, never the browser.
	if m.offerGuide && (!m.loading || key == "esc" || quit) {
		switch key {
		case "up", "down", "left", "right", "h", "j", "k", "l":
			// Keep the invitation visible while browsing.
		default:
			m.offerGuide = false
			if err := markGuideSeen(); err != nil {
				m.err = err.Error()
			}
			switch key {
			case "esc":
				m.pending = nil
				return m, nil
			case "tab":
				return m.startGuide(moveLesson)
			}
		}
	}
	if quit {
		return m.quit("")
	}
	if m.loading {
		if key == "esc" {
			m.cancel()
			m.job = nil
			m.loading = false
			m.sortMode, m.showHidden = m.previousSort, m.previousHidden
			m.pending = nil
		} else if len(m.pending) < 64 {
			m.pending = append(m.pending, k)
		}
		return m, nil
	}
	if key == "esc" && (m.filtering || m.filter != "") {
		m.pending = nil
		m.filtering = false
		m.filter = ""
		cmd := m.search()
		for i, e := range m.entries {
			if e.Name() == m.anchor {
				m.cursor = i
				break
			}
		}
		return m, cmd
	}
	if m.filtering {
		switch key {
		case "/", "tab":
			m.filtering = false
			return m, nil
		case "backspace":
			m.pending = nil
			_, size := utf8.DecodeLastRuneInString(m.filter)
			m.filter = m.filter[:len(m.filter)-size]
		case "ctrl+u":
			m.pending = nil
			m.filter = ""
		case "up", "down", "left", "right", "enter", "pgup", "pgdown", "end", "ctrl+n", "ctrl+p": // shared below
		default:
			if k.Type == tea.KeySpace {
				k.Runes = []rune{' '}
			}
			if k.Alt || len(k.Runes) == 0 {
				return m, nil
			}
			m.pending = nil
			for _, r := range k.Runes {
				if unicode.IsPrint(r) && len(m.filter) < 512 {
					m.filter += string(r)
				}
			}
			cmd := m.search()
			return m, cmd
		}
		if key == "backspace" || key == "ctrl+u" {
			cmd := m.search()
			return m, cmd
		}
	}
	if m.searching {
		if len(m.pending) < 64 {
			m.pending = append(m.pending, k)
		}
		return m, nil
	}
	if !m.filtering {
		if alias, ok := m.shortcuts[key]; ok {
			if alias == "!" { // Preserve explicitly configured pre-1.4.2 aliases.
				return m.startGuide(moveLesson)
			}
			key = alias
		}
	}
	return m.command(key)
}

// Moving within a list never needs a path. Practice uses the same movement
// rules without dispatching commands that can touch the filesystem.
func (m *model) moveCursor(key string) bool {
	n := len(m.entries)
	switch key {
	case "j", "down", "ctrl+n", "k", "up", "ctrl+p", "J", "K", "shift+down", "shift+up":
		delta := map[string]int{"j": 1, "down": 1, "ctrl+n": 1, "k": -1, "up": -1, "ctrl+p": -1, "J": 10, "K": -10, "shift+down": 10, "shift+up": -10}[key]
		if n > 0 {
			m.cursor = ((m.cursor+delta)%n + n) % n
		}
	case "g":
		m.cursor = 0
	case "G", "end":
		m.cursor = max(0, n-1)
	case "pgdown", "ctrl+d", "pgup", "ctrl+u":
		page := *m
		page.height = m.practiceHeight()
		delta := page.viewportHeight()
		if key == "pgup" || key == "ctrl+u" {
			delta = -delta
		}
		m.cursor = max(0, min(n-1, m.cursor+delta))
	default:
		return false
	}
	return true
}

func (m model) command(key string) (tea.Model, tea.Cmd) {
	if m.moveCursor(key) {
		cmd := m.details()
		return m, cmd
	}
	n := len(m.entries)
	target := m.target()
	switch key {
	case ":":
		return m.openPanel(palette)
	case "n", "N":
		return m.startName(key == "N")
	case "ctrl+z":
		return m.undoRename()
	case "m":
		return m.markSelection()
	case "M":
		return m.openPanel(namedSave)
	case "'":
		return m.openPanel(quickJump)
	case "b":
		return m.openPanel(bookmarkList)
	case "q":
		return m.quit("")
	case "p":
		m.preview = !m.preview
		if m.preview && !m.splitView() {
			m.err = "Preview needs at least 72 columns and 6 rows"
		}
	case "h", "left", "backspace":
		target = filepath.Dir(m.cwd)
		if target == m.cwd {
			return m, nil
		}
		cmd := m.navigate(target)
		return m, cmd
	case "home", "~":
		home, err := os.UserHomeDir()
		if err != nil {
			m.err = err.Error()
			return m, nil
		}
		cmd := m.navigate(home)
		return m, cmd
	case "l", "right", "enter", " ":
		return m.activate(key)
	case "s", ".", "r", "ctrl+r":
		if key == "r" || key == "ctrl+r" {
			m.clearDetails()
			m.previewMemo, m.cache = nil, nil
			if m.guide == nil {
				m.reloadMarks()
			}
		}
		if key == "s" {
			m.sortMode = (m.sortMode + 1) % 3
		}
		if key == "." {
			m.showHidden = !m.showHidden
		}
		cmd := m.navigate(m.cwd)
		return m, cmd
	case "/":
		if m.filter == "" && n > 0 {
			m.anchor = m.entries[m.cursor].Name()
		}
		m.filtering = true
		return m, nil
	case "t":
		if n == 0 || !m.entries[m.cursor].IsDir() {
			target = m.cwd
		}
		m.mode = modeTree
		m.tree = treeOptionsFromConfig(target, m.config)
		cmd := m.rebuildTree()
		return m, cmd
	case ",":
		m.mode = modeSettings
		m.settingsDraft = m.config
		m.settingsCursor = 0
		return m, nil
	case "?":
		m.mode = modeHelp
		m.helpFrom = modeNormal
		m.helpScroll = 0
		return m, nil
	case "o":
		return m, action("opened", func() error { return openInDefaultApp(target) })
	case "R":
		return m, action("revealed", func() error { return revealInFinder(target) })
	case "c", "filename", "quoted", "relative":
		target = copyValue(key, target, m.cwd)
		return m, action("copied", func() error { return copyToClipboard(target) })
	default:
		return m, nil
	}
	cmd := m.details()
	return m, cmd
}

func (m model) activate(key string) (tea.Model, tea.Cmd) {
	if key == " " {
		return m.selectDir(m.cwd)
	}
	if len(m.entries) == 0 {
		if key == "enter" && m.filter == "" {
			return m.selectDir(m.cwd)
		}
		return m, nil
	}
	e, target := m.entries[m.cursor], m.target()
	if key != "enter" {
		if e.IsDir() || e.Type()&os.ModeSymlink != 0 {
			cmd := m.navigate(target)
			return m, cmd
		}
		return m, nil
	}
	info, err := os.Stat(target)
	if err != nil {
		m.err = err.Error()
		return m, nil
	}
	if info.IsDir() {
		return m.quit(target)
	}
	if e.IsDir() {
		m.err = "Folder changed · r to refresh"
		return m, nil
	}
	if m.config.SmartEnter {
		return m, func() tea.Msg { return actionResult{"", openInDefaultApp(target), true} }
	}
	return m.selectDir(m.cwd)
}

func (m model) selectDir(path string) (tea.Model, tea.Cmd) {
	if info, err := os.Stat(path); err != nil {
		m.err = err.Error()
		return m, nil
	} else if !info.IsDir() {
		m.err = "Folder changed · r to refresh"
		return m, nil
	}
	return m.quit(path)
}
