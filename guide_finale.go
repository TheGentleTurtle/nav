package main

import (
	"math"
	"os"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

// A single outstanding tick drives the scene. Elapsed time, rather than a
// frame count, lets slow terminals skip frames without extending the wait.
const (
	finaleDuration = 2200 * time.Millisecond
	revealStart    = 1750 * time.Millisecond
)

type guideFinale struct {
	start   time.Time
	elapsed time.Duration
}

func (f guideFinale) active() bool { return !f.start.IsZero() }

type finaleTick struct {
	owner *guideState
	at    time.Time
}

func nextFinaleFrame(g *guideState) tea.Cmd {
	return tea.Tick(time.Second/30, func(at time.Time) tea.Msg { return finaleTick{g, at} })
}

func (m model) startFinale() (tea.Model, tea.Cmd) {
	if os.Getenv("NAV_REDUCE_MOTION") == "1" {
		return m.exitGuide()
	}
	m.guide.finale = guideFinale{start: time.Now()}
	return m, nextFinaleFrame(m.guide)
}

func (m model) updateFinale(t finaleTick) (tea.Model, tea.Cmd) {
	if m.guide == nil || t.owner != m.guide || !m.guide.finale.active() {
		return m, nil
	}
	f := &m.guide.finale
	f.elapsed = t.at.Sub(f.start)
	if f.elapsed >= finaleDuration {
		return m.exitGuide()
	}
	return m, nextFinaleFrame(m.guide)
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

func (m model) finaleView(g *guideState) string {
	t := g.finale.elapsed
	art := finaleArt(m.width, m.height, int(t.Milliseconds()))
	lines := make([]string, m.height)
	start := max(0, (m.height-len(art))/2)
	indent := strings.Repeat(" ", max(0, (m.width-lipgloss.Width(strings.Join(art, "\n")))/2))
	for i := 0; i < len(art) && start+i < len(lines); i++ {
		lines[start+i] = indent + art[i]
	}
	if t >= revealStart {
		// Reveal the original selection top down, using the current window size.
		under := m
		if g.original != nil {
			under = *g.original
			under.width, under.height = m.width, m.height
			under.fixOffset()
		} else if g.standalone {
			under = g.route.browser(&m)
		}
		n := min(m.height, int((t-revealStart)*time.Duration(m.height)/(finaleDuration-revealStart)))
		copy(lines[:n], strings.Split(under.View(), "\n"))
		if n < m.height {
			lines[n] = tourAccent.Render(strings.Repeat("─", m.width))
		}
	}
	return frame(strings.Join(lines, "\n"), m.width, m.height)
}
