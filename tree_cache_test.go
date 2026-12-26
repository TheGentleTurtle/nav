package main

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
)

func finishTree(t *testing.T, m *model, cmd tea.Cmd) {
	t.Helper()
	for cmd != nil {
		msg := cmd()
		if _, ok := msg.(treeProgress); ok {
			if m.treeOutput != "" {
				t.Fatal("partial tree was exportable")
			}
		}
		cmd = step(m, msg)
	}
	if m.treeOutput == "" {
		t.Fatal("no final tree")
	}
}

func TestTreeSnapshotAndRefresh(t *testing.T) {
	m := fixture(t)
	dir := m.target()
	check(t, os.WriteFile(filepath.Join(dir, "a.go"), nil, 0600))
	check(t, os.WriteFile(filepath.Join(dir, ".hidden"), nil, 0600))
	check(t, os.Mkdir(filepath.Join(dir, "vendor"), 0700))
	finishTree(t, &m, press(&m, "t"))
	first := m.treeOutput
	if first != "alpha/\n├── child/\n└── a.go\n" {
		t.Fatal(first)
	}
	check(t, os.WriteFile(filepath.Join(dir, "later"), nil, 0600))
	finishTree(t, &m, press(&m, "m"))
	if m.treeOutput != "- alpha/\n  - child/\n  - a\\.go\n" {
		t.Fatal(m.treeOutput)
	}
	if press(&m, "m") != nil || m.treeOutput != first {
		t.Fatal("repeat view was rebuilt")
	}
	finishTree(t, &m, press(&m, "."))
	if !strings.Contains(m.treeOutput, ".hidden") || strings.Contains(m.treeOutput, "later") {
		t.Fatal(m.treeOutput)
	}
	finishTree(t, &m, press(&m, "i"))
	if !strings.Contains(m.treeOutput, "vendor/") {
		t.Fatal(m.treeOutput)
	}
	finishTree(t, &m, press(&m, "f"))
	if strings.Contains(m.treeOutput, "a.go") {
		t.Fatal(m.treeOutput)
	}
	finishTree(t, &m, press(&m, "f"))
	finishTree(t, &m, press(&m, "r"))
	if !strings.Contains(m.treeOutput, "later") {
		t.Fatal("refresh missed new file")
	}
	press(&m, "q")
	if m.treeCache != nil || len(m.treeViews) != 0 {
		t.Fatal("retained tree cache")
	}
}

func TestProgressCancellationAndExport(t *testing.T) {
	m := fixture(t)
	for i := range 120 {
		check(t, os.WriteFile(filepath.Join(m.target(), fmt.Sprint(i)), nil, 0600))
	}
	cmd := press(&m, "t")
	msg := cmd()
	progress, ok := msg.(treeProgress)
	if !ok || len(progress.lines) < 2 {
		t.Fatalf("expected progress, got %T", msg)
	}
	next := step(&m, progress)
	if m.treeOutput != "" || press(&m, "c") != nil || press(&m, "S") != nil {
		t.Fatal("partial export")
	}
	press(&m, "q")
	step(&m, next())
	if m.treeOutput != "" || m.treeLines != nil {
		t.Fatal("cancelled build published")
	}
	finishTree(t, &m, press(&m, "t"))
	if m.treeCount != 121 || len(m.treeLines) != 122 {
		t.Fatal(m.treeCount)
	}
}

func TestTreeParallelOptions(t *testing.T) {
	m := fixture(t)
	for i := range 24 {
		dir := filepath.Join(m.cwd, fmt.Sprintf("D%03d", i))
		check(t, os.MkdirAll(filepath.Join(dir, "nested"), 0700))
		check(t, os.WriteFile(filepath.Join(dir, "sample.go"), nil, 0600))
	}
	cache := newTreeCache()
	var wg sync.WaitGroup
	for i := range 16 {
		opts := treeOptionsFromConfig(m.cwd, m.config)
		opts.depth = -1
		opts.includeFiles = i%2 == 0
		opts.includeHidden = i%3 == 0
		if i%4 < 2 {
			opts.format = "md"
		}
		wg.Add(1)
		go func() {
			defer wg.Done()
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			if i%5 == 0 {
				cancel()
			}
			r := cache.build(ctx, opts, nil)
			if ctx.Err() != nil {
				if r.output != "" {
					t.Error("cancelled result")
				}
				return
			}
			expected := buildTree(context.Background(), opts)
			if r.output != expected.output || r.count != expected.count {
				t.Errorf("inconsistent view %d", i)
			}
		}()
	}
	wg.Wait()
}

func TestTreeDepthAndStaleLink(t *testing.T) {
	m := fixture(t)
	opts := treeOptionsFromConfig(m.cwd, m.config)
	cache := newTreeCache()
	cache.build(context.Background(), opts, nil)
	if len(cache.dirs) != 1 {
		t.Fatal("read below depth boundary")
	}
	dir := m.target()
	check(t, os.Rename(dir, dir+"-moved"))
	check(t, os.Symlink(dir+"-moved", dir))
	opts.depth = -1
	got := cache.build(context.Background(), opts, nil)
	if strings.Contains(got.output, "child/") || !strings.Contains(got.output, "unreadable") {
		t.Fatal(got.output)
	}
}
