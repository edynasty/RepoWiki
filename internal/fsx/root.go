// Package fsx is RepoWiki's only way to read a project's files. It confines
// every access to the project root (symlinks included, via os.Root), applies
// the exclusion policy in code, and computes the content hashes that
// knowledge freshness is built on.
package fsx

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"unicode/utf8"
)

// Errors with stable meaning for callers.
var (
	ErrOutside    = errors.New("path is outside the project")
	ErrExcluded   = errors.New("path is excluded by policy")
	ErrNotText    = errors.New("not a text file")
	ErrTooLarge   = errors.New("file is too large")
	ErrUnsafePath = errors.New("unsafe path (symbolic links and non-regular files are refused)")
)

// DefaultMaxReadBytes bounds a single whole-file read handed to a model.
const DefaultMaxReadBytes = 256 << 10

// Lister returns candidate file paths relative to the root. It is how a git
// work tree supplies "tracked + untracked, minus ignored" without fsx
// depending on git.
type Lister func(ctx context.Context) ([]string, error)

// Root is a confined, policy-checked view of a project directory.
type Root struct {
	Dir          string
	Policy       *Policy
	MaxReadBytes int64

	root   *os.Root
	lister Lister
}

// Open opens dir. lister may be nil (the tree is walked instead). If policy
// does not already have ignore files loaded, Open loads default and configured
// ignore files rooted at dir so standalone callers get uniform ignore handling.
func Open(dir string, policy *Policy, lister Lister) (*Root, error) {
	abs, err := filepath.Abs(dir)
	if err != nil {
		return nil, err
	}
	if resolved, err := filepath.EvalSymlinks(abs); err == nil {
		abs = resolved
	}
	r, err := os.OpenRoot(abs)
	if err != nil {
		return nil, err
	}
	if policy == nil {
		policy = &Policy{}
	}
	if policy.ignore == nil {
		policy = policy.LoadIgnore(IgnoreOptions{ProjectRoot: abs})
	}
	return &Root{Dir: abs, Policy: policy, MaxReadBytes: DefaultMaxReadBytes, root: r, lister: lister}, nil
}

// Close releases the root handle.
func (r *Root) Close() error { return r.root.Close() }

// Clean normalises a caller-supplied relative path to the canonical
// slash-separated form and rejects anything that could leave the root.
func Clean(rel string) (string, error) {
	rel = strings.TrimSpace(rel)
	if rel == "" || rel == "." || rel == "./" {
		return ".", nil
	}
	if strings.ContainsRune(rel, 0) {
		return "", fmt.Errorf("%w: %q", ErrOutside, rel)
	}
	if strings.ContainsRune(rel, '\\') || strings.HasPrefix(rel, "/") || filepath.IsAbs(rel) ||
		(len(rel) >= 2 && rel[1] == ':') {
		return "", fmt.Errorf("%w: %q must be a relative, slash-separated path", ErrOutside, rel)
	}
	c := path.Clean(rel)
	if c == ".." || strings.HasPrefix(c, "../") {
		return "", fmt.Errorf("%w: %q", ErrOutside, rel)
	}
	if windowsNames && aliasesOnWindows(c) {
		return "", fmt.Errorf("%w: %q can name a different file on Windows", ErrOutside, rel)
	}
	return c, nil
}

// windowsNames enables the Windows name checks (a variable so tests run them
// everywhere).
var windowsNames = runtime.GOOS == "windows"

// aliasesOnWindows reports names Windows resolves to another file than the
// policy sees: alternate data streams ("a.txt:x"), trailing dots and spaces
// (".env." opens ".env") and 8.3 short names ("GIT~1" can be ".git").
func aliasesOnWindows(c string) bool {
	if strings.ContainsRune(c, ':') {
		return true
	}
	for _, seg := range strings.Split(c, "/") {
		if seg == "." || seg == ".." {
			continue
		}
		if strings.HasSuffix(seg, ".") || strings.HasSuffix(seg, " ") {
			return true
		}
		if i := strings.IndexByte(seg, '~'); i >= 0 && i+1 < len(seg) && seg[i+1] >= '0' && seg[i+1] <= '9' {
			return true
		}
	}
	return false
}

// Check cleans rel and applies the policy.
func (r *Root) Check(rel string) (string, error) {
	c, err := Clean(rel)
	if err != nil {
		return "", err
	}
	if excluded, reason := r.Policy.Excluded(c); excluded {
		return "", fmt.Errorf("%w (%s): %s", ErrExcluded, reason, c)
	}
	return c, nil
}

// Explain evaluates rel through path cleaning, symlink confinement, and the
// Universal Ignore Policy Engine, returning full rule attribution.
func (r *Root) Explain(rel string) PathExplanation {
	trimmed := strings.TrimSpace(rel)
	trailingSlash := strings.HasSuffix(trimmed, "/") && trimmed != "/" && trimmed != "./"
	c, err := Clean(rel)
	if err != nil {
		return PathExplanation{
			Path:      rel,
			Allowed:   false,
			Reason:    "outside",
			HardLimit: true,
			Note:      err.Error(),
		}
	}
	isDir := trailingSlash
	if c != "." {
		// Check symlink confinement along all existing path segments.
		for i := 0; i <= len(c); i++ {
			if i < len(c) && c[i] != '/' {
				continue
			}
			info, lerr := r.root.Lstat(filepath.FromSlash(c[:i]))
			if lerr != nil {
				break
			}
			if info.Mode()&(fs.ModeSymlink|fs.ModeIrregular) != 0 {
				out := PathExplanation{
					Path:      c,
					Allowed:   false,
					Reason:    ReasonSymlink,
					HardLimit: true,
					Note:      fmt.Sprintf("security hard limit: path traverses symbolic link or non-regular entry %s (links are never followed)", c[:i]),
				}
				if r.Policy != nil {
					out.ActiveSources = r.Policy.ActiveIgnoreSources()
				}
				return out
			}
			if i == len(c) && info.IsDir() {
				isDir = true
			}
		}
	}
	return r.Policy.ExplainPath(c, isDir)
}

// noLinks verifies every segment of c inside r.root before any open:
//   - every parent component must exist and be a real directory (rejecting
//     symlinks, Windows junctions/reparse points with ModeIrregular, and
//     non-directory parents);
//   - the final component must not be a symlink or irregular reparse point.
//
// The policy is applied to the path name, so a link inside the project would
// let an allowed name read an excluded file ("docs/notes.txt" -> "../.env");
// os.Root alone only stops links that leave the project. Returns the Lstat
// FileInfo of the final component so callers can validate its file type before
// opening (preventing blocking opens on FIFOs/devices) and confirm identity
// via os.SameFile after opening.
func (r *Root) noLinks(c string) (fs.FileInfo, error) {
	if c == "." {
		info, err := r.root.Lstat(".")
		if err != nil {
			return nil, err
		}
		if !info.IsDir() {
			return nil, fmt.Errorf("%s is not a directory", c)
		}
		return info, nil
	}
	var last fs.FileInfo
	for i := 0; i <= len(c); i++ {
		if i < len(c) && c[i] != '/' {
			continue
		}
		seg := c[:i]
		info, err := r.root.Lstat(filepath.FromSlash(seg))
		if err != nil {
			return nil, err
		}
		if info.Mode()&(fs.ModeSymlink|fs.ModeIrregular) != 0 {
			return nil, fmt.Errorf("%w (%s): %s", ErrExcluded, ReasonSymlink, c)
		}
		if i < len(c) && !info.IsDir() {
			return nil, fmt.Errorf("%s is not a directory", seg)
		}
		last = info
	}
	return last, nil
}

// open checks rel against the policy, validates before opening that all parent
// components are real directories and the target is a regular file within
// limit (so FIFOs, sockets, devices, directories, and links are rejected
// without ever blocking in open), opens with non-blocking semantics where
// supported, and re-verifies type and identity on the opened handle to close
// Lstat-to-open replacement races.
func (r *Root) open(rel string, limit int64) (string, *os.File, fs.FileInfo, error) {
	c, err := r.Check(rel)
	if err != nil {
		return "", nil, nil, err
	}
	info, err := r.noLinks(c)
	if err != nil {
		return "", nil, nil, err
	}
	if info.IsDir() {
		return "", nil, nil, fmt.Errorf("%s is a directory", c)
	}
	if !info.Mode().IsRegular() {
		return "", nil, nil, fmt.Errorf("%s is not a regular file", c)
	}
	if limit > 0 && info.Size() > limit {
		return "", nil, nil, fmt.Errorf("%w: %s is %d bytes (limit %d)", ErrTooLarge, c, info.Size(), limit)
	}
	f, err := openRootNoBlock(r.root, filepath.FromSlash(c))
	if err != nil {
		return c, nil, nil, err
	}
	opened, err := f.Stat()
	if err != nil {
		_ = f.Close()
		return c, nil, nil, err
	}
	if opened.IsDir() {
		_ = f.Close()
		return c, nil, nil, fmt.Errorf("%s is a directory", c)
	}
	if !opened.Mode().IsRegular() {
		_ = f.Close()
		return c, nil, nil, fmt.Errorf("%s is not a regular file", c)
	}
	if !os.SameFile(info, opened) {
		_ = f.Close()
		return c, nil, nil, fmt.Errorf("%s changed while opening", c)
	}
	if limit > 0 && opened.Size() > limit {
		_ = f.Close()
		return c, nil, nil, fmt.Errorf("%w: %s is %d bytes (limit %d)", ErrTooLarge, c, opened.Size(), limit)
	}
	return c, f, opened, nil
}

// Stat returns file information for a policy-allowed path that does not go
// through a symbolic link or non-directory parent.
func (r *Root) Stat(rel string) (fs.FileInfo, error) {
	c, err := r.Check(rel)
	if err != nil {
		return nil, err
	}
	return r.noLinks(c)
}

// ReadFile reads a policy-allowed regular file through the confined root.
// limit <= 0 means no size limit (used for hashing; model-facing reads pass a
// limit). Non-regular files (FIFOs, sockets, devices, directories, links) are
// rejected before opening and re-checked after opening.
func (r *Root) ReadFile(rel string, limit int64) ([]byte, error) {
	c, f, _, err := r.open(rel, limit)
	if err != nil {
		if strings.Contains(err.Error(), "escapes") {
			return nil, fmt.Errorf("%w: %s", ErrOutside, c)
		}
		return nil, err
	}
	defer f.Close()
	if limit > 0 {
		data, err := io.ReadAll(io.LimitReader(f, limit+1))
		if err != nil {
			return nil, err
		}
		if int64(len(data)) > limit {
			return nil, fmt.Errorf("%w: %s exceeds limit %d bytes", ErrTooLarge, c, limit)
		}
		return data, nil
	}
	return io.ReadAll(f)
}

// ReadText reads a text file for a model or a citation check.
func (r *Root) ReadText(rel string) (string, error) {
	data, err := r.ReadFile(rel, r.MaxReadBytes)
	if err != nil {
		return "", err
	}
	if !IsText(data) {
		return "", fmt.Errorf("%w: %s", ErrNotText, rel)
	}
	return string(data), nil
}

// ReadDir lists one directory level, omitting excluded entries.
func (r *Root) ReadDir(rel string) ([]fs.DirEntry, error) {
	c, err := Clean(rel)
	if err != nil {
		return nil, err
	}
	if c != "." {
		ex := r.Policy.ExplainPath(c, true)
		if !ex.Allowed && r.Policy.ExcludedDir(c) {
			reason := ex.Reason
			if reason == "" {
				reason = ReasonGenerated
			}
			return nil, fmt.Errorf("%w (%s): %s", ErrExcluded, reason, c)
		}
		if !ex.Allowed && ex.HardLimit {
			return nil, fmt.Errorf("%w (%s): %s", ErrExcluded, ex.Reason, c)
		}
	}
	info, err := r.noLinks(c)
	if err != nil {
		return nil, err
	}
	if !info.IsDir() {
		return nil, fmt.Errorf("%s is not a directory", c)
	}
	f, err := openRootDirNoBlock(r.root, filepath.FromSlash(c))
	if err != nil {
		return nil, err
	}
	defer f.Close()
	opened, err := f.Stat()
	if err != nil {
		return nil, err
	}
	if !opened.IsDir() {
		return nil, fmt.Errorf("%s is not a directory", c)
	}
	if !os.SameFile(info, opened) {
		return nil, fmt.Errorf("%s changed while opening", c)
	}
	entries, err := f.ReadDir(-1)
	if err != nil {
		return nil, err
	}
	out := entries[:0]
	for _, e := range entries {
		child := e.Name()
		if c != "." {
			child = c + "/" + e.Name()
		}
		if e.IsDir() {
			if r.Policy.ExcludedDir(child) {
				continue
			}
		} else if excluded, _ := r.Policy.Excluded(child); excluded {
			continue
		}
		out = append(out, e)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name() < out[j].Name() })
	return out, nil
}

// FileEntry is a policy-allowed regular file with its size in bytes.
type FileEntry struct {
	Path string
	Size int64
}

// Files returns every policy-allowed regular file (relative, sorted). With a
// lister (git) ignored files are already absent; otherwise the tree is walked
// without following symlinks.
func (r *Root) Files(ctx context.Context) ([]string, error) {
	entries, err := r.FilesWithSize(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]string, len(entries))
	for i, e := range entries {
		out[i] = e.Path
	}
	return out, nil
}

// FilesWithSize returns every policy-allowed regular file with its byte size
// (relative, sorted), capturing sizes during the single Lstat pass.
func (r *Root) FilesWithSize(ctx context.Context) ([]FileEntry, error) {
	var candidates []string
	if r.lister != nil {
		list, err := r.lister(ctx)
		if err != nil {
			return nil, err
		}
		candidates = list
	} else {
		err := filepath.WalkDir(r.Dir, func(p string, d fs.DirEntry, err error) error {
			if err != nil {
				return nil
			}
			if p == r.Dir {
				return nil
			}
			rel, err := filepath.Rel(r.Dir, p)
			if err != nil {
				return nil
			}
			rel = filepath.ToSlash(rel)
			if d.IsDir() {
				if r.Policy.ExcludedDir(rel) {
					return fs.SkipDir
				}
				return nil
			}
			candidates = append(candidates, rel)
			return ctx.Err()
		})
		if err != nil {
			return nil, err
		}
	}
	out := make([]FileEntry, 0, len(candidates))
	verifiedDirs := map[string]bool{".": true}
	verifyParentDirs := func(c string) bool {
		dir := path.Dir(c)
		if ok, seen := verifiedDirs[dir]; seen {
			return ok
		}
		for i := 0; i < len(c); i++ {
			if c[i] != '/' {
				continue
			}
			seg := c[:i]
			if ok, seen := verifiedDirs[seg]; seen {
				if !ok {
					verifiedDirs[dir] = false
					return false
				}
				continue
			}
			info, err := r.root.Lstat(filepath.FromSlash(seg))
			ok := err == nil && info.Mode()&(fs.ModeSymlink|fs.ModeIrregular) == 0 && info.IsDir()
			verifiedDirs[seg] = ok
			if !ok {
				verifiedDirs[dir] = false
				return false
			}
		}
		return true
	}
	// Keep one open *os.Root handle for the current parent directory so sorted
	// candidates (such as git ls-files output) perform one fstatat per file
	// instead of re-opening every ancestor directory from the repo root.
	var (
		curDir  = "."
		curRoot *os.Root
	)
	defer func() {
		if curRoot != nil {
			curRoot.Close()
		}
	}()
	for _, rel := range candidates {
		c, err := Clean(rel)
		if err != nil || c == "." {
			continue
		}
		if excluded, _ := r.Policy.Excluded(c); excluded {
			continue
		}
		dir := path.Dir(c)
		base := path.Base(c)
		var info fs.FileInfo
		if dir == "." {
			info, err = r.root.Lstat(base)
		} else {
			if dir != curDir {
				if curRoot != nil {
					curRoot.Close()
					curRoot = nil
				}
				curDir = dir
				if verifyParentDirs(c) {
					if dr, oerr := r.root.OpenRoot(filepath.FromSlash(dir)); oerr == nil {
						curRoot = dr
					} else {
						verifiedDirs[dir] = false
					}
				}
			}
			if curRoot == nil {
				continue
			}
			info, err = curRoot.Lstat(base)
		}
		if err != nil || !info.Mode().IsRegular() {
			continue
		}
		out = append(out, FileEntry{Path: c, Size: info.Size()})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Path < out[j].Path })
	return out, nil
}

// IsText reports whether data looks like UTF-8 text without NUL bytes.
func IsText(data []byte) bool {
	if bytes.IndexByte(data, 0) >= 0 {
		return false
	}
	return utf8.Valid(data)
}

// Normalize converts CRLF line endings to LF so the same commit hashes equally
// on every platform.
func Normalize(data []byte) []byte {
	if bytes.IndexByte(data, '\r') < 0 {
		return data
	}
	return bytes.ReplaceAll(data, []byte("\r\n"), []byte("\n"))
}

// HashBytes is the content hash used for source freshness: the first 64 bits
// of SHA-256 over the line-ending-normalised content, hex encoded.
func HashBytes(data []byte) string {
	sum := sha256.Sum256(Normalize(data))
	return hex.EncodeToString(sum[:8])
}

// HashFile hashes a policy-allowed file of any size.
func (r *Root) HashFile(rel string) (string, error) {
	data, err := r.ReadFile(rel, 0)
	if err != nil {
		return "", err
	}
	return HashBytes(data), nil
}

// OpenRootReadOnly opens name inside root read-only without blocking on Unix
// FIFOs or special devices (O_NONBLOCK on Unix, root.Open elsewhere).
func OpenRootReadOnly(root *os.Root, name string) (*os.File, error) {
	return openRootNoBlock(root, name)
}

// OpenRootDirReadOnly opens directory name inside root read-only without
// blocking on Unix FIFOs or non-directories (O_DIRECTORY|O_NONBLOCK on Unix).
func OpenRootDirReadOnly(root *os.Root, name string) (*os.File, error) {
	return openRootDirNoBlock(root, name)
}

// OpenRealDir opens dir as an *os.Root after verifying via Lstat that dir is a
// real directory (not a symbolic link or irregular reparse point) and confirming
// the opened handle matches the checked directory via os.SameFile.
// Returns (nil, false, nil) when dir does not exist.
func OpenRealDir(dir string) (*os.Root, bool, error) {
	info, err := os.Lstat(dir)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, false, nil
	}
	if err != nil {
		return nil, false, err
	}
	if info.Mode()&(fs.ModeSymlink|fs.ModeIrregular) != 0 || !info.IsDir() {
		return nil, false, fmt.Errorf("%w: %s is not a directory", ErrUnsafePath, dir)
	}
	root, err := os.OpenRoot(dir)
	if err != nil {
		return nil, false, err
	}
	opened, err := root.Stat(".")
	if err != nil || !opened.IsDir() || !os.SameFile(info, opened) {
		root.Close()
		if err != nil {
			return nil, false, err
		}
		return nil, false, fmt.Errorf("%w: %s changed while opening", ErrUnsafePath, dir)
	}
	return root, true, nil
}

// EnsureRealDir verifies or creates a single real subdirectory name inside
// parent (never following symbolic links or irregular reparse points) and
// returns a verified *os.Root handle pinned to it.
func EnsureRealDir(parent *os.Root, name string, perm fs.FileMode) (*os.Root, error) {
	return realSubdir(parent, name, &perm)
}

// OpenRealSubdir opens a single real directory without creating it.
func OpenRealSubdir(parent *os.Root, name string) (*os.Root, error) {
	return realSubdir(parent, name, nil)
}

func realSubdir(parent *os.Root, name string, perm *fs.FileMode) (*os.Root, error) {
	if name == "" || name == "." || name == ".." || strings.ContainsAny(name, `/\`) {
		return nil, fmt.Errorf("%w: invalid directory name %q", ErrUnsafePath, name)
	}
	info, err := parent.Lstat(name)
	if perm != nil && errors.Is(err, fs.ErrNotExist) {
		if mkErr := parent.Mkdir(name, *perm); mkErr != nil {
			info, err = parent.Lstat(name)
			if err != nil {
				return nil, mkErr
			}
		} else {
			info, err = parent.Lstat(name)
			if err != nil {
				return nil, err
			}
		}
	} else if err != nil {
		return nil, err
	}
	if info.Mode()&(fs.ModeSymlink|fs.ModeIrregular) != 0 || !info.IsDir() {
		return nil, fmt.Errorf("%w: %s is not a directory", ErrUnsafePath, name)
	}
	sub, err := parent.OpenRoot(name)
	if err != nil {
		return nil, err
	}
	opened, err := sub.Stat(".")
	if err != nil || !opened.IsDir() || !os.SameFile(info, opened) {
		sub.Close()
		if err != nil {
			return nil, err
		}
		return nil, fmt.Errorf("%w: %s changed while opening", ErrUnsafePath, name)
	}
	return sub, nil
}

// ReadRegularInRoot reads a slash-separated relative path strictly inside root,
// checking before opening that every parent segment is a real directory and the
// target is a regular file within maxBytes, opening non-blockingly where
// supported, verifying f.Stat()/os.SameFile after opening, and reading bounded.
func ReadRegularInRoot(root *os.Root, rel string, maxBytes int64) ([]byte, error) {
	data, _, err := ReadRegularStateInRoot(root, rel, maxBytes)
	return data, err
}

// ReadRegularStateInRoot also returns the mode of the verified open file.
func ReadRegularStateInRoot(root *os.Root, rel string, maxBytes int64) ([]byte, fs.FileMode, error) {
	c, err := Clean(rel)
	if err != nil || c == "." {
		return nil, 0, fmt.Errorf("%w: invalid relative path %q", ErrUnsafePath, rel)
	}
	if c != rel {
		return nil, 0, fmt.Errorf("%w: non-canonical relative path %q", ErrUnsafePath, rel)
	}
	var fileInfo fs.FileInfo
	for i := 0; i <= len(c); i++ {
		if i < len(c) && c[i] != '/' {
			continue
		}
		seg := c[:i]
		info, err := root.Lstat(filepath.FromSlash(seg))
		if err != nil {
			return nil, 0, err
		}
		if info.Mode()&(fs.ModeSymlink|fs.ModeIrregular) != 0 {
			return nil, 0, fmt.Errorf("%w: %s is a symbolic link or irregular entry", ErrUnsafePath, seg)
		}
		if i < len(c) {
			if !info.IsDir() {
				return nil, 0, fmt.Errorf("%w: %s is not a directory", ErrUnsafePath, seg)
			}
		} else {
			if !info.Mode().IsRegular() {
				return nil, 0, fmt.Errorf("%w: %s is not a regular file", ErrUnsafePath, seg)
			}
			fileInfo = info
		}
	}
	if maxBytes > 0 && fileInfo.Size() > maxBytes {
		return nil, 0, fmt.Errorf("%w: %s is %d bytes (limit %d)", ErrTooLarge, c, fileInfo.Size(), maxBytes)
	}
	f, err := openRootNoBlock(root, filepath.FromSlash(c))
	if err != nil {
		return nil, 0, err
	}
	defer f.Close()
	opened, err := f.Stat()
	if err != nil {
		return nil, 0, err
	}
	if !opened.Mode().IsRegular() || !os.SameFile(fileInfo, opened) {
		return nil, 0, fmt.Errorf("%w: %s changed while opening", ErrUnsafePath, c)
	}
	if maxBytes > 0 && opened.Size() > maxBytes {
		return nil, 0, fmt.Errorf("%w: %s is %d bytes (limit %d)", ErrTooLarge, c, opened.Size(), maxBytes)
	}
	if maxBytes > 0 {
		data, err := io.ReadAll(io.LimitReader(f, maxBytes+1))
		if err != nil {
			return nil, 0, err
		}
		if int64(len(data)) > maxBytes {
			return nil, 0, fmt.Errorf("%w: %s exceeds limit %d bytes", ErrTooLarge, c, maxBytes)
		}
		return data, opened.Mode(), nil
	}
	data, err := io.ReadAll(f)
	return data, opened.Mode(), err
}
