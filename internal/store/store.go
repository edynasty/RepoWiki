// Package store owns the knowledge directory: one Markdown file per entry,
// written only through atomic multi-file publications that survive crashes.
//
// All knowledge-state operations (listing, reading, locking, staging,
// publishing, recovery, quarantine, deletion, and backup) operate strictly
// through verified *os.Root directory handles pinned to the real .rwiki
// directory, refusing symbolic links, irregular reparse points, and
// non-regular files.
//
// Publication protocol (all paths on one filesystem):
//
//  1. Validate the whole batch, stage every put and take required backups.
//  2. Write manifest.json atomically as the commit point; rename each new
//     file over its target and remove each deleted target.
//  3. Remove the transaction directory.
//
// Recover rolls valid committed transactions forward, discards staging without
// a manifest, and quarantines invalid contents. Individual renames are atomic;
// concurrent readers do not get a multi-file snapshot.
package store

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"runtime"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/edynasty/RepoWiki/internal/atomicfs"
	"github.com/edynasty/RepoWiki/internal/flock"
	"github.com/edynasty/RepoWiki/internal/fsx"
	"github.com/edynasty/RepoWiki/internal/knowledge"
)

// ErrNotFound reports a missing entry.
var ErrNotFound = errors.New("entry not found")

// ErrBusy reports a concurrent publication holding the lock.
var ErrBusy = errors.New("another rwiki process is publishing knowledge; retry")

// ErrUnsafe reports a knowledge directory RepoWiki refuses to read or write.
var ErrUnsafe = errors.New("unsafe knowledge directory")

const (
	// MaxEntryBytes bounds one rendered knowledge entry on disk, including front matter.
	MaxEntryBytes = 4 << 20
	entryFileMode = 0o644
	// maxManifestBytes bounds one transaction manifest.json read during recovery.
	maxManifestBytes = 4 << 20
)

// Store is a knowledge directory.
type Store struct {
	// Dir is the knowledge directory (.rwiki/knowledge).
	Dir string
	// TxnDir holds in-flight publications (.rwiki/.txn).
	TxnDir string
	// BackupDir, when set, receives the previous version of every replaced or
	// deleted entry, one subdirectory per publication.
	BackupDir string
	// KeepBackups bounds the number of publication backups kept (default 20).
	KeepBackups int
	// LockTimeout bounds how long Publish waits for another publisher; zero
	// means the 10 second default. Tests use a short value.
	LockTimeout time.Duration
}

// New returns the store for a project directory (.rwiki).
func New(projectDir, backupDir string) *Store {
	return &Store{
		Dir:       filepath.Join(projectDir, "knowledge"),
		TxnDir:    filepath.Join(projectDir, ".txn"),
		BackupDir: backupDir,
	}
}

// File is an entry file on disk.
type File struct {
	ID      string
	Path    string
	Size    int64
	ModTime time.Time
}

// wrapUnsafe converts fsx.ErrUnsafePath into store.ErrUnsafe so callers have
// one stable sentinel for unsafe knowledge-state layouts.
func wrapUnsafe(err error) error {
	if err == nil {
		return nil
	}
	if errors.Is(err, ErrUnsafe) {
		return err
	}
	if errors.Is(err, fsx.ErrUnsafePath) {
		return fmt.Errorf("%w: %v", ErrUnsafe, err)
	}
	return err
}

// openProjectRoot opens a verified *os.Root pinned to the shared parent of
// s.Dir and s.TxnDir (.rwiki), refusing symlinked or non-directory layouts.
// When create is false and the project directory does not exist, returns
// (nil, relKnow, relTxn, false, nil).
func (s *Store) openProjectRoot(create bool) (projectRoot *os.Root, relKnow, relTxn string, exists bool, err error) {
	if s.Dir == "" || s.TxnDir == "" {
		return nil, "", "", false, fmt.Errorf("%w: store directories are empty", ErrUnsafe)
	}
	dirClean := filepath.Clean(s.Dir)
	txnClean := filepath.Clean(s.TxnDir)
	projectDir := filepath.Dir(dirClean)
	if filepath.Dir(txnClean) != projectDir {
		return nil, "", "", false, fmt.Errorf("%w: knowledge and txn directories must share .rwiki parent", ErrUnsafe)
	}
	relKnow = filepath.Base(dirClean)
	relTxn = filepath.Base(txnClean)

	projectRoot, exists, err = fsx.OpenRealDir(projectDir)
	if err != nil {
		return nil, relKnow, relTxn, false, wrapUnsafe(err)
	}
	if !exists {
		if !create {
			return nil, relKnow, relTxn, false, nil
		}
		parentDir := filepath.Dir(projectDir)
		if _, statErr := os.Lstat(parentDir); errors.Is(statErr, fs.ErrNotExist) {
			if mkErr := os.MkdirAll(parentDir, 0o755); mkErr != nil {
				return nil, relKnow, relTxn, false, mkErr
			}
		}
		parentRoot, pExists, pErr := fsx.OpenRealDir(parentDir)
		if pErr != nil {
			return nil, relKnow, relTxn, false, wrapUnsafe(pErr)
		}
		if !pExists {
			return nil, relKnow, relTxn, false, fmt.Errorf("%w: parent directory %s does not exist", ErrUnsafe, parentDir)
		}
		projectRoot, err = fsx.EnsureRealDir(parentRoot, filepath.Base(projectDir), 0o755)
		parentRoot.Close()
		if err != nil {
			return nil, relKnow, relTxn, false, wrapUnsafe(err)
		}
		exists = true
	}

	// Refuse symlinked or non-directory knowledge/ and .txn/ immediately.
	for _, child := range []string{relKnow, relTxn} {
		info, lerr := projectRoot.Lstat(child)
		if errors.Is(lerr, fs.ErrNotExist) {
			continue
		}
		if lerr != nil {
			projectRoot.Close()
			return nil, relKnow, relTxn, false, lerr
		}
		if info.Mode()&(fs.ModeSymlink|fs.ModeIrregular) != 0 || !info.IsDir() {
			projectRoot.Close()
			return nil, relKnow, relTxn, false, fmt.Errorf("%w: %s is not a directory (symbolic links are refused)", ErrUnsafe, filepath.Join(projectDir, child))
		}
	}
	return projectRoot, relKnow, relTxn, exists, nil
}

// openRealSubdir opens a direct real subdirectory child inside parent,
// returning (nil, false, nil) when missing and ErrUnsafe on links/non-dirs.
func openRealSubdir(parent *os.Root, name string) (*os.Root, bool, error) {
	if name == "" || name == "." || name == ".." || strings.ContainsAny(name, `/\`) {
		return nil, false, fmt.Errorf("%w: invalid directory name %q", ErrUnsafe, name)
	}
	info, err := parent.Lstat(name)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, false, nil
	}
	if err != nil {
		return nil, false, err
	}
	if info.Mode()&(fs.ModeSymlink|fs.ModeIrregular) != 0 || !info.IsDir() {
		return nil, false, fmt.Errorf("%w: %s is not a directory (symbolic links are refused)", ErrUnsafe, name)
	}
	sub, err := parent.OpenRoot(name)
	if err != nil {
		return nil, false, err
	}
	opened, err := sub.Stat(".")
	if err != nil || !opened.IsDir() || !os.SameFile(info, opened) {
		sub.Close()
		if err != nil {
			return nil, false, err
		}
		return nil, false, fmt.Errorf("%w: %s changed while opening", ErrUnsafe, name)
	}
	return sub, true, nil
}

// checkDirChainInRoot verifies that every existing component of a slash-separated
// relative directory path inside root is a real directory.
func checkDirChainInRoot(root *os.Root, relDir string) error {
	if relDir == "" || relDir == "." {
		return nil
	}
	cur := ""
	for _, seg := range strings.Split(relDir, "/") {
		if seg == "" || seg == "." || seg == ".." {
			return fmt.Errorf("%w: unsafe directory path %q", ErrUnsafe, relDir)
		}
		if cur == "" {
			cur = seg
		} else {
			cur = cur + "/" + seg
		}
		info, err := root.Lstat(filepath.FromSlash(cur))
		if errors.Is(err, fs.ErrNotExist) {
			return nil
		}
		if err != nil {
			return err
		}
		if info.Mode()&(fs.ModeSymlink|fs.ModeIrregular) != 0 || !info.IsDir() {
			return fmt.Errorf("%w: %s is not a real directory (symbolic links are refused)", ErrUnsafe, cur)
		}
	}
	return nil
}

// openDirChainInRoot walks and pins each segment of relDir inside root without
// creating directories. Returns (nil, false, nil) if any segment does not exist.
// The returned boolean reports whether the caller must close the handle.
func openDirChainInRoot(root *os.Root, relDir string) (*os.Root, bool, error) {
	if relDir == "" || relDir == "." {
		return root, false, nil
	}
	cur := root
	closeCur := false
	for _, seg := range strings.Split(relDir, "/") {
		next, exists, err := openRealSubdir(cur, seg)
		if closeCur {
			cur.Close()
		}
		if err != nil || !exists {
			return nil, false, err
		}
		cur = next
		closeCur = true
	}
	return cur, closeCur, nil
}

// ensureDirChainInRoot walks and creates each segment of relDir inside root,
// refusing links/non-directories, and returns a pinned *os.Root for the final
// parent directory. The boolean reports whether the caller must close it.
func ensureDirChainInRoot(root *os.Root, relDir string) (*os.Root, bool, error) {
	if relDir == "" || relDir == "." {
		return root, false, nil
	}
	cur := root
	closeCur := false
	for _, seg := range strings.Split(relDir, "/") {
		next, err := fsx.EnsureRealDir(cur, seg, 0o755)
		if closeCur {
			cur.Close()
		}
		if err != nil {
			return nil, false, wrapUnsafe(err)
		}
		cur = next
		closeCur = true
	}
	return cur, closeCur, nil
}

// Files lists entry files strictly through a pinned *os.Root without parsing
// them or following symbolic links. Files whose path is not a valid id, and
// anything that is not a regular file (a symbolic link or FIFO named like an
// entry), are returned in invalid.
func (s *Store) Files() (files []File, invalid []string, err error) {
	projectRoot, relKnow, _, exists, err := s.openProjectRoot(false)
	if err != nil || !exists {
		return nil, nil, err
	}
	defer projectRoot.Close()
	knowRoot, kExists, err := openRealSubdir(projectRoot, relKnow)
	if err != nil || !kExists {
		return nil, nil, err
	}
	defer knowRoot.Close()
	if err := s.walkKnowledge(knowRoot, ".", &files, &invalid); err != nil {
		return nil, nil, err
	}
	sort.Slice(files, func(i, j int) bool { return files[i].ID < files[j].ID })
	sort.Strings(invalid)
	return files, invalid, nil
}

func (s *Store) walkKnowledge(knowRoot *os.Root, sub string, files *[]File, invalid *[]string) error {
	f, err := fsx.OpenRootDirReadOnly(knowRoot, filepath.FromSlash(sub))
	if err != nil {
		return err
	}
	entries, err := f.ReadDir(-1)
	f.Close()
	if err != nil {
		return err
	}
	var subdirs []string
	for _, e := range entries {
		name := e.Name()
		rel := name
		if sub != "." {
			rel = sub + "/" + name
		}
		info, lerr := knowRoot.Lstat(filepath.FromSlash(rel))
		if lerr != nil {
			if errors.Is(lerr, fs.ErrNotExist) {
				continue
			}
			return lerr
		}
		if info.Mode()&(fs.ModeSymlink|fs.ModeIrregular) != 0 {
			if !strings.HasPrefix(name, ".") && strings.HasSuffix(name, ".md") {
				*invalid = append(*invalid, rel)
			}
			continue
		}
		if info.IsDir() {
			if strings.HasPrefix(name, ".") {
				continue
			}
			subdirs = append(subdirs, rel)
			continue
		}
		if strings.HasPrefix(name, ".") || !strings.HasSuffix(name, ".md") {
			continue
		}
		id, ok := knowledge.IDFromFile(rel)
		if !ok || !info.Mode().IsRegular() {
			*invalid = append(*invalid, rel)
			continue
		}
		*files = append(*files, File{
			ID:      id,
			Path:    filepath.Join(s.Dir, filepath.FromSlash(rel)),
			Size:    info.Size(),
			ModTime: info.ModTime(),
		})
	}
	for _, d := range subdirs {
		if err := s.walkKnowledge(knowRoot, d, files, invalid); err != nil {
			return err
		}
	}
	return nil
}

// TxnStatus inspects .rwiki/.txn strictly through a pinned *os.Root and returns
// quarantined (*.corrupt) and pending transaction directory names.
func (s *Store) TxnStatus() (corrupt, pending []string, err error) {
	projectRoot, _, relTxn, exists, err := s.openProjectRoot(false)
	if err != nil || !exists {
		return nil, nil, err
	}
	defer projectRoot.Close()
	txnRoot, tExists, err := openRealSubdir(projectRoot, relTxn)
	if err != nil || !tExists {
		return nil, nil, err
	}
	defer txnRoot.Close()
	f, err := fsx.OpenRootDirReadOnly(txnRoot, ".")
	if err != nil {
		return nil, nil, err
	}
	entries, err := f.ReadDir(-1)
	f.Close()
	if err != nil {
		return nil, nil, err
	}
	for _, e := range entries {
		name := e.Name()
		if strings.HasSuffix(name, ".corrupt") {
			corrupt = append(corrupt, name)
			continue
		}
		info, lerr := txnRoot.Lstat(name)
		if lerr == nil && info.Mode()&(fs.ModeSymlink|fs.ModeIrregular) == 0 && info.IsDir() {
			pending = append(pending, name)
		}
	}
	sort.Strings(corrupt)
	sort.Strings(pending)
	return corrupt, pending, nil
}

// Path returns the file path for id.
func (s *Store) Path(id string) string {
	return filepath.Join(s.Dir, filepath.FromSlash(knowledge.FileName(id)))
}

// Read returns the raw file for id strictly through a pinned *os.Root handle on
// .rwiki/knowledge, enforcing real-directory parents, regular-file target,
// non-blocking Unix open, os.SameFile identity verification, and MaxEntryBytes.
func (s *Store) Read(id string) ([]byte, error) {
	data, _, err := s.readState(id)
	return data, err
}

func (s *Store) readState(id string) ([]byte, fs.FileMode, error) {
	if !knowledge.ValidID(id) {
		return nil, 0, fmt.Errorf("%w: %q is not a valid id", ErrNotFound, id)
	}
	projectRoot, relKnow, _, exists, err := s.openProjectRoot(false)
	if err != nil {
		return nil, 0, err
	}
	if !exists {
		return nil, 0, fmt.Errorf("%w: %s", ErrNotFound, id)
	}
	defer projectRoot.Close()
	knowRoot, kExists, err := openRealSubdir(projectRoot, relKnow)
	if err != nil {
		return nil, 0, err
	}
	if !kExists {
		return nil, 0, fmt.Errorf("%w: %s", ErrNotFound, id)
	}
	defer knowRoot.Close()
	return readEntryStateInRoot(knowRoot, id)
}

func readEntryInRoot(knowRoot *os.Root, id string) ([]byte, error) {
	data, _, err := readEntryStateInRoot(knowRoot, id)
	return data, err
}

func readEntryStateInRoot(knowRoot *os.Root, id string) ([]byte, fs.FileMode, error) {
	data, mode, err := fsx.ReadRegularStateInRoot(knowRoot, knowledge.FileName(id), MaxEntryBytes)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, 0, fmt.Errorf("%w: %s", ErrNotFound, id)
	}
	if err != nil {
		return nil, 0, wrapUnsafe(err)
	}
	return data, mode, nil
}

// EntryState identifies a present physical entry; its zero value denotes absence.
type EntryState struct {
	Raw  [sha256.Size]byte
	Mode fs.FileMode
}

func PhysicalEntryState(data []byte, mode fs.FileMode) EntryState {
	return EntryState{Raw: sha256.Sum256(data), Mode: mode}
}

// PublishedEntryState is the physical state produced by a Store put.
func PublishedEntryState(data []byte) EntryState {
	mode := fs.FileMode(entryFileMode)
	if runtime.GOOS == "windows" {
		mode = 0o666 // Windows reports the writable DOS attribute, not Unix rwx bits.
	}
	return PhysicalEntryState(data, mode)
}

// CurrentEntryState returns the physical state used by the before/after check.
func (s *Store) CurrentEntryState(id string) (EntryState, error) {
	data, mode, err := s.readState(id)
	if errors.Is(err, ErrNotFound) {
		return EntryState{}, nil
	}
	if err != nil {
		return EntryState{}, err
	}
	return PhysicalEntryState(data, mode), nil
}

// Load parses the entry for id.
func (s *Store) Load(id string) (*knowledge.Entry, error) {
	data, err := s.Read(id)
	if err != nil {
		return nil, err
	}
	e, err := knowledge.Parse(data)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", id, err)
	}
	return e, nil
}

// Exists reports whether id has a file inside .rwiki/knowledge (of any kind:
// a link named like the entry exists, and Read reports it as unsafe).
func (s *Store) Exists(id string) bool {
	if !knowledge.ValidID(id) {
		return false
	}
	projectRoot, relKnow, _, exists, err := s.openProjectRoot(false)
	if err != nil || !exists {
		return false
	}
	defer projectRoot.Close()
	knowRoot, kExists, err := openRealSubdir(projectRoot, relKnow)
	if err != nil || !kExists {
		return false
	}
	defer knowRoot.Close()
	rel := knowledge.FileName(id)
	parent := path.Dir(rel)
	if parent != "." {
		if err := checkDirChainInRoot(knowRoot, parent); err != nil {
			return false
		}
	}
	_, err = knowRoot.Lstat(filepath.FromSlash(rel))
	return err == nil
}

// Change is one publication item: Data nil deletes ID.
type Change struct {
	ID   string
	Data []byte
	// Check makes the change conditional: when set, the current file must
	// have this revision (see Revision; "" means it must not exist) or the
	// whole publication fails with ErrConflict. It is evaluated under the
	// publication lock, so concurrent writers cannot interleave.
	Check *string
}

// ErrConflict reports a conditional change whose entry changed meanwhile.
var ErrConflict = errors.New("entry changed since it was read")

// Revision identifies the content of an entry file ("" when absent).
func Revision(data []byte) string {
	if data == nil {
		return ""
	}
	return fsx.HashBytes(data)
}

// CurrentRevision returns the revision of id as stored now: "" when absent,
// "unreadable" when something exists that cannot be read as an entry (so a
// change conditioned on absence fails).
func (s *Store) CurrentRevision(id string) string {
	data, err := s.Read(id)
	if errors.Is(err, ErrNotFound) {
		return ""
	}
	if err != nil {
		return "unreadable"
	}
	return Revision(data)
}

func currentRevisionInRoot(projectRoot *os.Root, relKnow, id string) string {
	knowRoot, exists, err := openRealSubdir(projectRoot, relKnow)
	if err != nil {
		return "unreadable"
	}
	if !exists {
		return ""
	}
	defer knowRoot.Close()
	data, err := readEntryInRoot(knowRoot, id)
	if errors.Is(err, ErrNotFound) {
		return ""
	}
	if err != nil {
		return "unreadable"
	}
	return Revision(data)
}

type manifest struct {
	Created time.Time `json:"created"`
	Puts    []string  `json:"puts"`
	Deletes []string  `json:"deletes"`
}

// Publish applies changes atomically strictly inside a pinned .rwiki *os.Root
// handle and returns the publication id.
func (s *Store) Publish(changes []Change) (string, error) {
	if len(changes) == 0 {
		return "", nil
	}
	seen := map[string]bool{}
	for _, c := range changes {
		if !knowledge.ValidID(c.ID) {
			return "", fmt.Errorf("invalid id %q", c.ID)
		}
		if seen[c.ID] {
			return "", fmt.Errorf("duplicate id %q in one publication", c.ID)
		}
		seen[c.ID] = true
		if len(c.Data) > MaxEntryBytes {
			return "", fmt.Errorf("%w: entry %s is %d bytes (limit %d)", fsx.ErrTooLarge, c.ID, len(c.Data), MaxEntryBytes)
		}
	}
	for _, c := range changes {
		for parent := path.Dir(knowledge.FileName(c.ID)); parent != "."; parent = path.Dir(parent) {
			if ancestor, ok := strings.CutSuffix(parent, ".md"); ok && seen[ancestor] {
				return "", fmt.Errorf("%w: entry %s conflicts with parent entry %s", ErrUnsafe, c.ID, ancestor)
			}
		}
	}
	projectRoot, relKnow, relTxn, _, err := s.openProjectRoot(true)
	if err != nil {
		return "", err
	}
	defer projectRoot.Close()

	txnRoot, err := fsx.EnsureRealDir(projectRoot, relTxn, 0o755)
	if err != nil {
		return "", wrapUnsafe(err)
	}
	defer txnRoot.Close()

	unlock, err := s.lockInRoot(txnRoot)
	if err != nil {
		return "", err
	}
	defer unlock()

	if err := s.recoverInRoot(projectRoot, txnRoot, relKnow, relTxn); err != nil {
		return "", err
	}
	for _, c := range changes {
		if c.Check != nil && currentRevisionInRoot(projectRoot, relKnow, c.ID) != *c.Check {
			return "", fmt.Errorf("%w: %s", ErrConflict, c.ID)
		}
	}

	// Encode and bound the complete manifest before creating a transaction.
	m := manifest{Created: time.Now().UTC()}
	for i, c := range changes {
		if c.Data == nil {
			m.Deletes = append(m.Deletes, c.ID)
		} else {
			m.Puts = append(m.Puts, strconv.Itoa(i)+" "+c.ID)
		}
	}
	data, err := json.Marshal(m)
	if err != nil {
		return "", err
	}
	if len(data) > maxManifestBytes {
		return "", fmt.Errorf("%w: manifest is %d bytes (limit %d)", fsx.ErrTooLarge, len(data), maxManifestBytes)
	}

	id := newTxnID()
	itemRoot, err := fsx.EnsureRealDir(txnRoot, id, 0o755)
	if err != nil {
		return "", wrapUnsafe(err)
	}
	newRoot, err := fsx.EnsureRealDir(itemRoot, "new", 0o755)
	if err != nil {
		itemRoot.Close()
		_ = txnRoot.RemoveAll(id)
		return "", wrapUnsafe(err)
	}
	// Until the manifest is installed, recovery will discard the staging dir.
	for i, c := range changes {
		if c.Data == nil {
			continue
		}
		if err := atomicfs.WriteFileInRoot(newRoot, strconv.Itoa(i), c.Data, entryFileMode); err != nil {
			newRoot.Close()
			itemRoot.Close()
			_ = txnRoot.RemoveAll(id)
			return "", err
		}
	}
	newRoot.Close()
	if err := checkManifestInRoot(projectRoot, relKnow, itemRoot, &m); err != nil {
		itemRoot.Close()
		_ = txnRoot.RemoveAll(id)
		return "", err
	}
	// Complete the entire backup set before committing any knowledge mutation.
	// If this fails, leave the original entries intact and cancel this transaction.
	if err := s.prepareBackups(projectRoot, relKnow, itemRoot, id, &m); err != nil {
		s.discardPreparedBackups(id)
		itemRoot.Close()
		_ = txnRoot.RemoveAll(id)
		return "", err
	}
	if err := atomicfs.WriteFileInRoot(itemRoot, "manifest.json", data, 0o644); err != nil {
		s.discardPreparedBackups(id)
		itemRoot.Close()
		_ = txnRoot.RemoveAll(id)
		return "", err
	}
	itemRoot.Close()
	if err := s.applyInRoot(projectRoot, txnRoot, relKnow, relTxn, id, &m); err != nil {
		return "", fmt.Errorf("publication %s interrupted (pending recovery): %w", id, err)
	}
	return id, nil
}

// Recover completes or discards interrupted publications strictly through
// pinned *os.Root handles.
func (s *Store) Recover() error {
	projectRoot, relKnow, relTxn, exists, err := s.openProjectRoot(false)
	if err != nil || !exists {
		return err
	}
	defer projectRoot.Close()
	txnRoot, tExists, err := openRealSubdir(projectRoot, relTxn)
	if err != nil || !tExists {
		return err
	}
	defer txnRoot.Close()
	unlock, err := s.lockInRoot(txnRoot)
	if err != nil {
		return err
	}
	defer unlock()
	return s.recoverInRoot(projectRoot, txnRoot, relKnow, relTxn)
}

func (s *Store) recoverInRoot(projectRoot, txnRoot *os.Root, relKnow, relTxn string) error {
	f, err := fsx.OpenRootDirReadOnly(txnRoot, ".")
	if err != nil {
		return err
	}
	entries, err := f.ReadDir(-1)
	f.Close()
	if err != nil {
		return err
	}
	for _, e := range entries {
		name := e.Name()
		if name == "lock" || strings.HasSuffix(name, ".corrupt") {
			continue
		}
		info, lerr := txnRoot.Lstat(name)
		if lerr != nil || info.Mode()&(fs.ModeSymlink|fs.ModeIrregular) != 0 || !info.IsDir() {
			continue
		}
		itemRoot, exists, oerr := openRealSubdir(txnRoot, name)
		if oerr != nil || !exists {
			continue
		}
		_, merr := itemRoot.Lstat("manifest.json")
		if errors.Is(merr, fs.ErrNotExist) {
			// Never committed: close handle first (required on Windows) and
			// discard strictly inside txnRoot.
			itemRoot.Close()
			if err := txnRoot.RemoveAll(name); err != nil {
				return err
			}
			continue
		}
		var m manifest
		var parseErr error
		if merr != nil {
			parseErr = merr
		} else {
			data, rerr := fsx.ReadRegularInRoot(itemRoot, "manifest.json", maxManifestBytes)
			if rerr != nil {
				parseErr = rerr
			} else if uerr := json.Unmarshal(data, &m); uerr != nil {
				parseErr = uerr
			} else {
				parseErr = checkManifestInRoot(projectRoot, relKnow, itemRoot, &m)
				if parseErr == nil {
					// Also support manifests committed before backup preparation moved
					// ahead of the commit point. Never discard pending work on I/O errors.
					if err := s.prepareBackups(projectRoot, relKnow, itemRoot, name, &m); errors.Is(err, fsx.ErrTooLarge) {
						// A legacy writer could commit a transaction that cannot take
						// the required backup. Preserve it for inspection, not replay.
						parseErr = err
					} else if err != nil {
						itemRoot.Close()
						return fmt.Errorf("prepare publication %s backups: %w", name, err)
					}
				}
			}
		}
		itemRoot.Close()
		if parseErr != nil {
			// Written atomically by RepoWiki, so this is storage damage or a
			// planted transaction, or a legacy batch with an unbackable target.
			// Preserve its remaining changes without applying them.
			if rerr := txnRoot.Rename(name, name+".corrupt"); rerr != nil {
				return fmt.Errorf("corrupt publication manifest %s: %w", name, rerr)
			}
			atomicfs.SyncRoot(txnRoot)
			continue
		}
		if err := s.applyInRoot(projectRoot, txnRoot, relKnow, relTxn, name, &m); err != nil {
			return err
		}
	}
	return nil
}

// checkManifestInRoot validates an untrusted manifest strictly inside itemRoot
// and projectRoot: each put must name a regular file new/<n> (n decimal) and a
// valid id, each delete a valid id, and no id may lead through a linked dir.
func checkManifestInRoot(projectRoot *os.Root, relKnow string, itemRoot *os.Root, m *manifest) error {
	var newRoot *os.Root
	if info, err := itemRoot.Lstat("new"); err == nil {
		if info.Mode()&(fs.ModeSymlink|fs.ModeIrregular) != 0 || !info.IsDir() {
			return errors.New("new is not a directory")
		}
		nr, exists, oerr := openRealSubdir(itemRoot, "new")
		if oerr != nil {
			return oerr
		}
		if exists {
			newRoot = nr
			defer newRoot.Close()
		}
	} else if !errors.Is(err, fs.ErrNotExist) {
		return err
	}

	knowRoot, kExists, err := openRealSubdir(projectRoot, relKnow)
	if err != nil {
		return err
	}
	if kExists {
		defer knowRoot.Close()
	}

	seenIDs := make(map[string]bool)
	seenFiles := make(map[string]bool)
	for _, p := range m.Puts {
		n, eid, ok := strings.Cut(p, " ")
		if i, err := strconv.Atoi(n); !ok || err != nil || i < 0 || strconv.Itoa(i) != n {
			return fmt.Errorf("invalid put %q", p)
		}
		if !knowledge.ValidID(eid) {
			return fmt.Errorf("invalid id %q", eid)
		}
		if seenIDs[eid] || seenFiles[n] {
			return fmt.Errorf("duplicate put %q", p)
		}
		seenIDs[eid], seenFiles[n] = true, true
		if newRoot != nil {
			if _, err := fsx.ReadRegularInRoot(newRoot, n, MaxEntryBytes); err != nil && !errors.Is(err, fs.ErrNotExist) {
				return err
			}
		}
		if kExists {
			if err := checkPublishTarget(knowRoot, eid); err != nil {
				return err
			}
		}
	}
	for _, eid := range m.Deletes {
		if !knowledge.ValidID(eid) {
			return fmt.Errorf("invalid id %q", eid)
		}
		if seenIDs[eid] {
			return fmt.Errorf("duplicate change %q", eid)
		}
		seenIDs[eid] = true
		if kExists {
			if err := checkPublishTarget(knowRoot, eid); err != nil {
				return err
			}
		}
	}
	return nil
}

// Discard only this writer's uncommitted backup set. Recovery does not
// delete backups based on transaction directory names supplied by a repo.
func (s *Store) discardPreparedBackups(id string) {
	if s.BackupDir == "" {
		return
	}
	root, exists, err := fsx.OpenRealDir(s.BackupDir)
	if err == nil && exists {
		defer root.Close()
		_ = root.RemoveAll(id)
	}
}

func checkPublishTarget(root *os.Root, id string) error {
	rel := knowledge.FileName(id)
	if err := checkDirChainInRoot(root, path.Dir(rel)); err != nil {
		return err
	}
	info, err := root.Lstat(filepath.FromSlash(rel))
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	if !info.Mode().IsRegular() && info.Mode()&fs.ModeSymlink == 0 {
		return fmt.Errorf("%w: target %s is not a regular file or leaf link", ErrUnsafe, rel)
	}
	return nil
}

func (s *Store) prepareBackups(projectRoot *os.Root, relKnow string, itemRoot *os.Root, id string, m *manifest) error {
	if s.BackupDir == "" {
		return nil
	}
	knowRoot, exists, err := openRealSubdir(projectRoot, relKnow)
	if err != nil || !exists {
		return err
	}
	defer knowRoot.Close()
	for _, p := range m.Puts {
		n, eid, _ := strings.Cut(p, " ")
		if _, err := itemRoot.Lstat(filepath.Join("new", n)); errors.Is(err, fs.ErrNotExist) {
			continue // already applied during a previous attempt
		} else if err != nil {
			return err
		}
		if err := s.backupRegularInRoot(knowRoot, id, knowledge.FileName(eid)); err != nil {
			return err
		}
	}
	for _, eid := range m.Deletes {
		if err := s.backupRegularInRoot(knowRoot, id, knowledge.FileName(eid)); err != nil {
			return err
		}
	}
	return nil
}

// applyInRoot applies a validated manifest idempotently strictly through pinned
// *os.Root handles on .rwiki, knowledge/, and .txn/.
func (s *Store) applyInRoot(projectRoot, txnRoot *os.Root, relKnow, relTxn, id string, m *manifest) error {
	knowRoot, err := fsx.EnsureRealDir(projectRoot, relKnow, 0o755)
	if err != nil {
		return wrapUnsafe(err)
	}
	defer knowRoot.Close()

	itemRoot, exists, err := openRealSubdir(txnRoot, id)
	if err != nil {
		return err
	}
	if !exists {
		return nil
	}
	newRoot, newExists, err := openRealSubdir(itemRoot, "new")
	if err != nil {
		itemRoot.Close()
		return err
	}

	closeTxnHandles := func() {
		if newRoot != nil {
			newRoot.Close()
			newRoot = nil
		}
		if itemRoot != nil {
			itemRoot.Close()
			itemRoot = nil
		}
	}
	defer closeTxnHandles()

	for _, p := range m.Puts {
		n, eid, _ := strings.Cut(p, " ")
		if !newExists || newRoot == nil {
			continue
		}
		srcInfo, lerr := newRoot.Lstat(n)
		if errors.Is(lerr, fs.ErrNotExist) {
			continue // already renamed into place
		}
		if lerr != nil {
			return lerr
		}
		if srcInfo.Mode()&(fs.ModeSymlink|fs.ModeIrregular) != 0 || !srcInfo.Mode().IsRegular() {
			return fmt.Errorf("%w: new/%s is not a regular file", ErrUnsafe, n)
		}
		relFile := knowledge.FileName(eid)
		parent := path.Dir(relFile)
		parentRoot, closeParent, err := ensureDirChainInRoot(knowRoot, parent)
		if err != nil {
			return err
		}
		// Re-verify parent chain immediately before confined rename inside projectRoot.
		if err := checkDirChainInRoot(knowRoot, parent); err != nil {
			if closeParent {
				parentRoot.Close()
			}
			return err
		}
		srcRel := filepath.FromSlash(path.Join(relTxn, id, "new", n))
		dstRel := filepath.FromSlash(path.Join(relKnow, relFile))
		// Rename inside projectRoot replaces a leaf link itself, never its target.
		if err := projectRoot.Rename(srcRel, dstRel); err != nil {
			if closeParent {
				parentRoot.Close()
			}
			return err
		}
		atomicfs.SyncRoot(parentRoot)
		if closeParent {
			parentRoot.Close()
		}
	}

	for _, eid := range m.Deletes {
		relFile := knowledge.FileName(eid)
		parent := path.Dir(relFile)
		parentRoot, closeParent, err := openDirChainInRoot(knowRoot, parent)
		if err != nil {
			return err
		}
		if parentRoot == nil {
			continue
		}
		remErr := parentRoot.Remove(path.Base(relFile))
		if remErr == nil {
			atomicfs.SyncRoot(parentRoot)
		}
		if closeParent {
			parentRoot.Close()
		}
		if remErr != nil && !errors.Is(remErr, fs.ErrNotExist) {
			return remErr
		}
		pruneEmptyDirsInRoot(knowRoot, parent)
	}

	// Close handles inside txn/<id> before removing the transaction directory
	// (required on Windows).
	closeTxnHandles()
	if err := txnRoot.RemoveAll(id); err != nil {
		return err
	}
	atomicfs.SyncRoot(txnRoot)
	if s.BackupDir != "" {
		s.pruneBackups()
	}
	return nil
}

func pruneEmptyDirsInRoot(knowRoot *os.Root, relDir string) {
	for relDir != "" && relDir != "." {
		if err := knowRoot.Remove(filepath.FromSlash(relDir)); err != nil {
			return
		}
		relDir = path.Dir(relDir)
	}
}

func (s *Store) backupRegularInRoot(knowRoot *os.Root, pubID, relFile string) error {
	data, err := fsx.ReadRegularInRoot(knowRoot, relFile, MaxEntryBytes)
	if errors.Is(err, fs.ErrNotExist) || errors.Is(err, fsx.ErrUnsafePath) {
		// Missing or non-regular/linked targets are never followed for backup.
		return nil
	}
	if err != nil {
		return err
	}
	if _, statErr := os.Lstat(s.BackupDir); errors.Is(statErr, fs.ErrNotExist) {
		if mkErr := os.MkdirAll(s.BackupDir, 0o755); mkErr != nil {
			return mkErr
		}
	}
	backupRoot, exists, err := fsx.OpenRealDir(s.BackupDir)
	if err != nil {
		return wrapUnsafe(err)
	}
	if !exists {
		return fmt.Errorf("backup directory disappeared: %w", fs.ErrNotExist)
	}
	defer backupRoot.Close()

	pubRoot, err := fsx.EnsureRealDir(backupRoot, pubID, 0o755)
	if err != nil {
		return wrapUnsafe(err)
	}
	defer pubRoot.Close()

	parent := path.Dir(relFile)
	targetRoot, closeTarget, err := ensureDirChainInRoot(pubRoot, parent)
	if err != nil {
		return err
	}
	if closeTarget {
		defer targetRoot.Close()
	}
	base := path.Base(relFile)
	if _, err := fsx.ReadRegularInRoot(targetRoot, base, MaxEntryBytes); err == nil {
		return nil // first valid backup of this publication wins (idempotent replay)
	} else if !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	return atomicfs.WriteFileInRoot(targetRoot, base, data, 0o644)
}

func (s *Store) pruneBackups() {
	keep := s.KeepBackups
	if keep <= 0 {
		keep = 20
	}
	backupRoot, exists, err := fsx.OpenRealDir(s.BackupDir)
	if err != nil || !exists {
		return
	}
	defer backupRoot.Close()
	f, err := fsx.OpenRootDirReadOnly(backupRoot, ".")
	if err != nil {
		return
	}
	entries, err := f.ReadDir(-1)
	f.Close()
	if err != nil || len(entries) <= keep {
		return
	}
	sort.Slice(entries, func(i, j int) bool { return entries[i].Name() < entries[j].Name() })
	// Ids start with a sortable timestamp.
	for _, e := range entries[:len(entries)-keep] {
		_ = backupRoot.RemoveAll(e.Name())
	}
}

// Backups lists publication ids that have a backup, newest first.
func (s *Store) Backups() []string {
	if s.BackupDir == "" {
		return nil
	}
	backupRoot, exists, err := fsx.OpenRealDir(s.BackupDir)
	if err != nil || !exists {
		return nil
	}
	defer backupRoot.Close()
	f, err := fsx.OpenRootDirReadOnly(backupRoot, ".")
	if err != nil {
		return nil
	}
	entries, err := f.ReadDir(-1)
	f.Close()
	if err != nil {
		return nil
	}
	sort.Slice(entries, func(i, j int) bool { return entries[i].Name() < entries[j].Name() })
	var out []string
	for i := len(entries) - 1; i >= 0; i-- {
		if entries[i].IsDir() {
			out = append(out, entries[i].Name())
		}
	}
	return out
}

// lockInRoot takes the publication lock strictly inside the pinned .txn root.
func (s *Store) lockInRoot(txnRoot *os.Root) (func(), error) {
	timeout := s.LockTimeout
	if timeout <= 0 {
		timeout = 10 * time.Second
	}
	l, err := flock.AcquireInRoot(txnRoot, "lock", timeout)
	if errors.Is(err, flock.ErrTimeout) {
		return nil, ErrBusy
	}
	if err != nil {
		return nil, err
	}
	return func() { l.Unlock() }, nil
}

func newTxnID() string {
	var b [4]byte
	_, _ = rand.Read(b[:])
	return time.Now().UTC().Format("20060102T150405.000000000Z") + "-" + hex.EncodeToString(b[:])
}
