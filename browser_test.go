package main

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"unicode/utf8"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"
)

func check(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

func fixture(t *testing.T) model {
	t.Helper()
	home := t.TempDir()
	t.Setenv("HOME", home)
	dir := filepath.Join(home, "root")
	for _, name := range []string{"alpha/child", "世界", "bad\n\x1b[31m", ".hidden"} {
		check(t, os.MkdirAll(filepath.Join(dir, name), 0700))
	}
	check(t, os.WriteFile(filepath.Join(dir, "a file"), []byte("123"), 0600))
	t.Chdir(dir)
	m := initialModel()
	step(&m, m.Init()())
	return m
}

func step(m *model, msg tea.Msg) tea.Cmd {
	next, cmd := m.Update(msg)
	*m = next.(model)
	return cmd
}

func press(m *model, key string) tea.Cmd {
	return step(m, tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(key)})
}

func special(m *model, key tea.KeyType) tea.Cmd { return step(m, tea.KeyMsg{Type: key}) }

func TestExitIgnoresBufferedInput(t *testing.T) {
	for _, key := range []string{"enter", "space", "q", "ctrl+c"} {
		t.Run(key, func(t *testing.T) {
			m := fixture(t)
			want := ""
			switch key {
			case "enter":
				want = m.target()
				special(&m, tea.KeyEnter)
			case "space":
				want = m.cwd
				special(&m, tea.KeySpace)
			case "q":
				press(&m, "q")
			case "ctrl+c":
				special(&m, tea.KeyCtrlC)
			}
			// Bubble Tea can deliver another key before it runs tea.Quit.
			if key == "space" {
				special(&m, tea.KeyEnter)
			} else {
				special(&m, tea.KeySpace)
			}
			if m.selected != want {
				t.Fatalf("exit changed selection from %q to %q", want, m.selected)
			}
			press(&m, "m")
			if _, err := os.Stat(dataPath("bookmarks.json")); !os.IsNotExist(err) {
				t.Fatal("buffered bookmark ran after exit")
			}
		})
	}
}

func TestQueuedQuitStopsReplay(t *testing.T) {
	m := fixture(t)
	load := m.navigate(m.cwd)
	special(&m, tea.KeyDown)
	press(&m, "q")
	press(&m, "m")
	step(&m, load())
	if _, err := os.Stat(dataPath("bookmarks.json")); !os.IsNotExist(err) || m.selected != "" {
		t.Fatal("queued bookmark ran after quit")
	}
}

func TestSearchAndBrowse(t *testing.T) {
	m := fixture(t)
	press(&m, "G")
	start := m.target()
	press(&m, "/")
	step(&m, tea.KeyMsg{Type: tea.KeyRunes, Paste: true, Runes: []rune("世界x")})
	if special(&m, tea.KeyEnter) != nil || m.selected != "" {
		t.Fatal("empty match selected")
	}
	special(&m, tea.KeyBackspace)
	special(&m, tea.KeyBackspace)
	if m.filter != "世" || len(m.entries) != 1 {
		t.Fatal(m.filter, len(m.entries))
	}
	special(&m, tea.KeyTab)
	cmd := press(&m, "s")
	step(&m, cmd())
	if m.filtering || m.filter != "世" || filepath.Base(m.target()) != "世界" {
		t.Fatal(m.View())
	}
	special(&m, tea.KeyEsc)
	if m.target() != start || m.matchIndices != nil {
		t.Fatal(m.View())
	}
	press(&m, "/a file")
	if m.filter != "a file" || len(m.entries) != 1 {
		t.Fatal(m.View())
	}
}

func TestNavigationRecovery(t *testing.T) {
	m := fixture(t)
	root := m.cwd
	cmd := press(&m, "l")
	step(&m, cmd())
	if m.cwd != filepath.Join(root, "alpha") {
		t.Fatal(m.cwd)
	}
	cmd = press(&m, "h")
	step(&m, cmd())
	if m.cwd != root || m.entries[m.cursor].Name() != "alpha" {
		t.Fatal(m.View())
	}
	cmd = press(&m, "l")
	special(&m, tea.KeyEsc)
	step(&m, cmd())
	if m.cwd != root || m.loading {
		t.Fatal("late result replaced cancelled scan")
	}
	check(t, os.Rename(m.target(), filepath.Join(root, "moved")))
	cmd = press(&m, "l")
	step(&m, cmd())
	if m.err == "" || m.cwd != root {
		t.Fatal("failed navigation changed directory")
	}
	cmd = press(&m, "r")
	step(&m, cmd())
	if m.err != "" {
		t.Fatal(m.err)
	}
	special(&m, tea.KeyEnter)
	if m.selected != filepath.Join(root, "bad\n\x1b[31m") {
		t.Fatalf("%q", m.selected)
	}
}

func TestLatestSearchWins(t *testing.T) {
	m := fixture(t)
	for len(m.allEntries) < 3000 {
		m.allEntries = append(m.allEntries, m.allEntries...)
	}
	press(&m, "/")
	old := press(&m, "a")
	current := press(&m, "l")
	special(&m, tea.KeyEnter)
	step(&m, old())
	if !m.searching || m.selected != "" {
		t.Fatal("accepted stale match")
	}
	step(&m, current())
	if m.selected != filepath.Join(m.cwd, "alpha") {
		t.Fatal(m.selected)
	}
}

func TestResize(t *testing.T) {
	initStyles()
	m := fixture(t)
	for len(m.entries) < 100 {
		m.entries = append(m.entries, m.entries...)
	}
	m.allEntries = m.entries
	m.settingsDraft = m.config
	m.settingsCursor = 13
	m.treeLines = strings.Split(strings.Repeat("長い名前\n", 100), "\n")
	for _, mode := range []viewMode{modeNormal, modeHelp, modeSettings, modeTree} {
		m.mode = mode
		for _, w := range []int{0, 1, 2, 5, 14, 31, 80} {
			for _, h := range []int{1, 2, 3, 5, 20, 8} {
				step(&m, tea.WindowSizeMsg{Width: w, Height: h})
				if mode == modeNormal {
					press(&m, "G")
					special(&m, tea.KeyPgUp)
				}
				if m.cursor < m.offset || m.cursor >= m.offset+m.viewportHeight() {
					t.Fatal("cursor out of view")
				}
				screen := m.View()
				if !utf8.ValidString(screen) || strings.Count(screen, "\n") >= h {
					t.Fatalf("%dx%d %q", w, h, screen)
				}
				for _, line := range strings.Split(screen, "\n") {
					if ansi.StringWidth(line) > w {
						t.Fatalf("%dx%d %q", w, h, line)
					}
				}
			}
		}
	}
}

func TestTree(t *testing.T) {
	m := fixture(t)
	check(t, os.Symlink(m.cwd, filepath.Join(m.cwd, "link")))
	check(t, os.Mkdir(filepath.Join(m.cwd, "node_modules"), 0700))
	opts := treeOptionsFromConfig(m.cwd, m.config)
	tree := buildTree(context.Background(), opts)
	if tree.count != 5 || strings.Contains(tree.output, "child") || !strings.Contains(tree.output, "bad\\n\\x1b[31m") {
		t.Fatal(tree.output)
	}
	opts.depth = -1
	opts.format = "md"
	tree = buildTree(context.Background(), opts)
	if tree.count != 6 || !strings.Contains(tree.output, "child/") || strings.ContainsAny(tree.output, "\x1b\r") {
		t.Fatal(tree.output)
	}
	old := press(&m, "t")
	current := press(&m, "m")
	step(&m, old())
	if m.treeOutput != "" {
		t.Fatal("stale tree")
	}
	step(&m, current())
	if !strings.HasPrefix(m.treeOutput, "- ") {
		t.Fatal(m.treeOutput)
	}
	press(&m, "q")
	if m.treeLines != nil || m.treeOutput != "" {
		t.Fatal("retained tree")
	}
}

type counted struct {
	os.DirEntry
	calls int
}

func (e *counted) Info() (os.FileInfo, error) { e.calls++; return e.DirEntry.Info() }

func TestMetadataBudget(t *testing.T) {
	m := fixture(t)
	for i, e := range m.entries {
		m.entries[i] = &counted{DirEntry: e}
	}
	for _, mode := range []sortMode{sortName, sortModified, sortSize} {
		check(t, sortEntries(context.Background(), m.entries, mode, true))
		_ = m.View()
		for _, e := range m.entries {
			c := e.(*counted)
			want := 1
			if mode == sortName || mode == sortSize && e.IsDir() {
				want = 0
			}
			if c.calls != want {
				t.Fatalf("%s: %d calls, want %d", e.Name(), c.calls, want)
			}
			c.calls = 0
		}
	}
}

func TestDisplay(t *testing.T) {
	if got := display("\xff\r\n\t\x1b\u202e\\"); got != "\\xff\\r\\n\\t\\x1b\\u202e\\\\" {
		t.Fatalf("%q", got)
	}
}

func TestQueuedInputAndCancelledReload(t *testing.T) {
	m := fixture(t)
	cmd := press(&m, ".")
	special(&m, tea.KeyEsc)
	step(&m, cmd())
	if m.showHidden || m.loading || len(m.entries) != 4 {
		t.Fatal("cancelled hidden toggle affected snapshot")
	}
	cmd = press(&m, "r")
	press(&m, "/世界")
	special(&m, tea.KeyEnter)
	step(&m, cmd())
	if m.selected != filepath.Join(m.cwd, "世界") {
		t.Fatalf("queued selection %q", m.selected)
	}
}

func TestSettingsHelpAndFailure(t *testing.T) {
	m := fixture(t)
	press(&m, ",")
	special(&m, tea.KeySpace)
	press(&m, "?")
	press(&m, "q")
	if m.mode != modeSettings || !m.settingsDraft.ShowHidden {
		t.Fatal("lost draft")
	}
	check(t, os.MkdirAll(configPath(), 0700))
	press(&m, "S")
	press(&m, "y")
	if m.mode != modeSettings || m.err == "" || m.config.ShowHidden {
		t.Fatal("save failure applied draft")
	}
}

func TestSymlinksAndResizeFocus(t *testing.T) {
	m := fixture(t)
	check(t, os.Symlink("alpha", filepath.Join(m.cwd, "link")))
	cmd := press(&m, "r")
	step(&m, cmd())
	press(&m, "/link/")
	cmd = press(&m, "l")
	step(&m, cmd())
	if filepath.Base(m.cwd) != "link" || len(m.entries) != 1 {
		t.Fatal(m.View())
	}
	press(&m, ",")
	press(&m, "k")
	step(&m, tea.WindowSizeMsg{Width: 42, Height: 4})
	if !strings.Contains(m.View(), "Reset all") {
		t.Fatal(m.View())
	}
}

func TestSortOrderAndHidden(t *testing.T) {
	m := fixture(t)
	check(t, os.WriteFile(filepath.Join(m.cwd, "large"), []byte("abcdefg"), 0600))
	entries, err := loadDir(context.Background(), m.cwd, true, sortSize, true)
	check(t, err)
	if len(entries) != 6 || entries[0].Name() != ".hidden" || entries[4].Name() != "large" {
		t.Fatal(entries)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := loadDir(ctx, m.cwd, false, sortName, true); err != context.Canceled {
		t.Fatal(err)
	}
}

func TestTreeBudgetKeepsQueuedSiblings(t *testing.T) {
	m := fixture(t)
	tb := treeBuilder{ctx: context.Background(), opts: treeOptionsFromConfig(m.cwd, m.config), count: treeMaxItems - 4}
	tb.opts.depth = -1
	tb.walk(m.cwd, "", 0)
	if !tb.omitted || tb.count != treeMaxItems || !strings.Contains(tb.out.String(), "a file") {
		t.Fatal(tb.count, tb.out.String())
	}
}
