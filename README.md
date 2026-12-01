# claude-ctx-badge

A small tag on every session in the **Claude desktop app** sidebar (macOS and Linux), showing how big its context is and how long it has been idle:

```
Session compaction and token usage   ● 290k · 8m
Badge test                           ● 73k · 45m
Movies                               ● 810k · 36d
```

**Why:** Claude's prompt cache lasts about an hour. Coming back to a large session after that means its whole context is re-read at full price. The tag shows which sessions are big and which are about to go cold, so you can decide to `/compact`, start fresh, or come back in time.

> Unofficial community tool, not made or supported by Anthropic. It changes a file in Claude's local web cache; an app update can change how that works at any time.

## Install

1. Download **ContextBadge.zip** from [Releases](https://github.com/Drawever/claude-context-badge/releases/latest) and open it.
2. Open **Context Badge**. It offers to move itself to Applications and adds itself to your login items (macOS shows "Login Item Added").
3. Press `⌘R` in Claude (or reopen it).

Or, from Terminal (installs the latest release into Applications and opens it):

```bash
curl -fsSL https://github.com/Drawever/claude-context-badge/releases/latest/download/ContextBadge.zip -o /tmp/cb.zip && ditto -x -k /tmp/cb.zip /Applications && open "/Applications/Context Badge.app"
```

That's it. A small pill icon in the menu bar shows that it's running:

- **Pause / Resume Badge**: put Claude's original file back, or add the badge again
- **Customize Badge…**: edit colors, thresholds and layout (see below)
- **Open at Login**: on by default
- **Uninstall…**: puts Claude's original file back, removes everything and moves the app to the Trash

It's one self-contained universal app (Apple silicon + Intel), with no Python or other dependencies. When Claude ships a new web build, the app adds the badge to it within seconds; press `⌘R` to pick it up.

> **First launch of an unsigned build:** macOS blocks apps that aren't notarized by Apple. Open System Settings → Privacy & Security, scroll down and click **Open Anyway** (once). Builds signed with a Developer ID and notarized (see *Build from source*) open normally.

**Command line instead (no menu bar icon):**

```bash
curl -fsSL https://raw.githubusercontent.com/Drawever/claude-context-badge/main/install.sh | bash
```

This installs the same program as `~/.claude-ctx-badge/ctx-badge` with a login agent. Use one or the other, not both.

## Linux

For the official Claude desktop app for Linux (beta: Ubuntu 22.04+, Debian 12+; x86_64 or arm64). Download `ctx-badge-linux-amd64` (or `-arm64`) from [Releases](https://github.com/Drawever/claude-context-badge/releases/latest) and run it once:

```bash
chmod +x ctx-badge-linux-amd64 && ./ctx-badge-linux-amd64 install
```

It copies itself to `~/.claude-ctx-badge/`, adds **Context Badge** to your app menu and to autostart (`~/.config/autostart/`), and starts a tray icon with the same menu as on macOS. Reload Claude with `Ctrl+R`. Tray icons show in KDE, Xfce, Cinnamon and Budgie, and in GNOME with the AppIndicator extension (on by default in Ubuntu). Without a desktop session it runs without an icon. Uninstall from the tray menu, or `~/.claude-ctx-badge/ctx-badge uninstall`.

Windows isn't supported yet: Chromium on Windows stores its cache in a different format (blockfile), which needs its own patcher.

## Colors

The color is the **lower** of two levels, so a big session only turns red once it has been idle long enough for its cache to be at risk:

| | Context size | Idle time |
|---|---|---|
| 🔵 | < 50k | < 15 min |
| 🟢 | < 100k | 15–30 min |
| 🟠 | < 300k | 30–45 min |
| 🔴 | ≥ 300k | ≥ 45 min |

## Customize

Choose **Customize Badge…** in the menu (or run `ctx-badge edit`). It copies the built-in badge to `~/.claude-ctx-badge/badge.js` and opens it. Save it, wait about 10 seconds, then press `⌘R` in Claude. Delete the file to go back to the built-in badge.

## How it works

```
~/.claude/projects/*/<session>.jsonl          token usage of each reply
~/Library/Application Support/Claude/
  claude-code-sessions/**/local_*.json        sidebar id → transcript, last activity
        │
        ▼
Context Badge.app (menu bar, login item)  or  ctx-badge serve (login agent)
  ├─ 127.0.0.1:47821  GET /sessions           {id: {tokens, last}}
  └─ every 10 s: finds the start-up script claude.ai loads (index-*.js) in Claude's
     Chromium disk cache and appends badge.js to it (original backed up first)
        │
        ▼
Claude loads the cached script → the badge tags each sidebar row via data-row-key
```

- Claude's web assets are immutable, content-hashed files, so Chromium serves them from its cache without asking the server again. When Claude ships a new web build, the helper patches the new file within seconds; press `⌘R` to pick it up.
- The helper only listens on `127.0.0.1` and only serves session ids, token counts and timestamps. No titles, prompts or replies.
- "Context" is the input of the session's latest reply (uncached + cache read + cache write) plus its output.

## Uninstall

App: menu → **Uninstall…**. Command line: `~/.claude-ctx-badge/ctx-badge uninstall`. Both put Claude's original file back and delete `~/.claude-ctx-badge`. Press `⌘R` in Claude afterwards.

## Requirements

macOS 13 or later and the Claude desktop app.

## Build from source

Needs Go 1.24+, and Xcode for the macOS app.

```bash
./build.sh
```

This produces `dist/Context Badge.app`, `dist/ContextBadge.zip` (attach it to a GitHub release), `dist/ctx-badge` (the macOS command-line build) and `dist/ctx-badge-linux-amd64` / `-arm64`. Linux builds are cross-compiled and need no C toolchain. Builds are ad-hoc signed by default. To ship a download that opens without the Gatekeeper warning, sign with a Developer ID and notarize:

```bash
CODESIGN_ID="Developer ID Application: Your Name (TEAMID)" NOTARY_PROFILE=your-profile ./build.sh
```

The app icon is drawn by `assets/icon.swift`.

## License

MIT
