package e2e

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"runtime"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/edynasty/RepoWiki/internal/flock"
	"github.com/edynasty/RepoWiki/internal/hooks"
	projectstate "github.com/edynasty/RepoWiki/internal/project"
)

const auditPayload = "AUDIT_PRIVATE_PAYLOAD_71\x1b[0m"

func TestCacheContractDiagnosticsDoNotExposeExternalPayload(t *testing.T) {
	for _, kind := range []string{"http", "chat-envelope", "responses-envelope", "malformed", "agent"} {
		t.Run(kind, func(t *testing.T) {
			x := newH(t)
			project := t.TempDir()
			if err := os.WriteFile(filepath.Join(project, "README.md"), []byte("# Local fixture\n"), 0o600); err != nil {
				t.Fatal(err)
			}
			x.ok(project, "init")
			want := "agent process exited"
			var hits atomic.Int32
			if kind == "agent" {
				x.agent("unsafe-diagnostic")
			} else {
				protocol := "openai-chat"
				if kind == "responses-envelope" {
					protocol = "openai-responses"
				}
				want = "invalid model response"
				if kind == "http" {
					want = "HTTP 400"
				}
				srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
					hits.Add(1)
					_, _ = io.Copy(io.Discard, r.Body)
					switch kind {
					case "http":
						w.WriteHeader(400)
						fmt.Fprint(w, auditPayload)
					case "malformed":
						fmt.Fprint(w, auditPayload)
					default:
						fmt.Fprintf(w, `{"error":{"message":%q}}`, strings.ReplaceAll(auditPayload, "\x1b", "\u001b"))
					}
				}))
				t.Cleanup(srv.Close)
				cfg := fmt.Sprintf("version: 1\ndefault_executor: fixture\nexecutors:\n  fixture:\n    type: api\n    base_url: %s\n    model: audit-fixture\n    protocol: %s\n", srv.URL, protocol)
				if err := os.WriteFile(filepath.Join(x.home, "config.yaml"), []byte(cfg), 0o600); err != nil {
					t.Fatal(err)
				}
			}
			assertSafe := func(surface, text string) {
				t.Helper()
				if strings.Contains(text, "AUDIT_PRIVATE_PAYLOAD_71") || strings.Contains(text, "\x1b") {
					t.Errorf("external diagnostic reached %s", surface)
				}
			}
			for _, mode := range []string{"plain", "json", "jsonl"} {
				ret := x.run(project, "generate", "--only", "overview", "--output", mode)
				if ret.code == 0 || !strings.Contains(ret.out+ret.err, want) {
					t.Errorf("%s: exit=%d, want safe diagnostic %q; got %q / %q", mode, ret.code, want, ret.out, ret.err)
				}
				assertSafe(mode+" stdout", ret.out)
				assertSafe(mode+" stderr", ret.err)
			}
			if kind != "agent" && hits.Load() != 3 {
				t.Errorf("HTTP attempts: %d, want one per invocation", hits.Load())
			}
			for _, file := range []string{"summary.json", "events.jsonl", "run.json"} {
				paths, err := filepath.Glob(filepath.Join(x.home, "worktrees", "*", "runs", "*", file))
				if err != nil || len(paths) != 3 {
					t.Fatalf("%s: got %v, %v, want all three runs", file, paths, err)
				}
				for _, p := range paths {
					data, err := os.ReadFile(p)
					if err != nil {
						t.Fatal(err)
					}
					assertSafe(file, string(data))
				}
			}
		})
	}
}

func TestCacheContractObservationLeavesStagedTransactionAndStateAlone(t *testing.T) {
	x := newH(t)
	project := t.TempDir()
	if err := os.WriteFile(filepath.Join(project, "README.md"), []byte("# Local fixture\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	x.ok(project, "init")
	x.home = filepath.Join(t.TempDir(), "missing-state")
	x.env = append(x.env, "RWIKI_HOME="+x.home)
	t.Setenv("RWIKI_HOME", x.home)

	stage := filepath.Join(project, ".rwiki", ".txn", "audit-uncommitted")
	if err := os.MkdirAll(stage, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(stage, "fixture"), []byte("uncommitted staging fixture"), 0o600); err != nil {
		t.Fatal(err)
	}
	fingerprint := func(roots ...string) map[string]string {
		t.Helper()
		got := map[string]string{}
		for _, root := range roots {
			if _, err := os.Stat(root); os.IsNotExist(err) {
				continue
			}
			err := filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
				if err != nil {
					return err
				}
				// Use os.Lstat rather than d.Info(): on Windows NTFS, WalkDir's
				// FindFirstFile/FindNextFile directory entries can return stale
				// cached parent-index timestamps for freshly mutated directories
				// until a subsequent open/stat flushes them, whereas os.Lstat
				// queries GetFileAttributesEx (live MFT metadata) immediately.
				info, err := os.Lstat(p)
				if err != nil {
					return err
				}
				var bytes []byte
				if info.Mode().IsRegular() {
					bytes, err = os.ReadFile(p)
				}
				got[p] = fmt.Sprintf("%s %s %x", info.Mode(), info.ModTime(), sha256.Sum256(bytes))
				return err
			})
			if err != nil {
				t.Fatal(err)
			}
		}
		return got
	}
	diffFingerprints := func(before, after map[string]string) string {
		var diffs []string
		relLabel := func(p string) string {
			if r, err := filepath.Rel(project, p); err == nil && !strings.HasPrefix(r, "..") {
				return "project/" + filepath.ToSlash(r)
			}
			if r, err := filepath.Rel(x.home, p); err == nil && !strings.HasPrefix(r, "..") {
				return "state/" + filepath.ToSlash(r)
			}
			return "<other>"
		}
		for k, bv := range before {
			av, ok := after[k]
			if !ok {
				diffs = append(diffs, fmt.Sprintf("DELETED %s (before=%s)", relLabel(k), bv))
			} else if av != bv {
				diffs = append(diffs, fmt.Sprintf("CHANGED %s\n  before=%s\n  after =%s", relLabel(k), bv, av))
			}
		}
		for k, av := range after {
			if _, ok := before[k]; !ok {
				diffs = append(diffs, fmt.Sprintf("ADDED   %s (after=%s)", relLabel(k), av))
			}
		}
		slices.Sort(diffs)
		return strings.Join(diffs, "\n")
	}
	before := fingerprint(project, x.home)
	for _, args := range [][]string{{"runs", "list"}, {"runs", "show"}, {"runs", "watch"}, {"logs"}, {"logs", "--follow"}} {
		got := x.run(project, args...)
		want := 4
		if len(args) == 2 && args[0] == "runs" && args[1] == "list" {
			want = 0
		}
		if got.code != want {
			t.Errorf("%v exit=%d want %d: %s / %s", args, got.code, want, got.out, got.err)
		}
	}
	if after := fingerprint(project, x.home); !reflect.DeepEqual(before, after) {
		t.Fatalf("observation changed repository or state with a staged transaction and missing state:\n%s", diffFingerprints(before, after))
	}

	// With a writer holding the lock alongside a terminal event, history
	// commands must still return without recovering the staged transaction.
	p, err := projectstate.Discover(t.Context(), project)
	if err != nil {
		t.Fatal(err)
	}
	state := p.StateDir()
	lock, held, err := flock.TryLock(filepath.Join(state, "run.lock"))
	if err != nil || !held {
		t.Fatalf("fixture lock: held=%v err=%v", held, err)
	}
	defer lock.Unlock()
	const id = "20260101T000000Z-aabbcc"
	if _, err := io.WriteString(lock.File(), "pid 1 run "+id+" generate started 2026-01-01T00:00:00Z\n"); err != nil {
		t.Fatal(err)
	}
	dir := filepath.Join(state, "runs", id)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "events.jsonl"), []byte(`{"schema_version":1,"sequence":1,"type":"run.completed","run_id":"`+id+`"}`+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	before = fingerprint(project, x.home)
	for _, args := range [][]string{{"runs", "list"}, {"runs", "show"}, {"runs", "watch"}, {"logs"}, {"logs", "--follow"}} {
		got := x.run(project, args...)
		if got.code != 0 {
			t.Errorf("active %v: exit=%d %s / %s", args, got.code, got.out, got.err)
		}
		if args[0] == "runs" && args[1] == "list" && !strings.Contains(got.out, "active:") {
			t.Error("active writer not reported by runs list")
		}
	}
	if after := fingerprint(project, x.home); !reflect.DeepEqual(before, after) {
		t.Fatalf("observation changed repository or state while a run lock was held:\n%s", diffFingerprints(before, after))
	}
}

func TestCacheContractAutoUpdateLifecycleAndLiveObservation(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("installed hook scripts and kill-based crash test run on Unix")
	}
	x := newH(t)
	x.env = append(x.env, "RWIKI_AUTO_DELAY=0")
	dir := x.repo()
	x.ok(dir, "init")
	const cite = "internal/alpha/alpha.go:1-3"
	if got := x.runIn(dir, entry("modules/alpha", "Alpha", "Initial alpha.", cite), "submit", "-"); got.code != 0 {
		t.Fatalf("seed entry: %+v", got)
	}
	x.git(dir, "add", ".rwiki")
	x.git(dir, "commit", "-qm", "seed knowledge")

	var (
		mu       sync.Mutex
		mode     = "block-complete" // block-complete | fail | block-kill
		hitCh    = make(chan struct{}, 8)
		allowCh  = make(chan struct{})
		allowSet bool
	)
	resetGate := func(nextMode string) {
		mu.Lock()
		mode = nextMode
		allowCh = make(chan struct{})
		allowSet = false
		mu.Unlock()
		for {
			select {
			case <-hitCh:
			default:
				return
			}
		}
	}
	releaseGate := func() {
		mu.Lock()
		if !allowSet {
			close(allowCh)
			allowSet = true
		}
		mu.Unlock()
	}

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var body struct {
			Messages []struct{ Role string } `json:"messages"`
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		mu.Lock()
		curMode, gate := mode, allowCh
		mu.Unlock()
		isFirst := len(body.Messages) == 0 || body.Messages[len(body.Messages)-1].Role != "tool"
		if isFirst && (curMode == "block-complete" || curMode == "block-kill") {
			select {
			case hitCh <- struct{}{}:
			default:
			}
			select {
			case <-gate:
			case <-r.Context().Done():
				return
			}
		}
		if curMode == "fail" {
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		msg := map[string]any{"role": "assistant", "content": "=== BEGIN RWIKI ENTRY ===\n" + entry("modules/alpha", "Alpha", "Refreshed alpha.", cite) + "=== END RWIKI ENTRY ==="}
		if isFirst {
			msg = map[string]any{"role": "assistant", "tool_calls": []any{map[string]any{"id": "read-alpha", "type": "function", "function": map[string]string{"name": "read_file", "arguments": `{"path":"internal/alpha/alpha.go","start_line":1,"end_line":3}`}}}}
		}
		_ = json.NewEncoder(w).Encode(map[string]any{
			"model":   "offline-model",
			"choices": []any{map[string]any{"message": msg, "finish_reason": "stop"}},
			"usage": map[string]any{
				"prompt_tokens":            1000,
				"completion_tokens":        50,
				"total_tokens":             1050,
				"prompt_tokens_details":    map[string]any{"cached_tokens": 800},
				"prompt_cache_hit_tokens":  800,
				"prompt_cache_miss_tokens": 200,
			},
		})
	}))
	defer func() { releaseGate(); srv.Close() }()

	const wantExecutor = "ds (openai-chat:offline-model)"
	cfg := fmt.Sprintf(`version: 1
default_executor: ds
executors:
  ds:
    type: api
    protocol: openai-chat
    base_url: %s
    model: offline-model
pricing:
  offline-model:
    route: %s
    provider: fixture
    currency: USD
    price_source: synthetic:auto-e2e
    effective_date: "2026-12-03"
    uncached_input_per_m: 1.0
    cached_input_per_m: 0.1
    output_per_m: 2.0
`, srv.URL, srv.URL)
	if err := os.WriteFile(filepath.Join(x.home, "config.yaml"), []byte(cfg), 0o600); err != nil {
		t.Fatal(err)
	}
	x.ok(dir, "hooks", "install", "--mode", "auto")
	j := hooks.Journal{Dir: stateDirFor(x.home, dir)}

	// Helper to append a journal event and run the real auto-update subprocess foregrounded.
	triggerEdit := func(marker string) {
		t.Helper()
		write(t, dir, map[string]string{"internal/alpha/alpha.go": strings.Replace(goFile("alpha", 260), "// F0 returns 0.", "// "+marker, 1)})
		// Disable hook spawning so this test controls the exact `rwiki hook auto-update` process lifecycle.
		gitEnv := append(append([]string(nil), x.env...), "RWIKI_HOOK_DISABLE=1")
		for _, gargs := range [][]string{{"add", "internal/alpha/alpha.go"}, {"commit", "-qm", marker}} {
			gc := exec.Command("git", gargs...)
			gc.Dir = dir
			gc.Env = gitEnv
			if out, err := gc.CombinedOutput(); err != nil {
				t.Fatalf("git %v: %v\n%s", gargs, err, out)
			}
		}
		if _, _, err := j.Record(hooks.Event{Event: "post-commit", Head: "head-" + marker}); err != nil {
			t.Fatal(err)
		}
	}

	// 1. Live auto-update -> active detection -> runs list/watch + logs --follow -> completed + pricing!
	resetGate("block-complete")
	triggerEdit("F0 returns live auto v1.")
	autoCmd := x.cmd(dir, "", "hook", "auto-update", "--project", dir)
	var autoOut bytes.Buffer
	autoCmd.Stdout, autoCmd.Stderr = &autoOut, &autoOut
	if err := autoCmd.Start(); err != nil {
		t.Fatal(err)
	}
	select {
	case <-hitCh:
	case <-time.After(10 * time.Second):
		releaseGate()
		_ = autoCmd.Wait()
		t.Fatalf("auto-update did not reach mock HTTP:\n%s", autoOut.String())
	}

	// While auto-update holds run.lock, verify runs list reports active auto-update ID & status=running!
	listRes := x.run(dir, "--json", "runs", "list")
	if listRes.code != 0 {
		releaseGate()
		_ = autoCmd.Wait()
		t.Fatalf("runs list during active auto-update failed: %+v", listRes)
	}
	var listDoc struct {
		Active string `json:"active"`
		Runs   []struct {
			RunID     string `json:"run_id"`
			Operation string `json:"operation"`
			Executor  string `json:"executor"`
			Status    string `json:"status"`
		} `json:"runs"`
	}
	if err := json.Unmarshal([]byte(listRes.out), &listDoc); err != nil {
		releaseGate()
		_ = autoCmd.Wait()
		t.Fatal(err)
	}
	if len(listDoc.Runs) == 0 {
		releaseGate()
		_ = autoCmd.Wait()
		t.Fatalf("expected active auto-update run in list: %s", listRes.out)
	}
	activeRunID := listDoc.Runs[0].RunID
	if !strings.Contains(listDoc.Active, activeRunID) || !strings.Contains(listDoc.Active, "auto-update") {
		releaseGate()
		_ = autoCmd.Wait()
		t.Fatalf("ActiveDescription missing auto-update ID: active=%q runID=%q", listDoc.Active, activeRunID)
	}
	if listDoc.Runs[0].Status != "running" || listDoc.Runs[0].Operation != "auto-update" || listDoc.Runs[0].Executor != wantExecutor {
		releaseGate()
		_ = autoCmd.Wait()
		t.Fatalf("active auto-update meta mismatch: %+v", listDoc.Runs[0])
	}

	// Start live `rwiki runs watch` and `rwiki logs --follow` while auto-update is still running!
	watchCmd := x.cmd(dir, "", "runs", "watch", activeRunID, "--output", "jsonl", "--interval", "50")
	var watchOut, watchErr bytes.Buffer
	watchCmd.Stdout, watchCmd.Stderr = &watchOut, &watchErr
	if err := watchCmd.Start(); err != nil {
		releaseGate()
		_ = autoCmd.Wait()
		t.Fatal(err)
	}
	followCmd := x.cmd(dir, "", "--json", "logs", "--run", activeRunID, "--follow")
	var followOut, followErr bytes.Buffer
	followCmd.Stdout, followCmd.Stderr = &followOut, &followErr
	if err := followCmd.Start(); err != nil {
		releaseGate()
		_ = watchCmd.Process.Kill()
		_ = autoCmd.Wait()
		t.Fatal(err)
	}
	// Let both followers complete their initial active poll before releasing the HTTP gate.
	time.Sleep(150 * time.Millisecond)
	releaseGate()

	if err := autoCmd.Wait(); err != nil {
		t.Fatalf("auto-update wait: %v\n%s", err, autoOut.String())
	}
	if err := watchCmd.Wait(); err != nil {
		t.Fatalf("runs watch wait: %v\nout=%s\nerr=%s", err, watchOut.String(), watchErr.String())
	}
	if err := followCmd.Wait(); err != nil {
		t.Fatalf("logs --follow wait: %v\nout=%s\nerr=%s", err, followOut.String(), followErr.String())
	}
	for name, stream := range map[string]string{"runs watch": watchOut.String(), "logs --follow": followOut.String()} {
		if !strings.Contains(stream, `"type":"run.started"`) || !strings.Contains(stream, `"type":"run.completed"`) || !strings.Contains(stream, wantExecutor) {
			t.Fatalf("%s did not follow auto-update to completion with executor:\n%s", name, stream)
		}
	}

	// After completion, runs show must report status=completed, executor, and P3 reference pricing!
	showRes := x.run(dir, "--json", "runs", "show", activeRunID)
	if showRes.code != 0 {
		t.Fatalf("runs show after completion: %+v", showRes)
	}
	var showDoc struct {
		Meta struct {
			Status    string `json:"status"`
			Operation string `json:"operation"`
			Executor  string `json:"executor"`
		} `json:"meta"`
		Report struct {
			Executor string `json:"executor"`
			Cost     struct {
				Basis string `json:"basis"`
			} `json:"cost"`
		} `json:"report"`
	}
	if err := json.Unmarshal([]byte(showRes.out), &showDoc); err != nil {
		t.Fatal(err)
	}
	if showDoc.Meta.Status != "completed" || showDoc.Meta.Operation != "auto-update" || showDoc.Meta.Executor != wantExecutor || showDoc.Report.Executor != wantExecutor || showDoc.Report.Cost.Basis != "reference" {
		t.Fatalf("completed auto-update show mismatch: %+v", showDoc)
	}

	// 2. Failed auto-update -> transitions to status=failed cleanly.
	resetGate("fail")
	triggerEdit("F0 returns live auto v2 fail.")
	failRun := x.run(dir, "hook", "auto-update", "--project", dir)
	if failRun.code != 0 {
		t.Fatalf("hook auto-update exited unexpectedly: %+v", failRun)
	}
	failList := x.run(dir, "--json", "runs", "list")
	if failList.code != 0 {
		t.Fatalf("runs list after failed auto-update: %+v", failList)
	}
	if err := json.Unmarshal([]byte(failList.out), &listDoc); err != nil {
		t.Fatal(err)
	}
	if listDoc.Active != "" || len(listDoc.Runs) < 2 || listDoc.Runs[0].Operation != "auto-update" || listDoc.Runs[0].Status != "failed" {
		t.Fatalf("failed auto-update not recorded as failed: active=%q top=%+v", listDoc.Active, listDoc.Runs[0])
	}

	// 3. Abnormally terminated (SIGKILL) auto-update -> kernel releases lock -> detected as interrupted!
	resetGate("block-kill")
	triggerEdit("F0 returns live auto v3 crash.")
	crashCmd := x.cmd(dir, "", "hook", "auto-update", "--project", dir)
	if err := crashCmd.Start(); err != nil {
		t.Fatal(err)
	}
	select {
	case <-hitCh:
	case <-time.After(10 * time.Second):
		_ = crashCmd.Process.Kill()
		_ = crashCmd.Wait()
		t.Fatal("crash auto-update did not reach mock HTTP")
	}
	if err := crashCmd.Process.Kill(); err != nil {
		t.Fatal(err)
	}
	_ = crashCmd.Wait()
	releaseGate()

	crashList := x.run(dir, "--json", "runs", "list")
	if crashList.code != 0 {
		t.Fatalf("runs list after crashed auto-update: %+v", crashList)
	}
	var crashDoc struct {
		Active string `json:"active"`
		Runs   []struct {
			RunID     string `json:"run_id"`
			Operation string `json:"operation"`
			Status    string `json:"status"`
			Evidence  struct {
				RecordsError string `json:"records_error"`
			} `json:"evidence"`
		} `json:"runs"`
	}
	if err := json.Unmarshal([]byte(crashList.out), &crashDoc); err != nil {
		t.Fatal(err)
	}
	if crashDoc.Active != "" || len(crashDoc.Runs) < 3 || crashDoc.Runs[0].Operation != "auto-update" || crashDoc.Runs[0].Status != "interrupted" || crashDoc.Runs[0].Evidence.RecordsError != "final_run_meta_missing" {
		t.Fatalf("crashed auto-update not classified as interrupted: active=%q top=%+v", crashDoc.Active, crashDoc.Runs[0])
	}
}
