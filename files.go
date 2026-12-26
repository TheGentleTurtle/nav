package main

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// Refuse links and special files. Recheck the original before replacing it.
func readRegular(path string) ([]byte, error) {
	if !filepath.IsAbs(path) {
		return nil, fmt.Errorf("expected an absolute path: %s", path)
	}
	info, err := os.Lstat(path)
	if os.IsNotExist(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	if !info.Mode().IsRegular() {
		return nil, fmt.Errorf("refusing non-regular file: %s", path)
	}
	return os.ReadFile(path)
}

func replaceFile(path string, old, data []byte) error {
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		return err
	}
	if old == nil {
		return writeNew(path, data)
	}
	info, err := os.Lstat(path)
	if err != nil {
		return err
	}
	f, err := os.CreateTemp(filepath.Dir(path), ".nav-*")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	if _, err = f.Write(data); err == nil {
		err = f.Chmod(info.Mode().Perm())
	}
	if err == nil {
		err = f.Sync()
	}
	closeErr := f.Close()
	if err != nil {
		return err
	}
	if closeErr != nil {
		return closeErr
	}
	now, err := readRegular(path)
	if err != nil {
		return err
	}
	if now == nil || !bytes.Equal(now, old) {
		return fmt.Errorf("file changed: %s", path)
	}
	return os.Rename(f.Name(), path)
}

func wrapperBlock(text string) (string, error) {
	const start = "# --- nav - terminal directory navigator ---"
	const end = "# --- end nav ---"
	if !strings.Contains(text, start) && !strings.Contains(text, end) {
		return "", nil
	}
	if strings.Count(text, start) == 1 && strings.Count(text, end) == 1 {
		for _, block := range []string{shellWrapper, fishWrapper, legacyShellWrapper, legacyFishWrapper, rawShellWrapper, rawFishWrapper} {
			if strings.Contains("\n"+text+"\n", "\n"+block+"\n") {
				return block, nil
			}
		}
	}
	return "", fmt.Errorf("modified or ambiguous nav wrapper, review manually")
}

func autoInstall() (string, error) {
	shell, path := detectShell(), detectShellRC()
	if shell != "zsh" && shell != "bash" && shell != "fish" {
		return "", fmt.Errorf("unsupported shell %q, use manual setup", shell)
	}
	old, err := readRegular(path)
	if err != nil {
		return "", err
	}
	text := string(old)
	block, err := wrapperBlock(text)
	if err != nil {
		return "", fmt.Errorf("%s: %w", path, err)
	}
	wrapper := wrapperFor(shell)
	if block == wrapper {
		return "Already installed in " + display(path), nil
	}
	if block != "" {
		text = strings.Replace(text, block, wrapper, 1)
	} else {
		if (shell == "fish" && text != "") || strings.Contains(text, "NAV_WRAPPED") || strings.Contains(text, "nav()") || strings.Contains(text, "function nav ") {
			return "", fmt.Errorf("existing shell configuration in %s, use manual setup", path)
		}
		if text != "" && !strings.HasSuffix(text, "\n") {
			text += "\n"
		}
		text += wrapper + "\n"
	}
	if err := replaceFile(path, old, []byte(text)); err != nil {
		return "", err
	}
	return "Installed in " + display(path), nil
}

func removeWrapperFromFile(path string) (bool, error) {
	old, err := readRegular(path)
	if err != nil {
		return false, err
	}
	text := string(old)
	block, err := wrapperBlock(text)
	if err != nil {
		return false, fmt.Errorf("%s: %w", path, err)
	}
	if block == "" {
		return false, nil
	}
	if strings.Contains(text, block+"\n") {
		block += "\n"
	}
	return true, replaceFile(path, old, []byte(strings.Replace(text, block, "", 1)))
}

func writeNew(path string, data []byte) error {
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if err != nil {
		return err
	}
	_, err = f.Write(data)
	closeErr := f.Close()
	if err != nil {
		return err
	}
	return closeErr
}
