package main

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
)

var (
	tourAccent = tuiRenderer.NewStyle().Foreground(lipgloss.Color("81")).Bold(true)
	tourTitle  = tuiRenderer.NewStyle().Bold(true)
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

// One row replaces the normal status bar. Any extra rows also reduce
// the viewport used by scrolling and page movement.
func (m *model) practiceHeight() int {
	if m.guide == nil || m.guide.page <= browseLesson {
		return m.height
	}
	return m.height - m.topicHeight() + 1
}

func (m model) topicHeight() int {
	if m.height >= 14 && m.width >= 46 {
		return 4
	}
	if m.height >= 5 {
		return 2
	}
	return 1
}

func (m model) topicPrompt(g *guideState) (instruction, string) {
	steps := lessons[g.page].steps
	next := instruction{"Enter", "Next topic"}
	if !g.finished() {
		next = steps[g.task]
	} else if int(g.page) == len(lessons)-1 {
		next.action = "Resume practice"
	}
	note := g.feedback
	switch g.page {
	case previewLesson:
		if m.preview && (m.width < 72 || m.height-m.topicHeight()+1 < 6) {
			note = "Preview needs 72 columns and 7 rows"
		}
		if !g.finished() && !m.preview {
			next = steps[0]
		}
	case commandsLesson:
		if m.panel.kind == palette {
			input := strings.ToLower(m.panel.input)
			if input != "copy" && !g.finished() {
				next = steps[1]
				if !strings.HasPrefix("copy", input) {
					next = instruction{"Ctrl+U", "Clear the search"}
				}
			}
			if items := m.panel.choices(); input != "" && m.panel.cursor < len(items) {
				switch items[m.panel.cursor].key {
				case "c":
					note = "An absolute path starts at the root."
				case "filename":
					note = "Copy just the name."
				case "relative":
					note = "A relative path starts here."
				case "quoted":
					note = "Quoting keeps spaces together in the shell."
				}
			}
		}
	case marksLesson:
		if m.panel.kind == namedSave && !g.finished() && !strings.HasPrefix("project", m.panel.input) {
			next = instruction{"Ctrl+U", "Clear the name"}
		}
	case settingsLesson:
		if next.key == "→" && settingsFields()[m.settingsCursor].kind == "action" {
			next = instruction{"↓", "Move to a setting"}
		}
		if g.finished() {
			note = "Practice changes are temporary."
		}
	}
	if m.err != "" && g.page != previewLesson {
		note = display(m.err)
	}
	return next, note
}

func (m model) lessonRows(g *guideState) []string {
	next, note := m.topicPrompt(g)
	if m.topicHeight() == 4 {
		width := m.width - 4
		steps := len(lessons[g.page].steps)
		header := flowHeading(lessons[g.page].title, min(steps, g.task+1), steps, width)
		controls := keyHint("?", "Topics") + "    " + keyHint("Esc", "Exit")
		if g.finished() {
			note = "✓ " + note
		}
		if ansi.StringWidth(note)+ansi.StringWidth(controls)+3 <= width {
			note = columns(tourSoft.Render(note), controls, width)
		} else {
			note = tourSoft.Render(note)
		}
		return []string{
			"  " + dimStyle.Render(strings.Repeat("─", width)),
			"  " + header,
			"  " + next.render(width),
			"  " + note,
		}
	}
	prompt := next.render(m.width)
	if m.topicHeight() == 1 {
		return []string{prompt}
	}
	if note == "" {
		note = lessons[g.page].title
	}
	if g.finished() {
		note = tourDone.Render("✓ ") + note
	}
	controls := "? Topics   Esc Exit"
	line := tourSoft.Render(note)
	if m.width >= ansi.StringWidth(note)+ansi.StringWidth(controls)+4 {
		line = columns(line, tourSoft.Render(controls), m.width)
	}
	return []string{line, prompt}
}

// The active row pairs each arrow with its Vim equivalent. A plain marker
// keeps the current action visible even without terminal colors.
func movementTable(width int, active string) []string {
	spacing := 8
	if width < 32 {
		spacing = 6
	}
	row := func(arrow, vim, action string) string {
		return fmt.Sprintf("%-*s%-*s%s", spacing, arrow, spacing-1, vim, action)
	}
	rows := []string{tourSoft.Render(row("Arrow", "Vim", "Action"))}
	for _, key := range []struct{ arrow, vim, action, short string }{
		{"↑", "k", "Move up", "Up"},
		{"↓", "j", "Move down", "Down"},
		{"→", "l", "Enter folder", "In"},
		{"←", "h", "Parent folder", "Out"},
	} {
		if width < 25 {
			key.action = key.short
		}
		style, mark := tourSoft, "  "
		if key.arrow == active {
			style, mark = tourAccent, "› "
		}
		rows = append(rows, style.Render(row(mark+key.arrow, " "+key.vim, key.action)))
	}
	return rows
}

func (g *guideState) routePrompt() (title string, prompt instruction) {
	if g.page == moveLesson && g.practiced[moveLesson] {
		return "Movement", instruction{"Enter", "Resume practice"}
	}
	switch g.route.step {
	case moveDown, moveUp:
		title = "Movement"
	case openFirst, returnToRoot:
		title = "Browse folders"
	case chooseHome:
		title = "Choose a folder"
	default:
		title = "Search by name"
	}
	return title, g.route.instruction()
}

// Keep the guide near the five-row virtual listing, even in a tall terminal.
// The directory and search field use the same renderer as normal browsing.
func (m model) routeView(g *guideState) string {
	title, prompt := g.routePrompt()
	showTable := g.page == moveLesson && (g.route.folder == practiceRoot || g.practiced[moveLesson])
	if m.width < 38 || m.height < 14 || (showTable && m.width < 72 && m.height < 17) {
		if !showTable {
			return m.directoryView(g)
		}
		hint := g.hintBar(m.width)
		if g.practiced[moveLesson] {
			hint = prompt.render(m.width)
		}
		if m.height < 8 || m.width < 20 {
			return m.practiceView([]string{hint})
		}
		return m.practiceView(append(movementTable(m.width, prompt.key), hint))
	}

	width := min(m.width-4, 84)
	rows := []string{"", flowHeading(title, int(g.route.step)+1, int(routeComplete), width), ""}
	action := prompt.render(width)
	switch {
	case showTable && width >= 68:
		table := movementTable(32, prompt.key)
		for i, line := range table {
			left := ""
			if (i == 1 && prompt.key == "↑") || (i == 2 && prompt.key != "↑") {
				left = prompt.render(width - 32)
			}
			rows = append(rows, padCell(left, width-32)+line)
		}
	case showTable:
		rows = append(rows, action, "")
		rows = append(rows, movementTable(width, prompt.key)...)
	default:
		rows = append(rows, action)
		if g.route.step == chooseHome && prompt.key == "Enter" {
			if m.height >= 16 {
				rows = append(rows, "")
			}
			rows = append(rows, tourSoft.Render("After practice, press ? for help."))
		}
	}
	controls := ""
	if g.page == browseLesson && prompt.key != "Enter" {
		controls = keyHint("?", "Topics")
		if g.route.folder == practiceRoot && g.route.cursor == 2 && width >= 42 {
			controls = keyHint("→", fmt.Sprintf("More topics  %d/%d", g.topicCount(), extraTopics))
		}
	}
	if m.height >= 15 {
		rows = append(rows, "")
	}
	rows = append(rows, dimStyle.Render(strings.Repeat("─", width)), columns(controls, keyHint("Esc", "Exit"), width))
	for i := range rows {
		rows[i] = "  " + rows[i]
	}
	// Reserve all five rows while filtering so the prompt stays put.
	listRows := 1 + len(m.allEntries)
	if g.route.folder == practiceSearch {
		listRows++ // search input
	}
	m.height = min(m.height, listRows+len(rows))
	return m.practiceView(rows)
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
	if g == nil {
		// A manually installed wrapper may bypass setup. Keep real
		// selection behavior here and teach movement only after opt-in.
		return m.practiceView([]string{tourAccent.Render("Tab Practice  Esc Dismiss")})
	}
	m.config.HintLevel = "none"
	if g.finale.active() {
		return m.finaleView(g)
	}
	if g.route.step == routeComplete {
		return m.completionView(g)
	}
	if g.page <= browseLesson {
		m = g.route.browser(&m)
		if !g.menu {
			return m.routeView(g)
		}
	}
	if g.menu {
		if width := m.guideWidth(); width > 0 {
			return m.topicView(g, width)
		}
		return m.practiceView([]string{"› " + lessons[g.focus].title, "↑↓ Move  → Go  ← Back"})
	}
	return m.practiceView(m.lessonRows(g))
}

func (m model) topicView(g *guideState, width int) string {
	width = min(width, 34)
	room := min(len(lessons), m.height-4)
	start := max(0, min(g.focus-room/2, len(lessons)-room))
	rows := []string{tourAccent.Render(columns("Choose a topic", fmt.Sprintf("%d/%d done", g.topicCount(), extraTopics), width))}
	for i := start; i < start+room; i++ {
		if lesson(i) == jumpLesson && m.height >= len(lessons)+5 {
			rows = append(rows, tourSoft.Render("── More topics "+strings.Repeat("─", width-15)))
		}
		mark, style := "  ", tourSoft
		if i == g.focus {
			mark, style = "› ", tourKey
		}
		status := ""
		if g.practiced[i] {
			status = "✓"
		} else if lesson(i) == browseLesson {
			status = g.route.progress()
		}
		label := mark + lessons[i].title
		rows = append(rows, style.Render(columns(label, status, width)))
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
	}
	lines := make([]string, y)
	if y > 0 {
		copy(lines, strings.Split(live.View(), "\n"))
		switch m.panel.kind {
		case namedSave:
			lines[y-1] = searchInput.Render("Practice name  " + display(m.panel.input) + "▏")
		}
	}
	lines = append(lines, card...)
	return frame(strings.Join(lines, "\n"), m.width, m.height)
}
