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
	if m.guide == nil || m.guide.page != moveLesson || m.guide.route.step != moveDown || m.selected != "" {
		t.Fatal("queued Enter must not skip a folder or select", m.View())
	}
}

func TestFirstRunPractice(t *testing.T) {
	m := fixture(t)
	m.offerGuide = guideUnseen()
	root := m.cwd
	special(&m, tea.KeyTab)
	if guideUnseen() || m.offerGuide || m.guide == nil || m.guide.page != moveLesson || !strings.Contains(m.View(), "~/Practice") {
		t.Fatal("invitation should open the virtual movement lesson", m.View())
	}
	learnMovement(t, &m)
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
	if special(&m, tea.KeyEnter) == nil || !m.guide.finale.active() || m.guide.route.step != routeComplete {
		t.Fatal("missing completion")
	}
	g := m.guide
	step(&m, finaleTick{g.finale.start, g.finale.start.Add(logoDuration)})
	if !strings.Contains(m.View(), "Tutorial complete") || m.guide == nil {
		t.Fatal("missing completion page", m.View())
	}
	special(&m, tea.KeyEnter)
	if !g.finale.revealing {
		t.Fatal("Enter did not reveal folders")
	}
	step(&m, finaleTick{g.finale.start, g.finale.start.Add(revealDuration)})
	if m.guide != nil || m.cwd != root || m.selected != "" || m.offerGuide {
		t.Fatal("practice did not restore browser")
	}
}

func learnMovement(t *testing.T, m *model) {
	t.Helper()
	special(m, tea.KeyDown)
	special(m, tea.KeyUp)
	if m.guide.page != browseLesson || m.guide.route.step != openFirst {
		t.Fatal("movement did not advance to the first folder", m.View())
	}
}

func followRoute(t *testing.T, m *model) {
	t.Helper()
	checkpoint := func(n practiceStep, want string) {
		t.Helper()
		if m.guide.route.step != n || !strings.Contains(ansi.Strip(m.View()), want) {
			t.Fatalf("expected %d and %q\n%s", n, want, m.View())
		}
	}
	checkpoint(openFirst, "Open the highlighted folder")
	special(m, tea.KeyRight)
	checkpoint(returnToRoot, "Go back to Practice")
	special(m, tea.KeyLeft)
	checkpoint(highlightSearch, "Select “Find a folder by name”")
	special(m, tea.KeyDown)
	checkpoint(openSearch, "Open this folder")
	special(m, tea.KeyRight)
	checkpoint(startSearch, "Search this folder")
	press(m, "/")
	checkpoint(typeHome, "Type home")
	press(m, "home")
	checkpoint(chooseHome, "Choose Home")
}

func TestGuideRouteRequiresActions(t *testing.T) {
	m := fixture(t)
	openGuide(t, &m)
	special(&m, tea.KeyEnter)
	special(&m, tea.KeyTab)
	press(&m, "?")
	special(&m, tea.KeyDown)
	special(&m, tea.KeyEnter)
	if m.guide.page != moveLesson || m.guide.route.step != moveDown {
		t.Fatal("skipped movement", m.View())
	}
	learnMovement(t, &m)
	special(&m, tea.KeyDown)
	special(&m, tea.KeyRight)
	press(&m, "/home")
	special(&m, tea.KeyEnter)
	if m.guide.route.step != openFirst || !strings.Contains(m.View(), "Return to Practice") {
		t.Fatal("missing recovery after a detour", m.View())
	}
	special(&m, tea.KeyLeft)
	special(&m, tea.KeyUp)
	for range 3 {
		press(&m, "l")
		press(&m, "h")
	}
	if m.guide.route.step != highlightSearch {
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
	if m.guide.route.step != typeHome {
		t.Fatal("paste or Enter bypassed search")
	}
	press(&m, "HOM")
	special(&m, tea.KeyEnter)
	if m.guide.route.step != typeHome || m.guide.finale.active() {
		t.Fatal("partial search skipped typing Home")
	}
	press(&m, "E")
	press(&m, "?")
	special(&m, tea.KeyDown)
	special(&m, tea.KeyRight)
	special(&m, tea.KeyShiftDown)
	special(&m, tea.KeyEnter)
	if m.guide.topicCount() != 0 || m.guide.page != jumpLesson {
		t.Fatal("partial topic counted")
	}
	press(&m, "g")
	if m.guide.topicCount() != 1 {
		t.Fatal("extra topic not tracked")
	}
	special(&m, tea.KeyShiftTab)
	if m.guide.route.query != "HOME" || m.guide.route.step != chooseHome {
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
	learnMovement(t, &m)
	followRoute(t, &m)
	special(&m, tea.KeyEnter)
	g := m.guide
	for _, size := range [][2]int{{1, 1}, {20, 5}, {29, 10}, {40, 12}, {80, 24}, {145, 55}} {
		step(&m, tea.WindowSizeMsg{Width: size[0], Height: size[1]})
		for _, dt := range []time.Duration{0, revealStart, (revealStart + revealEnd) / 2, revealEnd, logoWipe / 2, 2 * time.Second, logoDuration - time.Millisecond} {
			if step(&m, finaleTick{g.finale.start, g.finale.start.Add(dt)}) == nil {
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
			if size[0] >= 80 && strings.Contains(screen, "alpha") {
				t.Fatal("real folder shown too early", screen)
			}
			if size[0] >= 80 && dt == 2*time.Second && (!strings.Contains(screen, "Route complete") || !strings.Contains(screen, "█")) {
				t.Fatal(screen)
			}
		}
	}
	special(&m, tea.KeySpace)
	if m.guide == nil || m.guide.finale.active() || !strings.Contains(m.View(), "Tutorial complete") {
		t.Fatal("skip should stop at the reference page", m.View())
	}
	special(&m, tea.KeyEnter)
	special(&m, tea.KeySpace)
	if m.guide != nil || m.selected != "" {
		t.Fatal("skip key leaked")
	}
	openGuide(t, &m)
	if step(&m, finaleTick{g.finale.start, g.finale.start.Add(logoDuration)}) != nil || m.guide == nil {
		t.Fatal("stale timer exited a new guide")
	}
}

func TestGuideReducedMotion(t *testing.T) {
	t.Setenv("NAV_REDUCE_MOTION", "1")
	m := fixture(t)
	openGuide(t, &m)
	learnMovement(t, &m)
	followRoute(t, &m)
	special(&m, tea.KeyEnter)
	if m.guide == nil || m.guide.finale.active() || !strings.Contains(m.View(), "Tutorial complete") {
		t.Fatal("reduced motion should show help immediately", m.View())
	}
	special(&m, tea.KeyEsc)
	if m.guide != nil || m.selected != "" {
		t.Fatal("exiting completion must not select a path")
	}
}

func TestMovementTable(t *testing.T) {
	m := fixture(t)
	for _, firstRun := range []bool{true, false} {
		if firstRun {
			m.offerGuide = true
			special(&m, tea.KeyTab)
		} else {
			m = standaloneGuide()
		}
		for _, size := range [][2]int{{36, 8}, {40, 12}, {80, 24}, {130, 40}} {
			step(&m, tea.WindowSizeMsg{Width: size[0], Height: size[1]})
			v := strings.Join(strings.Fields(ansi.Strip(m.View())), " ")
			for _, row := range []string{"~/Practice", "Arrow Vim Action", "↑ k Move up", "↓ j Move down", "→ l Enter folder", "← h Parent folder"} {
				if !strings.Contains(v, row) {
					t.Fatalf("%v missing %q\n%s", size, row, v)
				}
			}
			for _, unwanted := range []string{"Shift", "⇧", "PgUp", "PgDn", "Topics", "Welcome", "!", "alpha", "~/root"} {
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
	for _, vim := range []bool{false, true} {
		openGuide(t, &m)
		move := func(arrow tea.KeyType, letter string) {
			t.Helper()
			key := tea.KeyMsg{Type: arrow}
			if vim {
				key = tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(letter)}
			}
			if step(&m, key) != nil || m.cwd != root || m.cursor != 0 || m.selected != "" {
				t.Fatal("movement escaped the virtual listing", m.View())
			}
		}
		move(tea.KeyDown, "j")
		if m.guide.route.cursor != 1 || !strings.Contains(m.View(), "↑  Move back") {
			t.Fatal("down", m.View())
		}
		move(tea.KeyUp, "k")
		if m.guide.route.cursor != 0 || !strings.Contains(m.View(), "→  Open") {
			t.Fatal("up", m.View())
		}
		move(tea.KeyRight, "l")
		if m.guide.route.folder != practiceChild || m.guide.route.step != returnToRoot || !strings.Contains(m.View(), "~/Practice/Enter this folder") {
			t.Fatal("enter folder", m.View())
		}
		move(tea.KeyLeft, "h")
		if m.guide.route.folder != practiceRoot || m.guide.route.step != highlightSearch {
			t.Fatal("return to parent", m.View())
		}
		special(&m, tea.KeyEsc)
		if m.cwd != root || m.cursor != 0 || m.selected != "" {
			t.Fatal("practice changed the original selection")
		}
	}
}

func TestPracticeFastVimMovement(t *testing.T) {
	fixture(t)
	m := standaloneGuide()
	step(&m, tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("jklhjl/home"), Paste: true})
	if m.guide.route.step != moveDown {
		t.Fatal("paste bypassed practice")
	}
	press(&m, "jklhjl/home")
	if m.guide.route.step != chooseHome || m.selected != "" || !strings.Contains(m.View(), "Search: home") {
		t.Fatal(m.View())
	}
}

func TestStandaloneGuideDefersRealListing(t *testing.T) {
	fixture(t)
	m := standaloneGuide()
	if m.Init() != nil || m.loading || !strings.Contains(m.View(), "~/Practice") || strings.Contains(m.View(), "alpha") {
		t.Fatal("tutorial opened the live directory", m.View())
	}
	learnMovement(t, &m)
	followRoute(t, &m)
	special(&m, tea.KeyShiftTab)
	special(&m, tea.KeyDown)
	special(&m, tea.KeyEnter)
	if m.guide.route.query != "home" || m.guide.route.step != chooseHome || !strings.Contains(m.View(), "1 of 5") {
		t.Fatal("revisiting the arrow table reset the search", m.View())
	}
	if m.stamp != nil || m.watching || m.job != nil {
		t.Fatal("virtual route started a filesystem job")
	}
	press(&m, "?")
	special(&m, tea.KeyDown)
	scan := special(&m, tea.KeyRight)
	if scan == nil || !m.loading || m.guide.page != jumpLesson {
		t.Fatal("extra topic did not request the live listing")
	}
	step(&m, scan())
	if !strings.Contains(m.View(), "alpha") {
		t.Fatal("missing live listing", m.View())
	}
	special(&m, tea.KeyShiftTab)
	if !strings.Contains(m.View(), "1 of 5") || strings.Contains(m.View(), "alpha") {
		t.Fatal("did not resume the search", m.View())
	}
}

func TestGuideTreeArrowsAndPicker(t *testing.T) {
	m := fixture(t)
	step(&m, tea.WindowSizeMsg{Width: 80, Height: 20})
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
	learnMovement(t, &m)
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
	step(&m, press(&m, "s")())
	next(treeLesson)
	finishTree(t, &m, press(&m, "t"))
	if press(&m, "S") != nil || press(&m, "c") != nil {
		t.Fatal("exported during tour")
	}
	finishTree(t, &m, special(&m, tea.KeyRight))
	finishTree(t, &m, special(&m, tea.KeyLeft))
	next(commandsLesson)
	press(&m, ":copy")
	special(&m, tea.KeyDown)
	if m.panel.input != "copy" || m.panel.cursor != 1 {
		t.Fatal(m.panel)
	}
	next(marksLesson)
	press(&m, "mb")
	if m.panel.kind != bookmarkList || len(m.panel.marks) != 1 {
		t.Fatal(m.View())
	}
	if _, err := os.Stat(dataPath("bookmarks.json")); !os.IsNotExist(err) {
		t.Fatal("practice saved a bookmark")
	}
	next(actionsLesson)
	for _, key := range []string{"R", "o", "c", "o", "R"} {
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
	if m.guide.topicCount() != extraTopics || m.guide.route.step != chooseHome {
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
	next, _ := m.lessonAt(sortLesson)
	m = next.(model)
	cmd := press(&m, ".")
	special(&m, tea.KeyEsc)
	step(&m, cmd())
	if m.guide != nil || m.cwd != root || m.loading {
		t.Fatal("stale visit")
	}
}

func TestGuideMoreTopicsFolder(t *testing.T) {
	m := fixture(t)
	openGuide(t, &m)
	learnMovement(t, &m)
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
	special(&m, tea.KeyDown)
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
		m.guide.finale.elapsed = (m.guide.finale.elapsed + time.Second/30) % logoDuration
		_ = m.View()
	}
}

// Compare the practice screen with a real browser pointed at an identical
// fixture. Styling, selection, scrolling and the search prompt must match
// byte for byte above the tutorial controls, including at compact sizes.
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
	learnMovement(t, &m)
	compare := func(path, search string, cursor int) {
		t.Helper()
		dir := filepath.Join(root, path)
		entries, err := os.ReadDir(dir)
		check(t, err)
		for _, icons := range []bool{false, true} {
			m.config.NerdFont = icons
			for _, size := range [][2]int{{80, 24}, {40, 14}, {34, 8}, {22, 5}} {
				step(&m, tea.WindowSizeMsg{Width: size[0], Height: size[1]})
				height := m.height
				if m.width >= 38 && m.height >= 14 {
					height = len(entries) + 2 // path, rows and status
					if path == practiceSearch.Name() {
						height++ // reserved search input
					}
				}
				real := model{cwd: dir, allEntries: entries, entries: entries, config: m.config, width: m.width, height: height}
				if search != "" {
					press(&real, "/"+search)
				}
				real.cursor = cursor
				real.fixOffset()
				want := strings.Split(real.View(), "\n")
				got := strings.Split(m.View(), "\n")
				if len(got) < len(want) || strings.Join(got[:len(want)-1], "\n") != strings.Join(want[:len(want)-1], "\n") {
					t.Fatalf("practice differs at %v icons=%t\n%s\nwant\n%s", size, icons, m.View(), real.View())
				}
				bar := ansi.Strip(strings.Join(got[len(want)-1:], "\n"))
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
	learnMovement(t, &m)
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

func TestGuidePromptsFollowCommands(t *testing.T) {
	m := fixture(t)
	openGuide(t, &m)
	learnMovement(t, &m)
	special(&m, tea.KeyEnter)
	if !strings.Contains(m.View(), "Open the highlighted folder") || m.selected != "" {
		t.Fatal("premature Enter must leave the next prompt visible", m.View())
	}
	next, _ := m.lessonAt(commandsLesson)
	m = next.(model)
	expect := func(text string) {
		t.Helper()
		if !strings.Contains(ansi.Strip(m.View()), text) {
			t.Fatalf("missing %q in %s", text, m.View())
		}
	}
	expect("Open the command palette")
	press(&m, ":")
	expect("Type copy")
	press(&m, "copy")
	descriptions := map[string]string{
		"filename": "just the name", "relative": "relative path starts",
		"c": "absolute path starts", "quoted": "keeps spaces",
	}
	for _, item := range m.panel.choices() {
		if text, ok := descriptions[item.key]; ok {
			expect(text)
			delete(descriptions, item.key)
		}
		special(&m, tea.KeyDown)
	}
	if len(descriptions) != 0 {
		t.Fatal("missing copy command", descriptions)
	}
	special(&m, tea.KeyCtrlU)
	press(&m, "zzzzz")
	expect("No matches")
	special(&m, tea.KeyEnter)
	expect("Save the highlighted folder")
	press(&m, "m")
	expect("Browse saved folders")
}

func TestGuideDetoursAndRecovery(t *testing.T) {
	m := fixture(t)
	openGuide(t, &m)
	expect := func(want practiceStep, key string) {
		t.Helper()
		r := m.guide.route
		if r.step != want || r.instruction().key != key || m.selected != "" {
			t.Fatalf("expected step %d and %q, got %+v\n%s", want, key, r, m.View())
		}
	}
	special(&m, tea.KeyRight)
	expect(moveDown, "←")
	special(&m, tea.KeyLeft)
	special(&m, tea.KeyShiftDown)
	expect(moveDown, "↑")
	special(&m, tea.KeyUp)
	expect(moveDown, "↓")
	special(&m, tea.KeyDown)
	special(&m, tea.KeyEnter)
	expect(moveUp, "↑")
	special(&m, tea.KeyUp)
	expect(openFirst, "→")
	special(&m, tea.KeyRight)
	special(&m, tea.KeyLeft)
	press(&m, "G")
	expect(highlightSearch, "↓")
	special(&m, tea.KeyUp)
	special(&m, tea.KeyRight)
	expect(highlightSearch, "←")
	special(&m, tea.KeyLeft)
	special(&m, tea.KeyUp)
	special(&m, tea.KeyDown)
	expect(openSearch, "→")
	special(&m, tea.KeyRight)
	press(&m, "/ho")
	expect(typeHome, "Type “me”")
	press(&m, "x")
	expect(typeHome, "Backspace")
	special(&m, tea.KeyTab)
	expect(typeHome, "/")
	press(&m, "/")
	special(&m, tea.KeyBackspace)
	press(&m, "me")
	expect(chooseHome, "Enter")
	special(&m, tea.KeyBackspace)
	special(&m, tea.KeyEnter)
	expect(chooseHome, "Type “e”")
	special(&m, tea.KeyLeft)
	expect(chooseHome, "→")
	special(&m, tea.KeyRight)
	expect(chooseHome, "/")
	press(&m, "/home")
	expect(chooseHome, "Enter")
	special(&m, tea.KeyEsc)
	if m.guide != nil || m.selected != "" {
		t.Fatal("detour escaped practice")
	}
}

func TestOptionalLessonsGateEachPrompt(t *testing.T) {
	m := fixture(t)
	openGuide(t, &m)
	for page := jumpLesson; int(page) < len(lessons); page++ {
		next, _ := m.lessonAt(page)
		m = next.(model)
		for _, task := range lessons[page].steps {
			special(&m, tea.KeyEnter)
			special(&m, tea.KeyTab)
			if m.guide.page != page || !m.guide.expects(task.key) || m.guide.practiced[page] ||
				strings.Contains(m.View(), "Next topic") {
				t.Fatalf("skipped %q in %s", task.key, m.View())
			}
			var cmd tea.Cmd
			switch task.key {
			case "↓":
				cmd = special(&m, tea.KeyDown)
			case "→":
				cmd = special(&m, tea.KeyRight)
			case "←":
				cmd = special(&m, tea.KeyLeft)
			case "Shift+↓":
				cmd = special(&m, tea.KeyShiftDown)
			default:
				cmd = press(&m, strings.TrimPrefix(task.key, "Type "))
			}
			if m.mode == modeTree && cmd != nil {
				finishTree(t, &m, cmd)
			} else if m.loading {
				step(&m, cmd())
			}
		}
		if !m.guide.finished() || !m.guide.practiced[page] {
			t.Fatalf("missing completion for %s\n%s", lessons[page].title, m.View())
		}
	}
}

func TestPracticePaletteAndBookmarkTypos(t *testing.T) {
	m := fixture(t)
	openGuide(t, &m)
	next, _ := m.lessonAt(commandsLesson)
	m = next.(model)
	press(&m, ":open")
	special(&m, tea.KeyDown)
	special(&m, tea.KeyEnter)
	if m.guide.finished() || !strings.Contains(m.View(), "Clear the search") {
		t.Fatal(m.View())
	}
	special(&m, tea.KeyCtrlU)
	press(&m, "copy")
	special(&m, tea.KeyDown)
	special(&m, tea.KeyEnter)
	press(&m, "m")
	press(&m, "pMwrong")
	special(&m, tea.KeyEnter)
	if m.guide.finished() || !strings.Contains(m.View(), "Browse saved folders") {
		t.Fatal(m.View())
	}
	press(&m, "b")
	if !m.guide.finished() || m.panel.kind != bookmarkList || !strings.Contains(m.View(), "nav alpha") {
		t.Fatal(m.View())
	}
}

func TestStandaloneFinaleTransition(t *testing.T) {
	t.Setenv("NAV_REDUCE_MOTION", "")
	fixture(t)
	m := standaloneGuide()
	learnMovement(t, &m)
	followRoute(t, &m)
	special(&m, tea.KeyEnter)
	g := m.guide
	title := g.finale.start
	step(&m, finaleTick{title, title.Add(2 * time.Second)})
	if m.job != nil || !strings.Contains(m.View(), "Route complete") || strings.Contains(m.View(), "alpha/") {
		t.Fatal("expected logo first", m.View())
	}
	step(&m, finaleTick{title, title.Add(logoDuration)})
	if m.job != nil || !strings.Contains(m.View(), "nav --help") || !strings.Contains(m.View(), "Search this folder") {
		t.Fatal("expected keyboard reference before live files", m.View())
	}
	special(&m, tea.KeyDown)
	if m.helpScroll != 1 {
		t.Fatal("reference did not scroll")
	}
	cmd := special(&m, tea.KeyEnter)
	if m.job == nil || m.watching || !g.finale.revealing {
		t.Fatal("missing reveal")
	}
	if step(&m, finaleTick{title, title.Add(logoDuration + time.Second)}) != nil {
		t.Fatal("late title frame restarted animation")
	}
	commands, ok := cmd().(tea.BatchMsg)
	if !ok || len(commands) != 2 {
		t.Fatal("folder preview must run concurrently with the animation")
	}
	step(&m, commands[1]())
	if m.job != nil || m.watching || m.selected != "" {
		t.Fatal("preview leaked into normal browsing")
	}
	step(&m, finaleTick{g.finale.start, g.finale.start.Add((revealStart + revealEnd) / 2)})
	if !strings.Contains(m.View(), "›››") {
		t.Fatal("missing moving edge", m.View())
	}
	step(&m, finaleTick{g.finale.start, g.finale.start.Add(revealEnd)})
	if !strings.Contains(m.View(), "alpha/") || strings.Contains(m.View(), "~/Practice") || strings.Contains(m.View(), ".hidden") {
		t.Fatal("wrong folder preview", m.View())
	}
	if step(&m, finaleTick{g.finale.start, g.finale.start.Add(revealDuration)}) == nil || m.selected != "" {
		t.Fatal("finish must quit without selecting a path")
	}
}

func TestStandaloneFinaleSkipAndReadFailure(t *testing.T) {
	fixture(t)
	for _, reduced := range []string{"1", ""} {
		t.Setenv("NAV_REDUCE_MOTION", reduced)
		m := standaloneGuide()
		learnMovement(t, &m)
		followRoute(t, &m)
		special(&m, tea.KeyEnter)
		if reduced == "1" {
			if m.job != nil || m.guide.finale.active() {
				t.Fatal("reduced motion started a listing or animation")
			}
			continue
		}
		special(&m, tea.KeySpace)
		special(&m, tea.KeyEnter)
		late := m.finaleSnapshot()
		ctx := m.job
		special(&m, tea.KeyEsc)
		step(&m, late())
		if ctx.Err() == nil || len(m.entries) != 0 || m.selected != "" {
			t.Fatal("late listing survived skip")
		}
	}
	m := standaloneGuide()
	m.cwd = filepath.Join(m.cwd, "missing")
	next, _ := m.startReveal()
	m = next.(model)
	step(&m, m.finaleSnapshot()())
	g := m.guide
	step(&m, finaleTick{g.finale.start, g.finale.start.Add(revealEnd)})
	if !strings.Contains(m.View(), "Folder unavailable") {
		t.Fatal(m.View())
	}
	if step(&m, finaleTick{g.finale.start, g.finale.start.Add(revealDuration)}) == nil || m.selected != "" {
		t.Fatal("unreadable folder stalled completion")
	}
}

func TestGuideCompletionHelpAndLinks(t *testing.T) {
	t.Setenv("NAV_REDUCE_MOTION", "1")
	m := fixture(t)
	before := m.View()
	openGuide(t, &m)
	learnMovement(t, &m)
	followRoute(t, &m)
	if !strings.Contains(m.View(), "press ? for help") {
		t.Fatal("missing help hint after search", m.View())
	}
	special(&m, tea.KeyEnter)
	view := m.View()
	for _, want := range []string{"Tutorial complete", "Open help while browsing", "nav --guide", "nav --help", "Docs", "GitHub", "Search this folder", "Browse bookmarks"} {
		if !strings.Contains(ansi.Strip(view), want) {
			t.Fatalf("missing %q on completion\n%s", want, view)
		}
	}
	if !strings.Contains(view, ansi.SetHyperlink(docsURL)) || !strings.Contains(view, ansi.SetHyperlink(projectURL)) ||
		strings.Count(view, ansi.ResetHyperlink()) != 2 {
		t.Fatal("missing or unclosed terminal link")
	}
	for _, msg := range []tea.KeyMsg{
		{Type: tea.KeyRunes, Runes: []rune("enter")},
		{Type: tea.KeyRunes, Runes: []rune("?"), Paste: true},
		{Type: tea.KeyRunes, Runes: []rune("o")},
		{Type: tea.KeyRunes, Runes: []rune("c")},
	} {
		if step(&m, msg) != nil || m.View() != view {
			t.Fatal("completion dispatched an unrelated action", msg)
		}
	}
	press(&m, "?")
	if m.mode != modeHelp || !strings.Contains(m.View(), "Commands & bookmarks") || !strings.Contains(m.View(), "nav --guide") {
		t.Fatal("completion did not open keyboard help", m.View())
	}
	special(&m, tea.KeyDown)
	if m.helpScroll != 1 {
		t.Fatal("cannot scroll help")
	}
	special(&m, tea.KeyEsc)
	if m.View() != view {
		t.Fatal("closing help did not return to completion", m.View())
	}
	special(&m, tea.KeyEnter)
	if m.guide != nil || m.View() != before || m.selected != "" {
		t.Fatal("completion leaked into the original browser", m.View())
	}
}

func TestGuideCompletionSizes(t *testing.T) {
	fixture(t)
	m := standaloneGuide()
	m.guide.route.step = routeComplete
	for _, w := range []int{1, 8, 17, 22, 36, 42, 50, 55, 60, 80, 145} {
		for _, h := range []int{1, 4, 5, 7, 8, 10, 12, 14, 24} {
			step(&m, tea.WindowSizeMsg{Width: w, Height: h})
			view := m.View()
			if !utf8.ValidString(view) || strings.Count(view, "\n") >= h {
				t.Fatalf("invalid completion frame %dx%d\n%q", w, h, view)
			}
			for _, line := range strings.Split(view, "\n") {
				if ansi.StringWidth(line) > w {
					t.Fatalf("completion overflow %dx%d %q", w, h, line)
				}
			}
			if w >= 17 && h >= 5 {
				if !strings.Contains(view, "Enter") || !strings.Contains(view, "?") ||
					!strings.Contains(view, ansi.SetHyperlink(docsURL)) ||
					!strings.Contains(view, ansi.SetHyperlink(projectURL)) ||
					strings.Count(view, ansi.ResetHyperlink()) != 2 {
					t.Fatalf("missing controls or links at %dx%d\n%q", w, h, view)
				}
			}
		}
	}
}

func TestFinaleSlowPlaybackAndLateResults(t *testing.T) {
	t.Setenv("NAV_REDUCE_MOTION", "")
	fixture(t)
	m := standaloneGuide()
	learnMovement(t, &m)
	followRoute(t, &m)
	special(&m, tea.KeyEnter)
	g := m.guide
	stale := finaleTick{g.finale.start, g.finale.start.Add(logoDuration)}
	if logoDuration+revealDuration < 7*time.Second || revealEnd-revealStart < 1500*time.Millisecond ||
		logoWipe < 700*time.Millisecond || logoSlowdown < 2 {
		t.Fatal("all phases of the animation should be slower")
	}
	step(&m, finaleTick{g.finale.start, g.finale.start.Add(4 * time.Second)})
	if !g.finale.active() || !strings.Contains(m.View(), "Skip") {
		t.Fatal("expected the slower, skippable animation")
	}
	special(&m, tea.KeySpace)
	finished := m.View()
	if m.job != nil || g.finale.active() || !strings.Contains(finished, "Tutorial complete") {
		t.Fatal("skip did not release the folder preview", finished)
	}
	step(&m, stale)
	if step(&m, finaleTick{g.finale.start, time.Now()}) != nil || m.View() != finished || m.selected != "" {
		t.Fatal("stale finale message replaced the reference screen")
	}
}
