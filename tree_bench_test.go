package main

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

// 200 folders and 20,000 files. Fixture creation is outside the timed region.
func treeFixture(b *testing.B) treeOptions {
	root := b.TempDir()
	for d := range 200 {
		path := filepath.Join(root, fmt.Sprintf("Package_%03d", d))
		if err := os.Mkdir(path, 0700); err != nil {
			b.Fatal(err)
		}
		for i := range 100 {
			if err := os.WriteFile(filepath.Join(path, fmt.Sprintf("Sample_%03d.go", i)), nil, 0600); err != nil {
				b.Fatal(err)
			}
		}
	}
	return treeOptions{root: root, depth: -1, includeFiles: true, skipIgnored: true, format: "ascii"}
}

func BenchmarkTreeBuild(b *testing.B) {
	opts := treeFixture(b)
	ctx := context.Background()
	for _, format := range []string{"ascii", "md"} {
		opts.format = format
		b.Run(format, func(b *testing.B) {
			for b.Loop() {
				if r := buildTree(ctx, opts); r.count != 20200 {
					b.Fatal(r.count)
				}
			}
		})
	}
}

func BenchmarkTreeOptions(b *testing.B) {
	opts := treeFixture(b)
	cache := newTreeCache()
	ctx := context.Background()
	ascii := cache.build(ctx, opts, nil)
	opts.format = "md"
	b.Run("reuse-listings", func(b *testing.B) {
		for b.Loop() {
			if cache.build(ctx, opts, nil).count != 20200 {
				b.Fatal("lost rows")
			}
		}
	})
	m := model{mode: modeTree, tree: opts, treeCache: cache, height: 24, width: 80}
	m.acceptTree(cache.build(ctx, opts, nil))
	m.tree.format = "ascii"
	m.acceptTree(ascii)
	b.Run("repeat-view", func(b *testing.B) {
		for b.Loop() {
			next, cmd := m.updateTree("m")
			m = next.(model)
			if cmd != nil || m.treeCount != 20200 {
				b.Fatal("cache miss")
			}
		}
	})
}
