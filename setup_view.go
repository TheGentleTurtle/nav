package main

import (
	"fmt"
	"os"
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
)

func (m setupFlowModel) View() string {
	if m.practice != nil {
		return m.practice.View()
	}
	if m.width <= 0 || m.height <= 0 {
		return ""
	}
	indent := ""
	if m.width >= 34 {
		indent = "  "
	}
	width := m.width - len(indent)
	path := "~/" + shellRCName()
	step, title, action, escape := "1 / 3", "Shell setup", "Next", "Cancel"
	var sample, choices, note []string
	option := func(i int, label, detail string) string {
		prefix, style := "  ", tourTitle
		if i == m.cursor {
			prefix, style = "› ", tourKey
		}
		line := tourAccent.Render(prefix) + style.Render(" "+label+" ")
		if detail != "" {
			line += strings.Repeat(" ", max(1, 16-ansi.StringWidth(line))) + tourSoft.Render(detail)
		}
		return line
	}
	switch m.step {
	case stepWrapper:
		detail := "Add nav to " + path
		if len(detail)+16 > width {
			detail = tail(path, width-16)
		}
		choices = []string{option(0, "Automatic", detail), option(1, "Manual", "Show code")}
	case stepShowManual:
		title = "Manual setup"
		sample = []string{tourSoft.Render("Copy after setup to"), tourTitle.Render(tail(path, width))}
		wrapper := wrapperFor(detectShell())
		code := strings.Split(wrapper, "\n")
		if len(code)+8 <= m.height && lipgloss.Width(wrapper) <= width {
			choices = append([]string{""}, code...)
		}
	case stepNerdFont:
		step, title, action = "2 / 3", "Icons", "Save"
		sample = iconSample(width, m.height)
		icons, plain := "See icons? Either works.", "See a box? Choose this."
		if width < 40 {
			icons, plain = "Icons? Either", "Box? This one"
		}
		if width < 29 {
			icons, plain = "Icons? OK", "Box? Here"
		}
		choices = []string{option(0, "Nerd Font", icons), option(1, "Plain text", plain)}
	case stepTutorial:
		step, title, action, escape = "3 / 3", "Try the tutorial?", "Select", "Skip"
		choices = []string{option(0, "Yes", ""), option(1, "No", "")}
		note = []string{tourSoft.Render("Replay   ") + tourAccent.Render("nav --guide")}
	}

	heading := tourTitle.Render(title)
	if width >= len(title)+15 {
		heading = tourAccent.Render("nav") + "   " + heading
	}
	if width >= ansi.StringWidth(heading)+8 {
		heading += tourSoft.Render("   " + step)
	}
	controls := tourAccent.Render("Enter") + " " + action + "   " + tourSoft.Render("Esc "+escape)
	if m.step != stepShowManual {
		controls = tourAccent.Render("↑↓") + " Choose   " + controls
	}
	if ansi.StringWidth(controls) > width {
		controls = "↑↓ Enter " + action + " Esc " + escape
	}
	if ansi.StringWidth(controls) > width {
		controls = "↑↓ Enter  Esc " + escape
	}
	rows := []string{heading}
	room := m.height - (2 + len(sample) + len(choices) + len(note))
	if room < 0 {
		rows = nil
	}
	if room >= 3 {
		rows = append([]string{""}, rows...)
	}
	if room >= 1 {
		rows = append(rows, "")
	}
	rows = append(rows, sample...)
	rows = append(rows, choices...)
	if room >= 2 {
		rows = append(rows, "")
	}
	rows = append(rows, note...)
	if room >= 4 && len(note) > 0 {
		rows = append(rows, "")
	}
	rows = append(rows, controls)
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
	if m.manual {
		fmt.Fprintln(os.Stderr, "  Copy this function into "+display(detectShellRC())+"\n")
		fmt.Fprintln(os.Stderr, wrapperFor(detectShell()))
		fmt.Fprintln(os.Stderr)
	} else {
		fmt.Fprintln(os.Stderr, "  "+m.wrapperMsg)
	}
	fmt.Fprintln(os.Stderr, "  Open a new terminal and run "+tourAccent.Render("nav")+".")
	fmt.Fprintln(os.Stderr, "\n  "+tourAccent.Render("nav --guide")+"  Tutorial    "+tourSoft.Render("nav --uninstall")+"  Remove nav")
	fmt.Fprintln(os.Stderr)
}
