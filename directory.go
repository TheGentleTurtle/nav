package main

import (
	"cmp"
	"context"
	"io"
	"os"
	"slices"
	"strings"

	"github.com/sahilm/fuzzy"
)

// Read in batches so cancelled scans stop between system calls. File.ReadDir
// leaves ordering to us, avoiding a second sort by raw filename.
func readEntries(ctx context.Context, path string, limit int, accept func(os.DirEntry) bool) ([]os.DirEntry, bool, error) {
	if err := ctx.Err(); err != nil {
		return nil, false, err
	}
	info, err := os.Stat(path)
	if err != nil {
		return nil, false, err
	}
	if !info.IsDir() {
		return nil, false, &os.PathError{Op: "readdir", Path: path, Err: os.ErrInvalid}
	}
	f, err := os.Open(path)
	if err != nil {
		return nil, false, err
	}
	defer f.Close()
	var entries []os.DirEntry
	for ctx.Err() == nil {
		batch, err := f.ReadDir(512)
		if entries == nil && len(batch) > 0 {
			entries = batch[:0]
		}
		for _, e := range batch {
			if !accept(e) {
				continue
			}
			if len(entries) == limit {
				return entries, true, nil
			}
			entries = append(entries, e)
		}
		if err == io.EOF {
			return entries, false, nil
		}
		if err != nil {
			return nil, false, err
		}
	}
	return nil, false, ctx.Err()
}

// Sort compact keys so each name is folded once and each entry needs at
// most one Info call. The original byte spelling breaks case-folded ties.
type sortKey struct {
	entry   os.DirEntry
	lower   string
	dir     bool
	missing bool
	rank    int64
	nanos   int32
}

func sortEntries(ctx context.Context, entries []os.DirEntry, mode sortMode, folders bool) error {
	keys := make([]sortKey, len(entries))
	for i, e := range entries {
		if err := ctx.Err(); err != nil {
			return err
		}
		k := sortKey{entry: e, lower: strings.ToLower(e.Name()), dir: e.IsDir()}
		if mode == sortModified || mode == sortSize && !k.dir {
			info, err := e.Info()
			if err != nil {
				k.missing = true
			} else if mode == sortModified {
				modified := info.ModTime()
				k.rank = modified.Unix()
				k.nanos = int32(modified.Nanosecond())
			} else {
				k.rank = info.Size()
			}
		}
		keys[i] = k
	}
	slices.SortFunc(keys, func(a, b sortKey) int {
		if folders && a.dir != b.dir {
			if a.dir {
				return -1
			}
			return 1
		}
		if a.missing != b.missing {
			if a.missing {
				return 1
			}
			return -1
		}
		if a.rank != b.rank {
			return cmp.Compare(b.rank, a.rank)
		}
		if a.nanos != b.nanos {
			return cmp.Compare(b.nanos, a.nanos)
		}
		if a.lower == b.lower {
			return strings.Compare(a.entry.Name(), b.entry.Name())
		}
		return strings.Compare(a.lower, b.lower)
	})
	for i, k := range keys {
		entries[i] = k.entry
	}
	return ctx.Err()
}

func loadDir(ctx context.Context, path string, hidden bool, mode sortMode, folders bool) ([]os.DirEntry, error) {
	entries, _, err := readEntries(ctx, path, -1, func(e os.DirEntry) bool { return hidden || !strings.HasPrefix(e.Name(), ".") })
	if err != nil {
		return nil, err
	}
	return entries, sortEntries(ctx, entries, mode, folders)
}

type names []os.DirEntry

func (n names) Len() int { return len(n) }

func (n names) String(i int) string { return n[i].Name() }

func filterEntries(ctx context.Context, entries names, query string) ([]os.DirEntry, [][]int) {
	filtered, hits, _ := filterSnapshot(ctx, entries, query)
	return filtered, hits
}

// Keep candidates in directory order so a longer query has the same tie
// ordering as a fresh search, regardless of the preceding scores.
func filterSnapshot(ctx context.Context, entries names, query string) ([]os.DirEntry, [][]int, []os.DirEntry) {
	if query == "" {
		return entries, nil, nil
	}
	var matches fuzzy.Matches
	for start := 0; start < len(entries); start += 512 {
		if ctx.Err() != nil {
			return nil, nil, nil
		}
		batch := fuzzy.FindFromNoSort(query, entries[start:min(start+512, len(entries))])
		for i := range batch {
			batch[i].Index += start
		}
		matches = append(matches, batch...)
	}
	candidates := make([]os.DirEntry, len(matches))
	for i, m := range matches {
		candidates[i] = entries[m.Index]
	}
	slices.SortFunc(matches, func(a, b fuzzy.Match) int {
		if a.Score == b.Score {
			return cmp.Compare(a.Index, b.Index)
		}
		return cmp.Compare(b.Score, a.Score)
	})
	filtered := make([]os.DirEntry, len(matches))
	hits := make([][]int, len(matches))
	for i, m := range matches {
		filtered[i] = entries[m.Index]
		hits[i] = m.MatchedIndexes
	}
	return filtered, hits, candidates
}
