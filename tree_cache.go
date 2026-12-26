package main

import (
	"context"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
)

// Each open tree owns its listings. Options are applied after reading, so
// changing format, depth or visibility does not invalidate directory reads.
// Closing the tree or explicitly refreshing drops the whole snapshot.
type treeCache struct {
	mu      sync.Mutex
	dirs    map[string]*treeFolder
	entries int
	workers chan struct{}
}

type treeFolder struct {
	ready    chan struct{}
	entries  []treeEntry
	err      error
	overflow bool
}

type treeEntry struct {
	name, folded               string
	dir, link, hidden, ignored bool
}

func newTreeCache() *treeCache {
	return &treeCache{dirs: make(map[string]*treeFolder), workers: make(chan struct{}, 5)}
}

// A nil ready channel indicates a finished read. Only speculative reads
// run in goroutines. Foreground reads can always proceed, even on deep trees.
func (c *treeCache) folder(ctx context.Context, path string, prefetch bool) *treeFolder {
	c.mu.Lock()
	if prior := c.dirs[path]; prior != nil {
		ready := prior.ready
		c.mu.Unlock()
		if !prefetch && ready != nil {
			select {
			case <-ctx.Done():
				return &treeFolder{err: ctx.Err()}
			case <-ready:
			}
			// A previous depth or visibility change may have cancelled the reader.
			if prior.err == context.Canceled {
				return c.folder(ctx, path, false)
			}
		}
		return prior
	}
	if ctx.Err() != nil {
		c.mu.Unlock()
		return &treeFolder{err: ctx.Err()}
	}
	if prefetch {
		if c.entries >= treeMaxItems || len(c.dirs) >= 8192 {
			c.mu.Unlock()
			return nil
		}
		select {
		case c.workers <- struct{}{}:
		default:
			c.mu.Unlock()
			return nil
		}
	}
	f := &treeFolder{ready: make(chan struct{})}
	c.dirs[path] = f
	c.mu.Unlock()
	load := func() {
		f.read(ctx, path)
		c.mu.Lock()
		if f.err != nil || f.overflow || c.entries+len(f.entries) > treeMaxItems || len(c.dirs) > 8192 {
			delete(c.dirs, path)
		} else {
			c.entries += len(f.entries)
		}
		close(f.ready)
		f.ready = nil
		c.mu.Unlock()
	}
	if prefetch {
		go func() { defer func() { <-c.workers }(); load() }()
		return nil
	}
	load()
	return f
}

func (f *treeFolder) read(ctx context.Context, path string) {
	// The parent listing may have gone stale since the tree was opened.
	info, err := os.Lstat(path)
	if err != nil {
		f.err = err
		return
	}
	if !info.IsDir() {
		f.err = &os.PathError{Op: "tree", Path: path, Err: os.ErrInvalid}
		return
	}
	dir, err := os.Open(path)
	if err != nil {
		f.err = err
		return
	}
	defer dir.Close()
	for ctx.Err() == nil {
		batch, err := dir.ReadDir(512)
		if len(f.entries)+len(batch) > treeMaxItems {
			// The bounded fallback filters before applying the visible-entry cap.
			f.entries = nil
			f.overflow = true
			return
		}
		if f.entries == nil {
			f.entries = make([]treeEntry, 0, len(batch))
		}
		for _, e := range batch {
			f.entries = append(f.entries, makeTreeEntry(e))
		}
		if err == io.EOF {
			break
		}
		if err != nil {
			f.err = err
			return
		}
	}
	if f.err = ctx.Err(); f.err == nil {
		sortTreeEntries(f.entries)
	}
}

func makeTreeEntry(e os.DirEntry) treeEntry {
	name := e.Name()
	link := e.Type()&os.ModeSymlink != 0
	return treeEntry{name, strings.ToLower(name), e.IsDir() && !link, link, strings.HasPrefix(name, "."), treeIgnored[name]}
}

func sortTreeEntries(entries []treeEntry) {
	slices.SortFunc(entries, func(a, b treeEntry) int {
		if a.dir != b.dir {
			if a.dir {
				return -1
			}
			return 1
		}
		if a.folded != b.folded {
			return strings.Compare(a.folded, b.folded)
		}
		return strings.Compare(a.name, b.name)
	})
}

func (o treeOptions) visible(e treeEntry) bool {
	return (o.includeHidden || !e.hidden) && (!o.skipIgnored || !e.ignored) && (o.includeFiles || e.dir)
}

func (tb *treeBuilder) listing(path string, limit int) ([]treeEntry, bool, error) {
	if tb.cache == nil {
		tb.cache = newTreeCache()
	}
	f := tb.cache.folder(tb.ctx, path, false)
	if !f.overflow {
		return f.entries, false, f.err
	}
	raw, more, err := readEntries(tb.ctx, path, limit, func(e os.DirEntry) bool { return tb.opts.visible(makeTreeEntry(e)) })
	entries := make([]treeEntry, len(raw))
	for i, e := range raw {
		entries[i] = makeTreeEntry(e)
	}
	sortTreeEntries(entries)
	return entries, more, err
}

// Keep a short lookahead into sibling directories. Never open ignored,
// hidden, symlinked or depth-excluded subtrees speculatively.
func (tb *treeBuilder) lookAhead(path string, entries []treeEntry, start int) int {
	for start < len(entries) && entries[start].dir {
		e := entries[start]
		start++
		if tb.opts.visible(e) {
			tb.cache.folder(tb.ctx, filepath.Join(path, e.name), true)
			break
		}
	}
	return start
}
