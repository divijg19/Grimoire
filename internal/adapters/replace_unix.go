//go:build !windows

// Package adapters provides concrete I/O implementations.
package adapters

import "os"

// replaceFile atomically replaces dst with src on Unix-like systems.
func replaceFile(src, dst string) error {
	return os.Rename(src, dst)
}
