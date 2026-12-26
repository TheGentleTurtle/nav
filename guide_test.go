package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
	"unicode/utf8"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"
)

func openGuide(t *testing.T, m *model) {
	t.Helper()
	next, _ := m.startGuide(moveLesson)
	*m = next.(model)
}

func TestFirstRunAndDismissal(t *testing.T) {
	m := fixture(t)
	m.offerGuide = guideUnseen()
	if !strings.Contains(m.View(), "Tab Practice") {
		t.Fatal(m.View())
	}
	special(&m, tea.KeyDown)
	if !m.offerGuide || m.cursor != 1 {
		t.Fatal("first-run table blocked navigation")
	}
	special(&m, tea.KeyEsc)
	if guideUnseen() || m.guide != nil || m.offerGuide {
		t.Fatal("offer not dismissed")
	}
	press(&m, "!")
	special(&m, tea.KeyTab)
	if m.guide != nil || strings.Contains(m.View(), "guide") {
		t.Fatal("regular browsing has a guide shortcut")
	}
	for _, c := range commands {
		if c.key == "!" || strings.Contains(c.label, "guide") {
			t.Fatal("unexpected guide command", c)
		}
	}
	press(&m, "/!")
	if m.filter != "!" {
		t.Fatal("lost punctuation in search")
	}
}

func TestCustomGuideAliasStillLoads(t *testing.T) {
	m := fixture(t)
	check(t, replaceFile(dataPath("keys.json"), nil, []byte(`{"v":"p","x":"!"}`)))
	keys, err := loadShortcuts()
	check(t, err)
	m.shortcuts = keys
	press(&m, "x")
	if m.guide == nil || m.guide.page != moveLesson || keys["v"] != "p" {
		t.Fatal("existing user shortcuts were lost")
	}
}

func TestFirstRunEnterStillSelects(t *testing.T) {
	m := fixture(t)
	m.offerGuide = guideUnseen()
	target := m.target()
	special(&m, tea.KeyEnter)
	if m.guide != nil || m.selected != target || guideUnseen() {
		t.Fatal("selection intercepted", m.View())
	}
}

func TestFirstRunQueuedPractice(t *testing.T) {
	m := fixture(t)
	m = initialModel()
	m.offerGuide = guideUnseen()
	cmd := m.Init()
	special(&m, tea.KeyTab)
	special(&m, tea.KeyEnter)
	step(&m, cmd())
	if m.guide == nil || m.guide.page != browseLesson || m.guide.route.done != 0 || m.selected != "" {
		t.Fatal("queued Enter must not skip a folder or select", m.View())
	}
}

func TestFirstRunPractice(t *testing.T) {
	m := fixture(t)
	m.offerGuide = guideUnseen()
	root := m.cwd
	special(&m, tea.KeyTab)
	if guideUnseen() || m.offerGuide || m.guide == nil || m.guide.page != browseLesson {
		t.Fatal("table should lead directly into browsing")
	}
	special(&m, tea.KeyShiftTab)
	if m.guide.page != moveLesson {
		t.Fatal("previous lesson")
	}
	special(&m, tea.KeyEnter)
	t.Setenv("NAV_REDUCE_MOTION", "")
	followRoute(t, &m)
	if m.cwd != root || m.selected != "" {
		t.Fatal("practice changed the real directory")
	}
	if special(&m, tea.KeyEnter) == nil || !m.guide.finale.active() || m.guide.route.done != 4 {
		t.Fatal("missing completion")
	}
	g := m.guide
	step(&m, finaleTick{g, g.finale.start.Add(finaleDuration)})
	if m.guide != nil || m.cwd != root || m.selected != "" || m.offerGuide {
		t.Fatal("practice did not restore browser")
	}
}

func followRoute(t *testing.T, m *model) {
	t.Helper()
	checkpoint := func(n int, want string) {
		t.Helper()
		if m.guide.route.done != n || !strings.Contains(ansi.Strip(m.View()), want) {
			t.Fatalf("expected %d and %q\n%s", n, want, m.View())
		}
	}
	checkpoint(0, "Enter this folder/")
	special(m, tea.KeyRight)
	checkpoint(1, "Go to the parent folder")
	special(m, tea.KeyLeft)
	checkpoint(2, "Find a folder by name")
	special(m, tea.KeyDown)
	special(m, tea.KeyRight)
	checkpoint(2, "Search for Home")
	press(m, "/home")
	checkpoint(3, "Choose Home and finish")
}

func TestGuideRouteRequiresActions(t *testing.T) {
	m := fixture(t)
	openGuide(t, &m)
	special(&m, tea.KeyEnter)
	special(&m, tea.KeyDown)
	special(&m, tea.KeyRight)
	special(&m, tea.KeyEnter)
	if m.guide.route.done != 0 || m.guide.route.folder != practiceRoot {
		t.Fatal("skipped parent exercise")
	}
	special(&m, tea.KeyUp)
	for range 3 {
		press(&m, "l")
		press(&m, "h")
	}
	if m.guide.route.done != 2 {
		t.Fatal("duplicate credit")
	}
	press(&m, "j")
	press(&m, "l")
	press(&m, "/世界")
	special(&m, tea.KeyBackspace)
	if m.guide.route.query != "世" || !strings.Contains(m.View(), "Backspace") {
		t.Fatal(m.View())
	}
	special(&m, tea.KeyCtrlU)
	step(&m, tea.KeyMsg{Type: tea.KeyRunes, Paste: true, Runes: []rune("home")})
	special(&m, tea.KeyEnter)
	if m.guide.route.done != 2 {
		t.Fatal("paste or Enter bypassed search")
	}
	press(&m, "HOME")
	press(&m, "?")
	special(&m, tea.KeyDown)
	special(&m, tea.KeyRight)
	special(&m, tea.KeyShiftDown)
	if m.guide.topicCount() != 1 {
		t.Fatal("extra topic not tracked")
	}
	special(&m, tea.KeyShiftTab)
	if m.guide.route.query != "HOME" || m.guide.route.done != 3 {
		t.Fatal("lost progress after topic")
	}
	press(&m, "enter")
	special(&m, tea.KeyEnter)
	if m.guide.finale.active() {
		t.Fatal("completed without selecting Home")
	}
	special(&m, tea.KeyEsc)
	if m.guide != nil || m.selected != "" {
		t.Fatal("escaping the route must cancel")
	}
}

func TestGuideFinaleFrames(t *testing.T) {
	t.Setenv("NAV_REDUCE_MOTION", "")
	m := fixture(t)
	openGuide(t, &m)
	special(&m, tea.KeyEnter)
	followRoute(t, &m)
	special(&m, tea.KeyEnter)
	g := m.guide
	for _, size := range [][2]int{{1, 1}, {20, 5}, {29, 10}, {40, 12}, {80, 24}, {145, 55}} {
		step(&m, tea.WindowSizeMsg{Width: size[0], Height: size[1]})
		for _, dt := range []time.Duration{0, time.Second, revealStart, finaleDuration - time.Millisecond} {
			if step(&m, finaleTick{g, g.finale.start.Add(dt)}) == nil {
				t.Fatal("animation stopped early")
			}
			screen := m.View()
			if !utf8.ValidString(screen) || strings.Count(screen, "\n") >= m.height {
				t.Fatalf("invalid frame %v", size)
			}
			for _, line := range strings.Split(screen, "\n") {
				if ansi.StringWidth(line) > m.width {
					t.Fatalf("%v overflow %q", size, line)
				}
			}
			if size[0] >= 80 && dt == time.Second && (!strings.Contains(screen, "Route complete") || !strings.Contains(screen, "█")) {
				t.Fatal(screen)
			}
		}
	}
	special(&m, tea.KeyEnter)
	if m.guide != nil || m.selected != "" {
		t.Fatal("skip key leaked")
	}
	openGuide(t, &m)
	if step(&m, finaleTick{g, g.finale.start.Add(finaleDuration)}) != nil || m.guide == nil {
		t.Fatal("stale timer exited a new guide")
	}
}

func TestGuideReducedMotion(t *testing.T) {
	t.Setenv("NAV_REDUCE_MOTION", "1")
	m := fixture(t)
	openGuide(t, &m)
	special(&m, tea.KeyEnter)
	followRoute(t, &m)
	special(&m, tea.KeyEnter)
	if m.guide != nil || m.selected != "" {
		t.Fatal("reduced motion should return immediately")
	}
}

func TestMovementTable(t *testing.T) {
	m := fixture(t)
	for _, firstRun := range []bool{true, false} {
		m.offerGuide = firstRun
		if !firstRun {
			openGuide(t, &m)
		}
		for _, size := range [][2]int{{36, 8}, {40, 12}, {80, 24}, {130, 40}} {
			step(&m, tea.WindowSizeMsg{Width: size[0], Height: size[1]})
			v := strings.Join(strings.Fields(ansi.Strip(m.View())), " ")
			for _, row := range []string{"Arrow Vim Action", "↑ k Move up", "↓ j Move down", "→ l Enter folder", "← h Parent folder"} {
				if !strings.Contains(v, row) {
					t.Fatalf("%v missing %q\n%s", size, row, v)
				}
			}
			for _, unwanted := range []string{"Shift", "⇧", "PgUp", "PgDn", "Topics", "Welcome", "!"} {
				if strings.Contains(v, unwanted) {
					t.Fatalf("unexpected %q\n%s", unwanted, v)
				}
			}
		}
	}
}

func TestGuideMovementKeys(t *testing.T) {
	m := fixture(t)
	root := m.cwd
	openGuide(t, &m)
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
	openGuide(t, &m)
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
	openGuide(t, &m)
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
	followRoute(t, &m)
	press(&m, "?")
	special(&m, tea.KeyDown)
	special(&m, tea.KeyRight)
	if m.guide.page != jumpLesson || !strings.Contains(m.View(), "Shift+↓") {
		t.Fatal("missing long-list topic")
	}
	special(&m, tea.KeyShiftDown)
	if m.cursor != 10%len(m.entries) {
		t.Fatal("ten-row jump")
	}
	press(&m, "g")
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
	next(browseLesson)
	if m.guide.topicCount() != extraTopics || m.guide.route.done != 3 {
		t.Fatal("practice counts did not survive optional lessons")
	}
	special(&m, tea.KeyEsc)
	if m.guide != nil || m.cwd != cwd || m.config != config || m.selected != "" || m.showHidden != config.ShowHidden || m.preview || m.mode != modeNormal {
		t.Fatal("browser state leaked")
	}
	if _, err := os.Stat(filepath.Dir(configPath())); !os.IsNotExist(err) {
		t.Fatal("practice wrote to home")
	}
}

func TestTourBounds(t *testing.T) {
	m := fixture(t)
	openGuide(t, &m)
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
	openGuide(t, &m)
	root := m.cwd
	cmd := press(&m, "l")
	special(&m, tea.KeyEsc)
	step(&m, cmd())
	if m.guide != nil || m.cwd != root || m.loading {
		t.Fatal("stale visit")
	}
}

func TestGuideMoreTopicsFolder(t *testing.T) {
	m := fixture(t)
	openGuide(t, &m)
	special(&m, tea.KeyEnter)
	special(&m, tea.KeyUp)
	special(&m, tea.KeyRight)
	if !m.guide.menu || m.guide.focus != int(jumpLesson) {
		t.Fatal(m.View())
	}
	special(&m, tea.KeyDown)
	special(&m, tea.KeyRight)
	special(&m, tea.KeyDown)
	if m.guide.topicCount() != 0 {
		t.Fatal("walking past a preview did not enable it")
	}
	press(&m, "p")
	press(&m, "p")
	press(&m, "?")
	special(&m, tea.KeyUp)
	special(&m, tea.KeyUp)
	special(&m, tea.KeyRight)
	if m.guide.page != browseLesson || m.guide.route.cursor != 2 || m.guide.topicCount() != 1 || !strings.Contains(m.View(), "1/8") {
		t.Fatal(m.View())
	}
}

func BenchmarkGuideFinale(b *testing.B) {
	m := model{width: 80, height: 24, guide: &guideState{finale: guideFinale{start: time.Now()}}}
	for b.Loop() {
		m.guide.finale.elapsed = (m.guide.finale.elapsed + time.Second/30) % revealStart
		_ = m.View()
	}
}

// Compare the practice screen with a real browser pointed at an identical
// fixture. Styling, selection, scrolling and the search prompt must match
// byte for byte. Only the keyboard hint on the last line changes.
func TestPracticeUsesBrowserRows(t *testing.T) {
	m := fixture(t)
	root := filepath.Join(os.Getenv("HOME"), "Practice")
	for _, path := range []string{
		"Enter this folder/Go to the parent folder", "More topics",
		"Find a folder by name/Archive", "Find a folder by name/Documents",
		"Find a folder by name/Home", "Find a folder by name/Photos",
		"Find a folder by name/Projects",
	} {
		check(t, os.MkdirAll(filepath.Join(root, path), 0700))
	}
	openGuide(t, &m)
	special(&m, tea.KeyEnter)
	compare := func(path, search string, cursor int) {
		t.Helper()
		dir := filepath.Join(root, path)
		entries, err := os.ReadDir(dir)
		check(t, err)
		for _, icons := range []bool{false, true} {
			m.config.NerdFont = icons
			for _, size := range [][2]int{{80, 24}, {34, 8}, {22, 5}} {
				step(&m, tea.WindowSizeMsg{Width: size[0], Height: size[1]})
				real := model{cwd: dir, allEntries: entries, entries: entries, config: m.config, width: m.width, height: m.height}
				if search != "" {
					press(&real, "/"+search)
				}
				real.cursor = cursor
				real.fixOffset()
				want := strings.Split(real.View(), "\n")
				got := strings.Split(m.View(), "\n")
				if len(got) != len(want) || strings.Join(got[:len(got)-1], "\n") != strings.Join(want[:len(want)-1], "\n") {
					t.Fatalf("practice differs at %v icons=%t\n%s\nwant\n%s", size, icons, m.View(), real.View())
				}
				bar := ansi.Strip(got[len(got)-1])
				if strings.Contains(bar, "…") || (m.width >= 30 && !strings.Contains(bar, m.guide.route.progress())) {
					t.Fatal("clipped hint or missing progress", m.View())
				}
			}
		}
	}
	compare("", "", 0)
	special(&m, tea.KeyRight)
	compare("Enter this folder", "", 0)
	special(&m, tea.KeyLeft)
	special(&m, tea.KeyDown)
	compare("", "", 1)
	special(&m, tea.KeyRight)
	press(&m, "G")
	compare("Find a folder by name", "", 4)
	press(&m, "/home")
	compare("Find a folder by name", "home", 0)
}

func TestPracticeDoesNotOpenRealDirectory(t *testing.T) {
	m := fixture(t)
	before := m.View()
	home := os.Getenv("HOME")
	real := filepath.Join(home, "Practice")
	check(t, os.Mkdir(real, 0700))
	check(t, os.WriteFile(filepath.Join(real, "private"), []byte("untouched"), 0600))
	openGuide(t, &m)
	special(&m, tea.KeyEnter)
	for _, key := range []string{"~", "o", "R", "c", "t", "p", "M", ":", "S", " "} {
		if press(&m, key) != nil || m.selected != "" {
			t.Fatal("practice dispatched a real action", key)
		}
	}
	press(&m, "?")
	view := ansi.Strip(m.View())
	if !strings.Contains(view, "~/Practice") || strings.Contains(view, "alpha") || strings.Contains(view, "private") {
		t.Fatal("topic picker exposed live files", view)
	}
	special(&m, tea.KeyEsc)
	followRoute(t, &m)
	special(&m, tea.KeyTab)
	if m.guide.route.editing || !strings.Contains(m.View(), "1 of 5") {
		t.Fatal("Tab did not accept search", m.View())
	}
	special(&m, tea.KeyEsc)
	if m.View() != before || m.selected != "" || contents(t, filepath.Join(real, "private")) != "untouched" {
		t.Fatal("practice did not restore browser", m.View())
	}
	entries, err := os.ReadDir(real)
	check(t, err)
	if len(entries) != 1 {
		t.Fatal("practice created real folders")
	}
}
