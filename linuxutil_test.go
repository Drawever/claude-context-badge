package main

import "testing"

func TestDataDirFromArgs(t *testing.T) {
	cases := []struct {
		args []string
		want string
	}{
		{[]string{"/usr/lib/claude-desktop/claude", "--type=renderer", "--user-data-dir=/home/a b/.config/Claude-B", "--lang=en"}, "/home/a b/.config/Claude-B"},
		{[]string{"/opt/Claude/claude", "--user-data-dir", "/home/x/.config/Claude", "--type=gpu-process"}, "/home/x/.config/Claude"},
		{[]string{"/usr/bin/code", "--type=renderer"}, ""},
	}
	for _, c := range cases {
		if got := dataDirFromArgs(c.args); got != c.want {
			t.Errorf("dataDirFromArgs(%q) = %q, want %q", c.args, got, c.want)
		}
	}
}

func TestDataDirFromPsLine(t *testing.T) {
	line := "/Applications/Claude.app/Contents/Frameworks/Claude Helper.app/Contents/MacOS/Claude Helper --type=gpu-process --user-data-dir=/Users/a/Library/Application Support/Claude-B --gpu-preferences=WAAA"
	if got := dataDirFromPsLine(line); got != "/Users/a/Library/Application Support/Claude-B" {
		t.Errorf("got %q", got)
	}
}

func TestIsClaudeDesktopProcess(t *testing.T) {
	yes := [][]string{
		{"/usr/lib/claude-desktop/claude", "--type=renderer", "--user-data-dir=/home/a/.config/Claude"},
		{"/usr/lib/electron/electron", "/usr/lib/claude-desktop/app.asar", "--user-data-dir=/home/a/.config/Work"},
		{"/opt/x/electron", "--type=utility", "--user-data-dir=/home/a/.config/Claude-B"},
	}
	no := [][]string{
		{"/usr/bin/code", "--type=renderer", "--user-data-dir=/home/a/.config/Code"},
		{"/home/a/.local/bin/claude", "--resume", "abc"}, // Claude Code CLI: no data dir
		{},
	}
	for _, a := range yes {
		if !isClaudeDesktopProcess(a) {
			t.Errorf("expected Claude: %q", a)
		}
	}
	for _, a := range no {
		if isClaudeDesktopProcess(a) {
			t.Errorf("expected not Claude: %q", a)
		}
	}
}

func TestDesktopQuote(t *testing.T) {
	cases := map[string]string{
		"/home/a/.claude-ctx-badge/ctx-badge": `"/home/a/.claude-ctx-badge/ctx-badge"`,
		"/home/a b/x":                         `"/home/a b/x"`,
		`/home/$x/100%`:                       `"/home/\\$x/100%%"`,
	}
	for in, want := range cases {
		if got := desktopQuote(in); got != want {
			t.Errorf("desktopQuote(%q) = %q, want %q", in, got, want)
		}
	}
}
