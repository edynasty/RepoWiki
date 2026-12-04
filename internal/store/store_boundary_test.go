package store

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// Contract A (FINAL-01): Knowledge State Boundary across Store.Files,
// Store.Read, Store.TxnStatus, Store.Publish, Store.Recover, backups, and
// cleanup. Malicious symlinks, non-regular files, oversized files, and planted
// transactions must never touch or leak external sentinel files.
func TestContractAKnowledgeStateBoundaryStore(t *testing.T) {
	t.Run("symlinked txn lock is refused", func(t *testing.T) {
		base := t.TempDir()
		sentinel := filepath.Join(base, "sentinel.txt")
		if err := os.WriteFile(sentinel, []byte("SENTINEL-LOCK\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		s := New(filepath.Join(base, "project"), "")
		if err := os.MkdirAll(s.TxnDir, 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.Symlink(sentinel, filepath.Join(s.TxnDir, "lock")); err != nil {
			t.Skipf("symlinks unavailable: %v", err)
		}
		if _, err := s.Publish([]Change{{ID: "overview", Data: []byte("ok")}}); err == nil {
			t.Fatal("Publish accepted a symlinked .txn/lock")
		}
		if err := s.Recover(); err == nil {
			t.Fatal("Recover accepted a symlinked .txn/lock")
		}
		if got, _ := os.ReadFile(sentinel); string(got) != "SENTINEL-LOCK\n" {
			t.Fatalf("sentinel modified: %q", got)
		}
	})

	t.Run("symlinked manifest and staged files are quarantined without reading sentinel", func(t *testing.T) {
		base := t.TempDir()
		sentinel := filepath.Join(base, "outside.json")
		sentinelBody := `{"puts":["0 overview"]}`
		if err := os.WriteFile(sentinel, []byte(sentinelBody), 0o644); err != nil {
			t.Fatal(err)
		}
		s := New(filepath.Join(base, "project"), "")
		publishOne(t, s, "modules/keep", "original")

		// Case 1: manifest.json is a symlink pointing to valid JSON outside .txn.
		txn1 := filepath.Join(s.TxnDir, "20250101T000001.000000000Z-aaaa1111")
		if err := os.MkdirAll(filepath.Join(txn1, "new"), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(txn1, "new", "0"), []byte("hijack"), 0o644); err != nil {
			t.Fatal(err)
		}
		if err := os.Symlink(sentinel, filepath.Join(txn1, "manifest.json")); err != nil {
			t.Skipf("symlinks unavailable: %v", err)
		}

		// Case 2: new/0 is a symlink pointing to an outside sentinel.
		txn2 := filepath.Join(s.TxnDir, "20250101T000002.000000000Z-bbbb2222")
		if err := os.MkdirAll(filepath.Join(txn2, "new"), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.Symlink(sentinel, filepath.Join(txn2, "new", "0")); err != nil {
			t.Fatal(err)
		}
		mdata, _ := json.Marshal(manifest{Created: time.Now().UTC(), Puts: []string{"0 stolen"}})
		if err := os.WriteFile(filepath.Join(txn2, "manifest.json"), mdata, 0o644); err != nil {
			t.Fatal(err)
		}

		// Case 3: new directory itself is a symlink to an outside directory.
		outsideDir := filepath.Join(base, "outside-new")
		if err := os.MkdirAll(outsideDir, 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(outsideDir, "0"), []byte("outside-payload"), 0o644); err != nil {
			t.Fatal(err)
		}
		txn3 := filepath.Join(s.TxnDir, "20250101T000003.000000000Z-cccc3333")
		if err := os.MkdirAll(txn3, 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.Symlink(outsideDir, filepath.Join(txn3, "new")); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(txn3, "manifest.json"), mdata, 0o644); err != nil {
			t.Fatal(err)
		}

		if err := s.Recover(); err != nil {
			t.Fatalf("Recover: %v", err)
		}
		for _, dir := range []string{txn1, txn2, txn3} {
			if _, err := os.Lstat(dir + ".corrupt"); err != nil {
				t.Errorf("planted txn %s was not quarantined: %v", filepath.Base(dir), err)
			}
		}
		if s.Exists("overview") || s.Exists("stolen") {
			t.Fatal("planted manifest published an entry")
		}
		if got, _ := os.ReadFile(sentinel); string(got) != sentinelBody {
			t.Fatalf("sentinel modified: %q", got)
		}
		if got, _ := os.ReadFile(filepath.Join(outsideDir, "0")); string(got) != "outside-payload" {
			t.Fatalf("outsideDir modified: %q", got)
		}
		corrupt, pending, err := s.TxnStatus()
		if err != nil {
			t.Fatalf("TxnStatus: %v", err)
		}
		if len(corrupt) != 3 || len(pending) != 0 {
			t.Errorf("TxnStatus = corrupt:%v pending:%v, want 3 corrupt and 0 pending", corrupt, pending)
		}
	})

	t.Run("uncommitted txn with symlinked child does not delete outside sentinel", func(t *testing.T) {
		base := t.TempDir()
		outsideDir := filepath.Join(base, "precious")
		if err := os.MkdirAll(outsideDir, 0o755); err != nil {
			t.Fatal(err)
		}
		sentinel := filepath.Join(outsideDir, "keep.txt")
		if err := os.WriteFile(sentinel, []byte("DO-NOT-DELETE"), 0o644); err != nil {
			t.Fatal(err)
		}
		s := New(filepath.Join(base, "project"), "")
		txn := filepath.Join(s.TxnDir, "20250101T000004.000000000Z-dddd4444")
		if err := os.MkdirAll(txn, 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.Symlink(outsideDir, filepath.Join(txn, "new")); err != nil {
			t.Skipf("symlinks unavailable: %v", err)
		}
		if err := s.Recover(); err != nil {
			t.Fatalf("Recover: %v", err)
		}
		if _, err := os.Lstat(txn); !errors.Is(err, os.ErrNotExist) {
			t.Errorf("uncommitted txn was not cleaned up: %v", err)
		}
		if got, err := os.ReadFile(sentinel); err != nil || string(got) != "DO-NOT-DELETE" {
			t.Fatalf("external sentinel touched by uncommitted cleanup: %q, %v", got, err)
		}
	})

	t.Run("oversized entry file is rejected by Store.Read", func(t *testing.T) {
		s := newStore(t)
		publishOne(t, s, "overview", "small")
		big := strings.Repeat("a", (4<<20)+1024)
		if err := os.WriteFile(s.Path("overview"), []byte(big), 0o644); err != nil {
			t.Fatal(err)
		}
		if _, err := s.Read("overview"); err == nil {
			t.Fatal("Store.Read accepted an entry exceeding maxEntryBytes")
		}
	})

	t.Run("symlinked .txn directory fails TxnStatus and Recover closed", func(t *testing.T) {
		base := t.TempDir()
		outside := filepath.Join(base, "outside-txn")
		if err := os.MkdirAll(outside, 0o755); err != nil {
			t.Fatal(err)
		}
		s := New(filepath.Join(base, "project"), "")
		if err := os.MkdirAll(filepath.Dir(s.TxnDir), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.Symlink(outside, s.TxnDir); err != nil {
			t.Skipf("symlinks unavailable: %v", err)
		}
		if _, _, err := s.TxnStatus(); !errors.Is(err, ErrUnsafe) {
			t.Errorf("TxnStatus with linked .txn = %v, want ErrUnsafe", err)
		}
		if err := s.Recover(); !errors.Is(err, ErrUnsafe) {
			t.Errorf("Recover with linked .txn = %v, want ErrUnsafe", err)
		}
	})
}
