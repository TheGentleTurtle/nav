package main

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
)

var (
	tourAccent = tuiRenderer.NewStyle().Foreground(lipgloss.Color("81")).Bold(true)
	tourTitle  = tuiRenderer.NewStyle().Foreground(lipgloss.Color("15")).Bold(true)
	tourSoft   = tuiRenderer.NewStyle().Foreground(lipgloss.Color("248"))
	tourDone   = tuiRenderer.NewStyle().Foreground(lipgloss.Color("120")).Bold(true)
	tourKey    = tuiRenderer.NewStyle().Foreground(lipgloss.Color("0")).Background(lipgloss.Color("81")).Bold(true)
)

func (m model) guideWidth() int {
	if m.width < 36 || m.height < 8 {
		return 0
	}
	return min(60, m.width-6)
}

// Scroll the same number of rows that are visible above the lesson. The
// browser's last row is a status bar, which the guide replaces with its card.
func (m *model) practiceHeight() int {
	if m.guide == nil {
		return m.height
	}
	switch m.guide.page {
	case moveLesson:
		return max(1, m.height-len(m.movementCard(m.guide))+1)
	case browseLesson:
		return max(1, m.height-len(m.guide.route.card(m.width, m.height, m.guide.topicCount()))+1)
	}
	width := m.guideWidth()
	if width == 0 {
		return max(1, m.height-2)
	}
	cardHeight := len(m.lessonRows(m.guide, width)) + 4 // borders, title, controls
	return m.height - cardHeight + 1
}

func padGuideRows(rows []string, height int) []string {
	if height < len(rows)+14 {
		return rows
	}
	return append(append([]string{""}, rows...), "")
}

func (m model) lessonRows(g *guideState, width int) []string {
	item := m.currentLesson(g)
	room := max(1, m.height-8)
	prompt, style := item.exercise, tourTitle
	if m.err != "" {
		prompt = display(m.err)
	} else if g.feedback != "" {
		prompt, style = g.feedback, tourDone
	}
	exercise := strings.Split(ansi.Wordwrap(prompt, width, ""), "\n")
	description := strings.Split(ansi.Wordwrap(item.description, width, ""), "\n")
	var rows []string
	if len(description)+len(exercise) <= room {
		for _, line := range description {
			rows = append(rows, tourSoft.Render(line))
		}
	}
	for _, line := range exercise[:min(len(exercise), room-len(rows))] {
		rows = append(rows, style.Render(line))
	}
	return padGuideRows(rows, m.height)
}

// The first-run prompt and the first page of --guide are the same reference.
// Keep a few rows of the user's directory visible even in a short terminal.
func (m model) movementCard(g *guideState) []string {
	footer := "Tab Practice    Esc Dismiss"
	if g != nil {
		footer = "Enter Next    Esc Exit"
	}
	if m.height < 6 {
		return []string{"↑ k Up    ↓ j Down", "← h Out   → l In", footer}
	}
	spacing := 8
	if m.width < 32 {
		spacing = 6
	}
	row := func(arrow, vim, action string) string {
		return fmt.Sprintf("%-*s%-*s%s", spacing, arrow, spacing-1, vim, action)
	}
	rows := []string{tourAccent.Render(row("Arrow", "Vim", "Action"))}
	for _, key := range []struct{ arrow, vim, action, short string }{
		{"↑", "k", "Move up", "Up"},
		{"↓", "j", "Move down", "Down"},
		{"→", "l", "Enter folder", "In"},
		{"←", "h", "Parent folder", "Out"},
	} {
		if m.width < 25 {
			key.action = key.short
		}
		rows = append(rows, tourTitle.Render(row("  "+key.arrow, " "+key.vim, key.action)))
	}
	if m.height >= 11 {
		hint := ""
		if g != nil {
			hint = g.feedback
		}
		if m.err != "" {
			hint = display(m.err)
		}
		rows = append(rows, tourSoft.Render(hint))
	}
	if m.width < 27 {
		footer = "Tab Try  Esc Skip"
		if g != nil {
			footer = "Enter Next  Esc Exit"
		}
	}
	rows = append(rows, tourSoft.Render(footer))
	if m.height < 12 || m.width < 32 {
		return rows
	}
	return guideBox(rows, min(32, m.width-4))
}

func guideBox(rows []string, width int) []string {
	border := tourAccent.Render
	rule := strings.Repeat("─", width+2)
	card := []string{border("╭" + rule + "╮")}
	for _, line := range rows {
		card = append(card, border("│")+" "+padCell(line, width)+" "+border("│"))
	}
	return append(card, border("╰"+rule+"╯"))
}

func (m model) guideView() string {
	g := m.guide
	m.guide = nil
	m.offerGuide = false
	if g != nil {
		m.config.HintLevel = "none"
	}
	if g != nil && g.finale.active() {
		return m.finaleView(g)
	}
	if g != nil && !g.menu && g.page == browseLesson {
		return m.practiceView(g.route.card(m.width, m.height, g.topicCount()))
	}
	if g == nil || (g.page == moveLesson && !g.menu) {
		return m.practiceView(m.movementCard(g))
	}
	width := m.guideWidth()
	if width == 0 {
		if g.menu {
			return m.practiceView([]string{"› " + lessons[g.focus].title, "↑↓ Move  → Go  ← Back"})
		}
		return m.practiceView([]string{
			tourTitle.Render(lessons[g.page].title),
			m.currentLesson(g).exercise,
			tourAccent.Render(guideNext(g.page) + "  Esc Exit"),
		})
	}
	if g.menu {
		return m.topicView(g, width)
	}

	title := columns(lessons[g.page].title, fmt.Sprintf("%d/%d topics", g.topicCount(), extraTopics), width)
	footer := tourKey.Render(" "+guideNext(g.page)+" ") + "  " + tourSoft.Render("⇧Tab Back   ? Topics   Esc Exit")
	if width < 47 {
		footer = tourTitle.Render(guideNext(g.page) + "  ? More  Esc Exit")
	}
	rows := []string{tourAccent.Render(title)}
	rows = append(rows, m.lessonRows(g, width)...)
	rows = append(rows, footer)
	return m.practiceView(guideBox(rows, width))
}

func guideNext(page lesson) string {
	if page == lesson(len(lessons)-1) {
		return "Enter Return"
	}
	return "Enter Next"
}

func (m model) topicView(g *guideState, width int) string {
	width = min(width, 34)
	room := min(len(lessons), m.height-4)
	start := max(0, min(g.focus-room/2, len(lessons)-room))
	rows := []string{tourAccent.Render(columns("Choose a topic", fmt.Sprintf("%d/%d tried", g.topicCount(), extraTopics), width))}
	for i := start; i < start+room; i++ {
		if lesson(i) == jumpLesson && m.height >= len(lessons)+5 {
			rows = append(rows, tourSoft.Render("── More topics "+strings.Repeat("─", width-15)))
		}
		mark, style := "  ", tourSoft
		if g.practiced[i] {
			mark = "✓ "
		}
		if i == g.focus {
			mark, style = "› ", tourAccent
		}
		label := mark + lessons[i].title + "/"
		if lesson(i) == browseLesson {
			label = columns(label, g.route.progress(), width)
		}
		rows = append(rows, style.Render(label))
	}
	rows = append(rows, tourTitle.Render("↑↓ Move   → Open   ← Back"))
	card := guideBox(rows, width)
	base := make([]string, m.height)
	copy(base[:m.height-1], strings.Split(m.View(), "\n"))
	x, y := (m.width-width-4)/2, (m.height-len(card))/2
	for i, s := range card {
		line := base[y+i]
		left := padCell(ansi.Cut(line, 0, x), x)
		right := ansi.Cut(line, x+width+4, m.width)
		base[y+i] = left + s + right
	}
	return frame(strings.Join(base, "\n"), m.width, m.height)
}

// The guide replaces the status bar so that practice never suggests a real
// action. Render the list at its visible height to keep the cursor in view.
func (m model) practiceView(card []string) string {
	y := max(0, m.height-len(card))
	live := m
	live.height = y + 1
	live.fixOffset()
	live.treeScroll = min(live.treeScroll, live.treeMaxScroll())
	if live.panel.kind == namedSave || live.panel.kind == quickSave {
		live.panel = panel{}
		live.height = y
	}
	lines := make([]string, y)
	if y > 0 {
		copy(lines, strings.Split(live.View(), "\n"))
		switch m.panel.kind {
		case namedSave:
			lines[y-1] = searchInput.Render("Practice name  " + display(m.panel.input) + "▏")
		case quickSave:
			lines[y-1] = searchInput.Render("Practice bookmark · press a letter")
		}
	}
	width := 0
	for _, line := range card {
		width = max(width, ansi.StringWidth(line))
	}
	indent := strings.Repeat(" ", max(0, (m.width-width)/2))
	for _, line := range card {
		lines = append(lines, indent+line)
	}
	return frame(strings.Join(lines, "\n"), m.width, m.height)
}
