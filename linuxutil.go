package main

// Helpers for the Linux build, kept platform-neutral so they can be tested on any OS.

import (
	"path/filepath"
	"strings"
)

// isClaudeDesktopProcess: an Electron process of the Claude desktop app (or a copy of it under
// another name or data folder). It must carry --user-data-dir and mention Claude in its binary,
// its app path or its data folder.
func isClaudeDesktopProcess(args []string) bool {
	if len(args) == 0 || dataDirFromArgs(args) == "" {
		return false
	}
	for _, a := range args {
		if strings.Contains(strings.ToLower(a), "claude") {
			return true
		}
	}
	return strings.Contains(strings.ToLower(filepath.Base(args[0])), "claude")
}

// desktopQuote quotes a path for the Exec= key of a .desktop file (Desktop Entry spec: quote, escape
// " ` $ \ inside quotes, double the backslashes once more for the string value, and double %).
func desktopQuote(path string) string {
	r := strings.NewReplacer(`\`, `\\\\`, `"`, `\\"`, "`", "\\\\`", `$`, `\\$`, `%`, `%%`)
	return `"` + r.Replace(path) + `"`
}
