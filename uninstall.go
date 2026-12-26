package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// Inspect all supported shell files before touching any of them. Preview
// and uninstall use the same byte-for-byte matching and refusal rules.
func planWrapperRemovals() ([]fileEdit, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return nil, err
	}
	var edits []fileEdit
	for _, name := range []string{".zshrc", ".bashrc", ".bash_profile", ".profile", ".config/fish/config.fish", ".config/fish/functions/nav.fish"} {
		path := filepath.Join(home, name)
		old, err := readRegular(path)
		if err != nil {
			return nil, err
		}
		text := string(old)
		block, err := wrapperBlock(path, text)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", path, err)
		}
		if block == "" {
			continue
		}
		if strings.Contains(text, block+"\n") {
			block += "\n"
		}
		edits = append(edits, fileEdit{path, old, []byte(strings.Replace(text, block, "", 1))})
	}
	return edits, nil
}

func runUninstall(preview bool) {
	if err := uninstall(preview); err != nil {
		fmt.Fprintln(os.Stderr, display(err.Error()))
		os.Exit(1)
	}
}

func uninstall(preview bool) error {
	edits, err := planWrapperRemovals()
	if err != nil {
		return fmt.Errorf("uninstall stopped before any changes: %w", err)
	}
	const formula = "thegentleturtle/tap/nav"
	fmt.Fprintln(os.Stderr, "Settings and bookmarks will stay in ~/.config/nav.")
	if len(edits) == 0 {
		fmt.Fprintln(os.Stderr, "No managed shell wrappers found.")
	}
	if preview {
		for _, edit := range edits {
			fmt.Fprintln(os.Stderr, "Would remove the exact nav function from", display(edit.path))
		}
		fmt.Fprintln(os.Stderr, "Would run brew uninstall", formula)
		fmt.Fprintln(os.Stderr, "No changes made. Run nav --uninstall to continue.")
		return nil
	}

	cmd := exec.Command("brew", "uninstall", formula)
	if cmd.Err != nil {
		return fmt.Errorf("uninstall stopped before any changes: %w", cmd.Err)
	}
	for _, edit := range edits {
		if err := edit.apply(); err != nil {
			return fmt.Errorf("could not remove wrapper from %s: %w", edit.path, err)
		}
		fmt.Fprintln(os.Stderr, "Removed wrapper from", display(edit.path))
	}
	cmd.Stdout, cmd.Stderr = os.Stderr, os.Stderr
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("Homebrew uninstall failed: %w", err)
	}
	fmt.Fprintln(os.Stderr, "nav has been uninstalled. Open a new terminal to apply changes.")
	return nil
}
