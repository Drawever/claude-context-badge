package main

// The tray / menu bar app, shared by macOS (menubar_darwin.go) and Linux (tray_linux.go).
// The UI only draws a menu and calls these; pushStatus is how the logic updates the menu.

import (
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

var (
	firstRunFlag = filepath.Join(stateDir, "app-configured")
	logPath      = filepath.Join(stateDir, "helper.log")

	appMu      sync.Mutex
	serveErr   string // set while the port can't be opened
	notice     string // one-off line, e.g. "patched a new Claude build"
	noticeTime time.Time

	pushStatus func(line1, line2 string, paused bool) // set by the UI
)

func logToFile() {
	if f, err := os.OpenFile(logPath, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644); err == nil {
		os.Stderr = f
	}
}

func startBackground() {
	go serveLoop()
	go appWatch()
}

func serveLoop() {
	mux := http.NewServeMux()
	mux.HandleFunc("/sessions", handleSessions)
	for {
		err := http.ListenAndServe(fmt.Sprintf("127.0.0.1:%d", port), mux)
		appMu.Lock()
		serveErr = fmt.Sprintf("Port %d is busy (another copy running?)", port)
		appMu.Unlock()
		logf("serve: %v", err)
		updateStatus()
		time.Sleep(5 * time.Second)
		appMu.Lock()
		serveErr = ""
		appMu.Unlock()
	}
}

func setNotice(s string) {
	appMu.Lock()
	notice, noticeTime = s, time.Now()
	appMu.Unlock()
}

func appWatch() {
	updateStatus() // show the real state right away
	for {
		if !fileExists(offFlag) {
			if done := patchAll(15 * time.Second); len(done) > 0 {
				logf("patched %s", strings.Join(done, ", "))
				setNotice("Added to a new Claude build — press " + reloadKey + " in Claude")
			}
		}
		updateStatus()
		// Slow fallback for a Claude folder without the cached page; after the patch so it never delays it.
		// When it finds a script, loop straight away to patch it.
		if !findEntryScripts() {
			time.Sleep(10 * time.Second)
		}
	}
}

func statusLines() (l1, l2 string, paused bool) {
	paused = fileExists(offFlag)
	appMu.Lock()
	errLine, note := serveErr, notice
	if time.Since(noticeTime) > 10*time.Minute {
		note = ""
	}
	appMu.Unlock()

	n := len(collect())
	ready, pending := claudeState()
	apps := ""
	if ready > 1 {
		apps = fmt.Sprintf(" · %d Claude apps", ready)
	}
	switch {
	case errLine != "":
		l1 = "⚠︎ " + errLine
	case paused:
		l1 = "Paused — Claude shows no badges"
	case ready == 0:
		l1 = "Waiting for Claude to open…"
	case pending:
		l1 = "Updating badge…"
	default:
		l1 = fmt.Sprintf("Badge on · %d sessions%s", n, apps)
	}
	if note != "" {
		l2 = note
	} else if _, src := currentBadge(); src != "built-in" {
		l2 = "Using your customized badge"
	}
	return
}

func updateStatus() {
	l1, l2, paused := statusLines()
	if pushStatus != nil {
		pushStatus(l1, l2, paused)
	}
}

func togglePause() {
	if fileExists(offFlag) {
		os.Remove(offFlag)
		patchAll(0)
		setNotice("Badge back on — press " + reloadKey + " in Claude")
	} else {
		os.WriteFile(offFlag, nil, 0o644)
		restoreAll()
		setNotice("Claude's original file restored — press " + reloadKey + " in Claude")
	}
	go updateStatus()
}

func openBadgeEditor() {
	if !fileExists(userBadge) {
		writeAtomic(userBadge, defaultBadge, 0o644)
	}
	openText(userBadge)
	setNotice("Save the file, then press " + reloadKey + " in Claude")
	go updateStatus()
}

// removeAllData puts Claude's original files back and deletes ~/.claude-ctx-badge.
func removeAllData() int {
	n := restoreAll()
	os.RemoveAll(stateDir)
	return n
}
