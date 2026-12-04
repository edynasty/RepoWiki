//go:build darwin || linux

package fsx

import (
	"context"
	"net"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"time"
)

// runNoBlock executes fn in a goroutine and fails the test deterministically if
// it blocks beyond timeout. When unblockPath is non-empty and a timeout occurs,
// it briefly opens the FIFO for writing so the blocked goroutine can exit and
// the test binary terminates cleanly.
func runNoBlock(t *testing.T, label, unblockPath string, timeout time.Duration, fn func() error) (error, bool) {
	t.Helper()
	ch := make(chan error, 1)
	go func() {
		ch <- fn()
	}()
	select {
	case err := <-ch:
		return err, false
	case <-time.After(timeout):
		if unblockPath != "" {
			if wf, err := os.OpenFile(unblockPath, os.O_WRONLY|syscall.O_NONBLOCK, 0); err == nil {
				_ = wf.Close()
			}
			select {
			case <-ch:
			case <-time.After(500 * time.Millisecond):
			}
		}
		t.Errorf("%s blocked for >%v (non-regular file opened without pre-open guard)", label, timeout)
		return nil, true
	}
}

// NEW-04 regression: reading a FIFO (named pipe) through fsx.Root must fail
// immediately before open rather than blocking forever waiting for a writer.
func TestRootRefusesFIFOWithoutBlocking(t *testing.T) {
	dir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(dir, "sub"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "ok.go"), []byte("package ok\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	rootFIFO := filepath.Join(dir, "pipe.go")
	nestedFIFO := filepath.Join(dir, "sub", "pipe.go")
	for _, p := range []string{rootFIFO, nestedFIFO} {
		if err := syscall.Mkfifo(p, 0o600); err != nil {
			t.Fatalf("mkfifo(%s): %v", p, err)
		}
		p := p
		t.Cleanup(func() { _ = os.Remove(p) })
	}

	r := openRoot(t, dir, nil)
	const timeout = 1500 * time.Millisecond

	for _, tc := range []struct {
		name        string
		unblockPath string
		fn          func() error
	}{
		{"ReadFile root FIFO", rootFIFO, func() error { _, err := r.ReadFile("pipe.go", 0); return err }},
		{"ReadText root FIFO", rootFIFO, func() error { _, err := r.ReadText("pipe.go"); return err }},
		{"HashFile root FIFO", rootFIFO, func() error { _, err := r.HashFile("pipe.go"); return err }},
		{"ReadDir root FIFO", rootFIFO, func() error { _, err := r.ReadDir("pipe.go"); return err }},
		{"ReadFile nested FIFO", nestedFIFO, func() error { _, err := r.ReadFile("sub/pipe.go", 0); return err }},
		{"ReadText nested FIFO", nestedFIFO, func() error { _, err := r.ReadText("sub/pipe.go"); return err }},
		{"ReadFile FIFO as intermediate parent", rootFIFO, func() error { _, err := r.ReadFile("pipe.go/child.go", 0); return err }},
		{"ReadDir FIFO as intermediate parent", rootFIFO, func() error { _, err := r.ReadDir("pipe.go/child"); return err }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			err, timedOut := runNoBlock(t, tc.name, tc.unblockPath, timeout, tc.fn)
			if timedOut {
				return
			}
			if err == nil {
				t.Fatalf("%s succeeded, want rejection of non-regular file", tc.name)
			}
		})
	}

	// Files listing must also omit FIFOs without blocking.
	var files []string
	err, timedOut := runNoBlock(t, "Files with FIFO", rootFIFO, timeout, func() error {
		var e error
		files, e = r.Files(context.Background())
		return e
	})
	if !timedOut {
		if err != nil {
			t.Fatalf("Files: %v", err)
		}
		if len(files) != 1 || files[0] != "ok.go" {
			t.Errorf("Files = %v, want [ok.go]", files)
		}
	}

	// Legitimate regular file in the same root remains readable.
	if got, err := r.ReadText("ok.go"); err != nil || got != "package ok\n" {
		t.Errorf("ReadText(ok.go) = %q, %v", got, err)
	}
}

// NEW-04 regression: reading a Unix domain socket through fsx.Root must fail
// cleanly before opening and never block.
func TestRootRefusesUnixSocketWithoutBlocking(t *testing.T) {
	// Keep directory path short so Unix socket sun_path stays well under 104 bytes on macOS.
	dir, err := os.MkdirTemp("", "rw-sock-")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.RemoveAll(dir) })

	sockPath := filepath.Join(dir, "s.go")
	ln, err := net.Listen("unix", sockPath)
	if err != nil {
		t.Skipf("unix domain sockets unavailable: %v", err)
	}
	t.Cleanup(func() {
		_ = ln.Close()
		_ = os.Remove(sockPath)
	})

	r := openRoot(t, dir, nil)
	const timeout = 1500 * time.Millisecond

	for _, tc := range []struct {
		name string
		fn   func() error
	}{
		{"ReadFile socket", func() error { _, err := r.ReadFile("s.go", 0); return err }},
		{"ReadText socket", func() error { _, err := r.ReadText("s.go"); return err }},
		{"ReadDir socket", func() error { _, err := r.ReadDir("s.go"); return err }},
		{"ReadFile socket intermediate", func() error { _, err := r.ReadFile("s.go/x.go", 0); return err }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			err, timedOut := runNoBlock(t, tc.name, "", timeout, tc.fn)
			if timedOut {
				return
			}
			if err == nil {
				t.Fatalf("%s succeeded, want rejection of socket", tc.name)
			}
			if tc.name == "ReadFile socket" && !strings.Contains(err.Error(), "regular") {
				t.Errorf("%s error = %v, want explicit non-regular file rejection", tc.name, err)
			}
			if tc.name == "ReadFile socket intermediate" && !strings.Contains(err.Error(), "directory") {
				t.Errorf("%s error = %v, want explicit non-directory parent rejection", tc.name, err)
			}
		})
	}
}

// NEW-04 regression: a FIFO placed at an ignore rule file location must not
// hang Policy.LoadIgnore / fsx.Open.
func TestOpenIgnoresFIFOIgnoreFileWithoutBlocking(t *testing.T) {
	dir := t.TempDir()
	fifo := filepath.Join(dir, ".gitignore")
	if err := syscall.Mkfifo(fifo, 0o600); err != nil {
		t.Fatalf("mkfifo(.gitignore): %v", err)
	}
	t.Cleanup(func() { _ = os.Remove(fifo) })

	err, timedOut := runNoBlock(t, "Open with FIFO .gitignore", fifo, 1500*time.Millisecond, func() error {
		r, err := Open(dir, &Policy{}, nil)
		if err != nil {
			return err
		}
		return r.Close()
	})
	if !timedOut && err != nil {
		t.Fatalf("Open with FIFO .gitignore failed: %v", err)
	}
}
