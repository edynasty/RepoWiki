package flock

import (
	"bufio"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"
)

func TestMain(m *testing.M) {
	if p := os.Getenv("RWIKI_FLOCK_CHILD"); p != "" {
		l, err := Acquire(p, 2*time.Second)
		if err != nil {
			fmt.Fprintf(os.Stderr, "child acquire: %v\n", err)
			os.Exit(2)
		}
		if payload := os.Getenv("RWIKI_FLOCK_PAYLOAD"); payload != "" {
			if err := l.File().Truncate(0); err != nil {
				fmt.Fprintf(os.Stderr, "child truncate: %v\n", err)
				os.Exit(3)
			}
			if _, err := l.File().Seek(0, 0); err != nil {
				fmt.Fprintf(os.Stderr, "child seek: %v\n", err)
				os.Exit(3)
			}
			if _, err := l.File().WriteString(payload); err != nil {
				fmt.Fprintf(os.Stderr, "child write: %v\n", err)
				os.Exit(3)
			}
			_ = l.File().Sync()
		}
		fmt.Println("locked")
		os.Stdout.Sync()
		// Hold the lock until the parent kills us.
		select {}
	}
	os.Exit(m.Run())
}

func TestTryLockExclusiveInProcess(t *testing.T) {
	path := filepath.Join(t.TempDir(), "nested", "lock")
	l1, ok, err := TryLock(path)
	if err != nil || !ok {
		t.Fatalf("first TryLock = %v, %v", ok, err)
	}
	if _, ok, err := TryLock(path); err != nil || ok {
		t.Fatalf("second TryLock = %v, %v; want not acquired", ok, err)
	}
	if _, err := Acquire(path, 50*time.Millisecond); !errors.Is(err, ErrTimeout) {
		t.Fatalf("Acquire while held = %v, want ErrTimeout", err)
	}
	if err := l1.Unlock(); err != nil {
		t.Fatalf("Unlock: %v", err)
	}
	// The lock file stays so waiters and newcomers agree on the inode.
	if _, err := os.Stat(path); err != nil {
		t.Errorf("lock file disappeared after Unlock: %v", err)
	}
	l3, ok, err := TryLock(path)
	if err != nil || !ok {
		t.Fatalf("TryLock after Unlock = %v, %v", ok, err)
	}
	if f := l3.File(); f == nil {
		t.Error("File returned nil for a held lock")
	}
	if err := l3.Unlock(); err != nil {
		t.Fatalf("second Unlock: %v", err)
	}
	if err := l3.Unlock(); err != nil {
		t.Fatalf("Unlock after unlock = %v, want nil", err)
	}
	var nilLock *Lock
	if err := nilLock.Unlock(); err != nil {
		t.Errorf("nil Lock.Unlock = %v, want nil", err)
	}
}

func TestLockReleasedOnHolderDeath(t *testing.T) {
	path := filepath.Join(t.TempDir(), "lock")
	self, err := os.Executable()
	if err != nil {
		t.Skipf("cannot locate the test binary: %v", err)
	}
	const payload = "pid 42 run 20261204T000000Z-crossproc generate started 2026-12-04T00:00:00Z\n"
	cmd := exec.Command(self)
	cmd.Env = append(os.Environ(), "RWIKI_FLOCK_CHILD="+path, "RWIKI_FLOCK_PAYLOAD="+payload)
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		t.Fatal(err)
	}
	cmd.Stderr = os.Stderr
	if err := cmd.Start(); err != nil {
		t.Fatalf("starting the lock holder: %v", err)
	}
	killed := false
	defer func() {
		if !killed {
			cmd.Process.Kill()
			cmd.Wait()
		}
	}()

	line, err := bufio.NewReader(stdout).ReadString('\n')
	if err != nil || line != "locked\n" {
		t.Fatalf("child did not report the lock: %q, %v", line, err)
	}
	// Cross-process mutual exclusion must hold while the child is alive.
	if _, ok, err := TryLock(path); err != nil || ok {
		t.Fatalf("parent acquired a lock held by another process: %v, %v", ok, err)
	}
	// Read-only probe and header metadata read must both succeed while the
	// child holds the lock (critical on Windows where LockFileEx is mandatory).
	root, err := os.OpenRoot(filepath.Dir(path))
	if err != nil {
		t.Fatalf("OpenRoot: %v", err)
	}
	defer root.Close()
	held, err := HeldInRoot(root, filepath.Base(path))
	if err != nil || !held {
		t.Fatalf("HeldInRoot while child holds lock = %v, %v; want true, nil", held, err)
	}
	if _, ok, err := TryLockInRoot(root, filepath.Base(path)); err != nil || ok {
		t.Fatalf("TryLockInRoot while child holds lock = %v, %v; want false, nil", ok, err)
	}
	gotPayload, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read lock metadata while child holds lock: %v", err)
	}
	if string(gotPayload) != payload {
		t.Fatalf("lock metadata = %q, want %q", string(gotPayload), payload)
	}
	if err := cmd.Process.Kill(); err != nil {
		t.Fatalf("kill: %v", err)
	}
	killed = true
	cmd.Wait()

	deadline := time.Now().Add(2 * time.Second)
	for {
		held, herr := HeldInRoot(root, filepath.Base(path))
		if herr != nil {
			t.Fatalf("HeldInRoot after holder died: %v", herr)
		}
		if !held {
			l, ok, err := TryLock(path)
			if err != nil {
				t.Fatalf("TryLock after holder died: %v", err)
			}
			if ok {
				l.Unlock()
				return
			}
		}
		if time.Now().After(deadline) {
			t.Fatal("the lock was not released when its holder died")
		}
		time.Sleep(10 * time.Millisecond)
	}
}

func TestAcquireWaitsForRelease(t *testing.T) {
	path := filepath.Join(t.TempDir(), "lock")
	l, ok, err := TryLock(path)
	if err != nil || !ok {
		t.Fatalf("TryLock = %v, %v", ok, err)
	}
	released := make(chan struct{})
	go func() {
		time.Sleep(30 * time.Millisecond)
		l.Unlock()
		close(released)
	}()
	l2, err := Acquire(path, time.Second)
	if err != nil {
		t.Fatalf("Acquire did not get the released lock: %v", err)
	}
	l2.Unlock()
	<-released
}
