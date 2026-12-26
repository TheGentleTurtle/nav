package main

import (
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
	press(&m, "j")
	press(&m, "g")
	next(browseLesson)
	step(&m, press(&m, "l")())
	if m.cwd != filepath.Join(cwd, "alpha") {
		t.Fatal("did not use live folder")
	}
	next(findLesson)
	press(&m, "/chi")
	if m.filter != "chi" || len(m.entries) != 1 {
		t.Fatal(m.View())
	}
	next(previewLesson)
	press(&m, "p")
	if !m.preview {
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
	if m.panel.input != "copy" {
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
	special(&m, tea.KeySpace)
	if !m.settingsChanged() {
		t.Fatal("no settings practice")
	}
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
