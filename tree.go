package main

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

type treeOptions struct {
	root          string
	depth         int // -1 means unlimited
	includeFiles  bool
	includeHidden bool
	skipIgnored   bool
	format        string // "ascii" or "md"
}

func treeOptionsFromConfig(root string, cfg Config) treeOptions {
	format := cfg.TreeFormat
	if format != "ascii" && format != "md" {
		format = "ascii"
	}
	return treeOptions{
		root:          root,
		depth:         cfg.TreeDepth,
		includeFiles:  cfg.TreeFiles,
		includeHidden: cfg.TreeHidden,
		skipIgnored:   cfg.TreeIgnored,
		format:        format,
	}
}

const treeMaxItems = 100000

var treeIgnored = map[string]bool{
	"node_modules": true,
	".git":         true,
	".DS_Store":    true,
	"__pycache__":  true,
	".idea":        true,
	".vscode":      true,
	"dist":         true,
	"build":        true,
	"target":       true,
	".next":        true,
	".cache":       true,
	"vendor":       true,
}

const treeBusyMessage = "Still building · wait for the item total"

type treeBuilder struct {
	cache      *treeCache
	notify     func(string, int)
	nextNotice int
	ctx        context.Context
	opts       treeOptions
	out        strings.Builder
	count      int
	queued     int  // siblings retained on the recursion stack
	omitted    bool // skip over-budget subtrees but still emit queued siblings
	trunc      bool
	hitLimit   bool
	maxDepth   int
}

type treeResult struct {
	lines     []string
	output    string
	count     int
	truncated bool
	hitLimit  bool
	maxDepth  int
}

func buildTree(ctx context.Context, opts treeOptions) treeResult {
	return newTreeCache().build(ctx, opts, nil)
}
func (c *treeCache) build(ctx context.Context, opts treeOptions, notify func(string, int)) treeResult {
	tb := &treeBuilder{opts: opts, ctx: ctx, cache: c, notify: notify, nextNotice: 64}
	c.mu.Lock()
	estimate := c.entries
	c.mu.Unlock()
	if opts.includeFiles && opts.depth != 0 {
		tb.out.Grow(min(estimate*32, 4<<20))
	}
	rootName := strings.TrimSuffix(treeName(filepath.Base(opts.root), opts.format), "/") + "/"
	switch opts.format {
	case "md":
		tb.out.WriteString("- " + rootName + "\n")
	default:
		tb.out.WriteString(rootName + "\n")
	}
	tb.walk(opts.root, "", 0)
	if tb.trunc || tb.omitted {
		tb.out.WriteString(fmt.Sprintf("\n... truncated at %d items\n", tb.count))
	}
	if ctx.Err() != nil {
		return treeResult{}
	}
	return treeResult{
		lines:     strings.Split(strings.TrimSuffix(tb.out.String(), "\n"), "\n"),
		output:    tb.out.String(),
		count:     tb.count,
		truncated: tb.trunc || tb.omitted,
		hitLimit:  tb.hitLimit,
		maxDepth:  tb.maxDepth,
	}
}

func (m model) treeViewportHeight() int {
	height := m.practiceHeight()
	vh := height - 1
	if height >= 4 {
		vh -= 2
	}
	if vh < 1 {
		vh = 1
	}
	return vh
}

func (m model) treeMaxScroll() int {
	total := len(m.treeLines)
	max := total - m.treeViewportHeight()
	if max < 0 {
		max = 0
	}
	return max
}

func (m model) updateTree(key string) (tea.Model, tea.Cmd) {
	switch key {
	case "esc", "q":
		if m.cancel != nil {
			m.cancel()
		}
		m.job = nil
		m.treeOutput = ""
		m.treeCache = nil
		m.treeViews = nil
		m.treeLines = nil
		m.mode = modeNormal
		return m, nil
	case "j", "down":
		if m.treeScroll < m.treeMaxScroll() {
			m.treeScroll++
		}
		return m, nil
	case "k", "up":
		if m.treeScroll > 0 {
			m.treeScroll--
		}
		return m, nil
	case "pgdown":
		m.treeScroll = min(m.treeMaxScroll(), m.treeScroll+m.treeViewportHeight())
		return m, nil
	case "pgup":
		m.treeScroll = max(0, m.treeScroll-m.treeViewportHeight())
		return m, nil
	case "J", "shift+down":
		m.treeScroll += 10
		if max := m.treeMaxScroll(); m.treeScroll > max {
			m.treeScroll = max
		}
		return m, nil
	case "K", "shift+up":
		m.treeScroll -= 10
		if m.treeScroll < 0 {
			m.treeScroll = 0
		}
		return m, nil
	case "g":
		m.treeScroll = 0
		return m, nil
	case "G":
		m.treeScroll = m.treeMaxScroll()
		return m, nil
	case "left":
		// cycle: ∞ → max+ → ... → 1 → 0 → ∞
		if m.tree.depth == -1 {
			// from ∞ go to a sensible big number, then keep stepping down
			if m.treeMaxDepth > 0 {
				m.tree.depth = m.treeMaxDepth
			} else {
				m.tree.depth = 5
			}
		} else if m.tree.depth == 0 {
			m.tree.depth = -1
		} else {
			m.tree.depth--
		}

	case "right":
		// cycle: 0 → 1 → 2 → ... → ∞ → 0
		if m.tree.depth == -1 {
			m.tree.depth = 0
		} else {
			if m.tree.depth >= 256 {
				m.tree.depth = -1
			} else {
				m.tree.depth++
			}
		}

	case "f":
		m.tree.includeFiles = !m.tree.includeFiles

	case ".":
		m.tree.includeHidden = !m.tree.includeHidden

	case "i":
		m.tree.skipIgnored = !m.tree.skipIgnored

	case "m":
		if m.tree.format == "ascii" {
			m.tree.format = "md"
		} else {
			m.tree.format = "ascii"
		}

	case "r":
		m.treeCache = nil
		m.treeViews = nil
	case "c", "S":
		output := m.treeOutput
		if output == "" {
			m.err = treeBusyMessage
			return m, nil
		}
		if key == "c" {
			return m, action("tree copied", func() error { return copyToClipboard(output) })
		}
		ext := "txt"
		if m.tree.format == "md" {
			ext = "md"
		}
		name := display(filepath.Base(m.tree.root)) + "-tree." + ext
		return m, action("saved", func() error { return saveTree(name, output) })
	default:
		return m, nil
	}
	cmd := m.rebuildTree()
	return m, cmd
}

func (m model) renderTree() string {
	var b strings.Builder

	titleStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("12")).Bold(true)
	chipStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("11"))

	rootDisplay := m.tree.root
	if home, err := os.UserHomeDir(); err == nil && (rootDisplay == home || strings.HasPrefix(rootDisplay, home+"/")) {
		rootDisplay = "~" + rootDisplay[len(home):]
	}

	depthStr := fmt.Sprintf("%d", m.tree.depth)
	if m.tree.depth == -1 {
		depthStr = "∞"
	}
	// Add (max) indicator if current depth shows everything (no further depth would add anything)
	if m.tree.depth != -1 && !m.treeHitLimit && !m.treeTrunc && m.tree.depth >= m.treeMaxDepth && m.treeMaxDepth > 0 {
		depthStr += " (max)"
	} else if m.tree.depth == -1 && !m.treeTrunc {
		depthStr += " (" + fmt.Sprintf("%d", m.treeMaxDepth) + " deep)"
	}
	filesStr := "off"
	if m.tree.includeFiles {
		filesStr = "on"
	}
	hiddenStr := "off"
	if m.tree.includeHidden {
		hiddenStr = "on"
	}
	ignoredStr := "skip"
	if !m.tree.skipIgnored {
		ignoredStr = "show"
	}

	if m.height >= 4 {
		b.WriteString("  " + titleStyle.Render("Tree: "+display(rootDisplay)) + "\n")
		b.WriteString("  " + chipStyle.Render(fmt.Sprintf("depth: %s   files: %s   hidden: %s   format: %s   ignored: %s",
			depthStr, filesStr, hiddenStr, m.tree.format, ignoredStr)) + "\n")
	}

	vh := m.treeViewportHeight()
	allLines := m.treeLines
	totalLines := len(allLines)

	start := m.treeScroll
	if start > totalLines {
		start = totalLines
	}
	end := start + vh
	if end > totalLines {
		end = totalLines
	}
	visible := allLines[start:end]

	for _, line := range visible {
		b.WriteString("  " + line + "\n")
	}

	for i := len(visible); i < vh; i++ {
		b.WriteString("\n")
	}

	scrollInfo := ""
	if totalLines > vh {
		scrollInfo = fmt.Sprintf("  %d/%d  |", end, totalLines)
	}
	hintText := m.hint(
		fmt.Sprintf("%s  %d items", scrollInfo, m.treeCount),
		fmt.Sprintf("%s  %d items  |  ←→ depth | m format | c copy | S save | esc back", scrollInfo, m.treeCount),
		fmt.Sprintf("%s  %d items  |  ↑↓ scroll | g/G top/bottom | ←→ depth | f files | . hidden | i ignored | m format | c copy | S save | esc back", scrollInfo, m.treeCount),
	)
	hint := dimStyle.Render(hintText)
	if m.flash != "" {
		hint = dimStyle.Render(fmt.Sprintf("  %d items  |  ", m.treeCount)) + flashStyle.Render(m.flash)
	}
	if m.treeOutput == "" {
		hint = fmt.Sprintf("  Building tree…  %d items  ·  Esc back", m.treeCount)

	} else if m.treeTrunc {
		hint = "  Truncated · " + hint
	}
	if m.err != "" {
		hint = display(m.err)
	}
	b.WriteString(hint)
	return b.String()
}

func treeName(name, format string) string {
	var b strings.Builder
	writeTreeName(&b, name, format == "md")
	return b.String()
}

// Write straight into the export buffer. Normal ASCII names require no
// allocation, even when Markdown punctuation needs escaping.
func writeTreeName(b *strings.Builder, name string, md bool) {
	for i := 0; i < len(name); i++ {
		if name[i] < 32 || name[i] >= 127 || name[i] == '\\' {
			name = display(name)
			break
		}
	}
	if md {
		last := 0
		for i := 0; i < len(name); i++ {
			switch name[i] {
			case '\\', 96, '*', '_', '{', '}', '[', ']', '<', '>', '(', ')', '#', '+', '-', '.', '!', '|', '&', '~':
				b.WriteString(name[last:i])
				b.WriteByte('\\')
				last = i
			}
		}
		name = name[last:]
	}
	b.WriteString(name)
}

func (tb *treeBuilder) walk(path, prefix string, depth int) {
	if tb.ctx.Err() != nil || tb.trunc {
		return
	}
	if depth > 256 {
		tb.omitted = true
		return
	}
	remaining := treeMaxItems - tb.count - tb.queued
	if remaining == 0 {
		tb.omitted = true
		return
	}
	entries, more, err := tb.listing(path, remaining)
	if err != nil {
		tb.out.WriteString(prefix + "[unreadable: " + display(err.Error()) + "]\n")
		return
	}
	// Find the last visible sibling before drawing branches. Keep raw
	// listings immutable for concurrent builds with different options.
	last, n := -1, 0
	for i, e := range entries {
		if i%512 == 0 && tb.ctx.Err() != nil {
			return
		}
		if !tb.opts.includeFiles && !e.dir {
			break
		}
		if !tb.opts.visible(e) {
			continue
		}
		if n == remaining {
			more = true
			break
		}
		n++
		last = i
	}
	tb.omitted = tb.omitted || more
	if last < 0 {
		return
	}
	entries = entries[:last+1]
	// Use the first fan-out as a sizing hint, capped for uneven trees.
	if tb.out.Cap() < 4096 && tb.opts.includeFiles {
		estimate := n
		if depth == 1 {
			estimate *= max(1, tb.queued+1)
		}
		tb.out.Grow(min(estimate*32, 1<<20))
	}
	tb.queued += n
	tb.maxDepth = max(tb.maxDepth, depth+1)
	expand := tb.opts.depth < 0 || depth < tb.opts.depth
	md := tb.opts.format == "md"
	ahead := 0
	if expand && depth < 256 && n < remaining {
		for range 5 {
			ahead = tb.lookAhead(path, entries, ahead)
		}
	}
	for i, e := range entries {
		if tb.ctx.Err() != nil || tb.trunc {
			return
		}
		if !tb.opts.visible(e) {
			continue
		}
		tb.queued--
		if tb.out.Len() >= 16<<20 {
			tb.trunc = true
			return
		}
		tb.count++
		tb.out.WriteString(prefix)
		switch {
		case md:
			tb.out.WriteString("  - ")
		case i == last:
			tb.out.WriteString("└── ")
		default:
			tb.out.WriteString("├── ")
		}
		writeTreeName(&tb.out, e.name, md)
		if e.dir {
			tb.out.WriteByte('/')
		} else if e.link {
			tb.out.WriteString(" →")
		}
		tb.out.WriteByte('\n')
		if tb.notify != nil && tb.count == tb.nextNotice {
			tb.notify(tb.out.String(), tb.count)
			tb.nextNotice += 256
		}
		if !e.dir {
			continue
		}
		if !expand {
			tb.hitLimit = true
			continue
		}
		childPrefix := "│   "
		if md {
			childPrefix = "  "
		} else if i == last {
			childPrefix = "    "
		}
		tb.walk(filepath.Join(path, e.name), prefix+childPrefix, depth+1)
		if depth < 256 && tb.count+tb.queued < treeMaxItems {
			ahead = tb.lookAhead(path, entries, ahead)
		}
	}
}

type treeReady struct {
	job    context.Context
	result treeResult
}

type treeView struct {
	opts   treeOptions
	result treeResult
}

type treeProgress struct {
	job   context.Context
	lines []string
	count int
	next  tea.Cmd
}

// One producer, one in-flight progress message. A slow terminal must never
// hold up traversal. Only the final result enables copy and save.
func treeCommand(ctx context.Context, opts treeOptions, cache *treeCache) tea.Cmd {
	return func() tea.Msg {
		updates := make(chan tea.Msg, 1)
		var receive tea.Cmd
		receive = func() tea.Msg {
			select {
			case msg := <-updates:
				return msg
			case <-ctx.Done():
				return nil
			}
		}
		go func() {
			var next time.Time
			r := cache.build(ctx, opts, func(text string, count int) {
				if len(updates) > 0 || time.Now().Before(next) {
					return
				}
				next = time.Now().Add(75 * time.Millisecond)
				lines := strings.Split(strings.TrimSuffix(text, "\n"), "\n")
				select {
				case updates <- treeProgress{ctx, lines, count, receive}:
				default:
				}
			})
			select {
			case updates <- treeReady{ctx, r}:
			case <-ctx.Done():
			}
		}()
		return receive()
	}
}

func (m *model) rebuildTree() tea.Cmd {
	m.newJob()
	if m.treeCache == nil {
		m.treeCache = newTreeCache()
	}
	m.treeScroll = 0
	for _, view := range m.treeViews {
		if view.opts == m.tree {
			m.setTree(view.result)
			return nil
		}
	}
	m.treeOutput = ""
	m.treeLines = nil
	m.treeCount = 0
	m.treeTrunc = false
	m.treeHitLimit = true
	return treeCommand(m.job, m.tree, m.treeCache)
}

func (m *model) setTree(r treeResult) {
	m.treeOutput = r.output
	m.treeLines = r.lines
	m.treeCount, m.treeTrunc, m.treeHitLimit, m.treeMaxDepth = r.count, r.truncated, r.hitLimit, r.maxDepth
	m.treeScroll = min(m.treeScroll, m.treeMaxScroll())
}

func (m *model) acceptTree(r treeResult) {
	if r.lines == nil {
		r.lines = strings.Split(strings.TrimSuffix(r.output, "\n"), "\n")
	}
	m.setTree(r)
	if m.err == treeBusyMessage {
		m.err = ""
	}
	// Bound rendered history separately from raw directory listings.
	const budget = 8 << 20
	size := len(r.output) + 16*len(r.lines)
	if size > budget {
		return
	}
	views := []treeView{{m.tree, r}}
	for _, old := range m.treeViews {
		size += len(old.result.output) + 16*len(old.result.lines)
		if len(views) == 4 || size > budget {
			break
		}
		views = append(views, old)
	}
	m.treeViews = views
}

func saveTree(name, output string) error {
	const script = `on run argv
 return POSIX path of (choose file name with prompt "Save tree" default name (item 1 of argv))
end run`
	cmd := exec.Command("osascript", "-", name)
	cmd.Stdin = strings.NewReader(script)
	out, err := cmd.Output()
	if err != nil {
		return err
	}
	path := strings.TrimSuffix(string(out), "\n")
	if !filepath.IsAbs(path) {
		return fmt.Errorf("invalid save path")
	}
	return writeNew(path, []byte(output))
}
