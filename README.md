<p align="center">
  <img src="assets/icon-256.png" width="112" alt="Context Badge icon">
</p>

<h1 align="center">Context Badge for Claude</h1>

<p align="center">
  <b>See the context size and idle time of every Claude Code session, right in the Claude desktop app sidebar.</b><br>
  Know which sessions are getting big and which are about to lose their prompt cache, before you send the next message.
</p>

<p align="center">
  <a href="https://github.com/oukhrib/claude-context-badge/releases/latest"><img alt="Latest release" src="https://img.shields.io/github/v/release/oukhrib/claude-context-badge?label=release&color=3b82f6"></a>
  <img alt="macOS 13+" src="https://img.shields.io/badge/macOS-13%2B-111?logo=apple">
  <img alt="Linux x86_64 and arm64" src="https://img.shields.io/badge/Linux-x86__64%20%7C%20arm64-111?logo=linux&logoColor=white">
  <img alt="Windows x64 and ARM64" src="https://img.shields.io/badge/Windows-x64%20%7C%20ARM64-111">
  <a href="LICENSE"><img alt="MIT license" src="https://img.shields.io/badge/license-MIT-22c55e"></a>
</p>

<p align="center">
  <img src="docs/hero.png" alt="Claude desktop sidebar with a colored badge on each session showing its context size in tokens and how long it has been idle">
</p>

## Why

Every message in a Claude Code session re-sends the whole conversation. Claude's **prompt cache** makes that cheap and fast, but only for about an hour after the last message. Come back to a large session after the cache has expired and the entire context is processed again at full price, which costs more and uses up your plan's limits faster.

The Claude desktop app doesn't show how big a session's context is or how long it has been idle. **Context Badge** adds both to every session in the sidebar, colored by urgency, so you can decide at a glance whether to `/compact`, start a fresh session, or get back to it while the cache is still warm.

## Features

- **Context size per session**: the tokens in the conversation's latest turn (`290k`), read from Claude Code's own transcripts
- **Idle time per session**: how long since its last activity (`38m`, `19h`, `2d`)
- **Color by urgency**: a big session only turns red once it has also been idle long enough for its cache to be at risk
- **Your own color rules**: choose the context size and idle time where each color starts, in a small window; Claude's badges follow within seconds, no restart
- **Prompt cache warning**: once the open session has been idle 30 minutes, a card behind its prompt box says when its prompt cache expires, or that it already has
- **Live**: updates every 30 seconds, when you switch back to Claude, and as you scroll or switch sessions
- **Several Claude apps**: works with every Claude desktop app and data folder on the machine, including custom ones (`Claude-B`, …)
- **Survives Claude updates**: when Claude ships a new web build, the badge is added to it within seconds and shows from the next start
- **Menu bar app (macOS) and tray app (Windows, Linux)**: pause, color rules, open at login, one-click uninstall
- **Private and local**: nothing leaves your computer, and no titles, prompts or replies are read or served
- **One self-contained binary**: no Python, Node or other runtime to install

## Install

### macOS

Paste this in Terminal. It installs the latest release into Applications and opens it:

```bash
curl -fsSL https://github.com/oukhrib/claude-context-badge/releases/latest/download/ContextBadge.zip -o /tmp/cb.zip && ditto -x -k /tmp/cb.zip /Applications && open "/Applications/Context Badge.app"
```

If Claude is open, quit it (**⌘Q**) and open it again. That's it: Context Badge adds itself to your login items (macOS shows "Login Item Added") and its icon appears in the menu bar.

A reload (⌘R) isn't enough the first time: Claude keeps the start-up script it already loaded in memory, so the badge appears once Claude starts again. The menu tells you when that's needed.

You can also download **ContextBadge.zip** from [Releases](https://github.com/oukhrib/claude-context-badge/releases/latest) and open it. The app is signed but not yet notarized by Apple, so macOS blocks it the first time: open **System Settings → Privacy & Security** and click **Open Anyway** once.

Universal app for Apple silicon and Intel, macOS 13 Ventura or later.

### Linux

For the [official Claude desktop app for Linux](https://code.claude.com/docs/en/desktop-linux) (beta: Ubuntu 22.04+, Debian 12+, x86_64 or arm64):

```bash
curl -fsSL https://raw.githubusercontent.com/oukhrib/claude-context-badge/main/install.sh | bash
```

Or download `ctx-badge-linux-amd64` / `ctx-badge-linux-arm64` from [Releases](https://github.com/oukhrib/claude-context-badge/releases/latest) and run it with `install`. It adds **Context Badge** to your app menu and to autostart, and starts a tray icon. If Claude is open, quit it and open it again.

Tray icons show in KDE, Xfce, Cinnamon and Budgie, and in GNOME with the AppIndicator extension (on by default in Ubuntu).

### Windows

For Claude for Windows, on Windows 10 or 11:

1. Download the file for your PC from [Releases](https://github.com/oukhrib/claude-context-badge/releases/latest): `ContextBadge-windows-x64.exe` for Intel and AMD, `ContextBadge-windows-arm64.exe` for Snapdragon and other ARM PCs (**Settings → System → About** shows "x64-based" or "ARM-based processor"). Put it somewhere it can stay, such as Documents: it starts from there at login.
2. Open it. The program isn't signed yet, so Windows shows "Windows protected your PC": click **More info**, then **Run anyway**. Your browser may also ask whether to keep the file.
3. A pill icon appears by the clock (on Windows 11 it may be under the **^** arrow). If Claude is open, quit it completely (if Claude has an icon by the clock, right-click it and quit there) and open it again.

On Windows the badge goes into Claude's cache while Claude is closed, because Claude locks its cache while it runs. The menu says "Quit Claude to add the badge" when it's waiting for that.

## Colors

The color is the **lower** of the size level and the idle level. These are the defaults; you can change them in [Color Rules](#color-rules):

| Badge | Context size | Idle time | Meaning |
|---|---|---|---|
| 🔵 blue | < 50k | < 15 min | small, or in active use |
| 🟢 green | < 100k | 15–30 min | fine |
| 🟠 orange | < 300k | 30–45 min | large and cooling down: consider `/compact` |
| 🔴 red | ≥ 300k | ≥ 45 min | large and its cache is about to expire, or already has |

A 400k session you're actively working in stays blue. The same session left idle for 50 minutes turns red, because the next message would re-process all 400k tokens.

## The prompt cache card

When the session you have open has been idle for 30 minutes or more, a slim card peeks out from behind its prompt box, colored like its badge:

- `412k context · idle 38m · prompt cache expires in ~21m`
- `412k context · idle 2h · cache expired: the next message re-reads it all`

It disappears as soon as the session is active again.

## The menu

<p align="center">
  <img src="docs/menu.png" width="540" alt="Context Badge menu bar menu with Pause Badge, Color Rules, Show Log, Open at Login and Uninstall">
</p>

The macOS menu bar menu; the tray menu on Windows and Linux has the same items.

- **Pause / Resume Badge**: puts Claude's original file back, or adds the badge again
- **Color Rules…**: choose the context size and idle time where each color starts
- **Show Log**: what the helper did, for troubleshooting
- **Open at Login** (Start at Login in the tray): on by default
- **Uninstall…**: puts Claude's original file back, removes all settings and, on macOS, moves the app to the Trash

## Color rules

<p align="center">
  <img src="docs/rules.png" width="560" alt="Color Rules window: a context size and an idle time for blue, green and orange, and red for anything above">
</p>

Choose **Color Rules…** in the menu (**⌘,** on macOS). Blue, green and orange each get a context size ("under 100k") and an idle time ("under 30 min"); anything above orange is red. Idle times go up to 60 minutes, how long Claude's prompt cache lasts. Click **Save** and the badges in Claude change within 30 seconds, or as soon as you click in Claude, without restarting it. **Defaults** puts back the values in the table above.

The rules are saved in `~/.claude-ctx-badge/color-rules.json`, which you can also write by hand (for example on a Linux desktop without a tray): `{"tokens": [50000, 100000, 300000], "minutes": [15, 30, 45]}`. `ctx-badge status` shows the rules in use.

To change more than the thresholds (colors, text, layout), run `ctx-badge edit`: it copies the built-in badge to `~/.claude-ctx-badge/badge.js` and opens it. Save, wait about 10 seconds, then quit and reopen Claude. Your own copy doesn't follow Color Rules or get later improvements to the built-in badge; to go back, delete it, or click **Use the built-in badge** in Color Rules (it keeps your file under another name).

## FAQ

**How do I see how many tokens a Claude Code session is using?**
Install Context Badge: every session in the Claude desktop sidebar then shows its current context size. The number is the session's latest turn as reported by Claude: input, cache reads, cache writes and output.

**What happens when Claude's prompt cache expires?**
Nothing visible, but the next message in that session processes the whole conversation again without the cache discount. For a session with hundreds of thousands of tokens, that one message costs much more than usual and counts more against your usage limits. The idle time on the badge tells you when that's about to happen.

**Should I `/compact` or start a new session?**
If the session is orange or red and you still need its history, `/compact` summarizes it into a much smaller context. If the task is done, start fresh. Context Badge only shows the numbers; the decision is yours.

**Can I change when a badge turns orange or red?**
Yes: menu → **Color Rules…** sets the context size and idle time for each color. For example, with a 1M-token context you may want orange to start at 500k instead of 100k. The badges follow within 30 seconds.

**Does it work with the Claude Code CLI in the terminal?**
No. It decorates the session list of the Claude desktop app (Code tab). The CLI has no sidebar to add badges to.

**Does it send my data anywhere?**
No. A small helper on your computer reads token counts and timestamps from Claude Code's local files and serves them only to `127.0.0.1`. It never reads or serves session titles, prompts or replies, and makes no network requests.

**I installed it but don't see any numbers.**
Quit Claude (⌘Q) and open it again. A reload (⌘R) reuses the copy of Claude's start-up script that's already in memory, so the badge only appears once Claude starts again. The menu says "Badge on" once Claude is really showing it. On Windows, make sure Claude has really quit (also from its icon by the clock, if it has one): the badge is added while it's closed.

**Will a Claude update break it?**
New Claude web builds are picked up automatically: when Claude loads a new build, the badge is added to it and returns the next time Claude starts. If Anthropic changes the sidebar's structure, the badges may stop appearing until Context Badge is updated; Claude itself keeps working normally.

**Is this made by Anthropic?**
No. It's an unofficial community tool and isn't affiliated with or endorsed by Anthropic.

## How it works

```
~/.claude/projects/*/<session>.jsonl              token usage of each reply
<Claude data folder>/claude-code-sessions/…        sidebar session → transcript, last activity
        │
        ▼
Context Badge (menu bar / tray app, or `ctx-badge serve`)
  ├─ 127.0.0.1:47821  GET /badge                   {sessions: {id: {tokens, last}}, rules}
  │                   GET /rules                   the Color Rules window (needs a key only the menu has)
  └─ every 10 s: for each Claude data folder, finds the start-up script claude.ai loads (index-*.js)
     in Claude's Chromium disk cache and appends badge.js to it (the original is backed up first)
        │
        ▼
Claude loads the cached script → badge.js tags each sidebar row and refreshes every 30 s
```

Claude's web assets are immutable, content-hashed files that Chromium serves from its local cache, so the appended badge runs with the app without any proxy, extension or debugging port. On macOS and Linux that cache is Chromium's "simple cache"; on Windows it's the older blockfile format, which Context Badge changes only while Claude is closed. Restoring copies the backed-up original back byte for byte.

## Uninstall

macOS: menu → **Uninstall…**. Linux: tray menu → **Uninstall…**. Windows: quit Claude, then tray menu → **Uninstall…**, and delete the .exe. Command line: `~/.claude-ctx-badge/ctx-badge uninstall`. Each puts Claude's original file back and removes all of Context Badge's files. Quit and reopen Claude afterwards to remove the badges.

## Command line

The same binary works without the menu bar:

```
ctx-badge status      which Claude folders were found, whether each is patched, the color rules
ctx-badge patch       add the badge now
ctx-badge restore     put Claude's original file back and pause
ctx-badge edit        change the badge's code (colors, text, layout)
ctx-badge serve       run the helper in the foreground
ctx-badge install     install for this user (starts at login)
ctx-badge uninstall   remove everything
```

On Windows, use the .exe in PowerShell, for example `.\ContextBadge-windows-x64.exe status | Out-String` (the `| Out-String` makes PowerShell wait for the output).

## Build from source

Needs Go 1.24+, and Xcode for the macOS app.

```bash
git clone https://github.com/oukhrib/claude-context-badge && cd claude-context-badge
./build.sh
```

This produces `dist/Context Badge.app`, `dist/ContextBadge.zip`, `dist/ctx-badge` (macOS command line), and `dist/ctx-badge-linux-amd64` / `-arm64` and `dist/ContextBadge-windows-x64.exe` / `-arm64.exe` (cross-compiled, no C toolchain needed). To sign with a Developer ID and notarize:

```bash
CODESIGN_ID="Developer ID Application: Your Name (TEAMID)" NOTARY_PROFILE=your-notarytool-profile ./build.sh
```

The icons are drawn by `assets/icon.swift` and `assets/tray.swift`; the README images are rendered from `docs/*.html` by `docs/render.sh`.

## License

[MIT](LICENSE). Claude is a trademark of Anthropic, PBC. This project is not affiliated with Anthropic.
