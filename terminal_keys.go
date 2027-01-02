package main

import (
	"bytes"
	"io"
	"os"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"
)

// Ask terminals that support the Kitty keyboard protocol to distinguish
// Shift+Enter only while the bookmark picker owns input. The keyboard stack
// belongs to the alternate screen. Other terminals can always use Right.
type terminalBrowser struct {
	model
	out io.Writer
}

func (t terminalBrowser) pickerOpen() bool {
	return !t.quitting && t.guide == nil && t.panel.kind == bookmarkList
}

func (t terminalBrowser) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	wasOpen := t.pickerOpen()
	next, cmd := t.model.Update(msg)
	t.model = next.(model)
	if t.pickerOpen() != wasOpen {
		seq := ansi.PopKittyKeyboard(1)
		if !wasOpen {
			seq = ansi.PushKittyKeyboard(ansi.KittyDisambiguateEscapeCodes)
		}
		io.WriteString(t.out, seq)
	}
	return t, cmd
}

// Bubble Tea v1 drops modified Enter sequences. Translate them to the
// picker's LF binding before decoding. Keep the file descriptor available
// for Bubble Tea's raw mode and cancellable reads.
type terminalInput struct {
	*os.File
	paste bool
}

func (r *terminalInput) Read(p []byte) (int, error) {
	n, err := r.File.Read(p)
	return r.normalize(p[:n]), err
}

// Disambiguation also changes Esc and Ctrl keys. Translate only the small
// set the picker handles. Never reinterpret an embedded key in pasted text.
var pickerKeys = map[string]byte{
	"13;2u": '\n', "27;2;13~": '\n', "27u": 27,
	"99;5u": 3, "100;5u": 4, "106;5u": 10, "107;5u": 11,
	"110;5u": 14, "112;5u": 16, "117;5u": 21,
}

func (r *terminalInput) normalize(p []byte) int {
	out := p[:0]
	for len(p) > 0 {
		i := bytes.Index(p, []byte("\x1b["))
		if i < 0 {
			return len(append(out, p...))
		}
		out = append(out, p[:i]...)
		p = p[i:]
		end := 2
		for end < len(p) && (p[end] >= '0' && p[end] <= '9' || p[end] == ';') {
			end++
		}
		if end == len(p) {
			return len(append(out, p...))
		}
		end++
		seq := string(p[2:end])
		switch seq {
		case "200~":
			r.paste = true
		case "201~":
			r.paste = false
		}
		if key, ok := pickerKeys[seq]; ok && !r.paste {
			out = append(out, key)
		} else {
			out = append(out, p[:end]...)
		}
		p = p[end:]
	}
	return len(out)
}
