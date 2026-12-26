package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
)

type setupStep int

const (
	stepWrapper setupStep = iota
	stepShowManual
	stepNerdFont
)

type setupFlowModel struct {
	width, height int
	step          setupStep
	cursor        int
	wrapperPicked string // "automatic" or "manual" or ""
	nfPicked      string // "yes" or "no" or ""
	wrapperMsg    string // result of autoInstall
	cancelled     bool
}

func (m setupFlowModel) Init() tea.Cmd { return nil }

func (m setupFlowModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	if size, ok := msg.(tea.WindowSizeMsg); ok {
		m.width, m.height = size.Width, size.Height
		return m, nil
	}
	keyMsg, ok := msg.(tea.KeyMsg)
	if !ok {
		return m, nil
	}
	key := keyMsg.String()

	switch m.step {
	case stepWrapper:
		switch key {
		case "q", "ctrl+c", "esc":
			m.cancelled = true
			return m, tea.Quit
		case "k", "up":
			if m.cursor > 0 {
				m.cursor--
			} else {
				m.cursor = 1
			}
		case "j", "down":
			if m.cursor < 1 {
				m.cursor++
			} else {
				m.cursor = 0
			}
		case "enter":
			if m.cursor == 0 {
				m.wrapperPicked = "automatic"

				m.step = stepNerdFont
				m.cursor = 0
			} else {
				m.wrapperPicked = "manual"
				m.step = stepShowManual
				m.cursor = 0
			}
		}
	case stepShowManual:
		switch key {
		case "q", "ctrl+c", "esc":
			m.cancelled = true
			return m, tea.Quit
		case "enter", " ":
			m.step = stepNerdFont
			m.cursor = 0
		}
	case stepNerdFont:
		switch key {
		case "q", "ctrl+c", "esc":
			m.cancelled = true
			return m, tea.Quit
		case "k", "up":
			if m.cursor > 0 {
				m.cursor--
			} else {
				m.cursor = 1
			}
		case "j", "down":
			if m.cursor < 1 {
				m.cursor++
			} else {
				m.cursor = 0
			}
		case "y", "Y":
			m.nfPicked = "yes"
			return m, tea.Quit
		case "n", "N":
			m.nfPicked = "no"
			return m, tea.Quit
		case "enter":
			if m.cursor == 0 {
				m.nfPicked = "yes"
			} else {
				m.nfPicked = "no"
			}
			return m, tea.Quit
		}
	}
	return m, nil
}

func (m setupFlowModel) View() string {
	if m.width == 0 || m.height == 0 {
		return ""
	}
	if m.height < 18 || m.width < 70 || (m.step == stepShowManual && (m.height < 26 || m.width < 90)) {
		options := []string{"Automatic", "Manual"}
		prompt := "Shell setup · Enter selects · Esc cancels"
		if m.step == stepShowManual {
			return frame("Wrapper printed after setup\nEnter continues · Esc cancels", m.width, m.height)
		}
		if m.step == stepNerdFont {
			options = []string{"Yes", "No"}
			prompt = "Nerd Font? · Enter saves · Esc cancels"
		}
		return frame(prompt+"\n> "+options[m.cursor]+"  ↑↓", m.width, m.height)
	}
	return frame(m.fullView(), m.width, m.height)
}

func (m setupFlowModel) fullView() string {
	switch m.step {
	case stepWrapper:
		return m.viewWrapper()
	case stepShowManual:
		return m.viewManual()
	case stepNerdFont:
		return m.viewNerdFont()
	}
	return ""
}

func (m setupFlowModel) viewWrapper() string {
	var b strings.Builder
	b.WriteString("\n  nav - terminal directory navigator\n\n")
	b.WriteString("  Step 1 of 2: Shell wrapper\n\n")
	b.WriteString("  nav needs a shell wrapper to change your working directory.\n")
	b.WriteString("  This adds a small function to your shell config so that\n")
	b.WriteString("  pressing enter actually cd's into the selected folder.\n\n")
	options := []struct {
		label string
		desc  string
	}{
		{"Automatic", "Add the wrapper to your shell config automatically"},
		{"Manual", "Show the code to copy/paste yourself"},
	}
	for i, opt := range options {
		cursor := "  "
		if i == m.cursor {
			cursor = "> "
		}
		b.WriteString(fmt.Sprintf("%s%-12s %s\n", cursor, opt.label, opt.desc))
	}
	b.WriteString("\n  ↑↓ move | enter select | q quit\n")
	return b.String()
}

func (m setupFlowModel) viewManual() string {
	var b strings.Builder
	shell := detectShell()
	rc := display(detectShellRC())
	b.WriteString("\n  Manual wrapper setup\n\n")
	if shell == "fish" {
		b.WriteString("  Save this as ")
		b.WriteString(rc)
		b.WriteString(":\n\n")
	} else {
		b.WriteString("  Add this to your ")
		b.WriteString(rc)
		b.WriteString(":\n\n")
	}
	b.WriteString(wrapperFor(shell))
	b.WriteString("\n\n")
	if shell == "fish" {
		b.WriteString("  Fish will auto-load the function on next use.\n\n")
	} else {
		b.WriteString("  Restart your terminal after updating ")
		b.WriteString(rc)
		b.WriteString("\n\n")
	}
	b.WriteString("  press enter to continue | esc to quit\n")
	return b.String()
}

func (m setupFlowModel) viewNerdFont() string {
	var b strings.Builder
	b.WriteString("\n  nav - terminal directory navigator\n\n")
	b.WriteString("  Step 2 of 2: Nerd Font\n\n")
	b.WriteString("  Does your terminal use a Nerd Font?\n\n")
	b.WriteString("  Nerd Fonts give nav file icons and a rounded cursor.\n")
	b.WriteString("  Without one, those characters render as ?? boxes.\n\n")
	b.WriteString("  If unsure: pick No. You'll get a clean plain-text UI.\n")
	b.WriteString("  Get one: brew install --cask font-jetbrains-mono-nerd-font\n\n")
	options := []struct {
		label string
		desc  string
	}{
		{"Yes", "I have a Nerd Font installed (icons + pretty UI)"},
		{"No / not sure", "Plain text mode (clean caret-style)"},
	}
	for i, opt := range options {
		cursor := "  "
		if i == m.cursor {
			cursor = "> "
		}
		b.WriteString(fmt.Sprintf("%s%-16s %s\n", cursor, opt.label, opt.desc))
	}
	b.WriteString("\n  ↑↓ move | y/n | enter select | esc cancel\n")
	return b.String()
}

func detectShell() string { return filepath.Base(os.Getenv("SHELL")) }

func detectShellRC() string {
	home, _ := os.UserHomeDir()
	switch detectShell() {
	case "fish":
		return filepath.Join(home, ".config", "fish", "functions", "nav.fish")
	case "zsh":
		return filepath.Join(home, ".zshrc")
	default:
		return filepath.Join(home, ".bashrc")
	}
}

func wrapperFor(shell string) string {
	if shell == "fish" {
		return fishWrapper
	}
	return shellWrapper
}

func removeWrapper() error {
	home, err := os.UserHomeDir()
	if err != nil {
		return err
	}
	for _, name := range []string{".zshrc", ".bashrc", ".bash_profile", ".profile", ".config/fish/config.fish", ".config/fish/functions/nav.fish"} {
		path := filepath.Join(home, name)
		removed, err := removeWrapperFromFile(path)
		if err != nil {
			return err
		}
		if removed {
			fmt.Fprintln(os.Stderr, "Removed wrapper from", display(path))
		}
	}
	return nil
}

func runSetup() {
	p := tea.NewProgram(setupFlowModel{}, tea.WithOutput(os.Stderr), tea.WithAltScreen())
	result, err := p.Run()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
	flow := result.(setupFlowModel)
	if flow.cancelled {
		os.Exit(0)
	}

	if flow.nfPicked == "" {
		return
	}
	if flow.wrapperPicked == "automatic" {
		msg, err := autoInstall()
		if err != nil {
			fmt.Fprintln(os.Stderr, display(err.Error()))
			os.Exit(1)
		}
		flow.wrapperMsg = msg
	}

	var nfMsg string
	if flow.nfPicked != "" {
		cfg := loadConfig()
		cfg.NerdFont = flow.nfPicked == "yes"
		if err := saveConfig(cfg); err != nil {
			fmt.Fprintln(os.Stderr, "Could not save Nerd Font preference:", display(err.Error()))
			os.Exit(1)
		} else if cfg.NerdFont {
			nfMsg = "Nerd Font icons: ON"
		} else {
			nfMsg = "Nerd Font icons: OFF (plain text mode)"
		}
	}

	// Final summary in normal terminal (after alt screen exits)
	fmt.Fprintln(os.Stderr, "")
	fmt.Fprintln(os.Stderr, "  nav setup")
	fmt.Fprintln(os.Stderr, "")
	if flow.wrapperPicked == "automatic" && flow.wrapperMsg != "" {
		fmt.Fprintln(os.Stderr, "  Wrapper:    "+flow.wrapperMsg)
	} else if flow.wrapperPicked == "manual" {
		fmt.Fprintln(os.Stderr, "  Wrapper:    add this to "+display(detectShellRC())+":")
		fmt.Fprintln(os.Stderr, "")
		fmt.Fprintln(os.Stderr, wrapperFor(detectShell()))
	}
	if nfMsg != "" {
		fmt.Fprintln(os.Stderr, "")
		fmt.Fprintln(os.Stderr, "  Settings:   "+nfMsg)
	}
	fmt.Fprintln(os.Stderr, "")
	fmt.Fprintln(os.Stderr, "  Restart your terminal to load the wrapper. Run nav --guide to practice.")
	fmt.Fprintln(os.Stderr, "")
}
