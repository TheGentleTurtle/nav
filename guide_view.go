package main

import (
	"fmt"
	"path/filepath"
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
)

var (
	tourAccent = lipgloss.NewStyle().Foreground(lipgloss.Color("81")).Bold(true)
	tourTitle  = lipgloss.NewStyle().Foreground(lipgloss.Color("15")).Bold(true)
	tourSoft   = lipgloss.NewStyle().Foreground(lipgloss.Color("248"))
	tourDone   = lipgloss.NewStyle().Foreground(lipgloss.Color("120")).Bold(true)
	tourKey    = lipgloss.NewStyle().Foreground(lipgloss.Color("0")).Background(lipgloss.Color("81")).Bold(true)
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
	item := lessons[g.page]
	room := max(1, m.height-8)
	prompt, style := item.exercise, tourTitle
	if g.feedback != "" {
		prompt = g.feedback
	}
	if m.err != "" {
		prompt = display(m.err)
	} else if g.practiced[g.page] {
		prompt, style = "✓ "+prompt, tourDone
	}
	exercise := strings.Split(ansi.Wordwrap(prompt, width, ""), "\n")
	description := strings.Split(ansi.Wordwrap(item.description, width, ""), "\n")
	var rows []string
	if 1+len(description)+len(exercise) <= room {
		progress := width * (int(g.page) + 1) / len(lessons)
		rows = append(rows, tourAccent.Render(strings.Repeat("━", progress))+tourSoft.Render(strings.Repeat("─", width-progress)))
		for _, line := range description {
			rows = append(rows, tourSoft.Render(line))
		}
	} else if g.page == moveLesson && g.feedback == "" && m.err == "" {
		// Keep both control schemes visible on short screens.
		if room >= 2 {
			rows = append(rows, tourSoft.Render("↑↓ Move   ← Parent   → Enter"))
		}
		rows = append(rows, tourAccent.Render("Vim keys   h←   j↓   k↑   l→"))
	}
	for _, line := range exercise[:min(len(exercise), room-len(rows))] {
		rows = append(rows, style.Render(line))
	}
	return padGuideRows(rows, m.height)
}

// Paint in terminal cells so the folder stays visible around the card, even
// when a pane boundary falls inside a double-width filename.
func (m model) guideView() string {
	g := m.guide
	m.guide = nil
	m.offerGuide = false
	base := make([]string, m.height)
	width := m.guideWidth()
	if width == 0 {
		live := m
		if g != nil && !g.menu {
			live.height = max(1, m.height-2)
			live.fixOffset()
		}
		copy(base, strings.Split(live.View(), "\n"))
		prompt := "! Guide · Esc browse"
		if g != nil && g.menu {
			prompt = "↑↓ Move  → Go  ← Back"
		} else if g != nil {
			prompt = fmt.Sprintf("%d/%d  Enter next · Esc exit", g.page+1, len(lessons))
		}
		if m.height > 2 && g != nil && !g.menu {
			base[m.height-3] = clip(lessons[g.page].exercise, m.width)
			if g.page == moveLesson {
				base[m.height-3] = "Vim  h← j↓ k↑ l→"
			}
		}
		if m.height > 1 && g != nil {
			if g.menu {
				base[m.height-2] = tourTitle.Render("› " + lessons[g.focus].title)
			} else {
				base[m.height-2] = tourTitle.Render(lessons[g.page].title)
			}
		}
		base[m.height-1] = tourAccent.Render(prompt)
		return frame(strings.Join(base, "\n"), m.width, m.height)
	}
	var body []string
	add := func(style lipgloss.Style, text string) {
		for _, s := range strings.Split(ansi.Wordwrap(text, width, ""), "\n") {
			body = append(body, style.Render(clip(s, width)))
		}
	}
	var title, footer string
	if g == nil {
		title = "Welcome to nav"
		add(tourTitle, "Explore "+tail(display(filepath.Base(m.cwd)), width-9))
		add(tourSoft, "Use arrow keys or Vim keys to explore your own folders. Try search, previews, trees and bookmarks without changing your files or settings.")
		footer = tourKey.Render(" ! Start tour ") + "   " + tourTitle.Render("Esc Browse now")
	} else if g.menu {
		title = "Choose a lesson"
		room := min(len(lessons), m.height-5)
		start := max(0, min(g.focus-room/2, len(lessons)-room))
		for i := start; i < start+room; i++ {
			mark := "  "
			style := tourSoft
			if g.practiced[i] {
				mark = "✓ "
			}
			if i == g.focus {
				mark = "› "
				style = tourAccent
			}
			body = append(body, style.Render(fmt.Sprintf("%s%02d  %s", mark, i+1, lessons[i].title)))
		}
		footer = tourTitle.Render("↑↓ Move   → or Enter Open   ← or Esc Back")
		if width < 41 {
			footer = tourTitle.Render("↑↓ Move   → Open   ← Back")
		}
	} else {
		item := lessons[g.page]
		title = fmt.Sprintf("%02d / %02d   %s", g.page+1, len(lessons), item.title)
		body = m.lessonRows(g, width)
		next := " Next "
		if g.page == finishLesson {
			next = " Done "
		}
		footer = tourKey.Render(" Enter"+next) + "  " + tourSoft.Render("⇧Tab Back   ? Topics   Esc Exit")
		if width < 45 {
			footer = tourTitle.Render("Enter" + next + " ? Topics  Esc Exit")
		}
	}
	if g == nil {
		body = body[:min(len(body), m.height-4)]
		body = padGuideRows(body, m.height)
	}
	border := tourAccent.Render
	rule := strings.Repeat("─", width+2)
	card := []string{border("╭" + rule + "╮")}
	row := func(text string) string { return border("│") + " " + padCell(text, width) + " " + border("│") }
	card = append(card, row(tourAccent.Render(title)))
	for _, s := range body {
		card = append(card, row(s))
	}
	card = append(card, row(footer), border("╰"+rule+"╯"))
	x, y := (m.width-width-4)/2, (m.height-len(card))/2
	if g != nil && !g.menu {
		// Keep the focused row visible above the card. The ordinary status
		// bar advertises actions that are intentionally disabled in practice.
		y = m.height - len(card)
		live := m
		live.height = y + 1
		live.fixOffset()
		live.treeScroll = min(live.treeScroll, live.treeMaxScroll())
		if live.panel.kind == namedSave || live.panel.kind == quickSave {
			live.panel = panel{}
			live.height = y
		}
		copy(base[:y], strings.Split(live.View(), "\n"))
		if m.panel.kind == namedSave {
			base[y-1] = searchInput.Render("Practice name  " + display(m.panel.input) + "▏")
		}
		if m.panel.kind == quickSave {
			base[y-1] = searchInput.Render("Practice bookmark · press a letter")
		}
	} else {
		copy(base, strings.Split(m.View(), "\n"))
	}
	for i, s := range card {
		line := base[y+i]
		left := padCell(ansi.Cut(line, 0, x), x)
		right := ansi.Cut(line, x+width+4, m.width)
		base[y+i] = left + s + right
	}
	return frame(strings.Join(base, "\n"), m.width, m.height)
}
