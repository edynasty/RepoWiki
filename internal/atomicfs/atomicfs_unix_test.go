//go:build !windows

package atomicfs

func isRawReaderSharingViolation(error) bool {
	return false
}
