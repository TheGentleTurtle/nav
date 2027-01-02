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
		{"Getting around", []helpEntry{
			{"↑ ↓", "Move the highlight"},
			{"→ / ←", "Open a folder / go back"},
			{"Enter", "Choose the highlighted folder"},
			{"Space", "Choose the current folder"},
			{"/", "Search this folder"},
			{"q", "Quit without changing folders"},
		}},
		{"Commands & bookmarks", []helpEntry{
			{":", "Find and run a command"},
			{newKey, "Create a folder here"},
			{renameKey, "Rename the selected file or folder"},
			{"p", "Toggle preview (72+ columns)"},
			{"m", "Save the highlighted folder"},
			{"b", "Browse bookmarks · ★ marks a saved folder"},
			{"?", "Open help while browsing"},
		}},
		{"From your shell", []helpEntry{
			{"nav --guide", "Replay the folder tutorial"},
			{"nav --uninstall", "Remove nav · add --dry-run to preview"},
			{"nav --setup", "Set up your shell and icons"},
			{"nav NAME", "Jump to a saved folder"},
			{"nav --help", "Show all shell options"},
		}},
		{"Bookmarks", []helpEntry{
			{"M", "Name a bookmark or relink an existing one"},
			{"b", "Browse saved names and paths"},
			{"Enter", "Change your shell directory and quit"},
			{"Shift+Enter / →", "Open the folder inside nav"},
			{"Ctrl+R", "Rename a bookmark without moving the folder"},
			{"Ctrl+D", "Remove a bookmark after confirmation"},
		}},
		{"Navigation", []helpEntry{
			{"Vim keys", "h = ←   j = ↓   k = ↑   l = →"},
			{"g / G", "Top / bottom"},
			{"PgUp/PgDn", "Move one page"},
			{"Shift+↑/↓", "Move ten rows (K up, J down)"},
			{"r", "Refresh directory"},
			{"Ctrl+C", "Quit from any screen"},
			{"~", "Jump to home directory"},
		}},
		{"Naming", []helpEntry{
			{"⌘Z / Ctrl+Z", "Undo rename here · or type :undo"},
			{"type", "Replace the selected name, keeping the file extension"},
			{"← / →", "Edit the existing name"},
			{"Ctrl+A", "Select the entire name, including the extension"},
			{"Ctrl+U", "Clear the name"},
			{"Enter / Esc", "Save / cancel"},
		}},
		{"Actions", []helpEntry{
			{"Enter on file", "Choose its folder or open with Smart Enter"},
			{"o", "Open in default app"},
			{"R", "Reveal in Finder"},
			{"t", "Show file tree (interactive view)"},
			{"c", "Copy path to clipboard"},
		}},
		{"View", []helpEntry{
			{"s", "Cycle sort: name -> modified -> size"},
			{".", "Toggle hidden files"},
		}},
		{"System", []helpEntry{
			{",", "Open settings"},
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
			{"/ or Tab", "Keep results and browse"},
			{"⌫ / Ctrl+U", "Delete character / clear search"},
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

// One keyboard reference for --help, the in-app page and the guide.
func (m model) keyboardReference(plain bool) []string {
	var rows []string
	for _, section := range m.helpSections() {
		title := section.title
		if !plain {
			title = "  " + tourSoft.Bold(true).Render(title)
		}
		rows = append(rows, title)
		for _, e := range section.entries {
			key := padCell(e.key, 16)
			if !plain {
				// Narrow terminals have little room after the key column.
				// Wrap the description instead of dropping the actual action.
				if m.width < 60 {
					line := tourAccent.Render(e.key) + "  " + e.desc
					rows = append(rows, strings.Split(ansi.Wrap(line, max(1, m.width-4), ""), "\n")...)
					continue
				}
				key = tourAccent.Render(key)
			}
			desc := e.desc
			if !plain && m.width < 80 {
				desc = strings.ReplaceAll(ansi.Wrap(desc, m.width-24, ""), "\n", "\n"+strings.Repeat(" ", 22))
			}
			rows = append(rows, strings.Split("    "+key+"  "+desc, "\n")...)
		}
		rows = append(rows, "")
	}
	return rows
}

func (m model) renderedHelpLines() []string {
	linkStyle := tourAccent.Underline(true).Bold(false)

	var lines []string
	lines = append(lines, "  "+tourKey.Render(" nav ")+tourSoft.Render("  /  ")+tourTitle.Render("Keyboard help")+tourSoft.Render("    v"+version))
	lines = append(lines, "")
	lines = append(lines, m.keyboardReference(false)...)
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

func scrollHelp(key string, offset, count, height int) int {
	last := max(0, count-height)
	switch key {
	case "pgdown":
		offset += height
	case "pgup":
		offset -= height
	case "up", "k":
		offset--
	case "down", "j":
		offset++
	case "g", "home":
		offset = 0
	case "G", "end":
		offset = last
	}
	return min(last, max(0, offset))
}

func (m model) updateHelp(key string) (tea.Model, tea.Cmd) {
	if key == "esc" || key == "q" || key == "?" {
		m.mode = m.helpFrom
		return m, nil
	}
	m.helpScroll = scrollHelp(key, m.helpScroll, len(m.renderedHelpLines()), max(1, m.height-2))
	return m, nil
}

func (m model) renderHelp() string {
	var b strings.Builder
	lines := m.renderedHelpLines()
	vh := max(1, m.height-2)
	m.helpScroll = scrollHelp("", m.helpScroll, len(lines), vh)
	end := min(m.helpScroll+vh, len(lines))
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
