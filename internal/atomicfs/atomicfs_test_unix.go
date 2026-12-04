//go:build !windows

package atomicfs

import "testing"

func isRawReaderSharingViolation(error) bool {
	return false
}

func denyDeleteACLForTest(t *testing.T, _ string) func() {
	t.Skip("Windows ACL denial test only applies on Windows")
	return func() {}
}
