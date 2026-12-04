package store

import (
	"encoding/json"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/edynasty/RepoWiki/internal/flock"
)

func newStore(t *testing.T) *Store {
	t.Helper()
	return New(filepath.Join(t.TempDir(), "project"), "")
}

func publishOne(t *testing.T, s *Store, id, content string) string {
	t.Helper()
	pub, err := s.Publish([]Change{{ID: id, Data: []byte(content)}})
	if err != nil {
		t.Fatalf("Publish(%s): %v", id, err)
	}
	return pub
}

func TestPublishAndRead(t *testing.T) {
	s := newStore(t)
	if _, err := s.Publish(nil); err != nil {
		t.Fatalf("empty publish: %v", err)
	}
	pub, err := s.Publish([]Change{
		{ID: "overview", Data: []byte("first")},
		{ID: "modules/core", Data: []byte("second")},
	})
	if err != nil {
		t.Fatalf("Publish: %v", err)
	}
	if pub == "" {
		t.Error("Publish returned no id")
	}
	data, err := s.Read("modules/core")
	if err != nil || string(data) != "second" {
		t.Errorf("Read = %q, %v", data, err)
	}
	if !s.Exists("overview") || s.Exists("missing") {
		t.Errorf("Exists misbehaved")
	}
	if _, err := s.Read("Missing"); !errors.Is(err, ErrNotFound) {
		t.Errorf("Read(invalid id) error = %v, want ErrNotFound", err)
	}
	if _, err := s.Read("missing"); !errors.Is(err, ErrNotFound) {
		t.Errorf("Read(missing) error = %v, want ErrNotFound", err)
	}
	if _, err := s.Load("modules/core"); err == nil || !strings.Contains(err.Error(), "modules/core") {
		t.Errorf("Load of a non-entry error = %v, want it to name the id", err)
	}
	files, invalid, err := s.Files()
	if err != nil {
		t.Fatalf("Files: %v", err)
	}
	if len(files) != 2 || files[0].ID != "modules/core" || files[1].ID != "overview" {
		t.Errorf("Files = %+v", files)
	}
	if len(invalid) != 0 {
		t.Errorf("invalid = %v", invalid)
	}
	if s.Path("overview") != filepath.Join(s.Dir, "overview.md") {
		t.Errorf("Path = %q", s.Path("overview"))
	}
}

func TestPublishValidation(t *testing.T) {
	s := newStore(t)
	if _, err := s.Publish([]Change{{ID: "Bad", Data: []byte("x")}}); err == nil {
		t.Error("an invalid id was published")
	}
	if _, err := s.Publish([]Change{
		{ID: "modules/a", Data: []byte("x")},
		{ID: "modules/a", Data: []byte("y")},
	}); err == nil || !strings.Contains(err.Error(), "duplicate") {
		t.Errorf("duplicate id error = %v", err)
	}
	if _, err := os.Stat(filepath.Join(s.Dir, "modules", "a.md")); err == nil {
		t.Error("a rejected publication wrote a file")
	}
}

func TestDeletePrunesEmptyDirectories(t *testing.T) {
	s := newStore(t)
	publishOne(t, s, "modules/deep/core", "x")
	if _, err := os.Stat(filepath.Join(s.Dir, "modules", "deep", "core.md")); err != nil {
		t.Fatalf("file not written: %v", err)
	}
	if _, err := s.Publish([]Change{{ID: "modules/deep/core"}}); err != nil {
		t.Fatalf("delete: %v", err)
	}
	if _, err := os.Stat(filepath.Join(s.Dir, "modules", "deep", "core.md")); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("file survived the delete: %v", err)
	}
	if _, err := os.Stat(filepath.Join(s.Dir, "modules", "deep")); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("empty parent directory was not pruned: %v", err)
	}
	if _, err := os.Stat(filepath.Join(s.Dir, "modules")); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("empty grandparent directory was not pruned: %v", err)
	}
	if _, err := os.Stat(s.Dir); err != nil {
		t.Errorf("the knowledge directory itself was removed: %v", err)
	}
}

func TestFilesSkipsHiddenAndInvalid(t *testing.T) {
	s := newStore(t)
	publishOne(t, s, "overview", "x")
	if err := os.MkdirAll(filepath.Join(s.Dir, "sub"), 0o755); err != nil {
		t.Fatal(err)
	}
	write := func(rel, content string) {
		t.Helper()
		if err := os.WriteFile(filepath.Join(s.Dir, rel), []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write("sub/valid.md", "x")
	write("sub/Bad Name.md", "x")
	write("sub/notes.txt", "x")
	write(".hidden.md", "x")
	if err := os.MkdirAll(filepath.Join(s.Dir, ".hidden-dir"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(s.Dir, ".hidden-dir", "x.md"), []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	files, invalid, err := s.Files()
	if err != nil {
		t.Fatalf("Files: %v", err)
	}
	var ids []string
	for _, f := range files {
		ids = append(ids, f.ID)
	}
	if strings.Join(ids, ",") != "overview,sub/valid" {
		t.Errorf("files = %v", ids)
	}
	if len(invalid) != 1 || invalid[0] != "sub/Bad Name.md" {
		t.Errorf("invalid = %v", invalid)
	}
	missing := New(filepath.Join(t.TempDir(), "empty"), "")
	if files, invalid, err := missing.Files(); err != nil || len(files) != 0 || len(invalid) != 0 {
		t.Errorf("Files on a missing knowledge dir = %v %v %v", files, invalid, err)
	}
}

func TestCurrentRevisionAndConditions(t *testing.T) {
	s := newStore(t)
	rev := Revision([]byte("v1"))
	if Revision(nil) != "" || rev == "" {
		t.Fatalf("Revision(nil) = %q, Revision(data) = %q", Revision(nil), rev)
	}
	// Creating a new entry requires it to be absent.
	if _, err := s.Publish([]Change{{ID: "overview", Data: []byte("v1"), Check: ptr("")}}); err != nil {
		t.Fatalf("conditional create: %v", err)
	}
	if s.CurrentRevision("overview") != rev {
		t.Errorf("CurrentRevision = %q, want %q", s.CurrentRevision("overview"), rev)
	}
	// A matching revision wins.
	if _, err := s.Publish([]Change{{ID: "overview", Data: []byte("v2"), Check: ptr(rev)}}); err != nil {
		t.Fatalf("conditional update: %v", err)
	}
	// A stale revision loses.
	if _, err := s.Publish([]Change{{ID: "overview", Data: []byte("v3"), Check: ptr(rev)}}); !errors.Is(err, ErrConflict) {
		t.Errorf("stale conditional update error = %v, want ErrConflict", err)
	}
	// One conflict rejects the whole publication.
	if _, err := s.Publish([]Change{
		{ID: "overview", Data: []byte("v4"), Check: ptr("wrong")},
		{ID: "modules/new", Data: []byte("new"), Check: ptr("")},
	}); !errors.Is(err, ErrConflict) {
		t.Errorf("multi-change conflict error = %v", err)
	}
	if s.Exists("modules/new") {
		t.Error("a conflicting publication wrote part of its changes")
	}
	data, _ := s.Read("overview")
	if string(data) != "v2" {
		t.Errorf("overview = %q, want the winning v2", data)
	}
	// A create conditional on absence fails when the entry exists.
	if _, err := s.Publish([]Change{{ID: "overview", Data: []byte("v5"), Check: ptr("")}}); !errors.Is(err, ErrConflict) {
		t.Errorf("conditional create over an existing entry = %v", err)
	}
	if s.CurrentRevision("missing") != "" {
		t.Error("CurrentRevision of a missing entry is not empty")
	}
}

func ptr(s string) *string { return &s }

func TestPublishIsBusyWhenLocked(t *testing.T) {
	s := newStore(t)
	s.LockTimeout = 50 * time.Millisecond
	if err := os.MkdirAll(s.TxnDir, 0o755); err != nil {
		t.Fatal(err)
	}
	l, ok, err := flock.TryLock(filepath.Join(s.TxnDir, "lock"))
	if err != nil || !ok {
		t.Fatalf("holding the publication lock: %v %v", ok, err)
	}
	defer l.Unlock()
	if _, err := s.Publish([]Change{{ID: "overview", Data: []byte("x")}}); !errors.Is(err, ErrBusy) {
		t.Errorf("Publish while locked = %v, want ErrBusy", err)
	}
}

// writeTxn constructs an in-flight transaction the way Publish leaves it after
// writing the manifest.
func writeTxn(t *testing.T, s *Store, id string, m manifest, newFiles map[string]string) string {
	t.Helper()
	dir := filepath.Join(s.TxnDir, id)
	if err := os.MkdirAll(filepath.Join(dir, "new"), 0o755); err != nil {
		t.Fatal(err)
	}
	for name, content := range newFiles {
		if err := os.WriteFile(filepath.Join(dir, "new", name), []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	data, err := json.Marshal(m)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "manifest.json"), data, 0o644); err != nil {
		t.Fatal(err)
	}
	return dir
}

func TestRecoverCompletesCommittedPublication(t *testing.T) {
	s := newStore(t)
	// The target directory already holds an older version.
	publishOne(t, s, "modules/a", "old a")
	id := "20240101T000000.000000000Z-abcdef01"
	m := manifest{Created: time.Now().UTC(), Puts: []string{"0 modules/a", "1 modules/b"}}
	writeTxn(t, s, id, m, map[string]string{"0": "new a", "1": "new b"})

	if err := s.Recover(); err != nil {
		t.Fatalf("Recover: %v", err)
	}
	if data, _ := s.Read("modules/a"); string(data) != "new a" {
		t.Errorf("modules/a = %q, want the published version", data)
	}
	if data, _ := s.Read("modules/b"); string(data) != "new b" {
		t.Errorf("modules/b = %q", data)
	}
	if _, err := os.Stat(filepath.Join(s.TxnDir, id)); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("the transaction directory survived recovery: %v", err)
	}
}

func TestRecoverSkipsAlreadyAppliedSteps(t *testing.T) {
	s := newStore(t)
	id := "20240101T000001.000000000Z-abcdef02"
	m := manifest{Created: time.Now().UTC(), Puts: []string{"0 modules/a", "1 modules/b"}}
	dir := writeTxn(t, s, id, m, map[string]string{"0": "new a", "1": "new b"})
	// Simulate a crash after the first rename: new/0 is already in place.
	if err := os.MkdirAll(filepath.Join(s.Dir, "modules"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Rename(filepath.Join(dir, "new", "0"), filepath.Join(s.Dir, "modules", "a.md")); err != nil {
		t.Fatal(err)
	}
	if err := s.Recover(); err != nil {
		t.Fatalf("Recover: %v", err)
	}
	if data, _ := s.Read("modules/a"); string(data) != "new a" {
		t.Errorf("modules/a = %q", data)
	}
	if data, _ := s.Read("modules/b"); string(data) != "new b" {
		t.Errorf("modules/b = %q", data)
	}
	if _, err := os.Stat(dir); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("transaction directory survived: %v", err)
	}
}

func TestRecoverAppliesDeletes(t *testing.T) {
	s := newStore(t)
	publishOne(t, s, "modules/a", "old")
	id := "20240101T000002.000000000Z-abcdef03"
	m := manifest{Created: time.Now().UTC(), Deletes: []string{"modules/a"}}
	writeTxn(t, s, id, m, nil)
	if err := s.Recover(); err != nil {
		t.Fatalf("Recover: %v", err)
	}
	if _, err := os.Stat(s.Path("modules/a")); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("deleted file survived recovery: %v", err)
	}
	// Deleting a file that is already gone must not fail.
	if _, err := s.Publish([]Change{{ID: "modules/never"}}); err != nil {
		t.Errorf("deleting a missing entry: %v", err)
	}
}

func TestRecoverDiscardsUncommittedTransaction(t *testing.T) {
	s := newStore(t)
	if err := os.MkdirAll(filepath.Join(s.TxnDir, "uncommitted", "new"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(s.TxnDir, "uncommitted", "new", "0"), []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := s.Recover(); err != nil {
		t.Fatalf("Recover: %v", err)
	}
	if _, err := os.Stat(filepath.Join(s.TxnDir, "uncommitted")); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("an uncommitted transaction was not discarded: %v", err)
	}
	if files, _, err := s.Files(); err != nil || len(files) != 0 {
		t.Errorf("Files = %v, %v; an uncommitted transaction published data", files, err)
	}
}

func TestRecoverKeepsCorruptManifest(t *testing.T) {
	s := newStore(t)
	publishOne(t, s, "modules/a", "old")
	id := "20240101T000003.000000000Z-abcdef04"
	dir := filepath.Join(s.TxnDir, id)
	if err := os.MkdirAll(filepath.Join(dir, "new"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "new", "0"), []byte("new a"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "manifest.json"), []byte("not json"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := s.Recover(); err != nil {
		t.Fatalf("Recover: %v", err)
	}
	if data, _ := s.Read("modules/a"); string(data) != "old" {
		t.Errorf("a corrupt manifest was applied: %q", data)
	}
	if _, err := os.Stat(dir + ".corrupt"); err != nil {
		t.Errorf("corrupt transaction not kept for inspection: %v", err)
	}
	if _, err := os.Stat(dir); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("the original corrupt directory is still there: %v", err)
	}
	// A later recovery ignores the quarantined directory.
	if err := s.Recover(); err != nil {
		t.Errorf("second Recover: %v", err)
	}
}

func TestRecoverWithoutTransactions(t *testing.T) {
	s := newStore(t)
	if err := s.Recover(); err != nil {
		t.Errorf("Recover with no transaction dir: %v", err)
	}
}

func TestBackups(t *testing.T) {
	s := New(filepath.Join(t.TempDir(), "project"), filepath.Join(t.TempDir(), "backups"))
	s.KeepBackups = 3
	publishOne(t, s, "modules/a", "v1")
	pub, err := s.Publish([]Change{{ID: "modules/a", Data: []byte("v2")}})
	if err != nil {
		t.Fatalf("replace: %v", err)
	}
	backup, err := os.ReadFile(filepath.Join(s.BackupDir, pub, "modules", "a.md"))
	if err != nil || string(backup) != "v1" {
		t.Errorf("backup = %q, %v; want the replaced version", backup, err)
	}
	// Deleting also keeps the removed version.
	pub, err = s.Publish([]Change{{ID: "modules/a"}})
	if err != nil {
		t.Fatalf("delete: %v", err)
	}
	backup, err = os.ReadFile(filepath.Join(s.BackupDir, pub, "modules", "a.md"))
	if err != nil || string(backup) != "v2" {
		t.Errorf("delete backup = %q, %v", backup, err)
	}
	// Only KeepBackups publications are retained, newest first.
	for range 5 {
		if _, err := s.Publish([]Change{{ID: "modules/a", Data: []byte("again")}}); err != nil {
			t.Fatal(err)
		}
	}
	backups := s.Backups()
	if len(backups) != 3 {
		t.Errorf("Backups = %v, want 3", backups)
	}
	if backups[0] < backups[1] || backups[1] < backups[2] {
		t.Errorf("Backups not newest first: %v", backups)
	}
	if got := (&Store{}).Backups(); got != nil {
		t.Errorf("Backups without a backup dir = %v", got)
	}
}

// TestRecoverKeepsFirstBackup checks the replay rule: a backup written before
// a crash is the version the entry had when the publication started, and a
// later replay must not overwrite it with the partially applied content.
func TestRecoverKeepsFirstBackup(t *testing.T) {
	backups := filepath.Join(t.TempDir(), "backups")
	s := New(filepath.Join(t.TempDir(), "project"), backups)
	publishOne(t, s, "modules/a", "old")
	id := "20240101T000004.000000000Z-abcdef05"
	m := manifest{Created: time.Now().UTC(), Puts: []string{"0 modules/a"}}
	writeTxn(t, s, id, m, map[string]string{"0": "new"})
	if err := os.MkdirAll(filepath.Join(backups, id, "modules"), 0o755); err != nil {
		t.Fatal(err)
	}
	// Pretend this backup was taken before the crash.
	if err := os.WriteFile(filepath.Join(backups, id, "modules", "a.md"), []byte("sentinel"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := s.Recover(); err != nil {
		t.Fatalf("Recover: %v", err)
	}
	if data, _ := s.Read("modules/a"); string(data) != "new" {
		t.Errorf("modules/a = %q, want new", data)
	}
	got, _ := os.ReadFile(filepath.Join(backups, id, "modules", "a.md"))
	if string(got) != "sentinel" {
		t.Errorf("replay overwrote the first backup: %q", got)
	}
}

// A transaction directory comes from the repository (a clone can carry one),
// so its names are untrusted: a planted manifest must not move or delete
// files outside the knowledge directory. It is quarantined instead.
func TestRecoverRejectsPlantedManifest(t *testing.T) {
	base := t.TempDir()
	s := New(filepath.Join(base, "project"), "")
	publishOne(t, s, "modules/a", "old")
	secret := filepath.Join(base, "secret.env")
	readme := filepath.Join(base, "README.md")
	for _, f := range []string{secret, readme} {
		if err := os.WriteFile(f, []byte("keep"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	cases := map[string]manifest{
		"traversing put source": {Puts: []string{"../../../../secret.env leak"}},
		"traversing put id":     {Puts: []string{"0 ../../../escape"}},
		"traversing delete":     {Deletes: []string{"../../README"}},
		"non-numeric put":       {Puts: []string{"x modules/a"}},
	}
	n := 0
	for name, m := range cases {
		n++
		dir := filepath.Join(s.TxnDir, "20240101T000000.000000000Z-0000000"+string(rune('0'+n)))
		if err := os.MkdirAll(filepath.Join(dir, "new"), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, "new", "0"), []byte("planted"), 0o644); err != nil {
			t.Fatal(err)
		}
		data, _ := json.Marshal(m)
		if err := os.WriteFile(filepath.Join(dir, "manifest.json"), data, 0o644); err != nil {
			t.Fatal(err)
		}
		if err := s.Recover(); err != nil {
			t.Fatalf("%s: Recover: %v", name, err)
		}
		if _, err := os.Stat(dir + ".corrupt"); err != nil {
			t.Errorf("%s: planted transaction not quarantined: %v", name, err)
		}
	}
	for _, f := range []string{secret, readme} {
		if data, err := os.ReadFile(f); err != nil || string(data) != "keep" {
			t.Errorf("%s was touched: %q, %v", f, data, err)
		}
	}
	if _, err := os.Stat(filepath.Join(base, "escape.md")); err == nil {
		t.Error("a planted put wrote outside the knowledge directory")
	}
	if data, _ := s.Read("modules/a"); string(data) != "old" {
		t.Errorf("modules/a = %q", data)
	}
}

// Links inside the knowledge directory are never followed: an entry file
// that links to a secret is not read, and a publication does not write
// through a linked directory.
func TestStoreRefusesLinks(t *testing.T) {
	base := t.TempDir()
	s := New(filepath.Join(base, "project"), "")
	publishOne(t, s, "overview", "ok")
	secret := filepath.Join(base, "secret.env")
	if err := os.WriteFile(secret, []byte("TOKEN=x"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(secret, filepath.Join(s.Dir, "notes.md")); err != nil {
		t.Skipf("symlinks unavailable: %v", err)
	}
	if data, err := s.Read("notes"); !errors.Is(err, ErrUnsafe) {
		t.Errorf("Read(notes) = %q, %v; want ErrUnsafe", data, err)
	}
	files, invalid, err := s.Files()
	if err != nil || len(files) != 1 || len(invalid) != 1 || invalid[0] != "notes.md" {
		t.Errorf("Files = %v, invalid %v, %v", files, invalid, err)
	}
	absent := ""
	if _, err := s.Publish([]Change{{ID: "notes", Data: []byte("x"), Check: &absent}}); !errors.Is(err, ErrConflict) {
		t.Errorf("a create over a linked entry: %v, want ErrConflict", err)
	}
	if data, _ := os.ReadFile(secret); string(data) != "TOKEN=x" {
		t.Errorf("secret changed: %q", data)
	}

	outside := filepath.Join(base, "outside")
	if err := os.MkdirAll(outside, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(outside, filepath.Join(s.Dir, "modules")); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Publish([]Change{{ID: "modules/a", Data: []byte("x")}}); !errors.Is(err, ErrUnsafe) {
		t.Errorf("publish through a linked directory: %v, want ErrUnsafe", err)
	}
	if entries, _ := os.ReadDir(outside); len(entries) != 0 {
		t.Errorf("published outside the knowledge directory: %v", entries)
	}

	// A linked knowledge directory is refused as a whole.
	s2 := New(filepath.Join(base, "project2"), "")
	if err := os.MkdirAll(filepath.Dir(s2.Dir), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(outside, s2.Dir); err != nil {
		t.Fatal(err)
	}
	if _, _, err := s2.Files(); !errors.Is(err, ErrUnsafe) {
		t.Errorf("Files with a linked knowledge directory: %v", err)
	}
	if _, err := s2.Publish([]Change{{ID: "x", Data: []byte("x")}}); !errors.Is(err, ErrUnsafe) {
		t.Errorf("Publish with a linked knowledge directory: %v", err)
	}
}
