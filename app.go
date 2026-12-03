package main

// The tray / menu bar app, shared by macOS (menubar_darwin.go), Linux and Windows (tray.go).
// The UI only draws a menu and calls these; pushStatus is how the logic updates the menu.

import (
	"errors"
	"fmt"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

var (
	firstRunFlag = filepath.Join(stateDir, "app-configured")
	appStart     = time.Now()
	logPath      = filepath.Join(stateDir, "helper.log")

	appMu      sync.Mutex
	serveErr   string      // set while the port can't be opened
	serving    atomic.Bool // the port is ours
	notice     string      // one-off line, e.g. "patched a new Claude build"
	noticeTime time.Time

	pushStatus func(line1, line2 string, paused bool) // set by the UI

	// restoreWaiting: paused, but a blockfile cache (Windows) keeps the badge until its Claude quits.
	restoreWaiting atomic.Bool
	logFile        *os.File
)

func logToFile() {
	if f, err := os.OpenFile(logPath, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644); err == nil {
		os.Stderr, logFile = f, f
	}
}

func startBackground() {
	go serveLoop()
	go appWatch()
}

func serveLoop() {
	mux := http.NewServeMux()
	routes(mux)
	for {
		ln, err := net.Listen("tcp", "127.0.0.1:"+listenPort)
		if err == nil {
			serving.Store(true)
			err = http.Serve(ln, mux)
			serving.Store(false)
		}
		appMu.Lock()
		serveErr = fmt.Sprintf("Port %s is busy (another copy running?)", listenPort)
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
		var waiting bool
		if !fileExists(offFlag) {
			var done []string
			if done, waiting = patchAll(15 * time.Second); len(done) > 0 {
				logf("patched %s", strings.Join(done, ", "))
				setNotice("Added to a new Claude build")
			}
		} else {
			var n int
			if n, waiting = restoreAll(); n > 0 { // a blockfile cache, restored once its Claude quit
				logf("restored %d original file(s)", n)
			}
			restoreWaiting.Store(waiting)
		}
		updateStatus()
		if waiting { // a blockfile cache changes the moment its Claude quits, before it can be reopened
			waitForQuit(10 * time.Second)
			continue
		}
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
	st := claudeState()
	// The badge asks for data every 30 s (about once a minute while Claude's window is hidden), so a
	// longer silence means Claude isn't running it. A reload can't fix that, since Chromium reuses the
	// script the open page already ran; quitting and reopening Claude does.
	live := time.Since(time.Unix(0, lastBadgeHit.Load())) < 150*time.Second
	unsure := !live && st.running && time.Since(appStart) < 40*time.Second
	apps := ""
	if st.ready > 1 {
		apps = fmt.Sprintf(" · %d Claude apps", st.ready)
	}
	switch {
	case errLine != "":
		l1 = "⚠︎ " + errLine
	case paused && (live || restoreWaiting.Load()):
		l1 = "Paused · reopen Claude to remove the badge"
		l2 = "Quit Claude" + quitKey + ", then open it again"
	case paused:
		l1 = "Paused — Claude shows no badges"
	case st.ready == 0:
		l1 = "Waiting for Claude to open…"
	case st.waiting && !live: // Windows: the cache can only change once Claude quits
		l1 = "Quit Claude to add the badge"
		l2 = "It shows when you open Claude again"
	case st.pending && !st.waiting:
		l1 = "Updating badge…"
	case unsure:
		l1 = "Checking that Claude shows the badge…"
	case !live && !st.running:
		l1 = "Badge ready · open Claude to see it"
	case !live:
		l1 = "Badge ready · reopen Claude to show it"
		l2 = "Quit Claude" + quitKey + ", then open it again"
	default:
		l1 = fmt.Sprintf("Badge on · %d sessions%s", n, apps)
	}
	switch { // the reopen hint in l2 matters more than a one-off notice
	case l2 != "":
	case note != "":
		l2 = note
	default:
		if _, src := currentBadge(); src != "built-in" {
			l2 = "Using your customized badge"
		}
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
		restoreWaiting.Store(false)
		patchAll(0)
		setNotice("Badge back on")
	} else {
		os.WriteFile(offFlag, nil, 0o644)
		_, waiting := restoreAll()
		restoreWaiting.Store(waiting)
		if waiting {
			setNotice("Claude's original file goes back when Claude quits")
		} else {
			setNotice("Claude's original file restored")
		}
	}
	go updateStatus()
}

// openColorRules shows the Color Rules window (rules.go): a page the helper serves, in a window of its own.
func openColorRules() {
	if !serving.Load() {
		appMu.Lock()
		why := serveErr
		appMu.Unlock()
		if why == "" {
			why = "Context Badge is still starting"
		}
		alert("Context Badge", "Color Rules can't open right now. "+why+".")
		return
	}
	showPage(colorRulesURL(), "Color Rules")
}

// removeAllData puts Claude's original files back and deletes ~/.claude-ctx-badge. While a Claude whose
// cache can only change once it quits (Windows) is open, it deletes nothing and says so.
func removeAllData() (int, error) {
	n, waiting := restoreAll()
	if waiting {
		return n, errors.New("quit Claude first: its original file can only be put back while it's closed")
	}
	if logFile != nil { // Windows can't delete a file that is open
		if f, err := os.OpenFile(os.DevNull, os.O_WRONLY, 0); err == nil {
			os.Stderr = f
		}
		logFile.Close()
		logFile = nil
	}
	return n, os.RemoveAll(stateDir)
}
