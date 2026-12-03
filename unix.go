//go:build !windows

package main

import (
	"os"
	"path/filepath"
)

// dataDirCandidates: the Claude* folders in the platform's app-data folder (profiles() keeps the real ones).
func dataDirCandidates() []string {
	m, _ := filepath.Glob(filepath.Join(dataRoot(), "Claude*"))
	return m
}

// pathKey: paths compare as they are.
func pathKey(p string) string { return filepath.Clean(p) }

// profileLocked: a running Claude holds this data folder (Chromium's SingletonLock link exists while it runs).
func profileLocked(dir string) bool {
	_, err := os.Lstat(filepath.Join(dir, "SingletonLock"))
	return err == nil
}

// openExclusive opens a blockfile cache's index to change it. Nothing locks it here; callers check first
// that no Claude uses the folder. (macOS and Linux Claude use the simple cache anyway.)
func openExclusive(path string) (*os.File, error) { return os.OpenFile(path, os.O_RDWR, 0) }

// attachConsole: command-line output already goes to the terminal.
func attachConsole() {}
