package main

import (
	"crypto/sha256"
	"encoding/hex"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// A Claude desktop data folder ("profile"). Each Claude app instance has its own: the default is
// ~/Library/Application Support/Claude (macOS), ~/.config/Claude (Linux), %APPDATA%\Claude or
// %LOCALAPPDATA%\Claude-Data\<package> (Windows), but a second app or a custom launch can use another one
// (e.g. Claude-B), passed to Chromium as --user-data-dir. Each has its own sessions and its own web cache.
type profile struct {
	Dir     string // the data folder
	Name    string // short, unique label (folder name)
	Running bool   // a running Claude uses it right now
}

func (p profile) cache() string    { return filepath.Join(p.Dir, "Cache", "Cache_Data") }
func (p profile) sessions() string { return filepath.Join(p.Dir, "claude-code-sessions") }
func (p profile) backup() string   { return filepath.Join(backupRoot, p.Name) }

// dataDirFromArgs returns the --user-data-dir value of a Chromium/Electron command line, if any.
func dataDirFromArgs(args []string) string {
	for i, a := range args {
		if v, ok := strings.CutPrefix(a, "--user-data-dir="); ok {
			return strings.Trim(v, `"'`)
		}
		if a == "--user-data-dir" && i+1 < len(args) {
			return args[i+1]
		}
	}
	return ""
}

// dataDirFromPsLine does the same for a `ps` line, where arguments are joined by spaces and the path
// itself may contain spaces: the value runs until the next " --" flag.
func dataDirFromPsLine(line string) string {
	i := strings.Index(line, "--user-data-dir=")
	if i < 0 {
		return ""
	}
	v := line[i+len("--user-data-dir="):]
	if j := strings.Index(v, " --"); j >= 0 {
		v = v[:j]
	}
	return strings.Trim(strings.TrimSpace(v), `"'`)
}

func looksLikeClaude(dir string) bool {
	return fileExists(filepath.Join(dir, "Cache", "Cache_Data")) &&
		(fileExists(filepath.Join(dir, "claude-code-sessions")) || fileExists(filepath.Join(dir, "claude_desktop_config.json")) ||
			fileExists(filepath.Join(dir, "config.json")) && strings.Contains(strings.ToLower(filepath.Base(dir)), "claude"))
}

// profiles finds every Claude data folder: the ones running Claude apps use, plus the usual places
// (dataDirCandidates). CTX_BADGE_PROFILES (a list of folders, like PATH) replaces discovery, for tests.
func profiles() []profile {
	var dirs []string
	running := map[string]bool{}
	if v := os.Getenv("CTX_BADGE_PROFILES"); v != "" {
		dirs = filepath.SplitList(v)
	} else {
		for _, d := range runningDataDirs() {
			running[pathKey(d)] = true
			dirs = append(dirs, d)
		}
		dirs = append(dirs, dataDirCandidates()...)
	}
	seen := map[string]bool{}
	var out []profile
	for _, d := range dirs {
		d = filepath.Clean(d)
		key := pathKey(d)
		if seen[key] || !looksLikeClaude(d) {
			continue
		}
		seen[key] = true
		name := filepath.Base(d)
		if pathKey(filepath.Dir(d)) != pathKey(dataRoot()) { // a folder elsewhere: keep backup folders apart
			sum := sha256.Sum256([]byte(key))
			name += "-" + hex.EncodeToString(sum[:4])
		}
		out = append(out, profile{Dir: d, Name: name, Running: running[key]})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	migrateBackups()
	return out
}

// Backups used to sit directly in cache-backup/ (one profile only, "Claude"); move them to cache-backup/Claude/.
func migrateBackups() {
	old, _ := filepath.Glob(filepath.Join(backupRoot, "*_0"))
	for _, f := range old {
		dst := filepath.Join(backupRoot, "Claude", filepath.Base(f))
		os.MkdirAll(filepath.Dir(dst), 0o755)
		if !fileExists(dst) {
			os.Rename(f, dst)
		} else {
			os.Remove(f)
		}
	}
}
