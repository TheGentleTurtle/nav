package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
)

var (
	dirColor  = lipgloss.Color("12")
	fileColor = lipgloss.Color("252")

	imgColor  = lipgloss.Color("11")
	vidColor  = lipgloss.Color("13")
	archColor = lipgloss.Color("9")
	dotColor  = lipgloss.Color("242")
	cursorBg  = lipgloss.Color("237")
)

// Styles are initialized after init() sets the renderer
var (
	pathStyle   lipgloss.Style
	dimStyle    lipgloss.Style
	searchInput lipgloss.Style
	matchStyle  lipgloss.Style
	posStyle    lipgloss.Style

	emptyStyle lipgloss.Style
	flashStyle lipgloss.Style
)

func initStyles() {
	pathStyle = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("15"))
	dimStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("242"))
	searchInput = lipgloss.NewStyle().Foreground(lipgloss.Color("11")).Bold(true)
	matchStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("11")).Bold(true).Underline(true)
	posStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("14")).Bold(true)

	emptyStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("242")).Italic(true)
	flashStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("10")).Bold(true)

}

const (
	pillOpen  = "\ue0b6"
	pillClose = "\ue0b4"
)

func (m model) entryIconStr(e os.DirEntry) string {
	if !m.config.NerdFont {
		return ""
	}
	return entryIcon(e)
}

// Nerd Font icons
var (
	iconFolder  = "\uf115"
	iconFile    = "\uf016"
	iconGo      = "\ue627"
	iconPython  = "\ue73c"
	iconJS      = "\ue74e"
	iconTS      = "\ue628"
	iconRust    = "\ue7a8"
	iconHTML    = "\ue736"
	iconCSS     = "\ue749"
	iconJSON    = "\ue60b"
	iconYAML    = "\ue6a8"
	iconMD      = "\ue73e"
	iconGit     = "\uf1d3"
	iconImage   = "\uf1c5"
	iconVideo   = "\uf1c8"
	iconAudio   = "\uf1c7"
	iconArchive = "\uf1c6"
	iconPDF     = "\uf1c1"
	iconConfig  = "\ue615"
	iconLock    = "\uf023"

	iconSwift  = "\ue755"
	iconRuby   = "\ue739"
	iconShell  = "\uf489"
	iconDocker = "\ue7b0"
	iconText   = "\uf0f6"
)

func entryIcon(e os.DirEntry) string {
	if e.IsDir() {
		if strings.HasPrefix(e.Name(), ".") {
			return iconConfig
		}
		switch strings.ToLower(e.Name()) {
		case "node_modules", ".git", ".svn":
			return iconGit
		}
		return iconFolder
	}
	name := strings.ToLower(e.Name())
	switch name {
	case "dockerfile", "docker-compose.yml", "docker-compose.yaml":
		return iconDocker
	case "makefile", "cmakelists.txt":
		return iconConfig
	case ".gitignore", ".gitmodules", ".gitattributes":
		return iconGit
	case "license", "licence":
		return iconText
	case "go.mod", "go.sum":
		return iconGo
	case "package.json", "tsconfig.json":
		return iconJSON
	case "cargo.toml", "cargo.lock":
		return iconRust
	}
	ext := filepath.Ext(name)
	switch ext {
	case ".go":
		return iconGo
	case ".py", ".pyw", ".pyx":
		return iconPython
	case ".js", ".jsx", ".mjs", ".cjs":
		return iconJS
	case ".ts", ".tsx":
		return iconTS
	case ".rs":
		return iconRust
	case ".swift":
		return iconSwift
	case ".rb":
		return iconRuby
	case ".html", ".htm":
		return iconHTML
	case ".css", ".scss", ".sass", ".less":
		return iconCSS
	case ".json", ".jsonc":
		return iconJSON
	case ".yaml", ".yml":
		return iconYAML
	case ".md", ".mdx", ".markdown":
		return iconMD
	case ".sh", ".bash", ".zsh", ".fish":
		return iconShell
	case ".png", ".jpg", ".jpeg", ".gif", ".bmp", ".svg", ".webp", ".ico", ".tiff":
		return iconImage
	case ".mp4", ".mkv", ".avi", ".mov", ".webm", ".flv":
		return iconVideo
	case ".mp3", ".wav", ".flac", ".aac", ".ogg", ".m4a":
		return iconAudio
	case ".zip", ".tar", ".gz", ".bz2", ".xz", ".7z", ".rar", ".dmg":
		return iconArchive
	case ".pdf":
		return iconPDF
	case ".lock":
		return iconLock
	case ".toml", ".ini", ".cfg", ".conf", ".env":
		return iconConfig
	case ".txt", ".log", ".csv":
		return iconText
	}

	return iconFile
}

func entryColor(e os.DirEntry) lipgloss.Color {
	if e.IsDir() {
		return dirColor
	}
	name := e.Name()
	if strings.HasPrefix(name, ".") {
		return dotColor
	}
	lname := strings.ToLower(name)

	for _, ext := range []string{".png", ".jpg", ".jpeg", ".gif", ".bmp", ".svg", ".webp", ".ico", ".tiff"} {
		if strings.HasSuffix(lname, ext) {
			return imgColor
		}
	}
	for _, ext := range []string{".mp4", ".mkv", ".avi", ".mov", ".mp3", ".wav", ".flac", ".aac", ".ogg"} {
		if strings.HasSuffix(lname, ext) {
			return vidColor
		}
	}
	for _, ext := range []string{".zip", ".tar", ".gz", ".bz2", ".xz", ".7z", ".rar", ".dmg"} {
		if strings.HasSuffix(lname, ext) {
			return archColor
		}
	}
	return fileColor
}

func humanSize(bytes int64) string {
	if bytes < 1024 {
		return fmt.Sprintf("%d B", bytes)
	} else if bytes < 1024*1024 {
		return fmt.Sprintf("%.1f K", float64(bytes)/1024)
	} else if bytes < 1024*1024*1024 {
		return fmt.Sprintf("%.1f M", float64(bytes)/(1024*1024))
	}
	return fmt.Sprintf("%.1f G", float64(bytes)/(1024*1024*1024))
}

// Keep raw path bytes for filesystem and shell operations only.
func display(s string) string {
	var b strings.Builder
	last := 0
	for i, r := range s {
		if unicode.IsControl(r) || unicode.Is(unicode.Bidi_Control, r) || r == '\u2028' || r == '\u2029' || r == utf8.RuneError || r == '\\' {
			_, size := utf8.DecodeRuneInString(s[i:])
			if r == utf8.RuneError && size > 1 {
				continue
			}
			b.WriteString(s[last:i])
			switch r {
			case '\\':
				b.WriteString("\\\\")
			case '\n':
				b.WriteString("\\n")
			case '\r':
				b.WriteString("\\r")
			case '\t':
				b.WriteString("\\t")
			default:
				if size == 1 {
					fmt.Fprintf(&b, "\\x%02x", s[i])
				} else {
					fmt.Fprintf(&b, "\\u%04x", r)
				}
			}
			last = i + size
		}
	}
	if last == 0 {
		return s
	}
	b.WriteString(s[last:])
	return b.String()
}

func clip(s string, width int) string {
	if width <= 0 {
		return ""
	}
	return ansi.Truncate(s, width, "…")
}

func tail(s string, width int) string {
	if width <= 0 {
		return ""
	}
	if w := ansi.StringWidth(s); w > width {
		// If the cut falls inside a wide grapheme, TruncateLeft keeps
		// the whole glyph. Advance one cell so the cursor still fits.
		out := ansi.TruncateLeft(s, w-width+1, "…")
		if ansi.StringWidth(out) > width {
			out = ansi.TruncateLeft(s, w-width+2, "…")
		}
		return out
	}
	return s
}

func frame(s string, width, height int) string {
	if width <= 0 || height <= 0 {
		return ""
	}
	lines := strings.Split(s, "\n")
	lines = lines[:min(height, len(lines))]
	for i, line := range lines {
		lines[i] = clip(line, width)
	}
	return strings.Join(lines, "\n")
}

func columns(left, right string, width int) string {
	right = clip(right, width)
	space := width - ansi.StringWidth(right)
	left = clip(left, space-1)
	return left + strings.Repeat(" ", max(0, space-ansi.StringWidth(left))) + right
}

func (m model) row(i int) string {
	e := m.entries[i]
	name := display(e.Name())
	escaped := name != e.Name()
	if e.IsDir() {
		name += "/"
	} else if e.Type()&os.ModeSymlink != 0 {
		name += " →"
	}
	selected := i == m.cursor
	style := lipgloss.NewStyle().Foreground(entryColor(e))
	prefix, suffix := "  ", ""
	if selected {
		prefix = "> "
		style = style.Bold(true)
	}
	if m.config.NerdFont && m.width >= 8 {
		if selected {
			edge := lipgloss.NewStyle().Foreground(cursorBg)
			prefix, suffix = " "+edge.Render(pillOpen), edge.Render(pillClose)
			style = style.Background(cursorBg)
		}
		prefix += style.Render(m.entryIconStr(e) + " ")
	}
	room := m.width - ansi.StringWidth(prefix) - ansi.StringWidth(suffix)
	star := ""
	if room >= 6 && (e.IsDir() || e.Type()&os.ModeSymlink != 0) && m.saved[m.cwd][e.Name()] {
		star = searchInput.Render(" ★")
		room -= ansi.StringWidth(star)
	}
	if room < 1 {
		if selected {
			return ">"
		}
		return ""
	}
	if room >= 12 && ansi.StringWidth(name) > room && len(m.matchIndices) == 0 {
		// Retain distinguishing suffixes and extensions on narrow screens.
		right := room / 3
		name = ansi.Truncate(name, room-right, "") + tail(name, right)
	} else {
		name = clip(name, room)
	}
	var b strings.Builder
	b.WriteString(prefix)
	last := 0
	if !escaped && i < len(m.matchIndices) {
		for _, idx := range m.matchIndices[i] {
			if idx < last || idx >= len(name) || idx >= len(e.Name()) || name[idx] != e.Name()[idx] {
				break
			}
			_, size := utf8.DecodeRuneInString(name[idx:])
			b.WriteString(style.Render(name[last:idx]))
			b.WriteString(matchStyle.Render(name[idx : idx+size]))
			last = idx + size
		}
	}
	b.WriteString(style.Render(name[last:]))
	b.WriteString(star)
	if suffix != "" {
		b.WriteString(style.Render(strings.Repeat(" ", max(0, room-ansi.StringWidth(name)))))
		b.WriteString(suffix)
	}
	return b.String()
}

func (m model) View() string {
	if m.height <= 0 || m.width <= 0 {
		return ""
	}
	if m.offerGuide || m.guide != nil {
		return m.guideView()
	}
	if m.panel.kind != closed {
		return m.panelView()
	}
	switch m.mode {
	case modeTree:
		return frame(m.renderTree(), m.width, m.height)
	case modeHelp:
		return frame(m.renderHelp(), m.width, m.height)
	case modeSettings:
		return frame(m.renderSettings(), m.width, m.height)
	}
	return m.directoryView(nil)
}

func homePath(path string) string {
	if home, err := os.UserHomeDir(); err == nil && (path == home || strings.HasPrefix(path, home+"/")) {
		return "~" + path[len(home):]
	}
	return path
}

// Practice replaces only the keyboard hint in the normal status bar.
func (m model) directoryView(practice *guideState) string {
	path := homePath(m.cwd)
	if len(m.saved) > 0 && m.saved[filepath.Dir(m.cwd)][filepath.Base(m.cwd)] {
		path += " ★"
	}
	fullWidth := m.width
	left := 0
	split := m.splitView()
	if split {
		if m.showParent() {
			left = m.width / 5
		}
		m.width = (m.width - left - 3) / 2
	}
	n := len(m.entries)
	pos := fmt.Sprintf("%d/%d", min(n, m.cursor+1), n)
	sort := m.sortMode.label()
	if m.showHidden {
		sort += " · hidden"
	}
	header := columns(pathStyle.Render(tail(display(path), m.width-len(sort)-3)), dimStyle.Render(sort), m.width)
	if m.width < 30 {
		header = pathStyle.Render(tail(display(path), m.width))
	}
	var lines []string
	if m.height >= 3 {
		lines = append(lines, header)
	}
	vh := m.viewportHeight()
	for i := 0; i < vh; i++ {
		line := ""
		if m.offset+i < n {
			line = m.row(m.offset + i)
		} else if i == 0 {
			switch {
			case m.loading:
				line = "  Loading…"
			case m.searching:
				line = "  Searching…"
			case m.filter != "":
				line = "  No matches" + m.hint("", " · Esc clears", " · Esc clears")
			case m.err != "":
				line = "  r to retry"
			default:
				line = "  Empty directory" + m.hint("", " · Space selects", " · Space selects")
			}
			line = emptyStyle.Render(line)
		}
		lines = append(lines, line)
	}
	if split {
		center := m.width
		m.width = fullWidth
		m.composePanes(lines, vh, left, center)
	}
	actions := ""
	if m.width >= 76 && m.shortcuts["n"] == "" && m.shortcuts["N"] == "" {
		actions = "n new folder  N rename  "
	}
	hint := m.hint("", "/ find  : commands  "+actions+"? help  q quit", "↑↓←→ move  ↵ select  / find  : commands  "+actions+"t tree  s sort  . hidden  , settings  ? help  q quit")
	if m.filtering || m.filter != "" {
		prompt := display(m.filter)
		if m.filtering {
			prompt += "▏"
			hint = m.hint("", "↑↓ move  / accept  Esc clear", "↑↓ move  → enter  / accept  Ctrl+U reset  Esc clear")
		} else {
			hint = m.hint("", "Esc clear  / edit  ? help", "Esc clear  / edit  ↵ select  ? help")
		}
		label := "Search: "
		count := fmt.Sprintf("%d of %d", n, len(m.allEntries))
		if m.searching {
			count = "searching…"
		}
		if m.width < len(label)+ansi.StringWidth(count)+8 {
			count = ""
		}
		if m.width < len(label)+2 {
			label = ""
		}
		prompt = label + tail(prompt, m.width-len(label)-ansi.StringWidth(count)-1)
		if m.height >= 4 {
			lines = append(lines, columns(searchInput.Render(prompt), dimStyle.Render(count), m.width))
		} else if practice == nil {
			line := searchInput.Render(prompt)
			if m.height == 1 {
				return frame(line, m.width, 1)
			}
			return frame(strings.Join(lines, "\n")+"\n"+line, m.width, m.height)
		} else {
			hint = prompt
		}
	}
	position := dimStyle.Render(m.detail) + "  " + posStyle.Render(pos)
	if practice != nil && (m.height >= 4 || (!m.filtering && m.filter == "")) {
		room := m.width - ansi.StringWidth(position) - 1
		hint = practice.hintBar(room)
	} else {
		hint = dimStyle.Render(hint)
	}
	status := columns(hint, position, m.width)
	switch {
	case m.err != "":
		status = "! " + display(m.err)
	case m.loading:
		status = "Loading…  Esc cancel"
	case m.flash != "":
		status = flashStyle.Render(display(m.flash))
	}
	if len(lines) < m.height {
		lines = append(lines, status)
	}
	return frame(strings.Join(lines, "\n"), m.width, m.height)
}
