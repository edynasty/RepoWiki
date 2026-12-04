//go:build darwin || linux

package fsx

import (
	"path/filepath"
	"syscall"
	"testing"
	"time"
)

// RC-02 defensive contract: a project-controlled ignore rule path that is not
// a regular file must be refused before it is opened. A FIFO would otherwise
// block the loader forever.
func TestIgnoreRuleFileRefusesSpecialFileBeforeOpen(t *testing.T) {
	dir := t.TempDir()
	if err := syscall.Mkfifo(filepath.Join(dir, ".cursorignore"), 0o600); err != nil {
		t.Skipf("mkfifo unavailable: %v", err)
	}

	done := make(chan []string, 1)
	go func() {
		done <- (&Policy{IgnoreFiles: []string{".cursorignore"}}).
			LoadIgnore(IgnoreOptions{ProjectRoot: dir}).
			ActiveIgnoreSources()
	}()
	select {
	case srcs := <-done:
		if len(srcs) != 0 {
			t.Fatalf("special ignore-file path became an active source: %v", srcs)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("ignore-file loading blocked on a non-regular file")
	}
}
