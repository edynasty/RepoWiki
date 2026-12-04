package e2e

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/edynasty/RepoWiki/internal/flock"
	"github.com/edynasty/RepoWiki/internal/hooks"
)

func TestRCAutoUpdateExecutors(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("installed hook scripts run on Unix in this test")
	}
	for _, mode := range []string{"agent", "api"} {
		t.Run(mode, func(t *testing.T) {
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
			var requests atomic.Int32
			var cfg string
			if mode == "agent" {
				self, err := os.Executable()
				if err != nil {
					t.Fatal(err)
				}
				cfg = fmt.Sprintf("default_executor: offline\nexecutors:\n  offline:\n    type: agent\n    command: [%q, \"{prompt}\"]\n    env:\n      RWIKI_E2E_AGENT: ok\n", filepath.ToSlash(self))
			} else {
				server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
					var body struct {
						Model    string                  `json:"model"`
						Effort   string                  `json:"reasoning_effort"`
						Messages []struct{ Role string } `json:"messages"`
					}
					if err := json.NewDecoder(r.Body).Decode(&body); err != nil || body.Model != "offline-model" || body.Effort != "medium" {
						t.Error("auto updater did not inherit the API profile")
						w.WriteHeader(http.StatusBadRequest)
						return
					}
					requests.Add(1)
					message := map[string]any{"role": "assistant", "content": "=== BEGIN RWIKI ENTRY ===\n" + entry("modules/alpha", "Alpha", "Refreshed alpha.", cite) + "=== END RWIKI ENTRY ==="}
					if body.Messages[len(body.Messages)-1].Role != "tool" {
						message = map[string]any{"role": "assistant", "tool_calls": []any{map[string]any{"id": "read-alpha", "type": "function", "function": map[string]string{"name": "read_file", "arguments": `{"path":"internal/alpha/alpha.go","start_line":1,"end_line":3}`}}}}
					}
					_ = json.NewEncoder(w).Encode(map[string]any{"choices": []any{map[string]any{"message": message}}})
				}))
				defer server.Close()
				cfg = "default_executor: offline\nexecutors:\n  offline:\n    type: api\n    base_url: " + server.URL + "\n    model: offline-model\n    reasoning_effort: medium\n"
			}
			cfgPath := filepath.Join(x.home, "config.yaml")
			setConfig := func(config string) {
				t.Helper()
				if err := os.WriteFile(cfgPath, []byte(config), 0o600); err != nil {
					t.Fatal(err)
				}
			}
			x.ok(dir, "hooks", "install")
			j := hooks.Journal{Dir: stateDirFor(x.home, dir)}
			x.git(dir, "commit", "--allow-empty", "-qm", "lazy event")
			if j.LastSeq() == 0 || len(autoLogs(x)) != 0 {
				t.Fatal("lazy hook must journal without starting Auto Update")
			}
			setConfig(cfg)
			x.ok(dir, "hooks", "install", "--mode", "auto")
			// A valid install can outlive later changes to user configuration.
			var last time.Time
			waitAuto := func() *hooks.AutoResult {
				t.Helper()
				deadline := time.Now().Add(8 * time.Second)
				for time.Now().Before(deadline) {
					if got := j.LoadAuto(); got != nil && got.Time.After(last) {
						lock, ok, err := flock.TryLock(j.AutoLockPath())
						if err != nil {
							t.Fatal(err)
						}
						if ok {
							lock.Unlock()
							last = got.Time
							return got
						}
					}
					time.Sleep(20 * time.Millisecond)
				}
				log, _ := os.ReadFile(j.LogPath())
				t.Fatalf("no completed automatic update (or lock remained held):\n%s", log)
				return nil
			}
			if err := os.Remove(cfgPath); err != nil {
				t.Fatal(err)
			}
			x.git(dir, "commit", "--allow-empty", "-qm", "missing executor")
			if got := waitAuto(); got.OK || !strings.Contains(got.Error, "no default executor") {
				t.Fatalf("missing executor: %+v", got)
			}
			setConfig("default_executor: does-not-exist\n")
			x.git(dir, "commit", "--allow-empty", "-qm", "invalid executor")
			if got := waitAuto(); got.OK || !strings.Contains(got.Error, "unknown executor") {
				t.Fatalf("invalid executor: %+v", got)
			}
			setConfig(cfg)
			write(t, dir, map[string]string{"internal/alpha/alpha.go": strings.Replace(goFile("alpha", 260), "// F0 returns 0.", "// F0 returns zero.", 1)})
			x.git(dir, "commit", "-qam", "change cited code")
			if got := waitAuto(); !got.OK || got.Run == "" || got.Published != 1 || got.Error != "" {
				t.Fatalf("automatic refresh: %+v", got)
			}
			pending, _, err := j.Pending()
			if err != nil || len(pending) != 0 {
				t.Fatalf("successful auto run did not cover journal: %v, %v", pending, err)
			}
			if mode == "api" && requests.Load() != 2 {
				t.Fatalf("expected two mock requests, got %d", requests.Load())
			}
			x.ok(dir, "verify", "--strict")
		})
	}
}

func TestRCInvalidConfigDiagnostics(t *testing.T) {
	const secret = "fixture-key-not-for-diagnostics"
	cases := []struct{ name, config, env, detail string }{
		{"yaml", "version: [broken", "", "YAML"},
		{"unknown-field", "unknown_field: true\n", "", "unknown_field"},
		{"typed-value", "version: " + secret + "\n", "", "YAML"},
		{"multiple-documents", "version: 1\n---\nversion: 1\n", "", "one YAML document"},
		{"unknown-default", "default_executor: missing\n", "", "unknown executor"},
		{"bad-protocol", "model:\n  protocol: unsupported\n", "", "protocol"},
		{"bad-model", "executors:\n  sample:\n    type: api\n    model: '-flag'\n", "", "model"},
		{"bad-effort", "executors:\n  codex:\n    type: agent\n    preset: codex\n    reasoning_effort: imaginary\n", "", "reasoning_effort"},
		{"shadowed-preset", "executors:\n  claude:\n    type: agent\n    preset: claude\n    reasoning_effort: high\n", "", "reasoning-effort"},
		{"unknown-preset", "default_executor: agent:unknown\n", "", "unknown agent"},
		{"invalid-env-protocol", "version: 1\n", "RWIKI_LLM_PROTOCOL=other", "protocol"},
		{"invalid-env-executor", "version: 1\n", "RWIKI_EXECUTOR=missing", "unknown executor"},
		{"credential-url", "model:\n  base_url: https://user:" + secret + "@example.invalid\n", "", "base_url"},
		{"legacy-agent", "executor: agent:legacy\nagents:\n  legacy:\n    command: ['']\n", "", "command"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			x := newH(t)
			x.env = append(x.env, "RWIKI_LLM_API_KEY="+secret)
			if tc.env != "" {
				x.env = append(x.env, tc.env)
			}
			dir := x.repo()
			x.ok(dir, "init")
			path := filepath.Join(x.home, "config.yaml")
			if err := os.WriteFile(path, []byte(tc.config), 0o600); err != nil {
				t.Fatal(err)
			}
			for _, args := range [][]string{{"config", "show"}, {"--json", "config", "show"}, {"doctor"}, {"--json", "doctor"}} {
				got := x.run(dir, args...)
				output := got.out + got.err
				if got.code != 1 || !strings.Contains(output, tc.detail) || strings.Contains(output, "panic:") || strings.Contains(output, secret) {
					t.Fatalf("%v: exit=%d stdout=%q stderr=%q", args, got.code, got.out, got.err)
				}
				if args[0] == "--json" {
					var result struct {
						Error  struct{ Code string }
						Checks []struct{ Area, Status string }
					}
					if err := json.Unmarshal([]byte(got.out), &result); err != nil {
						t.Fatal(err)
					}
					if args[1] == "config" && result.Error.Code != "invalid_input" {
						t.Fatalf("invalid config JSON code = %q", result.Error.Code)
					}
					if args[1] == "doctor" {
						var fail, git bool
						for _, c := range result.Checks {
							fail = fail || c.Area == "config" && c.Status == "fail"
							git = git || c.Area == "git"
						}
						if !fail || !git {
							t.Fatalf("doctor did not report config failure and independent checks: %s", got.out)
						}
					}
				}
			}
			if data, err := os.ReadFile(path); err != nil || string(data) != tc.config {
				t.Fatal("diagnostics changed the original config")
			}
		})
	}
}
