package main

import (
	"fmt"
	"os"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

const version = "1.6.0"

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

const helpText = `nav v` + version + ` — terminal directory navigator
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

Navigation:
  ↑ ↓                  Move up or down one row (cursor wraps)
  → / ←                Enter folder / go to parent
  Vim keys             h = ←   j = ↓   k = ↑   l = →
  g / G                Top / bottom
  PgUp / PgDn          Move one page
  Shift+↑ / Shift+↓    Move ten rows (K up, J down)
  r                    Refresh
  Ctrl+C               Quit from any mode
  ~                    Jump to home directory

Action:
  n                    Create a folder here
  N (Shift+n)          Rename the selected file or folder
  enter                cd (folder = into; file = current dir)
  space                cd into current directory (ignore cursor)
  o                    Open in default app
  R                    Reveal selected item in Finder
  t                    Show file tree (interactive)
  c                    Copy path to clipboard

View:
  :                    Search commands
  m + letter           Bookmark current folder
  M                    Save named bookmark
  ' + letter           Jump to quick bookmark
  b                    Browse bookmarks
  p                    Toggle preview
  /                    Fuzzy search
  s                    Cycle sort: name -> modified -> size
  [.]                  Toggle hidden files

System:
  ,                    Open settings
  ?                    Open help (also accessible from settings)
  q                    Quit

Tree mode:
  ↑ ↓ or k / j         Scroll one line
  g / G                Top / bottom
  ← / →                Decrease/increase depth (0 → ∞ → 0)
  f                    Toggle files vs folders only
  .                    Toggle hidden files
  i                    Toggle skip ignored (node_modules, .git, etc.)
  m                    Toggle format: ASCII or Markdown
  r                    Refresh tree from disk
  c                    Copy tree to clipboard
  S                    Save tree to file (.txt or .md)
  esc/q                Back to file list

Settings:
  Settings persist to ~/.config/nav/config.json
  Configurable: display (hidden, folders-on-top, sort, nerd font, shortcut hints),
    behavior (smart Enter), tree defaults (depth, files, hidden, skip-ignored, format)
  Shortcut hints: none / minimal (default) / full — controls how much keyboard help
    is shown in the bottom status bars across nav, search, tree, settings, and help.
  Smart Enter: when on, Enter on a file opens it instead of cd'ing

Search mode:
  type                 Fuzzy filter files by name
  ↑ ↓                  Move cursor in results
  → / ←                Enter folder / go to parent
  / or Tab             Accept results and browse them
  enter                cd into folder (or open file with smart Enter)
  esc                  Clear filter
  backspace / Ctrl+U   Delete last character / reset query

More info: https://getnav.dev

Shell wrapper:
  nav requires a shell wrapper to change directories.
  Run 'nav --setup' or add this to your ~/.zshrc / ~/.bashrc:

` + shellWrapper + `

  For fish, drop this into ~/.config/fish/functions/nav.fish:

` + fishWrapper + `
`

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
			fmt.Fprint(os.Stderr, helpText)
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
	p := tea.NewProgram(m, tea.WithOutput(os.Stderr), tea.WithAltScreen())

	result, err := p.Run()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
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
