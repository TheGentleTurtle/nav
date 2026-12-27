package main

import (
	"strings"

	"github.com/charmbracelet/x/ansi"
)

// Static targets only. Show a readable URL as well as a terminal hyperlink
// whenever there is room. Fit the text before adding the link delimiters.
func resourceLink(label, url string, width int) string {
	text := url
	if 16+len(text) > width {
		text = strings.TrimPrefix(url, "https://")
	}
	if 16+len(text) > width {
		return ansi.SetHyperlink(url) + tourAccent.Underline(true).Render(clip(label+" ↗", width)) + ansi.ResetHyperlink()
	}
	return tourSoft.Render(padCell(label, 16)) + ansi.SetHyperlink(url) +
		tourAccent.Underline(true).Render(text) + ansi.ResetHyperlink()
}

func (m model) completionView(g *guideState) string {
	if m.mode == modeHelp {
		m.config.HintLevel = "minimal"
		return frame(m.renderHelp(), m.width, m.height)
	}
	width := min(84, m.width)
	indent := ""
	if m.width >= 38 {
		indent, width = "  ", min(84, m.width-4)
	}
	help := instruction{"?", "Open help in nav"}.render(width)
	if width >= 46 {
		help = padCell(tourKey.Render(" ? "), 16) + tourTitle.Render("Open help while browsing")
	}
	done := "Finish"
	if !g.standalone {
		done = "Return to folders"
	}
	footer := keyHint("Enter", done)
	if width >= 44 {
		footer = columns(footer, keyHint("Esc", "Exit"), width)
	}
	if m.height < 5 {
		return frame(strings.Join([]string{help, footer, "nav --help", "nav --guide"}, "\n"), m.width, m.height)
	}

	rows := []string{tourDone.Render("✓ Tutorial complete")}
	if m.height >= 12 {
		end := int(routeComplete)
		rows = []string{"", flowHeading("Tutorial complete", end, end, width), ""}
		if width >= 48 {
			rows = append(rows, tourDone.Render("✓ You found Home.")+"  "+tourSoft.Render("In nav, Enter runs cd."), "")
		}
	}
	rows = append(rows, help)
	if m.height >= 8 {
		if width >= 42 {
			rows = append(rows,
				tourTitle.Render(" nav --help     ")+tourSoft.Render("Show help in your shell"),
				tourTitle.Render(" nav --guide    ")+tourSoft.Render("Replay the tutorial"))
		} else {
			rows = append(rows, "nav --help", "nav --guide")
		}
	}
	if m.height >= 10 {
		rows = append(rows, "")
	}
	if width < 51 {
		space := min(4, max(1, width-14))
		room := max(0, (width-space)/2)
		rows = append(rows, resourceLink("Docs", docsURL, room)+strings.Repeat(" ", space)+resourceLink("GitHub", projectURL, room))
	} else {
		rows = append(rows, resourceLink("Documentation", docsURL, width), resourceLink("GitHub", projectURL, width))
	}
	if len(rows)+3 <= m.height {
		rows = append(rows, "", tourSoft.Render(strings.Repeat("─", width)))
	}
	rows = append(rows, footer)
	return frame(indent+strings.Join(rows, "\n"+indent), m.width, m.height)
}
