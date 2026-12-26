package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

// Paths are byte strings. JSON encodes []byte losslessly, even on filesystems
// where the filename is not valid UTF-8.
type bookmarks map[string][]byte

var bookmarkName = regexp.MustCompile("^[a-zA-Z0-9][a-zA-Z0-9_.-]{0,63}$")

func dataPath(name string) string { return filepath.Join(filepath.Dir(configPath()), name) }

func readBookmarks() (bookmarks, []byte, error) {
	raw, err := readRegular(dataPath("bookmarks.json"))
	if err != nil {
		return nil, nil, err
	}
	marks := bookmarks{}
	if raw != nil {
		if json.Unmarshal(raw, &marks) != nil || marks == nil {
			return nil, nil, fmt.Errorf("invalid bookmarks.json")
		}
		for name, b := range marks {
			if !bookmarkName.MatchString(name) || !filepath.IsAbs(string(b)) || strings.ContainsRune(string(b), 0) {
				return nil, nil, fmt.Errorf("invalid bookmark %q", name)
			}
		}
	}
	return marks, raw, nil
}

func bookmarkTarget(name string) (string, error) {
	marks, _, err := readBookmarks()
	if err != nil {
		return "", err
	}
	return marks.target(name)
}

func (marks bookmarks) target(name string) (string, error) {
	path, ok := marks[name]
	if !ok {
		return "", fmt.Errorf("no bookmark %q · use M to save one", name)
	}
	info, err := os.Stat(string(path))
	if err != nil {
		return "", err
	}
	if !info.IsDir() {
		return "", fmt.Errorf("bookmark %q no longer points to a folder", name)
	}
	return string(path), nil
}

func saveBookmark(name, path string, expected []byte) error {
	if !bookmarkName.MatchString(name) {
		return fmt.Errorf("use 1–64 letters or digits, with . - _ allowed after the first")
	}
	marks, raw, err := readBookmarks()
	if err != nil {
		return err
	}
	if string(marks[name]) != string(expected) {
		return fmt.Errorf("bookmark changed · reopen bookmarks")
	}
	if path == "" {
		delete(marks, name)
	} else {
		if !filepath.IsAbs(path) {
			return fmt.Errorf("expected absolute bookmark path")
		}
		marks[name] = []byte(path)
	}
	data, err := json.MarshalIndent(marks, "", "  ")
	if err != nil {
		return err
	}
	return replaceFile(dataPath("bookmarks.json"), raw, append(data, '\n'))
}
