//go:build unix

package generate

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/edynasty/RepoWiki/internal/testenv"
)

// An agent that exceeds its timeout fails the task, and the subprocesses it
// started die with it instead of holding the run open.
func TestAgentTimeoutKillsProcessGroup(t *testing.T) {
	testenv.Isolate(t)
	e := testenv.Open(t, sampleProject(t))
	a := agentExecutor(t, e, "hang", false)
	pidFile := filepath.Join(t.TempDir(), "child.pid")
	a.Spec.TimeoutSeconds = 1
	a.Spec.Env["RWIKI_FAKE_PIDFILE"] = pidFile

	start := time.Now()
	rep, err := Run(context.Background(), e, Options{Executor: a, Only: []string{"modules/alpha"}})
	if err != nil {
		t.Fatal(err)
	}
	// Without the process-group kill, the child's open stdout would hold
	// the run until the 10 s WaitDelay.
	if d := time.Since(start); d > 8*time.Second {
		t.Errorf("run took %s after a 1 s timeout", d)
	}
	if tr := rep.Tasks[0]; tr.Status != StatusFailed || !strings.Contains(tr.Error, "timed out") {
		t.Fatalf("task %+v", tr)
	}
	if e.Store.Exists("modules/alpha") {
		t.Fatal("published despite the timeout")
	}
	data, err := os.ReadFile(pidFile)
	if err != nil {
		t.Fatalf("the fake agent did not start its child: %v", err)
	}
	pid, _ := strconv.Atoi(string(data))
	deadline := time.Now().Add(5 * time.Second)
	for {
		err := syscall.Kill(pid, 0)
		if errors.Is(err, syscall.ESRCH) {
			return
		}
		if time.Now().After(deadline) {
			syscall.Kill(pid, syscall.SIGKILL)
			t.Fatalf("the agent's child process %d survived the timeout (kill 0: %v)", pid, err)
		}
		time.Sleep(50 * time.Millisecond)
	}
}

// Cancelling the parent context (for example SIGINT) must terminate the agent's
// process group cleanly and report an interrupted run without leaving orphan
// child processes behind.
func TestAgentCancelKillsProcessGroup(t *testing.T) {
	testenv.Isolate(t)
	e := testenv.Open(t, sampleProject(t))
	a := agentExecutor(t, e, "hang", false)
	pidFile := filepath.Join(t.TempDir(), "child-cancel.pid")
	a.Spec.TimeoutSeconds = 30
	a.Spec.Env["RWIKI_FAKE_PIDFILE"] = pidFile

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	go func() {
		deadline := time.Now().Add(5 * time.Second)
		for time.Now().Before(deadline) {
			if data, err := os.ReadFile(pidFile); err == nil && len(strings.TrimSpace(string(data))) > 0 {
				cancel()
				return
			}
			time.Sleep(25 * time.Millisecond)
		}
		cancel()
	}()

	rep, err := Run(ctx, e, Options{Executor: a, Only: []string{"modules/alpha"}})
	if err != nil {
		t.Fatal(err)
	}
	if rep.Stopped != "interrupted" {
		t.Errorf("Stopped = %q, want interrupted", rep.Stopped)
	}
	data, err := os.ReadFile(pidFile)
	if err != nil {
		t.Fatalf("fake agent did not record child pid: %v", err)
	}
	pid, _ := strconv.Atoi(strings.TrimSpace(string(data)))
	deadline := time.Now().Add(5 * time.Second)
	for {
		err := syscall.Kill(pid, 0)
		if errors.Is(err, syscall.ESRCH) {
			return
		}
		if time.Now().After(deadline) {
			syscall.Kill(pid, syscall.SIGKILL)
			t.Fatalf("agent child process %d survived cancellation (kill 0: %v)", pid, err)
		}
		time.Sleep(50 * time.Millisecond)
	}
}
