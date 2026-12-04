//go:build windows

package atomicfs

import (
	"errors"
	"os/exec"
	"os/user"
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
	// Deny DELETE (D) on the target file without marking FILE_ATTRIBUTE_READONLY,
	// exercising permanent ACL denial separately from read-only attributes.
	if out, err := exec.Command("icacls", path, "/deny", u.Username+":(D)").CombinedOutput(); err != nil {
		t.Skipf("icacls /deny unavailable: %v (%s)", err, out)
	}
	return func() {
		_, _ = exec.Command("icacls", path, "/remove:d", u.Username).CombinedOutput()
	}
}
