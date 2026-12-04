//go:build darwin || linux

package store

import (
	"os"
	"path/filepath"
	"syscall"
	"testing"
	"time"
)

// Contract A (FINAL-01 + NEW-04): FIFOs planted in .rwiki/knowledge or
// .rwiki/.txn/manifest.json must never block Store.Read, Store.Files, or
// Store.Recover.
func TestContractAStoreRefusesFIFOWithoutBlocking(t *testing.T) {
	s := newStore(t)
	publishOne(t, s, "overview", "ok")

	// FIFO at an entry path in knowledge/
	entryFIFO := filepath.Join(s.Dir, "pipe.md")
	if err := syscall.Mkfifo(entryFIFO, 0o600); err != nil {
		t.Fatalf("mkfifo(entry): %v", err)
	}
	t.Cleanup(func() { _ = os.Remove(entryFIFO) })

	runTimed := func(label, fifoPath string, fn func() error) {
		t.Helper()
		ch := make(chan error, 1)
		go func() { ch <- fn() }()
		select {
		case err := <-ch:
			if err == nil {
				t.Errorf("%s succeeded, want error or safe handling", label)
			}
		case <-time.After(1500 * time.Millisecond):
			if wf, err := os.OpenFile(fifoPath, os.O_WRONLY|syscall.O_NONBLOCK, 0); err == nil {
				_ = wf.Close()
			}
			t.Fatalf("%s blocked >1.5s on FIFO", label)
		}
	}

	runTimed("Store.Read(FIFO)", entryFIFO, func() error {
		_, err := s.Read("pipe")
		return err
	})

	// Files() must classify the FIFO as invalid without blocking.
	filesCh := make(chan error, 1)
	go func() {
		files, invalid, err := s.Files()
		if err != nil {
			filesCh <- err
			return
		}
		if len(files) != 1 || len(invalid) != 1 || invalid[0] != "pipe.md" {
			t.Errorf("Files() = files:%v invalid:%v, want [overview] and [pipe.md]", files, invalid)
		}
		filesCh <- nil
	}()
	select {
	case err := <-filesCh:
		if err != nil {
			t.Fatalf("Store.Files(): %v", err)
		}
	case <-time.After(1500 * time.Millisecond):
		t.Fatal("Store.Files() blocked >1.5s on FIFO")
	}

	// FIFO at manifest.json inside .txn must be quarantined without blocking.
	txnDir := filepath.Join(s.TxnDir, "20250101T000009.000000000Z-fifo9999")
	if err := os.MkdirAll(txnDir, 0o755); err != nil {
		t.Fatal(err)
	}
	manifestFIFO := filepath.Join(txnDir, "manifest.json")
	if err := syscall.Mkfifo(manifestFIFO, 0o600); err != nil {
		t.Fatalf("mkfifo(manifest): %v", err)
	}
	t.Cleanup(func() {
		_ = os.Remove(manifestFIFO)
		_ = os.Remove(filepath.Join(txnDir+".corrupt", "manifest.json"))
	})

	recCh := make(chan error, 1)
	go func() { recCh <- s.Recover() }()
	select {
	case err := <-recCh:
		if err != nil {
			t.Fatalf("Store.Recover() on FIFO manifest failed: %v", err)
		}
	case <-time.After(1500 * time.Millisecond):
		if wf, err := os.OpenFile(manifestFIFO, os.O_WRONLY|syscall.O_NONBLOCK, 0); err == nil {
			_ = wf.Close()
		}
		t.Fatal("Store.Recover() blocked >1.5s on FIFO manifest.json")
	}
	if _, err := os.Lstat(txnDir + ".corrupt"); err != nil {
		t.Errorf("FIFO manifest txn was not quarantined: %v", err)
	}
}
