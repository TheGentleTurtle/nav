package main

import (
	"fmt"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
)

const (
	projectURL = "https://github.com/TheGentleTurtle/nav"
	docsURL    = projectURL + "#keys"
)

type helpEntry struct {
	key  string
	desc string
}

type helpSection struct {
	title   string
	entries []helpEntry
}

func helpSections() []helpSection {
	return []helpSection{
		{"Commands & bookmarks", []helpEntry{
			{":", "Find and run a command"},
			{"p", "Toggle preview (72+ columns)"},
			{"m + letter", "Save current folder"},
			{"M", "Name current folder for nav NAME"},
			{"' + letter", "Jump to saved folder"},
			{"b", "Browse bookmarks · Ctrl+D removes"},
		}},
		{"From your shell", []helpEntry{
			{"nav --guide", "Replay the folder tutorial"},
			{"nav --setup", "Set up your shell and icons"},
			{"nav --uninstall", "Remove exact wrappers and nav · add --dry-run to preview"},
			{"nav --help", "Show all shell options"},
		}},
		{"Navigation", []helpEntry{
			{"↑ ↓", "Move up or down one row (wraps)"},
			{"→ / ←", "Enter folder / go to parent"},
			{"Vim keys", "h = ←   j = ↓   k = ↑   l = →"},
			{"g / G", "Top / bottom"},
			{"PgUp/PgDn", "Move one page"},
			{"Shift+↑/↓", "Move ten rows (K up, J down)"},
			{"r", "Refresh directory"},
			{"Ctrl+C", "Quit from any screen"},
			{"~", "Jump to home directory"},
		}},
		{"Action", []helpEntry{
			{"enter", "cd — folder = into; file = current dir"},
			{"space", "cd into current directory (ignore cursor)"},
			{"o", "Open in default app"},
			{"R", "Reveal in Finder"},
			{"t", "Show file tree (interactive view)"},
			{"c", "Copy path to clipboard"},
		}},
		{"View", []helpEntry{
			{"/", "Fuzzy search"},
			{"s", "Cycle sort: name -> modified -> size"},
			{".", "Toggle hidden files"},
		}},
		{"System", []helpEntry{
			{",", "Open settings"},
			{"?", "Open this help"},
			{"q", "Quit"},
		}},
		{"Tree mode", []helpEntry{
			{"↑↓ or k/j", "Scroll one line"},
			{"g / G", "Top / bottom"},
			{"←→", "Decrease/increase depth (0 → ∞ → 0)"},
			{"f", "Toggle files vs folders only"},
			{".", "Toggle hidden files"},
			{"i", "Toggle skip ignored (node_modules, .git, ...)"},
			{"m", "Toggle format: ASCII / Markdown"},
			{"r", "Refresh tree from disk"},
			{"c", "Copy tree to clipboard"},
			{"S", "Save tree to file (.txt or .md)"},
			{"esc / q", "Back to file list"},
		}},
		{"Search mode", []helpEntry{
			{"type", "Fuzzy filter files by name"},
			{"↑↓", "Move cursor in results"},
			{"→ / ←", "Enter folder / go back"},
			{"/", "Accept results, browse them"},
			{"enter", "cd into selection"},
			{"esc", "Clear filter"},
		}},
		{"Settings mode", []helpEntry{
			{"↑↓ or k/j", "Move cursor"},
			{"space / enter", "Toggle bool / cycle enum"},
			{"←→", "Cycle enum value"},
			{"S", "Save and exit"},
			{"esc", "Cancel without saving"},
		}},
	}
}

func renderedHelpLines() []string {
	titleStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("12")).Bold(true)
	sectionStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("11")).Bold(true)
	keyStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("14")).Bold(true)
	descStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("252"))
	linkStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("14")).Underline(true)
	subStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("242"))

	var lines []string
	lines = append(lines, "")
	lines = append(lines, "  "+titleStyle.Render("nav v"+version+" — terminal directory navigator"))
	lines = append(lines, "  "+linkStyle.Render("https://getnav.dev"))
	lines = append(lines, "  "+subStyle.Render("Docs    ")+linkStyle.Render(docsURL))
	lines = append(lines, "  "+subStyle.Render("GitHub  ")+linkStyle.Render(projectURL))
	lines = append(lines, "  "+subStyle.Render("Issues  ")+linkStyle.Render(projectURL+"/issues"))
	lines = append(lines, "")
	for _, sec := range helpSections() {
		lines = append(lines, "  "+sectionStyle.Render(sec.title))
		for _, e := range sec.entries {
			keyW := 15
			k := e.key
			k += strings.Repeat(" ", max(0, keyW-ansi.StringWidth(k)))
			lines = append(lines, "    "+keyStyle.Render(k)+"  "+descStyle.Render(e.desc))
		}
		lines = append(lines, "")
	}
	lines = append(lines, "  "+subStyle.Render("Settings file: ~/.config/nav/config.json"))
	lines = append(lines, "  "+subStyle.Render("License: CC BY-NC 4.0"))
	lines = append(lines, "")
	return lines
}

func (m model) updateHelp(key string) (tea.Model, tea.Cmd) {
	switch key {
	case "esc", "q", "?":
		m.mode = m.helpFrom
		return m, nil
	case "pgdown":
		m.helpScroll = min(max(0, len(renderedHelpLines())-max(1, m.height-2)), m.helpScroll+max(1, m.height-2))
	case "pgup":
		m.helpScroll = max(0, m.helpScroll-max(1, m.height-2))
	case "k", "up":
		if m.helpScroll > 0 {
			m.helpScroll--
		}
	case "j", "down":
		lines := renderedHelpLines()
		vh := max(1, m.height-2)
		if m.helpScroll < len(lines)-vh {
			m.helpScroll++
		}
	case "g":
		m.helpScroll = 0
	case "G":
		lines := renderedHelpLines()
		vh := max(1, m.height-2)
		max := len(lines) - vh
		if max < 0 {
			max = 0
		}
		m.helpScroll = max
	}
	return m, nil
}

func (m model) renderHelp() string {
	var b strings.Builder
	lines := renderedHelpLines()
	vh := max(1, m.height-2)
	if vh < 1 {
		vh = 1
	}
	end := m.helpScroll + vh
	if end > len(lines) {
		end = len(lines)
	}
	for i := m.helpScroll; i < end; i++ {
		b.WriteString(lines[i] + "\n")
	}
	for i := end - m.helpScroll; i < vh; i++ {
		b.WriteString("\n")
	}
	scrollCount := ""
	if len(lines) > vh {
		scrollCount = fmt.Sprintf("   %d/%d", m.helpScroll+1, len(lines)-vh+1)
	}
	hint := m.hint(
		"  esc back"+scrollCount,
		"  ↑↓ scroll | esc back"+scrollCount,
		"  ↑↓ scroll | g top | G bottom | esc/q/? back"+scrollCount,
	)
	b.WriteString(dimStyle.Render(hint))
	return b.String()
}

// --- Settings ---
