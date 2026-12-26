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
	width := min(m.width, 56)
	if boxed {
		width = min(m.width-6, 56)
	}

	step, action := "1 / 2", "Next"
	title := "Connect your shell"
	desc := "Press Enter in nav to change folders in your terminal."
	path := "~/" + shellRCName()
	note := "Nothing changes until you save."
	var options []string
	labels := []string{"Automatic", "Manual"}
	details := []string{"Add nav to " + path, "Print the function to copy yourself"}
	if width-15 < ansi.StringWidth(details[0]) {
		details[0] = path
	}
	if width-15 < ansi.StringWidth(details[1]) {
		details[1] = "Print code"
	}
	switch m.step {
	case stepShowManual:
		title = "Add the function yourself"
		desc = "After practice, copy the printed function into " + path + "."
		note = "nav will leave your shell file untouched."
		labels = nil
		code := strings.Split(wrapperFor(detectShell()), "\n")
		widest := 0
		for _, line := range code {
			widest = max(widest, ansi.StringWidth(line))
		}
		if widest <= m.width-6 && len(code)+12 <= m.height {
			width = max(width, widest)
			options = code
		}
	case stepNerdFont:
		step, action = "2 / 2", "Save"
		title = "Choose how files look"
		desc = "If the icons look like boxes, choose plain text."
		labels = []string{"Nerd Font", "Plain text"}
		details = []string{iconFolder + " Projects/", "> Projects/"}
		if width >= 42 {
			details[0] += "    " + iconFile + " notes.txt"
			details[1] += "      notes.txt"
		}
		note = "Practice opens after you save. Press Esc there to skip."
	}
	if m.height < 5 || m.width < 25 {
		selected := "Manual"
		if len(labels) > 0 {
			selected = labels[m.cursor]
		}
		return frame("› "+selected+"\n↑↓  Enter "+action+"\nEsc Cancel", m.width, m.height)
	}

	header := tourKey.Render(" nav ") + tourAccent.Render("  Setup")
	footer := tourAccent.Render("↑↓") + " Choose    " + tourAccent.Render("Enter") + " " + action + "    " + tourSoft.Render("Esc Cancel")
	if width < 37 {
		footer = "↑↓ Enter " + action + " Esc Cancel"
	}
	if m.step == stepShowManual {
		footer = tourAccent.Render("Enter") + " Next    " + tourSoft.Render("Esc Cancel")
	}
	heading := columns(header, tourSoft.Render(step), width)
	progress := tourAccent.Render(strings.Repeat("━", width))
	if m.step != stepNerdFont {
		progress = tourAccent.Render(strings.Repeat("━", width/2)) + tourSoft.Render(strings.Repeat("─", width-width/2))
	}
	rows := []string{heading, progress, "", tourTitle.Render(title)}
	for _, line := range strings.Split(ansi.Wordwrap(desc, width, ""), "\n") {
		rows = append(rows, tourSoft.Render(line))
	}
	rows = append(rows, "")
	for i, label := range labels {
		line := padCell(label, 12) + tail(details[i], width-15)
		if i == m.cursor {
			options = append(options, tourKey.Render(padCell(" › "+line, width)))
		} else {
			options = append(options, tourSoft.Render("   "+line))
		}
	}
	if len(options) > 0 {
		rows = append(rows, options...)
		rows = append(rows, "")
	}
	for _, line := range strings.Split(ansi.Wordwrap(note, width, ""), "\n") {
		rows = append(rows, tourSoft.Render(line))
	}
	rows = append(rows, "", footer)
	if len(rows)+2 > m.height {
		// Keep both options and the actual action visible on short screens.
		compact := []string{heading, tourTitle.Render(title)}
		if len(labels) == 0 {
			compact = append(compact, tourSoft.Render("Copy after practice"), tail(path, width))
		} else {
			compact = append(compact, options...)
		}
		rows = append(compact, footer)
	}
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
	font := "Plain text"
	if m.nerdFont {
		font = "Nerd Font icons"
	}
	fmt.Fprintln(os.Stderr, "  "+font+" · Press , in nav to change settings.")
	fmt.Fprintln(os.Stderr, "  Open a new terminal and run "+tourAccent.Render("nav")+".")
	fmt.Fprintln(os.Stderr, "\n  "+tourAccent.Render("nav --guide")+"  Replay practice    "+tourSoft.Render("nav --uninstall")+"  Remove nav")
	fmt.Fprintln(os.Stderr)
}
