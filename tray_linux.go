package main

// Linux tray icon (StatusNotifierItem over D-Bus, pure Go). Shows in KDE, Xfce, Cinnamon, Budgie and in
// GNOME with the AppIndicator extension (on by default in Ubuntu).

import (
	_ "embed"
	"os"
	"time"

	"fyne.io/systray"
)

var (
	//go:embed assets/tray.png
	trayIcon []byte
	//go:embed assets/tray-paused.png
	trayIconPaused []byte
)

func runMenuBar() {
	logToFile()
	logf("Context Badge started")
	if err := installSelf(); err != nil {
		logf("install: %v", err)
	}
	if os.Getenv("DBUS_SESSION_BUS_ADDRESS") == "" {
		// No desktop session (e.g. started over SSH): run without a tray icon.
		logf("no D-Bus session; running without a tray icon")
		startBackground()
		select {}
	}
	systray.Run(onTrayReady, func() {})
}

func onTrayReady() {
	systray.SetIcon(trayIcon)
	systray.SetTooltip("Context Badge")

	title := systray.AddMenuItem("Context Badge", "")
	title.Disable()
	line1 := systray.AddMenuItem("Starting…", "")
	line1.Disable()
	line2 := systray.AddMenuItem("", "")
	line2.Disable()
	line2.Hide()
	systray.AddSeparator()
	toggle := systray.AddMenuItem("Pause Badge", "Put Claude's original file back")
	edit := systray.AddMenuItem("Customize Badge…", "Edit colors, thresholds and layout")
	showLog := systray.AddMenuItem("Show Log", "")
	systray.AddSeparator()
	login := systray.AddMenuItemCheckbox("Start at Login", "", autostartEnabled())
	uninst := systray.AddMenuItem("Uninstall…", "Restore Claude's file and remove Context Badge")
	systray.AddSeparator()
	quit := systray.AddMenuItem("Quit Context Badge", "")

	wasPaused := false
	pushStatus = func(l1, l2 string, paused bool) {
		line1.SetTitle(l1)
		if l2 == "" {
			line2.Hide()
		} else {
			line2.SetTitle(l2)
			line2.Show()
		}
		if paused != wasPaused {
			wasPaused = paused
			if paused {
				toggle.SetTitle("Resume Badge")
				systray.SetIcon(trayIconPaused)
			} else {
				toggle.SetTitle("Pause Badge")
				systray.SetIcon(trayIcon)
			}
		}
	}
	startBackground()

	go func() {
		for {
			select {
			case <-toggle.ClickedCh:
				togglePause()
			case <-edit.ClickedCh:
				openBadgeEditor()
			case <-showLog.ClickedCh:
				openLog(logPath)
			case <-login.ClickedCh:
				if err := setAutostart(!autostartEnabled()); err != nil {
					logf("autostart: %v", err)
				}
				if autostartEnabled() {
					login.Check()
				} else {
					login.Uncheck()
				}
			case <-uninst.ClickedCh:
				if confirm("Uninstall Context Badge?",
					"This puts Claude's original file back and removes Context Badge, its settings and its autostart entry. Press "+reloadKey+" in Claude afterwards.") {
					removeDesktopFiles()
					removeAllData()
					systray.Quit()
				}
			case <-quit.ClickedCh:
				systray.Quit()
			case <-time.After(time.Minute):
			}
		}
	}()
}
