package main

import (
	"os"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"
)

func setupStepMsg(m *setupFlowModel, msg tea.Msg) tea.Cmd {
	next, cmd := m.Update(msg)
	*m = next.(setupFlowModel)
	return cmd
}

func TestSetupOpensPracticeAfterReinstall(t *testing.T) {
	fixture(t)
	t.Setenv("SHELL", "/bin/zsh")
	check(t, markGuideSeen())
	check(t, replaceFile(configPath(), nil, []byte(`{"nerd_font":false,"future":42}`)))
	check(t, replaceFile(dataPath("bookmarks.json"), nil, []byte("{}\n")))
	m := setupFlowModel{nerdFont: loadConfig().NerdFont}
	setupStepMsg(&m, tea.WindowSizeMsg{Width: 75, Height: 22})
	if view := m.View(); !strings.Contains(view, "~/.zshrc") || !strings.Contains(view, "Automatic") {
		t.Fatal(view)
	}
	enter := tea.KeyMsg{Type: tea.KeyEnter}
	setupStepMsg(&m, enter)
	if m.cursor != 1 || !strings.Contains(m.View(), "Plain text") {
		t.Fatal(m.View())
	}
	setupStepMsg(&m, enter)
	if m.step != stepTutorial || m.practice != nil || !strings.Contains(m.View(), "nav --guide") {
		t.Fatal("missing tutorial choice", m.View())
	}
	if setupStepMsg(&m, enter) != nil || m.err != nil || m.practice == nil {
		t.Fatalf("guide did not start after opting in: %v", m.err)
	}
	g := m.practice.(model)
	if !g.guide.standalone || g.width != 75 || g.height != 22 || !strings.Contains(m.View(), "Arrow") || !strings.Contains(m.View(), "~/Practice") {
		t.Fatal(m.View())
	}
	setupStepMsg(&m, enter)
	if !strings.Contains(m.View(), "Enter this folder") {
		t.Fatal(m.View())
	}
	quit := setupStepMsg(&m, tea.KeyMsg{Type: tea.KeyEsc})
	if quit == nil || m.practice.(model).selected != "" {
		t.Fatal("practice did not exit safely")
	}
	if contents(t, detectShellRC()) != shellWrapper+"\n" || loadConfig().NerdFont ||
		!strings.Contains(contents(t, configPath()), `"future": 42`) ||
		contents(t, dataPath("bookmarks.json")) != "{}\n" {
		t.Fatal("unexpected changes after setup")
	}
}

func TestSetupCancelManualAndInvalidConfig(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	t.Setenv("SHELL", "/bin/fish")
	m := setupFlowModel{width: 80, height: 24}
	enter := tea.KeyMsg{Type: tea.KeyEnter}
	setupStepMsg(&m, tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("enter")})
	if m.step != stepWrapper {
		t.Fatal("typed text started setup")
	}
	setupStepMsg(&m, enter)
	setupStepMsg(&m, tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("y"), Paste: true})
	if quit := setupStepMsg(&m, tea.KeyMsg{Type: tea.KeyEsc}); quit == nil || m.practice != nil {
		t.Fatal("could not cancel")
	}
	setupStepMsg(&m, enter) // late input cannot undo cancellation
	for _, path := range []string{configPath(), dataPath("guide-seen"), detectShellRC()} {
		if _, err := os.Stat(path); !os.IsNotExist(err) {
			t.Fatalf("unexpected write to %s", path)
		}
	}
	check(t, replaceFile(configPath(), nil, []byte("{")))
	m = setupFlowModel{width: 80, height: 24}
	setupStepMsg(&m, enter)
	setupStepMsg(&m, enter)
	if m.err == nil || m.practice != nil || contents(t, configPath()) != "{" {
		t.Fatal("invalid config should stop setup")
	}
	if _, err := os.Stat(detectShellRC()); !os.IsNotExist(err) {
		t.Fatal("wrapper written before checking settings")
	}

	t.Setenv("HOME", t.TempDir())
	m = setupFlowModel{width: 80, height: 24}
	setupStepMsg(&m, tea.KeyMsg{Type: tea.KeyDown})
	setupStepMsg(&m, enter)
	if !strings.Contains(m.View(), "nav.fish") {
		t.Fatal(m.View())
	}
	setupStepMsg(&m, tea.WindowSizeMsg{Width: 110, Height: 36})
	if !strings.Contains(m.View(), "function nav") {
		t.Fatal("missing manual preview", m.View())
	}
	setupStepMsg(&m, enter)
	setupStepMsg(&m, tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("y")})
	if m.step != stepTutorial || m.practice != nil {
		t.Fatal("skipped tutorial choice")
	}
	setupStepMsg(&m, tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("y")})
	if m.err != nil || !m.manual || m.practice == nil || !loadConfig().NerdFont {
		t.Fatal("manual setup failed", m.err)
	}
	if _, err := os.Stat(detectShellRC()); !os.IsNotExist(err) {
		t.Fatal("manual setup edited Fish config")
	}
}

func TestSetupResize(t *testing.T) {
	t.Setenv("SHELL", "/bin/fish")
	for _, page := range []setupStep{stepWrapper, stepShowManual, stepNerdFont, stepTutorial} {
		m := setupFlowModel{step: page}
		for _, size := range [][2]int{{0, 0}, {1, 1}, {24, 4}, {25, 5}, {34, 9}, {40, 15}, {56, 18}, {80, 24}, {120, 45}} {
			w, h := size[0], size[1]
			setupStepMsg(&m, tea.WindowSizeMsg{Width: w, Height: h})
			view := m.View()
			if view != "" && strings.Count(view, "\n") >= h {
				t.Fatal(size, view)
			}
			for _, line := range strings.Split(view, "\n") {
				if ansi.StringWidth(line) > w {
					t.Fatalf("%v overflowed: %s", size, line)
				}
			}
			escape := "Esc Cancel"
			if page == stepTutorial {
				escape = "Esc Skip"
				if w >= 24 && !strings.Contains(view, "nav --guide") {
					t.Fatalf("%v missing replay command: %s", size, view)
				}
			}
			if w >= 25 && (!strings.Contains(view, "Enter") || !strings.Contains(view, escape)) {
				t.Fatalf("%v missing controls: %s", size, view)
			}
		}
	}
}

func TestSetupSkipKeepsInstallation(t *testing.T) {
	for _, skip := range []tea.KeyMsg{{Type: tea.KeyEsc}, {Type: tea.KeyRunes, Runes: []rune("n")}, {Type: tea.KeyEnter}} {
		t.Run(skip.String(), func(t *testing.T) {
			t.Setenv("HOME", t.TempDir())
			t.Setenv("SHELL", "/bin/zsh")
			m := setupFlowModel{width: 80, height: 24}
			setupStepMsg(&m, tea.KeyMsg{Type: tea.KeyEnter})
			if strings.Contains(m.View(), "notes.txt") || strings.Contains(m.View(), "tutorial") {
				t.Fatal("unexpected clutter in icon picker", m.View())
			}
			setupStepMsg(&m, tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("n")})
			if m.step != stepTutorial || m.practice != nil || !strings.Contains(m.View(), "3 / 3") {
				t.Fatal(m.View())
			}
			setupStepMsg(&m, tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("y"), Paste: true})
			if skip.Type == tea.KeyEnter {
				setupStepMsg(&m, tea.KeyMsg{Type: tea.KeyDown})
			}
			if setupStepMsg(&m, skip) == nil || m.practice != nil || m.err != nil {
				t.Fatal("skipping tutorial did not exit setup")
			}
			if contents(t, detectShellRC()) != shellWrapper+"\n" || loadConfig().NerdFont {
				t.Fatal("skipping changed setup")
			}
		})
	}
}

func TestSetupChoicesAndFontSample(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	t.Setenv("SHELL", "/bin/zsh")
	m := setupFlowModel{width: 100, height: 28, nerdFont: true}
	view := ansi.Strip(m.View())
	if !strings.HasPrefix(view, "  \n  nav") || strings.ContainsAny(view, "╭╰│") ||
		!strings.Contains(view, "Add nav to ~/.zshrc") || !strings.Contains(view, "Show code") {
		t.Fatal("unexpected shell page", view)
	}
	setupStepMsg(&m, tea.KeyMsg{Type: tea.KeyEnter})
	for _, size := range [][2]int{{80, 24}, {25, 5}, {40, 10}, {100, 28}} {
		setupStepMsg(&m, tea.WindowSizeMsg{Width: size[0], Height: size[1]})
		raw := m.View()
		plain := ansi.Strip(raw)
		if !strings.Contains(plain, "Nerd Font") || !strings.Contains(plain, "Plain text") {
			t.Fatalf("%v missing icon choice\n%s", size, plain)
		}
		for _, icon := range []string{iconFolder, iconFile, iconGit} {
			if strings.Count(plain, icon) != 1 {
				t.Fatalf("%v missing fallback glyph %q in %q", size, icon, plain)
			}
			large := "\x1b]66;s=4:w=2;" + icon + "\x1b\\"
			if strings.Contains(raw, large) != (size[1] >= 12) {
				t.Fatalf("%v invalid scaled sample %q", size, raw)
			}
		}
		if size[0] >= 80 {
			lines := strings.Split(plain, "\n")
			if !strings.Contains(plain, "See icons? Either works.") || !strings.Contains(plain, "See a box? Choose this.") {
				t.Fatal(plain)
			}
			for _, line := range lines {
				if strings.Contains(line, "See a box?") && !strings.Contains(line, "Plain text") {
					t.Fatal("missing icon advice detached from its choice", line)
				}
			}
		}
	}
	if _, err := os.Stat(detectShellRC()); !os.IsNotExist(err) {
		t.Fatal("icon test must not change the shell")
	}
}
