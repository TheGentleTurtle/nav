package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

type Config struct {
	ShowHidden   bool   `json:"show_hidden"`
	FoldersOnTop bool   `json:"folders_on_top"`
	SortMode     string `json:"sort_mode"`
	SmartEnter   bool   `json:"smart_enter"`
	NerdFont     bool   `json:"nerd_font"`
	HintLevel    string `json:"hint_level"` // "none", "minimal", "full"

	TreeDepth   int    `json:"tree_depth"` // -1 = ∞
	TreeFiles   bool   `json:"tree_files"`
	TreeHidden  bool   `json:"tree_hidden"`
	TreeIgnored bool   `json:"tree_skip_ignored"`
	TreeFormat  string `json:"tree_format"` // "ascii" or "md"
}

func (m model) hint(none, minimal, full string) string {
	switch m.config.HintLevel {
	case "none":
		return none
	case "full":
		return full
	default:
		return minimal
	}
}

func detectNerdFont() bool {
	// Default ON. Setup asks the user during install if they have a Nerd Font;
	// their answer overrides this guess. Apple Terminal usually doesn't have one
	// configured, so default to OFF for that one.
	if os.Getenv("TERM_PROGRAM") == "Apple_Terminal" || os.Getenv("TERM") == "dumb" || os.Getenv("TERM") == "linux" {
		return false
	}
	return true
}

func defaultConfig() Config {
	return Config{
		ShowHidden:   false,
		FoldersOnTop: true,
		SortMode:     "name",
		SmartEnter:   false,
		NerdFont:     detectNerdFont(),
		HintLevel:    "minimal",

		TreeDepth:   0,
		TreeFiles:   true,
		TreeHidden:  false,
		TreeIgnored: true,
		TreeFormat:  "ascii",
	}
}

func configPath() string {
	home, _ := os.UserHomeDir()
	return filepath.Join(home, ".config", "nav", "config.json")
}

func loadConfig() Config {
	cfg := defaultConfig()
	data, err := readRegular(configPath())
	if err != nil || json.Unmarshal(data, &cfg) != nil {
		return defaultConfig()
	}
	cfg.SortMode = sortModeString(parseSortMode(cfg.SortMode))
	if cfg.TreeFormat != "md" {
		cfg.TreeFormat = "ascii"
	}
	if cfg.HintLevel != "full" && cfg.HintLevel != "none" {
		cfg.HintLevel = "minimal"
	}
	cfg.TreeDepth = min(10, max(-1, cfg.TreeDepth))
	return cfg
}

func saveConfig(cfg Config) error {
	edit, err := planConfig(cfg)
	if err != nil {
		return err
	}
	return edit.apply()
}

func planConfig(cfg Config) (fileEdit, error) {
	path := configPath()
	old, err := readRegular(path)
	if err != nil {
		return fileEdit{}, err
	}
	fields := map[string]json.RawMessage{}
	if old != nil {
		if json.Unmarshal(old, &fields) != nil || fields == nil || json.Unmarshal(old, &Config{}) != nil {
			return fileEdit{}, fmt.Errorf("invalid settings, repair %s before saving", path)
		}
	}
	known, err := json.Marshal(cfg)
	if err != nil {
		return fileEdit{}, err
	}
	if err = json.Unmarshal(known, &fields); err != nil {
		return fileEdit{}, err
	}
	data, err := json.MarshalIndent(fields, "", "  ")
	if err != nil {
		return fileEdit{}, err
	}
	return fileEdit{path, old, append(data, '\n')}, nil
}

func parseSortMode(s string) sortMode {
	switch s {
	case "modified":
		return sortModified
	case "size":
		return sortSize
	}
	return sortName
}

func sortModeString(m sortMode) string {
	switch m {
	case sortModified:
		return "modified"
	case sortSize:
		return "size"
	}
	return "name"
}

type settingField struct {
	label   string
	section string
	kind    string // "bool", "sort", "treeDepth", "treeFormat", "action"
}

func settingsFields() []settingField {
	return []settingField{
		{"Show hidden files (default)", "Display", "bool"},
		{"Folders always on top", "Display", "bool"},
		{"Sort mode (default)", "Display", "sort"},
		{"Nerd Font icons", "Display", "bool"},
		{"Shortcut hints", "Display", "hintLevel"},
		{"Smart Enter (open files instead of cd)", "Behavior", "bool"},
		{"Default depth", "Tree defaults", "treeDepth"},
		{"Include files (default)", "Tree defaults", "bool"},
		{"Include hidden files (default)", "Tree defaults", "bool"},
		{"Skip ignored (default)", "Tree defaults", "bool"},
		{"Format (default)", "Tree defaults", "treeFormat"},
		{"Open help", "Other", "action"},
		{"Open config file in editor", "Other", "action"},
		{"Reset all settings to defaults", "Other", "action"},
	}
}

func (m model) settingsChanged() bool {
	return m.settingsDraft != m.config
}

func (m model) updateSettings(key string) (tea.Model, tea.Cmd) {
	fields := settingsFields()

	// Confirm dialog for save/cancel
	if m.settingsConfirming {
		switch key {
		case "y", "Y", "enter":
			if m.settingsConfirmAction == "save" {
				if err := saveConfig(m.settingsDraft); err != nil {
					m.err = err.Error()
					m.settingsConfirming = false
					return m, nil
				}
				m.config = m.settingsDraft
				m.showHidden = m.config.ShowHidden
				m.foldersOnTop = m.config.FoldersOnTop
				m.sortMode = parseSortMode(m.config.SortMode)

				m.flash = "settings saved"
			} else {
				m.flash = "changes discarded"
			}
			m.settingsConfirming = false
			var reload tea.Cmd
			if m.settingsConfirmAction == "save" {
				reload = m.navigate(m.cwd)
			}
			m.settingsConfirmAction = ""
			m.mode = modeNormal
			return m, tea.Batch(reload, tea.Tick(time.Second, func(time.Time) tea.Msg { return clearFlashMsg{} }))

		case "n", "N", "esc":
			m.settingsConfirming = false
			m.settingsConfirmAction = ""
			return m, nil
		}
		return m, nil
	}

	switch key {
	case "?":
		m.helpFrom = modeSettings
		m.mode = modeHelp
		m.helpScroll = 0
		return m, nil
	case "esc", "q", ",":
		if m.settingsChanged() {
			m.settingsConfirming = true
			m.settingsConfirmAction = "cancel"
			return m, nil
		}
		m.mode = modeNormal
		return m, nil
	case "k", "up":
		if m.settingsCursor > 0 {
			m.settingsCursor--
		} else {
			m.settingsCursor = len(fields) - 1
		}
		return m, nil
	case "j", "down":
		if m.settingsCursor < len(fields)-1 {
			m.settingsCursor++
		} else {
			m.settingsCursor = 0
		}
		return m, nil
	case " ", "enter", "right", "left":
		delta := 1
		if key == "left" {
			delta = -1
		}
		f := fields[m.settingsCursor]
		switch f.kind {
		case "bool":
			switch m.settingsCursor {
			case 0:
				m.settingsDraft.ShowHidden = !m.settingsDraft.ShowHidden
			case 1:
				m.settingsDraft.FoldersOnTop = !m.settingsDraft.FoldersOnTop
			case 3:
				m.settingsDraft.NerdFont = !m.settingsDraft.NerdFont
			case 5:
				m.settingsDraft.SmartEnter = !m.settingsDraft.SmartEnter
			case 7:
				m.settingsDraft.TreeFiles = !m.settingsDraft.TreeFiles
			case 8:
				m.settingsDraft.TreeHidden = !m.settingsDraft.TreeHidden
			case 9:
				m.settingsDraft.TreeIgnored = !m.settingsDraft.TreeIgnored
			}
		case "sort":
			m.settingsDraft.SortMode = sortModeString((parseSortMode(m.settingsDraft.SortMode) + sortMode(delta) + 3) % 3)
		case "treeDepth":
			m.settingsDraft.TreeDepth = (m.settingsDraft.TreeDepth+1+delta+12)%12 - 1
		case "treeFormat":
			if m.settingsDraft.TreeFormat == "ascii" {
				m.settingsDraft.TreeFormat = "md"
			} else {
				m.settingsDraft.TreeFormat = "ascii"
			}
		case "hintLevel":
			levels := []string{"none", "minimal", "full"}
			i := slices.Index(levels, m.settingsDraft.HintLevel)
			m.settingsDraft.HintLevel = levels[(i+delta+3)%3]
		case "action":
			if key == "left" || key == "right" {
				return m, nil
			}
			switch f.label {
			case "Open help":
				m.helpFrom = modeSettings
				m.mode = modeHelp
				m.helpScroll = 0
			case "Open config file in editor":
				return m, action("opened config", func() error { return openInDefaultApp(configPath()) })
			case "Reset all settings to defaults":
				saved := m.settingsDraft.NerdFont // preserve onboarding choice
				m.settingsDraft = defaultConfig()
				m.settingsDraft.NerdFont = saved
				m.flash = "settings reset (press S to save)"
				return m, tea.Tick(2*time.Second, func(t time.Time) tea.Msg { return clearFlashMsg{} })
			}
		}
		return m, nil
	case "S", "ctrl+s":
		if !m.settingsChanged() {
			m.mode = modeNormal
			return m, nil
		}
		m.settingsConfirming = true
		m.settingsConfirmAction = "save"
		return m, nil
	}
	return m, nil
}

func (m model) renderSettings() string {
	var b strings.Builder
	fields := settingsFields()

	titleStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("12")).Bold(true)
	sectionStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("11")).Bold(true)
	labelStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("252"))
	cursorIndicator := lipgloss.NewStyle().Foreground(lipgloss.Color("11")).Render("▌")
	checkOn := lipgloss.NewStyle().Foreground(lipgloss.Color("10")).Render("[✓]")
	checkOff := lipgloss.NewStyle().Foreground(lipgloss.Color("242")).Render("[ ]")
	enumStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("11"))

	focus := 0
	cfgPath := configPath()
	if home, err := os.UserHomeDir(); err == nil && strings.HasPrefix(cfgPath, home) {
		cfgPath = "~" + cfgPath[len(home):]
	}
	b.WriteString("\n  " + dimStyle.Render(display(cfgPath)) + "\n")
	b.WriteString("  " + titleStyle.Render("Settings") + "\n\n")

	currentSection := ""
	for i, f := range fields {
		if f.section != currentSection {
			if currentSection != "" {
				b.WriteString("\n")
			}
			b.WriteString("  " + sectionStyle.Render(f.section) + "\n")
			currentSection = f.section
		}

		var value string
		switch f.kind {
		case "bool":
			var on bool
			switch i {
			case 0:
				on = m.settingsDraft.ShowHidden
			case 1:
				on = m.settingsDraft.FoldersOnTop
			case 3:
				on = m.settingsDraft.NerdFont
			case 5:
				on = m.settingsDraft.SmartEnter
			case 7:
				on = m.settingsDraft.TreeFiles
			case 8:
				on = m.settingsDraft.TreeHidden
			case 9:
				on = m.settingsDraft.TreeIgnored
			}
			if on {
				value = checkOn
			} else {
				value = checkOff
			}
		case "sort":
			value = enumStyle.Render("[ ‹ " + m.settingsDraft.SortMode + " › ]")
		case "treeDepth":
			d := fmt.Sprintf("%d", m.settingsDraft.TreeDepth)
			if m.settingsDraft.TreeDepth == -1 {
				d = "∞"
			}
			value = enumStyle.Render("[ ‹ " + d + " › ]")
		case "treeFormat":
			value = enumStyle.Render("[ ‹ " + m.settingsDraft.TreeFormat + " › ]")
		case "hintLevel":
			level := m.settingsDraft.HintLevel
			if level == "" {
				level = "minimal"
			}
			value = enumStyle.Render("[ ‹ " + level + " › ]")
		case "action":
			value = enumStyle.Render("[ enter ]")
		}

		indicator := "  "
		if i == m.settingsCursor {
			indicator = cursorIndicator + " "
			focus = strings.Count(b.String(), "\n")
		}
		b.WriteString(columns(indicator+labelStyle.Render(f.label), value, min(m.width, 60)) + "\n")
	}
	rows := strings.Split(strings.TrimSuffix(b.String(), "\n"), "\n")
	vh := max(1, m.height-1)
	start := min(max(0, focus-vh/2), max(0, len(rows)-vh))
	end := min(len(rows), start+vh)
	b.Reset()
	b.WriteString(strings.Join(rows[start:end], "\n") + strings.Repeat("\n", vh-(end-start)+1))
	if m.err != "" {
		return b.String() + "! " + display(m.err)
	}
	if m.settingsConfirming {
		var prompt string
		if m.settingsConfirmAction == "save" {
			prompt = "Save changes? (y/n)"
		} else {
			prompt = "Discard changes? (y/n)"
		}
		promptStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("11")).Bold(true)
		b.WriteString("  " + promptStyle.Render(prompt))
		return b.String()
	}

	hint := dimStyle.Render(m.hint(
		"",
		"  ↑↓ move | space toggle | ←→ cycle | S save | esc cancel",
		"  ↑↓ move | space toggle | ←→ cycle | S save | esc cancel",
	))
	if m.flash != "" {
		hint = display(m.flash)
	}
	b.WriteString(hint)
	return b.String()
}
