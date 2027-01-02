package main

import (
	"strings"

	"github.com/charmbracelet/x/ansi"
)

// Link only static project URLs. Keep the labels small enough for narrow terminals.
func resourceLink(label, url string) string {
	return ansi.SetHyperlink(url) + tourAccent.Underline(true).Render(label+" ↗") + ansi.ResetHyperlink()
}

// The header and finish controls stay pinned while the shared keyboard
// reference scrolls, including when the terminal changes size.
func (m model) referenceHeight() int {
	reserved := 3
	if m.height >= 9 {
		reserved += 2
	}
	if m.height >= 14 {
		reserved++
	}
	return max(1, m.height-reserved)
}

func (m model) completionView() string {
	if m.mode == modeHelp {
		m.config.HintLevel = "minimal"
		return frame(m.renderHelp(), m.width, m.height)
	}
	w, indent := m.width, ""
	if w >= 38 {
		w, indent = min(w-4, 84), "  "
	}
	done := keyHint("Enter", "Finish")
	if m.height < 4 {
		return frame(done+"   ? Help\nnav --help", m.width, m.height)
	}
	header := tourTitle.Render("nav --help")
	if w >= 34 {
		header = columns(tourKey.Render(" nav --help "), tourDone.Render("✓ Tutorial complete"), w)
	}
	rows := []string{header}
	if m.height >= 9 {
		rows = append(rows, "")
	}
	lines := m.keyboardReference(false)
	h := m.referenceHeight()
	start := scrollHelp("", m.helpScroll, len(lines), h)
	for i := start; i < start+h; i++ {
		line := ""
		if i < len(lines) && !(i == start+h-1 && h > 1 && i > 0 && lines[i-1] == "") {
			line = lines[i]
		}
		rows = append(rows, strings.TrimPrefix(line, indent))
	}
	if m.height >= 14 {
		rows = append(rows, "")
	}
	if m.height >= 9 {
		rows = append(rows, dimStyle.Render(strings.Repeat("─", w)))
	}
	links := "nav --help"
	if w >= 16 {
		links = resourceLink("Docs", docsURL) + "  " + resourceLink("GitHub", projectURL)
	}
	if w >= 44 {
		links = columns(links, keyHint("nav --guide", "Replay"), w)
	}
	if w >= 60 {
		done = keyHint("Enter", "Finish and see your folders")
	}
	if w >= 32 {
		done = columns(done, keyHint("↑↓", "More")+"   "+keyHint("?", "Help"), w)
	} else {
		done += "  ?"
	}
	rows = append(rows, links, done)
	return frame(indent+strings.Join(rows, "\n"+indent), m.width, m.height)
}
