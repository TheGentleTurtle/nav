package main

import (
	"fmt"
	"os"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/term"
)

const version = "1.7.2"

// Package-level styles are built before init runs. Bind them to the same
// terminal as the browser, even when the shell captures stdout.
var tuiRenderer = lipgloss.NewRenderer(os.Stderr)

func init() {
	lipgloss.SetDefaultRenderer(tuiRenderer)
}

const shellWrapper = `# --- nav - terminal directory navigator ---
nav() {
  if [ "$#" -gt 1 ] || { [ "$#" -eq 1 ] && [ "${1#-}" != "$1" ]; }; then
    command nav "$@"
    return
  fi
  local dir
  dir="$(NAV_WRAPPED=1 NAV_OUTPUT=raw command nav "$@" && printf .)" || return $?
  dir=${dir%.}
  [ -n "$dir" ] || return 0
  [ -d "$dir" ] && builtin cd -- "$dir"
}
# --- end nav ---`

const fishWrapper = `# --- nav - terminal directory navigator ---
function nav
    if test (count $argv) -gt 0
        if string match -q -- '-*' "$argv[1]"
            command nav $argv
            return
        end
    end
    set -l dir (env NAV_WRAPPED=1 NAV_OUTPUT=raw nav $argv | string collect -N)
    set -l rc $pipestatus[1]
    test "$rc" = 0; or return $rc
    test -n "$dir"; or return 0
    test -d "$dir"; and builtin cd -- "$dir"
end
# --- end nav ---`

const scrolloff = 3

func commandLineHelp() string {
	return `nav v` + version + ` — terminal directory navigator
https://getnav.dev   |   https://github.com/TheGentleTurtle/nav

Usage:
  nav                        Open the file navigator
  nav NAME                   Jump to an exact saved bookmark
  nav --guide                Practice navigating folders
  nav -h, --help             Show this help
  nav -v, --version          Print version
  nav -s, --setup            Set up your shell, icons and tutorial
  nav --uninstall --dry-run  Preview shell changes without editing files
  nav -u, --uninstall        Remove exact nav wrappers and uninstall via Homebrew
                             Keep settings and bookmarks

` + strings.Join((model{}).keyboardReference(true), "\n") + `
Settings live in ~/.config/nav/config.json. Press , to edit and S to save.
Smart Enter opens files in their default app.

More info: https://getnav.dev

Shell wrapper:
  nav requires a shell wrapper to change directories.
  Run 'nav --setup' or add this to your ~/.zshrc / ~/.bashrc:

` + shellWrapper + `

  For fish, drop this into ~/.config/fish/functions/nav.fish:

` + fishWrapper + `
`
}

func main() {
	initStyles()

	if len(os.Args) == 3 && (os.Args[1] == "--uninstall" || os.Args[1] == "-u") && os.Args[2] == "--dry-run" {
		runUninstall(true)
		return
	}
	if len(os.Args) > 2 {
		fmt.Fprintln(os.Stderr, "Expected one bookmark name or flag")
		os.Exit(1)
	}
	if len(os.Args) > 1 {
		switch os.Args[1] {
		case "--guide":
			runBrowser(standaloneGuide())
			return
		case "--help", "-h":
			fmt.Fprint(os.Stderr, commandLineHelp())
			os.Exit(0)
		case "--version", "-v":
			fmt.Fprintf(os.Stderr, "nav v%s\n", version)
			os.Exit(0)
		case "--setup", "-s":
			runSetup()
			os.Exit(0)
		case "--uninstall", "-u":
			runUninstall(false)
			return
		default:
			if !strings.HasPrefix(os.Args[1], "-") {
				if os.Getenv("NAV_WRAPPED") != "1" || os.Getenv("NAV_OUTPUT") != "raw" {
					fmt.Fprintln(os.Stderr, "Run nav --setup and restart the shell for bookmark jumps")
					os.Exit(1)
				}
				path, err := bookmarkTarget(os.Args[1])
				if err != nil {
					fmt.Fprintln(os.Stderr, display(err.Error()))
					os.Exit(1)
				}
				outputPath(path)
				return
			}
			fmt.Fprintf(os.Stderr, "Unknown flag: %s\nRun 'nav --help' for usage.\n", display(os.Args[1]))
			os.Exit(1)
		}
	}

	if os.Getenv("NAV_WRAPPED") != "1" {
		// If the wrapper is already in the shell config, remind the user to restart
		rcFile := detectShellRC()
		if content, err := readRegular(rcFile); err == nil && strings.Contains(string(content), "NAV_WRAPPED") {
			fmt.Fprintf(os.Stderr, "  nav wrapper is installed. Restart your terminal to load %s\n", display(rcFile))
			os.Exit(0)
		}
		runSetup()
		os.Exit(0)
	}

	m := initialModel()
	m.offerGuide = guideUnseen()
	runBrowser(m)
}

func standaloneGuide() model {
	// The core tutorial is virtual. Read a live listing only for an
	// optional topic or the transition at the end of practice.
	m := browserDefaults()
	m.guide = &guideState{standalone: true}
	return m
}

func runBrowser(m model) {
	standalone := m.guide != nil
	opts := []tea.ProgramOption{tea.WithOutput(os.Stderr), tea.WithAltScreen()}
	var initial tea.Model = m
	if !standalone && term.IsTerminal(os.Stdin.Fd()) && term.IsTerminal(os.Stderr.Fd()) {
		initial = terminalBrowser{m, os.Stderr}
		opts = append(opts, tea.WithInput(&terminalInput{File: os.Stdin}))
	}
	p := tea.NewProgram(initial, opts...)

	result, err := p.Run()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}

	if t, ok := result.(terminalBrowser); ok {
		result = t.model
	}
	final := result.(model)
	if !standalone && final.selected != "" {
		outputPath(final.selected)
	}
}

func outputPath(path string) {
	if os.Getenv("NAV_OUTPUT") != "raw" {
		if strings.HasSuffix(path, "\n") || (detectShell() == "fish" && strings.Contains(path, "\n")) {
			fmt.Fprintln(os.Stderr, "Run nav --setup to support newline paths")
			os.Exit(1)
		}
		path += "\n"
	}
	if _, err := fmt.Fprint(os.Stdout, path); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
