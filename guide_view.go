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

// Paint in terminal cells so the folder stays visible around the card, even
// when a pane boundary falls inside a double-width filename.
func (m model) guideView() string {
	g := m.guide
	m.guide = nil
	m.offerGuide = false
	base := make([]string, m.height)
	width := min(60, m.width-6)
	if width < 30 || m.height < 8 {
		copy(base, strings.Split(m.View(), "\n"))
		prompt := "! Guide · Esc browse"
		if g != nil {
			prompt = fmt.Sprintf("%d/%d  Enter next · Esc exit", g.page+1, len(lessons))
		}
		if m.height > 2 && g != nil && !g.menu {
			base[m.height-3] = clip(lessons[g.page].exercise, m.width)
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
		add(tourSoft, "Use your own folders to try search, previews, trees and bookmarks. Practice leaves your files and settings alone.")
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
		footer = tourTitle.Render("↑↓ Move  Enter Go  Esc Back")
	} else {
		item := lessons[g.page]
		title = fmt.Sprintf("%02d / %02d   %s", g.page+1, len(lessons), item.title)
		progress := width * (int(g.page) + 1) / len(lessons)
		body = append(body, tourAccent.Render(strings.Repeat("━", progress))+tourSoft.Render(strings.Repeat("─", width-progress)))
		descrEnd := len(body)
		add(tourSoft, item.description)
		promptStart := len(body)
		prompt := item.exercise
		if g.feedback != "" {
			prompt = clip(g.feedback, width-2)
		}
		if m.err != "" {
			prompt = clip(display(m.err), width)
		}
		if g.practiced[g.page] && m.err == "" {
			add(tourDone, "✓ "+prompt)
		} else {
			add(tourTitle, prompt)
		}
		if len(body) > m.height-8 {
			body = append(body[:descrEnd], body[promptStart:]...)
		}
		next := " Next "
		if g.page == finishLesson {
			next = " Done "
		}
		footer = tourKey.Render(" Enter"+next) + "  " + tourSoft.Render("⇧Tab Back   ? Topics   Esc Exit")
		if width < 44 {
			footer = tourTitle.Render("Enter Next  ? Topics  Esc Exit")
		}
	}
	// Keep the exercise and controls on short terminals.
	room := m.height - 4
	if g != nil && !g.menu {
		room = max(1, room-4)
	}
	if len(body) > room {
		body = body[len(body)-room:]
	}
	if m.height >= len(body)+14 && (g == nil || !g.menu) {
		body = append([]string{""}, body...)
		body = append(body, "")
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
