package export

// Export mutations use os.Root and a verified parent handle. Links and
// non-directories below the selected root are not valid output paths. Before
// publishing or pruning, compare the parent handle to the named directory
// again. This is not isolation from simultaneous writes by another process:
// checks and mutations are separate operations, and a verified directory can
// itself be moved.

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"strings"

	"github.com/edynasty/RepoWiki/internal/knowledge"
)

// maxMarkerBytes bounds the previous marker read from a target directory.
// An export marker strips the entries, so a legitimate one stays far below
// this; a larger file is treated as untrusted input rather than memory.
const maxMarkerBytes = 8 << 20

// OwnedFile records the exact bytes an export wrote at Path. It is data for
// an integrity check, not an authenticator: anyone who can write the marker
// can invent a record. A later export therefore treats it only as permission
// to remove a file that is still a regular, non-symlinked file with these
// bytes, and only under the narrow output-name scope below. A legacy marker
// without digests authorises no deletion at all, and an edited or replaced
// file is left in place.
type OwnedFile struct {
	Path   string `json:"path"`
	Size   int64  `json:"size"`
	SHA256 string `json:"sha256"`
}

// exportRoot is a confined view of the export target directory.
type exportRoot struct {
	root *os.Root
	dir  string
}

// openExportRoot creates dir when needed and returns a root handle that
// pins the directory for the rest of the export. dir must already be
// canonical (see resolve): every existing component has had its symlinks
// resolved, so a link found afterwards is either a concurrent swap or
// content the caller did not ask to traverse.
func openExportRoot(dir string) (*exportRoot, error) {
	if info, err := os.Lstat(dir); err == nil {
		if info.Mode()&fs.ModeSymlink != 0 {
			return nil, fmt.Errorf("refusing export target %s: it is a symbolic link", dir)
		}
		if !info.IsDir() {
			return nil, fmt.Errorf("refusing export target %s: not a directory", dir)
		}
		root, err := openVerifiedRoot(dir)
		if err != nil {
			return nil, err
		}
		return &exportRoot{root: root, dir: dir}, nil
	} else if !errors.Is(err, fs.ErrNotExist) {
		return nil, err
	}

	// The target is missing. Create it through a root opened on the deepest
	// existing ancestor, so neither creation nor the final open follows a
	// link that appears below the canonical prefix.
	ancestor, rel, err := deepestExistingDir(dir)
	if err != nil {
		return nil, err
	}
	ar, err := openVerifiedRoot(ancestor)
	if err != nil {
		return nil, err
	}
	defer ar.Close()
	if err := ensureDirChain(ar, rel); err != nil {
		return nil, err
	}
	root, err := ar.OpenRoot(rel)
	if err != nil {
		return nil, err
	}
	resolved, err := filepath.EvalSymlinks(dir)
	if err != nil {
		root.Close()
		return nil, err
	}
	if resolved != dir {
		root.Close()
		return nil, fmt.Errorf("refusing export target %s: it resolves to %s", dir, resolved)
	}
	info, err := root.Stat(".")
	if err != nil {
		root.Close()
		return nil, err
	}
	pathInfo, err := os.Stat(dir)
	if err != nil {
		root.Close()
		return nil, err
	}
	if !os.SameFile(info, pathInfo) {
		root.Close()
		return nil, fmt.Errorf("refusing export target %s: the directory changed while it was created", dir)
	}
	return &exportRoot{root: root, dir: dir}, nil
}

// openVerifiedRoot opens dir and checks that its path still resolves to
// itself. The handle is already pinned, so a later swap cannot move it; the
// check rejects a target that had already been redirected when it was opened.
func openVerifiedRoot(dir string) (*os.Root, error) {
	root, err := os.OpenRoot(dir)
	if err != nil {
		return nil, err
	}
	resolved, err := filepath.EvalSymlinks(dir)
	if err != nil {
		root.Close()
		return nil, err
	}
	if resolved != dir {
		root.Close()
		return nil, fmt.Errorf("refusing export target %s: it resolves to %s", dir, resolved)
	}
	info, err := root.Stat(".")
	if err != nil {
		root.Close()
		return nil, err
	}
	if !info.IsDir() {
		root.Close()
		return nil, fmt.Errorf("refusing export target %s: not a directory", dir)
	}
	pathInfo, err := os.Stat(dir)
	if err != nil {
		root.Close()
		return nil, err
	}
	if !os.SameFile(info, pathInfo) {
		root.Close()
		return nil, fmt.Errorf("refusing export target %s: the directory changed while it was opened", dir)
	}
	return root, nil
}

// deepestExistingDir finds the longest existing directory prefix of dir and
// the native relative path from it to dir.
func deepestExistingDir(dir string) (string, string, error) {
	cur := dir
	rel := ""
	for {
		info, err := os.Lstat(cur)
		if err == nil {
			if info.Mode()&fs.ModeSymlink != 0 {
				return "", "", fmt.Errorf("refusing export target %s: %s is a symbolic link", dir, cur)
			}
			if !info.IsDir() {
				return "", "", fmt.Errorf("refusing export target %s: %s is not a directory", dir, cur)
			}
			return cur, rel, nil
		}
		if !errors.Is(err, fs.ErrNotExist) {
			return "", "", err
		}
		parent := filepath.Dir(cur)
		if parent == cur {
			return "", "", fmt.Errorf("refusing export target %s: no existing parent directory", dir)
		}
		rel = filepath.Join(filepath.Base(cur), rel)
		cur = parent
	}
}

// checkDirChain refuses any existing non-directory or symbolic link among
// the components of rel. Every component must already be a real directory.
func checkDirChain(root *os.Root, rel string) error {
	if rel == "" || rel == "." {
		return nil
	}
	cur := ""
	for _, seg := range strings.Split(filepath.ToSlash(rel), "/") {
		if seg == "" || seg == "." || seg == ".." {
			return fmt.Errorf("refusing unsafe export path %q", rel)
		}
		cur = path.Join(cur, seg)
		info, err := root.Lstat(filepath.FromSlash(cur))
		if err != nil {
			return err
		}
		if info.Mode()&fs.ModeSymlink != 0 {
			return fmt.Errorf("refusing export path %q: %s is a symbolic link", rel, cur)
		}
		if !info.IsDir() {
			return fmt.Errorf("refusing export path %q: %s is not a directory", rel, cur)
		}
	}
	return nil
}

// ensureDirChain creates missing directory components and refuses existing
// components that are symbolic links or not directories. Each component is
// checked and created individually through the root; a concurrent swap
// cannot move creation outside it.
func ensureDirChain(root *os.Root, rel string) error {
	if rel == "" || rel == "." {
		return nil
	}
	cur := ""
	for _, seg := range strings.Split(filepath.ToSlash(rel), "/") {
		if seg == "" || seg == "." || seg == ".." {
			return fmt.Errorf("refusing unsafe export path %q", rel)
		}
		cur = path.Join(cur, seg)
		name := filepath.FromSlash(cur)
		info, err := root.Lstat(name)
		if err == nil {
			if info.Mode()&fs.ModeSymlink != 0 {
				return fmt.Errorf("refusing export path %q: %s is a symbolic link", rel, cur)
			}
			if !info.IsDir() {
				return fmt.Errorf("refusing export path %q: %s is not a directory", rel, cur)
			}
			continue
		}
		if !errors.Is(err, fs.ErrNotExist) {
			return err
		}
		if err := root.Mkdir(name, 0o755); err != nil {
			// Another export may have created it first; accept only a real
			// directory, never the appearance of a link.
			info, lerr := root.Lstat(name)
			if lerr != nil {
				return err
			}
			if info.Mode()&fs.ModeSymlink != 0 || !info.IsDir() {
				return fmt.Errorf("refusing export path %q: %s appeared as a symbolic link or non-directory", rel, cur)
			}
		}
	}
	return nil
}

// Close releases the target directory handle.
func (r *exportRoot) Close() error { return r.root.Close() }

func (r *exportRoot) empty() (bool, error) {
	f, err := r.root.Open(".")
	if err != nil {
		return false, err
	}
	defer f.Close()
	_, err = f.ReadDir(1)
	if errors.Is(err, io.EOF) {
		return true, nil
	}
	return false, err
}

// readMarker reads a previous export marker through the root. A marker that
// is a symbolic link, not a regular file, oversized or not a parseable
// snapshot is not a previous export: it cannot identify the directory and
// cannot authorise pruning.
func (r *exportRoot) readMarker() (Snapshot, bool) {
	info, err := r.root.Lstat(filepath.FromSlash(MarkerName))
	if err != nil || info.Mode()&fs.ModeSymlink != 0 || !info.Mode().IsRegular() || info.Size() > maxMarkerBytes {
		return Snapshot{}, false
	}
	f, err := r.root.Open(filepath.FromSlash(MarkerName))
	if err != nil {
		return Snapshot{}, false
	}
	defer f.Close()
	opened, err := f.Stat()
	if !sameRegular(opened, err, info) {
		return Snapshot{}, false
	}
	data, err := io.ReadAll(io.LimitReader(f, maxMarkerBytes+1))
	if err != nil || len(data) > maxMarkerBytes {
		return Snapshot{}, false
	}
	var s Snapshot
	if err := json.Unmarshal(data, &s); err != nil {
		return Snapshot{}, false
	}
	// A legacy RepoWiki marker has a format and file list, but no digests.
	if (s.Format != FormatMarkdown && s.Format != FormatJSON) || s.Files == nil {
		return Snapshot{}, false
	}
	return s, true
}

// writeFile writes one export output atomically inside the root: create a
// temporary file in the (verified real) parent directory, sync it, then
// rename it over the target. Existing symbolic links, directories and other
// non-regular objects at the target are refused instead of replaced.
func (r *exportRoot) writeFile(rel string, data []byte) error {
	if err := checkOutputName(rel); err != nil {
		return err
	}
	parent := path.Dir(rel)
	if parent == "." {
		parent = ""
	}
	if err := r.checkPinned("", r.root); err != nil {
		return err
	}
	if err := ensureDirChain(r.root, filepath.FromSlash(parent)); err != nil {
		return err
	}
	// Pin the parent directory and verify that the handle still names the
	// same directory as the root-relative path. The write below uses only
	// this handle, so a later swap cannot redirect it (except for the final
	// scheduling window documented above).
	pinned, closePinned, err := r.pinDir(parent)
	if err != nil {
		return err
	}
	if closePinned {
		defer pinned.Close()
	}
	base := path.Base(rel)
	old, err := pinned.Lstat(base)
	if err == nil && !old.Mode().IsRegular() {
		return fmt.Errorf("refusing export output %q: it is not a regular file", rel)
	}
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return err
	}

	tmp, f, err := createTempIn(pinned, base)
	if err != nil {
		return err
	}
	ok := false
	defer func() {
		if !ok {
			f.Close()
			_ = pinned.Remove(tmp)
		}
	}()
	if _, err := f.Write(data); err != nil {
		return err
	}
	if err := f.Sync(); err != nil {
		return err
	}
	if err := f.Close(); err != nil {
		return err
	}
	if err := r.checkPinned(parent, pinned); err != nil {
		return err
	}
	current, err := pinned.Lstat(base)
	if (old == nil && !errors.Is(err, fs.ErrNotExist)) || (old != nil && !sameRegular(current, err, old)) {
		return fmt.Errorf("refusing export output %q: destination changed during export", rel)
	}
	if err := pinned.Rename(tmp, base); err != nil {
		return err
	}
	ok = true
	syncRoot(pinned)
	return nil
}

// pinDir returns a handle on parent (relative to the target root) after
// checking that it is a real directory, contains no symbolic link, and that
// the handle's identity matches the path's identity at the same moment.
// parent=="" returns the target root itself. The boolean reports whether the
// caller must close the returned handle.
func (r *exportRoot) pinDir(parent string) (*os.Root, bool, error) {
	if parent == "" {
		return r.root, false, nil
	}
	if err := checkDirChain(r.root, filepath.FromSlash(parent)); err != nil {
		return nil, false, err
	}
	pinned, err := r.root.OpenRoot(filepath.FromSlash(parent))
	if err != nil {
		return nil, false, err
	}
	if err := r.checkPinned(parent, pinned); err != nil {
		pinned.Close()
		return nil, false, err
	}
	return pinned, true, nil
}

func (r *exportRoot) checkPinned(parent string, pinned *os.Root) error {
	rootInfo, err := r.root.Stat(".")
	if err != nil {
		return err
	}
	resolved, err := filepath.EvalSymlinks(r.dir)
	if err != nil || resolved != r.dir {
		return fmt.Errorf("refusing export target %q: directory path changed", r.dir)
	}
	atRoot, err := os.Lstat(r.dir)
	if err != nil {
		return err
	}
	if !atRoot.IsDir() || !os.SameFile(rootInfo, atRoot) {
		return fmt.Errorf("refusing export target %q: directory changed", r.dir)
	}
	if parent == "" {
		return nil
	}
	name := filepath.FromSlash(parent)
	if err := checkDirChain(r.root, name); err != nil {
		return err
	}
	info, err := pinned.Stat(".")
	if err != nil {
		return err
	}
	atPath, err := r.root.Lstat(name)
	if err != nil {
		return err
	}
	if !atPath.IsDir() || !os.SameFile(info, atPath) {
		return fmt.Errorf("refusing export path %q: directory changed during export", parent)
	}
	return nil
}

// createTempIn creates a uniquely named temporary file in the directory
// pinned by root.
func createTempIn(root *os.Root, base string) (string, *os.File, error) {
	for range 10 {
		var buf [8]byte
		if _, err := rand.Read(buf[:]); err != nil {
			return "", nil, err
		}
		name := ".tmp-" + base + "-" + hex.EncodeToString(buf[:])
		f, err := root.OpenFile(name, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
		if errors.Is(err, fs.ErrExist) {
			continue
		}
		return name, f, err
	}
	return "", nil, fmt.Errorf("cannot allocate a temporary file for export output %q", base)
}

// syncRoot flushes the pinned directory entry after a rename. It is
// best-effort: some platforms and filesystems reject directory syncs, and a
// failure there does not invalidate the write itself.
func syncRoot(root *os.Root) {
	f, err := root.Open(".")
	if err != nil {
		return
	}
	defer f.Close()
	_ = f.Sync()
}

// prune removes only outputs a previous export wrote and that are still
// byte-for-byte that output. The marker is local input, not an authenticator,
// so this is deliberately narrow: the name must be an export output, the
// parent chain must consist of real directories pinned by handle and identity
// checked, the file must be a regular non-symlinked file, and its size and
// digest must match the record. A symlink, directory, missing file, edited
// file, legacy record or out-of-scope name is left alone.
func (r *exportRoot) prune(keep []string, previous []OwnedFile) error {
	kept := map[string]bool{}
	for _, k := range keep {
		kept[k] = true
	}
	for _, rec := range previous {
		if kept[rec.Path] || rec.Path == MarkerName || rec.Size < 0 || len(rec.SHA256) != 2*sha256.Size {
			continue
		}
		if err := checkOutputName(rec.Path); err != nil {
			continue
		}
		if err := r.pruneFile(rec); err != nil {
			return err
		}
	}
	return nil
}

func (r *exportRoot) pruneFile(rec OwnedFile) error {
	parent := path.Dir(rec.Path)
	if parent == "." {
		parent = ""
	}
	pinned, closePinned, err := r.pinDir(parent)
	if err != nil {
		return nil // an unverified parent is not eligible for pruning
	}
	if closePinned {
		defer pinned.Close()
	}
	base := path.Base(rec.Path)
	before, err := pinned.Lstat(base)
	if err != nil || !before.Mode().IsRegular() || before.Size() != rec.Size {
		return nil
	}
	f, err := pinned.Open(base)
	if err != nil {
		return nil
	}
	opened, statErr := f.Stat()
	if !sameRegular(opened, statErr, before) {
		f.Close()
		return nil
	}
	h := sha256.New()
	n, err := io.Copy(h, io.LimitReader(f, rec.Size))
	closeErr := f.Close()
	if err != nil || closeErr != nil || n != rec.Size || hex.EncodeToString(h.Sum(nil)) != rec.SHA256 {
		return nil
	}
	if err := r.checkPinned(parent, pinned); err != nil {
		return err
	}
	after, err := pinned.Lstat(base)
	if !sameRegular(after, err, before) {
		return nil
	}
	return pinned.Remove(base)
}

func sameRegular(after fs.FileInfo, err error, before fs.FileInfo) bool {
	return err == nil && after.Mode().IsRegular() && os.SameFile(before, after) &&
		after.Size() == before.Size() && after.ModTime().Equal(before.ModTime())
}

// checkOutputName accepts only the names an export itself writes: the
// marker, index.md, knowledge.json, or <id>.md for a valid entry id. A
// marker cannot reclassify an arbitrary file as export output, and the
// shape check keeps every name inside the target.
func checkOutputName(rel string) error {
	if rel == "" || strings.ContainsRune(rel, 0) || strings.Contains(rel, `\`) ||
		strings.HasPrefix(rel, "/") || filepath.IsAbs(rel) || rel != path.Clean(rel) {
		return fmt.Errorf("refusing unsafe export path %q", rel)
	}
	switch rel {
	case MarkerName, "index.md", "knowledge.json":
		return nil
	}
	if strings.HasSuffix(rel, ".md") {
		if id := strings.TrimSuffix(rel, ".md"); knowledge.ValidID(id) {
			return nil
		}
	}
	return fmt.Errorf("refusing unsafe export path %q", rel)
}
