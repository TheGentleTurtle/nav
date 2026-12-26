package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
)

func fakeBrew(t *testing.T) string {
	t.Helper()
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("PATH", home)
	script := "#!/bin/sh\nprintf '%s' \"$*\" > \"$HOME/called\"\n"
	check(t, os.WriteFile(filepath.Join(home, "brew"), []byte(script), 0700))
	return home
}

func TestUninstallPreviewAndExactRemoval(t *testing.T) {
	home := fakeBrew(t)
	blocks := map[string]string{
		".zshrc": shellWrapper, ".bashrc": legacyShellWrapper, ".profile": rawShellWrapper,
		".config/fish/config.fish": legacyFishWrapper, ".config/fish/functions/nav.fish": fishWrapper,
	}
	const before, after = "# Before\n\n", "\n# After\n"
	for name, block := range blocks {
		check(t, replaceFile(filepath.Join(home, name), nil, []byte(before+block+"\n"+after)))
	}
	unrelated := filepath.Join(home, ".bash_profile")
	custom := "nav() { echo NAV_WRAPPED; }\n"
	check(t, replaceFile(unrelated, nil, []byte(custom)))
	check(t, replaceFile(dataPath("bookmarks.json"), nil, []byte("keep me")))
	check(t, saveConfig(defaultConfig()))
	saved := contents(t, configPath())
	check(t, uninstall(true))
	for name, block := range blocks {
		if contents(t, filepath.Join(home, name)) != before+block+"\n"+after {
			t.Fatal("preview modified", name)
		}
	}
	if _, err := os.Stat(filepath.Join(home, "called")); !os.IsNotExist(err) {
		t.Fatal("preview ran brew")
	}
	check(t, uninstall(false))
	if contents(t, filepath.Join(home, "called")) != "uninstall thegentleturtle/tap/nav" {
		t.Fatal("wrong Homebrew command")
	}
	for name := range blocks {
		if contents(t, filepath.Join(home, name)) != before+after {
			t.Fatal("lost surrounding bytes in", name)
		}
	}
	if contents(t, unrelated) != custom || contents(t, configPath()) != saved || contents(t, dataPath("bookmarks.json")) != "keep me" {
		t.Fatal("uninstall changed unrelated data")
	}
}

func TestUninstallRefusesBeforeFirstEdit(t *testing.T) {
	home := fakeBrew(t)
	first := filepath.Join(home, ".zshrc")
	last := filepath.Join(home, ".profile")
	check(t, replaceFile(first, nil, []byte(shellWrapper)))
	refused := func() {
		t.Helper()
		for _, preview := range []bool{true, false} {
			if uninstall(preview) == nil || contents(t, first) != shellWrapper {
				t.Fatal("failed to preflight every shell file")
			}
		}
		if _, err := os.Stat(filepath.Join(home, "called")); !os.IsNotExist(err) {
			t.Fatal("uninstall ran Homebrew")
		}
	}
	for _, modified := range []string{
		" " + shellWrapper, shellWrapper + " ", shellWrapper + "\n" + shellWrapper,
		strings.Replace(shellWrapper, "local dir", "local  dir", 1),
		strings.ReplaceAll(shellWrapper, "\n", "\r\n"), fishWrapper, "# --- end nav ---",
	} {
		check(t, os.WriteFile(last, []byte(modified), 0600))
		refused()
		if contents(t, last) != modified {
			t.Fatal("changed an edited block")
		}
	}
	check(t, os.Symlink(first, filepath.Join(home, ".bashrc")))
	refused()
}

func TestUninstallHelpIsReadOnly(t *testing.T) {
	m := fixture(t)
	press(&m, "?")
	if !strings.Contains(m.View(), "nav --uninstall") {
		t.Fatal(m.View())
	}
	special(&m, tea.KeyEsc)
	press(&m, ":uninstall")
	if !strings.Contains(m.View(), "How to uninstall nav") {
		t.Fatal(m.View())
	}
	for range 2 {
		if special(&m, tea.KeyEnter) != nil || m.panel.kind != uninstallHelp ||
			!strings.Contains(m.View(), "nav --uninstall --dry-run") {
			t.Fatal(m.View())
		}
	}
	special(&m, tea.KeyEsc)
	if m.panel.kind != closed || m.selected != "" {
		t.Fatal("could not return to directory")
	}
}

func TestUninstallRechecksBeforeReplacing(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	path := filepath.Join(home, ".config/fish/functions/nav.fish")
	check(t, replaceFile(path, nil, []byte(rawFishWrapper)))
	edits, err := planWrapperRemovals()
	check(t, err)
	if len(edits) != 1 || len(edits[0].data) != 0 {
		t.Fatal("expected a complete match at EOF")
	}
	changed := rawFishWrapper + "\n# added while checking"
	check(t, os.WriteFile(path, []byte(changed), 0600))
	if edits[0].apply() == nil || contents(t, path) != changed {
		t.Fatal("overwrote a concurrent change")
	}
}
