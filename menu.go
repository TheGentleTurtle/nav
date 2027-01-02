package main

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/x/ansi"
)

// Headers take up screen space, but never count as selectable commands.
type menuRow struct {
	index int
	title string
}

func (m model) menuRows(count, height int) []menuRow {
	p := m.panel
	grouped := p.kind == palette && m.mode == modeNormal && p.input == "" && height >= 5
	var rows []menuRow
	focus, group, next := 0, 0, 0
	for i := range count {
		if grouped && group < len(browserGroups) && i == next {
			g := browserGroups[group]
			if i > 0 && height >= 10 {
				rows = append(rows, menuRow{index: -1})
			}
			rows = append(rows, menuRow{index: -1, title: g.title})
			group++
			next += len(g.items)
		}
		if i == p.cursor {
			focus = len(rows)
		}
		rows = append(rows, menuRow{index: i})
	}
	start := max(0, min(focus-height/2, len(rows)-height))
	end := min(len(rows), start+height)
	for end > start && rows[end-1].index < 0 {
		end--
	}
	return rows[start:end]
}

func (m model) menuItem(item choice, selected bool, width int) string {
	hint := ""
	if m.panel.kind == palette && width >= 14 {
		hint = commandHint(item.key)
		if alias, ok := m.shortcuts[item.key]; ok && m.mode == modeNormal && alias != item.key {
			hint = ""
		}
	}
	if m.panel.kind == bookmarkList {
		if width >= 24 {
			hint = clip("nav "+item.key, width/2)
		}
		item.label = tail(item.label, width-3-ansi.StringWidth(hint))
	}
	if selected {
		line := columns("› "+item.label, hint, width)
		return tourAccent.Background(cursorBg).Render(line)
	}
	return columns("  "+item.label, tourSoft.Render(hint), width)
}

func (m model) menuView() string {
	p := m.panel
	items := p.choices()
	title, verb := "Commands", "Run"
	bookmarks := p.kind == bookmarkList
	if bookmarks {
		title, verb = "Bookmarks", "cd"
	}
	indent := ""
	if m.width >= 38 {
		indent = "  "
	}
	w := min(84, m.width-2*len(indent))
	var lines []string
	if m.height >= 4 {
		heading := tourTitle.Render(title)
		if w >= 32 {
			heading = tourKey.Render(" nav ") + tourSoft.Render("  /  ") + heading
		}
		if w >= 20 {
			count := fmt.Sprintf("%d / %d", min(p.cursor+1, len(items)), len(items))
			heading = columns(heading, tourSoft.Render(count), w)
		}
		lines = append(lines, heading)
	}
	if m.height >= 10 {
		lines = append(lines, "")
	}
	if m.height >= 2 {
		input := tail(display(p.input), w-3) + tourAccent.Render("▏")
		if p.input == "" {
			input += tourSoft.Render("Search " + strings.ToLower(title) + "…")
		}
		lines = append(lines, tourAccent.Render("› ")+input)
	}
	rule := dimStyle.Render(strings.Repeat("─", w))
	if m.height >= 6 {
		lines = append(lines, rule)
	}
	footer := keyHint("↑↓", "Move") + "    " + keyHint("Enter", verb)
	if bookmarks {
		footer = keyHint("Enter", "cd") + "   " + keyHint("→", "Open")
		if w >= 44 && m.guide == nil {
			footer += "   " + keyHint("Ctrl+R", "Rename")
		}
		if w >= 61 && m.guide == nil {
			footer += "   " + keyHint("Ctrl+D", "Remove")
		}
		if w >= 74 && m.guide == nil {
			footer = keyHint("Enter", "cd") + "  " + keyHint("Shift+Enter / →", "Open") + "  " + keyHint("Ctrl+R", "Rename") + "  " + keyHint("Ctrl+D", "Remove")
		}
	}
	if w < 31 && !bookmarks {
		footer = tourAccent.Render("↑↓  Enter")
	}
	footer = columns(footer, keyHint("Esc", "Close"), w)
	if m.err != "" {
		footer = searchInput.Render("! " + display(m.err))
	}
	end := m.height
	if m.height >= 3 {
		end--
	}
	if m.height >= 8 {
		end--
	}
	rows := m.menuRows(len(items), end-len(lines))
	for _, row := range rows {
		if row.index < 0 {
			lines = append(lines, tourSoft.Bold(true).Render(row.title))
		} else {
			lines = append(lines, m.menuItem(items[row.index], row.index == p.cursor, w))
		}
	}
	if len(items) == 0 {
		empty := "No matches · Ctrl+U clears the search"
		if bookmarks && len(p.marks) == 0 {
			empty = "No bookmarks yet · Esc then m to save"
		}
		lines = append(lines, emptyStyle.Render(empty))
	}
	for len(lines) < end {
		lines = append(lines, "")
	}
	if m.height >= 8 {
		lines = append(lines, rule)
	}
	if m.height >= 3 {
		lines = append(lines, footer)
	}
	for i, line := range lines {
		if line != "" {
			lines[i] = indent + clip(line, w)
		}
	}
	return frame(strings.Join(lines, "\n"), m.width, m.height)
}
