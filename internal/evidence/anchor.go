// Package evidence computes and checks the source versions knowledge entries
// rest on. Freshness is decided per source by content hashes, so it is correct
// without git hooks, across branches and for uncommitted edits.
package evidence

import (
	"fmt"
	"strings"
)

// Line hashes use FNV-1a; blocks combine them with a polynomial rolling hash so
// a cited block can be found again after it moved, in one pass over the file.
const (
	fnvOffset = 14695981039346656037
	fnvPrime  = 1099511628211
	rollBase  = 1000003
)

// normLine drops trailing whitespace (including a CR) so that editor
// whitespace changes and line-ending conversions do not count as changes.
func normLine(s string) string { return strings.TrimRight(s, " \t\r") }

func lineHash(s string) uint64 {
	h := uint64(fnvOffset)
	for i := 0; i < len(s); i++ {
		h ^= uint64(s[i])
		h *= fnvPrime
	}
	return h
}

// fileLines splits content into normalised lines and their hashes.
type fileLines struct {
	lines  []string
	hashes []uint64
}

func splitLines(content string) fileLines {
	content = strings.TrimSuffix(content, "\n")
	var fl fileLines
	if content == "" {
		return fl
	}
	fl.lines = strings.Split(content, "\n")
	fl.hashes = make([]uint64, len(fl.lines))
	for i, l := range fl.lines {
		fl.lines[i] = normLine(l)
		fl.hashes[i] = lineHash(fl.lines[i])
	}
	return fl
}

func blockHash(hashes []uint64) uint64 {
	var h uint64
	for _, x := range hashes {
		h = h*rollBase + x
	}
	return h
}

func formatAnchor(h uint64) string { return fmt.Sprintf("%016x", h) }

// Anchor returns the anchor for lines [from, to] (1-based, inclusive).
func (f fileLines) anchor(from, to int) (string, bool) {
	if from < 1 || to > len(f.lines) || to < from {
		return "", false
	}
	return formatAnchor(blockHash(f.hashes[from-1 : to])), true
}

// locate finds the block with the given anchor and length, preferring the
// occurrence nearest to the recorded start. It returns the new 1-based start.
func (f fileLines) locate(anchor string, n, near int) (int, bool) {
	if n <= 0 || n > len(f.hashes) {
		return 0, false
	}
	// pow = rollBase^(n-1), the weight of the outgoing line.
	pow := uint64(1)
	for range n - 1 {
		pow *= rollBase
	}
	h := blockHash(f.hashes[:n])
	best, bestDist := 0, -1
	for start := 0; ; start++ {
		if formatAnchor(h) == anchor {
			dist := start + 1 - near
			if dist < 0 {
				dist = -dist
			}
			if bestDist < 0 || dist < bestDist {
				best, bestDist = start+1, dist
			}
		}
		if start+n >= len(f.hashes) {
			break
		}
		h = (h-f.hashes[start]*pow)*rollBase + f.hashes[start+n]
	}
	return best, bestDist >= 0
}
