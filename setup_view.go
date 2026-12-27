package main

import (
	"fmt"
	"os"
	"strings"

	"github.com/charmbracelet/x/ansi"
)

func (m setupFlowModel) View() string {
	if m.practice != nil {
		return m.practice.View()
	}
	if m.width <= 0 || m.height <= 0 {
		return ""
	}
	boxed := m.width >= 34 && m.height >= 9
	width := min(m.width, 48)
	if boxed {
		width = min(m.width-6, 48)
	}

	path := "~/" + shellRCName()
	step, action, escape := "1 / 3", "Next", "Cancel"
	title := "Connect your shell"
	note := "Let nav change folders in your terminal."
	options := []string{"Automatic   Add nav to " + path, "Manual      Show code to copy"}
	if ansi.StringWidth(options[0])+3 > width {
		options = []string{"Automatic   " + tail(path, width-15), "Manual      Print code"}
	}
	switch m.step {
	case stepShowManual:
		title = "Manual setup"
		note = "After setup, copy the function into " + path
		options = nil
		code := strings.Split(wrapperFor(detectShell()), "\n")
		widest := 0
		for _, line := range code {
			widest = max(widest, ansi.StringWidth(line))
		}
		if widest <= m.width-6 && len(code)+10 <= m.height {
			width = max(width, widest)
			options = code
		}
	case stepNerdFont:
		step, action = "2 / 3", "Save"
		title = "Folder icons"
		note = "See a box? Choose plain text."
		sample := "Projects/"
		if width < 26 {
			sample = "Docs/"
		}
		options = []string{"Nerd Font   " + iconFolder + " " + sample, "Plain text  > " + sample}
	case stepTutorial:
		step, action, escape = "3 / 3", "Select", "Skip"
		title = "Try the tutorial?"
		note = "Run it anytime with nav --guide"
		options = []string{"Yes, show me how", "No, finish setup"}
	}

	heading := tourTitle.Render(title)
	if width >= ansi.StringWidth(title)+11 {
		heading = tourAccent.Render("nav") + "  " + heading
	}
	header := columns(heading, tourSoft.Render(step), width)
	footer := tourAccent.Render("↑↓") + " Choose   " + tourAccent.Render("Enter") + " " + action + "   " + tourSoft.Render("Esc "+escape)
	if width < 37 {
		footer = "↑↓ Enter " + action + " Esc " + escape
	}
	if m.step == stepShowManual {
		footer = tourAccent.Render("Enter") + " Next    " + tourSoft.Render("Esc Cancel")
	} else {
		for i, option := range options {
			if i == m.cursor {
				options[i] = tourKey.Render(padCell(" › "+option, width))
			} else {
				options[i] = tourSoft.Render("   " + option)
			}
		}
	}

	if m.height < 5 || m.width < 25 {
		choice := "Manual"
		if m.step != stepShowManual {
			choice = options[m.cursor]
		}
		lines := []string{choice, "↑↓ Enter " + action, "Esc " + escape}
		if m.step == stepTutorial {
			lines = []string{title, choice, "nav --guide", "Enter OK  Esc Skip"}
		}
		return frame(strings.Join(lines, "\n"), m.width, m.height)
	}

	// Drop blank rows before dropping useful information on a short screen.
	room := m.height
	if boxed {
		room -= 2
	}
	if width < 31 && m.step == stepTutorial {
		note = "Replay with nav --guide"
	}
	noteLines := strings.Split(ansi.Wordwrap(note, width, ""), "\n")
	if len(noteLines)+len(options)+2 > room {
		switch m.step {
		case stepShowManual:
			noteLines = []string{"Copy after setup", tail(path, width)}
			options = nil
		case stepTutorial:
			noteLines = []string{"nav --guide"}
		default:
			noteLines = nil
		}
	}
	rows := []string{header}
	for _, line := range noteLines {
		rows = append(rows, tourSoft.Render(line))
	}
	if len(rows)+len(options)+3 <= room && len(options) > 0 {
		rows = append(rows, "")
	}
	rows = append(rows, options...)
	if len(rows)+2 <= room {
		rows = append(rows, "")
	}
	rows = append(rows, footer)
	if boxed {
		rows = guideBox(rows, width)
		width += 4
	}
	indent := strings.Repeat(" ", (m.width-width)/2)
	top := strings.Repeat("\n", (m.height-len(rows))/2)
	return frame(top+indent+strings.Join(rows, "\n"+indent), m.width, m.height)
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
