package main

import (
	"os"
	"path/filepath"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"
	"github.com/rivo/uniseg"
)

type nameEdit struct {
	source   os.FileInfo // nil for a new folder
	alias    string      // original name when editing a bookmark
	undo     bool
	quit     bool
	selected bool // selection spans the start of the name through the cursor
	saving   bool
}

func (m model) startName(rename bool) (tea.Model, tea.Cmd) {
	if m.guide != nil || m.mode != modeNormal || m.filtering {
		return m, nil
	}
	if m.stamp == nil {
		m.err = "Reload this folder with r first"
		return m, nil
	}
	p := panel{kind: editName}
	if rename {
		if len(m.entries) == 0 {
			m.err = "Select a file or folder to rename"
			return m, nil
		}
		info, err := os.Lstat(m.target())
		if err != nil || info.Mode().Type() != m.entries[m.cursor].Type() {
			m.err = "Item changed · r to refresh"
			return m, nil
		}
		if !info.IsDir() && !info.Mode().IsRegular() {
			m.err = "Only files and folders can be renamed"
			return m, nil
		}
		p.edit = nameEdit{source: info, selected: true}
		p.input = info.Name()
		p.cursor = len(p.input)
		// A leading dot is part of the name. A dotted folder has no extension.
		if ext := filepath.Ext(p.input); !info.IsDir() && ext != p.input && len(ext) > 1 {
			p.cursor -= len(ext)
		}
	}
	m.panel = p
	return m, nil
}

// Keep byte offsets into the original name. Never round-trip a filename
// through its escaped display text or split a composed character.
func nameBoundary(s string, cursor int, forward bool) int {
	g := uniseg.NewGraphemes(s)
	for g.Next() {
		from, to := g.Positions()
		if forward && to > cursor {
			return to
		}
		if !forward && to >= cursor {
			return from
		}
	}
	return len(s)
}

func (m model) nameKey(k tea.KeyMsg) (tea.Model, tea.Cmd) {
	p := &m.panel
	if p.edit.saving || k.Alt {
		return m, nil
	}
	m.err = ""
	key := "text"
	if !k.Paste && k.Type != tea.KeyRunes {
		key = k.String()
	}
	left, right := p.cursor, p.cursor
	if p.edit.selected {
		left = 0
	}
	text := ""
	switch key {
	case "esc":
		alias := p.edit.alias
		m.panel = panel{}
		if alias != "" {
			return m.openPanel(bookmarkList)
		}
		return m, nil
	case "enter":
		if p.edit.alias != "" {
			if err := renameBookmark(p.edit.alias, p.input, p.marks[p.edit.alias]); err != nil {
				m.err = err.Error()
				return m, nil
			}
			name := p.input
			m.panel = panel{}
			return m.bookmarkNotice("Saved · nav " + name)
		}
		return m.submitName()
	case "ctrl+a":
		p.cursor, p.edit.selected = len(p.input), true
		return m, nil
	case "home", "end", "left", "right", "ctrl+e":
		switch key {
		case "home":
			p.cursor = 0
		case "end", "ctrl+e":
			p.cursor = len(p.input)
		case "left", "right":
			if !p.edit.selected {
				p.cursor = nameBoundary(p.input, p.cursor, key == "right")
			} else if key == "left" {
				p.cursor = 0
			}
		}
		p.edit.selected = false
		return m, nil
	case "ctrl+u":
		left, right = 0, len(p.input)
	case "backspace", "delete":
		if !p.edit.selected {
			if key == "backspace" {
				left = nameBoundary(p.input, p.cursor, false)
			} else {
				right = nameBoundary(p.input, p.cursor, true)
			}
		}
	case " ":
		text = " "
	case "text":
		if len(k.Runes) == 0 {
			return m, nil
		}
		text = string(k.Runes)
	default:
		return m, nil
	}
	if len(text)+len(p.input)-(right-left) > 4096 {
		m.err = "Name too long · input ignored"
		return m, nil
	}
	p.input = p.input[:left] + text + p.input[right:]
	p.cursor, p.edit.selected = left+len(text), false
	return m, nil
}

func (p panel) nameField(width int) string {
	before, after := display(p.input[:p.cursor]), display(p.input[p.cursor:])
	// Keep the insertion point and the first few following characters visible.
	room := max(0, width-1)
	before = tail(before, room-min(room/3, ansi.StringWidth(after)))
	if p.edit.selected {
		before = tourKey.Render(before)
	}
	return before + tourAccent.Render("▏") + clip(after, room-ansi.StringWidth(before))
}

func (m model) nameView() string {
	p := m.panel
	w := m.width
	title, verb, context := "New folder", "Create", homePath(m.cwd)
	if p.edit.alias != "" {
		title, verb, context = "Rename bookmark", "Save", homePath(string(p.marks[p.edit.alias]))
	} else if p.edit.undo {
		title, verb, context = "Undo rename", "Undo", p.edit.source.Name()
	} else if p.edit.source != nil {
		title, verb, context = "Rename file", "Rename", p.edit.source.Name()
		if p.edit.source.IsDir() {
			title = "Rename folder"
		}
	}
	field := tourAccent.Render("› ") + p.nameField(w-2)
	if m.height == 1 {
		return frame(field, w, 1)
	}
	lines := []string{field}
	if m.height >= 3 {
		heading := tourTitle.Render(title)
		if w >= len(title)+10 {
			heading = columns(heading, tourSoft.Render(tail(display(context), w-len(title)-4)), w)
		}
		lines = append([]string{heading}, lines...)
	}
	if m.height >= 8 {
		lines = append([]string{dimStyle.Render(strings.Repeat("─", w))}, lines...)
	}
	actions := keyHint("Enter", verb)
	if p.edit.selected && w >= 57 {
		actions += "    " + tourSoft.Render("Type to replace") + "    " + keyHint("←→", "Edit")
	} else if p.edit.selected && w >= 36 {
		actions += "   " + keyHint("←→", "Edit")
	} else if w >= 40 {
		actions += "    " + keyHint("Ctrl+U", "Clear")
	}
	footer := columns(actions, keyHint("Esc", "Cancel"), w)
	if m.err != "" {
		footer = searchInput.Render("! " + display(m.err))
	} else if p.edit.saving {
		footer = tourSoft.Render("Saving…")
	}
	return m.bottomPanel(lines, footer)
}
