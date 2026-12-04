//go:build windows

package atomicfs

import (
	"errors"
	"os/exec"
	"os/user"
	"path/filepath"
	"testing"

	"golang.org/x/sys/windows"
)

func isRawReaderSharingViolation(err error) bool {
	return errors.Is(err, windows.ERROR_SHARING_VIOLATION)
}

func denyDeleteACLForTest(t *testing.T, path string) func() {
	t.Helper()
	u, err := user.Current()
	if err != nil {
		t.Skipf("cannot resolve current user for ACL test: %v", err)
	}
	dir := filepath.Dir(path)
	// On NTFS, replacing a file is permitted if EITHER the file grants DELETE (D)
	// OR the parent directory grants FILE_DELETE_CHILD (DC). Deny DC on the parent
	// directory (non-inherited, so newly created .tmp-* files still have D and can
	// be cleaned up) and deny D on the target file without setting READONLY.
	if out, err := exec.Command("icacls", dir, "/deny", u.Username+":(DC)").CombinedOutput(); err != nil {
		t.Skipf("icacls /deny dir unavailable: %v (%s)", err, out)
	}
	if out, err := exec.Command("icacls", path, "/deny", u.Username+":(D)").CombinedOutput(); err != nil {
		_, _ = exec.Command("icacls", dir, "/remove:d", u.Username).CombinedOutput()
		t.Skipf("icacls /deny file unavailable: %v (%s)", err, out)
	}
	return func() {
		_, _ = exec.Command("icacls", path, "/remove:d", u.Username).CombinedOutput()
		_, _ = exec.Command("icacls", dir, "/remove:d", u.Username).CombinedOutput()
	}
}
