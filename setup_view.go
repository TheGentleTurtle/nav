package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
)

// Keep the title, progress and controls aligned across pages. Allow enough
// space for the full shell function in a wide terminal.
func (m setupFlowModel) layout() (indent string, width int) {
	if m.width >= 38 {
		indent = "  "
	}
	limit := 60
	if m.step == stepShowManual {
		limit = 84
	}
	return indent, max(1, min(limit, m.width-2*len(indent)))
}

func (m setupFlowModel) header(width int) string {
	name := [...]string{"Shell setup", "Manual setup", "Folder icons", "Quick tour"}[m.step]
	number := [...]int{1, 1, 2, 3}[m.step]
	return flowHeading(name, number, 3, width)
}

// Use the same heading and progress indicator throughout setup and practice.
func flowHeading(name string, number, total, width int) string {
	title := tourTitle.Render(name)
	if width >= ansi.StringWidth(name)+17 {
		title = tourKey.Render(" nav ") + tourSoft.Render("  /  ") + title
	}
	counter := tourSoft.Render(fmt.Sprintf("%d / %d", number, total))
	size := 3
	if total > 3 {
		size = 2
	}
	if width >= ansi.StringWidth(title)+total*(size+1)+12 {
		var meter []string
		for n := 1; n <= total; n++ {
			segment := tourSoft.Render(strings.Repeat("─", size))
			if n <= number {
				segment = tourAccent.Render(strings.Repeat("━", size))
			}
			meter = append(meter, segment)
		}
		counter = strings.Join(meter, " ") + "  " + counter
	}
	if width < ansi.StringWidth(title)+7 {
		return title
	}
	return columns(title, counter, width)
}

func keyHint(key, action string) string {
	return tourAccent.Render(key) + " " + tourSoft.Render(action)
}

func (m setupFlowModel) controls(width int) string {
	enter, esc := "Continue", "Cancel"
	switch m.step {
	case stepShowManual:
		enter = "Next"
	case stepNerdFont:
		enter = "Save"
	case stepTutorial:
		enter, esc = "Select", "Skip"
	}
	left := keyHint("↑↓", "Choose") + "     " + keyHint("Enter", enter)
	if m.step == stepShowManual {
		left = keyHint("Enter", enter)
	}
	right := keyHint("Esc", esc)
	if ansi.StringWidth(left+right)+3 > width {
		left = "↑↓  " + keyHint("Enter", enter)
	}
	if ansi.StringWidth(left+right)+1 > width {
		left = "↑↓  " + tourAccent.Render("Enter")
		if m.step == stepShowManual {
			left = tourAccent.Render("Enter")
		}
	}
	return columns(left, right, width)
}

// A short visual example and two choices. Keep the active row obvious
// on terminals with limited color support or no icon font.
func (m setupFlowModel) option(index, width int, label, detail string) string {
	mark := "  "
	if index == m.cursor {
		mark = "› "
	}
	if detail != "" {
		col := min(20, max(len(label)+1, width-ansi.StringWidth(detail)-3))
		if width >= col+3+ansi.StringWidth(detail) {
			label = padCell(label, col) + detail
		}
	}
	if index == m.cursor {
		return tourAccent.Background(cursorBg).Render(padCell(mark+label, width))
	}
	return tourSoft.Render(mark + label)
}

func (m setupFlowModel) choices(width int) []string {
	var sample []string
	var first, second string
	roomy := width >= 42 && m.height >= 12
	switch m.step {
	case stepWrapper:
		path := "~/" + shellRCName()
		if roomy {
			sample = []string{
				tourTitle.Render("Enter changes folders in your shell."),
				"",
				"  " + tourAccent.Render("Projects/") + "   " + tourKey.Render(" Enter ") + tourSoft.Render("  →  ") + tourTitle.Render("cd ~/Projects"),
			}
		}
		if roomy && width >= len(path)+31 {
			first = m.option(0, width, "Automatic", "Add a function to "+path)
			second = m.option(1, width, "Manual", "Copy the function yourself")
		} else {
			sample = append(sample, tourSoft.Render(tail(path, width)))
			first = m.option(0, width, "Let nav edit this file", "")
			second = m.option(1, width, "Copy the code myself", "")
		}
	case stepNerdFont:
		sample = iconSample(width, m.height)
		icons, plain := "I see icons", "I see boxes or prefer text"
		if width < 42 {
			icons, plain = "Icons", "Boxes"
		}
		first = m.option(0, width, "Nerd Font", icons)
		second = m.option(1, width, "Plain text", plain)
	case stepTutorial:
		if roomy {
			sample = []string{tourTitle.Render("Try nav in a practice folder."), "",
				"  " + keyHint("↑↓", "Move") + "    " + keyHint("→", "Open") + "    " + keyHint("/", "Search")}
		}
		first = m.option(0, width, "Start tutorial", "9 steps · no changes")
		const skip, replay = "Skip for now", "Replay with nav --guide"
		second = m.option(1, width, skip, replay)
		if width < len(skip)+len(replay)+4 {
			sample = append(sample, tourSoft.Render("Replay   ")+tourAccent.Render("nav --guide"))
		}
	}
	if m.height >= 14 {
		// Anchor both choices to the same rows across all three steps.
		for len(sample) < 5 {
			sample = append(sample, "")
		}
	} else if m.height >= 9 && len(sample) < 5 {
		sample = append(sample, "")
	}
	return append(sample, first, second)
}

// Reserve rows for the title, destination, actions and footer before fitting
// code. The command stays separate from the keys even when it needs to scroll.
func (m setupFlowModel) codePage() (lines []string, visible int) {
	_, width := m.layout()
	for _, line := range strings.Split(wrapperFor(detectShell()), "\n") {
		wrapped := ansi.Wrap(line, max(1, width-2), "")
		for i, part := range strings.Split(wrapped, "\n") {
			prefix := "  "
			if i > 0 {
				if ansi.StringWidth(part)+6 <= width {
					prefix = tourSoft.Render("    ↳ ")
				} else {
					prefix = tourSoft.Render("↳ ")
				}
			}
			if strings.HasPrefix(line, "#") {
				part = tourSoft.Render(part)
			}
			lines = append(lines, prefix+part)
		}
	}
	return lines, min(len(lines), max(0, m.height-9))
}

func (m *setupFlowModel) scrollCode(delta int) {
	lines, visible := m.codePage()
	m.codeOffset = max(0, min(m.codeOffset+delta, len(lines)-visible))
}

func (m setupFlowModel) manualRows(width int) []string {
	path := "~/" + shellRCName()
	destination := "Paste the function into " + path + " and save."
	if len(destination) > width {
		destination = tail(path, width)
	}
	rows := []string{tourTitle.Render(destination)}
	code, visible := m.codePage()
	if visible > 0 {
		offset := min(m.codeOffset, len(code)-visible)
		rows = append(rows, "")
		rows = append(rows, code[offset:offset+visible]...)
		rows = append(rows, "")
	}
	actions := keyHint("C", "Copy code") + "    " + keyHint("O", "Open "+filepath.Base(path))
	if ansi.StringWidth(actions) > width {
		actions = keyHint("C", "Copy") + "  " + keyHint("O", "Open")
	}
	if visible > 0 && visible < len(code) {
		if ansi.StringWidth(actions)+13 > width {
			actions = keyHint("C", "Copy") + "  " + keyHint("O", "Open")
		}
		actions += "   " + keyHint("↑↓", "Scroll")
	}
	if m.notice != "" {
		notice := tourDone.Render(m.notice)
		if m.noticeFailed {
			notice = tourTitle.Render(m.notice)
		}
		if ansi.StringWidth(actions+notice)+2 <= width {
			actions = columns(actions, notice, width)
		} else {
			return append(rows, actions, notice)
		}
	}
	return append(rows, actions)
}

func (m setupFlowModel) View() string {
	if m.practice != nil {
		return m.practice.View()
	}
	if m.width <= 0 || m.height <= 0 {
		return ""
	}
	indent, width := m.layout()
	var body []string
	if m.step == stepShowManual {
		body = m.manualRows(width)
	} else {
		body = m.choices(width)
	}
	// Give up decoration before hiding a choice or a key.
	room := m.height - len(body) - 2
	var rows []string
	if room >= 4 {
		rows = append(rows, "")
	}
	if room >= 0 {
		rows = append(rows, m.header(width))
	}
	if room >= 2 {
		rows = append(rows, "")
	}
	rows = append(rows, body...)
	if room >= 1 {
		rows = append(rows, "")
	}
	if room >= 3 {
		if m.step != stepShowManual && m.height >= 14 {
			for len(rows) < 12 {
				rows = append(rows, "")
			}
		}
		rows = append(rows, tourSoft.Render(strings.Repeat("─", width)))
	}
	rows = append(rows, m.controls(width))
	return frame(indent+strings.Join(rows, "\n"+indent), m.width, m.height)
}

// Test the same private-use characters the browser draws. Terminals without
// OSC 66 keep the normal-size samples. Paint the enlarged glyphs last so the
// renderer has already cleared each of the four rows they occupy.
func iconSample(width, height int) []string {
	strip := tourAccent.Background(lipgloss.Color("23")).Foreground(lipgloss.Color("159"))
	if width < 26 || height < 12 {
		return []string{strip.Render("  " + iconFolder + "    " + iconFile + "    " + iconGit + "  ")}
	}
	var small, large strings.Builder
	for _, icon := range []string{iconFolder, iconFile, iconGit} {
		small.WriteString("   " + icon + "    ")
		large.WriteString("\x1b]66;s=4:w=2;" + icon + "\x1b\\")
	}
	padding := strip.Render(strings.Repeat(" ", 24))
	return []string{padding, strip.Render(small.String()), padding, "",
		strip.Render("\x1b[4A" + large.String() + "\x1b[4B\x1b[1G")}
}

func (m setupFlowModel) printSummary() {
	fmt.Fprintln(os.Stderr, "\n  "+tourDone.Render("✓ nav setup saved"))
	if m.manual && m.copied {
		fmt.Fprintln(os.Stderr, "  Make sure the function is saved in "+display(detectShellRC())+".")
	} else if m.manual {
		fmt.Fprintln(os.Stderr, "  Copy this function into "+display(detectShellRC())+"\n")
		fmt.Fprintln(os.Stderr, wrapperFor(detectShell()))
		fmt.Fprintln(os.Stderr)
	} else {
		fmt.Fprintln(os.Stderr, "  "+m.wrapperMsg)
	}
	fmt.Fprintln(os.Stderr, "  Run "+tourAccent.Render("nav")+" in a new terminal.")
	fmt.Fprintln(os.Stderr, "  "+tourAccent.Render("nav --help")+"  Shortcuts    "+tourSoft.Render("nav --guide")+"  Replay")
	fmt.Fprintln(os.Stderr)
}
