package main

import (
	"fmt"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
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

func (m model) helpSections() []helpSection {
	newKey, renameKey := "n", "N (Shift+n)"
	if key := m.shortcuts["n"]; key != "" && key != "n" {
		newKey = ":new folder"
	}
	if key := m.shortcuts["N"]; key != "" && key != "N" {
		renameKey = ":rename"
	}
	return []helpSection{
		{"Commands & bookmarks", []helpEntry{
			{":", "Find and run a command"},
			{newKey, "Create a folder here"},
			{renameKey, "Rename selected file or folder"},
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
		{"Naming", []helpEntry{
			{"type", "Replace the selected name, keeping the file extension"},
			{"← / →", "Edit the existing name"},
			{"Ctrl+A", "Select the entire name, including the extension"},
			{"Ctrl+U", "Clear the name"},
			{"Enter / Esc", "Save / cancel"},
		}},
		{"Actions", []helpEntry{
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

func (m model) renderedHelpLines() []string {
	linkStyle := tourAccent.Underline(true).Bold(false)

	var lines []string
	lines = append(lines, "  "+tourKey.Render(" nav ")+tourSoft.Render("  /  ")+tourTitle.Render("Keyboard help")+tourSoft.Render("    v"+version))
	lines = append(lines, "")
	for _, sec := range m.helpSections() {
		lines = append(lines, "  "+tourSoft.Bold(true).Render(sec.title))
		for _, e := range sec.entries {
			keyW := 15
			k := e.key
			k += strings.Repeat(" ", max(0, keyW-ansi.StringWidth(k)))
			lines = append(lines, "    "+tourAccent.Render(k)+"  "+e.desc)
		}
		lines = append(lines, "")
	}
	lines = append(lines, "  "+tourSoft.Render("Website  ")+linkStyle.Render("https://getnav.dev"))
	lines = append(lines, "  "+tourSoft.Render("Docs     ")+linkStyle.Render(docsURL))
	lines = append(lines, "  "+tourSoft.Render("GitHub   ")+linkStyle.Render(projectURL))
	lines = append(lines, "  "+tourSoft.Render("Issues   ")+linkStyle.Render(projectURL+"/issues"))
	lines = append(lines, "")
	lines = append(lines, "  "+tourSoft.Render("Settings file: ~/.config/nav/config.json"))
	lines = append(lines, "  "+tourSoft.Render("License: CC BY-NC 4.0"))
	lines = append(lines, "")
	return lines
}

func (m model) updateHelp(key string) (tea.Model, tea.Cmd) {
	switch key {
	case "esc", "q", "?":
		m.mode = m.helpFrom
		return m, nil
	case "pgdown":
		m.helpScroll = min(max(0, len(m.renderedHelpLines())-max(1, m.height-2)), m.helpScroll+max(1, m.height-2))
	case "pgup":
		m.helpScroll = max(0, m.helpScroll-max(1, m.height-2))
	case "k", "up":
		if m.helpScroll > 0 {
			m.helpScroll--
		}
	case "j", "down":
		lines := m.renderedHelpLines()
		vh := max(1, m.height-2)
		if m.helpScroll < len(lines)-vh {
			m.helpScroll++
		}
	case "g":
		m.helpScroll = 0
	case "G":
		lines := m.renderedHelpLines()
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
	lines := m.renderedHelpLines()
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
	controls := m.hint("", keyHint("↑↓", "Scroll"), keyHint("↑↓", "Scroll")+"    "+keyHint("g", "Top")+"    "+keyHint("G", "Bottom"))
	if len(lines) > vh {
		controls += tourSoft.Render(fmt.Sprintf("   %d / %d", m.helpScroll+1, len(lines)-vh+1))
	}
	b.WriteString("  " + columns(controls, keyHint("Esc", "Back"), min(84, m.width-4)))
	return b.String()
}

// --- Settings ---
