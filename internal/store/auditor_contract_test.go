package store

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/edynasty/RepoWiki/internal/fsx"
)

// Ordinary file-size regression: successful writes must be readable and a
// rejected batch must not leave unrelated entries changed or recovery stuck.
func TestIndependentStoreBoundedLifecycle(t *testing.T) {
	big := []byte(strings.Repeat("x", (4<<20)+1))
	t.Run("write-read agreement", func(t *testing.T) {
		s := newStore(t)
		id, submitErr := s.Publish([]Change{{ID: "large", Data: big}})
		_, readErr := s.Read("large")
		t.Logf("publish returned id=%t err=%v; read rejects size=%t", id != "", submitErr, errors.Is(readErr, fsx.ErrTooLarge))
		if submitErr == nil && readErr != nil {
			t.Fatal("publication reported success for an unreadable entry")
		}
		if id != "" || !errors.Is(submitErr, fsx.ErrTooLarge) || !errors.Is(readErr, ErrNotFound) {
			t.Fatalf("oversized write must fail and leave no entry: id=%q submit=%v read=%v", id, submitErr, readErr)
		}
	})
	t.Run("backup size failure cannot strand unrelated entries", func(t *testing.T) {
		root := t.TempDir()
		s := New(filepath.Join(root, "project"), filepath.Join(root, "backups"))
		publishOne(t, s, "first", "original")
		publishOne(t, s, "large", "original")
		if err := os.WriteFile(s.Path("large"), big, 0o644); err != nil {
			t.Fatal(err)
		}
		_, submitErr := s.Publish([]Change{{ID: "first", Data: []byte("new")}, {ID: "large", Data: []byte("replacement")}})
		got, readErr := s.Read("first")
		_, pending, txnErr := s.TxnStatus()
		recoverErr := s.Recover()
		if readErr != nil || txnErr != nil {
			t.Fatalf("read=%v transaction status=%v", readErr, txnErr)
		}
		t.Logf("submit size error=%t; first=%q; pending=%d; recovery size error=%t", errors.Is(submitErr, fsx.ErrTooLarge), got, len(pending), errors.Is(recoverErr, fsx.ErrTooLarge))
		if submitErr != nil && (string(got) != "original" || recoverErr != nil) {
			t.Fatal("a deterministic backup failure changed an unrelated entry and prevented recovery")
		}
		if !errors.Is(submitErr, fsx.ErrTooLarge) || len(pending) != 0 {
			t.Fatalf("oversized backup should prevent commit: error=%v, pending=%v", submitErr, pending)
		}
	})
}

func TestIndependentRecoveryValidatesEntireBatch(t *testing.T) {
	for _, legacy := range []bool{false, true} {
		name := "oversized staged entry"
		if legacy {
			name = "legacy oversized backup target"
		}
		t.Run(name, func(t *testing.T) {
			s := New(filepath.Join(t.TempDir(), "project"), filepath.Join(t.TempDir(), "backups"))
			publishOne(t, s, "first", "original")
			publishOne(t, s, "second", "original")
			id := "20240101T000000.000000000Z-abcdef01"
			dir := writeTxn(t, s, id, manifest{Puts: []string{"0 first", "1 second"}}, map[string]string{"0": "new", "1": "new"})
			oversized := filepath.Join(dir, "new", "1")
			if legacy {
				oversized = s.Path("second")
			}
			if err := os.Truncate(oversized, (4<<20)+1); err != nil {
				t.Fatal(err)
			}
			for range 2 {
				if err := s.Recover(); err != nil {
					t.Fatal(err)
				}
			}
			data, err := s.Read("first")
			if err != nil || string(data) != "original" {
				t.Fatalf("first entry after invalid replay: %q %v", data, err)
			}
			corrupt, pending, err := s.TxnStatus()
			if err != nil || len(pending) != 0 || len(corrupt) != 1 || corrupt[0] != id+".corrupt" {
				t.Fatalf("expected preserved quarantine, got %v %v %v", corrupt, pending, err)
			}
		})
	}
}
