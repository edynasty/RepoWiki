package atomicfs

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
)

func tempFiles(t *testing.T, dir string) []string {
	t.Helper()
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	var out []string
	for _, e := range entries {
		if strings.HasPrefix(e.Name(), ".tmp-") {
			out = append(out, e.Name())
		}
	}
	return out
}

func TestWriteFileCreatesAndReplaces(t *testing.T) {
	dir := t.TempDir()
	target := filepath.Join(dir, "nested", "file.txt")
	if err := WriteFile(target, []byte("first"), 0o600); err != nil {
		t.Fatalf("WriteFile: %v", err)
	}
	info, err := os.Stat(target)
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode().Perm() != 0o600 {
		t.Errorf("mode = %v, want 0600", info.Mode().Perm())
	}
	if got := tempFiles(t, filepath.Dir(target)); len(got) != 0 {
		t.Errorf("temporary files left behind: %v", got)
	}
	if err := WriteFile(target, []byte("second, longer"), 0o644); err != nil {
		t.Fatalf("overwrite: %v", err)
	}
	data, err := os.ReadFile(target)
	if err != nil || string(data) != "second, longer" {
		t.Errorf("content = %q, %v", data, err)
	}
	if info, _ := os.Stat(target); info.Mode().Perm() != 0o644 {
		t.Errorf("mode after overwrite = %v, want 0644", info.Mode().Perm())
	}
	if got := tempFiles(t, filepath.Dir(target)); len(got) != 0 {
		t.Errorf("temporary files left behind after overwrite: %v", got)
	}
}

func TestWriteFileFailureLeavesNoTemp(t *testing.T) {
	dir := t.TempDir()
	// A directory at the destination makes the final rename fail.
	blocked := filepath.Join(dir, "blocked")
	if err := os.MkdirAll(blocked, 0o755); err != nil {
		t.Fatal(err)
	}
	err := WriteFile(blocked, []byte("data"), 0o644)
	if err == nil {
		t.Fatal("WriteFile over a directory succeeded")
	}
	if got := tempFiles(t, dir); len(got) != 0 {
		t.Errorf("temporary files left after a failed write: %v", got)
	}
	if info, statErr := os.Stat(blocked); statErr != nil || !info.IsDir() {
		t.Errorf("the blocked directory was disturbed: %v, %v", info, statErr)
	}
	// An unwritable parent fails at creation; there is nothing to leak.
	ro := filepath.Join(dir, "ro")
	if err := os.MkdirAll(ro, 0o555); err != nil {
		t.Fatal(err)
	}
	defer os.Chmod(ro, 0o755)
	if err := WriteFile(filepath.Join(ro, "x"), []byte("data"), 0o644); err == nil {
		t.Skip("running with privileges that ignore directory permissions")
	}
	if got := tempFiles(t, ro); len(got) != 0 {
		t.Errorf("temporary files left in a read-only dir: %v", got)
	}
}

func TestSyncDir(t *testing.T) {
	dir := t.TempDir()
	if err := SyncDir(dir); err != nil {
		t.Errorf("SyncDir(existing) = %v", err)
	}
	if err := SyncDir(filepath.Join(dir, "missing")); err == nil {
		t.Error("SyncDir(missing) succeeded")
	}
}

// TestReadersNeverSeePartialContent checks the rename discipline: a reader
// sees either the old or the new bytes, never a mix.
func TestReadersNeverSeePartialContent(t *testing.T) {
	dir := t.TempDir()
	target := filepath.Join(dir, "out.txt")
	oldData := strings.Repeat("o", 4096)
	newData := strings.Repeat("n", 4096) + "!"
	if err := WriteFile(target, []byte(oldData), 0o644); err != nil {
		t.Fatal(err)
	}
	var wg sync.WaitGroup
	stop := make(chan struct{})
	wg.Add(1)
	go func() {
		defer wg.Done()
		defer close(stop)
		for i := range 30 {
			data := []byte(newData)
			if i%2 == 0 {
				data = []byte(oldData)
			}
			if err := WriteFile(target, data, 0o644); err != nil {
				t.Errorf("writer: %v", err)
				return
			}
		}
	}()
	for {
		select {
		case <-stop:
			wg.Wait()
			data, err := os.ReadFile(target)
			if err != nil {
				t.Fatalf("final read: %v", err)
			}
			if s := string(data); s != oldData && s != newData {
				t.Fatalf("final read saw partial content (%d bytes)", len(s))
			}
			return
		default:
			data, err := os.ReadFile(target)
			if err != nil {
				if errors.Is(err, os.ErrNotExist) {
					continue
				}
				t.Fatalf("reader: %v", err)
			}
			if s := string(data); s != oldData && s != newData {
				t.Fatalf("reader saw %d bytes that are neither version", len(s))
			}
		}
	}
}
