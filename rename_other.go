//go:build !darwin && !linux

package main

import "errors"

// A check followed by os.Rename could replace a file created in between.
func renameExclusive(fd int, from, to string) error {
	return errors.New("Safe rename is unavailable on this platform")
}
