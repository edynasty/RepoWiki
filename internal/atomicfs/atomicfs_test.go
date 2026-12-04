package atomicfs

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"testing"
	"time"
)

func TestMain(m *testing.M) {
	if target := os.Getenv("RWIKI_ATOMICFS_READER"); target != "" {
		oldData := strings.Repeat("o", 4096)
		newData := strings.Repeat("n", 4096) + "!"
		readyFile := os.Getenv("RWIKI_ATOMICFS_READY")
		stopFile := os.Getenv("RWIKI_ATOMICFS_STOP")
		mode := os.Getenv("RWIKI_ATOMICFS_READER_MODE")
		var root *os.Root
		base := filepath.Base(target)
		if mode == "root" {
			var err error
			root, err = os.OpenRoot(filepath.Dir(target))
			if err != nil {
				fmt.Fprintf(os.Stderr, "open root error: %v\n", err)
				os.Exit(2)
			}
			defer root.Close()
		}
		deadline := time.Now().Add(15 * time.Second)
		reads := 0
		signaled := false
		for {
			if time.Now().After(deadline) {
				fmt.Fprintf(os.Stderr, "reader timed out after %d reads\n", reads)
				os.Exit(4)
			}
			if stopFile != "" && signaled {
				if _, err := os.Stat(stopFile); err == nil && reads >= 10 {
					os.Exit(0)
				}
			}
			var (
				data []byte
				err  error
			)
			if root != nil {
				data, err = root.ReadFile(base)
			} else {
				data, err = os.ReadFile(target)
			}
			if err != nil {
				// Never ignore os.ErrNotExist: atomic replace must never leave a
				// missing-name window. Only raw os.ReadFile on Windows (which omits
				// FILE_SHARE_DELETE) may observe typed ERROR_SHARING_VIOLATION.
				if root == nil && isRawReaderSharingViolation(err) {
					continue
				}
				fmt.Fprintf(os.Stderr, "reader error (%s): %v\n", mode, err)
				os.Exit(2)
			}
			s := string(data)
			if s != oldData && s != newData {
				fmt.Fprintf(os.Stderr, "partial read (%d bytes)\n", len(s))
				os.Exit(3)
			}
			reads++
			if !signaled && readyFile != "" {
				if err := os.WriteFile(readyFile, []byte("ready"), 0o644); err != nil {
					fmt.Fprintf(os.Stderr, "ready handshake error: %v\n", err)
					os.Exit(2)
				}
				signaled = true
			}
		}
	}
	os.Exit(m.Run())
}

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
	if runtime.GOOS != "windows" {
		if info.Mode().Perm() != 0o600 {
			t.Errorf("mode = %v, want 0600", info.Mode().Perm())
		}
	} else if !info.Mode().IsRegular() || info.Mode().Perm()&0o600 != 0o600 {
		t.Errorf("windows mode = %v, want regular readable/writable file", info.Mode())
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
	if info, _ := os.Stat(target); runtime.GOOS != "windows" {
		if info.Mode().Perm() != 0o644 {
			t.Errorf("mode after overwrite = %v, want 0644", info.Mode().Perm())
		}
	} else if !info.Mode().IsRegular() || info.Mode().Perm()&0o600 != 0o600 {
		t.Errorf("windows mode after overwrite = %v, want regular readable/writable file", info.Mode())
	}
	if got := tempFiles(t, filepath.Dir(target)); len(got) != 0 {
		t.Errorf("temporary files left behind after overwrite: %v", got)
	}
}

func TestWriteFileLongPath(t *testing.T) {
	dir := t.TempDir()
	parts := []string{dir}
	for len(filepath.Join(parts...)) < 270 {
		parts = append(parts, strings.Repeat("a", 40))
	}
	target := filepath.Join(append(parts, "long-target.txt")...)
	if len(target) <= 260 {
		t.Fatalf("expected path length > 260, got %d", len(target))
	}
	if err := WriteFile(target, []byte("first-long"), 0o644); err != nil {
		t.Fatalf("WriteFile(long path): %v", err)
	}
	if err := WriteFile(target, []byte("second-long"), 0o644); err != nil {
		t.Fatalf("WriteFile(long path overwrite): %v", err)
	}
	data, err := os.ReadFile(target)
	if err != nil || string(data) != "second-long" {
		t.Fatalf("long path content = %q, %v", data, err)
	}
	if got := tempFiles(t, filepath.Dir(target)); len(got) != 0 {
		t.Errorf("temporary files left behind in long path dir: %v", got)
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

func TestWriteFileInRootFailureLeavesNoTempAndPreservesTarget(t *testing.T) {
	dir := t.TempDir()
	root, err := os.OpenRoot(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer root.Close()
	if err := root.Mkdir("blocked", 0o755); err != nil {
		t.Fatal(err)
	}
	if err := WriteFileInRoot(root, "blocked", []byte("data"), 0o644); err == nil {
		t.Fatal("WriteFileInRoot over a directory succeeded")
	}
	if got := tempFiles(t, dir); len(got) != 0 {
		t.Errorf("temporary files left after failed WriteFileInRoot: %v", got)
	}
	if info, statErr := root.Lstat("blocked"); statErr != nil || !info.IsDir() {
		t.Errorf("blocked directory disturbed: %v, %v", info, statErr)
	}
	if runtime.GOOS == "windows" {
		// Read-only regular target: WriteFileInRoot passes initial Lstat,
		// creates a temporary file, then fails at rename and must clean up tmp
		// immediately without retrying or disturbing the target.
		roFile := filepath.Join(dir, "readonly.txt")
		if err := os.WriteFile(roFile, []byte("keep"), 0o644); err != nil {
			t.Fatal(err)
		}
		if err := os.Chmod(roFile, 0o444); err != nil {
			t.Fatal(err)
		}
		defer os.Chmod(roFile, 0o644)

		start := time.Now()
		if err := WriteFile(roFile, []byte("overwrite"), 0o644); err == nil {
			t.Fatal("WriteFile over a read-only file succeeded on Windows")
		}
		if elapsed := time.Since(start); elapsed > 150*time.Millisecond {
			t.Errorf("WriteFile on read-only target took %v, expected immediate failure without retry", elapsed)
		}
		start = time.Now()
		if err := WriteFileInRoot(root, "readonly.txt", []byte("overwrite"), 0o644); err == nil {
			t.Fatal("WriteFileInRoot over a read-only file succeeded on Windows")
		}
		if elapsed := time.Since(start); elapsed > 150*time.Millisecond {
			t.Errorf("WriteFileInRoot on read-only target took %v, expected immediate failure without retry", elapsed)
		}
		if data, err := os.ReadFile(roFile); err != nil || string(data) != "keep" {
			t.Errorf("read-only target modified: %q, %v", data, err)
		}
		if got := tempFiles(t, dir); len(got) != 0 {
			t.Errorf("temporary files left after read-only failure: %v", got)
		}
	}
}

func TestWindowsPermanentACLDenialDoesNotRetry(t *testing.T) {
	dir := t.TempDir()
	target := filepath.Join(dir, "acl-denied.txt")
	if err := os.WriteFile(target, []byte("keep-acl"), 0o644); err != nil {
		t.Fatal(err)
	}
	restore := denyDeleteACLForTest(t, target)
	defer restore()

	root, err := os.OpenRoot(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer root.Close()

	start := time.Now()
	if err := WriteFile(target, []byte("new"), 0o644); err == nil {
		t.Fatal("WriteFile succeeded despite DELETE ACL denial")
	}
	if elapsed := time.Since(start); elapsed > 150*time.Millisecond {
		t.Errorf("WriteFile on ACL-denied target took %v, expected immediate failure without retry", elapsed)
	}

	start = time.Now()
	if err := WriteFileInRoot(root, "acl-denied.txt", []byte("new"), 0o644); err == nil {
		t.Fatal("WriteFileInRoot succeeded despite DELETE ACL denial")
	}
	if elapsed := time.Since(start); elapsed > 150*time.Millisecond {
		t.Errorf("WriteFileInRoot on ACL-denied target took %v, expected immediate failure without retry", elapsed)
	}

	if data, err := os.ReadFile(target); err != nil || string(data) != "keep-acl" {
		t.Errorf("ACL-denied target modified: %q, %v", data, err)
	}
	if got := tempFiles(t, dir); len(got) != 0 {
		t.Errorf("temporary files left after ACL denial: %v", got)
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
	file := filepath.Join(dir, "regular.txt")
	if err := os.WriteFile(file, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	if runtime.GOOS == "windows" {
		if err := SyncDir(file); err == nil {
			t.Error("SyncDir(regular file) succeeded on Windows")
		}
	}
}

// TestReadersNeverSeePartialContent checks the rename discipline: a reader
// sees either the old or the new bytes, never a mix and never a missing-name
// window. Uses os.OpenRoot (matching RepoWiki's confined readers, which pass
// FILE_SHARE_DELETE on Windows so zero sharing conflicts occur).
func TestReadersNeverSeePartialContent(t *testing.T) {
	dir := t.TempDir()
	target := filepath.Join(dir, "out.txt")
	oldData := strings.Repeat("o", 4096)
	newData := strings.Repeat("n", 4096) + "!"
	if err := WriteFile(target, []byte(oldData), 0o644); err != nil {
		t.Fatal(err)
	}
	root, err := os.OpenRoot(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer root.Close()

	ready := make(chan struct{})
	stop := make(chan struct{})
	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer wg.Done()
		defer close(stop)
		select {
		case <-ready:
		case <-time.After(10 * time.Second):
			t.Errorf("writer timed out waiting for reader handshake")
			return
		}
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
	defer wg.Wait()

	reads := 0
	signaled := false
	for {
		select {
		case <-stop:
			wg.Wait()
			data, err := root.ReadFile("out.txt")
			if err != nil {
				t.Fatalf("final read: %v", err)
			}
			if s := string(data); s != oldData && s != newData {
				t.Fatalf("final read saw partial content (%d bytes)", len(s))
			}
			if reads < 2 {
				t.Fatalf("expected concurrent reads during replacement, got %d", reads)
			}
			return
		default:
			data, err := root.ReadFile("out.txt")
			if err != nil {
				t.Fatalf("reader: %v", err)
			}
			if s := string(data); s != oldData && s != newData {
				t.Fatalf("reader saw %d bytes that are neither version", len(s))
			}
			reads++
			if !signaled {
				close(ready)
				signaled = true
			}
		}
	}
}

func TestCrossProcessAtomicReplaceUnderConcurrentReaders(t *testing.T) {
	self, err := os.Executable()
	if err != nil {
		t.Skipf("cannot locate test binary: %v", err)
	}
	for _, mode := range []string{"root", "raw"} {
		t.Run(mode, func(t *testing.T) {
			dir := t.TempDir()
			target := filepath.Join(dir, "shared.txt")
			readyFile := filepath.Join(dir, "ready")
			stopFile := filepath.Join(dir, "stop")
			oldData := strings.Repeat("o", 4096)
			newData := strings.Repeat("n", 4096) + "!"
			if err := WriteFile(target, []byte(oldData), 0o644); err != nil {
				t.Fatal(err)
			}

			cmd := exec.Command(self)
			cmd.Env = append(os.Environ(),
				"RWIKI_ATOMICFS_READER="+target,
				"RWIKI_ATOMICFS_READY="+readyFile,
				"RWIKI_ATOMICFS_STOP="+stopFile,
				"RWIKI_ATOMICFS_READER_MODE="+mode,
			)
			outPipe, err := cmd.StderrPipe()
			if err != nil {
				t.Fatal(err)
			}
			if err := cmd.Start(); err != nil {
				t.Fatalf("start reader process: %v", err)
			}
			done := make(chan error, 1)
			var stderrBuf strings.Builder
			go func() {
				buf := make([]byte, 4096)
				for {
					n, rerr := outPipe.Read(buf)
					if n > 0 {
						stderrBuf.Write(buf[:n])
					}
					if rerr != nil {
						break
					}
				}
				done <- cmd.Wait()
			}()

			// Handshake: wait until child reader has performed a verified read
			// before starting writes so overlap is guaranteed.
			readyDeadline := time.Now().Add(10 * time.Second)
			for {
				if _, err := os.Stat(readyFile); err == nil {
					break
				}
				select {
				case err := <-done:
					t.Fatalf("reader (%s) exited before ready handshake: %v\nstderr: %s", mode, err, stderrBuf.String())
				default:
				}
				if time.Now().After(readyDeadline) {
					_ = cmd.Process.Kill()
					<-done
					t.Fatalf("timed out waiting for cross-process reader (%s) handshake\nstderr: %s", mode, stderrBuf.String())
				}
				time.Sleep(5 * time.Millisecond)
			}

			// Exercise both WriteFile and WriteFileInRoot under active cross-process reads.
			root, err := os.OpenRoot(dir)
			if err != nil {
				_ = cmd.Process.Kill()
				<-done
				t.Fatal(err)
			}
			defer root.Close()
			for i := range 20 {
				data := []byte(newData)
				if i%2 == 0 {
					data = []byte(oldData)
				}
				if err := WriteFile(target, data, 0o644); err != nil {
					_ = cmd.Process.Kill()
					<-done
					t.Fatalf("WriteFile iteration %d: %v", i, err)
				}
				if err := WriteFileInRoot(root, "shared.txt", data, 0o644); err != nil {
					_ = cmd.Process.Kill()
					<-done
					t.Fatalf("WriteFileInRoot iteration %d: %v", i, err)
				}
			}
			if err := os.WriteFile(stopFile, []byte("done"), 0o644); err != nil {
				_ = cmd.Process.Kill()
				<-done
				t.Fatal(err)
			}
			select {
			case err := <-done:
				if err != nil {
					t.Fatalf("cross-process reader (%s) failed: %v\nstderr: %s", mode, err, stderrBuf.String())
				}
			case <-time.After(15 * time.Second):
				_ = cmd.Process.Kill()
				<-done
				t.Fatalf("timed out waiting for cross-process reader (%s) to exit\nstderr: %s", mode, stderrBuf.String())
			}
			if got := tempFiles(t, dir); len(got) != 0 {
				t.Errorf("temporary files left behind: %v", got)
			}
		})
	}
}
