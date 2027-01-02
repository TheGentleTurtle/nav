package main

import (
	"math"
	"os"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
)

// A single outstanding tick drives the scene. Elapsed time, rather than a
// frame count, lets slow terminals skip frames without extending the wait.
const (
	revealStart    = 200 * time.Millisecond
	revealEnd      = 2100 * time.Millisecond
	revealDuration = 3200 * time.Millisecond
	logoWipe       = 800 * time.Millisecond
	logoSlowdown   = 2
	logoDuration   = logoSlowdown * 2400 * time.Millisecond
)

type guideFinale struct {
	revealing bool
	start     time.Time
	elapsed   time.Duration
}

func (f guideFinale) active() bool { return !f.start.IsZero() }

type finaleTick struct {
	start, at time.Time
}

func nextFinaleFrame(g *guideState) tea.Cmd {
	start := g.finale.start
	return tea.Tick(time.Second/30, func(at time.Time) tea.Msg { return finaleTick{start, at} })
}

func (m model) startFinale() (tea.Model, tea.Cmd) {
	if os.Getenv("NAV_REDUCE_MOTION") == "1" {
		return m.finishPractice()
	}
	m.guide.finale = guideFinale{start: time.Now()}
	return m, nextFinaleFrame(m.guide)
}

// The title never reads the filesystem. Only Enter from the reference
// starts the handoff to the user's folders.
func (m model) startReveal() (tea.Model, tea.Cmd) {
	if os.Getenv("NAV_REDUCE_MOTION") == "1" {
		return m.exitGuide()
	}
	g := m.guide
	g.finale = guideFinale{start: time.Now(), revealing: true}
	tick := nextFinaleFrame(g)
	if !g.standalone || m.stamp != nil {
		return m, tick
	}
	// Setup and --guide start with no live listing. Read only a sample for
	// the transition, concurrently with playback, without starting a watcher.
	m.newJob()
	m.loading = true
	return m, tea.Batch(tick, m.finaleSnapshot())
}

type finaleListing struct {
	owner   *guideState
	entries []os.DirEntry
	err     error
}

func (m model) finaleSnapshot() tea.Cmd {
	return func() tea.Msg {
		entries, _, err := readEntries(m.job, m.cwd, 256, func(e os.DirEntry) bool {
			return m.showHidden || !strings.HasPrefix(e.Name(), ".")
		})
		if err == nil {
			err = sortEntries(m.job, entries, m.sortMode, m.foldersOnTop)
		}
		return finaleListing{m.guide, entries, err}
	}
}

func (m model) acceptFinaleListing(msg finaleListing) (tea.Model, tea.Cmd) {
	if m.guide == nil || msg.owner != m.guide || !m.guide.finale.revealing || m.job == nil || m.job.Err() != nil {
		return m, nil
	}
	m.cancel()
	m.job, m.cancel, m.loading = nil, nil, false
	if msg.err != nil {
		m.err = "Folder unavailable"
	} else {
		m.entries, m.allEntries = msg.entries, msg.entries
		m.fixOffset()
	}
	return m, nil
}

func (m model) updateFinale(t finaleTick) (tea.Model, tea.Cmd) {
	if m.guide == nil || t.start != m.guide.finale.start || !m.guide.finale.active() {
		return m, nil
	}
	f := &m.guide.finale
	f.elapsed = t.at.Sub(f.start)
	if f.revealing && f.elapsed >= revealDuration {
		return m.exitGuide()
	}
	if !f.revealing && f.elapsed >= logoDuration {
		return m.finishPractice()
	}
	return m, nextFinaleFrame(m.guide)
}

// Skipping, reduced motion and normal playback all lead to the same
// untimed reference page. A late snapshot or tick must never replace it.
func (m model) finishPractice() (tea.Model, tea.Cmd) {
	if m.cancel != nil {
		m.cancel()
	}
	m.job, m.cancel, m.loading = nil, nil, false
	m.guide.finale = guideFinale{}
	m.guide.route.step = routeComplete
	m.helpScroll = 0
	return m, nil
}

// Generated from macOS /usr/bin/banner -w 68 nav. Rotate its printed rows
// counterclockwise, trim blank rows and pack each '#' as one bit, left first.
// No runtime font, generator or external command is needed.
const logoWidth = 50

var logoBits = [...]uint64{
	0x3e0fe03c00e3f,
	0x3e0fe0fe03f3f,
	0x0c0781e703fbc,
	0x0c0781c307ffc,
	0x0c0f83c38787c,
	0x040f03878783c,
	0x060f03878f03c,
	0x060f07830f03c,
	0x061f07800f03c,
	0x021f07800f03c,
	0x021e07800f03c,
	0x031e07800f03c,
	0x033e079e0f03c,
	0x013c07bf0f03c,
	0x013c07ff8f03c,
	0x01bc07c38f03c,
	0x01fc07c3cf03c,
	0x00f80781cf03c,
	0x00f80781ef03c,
	0x00f80781ef03c,
	0x00f80781ef03c,
	0x00700781ef03c,
	0x00700781cf03c,
	0x007007c3cf03c,
	0x007007e78f03c,
	0x002007ff8f03c,
	0x00200fbf1f87f,
	0x00201f1e1f87f,
}

const (
	rainTail = iota
	rainBody
	rainTip
	mint
	ice
	blue
	glow
)

var finaleInk = [...]lipgloss.Style{
	tuiRenderer.NewStyle().Foreground(lipgloss.Color("23")),
	tuiRenderer.NewStyle().Foreground(lipgloss.Color("36")),
	tuiRenderer.NewStyle().Foreground(lipgloss.Color("122")),
	tuiRenderer.NewStyle().Foreground(lipgloss.Color("121")).Bold(true),
	tuiRenderer.NewStyle().Foreground(lipgloss.Color("87")).Bold(true),
	tuiRenderer.NewStyle().Foreground(lipgloss.Color("75")).Bold(true),
	tuiRenderer.NewStyle().Foreground(lipgloss.Color("15")).Bold(true),
}

// Each cell samples two rows of the generated lettering. The surrounding
// path characters fall in independent streams, leaving the logo clear.
func finaleArt(width, height, ms int) []string {
	progress := practiceRoute{step: routeComplete}.progress()
	if width < 29 || height < 10 {
		return []string{tourAccent.Render("~/nav"), tourDone.Render(progress + "  Complete")}
	}
	w, h := min(width, 100), min(height, 32)
	scale := min(1.0, float64(ms)/800)
	scale = 1 - 0.65*math.Pow(1-scale, 3)
	lw := int(float64(min(logoWidth, w-4, (h-5)*logoWidth*2/len(logoBits))) * scale)
	lh := max(1, (lw*len(logoBits)+logoWidth)/(2*logoWidth))
	left, top := (w-lw)/2, (h-lh-3)/2
	flash := (ms-750)*(w+12)/800 - 6
	caption := "✓  " + progress + "   Route complete"
	lines := make([]string, h)
	for y := range h {
		if y == top+lh+1 && ms >= 600 {
			lines[y] = tourDone.Render(strings.Repeat(" ", (w-lipgloss.Width(caption))/2) + caption)
			continue
		}
		var line, run strings.Builder
		color := rainTail
		flush := func() {
			if run.Len() > 0 {
				line.WriteString(finaleInk[color].Render(run.String()))
				run.Reset()
			}
		}
		for x := range w {
			var ch rune = ' '
			ink := color
			dx, dy := x-left, y-top
			switch {
			case dx >= 0 && dx < lw && dy >= 0 && dy < lh:
				u := dx * logoWidth / lw
				a := (2 * dy) * len(logoBits) / (2 * lh)
				b := (2*dy + 1) * len(logoBits) / (2 * lh)
				bits := (logoBits[a]>>u)&1 | ((logoBits[b]>>u)&1)<<1
				ch = [4]rune{' ', '▀', '▄', '█'}[bits]
				ink = mint + dy*3/lh
				if x+y/2 >= flash && x+y/2 < flash+4 {
					ink = glow
				}
			case x%2 == 0 && (dx < -1 || dx > lw || dy < -1 || dy > lh):
				seed := x*73 + x*x*17
				head := (ms*(21+seed%24))/1000 - seed%(h+8)
				trail := head - y
				if trail >= 0 && trail < 7 {
					const alphabet = "01/|:~.<>/"
					ch, ink = rune(alphabet[(seed+y*7+ms/160)%len(alphabet)]), rainTail
					if trail < 3 {
						ink = rainBody
					}
					if trail == 0 {
						ch, ink = '↓', rainTip
					}
				}
			}
			if ink != color {
				flush()
				color = ink
			}
			run.WriteRune(ch)
		}
		flush()
		lines[y] = line.String()
	}
	return lines
}

// A staggered sweep replaces each row in place. Cut terminal cells rather
// than bytes so wide filenames and color escapes survive the moving edge.
func (m model) sweep(from, to string, progress float64) string {
	before, after := strings.Split(from, "\n"), strings.Split(to, "\n")
	rows := make([]string, m.height)
	copy(rows, before)
	trail := finaleInk[rainTail].Render("›") + finaleInk[rainBody].Render("›") + tourAccent.Render("›")
	for y := range rows {
		next := ""
		if y < len(after) {
			next = after[y]
		}
		lag := float64(y) / float64(max(1, m.height-1))
		x := int((progress*1.5 - lag*0.5) * float64(m.width))
		switch {
		case x <= 0:
			continue
		case x >= m.width:
			rows[y] = next
		default:
			edge := max(0, x-3)
			left := padCell(ansi.Cut(next, 0, edge), edge)
			rows[y] = left + ansi.Cut(trail, max(0, 3-x), 3) + ansi.Cut(rows[y], x, m.width)
		}
	}
	return frame(strings.Join(rows, "\n"), m.width, m.height)
}

func (m model) finaleView(g *guideState) string {
	screen := m.finaleScene(g)
	if m.height < 6 || m.width < 24 {
		return screen
	}
	rows := strings.Split(screen, "\n")
	footer := ""
	if m.width >= 40 && g.finale.revealing {
		footer = tourDone.Render("  ✓ Your folders")
		if m.err != "" {
			footer = tourSoft.Render("  " + display(m.err))
		}
	}
	rows[len(rows)-1] = columns(footer, keyHint("Space", "Skip")+"  ", m.width)
	return strings.Join(rows, "\n")
}

func (m model) finaleScene(g *guideState) string {
	t := g.finale.elapsed
	if g.finale.revealing {
		under := m
		if g.original != nil {
			under = *g.original
			under.width, under.height = m.width, m.height
			under.fixOffset()
		}
		live := under.View()
		if t >= revealEnd {
			return live
		}
		// Strip hyperlinks before cutting through the reference mid-row.
		from := ansi.Strip(m.completionView())
		return m.sweep(from, live, float64(t-revealStart)/float64(revealEnd-revealStart))
	}
	// Slow the entire logo scene together, including the rain and glint.
	art := finaleArt(m.width, m.height, int((t / logoSlowdown).Milliseconds()))
	lines := make([]string, m.height)
	start := max(0, (m.height-len(art))/2)
	indent := strings.Repeat(" ", max(0, (m.width-lipgloss.Width(strings.Join(art, "\n")))/2))
	for i := 0; i < len(art) && start+i < len(lines); i++ {
		lines[start+i] = indent + art[i]
	}
	logo := frame(strings.Join(lines, "\n"), m.width, m.height)
	if t < logoWipe {
		// The final Enter has advanced the route. Fade the last visible
		// instruction, without drawing a spurious step 10 of 9.
		closing := *g
		closing.route.step = chooseHome
		practice := closing.route.browser(&m)
		return m.sweep(practice.routeView(&closing), logo, float64(t)/float64(logoWipe))
	}
	return logo
}
