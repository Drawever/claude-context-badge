// claude-ctx-badge: shows each Claude desktop sidebar session's context size and idle time.
//
//	ctx-badge install     copy itself to ~/.claude-ctx-badge, start at login, add the badge to Claude
//	ctx-badge uninstall   put Claude's original file back and remove everything
//	ctx-badge serve       helper on 127.0.0.1:47821 + keeps the badge patched in (what the login agent runs)
//	ctx-badge patch       patch Claude's start-up script now (turns auto-patching back on)
//	ctx-badge restore     put Claude's original file back and stop auto-patching
//	ctx-badge status      show what is patched
//	ctx-badge edit        open your own copy of the badge (~/.claude-ctx-badge/badge.js)
//
// How: GET /sessions returns {local_id: {"tokens": n, "last": ms}} (no titles or content), and the badge
// (badge.js) is appended to the start-up script claude.ai loads (index-*.js) inside Claude's Chromium disk
// cache. Those assets are immutable, so Chromium serves them from the cache. When Claude ships a new web
// build, `serve` patches the new file within seconds; it loads the next time Claude starts.
// (A reload isn't enough: Chromium keeps the script the open page already ran in memory.)
//
// Chromium "simple cache" entry (<hash>_0), version 5:
//
//	header(24) | key | stream1 = body | EOF1(24) | stream0 = response info pickle | sha256(key)? | EOF0(24)
//	EOF = <u64 magic><u32 flags><u32 crc32 of the stream><u32 stream_size><u32 pad>; flags 1 = crc, 2 = key sha256
//
// The body is stored as received (zstd), so we decode, append, re-encode, and fix crc + content-length.
package main

import (
	"bytes"
	"compress/gzip"
	"crypto/sha1"
	"crypto/sha256"
	_ "embed"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"hash/crc32"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/klauspost/compress/zstd"
)

//go:embed badge.js
var defaultBadge []byte

const port = 47821

var (
	home, _     = os.UserHomeDir()
	stateDir    = envOr("CTX_STATE", filepath.Join(home, ".claude-ctx-badge"))
	backupRoot  = envOr("CTX_BADGE_BACKUP", filepath.Join(stateDir, "cache-backup"))
	offFlag     = filepath.Join(stateDir, "autopatch-off")
	userBadge   = filepath.Join(stateDir, "badge.js")
	projectsDir = filepath.Join(home, ".claude", "projects")
)

func envOr(k, def string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return def
}

func logf(format string, a ...any) {
	fmt.Fprintf(os.Stderr, "%s %s\n", time.Now().Format("2006-01-02 15:04:05"), fmt.Sprintf(format, a...))
}

// ── 1. Session data ──────────────────────────────────────────────────────────────────────────────────────

type tokEntry struct {
	mtime  time.Time
	size   int64
	tokens *int
}

var (
	tokMu    sync.Mutex
	tokCache = map[string]tokEntry{}
)

func lastContextTokens(path string) *int {
	st, err := os.Stat(path)
	if err != nil {
		return nil
	}
	tokMu.Lock()
	hit, ok := tokCache[path]
	tokMu.Unlock()
	if ok && hit.mtime.Equal(st.ModTime()) && hit.size == st.Size() {
		return hit.tokens
	}
	f, err := os.Open(path)
	if err != nil {
		return nil
	}
	defer f.Close()
	off := st.Size() - 2_000_000 // read the tail only
	if off < 0 {
		off = 0
	}
	f.Seek(off, io.SeekStart)
	data, _ := io.ReadAll(f)
	lines := bytes.Split(data, []byte("\n"))
	var tokens *int
	for i := len(lines) - 1; i >= 0; i-- {
		var row struct {
			Type        string `json:"type"`
			IsSidechain bool   `json:"isSidechain"`
			Message     struct {
				Usage *struct {
					In    int `json:"input_tokens"`
					Read  int `json:"cache_read_input_tokens"`
					Write int `json:"cache_creation_input_tokens"`
					Out   int `json:"output_tokens"`
				} `json:"usage"`
			} `json:"message"`
		}
		if json.Unmarshal(lines[i], &row) != nil || row.IsSidechain || row.Type != "assistant" || row.Message.Usage == nil {
			continue
		}
		u := row.Message.Usage
		t := u.In + u.Read + u.Write + u.Out
		tokens = &t
		break
	}
	tokMu.Lock()
	tokCache[path] = tokEntry{st.ModTime(), st.Size(), tokens}
	tokMu.Unlock()
	return tokens
}

type sessionInfo struct {
	Tokens *int `json:"tokens"`
	Last   any  `json:"last"`
}

func collect() map[string]sessionInfo {
	out := map[string]sessionInfo{}
	var metas []string
	for _, p := range profiles() { // session ids are unique, so every Claude app's sessions share one map
		m, _ := filepath.Glob(filepath.Join(p.sessions(), "*", "*", "local_*.json"))
		metas = append(metas, m...)
	}
	for _, m := range metas {
		raw, err := os.ReadFile(m)
		if err != nil {
			continue
		}
		var d struct {
			SessionID    string `json:"sessionId"`
			Cli          string `json:"cliSessionId"`
			LastCli      string `json:"lastAssistantCliSessionId"`
			LastActivity any    `json:"lastActivityAt"`
			IsArchived   bool   `json:"isArchived"`
		}
		if json.Unmarshal(raw, &d) != nil || d.SessionID == "" || d.IsArchived {
			continue
		}
		cli := d.LastCli
		if cli == "" {
			cli = d.Cli
		}
		var tokens *int
		if cli != "" {
			if hits, _ := filepath.Glob(filepath.Join(projectsDir, "*", cli+".jsonl")); len(hits) > 0 {
				tokens = lastContextTokens(hits[0])
			}
		}
		out[d.SessionID] = sessionInfo{tokens, d.LastActivity}
	}
	return out
}

// lastBadgeHit is when a badge running in Claude last asked for data (unix ns): proof that Claude shows it.
var lastBadgeHit atomic.Int64

func handleSessions(w http.ResponseWriter, r *http.Request) {
	if prev := lastBadgeHit.Swap(time.Now().UnixNano()); time.Since(time.Unix(0, prev)) > 150*time.Second {
		logf("Claude is showing the badge")
	}
	body, _ := json.Marshal(collect())
	h := w.Header()
	h.Set("Content-Type", "application/json")
	h.Set("Access-Control-Allow-Origin", "*")
	h.Set("Cache-Control", "no-store")
	w.Write(body)
}

// ── 2. Cache patch ───────────────────────────────────────────────────────────────────────────────────────

const (
	magicH uint64 = 0xFCFB6D1BA7725C30
	magicE uint64 = 0xF4FA6F45970D41D8
)

var (
	keyRE     = regexp.MustCompile(`^1/0/https://assets-proxy\.anthropic\.com/claude-ai/v2/assets/v1/index-[A-Za-z0-9_-]+\.js$`)
	preloadRE = regexp.MustCompile(`rel="modulepreload" href="https://assets-proxy\.anthropic\.com/claude-ai/v2/assets/v1/(index-[\w-]+\.js)"`)
	encRE     = regexp.MustCompile(`(?i)\x00content-encoding:([a-z0-9-]+)`)
	clenRE    = regexp.MustCompile(`(?i)(\x00content-length:)\d+`)
	mark      = []byte("/*claude-ctx-badge")
	magicEB   = binary.LittleEndian.AppendUint64(nil, magicE)
)

func currentBadge() ([]byte, string) {
	if b, err := os.ReadFile(userBadge); err == nil {
		return b, userBadge
	}
	return defaultBadge, "built-in"
}

func badgeTag(badge []byte) []byte {
	sum := sha256.Sum256(badge)
	return []byte(string(mark) + ":" + hex.EncodeToString(sum[:])[:12] + "*/")
}

type cacheFile struct{ path, key string }

func cacheFiles(cacheDir string, re *regexp.Regexp) []cacheFile {
	var out []cacheFile
	paths, _ := filepath.Glob(filepath.Join(cacheDir, "*_0"))
	head := make([]byte, 24+300)
	for _, p := range paths {
		f, err := os.Open(p)
		if err != nil {
			continue
		}
		n, _ := io.ReadFull(f, head)
		f.Close()
		if n < 24 || binary.LittleEndian.Uint64(head) != magicH {
			continue
		}
		klen := int(binary.LittleEndian.Uint32(head[12:]))
		if 24+klen > n {
			continue
		}
		if key := string(head[24 : 24+klen]); re.MatchString(key) {
			out = append(out, cacheFile{p, key})
		}
	}
	return out
}

type layout struct{ bodyStart, eof1, s0Start, size0, eof0 int }

func split(b []byte) (layout, error) {
	var L layout
	if len(b) < 48 {
		return L, errors.New("entry too small")
	}
	L.bodyStart = 24 + int(binary.LittleEndian.Uint32(b[12:]))
	i := bytes.Index(b[L.bodyStart:], magicEB) // first EOF ends stream 1 (the body)
	if i < 0 {
		return L, errors.New("incomplete entry")
	}
	L.eof1 = L.bodyStart + i
	L.eof0 = len(b) - 24 // last EOF ends stream 0
	if !bytes.Equal(b[L.eof0:L.eof0+8], magicEB) {
		return L, errors.New("unexpected entry layout")
	}
	flags0 := binary.LittleEndian.Uint32(b[L.eof0+8:])
	L.size0 = int(binary.LittleEndian.Uint32(b[L.eof0+16:]))
	L.s0Start = L.eof1 + 24
	sha := 0
	if flags0&2 != 0 {
		sha = 32
	}
	if L.s0Start+L.size0+sha != L.eof0 {
		return L, errors.New("stream 0 size mismatch")
	}
	return L, nil
}

type entry struct {
	b        []byte
	L        layout
	body, s0 []byte
	enc      string
}

func readEntry(path string) (*entry, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	L, err := split(b)
	if err != nil {
		return nil, err
	}
	e := &entry{b: b, L: L, body: b[L.bodyStart:L.eof1], s0: b[L.s0Start : L.s0Start+L.size0]}
	if m := encRE.FindSubmatch(e.s0); m != nil {
		e.enc = strings.ToLower(string(m[1]))
	}
	return e, nil
}

var (
	zdec, _ = zstd.NewReader(nil)
	zenc, _ = zstd.NewWriter(nil, zstd.WithEncoderLevel(zstd.SpeedBestCompression), zstd.WithWindowSize(1<<20))
)

func decode(body []byte, enc string) ([]byte, error) {
	switch enc {
	case "zstd":
		return zdec.DecodeAll(body, nil)
	case "gzip":
		r, err := gzip.NewReader(bytes.NewReader(body))
		if err != nil {
			return nil, err
		}
		return io.ReadAll(r)
	case "", "identity":
		return body, nil
	}
	return nil, fmt.Errorf("%s-encoded entry not supported", enc)
}

func encode(js []byte, enc string) []byte {
	switch enc {
	case "zstd":
		return zenc.EncodeAll(js, nil)
	case "gzip":
		var buf bytes.Buffer
		w := gzip.NewWriter(&buf)
		w.Write(js)
		w.Close()
		return buf.Bytes()
	}
	return js
}

// fixHeaders rewrites content-length inside the HttpResponseInfo pickle (raw headers are a pickled string).
func fixHeaders(s0 []byte, newLen int) ([]byte, error) {
	h := bytes.Index(s0, []byte("HTTP/"))
	if h < 4 {
		return nil, errors.New("no response headers")
	}
	slen := int(int32(binary.LittleEndian.Uint32(s0[h-4:])))
	if h+slen > len(s0) {
		return nil, errors.New("bad header length")
	}
	raw := s0[h : h+slen]
	newRaw := clenRE.ReplaceAll(raw, []byte("${1}"+strconv.Itoa(newLen)))
	padOld, padNew := (4-slen%4)%4, (4-len(newRaw)%4)%4
	out := append([]byte{}, s0[:h-4]...)
	out = binary.LittleEndian.AppendUint32(out, uint32(len(newRaw)))
	out = append(out, newRaw...)
	out = append(out, make([]byte, padNew)...)
	out = append(out, s0[h+slen+padOld:]...)
	binary.LittleEndian.PutUint32(out, uint32(len(out)-4)) // pickle header: payload size
	return out, nil
}

// Chromium names each cache file after its key: the first 8 bytes of SHA-1("1/0/" + URL), little-endian, in hex.
// So the few entries we need are opened directly instead of scanning the cache (often 100k+ files).
const assetBase = "https://assets-proxy.anthropic.com/claude-ai/v2/assets/v1/"

// The claude.ai page the desktop app loads; it names the start-up script in a <link rel=modulepreload>.
var pageURLs = []string{"https://claude.ai/epitaxy?coldLaunch=1", "https://claude.ai/epitaxy", "https://claude.ai/"}

func entryPath(cacheDir, url string) string {
	sum := sha1.Sum([]byte("1/0/" + url))
	return filepath.Join(cacheDir, fmt.Sprintf("%016x_0", binary.LittleEndian.Uint64(sum[:8])))
}

// lookup returns the cache file for url, if present (its stored key is checked, so a hash collision can't match).
func lookup(cacheDir, url string) (string, bool) {
	p := entryPath(cacheDir, url)
	f, err := os.Open(p)
	if err != nil {
		return "", false
	}
	defer f.Close()
	want := "1/0/" + url
	head := make([]byte, 24+len(want))
	if n, _ := io.ReadFull(f, head); n < len(head) || binary.LittleEndian.Uint64(head) != magicH ||
		int(binary.LittleEndian.Uint32(head[12:])) != len(want) || string(head[24:]) != want {
		return "", false
	}
	return p, true
}

func pageNames(cacheDir string) map[string]bool {
	names := map[string]bool{}
	for _, u := range pageURLs {
		p, ok := lookup(cacheDir, u)
		if !ok {
			continue
		}
		e, err := readEntry(p)
		if err != nil {
			continue
		}
		if html, err := decode(e.body, e.enc); err == nil {
			for _, m := range preloadRE.FindAllSubmatch(html, -1) {
				names[string(m[1])] = true
			}
		}
	}
	return names
}

func startupNames(cacheDir string) map[string]bool {
	names := pageNames(cacheDir)
	if len(names) == 0 { // page not cached (that Claude hasn't run lately): use the entry script found by a past scan
		if n := knownEntryScript(cacheDir); n != "" {
			names[n] = true
		}
	}
	return names
}

func startupEntries(cacheDir string) []cacheFile {
	var out []cacheFile
	for name := range startupNames(cacheDir) {
		if p, ok := lookup(cacheDir, assetBase+name); ok {
			out = append(out, cacheFile{p, "1/0/" + assetBase + name})
		}
	}
	return out
}

// ── Fallback for a cache without the page: find the entry script by scanning (slow), once, and remember it.

var (
	scriptsFile = filepath.Join(stateDir, "entry-scripts.json") // {cache folder: index-*.js}
	fbMu        sync.Mutex
	lastScan    = map[string]time.Time{}
)

func knownEntryScripts() map[string]string {
	m := map[string]string{}
	if b, err := os.ReadFile(scriptsFile); err == nil {
		json.Unmarshal(b, &m)
	}
	return m
}

func knownEntryScript(cacheDir string) string {
	fbMu.Lock()
	defer fbMu.Unlock()
	if n := knownEntryScripts()[cacheDir]; n != "" {
		if _, ok := lookup(cacheDir, assetBase+n); ok {
			return n
		}
	}
	return ""
}

// findEntryScripts scans the caches that have neither the page nor a remembered entry script.
// Each cache is scanned at most every 30 minutes; the app runs this in the background only.
func findEntryScripts() (found bool) {
	for _, p := range profiles() {
		c := p.cache()
		if len(startupNames(c)) > 0 {
			continue
		}
		fbMu.Lock()
		recent := time.Since(lastScan[c]) < 30*time.Minute
		if !recent {
			lastScan[c] = time.Now()
		}
		fbMu.Unlock()
		if recent {
			continue
		}
		start := time.Now()
		n := newestEntryScript(c)
		logf("scanned %s cache for its start-up script in %s: %q", p.Name, time.Since(start).Round(time.Millisecond), n)
		if n == "" {
			continue
		}
		fbMu.Lock()
		m := knownEntryScripts()
		m[c] = n
		if b, err := json.Marshal(m); err == nil {
			writeAtomic(scriptsFile, b, 0o644)
		}
		fbMu.Unlock()
		found = true
	}
	return found
}

// newestEntryScript returns the most recently cached index-*.js that is claude.ai's entry script
// (it starts with globalThis.__earlyRun; the other index-*.js chunks don't). Slow: reads every entry's key.
func newestEntryScript(cacheDir string) string {
	files := cacheFiles(cacheDir, keyRE)
	mtime := map[string]time.Time{}
	for _, cf := range files {
		if st, err := os.Stat(cf.path); err == nil {
			mtime[cf.path] = st.ModTime()
		}
	}
	sort.Slice(files, func(i, j int) bool { return mtime[files[i].path].After(mtime[files[j].path]) })
	for i, cf := range files {
		if i >= 60 {
			break
		}
		e, err := readEntry(cf.path)
		if err != nil {
			continue
		}
		if js, err := decode(e.body, e.enc); err == nil && bytes.HasPrefix(js, []byte("globalThis.__earlyRun")) {
			return baseName(cf.key)
		}
	}
	return ""
}

func baseName(key string) string { return key[strings.LastIndex(key, "/")+1:] }

// patchFile appends the badge. Returns true if it changed the file.
func patchFile(path string, badge []byte, backupDir string) (bool, error) {
	e, err := readEntry(path)
	if err != nil {
		return false, err
	}
	js, err := decode(e.body, e.enc)
	if err != nil {
		return false, err
	}
	tag := badgeTag(badge)
	if bytes.Contains(js, tag) {
		return false, nil
	}
	if i := bytes.Index(js, append([]byte("\n"), mark...)); i >= 0 {
		js = js[:i] // older badge: drop it
	} else {
		if err := copyFile(path, filepath.Join(backupDir, filepath.Base(path)), 0o600); err != nil {
			return false, fmt.Errorf("backup: %w", err)
		}
	}
	var src bytes.Buffer
	src.Write(js)
	src.WriteString("\n")
	src.Write(tag)
	src.WriteString("\ntry{if(window.top===window){")
	src.Write(badge)
	src.WriteString("\n}}catch(e){console.warn('[ctx-badge]',e)}\n")
	newBody := encode(src.Bytes(), e.enc)
	newS0, err := fixHeaders(e.s0, len(newBody))
	if err != nil {
		return false, err
	}
	L, b := e.L, e.b
	sha := b[L.s0Start+L.size0 : L.eof0]
	eof := func(flags uint32, data []byte, size int) []byte {
		o := binary.LittleEndian.AppendUint64(nil, magicE)
		o = binary.LittleEndian.AppendUint32(o, flags)
		o = binary.LittleEndian.AppendUint32(o, crc32.ChecksumIEEE(data))
		o = binary.LittleEndian.AppendUint32(o, uint32(size))
		return binary.LittleEndian.AppendUint32(o, 0)
	}
	var out bytes.Buffer
	out.Write(b[:L.bodyStart])
	out.Write(newBody)
	out.Write(eof(binary.LittleEndian.Uint32(b[L.eof1+8:]), newBody, 0))
	out.Write(newS0)
	out.Write(sha)
	out.Write(eof(binary.LittleEndian.Uint32(b[L.eof0+8:]), newS0, len(newS0)))
	return true, writeAtomic(path, out.Bytes(), 0o600)
}

// patchAll patches every Claude app's start-up entry lacking the current badge, skipping files written < minAge ago.
func patchAll(minAge time.Duration) (done []string) {
	badge, _ := currentBadge()
	for _, p := range profiles() {
		for _, cf := range startupEntries(p.cache()) {
			if st, err := os.Stat(cf.path); err != nil || time.Since(st.ModTime()) < minAge {
				continue
			}
			changed, err := patchFile(cf.path, badge, p.backup())
			if err != nil {
				logf("can't patch %s/%s: %v", p.Name, baseName(cf.key), err)
			} else if changed {
				done = append(done, p.Name+": "+baseName(cf.key))
			}
		}
	}
	return done
}

// restoreAll puts every backed-up original back (for the Claude folders that still exist) and drops the backups.
func restoreAll() int {
	n := 0
	for _, p := range profiles() {
		backups, _ := filepath.Glob(filepath.Join(p.backup(), "*_0"))
		for _, f := range backups {
			if dst := filepath.Join(p.cache(), filepath.Base(f)); fileExists(dst) && copyFile(f, dst, 0o600) == nil {
				n++
			}
			os.Remove(f)
		}
	}
	return n
}

// claudeState sums up the Claude apps: how many have a cached start-up script, and whether any lacks the badge.
func claudeState() (ready int, pending bool) {
	badge, _ := currentBadge()
	tag := badgeTag(badge)
	for _, p := range profiles() {
		if len(startupNames(p.cache())) == 0 {
			continue
		}
		ready++
		for _, cf := range startupEntries(p.cache()) {
			if e, err := readEntry(cf.path); err == nil {
				if js, err := decode(e.body, e.enc); err == nil && !bytes.Contains(js, tag) {
					pending = true
				}
			}
		}
	}
	return
}

func watch() {
	for {
		if _, err := os.Stat(offFlag); err != nil {
			for _, name := range patchAll(15 * time.Second) {
				logf("patched %s — %s to load the badge", name, reopenHint)
			}
		}
		if !findEntryScripts() {
			time.Sleep(10 * time.Second)
		}
	}
}

// ── 3. Install ───────────────────────────────────────────────────────────────────────────────────────────

func copyFile(src, dst string, mode os.FileMode) error {
	b, err := os.ReadFile(src)
	if err != nil {
		return err
	}
	return writeAtomic(dst, b, mode)
}

func writeAtomic(path string, b []byte, mode os.FileMode) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	tmp := path + ".ctxtmp"
	if err := os.WriteFile(tmp, b, mode); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}

func helperUp() bool {
	c := http.Client{Timeout: time.Second}
	r, err := c.Get(fmt.Sprintf("http://127.0.0.1:%d/sessions", port))
	if err != nil {
		return false
	}
	r.Body.Close()
	return r.StatusCode == 200
}

func ok(format string, a ...any)   { fmt.Printf("\033[1;32m✓\033[0m "+format+"\n", a...) }
func warn(format string, a ...any) { fmt.Printf("\033[1;33m!\033[0m "+format+"\n", a...) }

func fileExists(p string) bool { _, err := os.Stat(p); return err == nil }

func status() {
	badge, src := currentBadge()
	tag := badgeTag(badge)
	backups := 0
	for _, p := range profiles() {
		run := ""
		if p.Running {
			run = " (running)"
		}
		fmt.Printf("%s%s  %s\n", p.Name, run, p.Dir)
		entries := startupEntries(p.cache())
		if len(entries) == 0 {
			fmt.Println("  start-up script not cached yet")
		}
		for _, cf := range entries {
			state := "original"
			if e, err := readEntry(cf.path); err != nil {
				state = "unreadable (" + err.Error() + ")"
			} else if js, err := decode(e.body, e.enc); err != nil {
				state = "unreadable (" + err.Error() + ")"
			} else if bytes.Contains(js, tag) {
				state = "current badge"
			} else if bytes.Contains(js, mark) {
				state = "older badge"
			}
			fmt.Printf("  %s: %s\n", baseName(cf.key), state)
		}
		b, _ := filepath.Glob(filepath.Join(p.backup(), "*_0"))
		backups += len(b)
	}
	auto := "on"
	if fileExists(offFlag) {
		auto = "off"
	}
	helper := "not running"
	if helperUp() {
		helper = "running"
	}
	fmt.Printf("badge: %s | auto-patching: %s | helper: %s | backups: %d\n", src, auto, helper, backups)
}

func edit() error {
	if !fileExists(userBadge) {
		if err := writeAtomic(userBadge, defaultBadge, 0o644); err != nil {
			return err
		}
	}
	fmt.Printf("Editing %s — save it, wait ~10 s, then %s.\nDelete the file to go back to the built-in badge.\n", userBadge, reopenHint)
	return openText(userBadge)
}

func main() {
	cmd := "help"
	if len(os.Args) > 1 && !strings.HasPrefix(os.Args[1], "-psn") {
		cmd = os.Args[1]
	} else if appModeDefault() {
		cmd = "app" // opened from Finder / the desktop: run in the menu bar or tray
	}
	os.MkdirAll(stateDir, 0o755)
	var err error
	switch cmd {
	case "serve":
		go watch()
		logf("serving 127.0.0.1:%d", port)
		http.HandleFunc("/sessions", handleSessions)
		err = http.ListenAndServe("127.0.0.1:"+envOr("CTX_BADGE_PORT", strconv.Itoa(port)), nil)
	case "app":
		runMenuBar()
	case "install":
		err = install()
	case "uninstall":
		uninstall()
	case "patch":
		os.Remove(offFlag)
		findEntryScripts()
		if ready, _ := claudeState(); ready == 0 {
			err = errors.New("couldn't find Claude's start-up script in the cache; open Claude once and retry")
			break
		}
		if done := patchAll(0); len(done) > 0 {
			fmt.Println("patched", strings.Join(done, ", "))
		} else {
			fmt.Println("already patched")
		}
		fmt.Println("If Claude is open, " + reopenHint + " to load it.")
	case "restore":
		os.WriteFile(offFlag, nil, 0o644)
		fmt.Printf("restored %d file(s); auto-patching is off until you run `patch`. %s to remove the badges.\n", restoreAll(), reopenHint)
	case "status":
		status()
	case "edit":
		err = edit()
	default:
		fmt.Println(usage)
	}
	if err != nil {
		fmt.Fprintf(os.Stderr, "\033[1;31m✗\033[0m %v\n", err)
		os.Exit(1)
	}
}

const usage = `ctx-badge — context size + idle time on every Claude desktop sidebar session

  Open the Context Badge app for the menu bar / tray version. Command line:

  ctx-badge install     install for this user (starts at login) and add the badge
  ctx-badge uninstall   put Claude's original file back and remove everything
  ctx-badge status      show what is patched
  ctx-badge edit        customize the badge (colors, thresholds, layout)
  ctx-badge patch       patch Claude now (turns auto-patching back on)
  ctx-badge restore     put Claude's original file back and pause auto-patching
  ctx-badge serve       run the helper in the foreground (the login agent does this)`
