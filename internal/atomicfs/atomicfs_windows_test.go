//go:build windows

package atomicfs

import (
	"errors"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"golang.org/x/sys/windows"
)

func isRawReaderSharingViolation(err error) bool {
	return errors.Is(err, windows.ERROR_SHARING_VIOLATION)
}

func TestWindowsContentionClassificationAndACLDenial(t *testing.T) {
	dir := t.TempDir()
	root, err := os.OpenRoot(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer root.Close()

	// Create a normal writable source temp file for classification probes.
	tmpSrc := filepath.Join(dir, ".tmp-src")
	if err := os.WriteFile(tmpSrc, []byte("new"), 0o644); err != nil {
		t.Fatal(err)
	}

	// 1. Positively identified contention: an active reader holding the file
	// without FILE_SHARE_DELETE must be classified as contentionConfirmed.
	contended := filepath.Join(dir, "contended.txt")
	if err := os.WriteFile(contended, []byte("old"), 0o644); err != nil {
		t.Fatal(err)
	}
	ptr, err := windows.UTF16PtrFromString(contended)
	if err != nil {
		t.Fatal(err)
	}
	h, err := windows.CreateFile(
		ptr,
		windows.GENERIC_READ,
		windows.FILE_SHARE_READ|windows.FILE_SHARE_WRITE,
		nil,
		windows.OPEN_EXISTING,
		windows.FILE_ATTRIBUTE_NORMAL,
		0,
	)
	if err != nil {
		t.Fatalf("open contended handle: %v", err)
	}
	if got := classifyContention(windows.ERROR_ACCESS_DENIED, root, dir, ".tmp-src", "contended.txt", true); got != contentionConfirmed {
		_ = windows.CloseHandle(h)
		t.Fatalf("active non-FILE_SHARE_DELETE reader classified as %v, want contentionConfirmed", got)
	}
	_ = windows.CloseHandle(h)

	// 2. Permitted source+destination probe without active sharing conflict must
	// classify as contentionProbeCleared (bounded zero-sleep TOCTOU re-check
	// only), NEVER contentionConfirmed (no backoff loop).
	uncontended := filepath.Join(dir, "uncontended.txt")
	if err := os.WriteFile(uncontended, []byte("idle"), 0o644); err != nil {
		t.Fatal(err)
	}
	if got := classifyContention(windows.ERROR_ACCESS_DENIED, root, dir, ".tmp-src", "uncontended.txt", true); got != contentionProbeCleared {
		t.Fatalf("uncontended permitted probes classified as %v, want contentionProbeCleared", got)
	}

	// 3. Permanent read-only attribute must NOT be retried (contentionNone).
	ro := filepath.Join(dir, "ro.txt")
	if err := os.WriteFile(ro, []byte("keep-ro"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(ro, 0o444); err != nil {
		t.Fatal(err)
	}
	defer os.Chmod(ro, 0o644)
	if got := classifyContention(windows.ERROR_ACCESS_DENIED, root, dir, ".tmp-src", "ro.txt", true); got != contentionNone {
		t.Fatalf("read-only target classified as %v, want contentionNone", got)
	}

	// 4. Permanent NTFS DELETE ACL denial on the temp SOURCE must NOT be retried
	// even when opening the destination with DELETE succeeds.
	deniedSrc := filepath.Join(dir, ".tmp-denied-src")
	if err := os.WriteFile(deniedSrc, []byte("new-denied"), 0o644); err != nil {
		t.Fatal(err)
	}
	if out, err := exec.Command("icacls", deniedSrc, "/deny", "*S-1-1-0:(D)").CombinedOutput(); err != nil {
		t.Skipf("icacls /deny source unavailable: %v (%s)", err, out)
	}
	defer exec.Command("icacls", deniedSrc, "/remove:d", "*S-1-1-0").CombinedOutput()
	if got := probeDeleteAccess(dir, "uncontended.txt"); got != probeCleared {
		t.Fatalf("expected destination DELETE probe to succeed (probeCleared), got %v", got)
	}
	if got := classifyContention(windows.ERROR_ACCESS_DENIED, root, dir, ".tmp-denied-src", "uncontended.txt", true); got != contentionNone {
		t.Fatalf("permanent source-side DELETE ACL denial with permitted destination classified as %v, want contentionNone", got)
	}

	// 5. Permanent NTFS DELETE ACL denial on the DESTINATION must NOT be
	// retried, even when FILE_ATTRIBUTE_READONLY is NOT set.
	aclTarget := filepath.Join(dir, "acl-denied.txt")
	if err := os.WriteFile(aclTarget, []byte("keep-acl"), 0o644); err != nil {
		t.Fatal(err)
	}
	if out, err := exec.Command("icacls", dir, "/deny", "*S-1-1-0:(DC)").CombinedOutput(); err != nil {
		t.Skipf("icacls /deny dir unavailable: %v (%s)", err, out)
	}
	defer exec.Command("icacls", dir, "/remove:d", "*S-1-1-0").CombinedOutput()
	if out, err := exec.Command("icacls", aclTarget, "/deny", "*S-1-1-0:(D)").CombinedOutput(); err != nil {
		t.Skipf("icacls /deny file unavailable: %v (%s)", err, out)
	}
	defer exec.Command("icacls", aclTarget, "/remove:d", "*S-1-1-0").CombinedOutput()

	if got := classifyContention(windows.ERROR_ACCESS_DENIED, root, dir, ".tmp-src", "acl-denied.txt", true); got != contentionNone {
		t.Fatalf("permanent destination DELETE ACL denial classified as %v, want contentionNone", got)
	}

	// Also exercise end-to-end WriteFile / WriteFileInRoot against the ACL-denied
	// target. Note that elevated runners holding SeRestorePrivilege may bypass
	// DACL deny entries during os.Root.Rename (FILE_OPEN_FOR_BACKUP_INTENT); when
	// the OS enforces the denial, both APIs must fail immediately without retry.
	start := time.Now()
	werr := WriteFile(aclTarget, []byte("new"), 0o644)
	elapsed := time.Since(start)
	if werr != nil {
		if elapsed > 150*time.Millisecond {
			t.Errorf("WriteFile on ACL-denied target took %v, expected immediate failure without retry", elapsed)
		}
		if data, rerr := os.ReadFile(aclTarget); rerr != nil || string(data) != "keep-acl" {
			t.Errorf("ACL-denied target modified: %q, %v", data, rerr)
		}
		if got := tempFiles(t, dir); len(got) != 0 {
			t.Errorf("temporary files left after ACL denial: %v", got)
		}
		start = time.Now()
		if rerr := WriteFileInRoot(root, "acl-denied.txt", []byte("new"), 0o644); rerr == nil {
			t.Fatal("WriteFileInRoot succeeded despite enforced DELETE ACL denial")
		} else if time.Since(start) > 150*time.Millisecond {
			t.Errorf("WriteFileInRoot on ACL-denied target took too long, expected no retry")
		}
	} else {
		t.Log("elevated runner bypassed NTFS DACL during rename via FILE_OPEN_FOR_BACKUP_INTENT; direct classifyContention ACL rejection verified above")
	}
}

// TestWindowsRootReaderHeldAcrossRename guarantees true overlap by holding an
// open os.Root reader handle across both WriteFile and WriteFileInRoot
// replacements, verifying the old handle still reads complete old content while
// fresh reads immediately see complete new content.
func TestWindowsRootReaderHeldAcrossRename(t *testing.T) {
	dir := t.TempDir()
	target := filepath.Join(dir, "held.txt")
	v1 := strings.Repeat("1", 4096)
	v2 := strings.Repeat("2", 4096) + "!"
	v3 := strings.Repeat("3", 4096) + "!!"
	if err := WriteFile(target, []byte(v1), 0o644); err != nil {
		t.Fatal(err)
	}
	root, err := os.OpenRoot(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer root.Close()

	h1, err := root.Open("held.txt")
	if err != nil {
		t.Fatalf("open v1 handle: %v", err)
	}
	defer h1.Close()

	if err := WriteFile(target, []byte(v2), 0o644); err != nil {
		t.Fatalf("WriteFile while root handle held: %v", err)
	}
	got1, err := io.ReadAll(h1)
	if err != nil || string(got1) != v1 {
		t.Fatalf("held v1 handle = (%d bytes, %v), want v1", len(got1), err)
	}

	h2, err := root.Open("held.txt")
	if err != nil {
		t.Fatalf("open v2 handle: %v", err)
	}
	defer h2.Close()

	if err := WriteFileInRoot(root, "held.txt", []byte(v3), 0o644); err != nil {
		t.Fatalf("WriteFileInRoot while root handle held: %v", err)
	}
	got2, err := io.ReadAll(h2)
	if err != nil || string(got2) != v2 {
		t.Fatalf("held v2 handle = (%d bytes, %v), want v2", len(got2), err)
	}
	got3, err := root.ReadFile("held.txt")
	if err != nil || string(got3) != v3 {
		t.Fatalf("fresh v3 read = (%d bytes, %v), want v3", len(got3), err)
	}
	if got := tempFiles(t, dir); len(got) != 0 {
		t.Errorf("temporary files left behind: %v", got)
	}
}
