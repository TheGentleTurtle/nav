package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func contents(t *testing.T, path string) string {
	t.Helper()
	data, err := os.ReadFile(path)
	check(t, err)
	return string(data)
}

func TestWrapperLifecycle(t *testing.T) {
	for _, shell := range []string{"bash", "zsh", "fish"} {
		t.Run(shell, func(t *testing.T) {
			t.Setenv("HOME", t.TempDir())
			t.Setenv("SHELL", "/bin/"+shell)
			path := detectShellRC()
			check(t, os.MkdirAll(filepath.Dir(path), 0700))
			legacy := legacyShellWrapper
			if shell == "fish" {
				legacy = legacyFishWrapper
			}
			original := "# user\n\n" + legacy + "\n# keep\n"
			check(t, os.WriteFile(path, []byte(original), 0640))
			for range 2 {
				_, err := autoInstall()
				check(t, err)
			}
			if contents(t, path) != "# user\n\n"+wrapperFor(shell)+"\n# keep\n" {
				t.Fatal(contents(t, path))
			}
			info, err := os.Stat(path)
			check(t, err)
			if info.Mode().Perm() != 0640 {
				t.Fatal(info.Mode())
			}
			edits, err := planWrapperRemovals()
			check(t, err)
			if len(edits) != 1 {
				t.Fatalf("expected one edit, got %d", len(edits))
			}
			check(t, edits[0].apply())
			if contents(t, path) != "# user\n\n# keep\n" {
				t.Fatal(contents(t, path))
			}
		})
	}
}

func TestRefuseClobber(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("SHELL", "/bin/fish")
	path := detectShellRC()
	check(t, os.MkdirAll(filepath.Dir(path), 0700))
	for _, raw := range []string{"function nav\nend\n", "# --- end nav ---\n" + fishWrapper, strings.Replace(fishWrapper, "command nav", "custom", 1)} {
		check(t, os.WriteFile(path, []byte(raw), 0600))
		if _, err := autoInstall(); err == nil {
			t.Fatal("clobbered custom wrapper")
		}
		edits, _ := planWrapperRemovals()
		if len(edits) != 0 || contents(t, path) != raw {
			t.Fatal("changed existing content")
		}
	}
	t.Setenv("SHELL", "/bin/bash")
	check(t, os.Symlink(path, detectShellRC()))
	if _, err := autoInstall(); err == nil {
		t.Fatal("followed symlink")
	}
	if writeNew(path, []byte("x")) == nil {
		t.Fatal("overwrote export")
	}
}

func TestSettings(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	path := configPath()
	check(t, saveConfig(defaultConfig()))
	check(t, os.WriteFile(path, []byte(`{"future":42,"sort_mode":"unknown"}`), 0600))
	cfg := loadConfig()
	if cfg.SortMode != "name" {
		t.Fatal(cfg)
	}
	check(t, saveConfig(cfg))
	if !strings.Contains(contents(t, path), `"future": 42`) {
		t.Fatal("lost unknown setting")
	}
	check(t, os.WriteFile(path, []byte("{"), 0600))
	if saveConfig(cfg) == nil || contents(t, path) != "{" {
		t.Fatal("overwrote broken config")
	}
}

func TestShellPaths(t *testing.T) {
	home := t.TempDir()
	target := filepath.Join(home, "- ' $() * 世界\nline\n\n")
	check(t, os.Mkdir(target, 0700))
	check(t, os.WriteFile(filepath.Join(home, "nav"), []byte("#!/bin/sh\n[ \"$*\" = \"$EXPECTED\" ] || exit 7\nprintf '%s' \"$TARGET\"\nexit \"$RESULT\"\n"), 0700))
	for _, shell := range []string{"bash", "zsh", "fish"} {
		t.Run(shell, func(t *testing.T) {
			bin, err := exec.LookPath(shell)
			if err != nil {
				t.Skip("shell unavailable")
			}
			for _, alias := range []string{"", "project"} {
				for _, rc := range []string{"0", "1"} {
					args := []string{"-f", "-c", shellWrapper + "\nnav " + alias + "; printf '%s' \"$PWD\""}
					if shell == "bash" {
						args[0] = "--norc"
					}
					if shell == "fish" {
						args = []string{"--no-config", "-c", fishWrapper + "\nnav " + alias + "; printf '%s' \"$PWD\""}
					}
					cmd := exec.Command(bin, args...)
					cmd.Dir = home
					cmd.Env = []string{"EXPECTED=" + alias, "HOME=" + home, "PATH=" + home + ":/usr/bin:/bin", "TARGET=" + target, "RESULT=" + rc, "LC_ALL=en_US.UTF-8"}
					out, err := cmd.CombinedOutput()
					check(t, err)
					want := target
					if rc != "0" {
						want = home
					}
					if string(out) != want {
						t.Fatalf("got %q want %q", out, want)
					}
				}
			}
		})
	}
}
