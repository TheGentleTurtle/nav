package main

import (
	"fmt"
	"os"
	"path/filepath"

	tea "github.com/charmbracelet/bubbletea"
)

type setupStep int

const (
	stepWrapper setupStep = iota
	stepShowManual
	stepNerdFont
	stepTutorial
)

type setupFlowModel struct {
	width, height int
	step          setupStep
	cursor        int
	stopped       bool
	manual        bool
	nerdFont      bool
	wrapperMsg    string
	err           error
	practice      tea.Model
}

func (m setupFlowModel) Init() tea.Cmd { return nil }

func (m setupFlowModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	if m.stopped || m.err != nil {
		return m, tea.Quit
	}
	if m.practice != nil {
		var cmd tea.Cmd
		m.practice, cmd = m.practice.Update(msg)
		return m, cmd
	}
	if size, ok := msg.(tea.WindowSizeMsg); ok {
		m.width, m.height = size.Width, size.Height
		return m, nil
	}
	key, ok := msg.(tea.KeyMsg)
	if !ok || key.Paste || key.Alt || (key.Type == tea.KeyRunes && len(key.Runes) != 1) {
		return m, nil
	}

	switch key.String() {
	case "q", "ctrl+c", "esc":
		m.stopped = true
		return m, tea.Quit
	case "k", "up", "j", "down":
		if m.step != stepShowManual {
			m.cursor = 1 - m.cursor
		}
	case "y", "Y", "n", "N":
		if m.step == stepNerdFont || m.step == stepTutorial {
			return m.choose(key.String() == "y" || key.String() == "Y")
		}
	case " ", "enter":
		if key.Type != tea.KeyEnter && m.step != stepShowManual {
			return m, nil
		}
		if m.step == stepNerdFont || m.step == stepTutorial {
			return m.choose(m.cursor == 0)
		}
		if m.step == stepWrapper && m.cursor == 1 {
			m.manual, m.step = true, stepShowManual
			return m, nil
		}
		m.step, m.cursor = stepNerdFont, 0
		if !m.nerdFont {
			m.cursor = 1
		}
	}
	return m, nil
}

// The icon choice saves setup. The tutorial is optional, so skipping
// it (including with Esc) must still print the shell instructions.
func (m setupFlowModel) choose(yes bool) (tea.Model, tea.Cmd) {
	if m.step == stepTutorial {
		if !yes {
			m.stopped = true
			return m, tea.Quit
		}
		guide := standaloneGuide()
		guide.width, guide.height = m.width, m.height
		m.practice = guide
		return m, guide.Init()
	}

	m.nerdFont = yes
	cfg := loadConfig()
	cfg.NerdFont = m.nerdFont
	settings, err := planConfig(cfg)
	if err != nil {
		m.err = err
		return m, tea.Quit
	}
	if !m.manual {
		m.wrapperMsg, m.err = autoInstall()
		if m.err != nil {
			return m, tea.Quit
		}
	}
	if err := settings.apply(); err != nil {
		m.err = fmt.Errorf("could not save icon preference: %w", err)
		return m, tea.Quit
	}
	m.step, m.cursor = stepTutorial, 0
	return m, nil
}

func detectShell() string { return filepath.Base(os.Getenv("SHELL")) }

func shellRCName() string {
	switch detectShell() {
	case "fish":
		return ".config/fish/functions/nav.fish"
	case "zsh":
		return ".zshrc"
	default:
		return ".bashrc"
	}
}

func detectShellRC() string {
	home, _ := os.UserHomeDir()
	return filepath.Join(home, shellRCName())
}

func wrapperFor(shell string) string {
	if shell == "fish" {
		return fishWrapper
	}
	return shellWrapper
}

func runSetup() {
	setup := setupFlowModel{nerdFont: loadConfig().NerdFont}
	p := tea.NewProgram(setup, tea.WithOutput(os.Stderr), tea.WithAltScreen())
	result, err := p.Run()
	if err != nil {
		fmt.Fprintln(os.Stderr, display(err.Error()))
		os.Exit(1)
	}
	flow := result.(setupFlowModel)
	if flow.err != nil {
		if flow.wrapperMsg != "" {
			fmt.Fprintln(os.Stderr, flow.wrapperMsg)
		}
		fmt.Fprintln(os.Stderr, display(flow.err.Error()))
		os.Exit(1)
	}
	if flow.step != stepTutorial {
		return // stopped before saving
	}
	if err := markGuideSeen(); err != nil {
		fmt.Fprintln(os.Stderr, "Could not remember tutorial choice:", display(err.Error()))
	}
	flow.printSummary()
}
