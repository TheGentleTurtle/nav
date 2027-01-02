package main

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func benchDir(b *testing.B) string {
	d := b.TempDir()
	for i := 0; i < 10000; i++ {
		if err := os.WriteFile(filepath.Join(d, fmt.Sprintf("File-%05d", i)), nil, 0600); err != nil {
			b.Fatal(err)
		}
	}
	return d
}

func BenchmarkLoad(b *testing.B) {
	d := benchDir(b)
	for _, s := range []sortMode{sortName, sortModified, sortSize} {
		b.Run(s.label(), func(b *testing.B) {
			for b.Loop() {
				if _, err := loadDir(context.Background(), d, false, s, true); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}

func BenchmarkView(b *testing.B) {
	initStyles()
	d := benchDir(b)
	e, _ := os.ReadDir(filepath.Dir(d))
	m := model{entries: e, allEntries: e, cwd: filepath.Dir(d), height: 24, width: 80, config: defaultConfig()}
	for b.Loop() {
		_ = m.View()
	}
}

func BenchmarkFilter(b *testing.B) {
	d := benchDir(b)
	entries, err := os.ReadDir(d)
	if err != nil {
		b.Fatal(err)
	}
	for b.Loop() {
		filterEntries(context.Background(), entries, "f12")
	}
}

func BenchmarkTreeScroll(b *testing.B) {
	initStyles()
	m := model{mode: modeTree, height: 24, width: 80}
	m.acceptTree(treeResult{output: strings.Repeat("├── sample.go\n", treeMaxItems)})
	for b.Loop() {
		m.treeScroll = (m.treeScroll + 1) % m.treeMaxScroll()
		_ = m.View()
	}
}

func BenchmarkNarrowing(b *testing.B) {
	entries, err := os.ReadDir(benchDir(b))
	if err != nil {
		b.Fatal(err)
	}
	ctx := context.Background()
	_, _, prior := filterSnapshot(ctx, entries, "f12")
	for _, item := range []struct {
		name   string
		source []os.DirEntry
	}{{"full", entries}, {"incremental", prior}} {
		b.Run(item.name, func(b *testing.B) {
			for b.Loop() {
				filterSnapshot(ctx, item.source, "f123")
			}
		})
	}
}

func BenchmarkPreviewFrame(b *testing.B) {
	initStyles()
	m := model{width: 126, height: 30, preview: true, cwd: "/fixture/Projects", previewLines: strings.Split(strings.Repeat("  example text\n", 200), "\n")}
	for b.Loop() {
		_ = m.View()
	}
}

func BenchmarkCommandMenu(b *testing.B) {
	initStyles()
	for _, query := range []string{"", "copy"} {
		m := model{width: 80, height: 24, panel: panel{kind: palette, items: commands, input: query}}
		b.Run("query="+query, func(b *testing.B) {
			for b.Loop() {
				_ = m.View()
			}
		})
	}
}

// Measure key-to-content latency, including any scheduling delay, but
// exclude the terminal's own frame rate and filesystem fixture creation.
func BenchmarkPreviewSelection(b *testing.B) {
	root := b.TempDir()
	for _, name := range []string{"a", "b"} {
		if err := os.Mkdir(filepath.Join(root, name), 0700); err != nil {
			b.Fatal(err)
		}
		for i := range 1001 {
			if err := os.WriteFile(filepath.Join(root, name, fmt.Sprint(i)), nil, 0600); err != nil {
				b.Fatal(err)
			}
		}
	}
	entries, err := os.ReadDir(root)
	if err != nil {
		b.Fatal(err)
	}
	for _, cold := range []bool{true, false} {
		b.Run(map[bool]string{true: "cold", false: "repeat"}[cold], func(b *testing.B) {
			m := model{cwd: root, width: 128, height: 32, preview: true, entries: entries, allEntries: entries}
			for b.Loop() {
				if cold {
					m = model{cwd: root, width: 128, height: 32, preview: true, entries: entries, allEntries: entries}
				}
				m.cursor = 1 - m.cursor
				cmd := m.details()
				for cmd != nil {
					cmd = step(&m, cmd())
				}
				if len(m.previewLines) == 0 {
					b.Fatal("missing preview")
				}
			}
		})
	}
}
