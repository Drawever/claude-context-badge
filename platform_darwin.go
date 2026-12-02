package main

// macOS specifics: folders, running-app detection, opening files, and the command-line install
// (a LaunchAgent). The menu bar app (menubar_darwin.go) uses a login item instead.

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

const (
	reopenHint = "quit Claude (⌘Q) and open it again"
	quitKey    = " (⌘Q)"
	label      = "local.claude-ctx-badge"
)

var plistPath = filepath.Join(home, "Library", "LaunchAgents", label+".plist")

func dataRoot() string { return filepath.Join(home, "Library", "Application Support") }

// runningDataDirs returns the --user-data-dir of every running Claude (read from its helper processes).
func runningDataDirs() []string {
	out, err := exec.Command("ps", "-axww", "-o", "args=").Output()
	if err != nil {
		return nil
	}
	var dirs []string
	for _, line := range strings.Split(string(out), "\n") {
		if strings.Contains(line, "Claude Helper") {
			if d := dataDirFromPsLine(line); d != "" {
				dirs = append(dirs, d)
			}
		}
	}
	return dirs
}

func openText(path string) error { return exec.Command("open", "-t", path).Start() }
func openLog(path string) error  { return exec.Command("open", "-a", "Console", path).Start() }

// appModeDefault: started with no arguments from inside the .app bundle (Finder, login item).
func appModeDefault() bool {
	exe, _ := os.Executable()
	return strings.Contains(exe, ".app/Contents/MacOS/")
}

// removeLegacyAgents stops the command-line helpers; the menu bar app takes over their port.
func removeLegacyAgents() {
	for _, l := range []string{label, "local.context-badge"} {
		p := filepath.Join(home, "Library", "LaunchAgents", l+".plist")
		if fileExists(p) {
			launchctl("bootout", gui()+"/"+l)
			os.Remove(p)
			logf("removed the older %s helper", l)
		}
	}
}

func launchctl(args ...string) error {
	return exec.Command("launchctl", args...).Run()
}

func gui() string { return "gui/" + strconv.Itoa(os.Getuid()) }

func install() error {
	if len(profiles()) == 0 {
		return fmt.Errorf("no Claude desktop app data found in %s", dataRoot())
	}
	if fileExists("/Applications/Context Badge.app") {
		return errors.New("the Context Badge menu bar app is installed and already does this; use its menu instead")
	}
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	exe, _ = filepath.EvalSymlinks(exe)
	bin := filepath.Join(stateDir, "ctx-badge")
	if exe != bin {
		if err := copyFile(exe, bin, 0o755); err != nil {
			return err
		}
	}
	// Leftovers from the earlier Python version.
	for _, f := range []string{"ctx_badge.py", "ctx_badge.py.bak", "uninstall.sh"} {
		os.Remove(filepath.Join(stateDir, f))
	}
	ok("Installed %s", bin)

	// An earlier hand-made setup used this label on the same port; replace it.
	if old := filepath.Join(home, "Library", "LaunchAgents", "local.context-badge.plist"); fileExists(old) {
		launchctl("bootout", gui()+"/local.context-badge")
		os.Remove(old)
		warn("Removed the older local.context-badge helper")
	}
	plist := fmt.Sprintf(`<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0"><dict>
  <key>Label</key><string>%s</string>
  <key>ProgramArguments</key><array><string>%s</string><string>serve</string></array>
  <key>RunAtLoad</key><true/>
  <key>KeepAlive</key><true/>
  <key>StandardErrorPath</key><string>%s</string>
</dict></plist>
`, label, bin, filepath.Join(stateDir, "helper.log"))
	if err := writeAtomic(plistPath, []byte(plist), 0o644); err != nil {
		return err
	}
	launchctl("bootout", gui()+"/"+label)
	time.Sleep(300 * time.Millisecond)
	if err := launchctl("bootstrap", gui(), plistPath); err != nil {
		return fmt.Errorf("launchctl bootstrap failed: %v", err)
	}
	up := false
	for i := 0; i < 20 && !up; i++ {
		time.Sleep(500 * time.Millisecond)
		up = helperUp()
	}
	if !up {
		return fmt.Errorf("helper didn't start; see %s", filepath.Join(stateDir, "helper.log"))
	}
	ok("Helper running on 127.0.0.1:%d (starts at login, re-patches Claude after updates)", port)

	os.Remove(offFlag)
	if ready, _ := claudeState(); ready == 0 {
		warn("Claude's start-up file isn't cached yet. Open Claude once; the helper patches it within a minute.")
	} else {
		patchAll(0)
		ok("Badge added to Claude")
	}
	fmt.Println()
	ok("Done. If Claude is open, %s to see the badges.", reopenHint)
	fmt.Printf("  Customize: %s edit\n  Uninstall: %s uninstall\n", bin, bin)
	return nil
}

func uninstall() {
	launchctl("bootout", gui()+"/"+label) // stop first so it doesn't re-patch while we restore
	os.Remove(plistPath)
	ok("Helper stopped and removed")
	ok("Restored %d Claude file(s); %s to remove the badges", restoreAll(), reopenHint)
	os.RemoveAll(stateDir)
	ok("Removed %s", stateDir)
}
