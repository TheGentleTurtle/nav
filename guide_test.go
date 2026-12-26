package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"unicode/utf8"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"
)

func TestWelcomeAndReplay(t *testing.T) {
	m := fixture(t)
	m.offerGuide = guideUnseen()
	if !strings.Contains(m.View(), "Welcome to nav") {
		t.Fatal(m.View())
	}
	special(&m, tea.KeyEsc)
	if guideUnseen() || m.guide != nil || m.offerGuide {
		t.Fatal("offer not dismissed")
	}
	press(&m, ":")
	press(&m, "guide")
	special(&m, tea.KeyEnter)
	if m.guide == nil {
		t.Fatal("missing palette action")
	}
	press(&m, "?")
	press(&m, "j")
	special(&m, tea.KeyEnter)
	if m.guide.page != browseLesson || m.guide.menu {
		t.Fatal("lesson picker")
	}
	special(&m, tea.KeyShiftTab)
	if m.guide.page != moveLesson {
		t.Fatal("previous lesson")
	}
	special(&m, tea.KeyEsc)
	if m.guide != nil || m.selected != "" {
		t.Fatal("guide did not return to list")
	}
}

func TestGuideMovementKeys(t *testing.T) {
	m := fixture(t)
	root := m.cwd
	press(&m, "!")
	screen := ansi.Strip(m.View())
	for _, label := range []string{"arrow keys", "Vim", "h = ←", "j = ↓", "k = ↑", "l = →"} {
		if !strings.Contains(screen, label) {
			t.Fatalf("missing %q on first card\n%s", label, screen)
		}
	}
	for _, size := range [][2]int{{36, 8}, {40, 12}, {80, 24}} {
		step(&m, tea.WindowSizeMsg{Width: size[0], Height: size[1]})
		if v := ansi.Strip(m.View()); !strings.Contains(v, "Vim") || !strings.Contains(v, "arrow keys") {
			t.Fatalf("%v lost key choices\n%s", size, v)
		}
	}
	for _, vim := range []bool{false, true} {
		move := func(arrow tea.KeyType, letter string) tea.Cmd {
			if vim {
				return press(&m, letter)
			}
			return special(&m, arrow)
		}
		move(tea.KeyDown, "j")
		if m.cursor != 1 {
			t.Fatal("down")
		}
		move(tea.KeyUp, "k")
		step(&m, move(tea.KeyRight, "l")())
		if m.cwd != filepath.Join(root, "alpha") || m.guide.page != moveLesson {
			t.Fatal("enter folder", m.View())
		}
		step(&m, move(tea.KeyLeft, "h")())
		if m.cwd != root || m.cursor != 0 || m.selected != "" {
			t.Fatal("return to parent", m.View())
		}
	}
	press(&m, "G")
	if special(&m, tea.KeyRight) != nil || !strings.Contains(m.guide.feedback, "←") {
		t.Fatal("expected a safe arrow hint for a file", m.View())
	}
	special(&m, tea.KeyEsc)
	if m.cwd != root || m.cursor != 0 || m.selected != "" {
		t.Fatal("practice changed the original selection")
	}
}

func TestGuideTreeArrowsAndPicker(t *testing.T) {
	m := fixture(t)
	for i := range 16 {
		check(t, os.WriteFile(filepath.Join(m.target(), fmt.Sprintf("item%02d", i)), nil, 0600))
	}
	press(&m, "!")
	press(&m, "?")
	special(&m, tea.KeyDown)
	special(&m, tea.KeyLeft)
	if m.guide.menu || m.guide.page != moveLesson {
		t.Fatal("left should dismiss the picker without jumping")
	}
	press(&m, "?")
	for range treeLesson {
		special(&m, tea.KeyDown)
	}
	special(&m, tea.KeyRight)
	if m.guide.menu || m.guide.page != treeLesson {
		t.Fatal("right should open the selected topic")
	}
	special(&m, tea.KeyDown)
	if m.cursor != 1 {
		t.Fatal("cannot choose a tree root")
	}
	special(&m, tea.KeyUp)
	finishTree(t, &m, press(&m, "t"))
	finishTree(t, &m, special(&m, tea.KeyRight))
	if m.tree.depth != 1 {
		t.Fatal("right did not add a level")
	}
	finishTree(t, &m, special(&m, tea.KeyLeft))
	if m.tree.depth != 0 || strings.Contains(m.View(), "item15") {
		t.Fatal("expected last item below the visible tree", m.View())
	}
	// This tree fits the whole terminal but not the space above the card.
	for range m.treeLines {
		special(&m, tea.KeyDown)
	}
	if !strings.Contains(m.View(), "item15") {
		t.Fatal("last tree item unreachable", m.View())
	}
	special(&m, tea.KeyUp)
	if strings.Contains(m.View(), "item15") {
		t.Fatal("up did not scroll back")
	}
	step(&m, tea.WindowSizeMsg{Width: 80, Height: 45})
	if m.treeScroll != 0 || !strings.Contains(m.View(), "item15") {
		t.Fatal("tree did not adjust to resize", m.View())
	}
}

func TestGuidePracticeIsReadOnly(t *testing.T) {
	m := fixture(t)
	cwd, config := m.cwd, m.config
	press(&m, "!")
	next := func(page lesson) {
		t.Helper()
		special(&m, tea.KeyEnter)
		if m.guide == nil || m.guide.page != page {
			t.Fatalf("expected lesson %d", page)
		}
	}
	special(&m, tea.KeyDown)
	special(&m, tea.KeyUp)
	next(browseLesson)
	step(&m, special(&m, tea.KeyRight)())
	if m.cwd != filepath.Join(cwd, "alpha") {
		t.Fatal("did not use live folder")
	}
	step(&m, special(&m, tea.KeyLeft)())
	next(findLesson)
	press(&m, "/a")
	special(&m, tea.KeyDown)
	if m.filter != "a" || m.cursor != 1 {
		t.Fatal(m.View())
	}
	press(&m, "/")
	special(&m, tea.KeyUp)
	if m.filtering || m.cursor != 0 {
		t.Fatal("cannot browse accepted matches")
	}
	next(previewLesson)
	press(&m, "p")
	special(&m, tea.KeyDown)
	if !m.preview || m.cursor != 1 {
		t.Fatal("no preview")
	}
	next(sortLesson)
	step(&m, press(&m, ".")())
	next(treeLesson)
	finishTree(t, &m, press(&m, "t"))
	if press(&m, "S") != nil || press(&m, "c") != nil {
		t.Fatal("exported during tour")
	}
	next(commandsLesson)
	press(&m, ":copy")
	special(&m, tea.KeyDown)
	if m.panel.input != "copy" || m.panel.cursor != 1 {
		t.Fatal(m.panel)
	}
	next(marksLesson)
	press(&m, "mp")
	if !strings.Contains(m.guide.feedback, "Would save") {
		t.Fatal(m.guide.feedback)
	}
	press(&m, "Mproject")
	if m.panel.input != "project" {
		t.Fatal(m.panel)
	}
	next(actionsLesson)
	for _, key := range []string{"R", "o", "c"} {
		if press(&m, key) != nil {
			t.Fatal("external action escaped")
		}
	}
	next(settingsLesson)
	press(&m, ",")
	special(&m, tea.KeyDown)
	special(&m, tea.KeyRight)
	if m.settingsCursor != 1 || !m.settingsChanged() {
		t.Fatal("no settings practice")
	}
	special(&m, tea.KeyLeft)
	if m.settingsChanged() {
		t.Fatal("cannot reverse the change")
	}
	special(&m, tea.KeySpace)
	press(&m, "S")
	press(&m, "y")
	next(finishLesson)
	special(&m, tea.KeyEnter)
	if m.guide != nil || m.cwd != cwd || m.config != config || m.selected != "" || m.showHidden != config.ShowHidden || m.preview || m.mode != modeNormal {
		t.Fatal("browser state leaked")
	}
	if _, err := os.Stat(filepath.Dir(configPath())); !os.IsNotExist(err) {
		t.Fatal("practice wrote to home")
	}
}

func TestTourBounds(t *testing.T) {
	m := fixture(t)
	press(&m, "!")
	for i := range lessons {
		next, _ := m.lessonAt(lesson(i))
		m = next.(model)
		for _, menu := range []bool{true, false} {
			m.guide.menu = menu
			for _, size := range [][2]int{{1, 1}, {17, 5}, {36, 8}, {38, 12}, {60, 10}, {66, 19}, {125, 30}} {
				step(&m, tea.WindowSizeMsg{Width: size[0], Height: size[1]})
				screen := m.View()
				if !utf8.ValidString(screen) || strings.Count(screen, "\n") >= m.height {
					t.Fatalf("%v %q", size, screen)
				}
				for _, line := range strings.Split(screen, "\n") {
					if ansi.StringWidth(line) > m.width {
						t.Fatalf("%v %q", size, line)
					}
				}
			}
		}
	}
}

func TestGuideExitDropsLateWork(t *testing.T) {
	m := fixture(t)
	press(&m, "!")
	special(&m, tea.KeyEnter)
	root := m.cwd
	cmd := press(&m, "l")
	special(&m, tea.KeyEsc)
	step(&m, cmd())
	if m.guide != nil || m.cwd != root || m.loading {
		t.Fatal("stale visit")
	}
}
