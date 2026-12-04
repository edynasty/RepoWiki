package store

import (
	"bytes"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"
)

const (
	childDirEnv     = "RWIKI_STORE_CHILD_DIR"
	childIDEnv      = "RWIKI_STORE_CHILD_ID"
	childBatchesEnv = "RWIKI_STORE_CHILD_BATCHES"
)

func TestMain(m *testing.M) {
	if dir := os.Getenv(childDirEnv); dir != "" {
		os.Exit(storeChild(dir, os.Getenv(childIDEnv), os.Getenv(childBatchesEnv)))
	}
	os.Exit(m.Run())
}

func childContent(id string, batch, k int) string {
	return fmt.Sprintf("child=%s batch=%02d file=%d\n", id, batch, k) + strings.Repeat(id+"/", 120)
}

func childShared(id string, batch int) string {
	return fmt.Sprintf("shared by child=%s batch=%02d\n", id, batch) + strings.Repeat(id+"/", 120)
}

func storeChild(dir, id, batchesArg string) int {
	batches, err := strconv.Atoi(batchesArg)
	if err != nil || batches <= 0 {
		batches = 8
	}
	s := New(dir, "")
	for j := range batches {
		changes := make([]Change, 0, 4)
		for k := range 3 {
			changes = append(changes, Change{
				ID:   fmt.Sprintf("child%s/batch%02d/file%d", id, j, k),
				Data: []byte(childContent(id, j, k)),
			})
		}
		changes = append(changes, Change{ID: "site/latest", Data: []byte(childShared(id, j))})
		if _, err := s.Publish(changes); err != nil {
			fmt.Fprintf(os.Stderr, "publish %s/%d: %v\n", id, j, err)
			return 5
		}
	}
	return 0
}

func TestConcurrentPublishersAcrossProcesses(t *testing.T) {
	const children, batches = 3, 5
	base := t.TempDir()
	stateDir := filepath.Join(base, "state")
	s := New(stateDir, "")

	allowed := map[string]map[string]bool{"site/latest": {}}
	for i := range children {
		id := strconv.Itoa(i + 1)
		for j := range batches {
			allowed["site/latest"][childShared(id, j)] = true
			for k := range 3 {
				allowed[fmt.Sprintf("child%s/batch%02d/file%d", id, j, k)] = map[string]bool{childContent(id, j, k): true}
			}
		}
	}

	sleepDone := make(chan struct{})
	var readerWG sync.WaitGroup
	readerWG.Add(1)
	go func() {
		defer readerWG.Done()
		for {
			select {
			case <-sleepDone:
				return
			default:
			}
			// Yield to the publishers instead of walking in a tight loop.
			time.Sleep(200 * time.Microsecond)
			_ = filepath.WalkDir(s.Dir, func(p string, d fs.DirEntry, err error) error {
				if err != nil || d.IsDir() {
					return nil
				}
				rel, err := filepath.Rel(s.Dir, p)
				if err != nil {
					return nil
				}
				id := strings.TrimSuffix(filepath.ToSlash(rel), ".md")
				ok, known := allowed[id]
				if !known {
					t.Errorf("reader saw an unexpected file %q", id)
					return nil
				}
				data, err := os.ReadFile(p)
				if err != nil {
					return nil // the file may have been created between listing and reading
				}
				if !ok[string(data)] {
					t.Errorf("reader saw %d bytes of non-final content in %q: %q", len(data), id, data)
				}
				return nil
			})
		}
	}()

	self, err := os.Executable()
	if err != nil {
		t.Skipf("cannot locate the test binary: %v", err)
	}
	type child struct {
		cmd    *exec.Cmd
		stderr bytes.Buffer
	}
	cs := make([]*child, 0, children)
	for i := range children {
		c := &child{cmd: exec.Command(self)}
		c.cmd.Env = append(os.Environ(),
			childDirEnv+"="+stateDir,
			childIDEnv+"="+strconv.Itoa(i+1),
			childBatchesEnv+"="+strconv.Itoa(batches),
		)
		c.cmd.Stderr = &c.stderr
		if err := c.cmd.Start(); err != nil {
			t.Fatalf("starting child %d: %v", i+1, err)
		}
		cs = append(cs, c)
	}
	for i := range cs {
		if err := cs[i].cmd.Wait(); err != nil {
			t.Fatalf("child %d failed: %v\n%s", i+1, err, cs[i].stderr.String())
		}
		if cs[i].stderr.Len() != 0 {
			t.Fatalf("child %d reported: %s", i+1, cs[i].stderr.String())
		}
	}
	close(sleepDone)
	readerWG.Wait()

	files, invalid, err := s.Files()
	if err != nil {
		t.Fatalf("Files: %v", err)
	}
	wantFiles := children*batches*3 + 1
	if len(files) != wantFiles {
		t.Errorf("Files = %d, want %d (invalid %v)", len(files), wantFiles, invalid)
	}
	if len(invalid) != 0 {
		t.Errorf("invalid entry files: %v", invalid)
	}
	seen := map[string]bool{}
	for _, f := range files {
		seen[f.ID] = true
	}
	for i := range children {
		id := strconv.Itoa(i + 1)
		for j := range batches {
			// A publication is all-or-nothing: all three files must exist
			// together for a committed batch.
			for k := range 3 {
				eid := fmt.Sprintf("child%s/batch%02d/file%d", id, j, k)
				if !seen[eid] {
					t.Errorf("lost file %q", eid)
					continue
				}
				data, err := s.Read(eid)
				if err != nil {
					t.Errorf("Read(%q): %v", eid, err)
					continue
				}
				if string(data) != childContent(id, j, k) {
					t.Errorf("%q holds torn content: %q", eid, data)
				}
			}
		}
	}
	shared, err := s.Read("site/latest")
	if err != nil {
		t.Fatalf("reading shared entry: %v", err)
	}
	if !allowed["site/latest"][string(shared)] {
		t.Errorf("shared entry holds incomplete content: %q", shared)
	}
	// Every publisher cleaned up its transaction directory.
	entries, err := os.ReadDir(s.TxnDir)
	if err != nil && !os.IsNotExist(err) {
		t.Fatalf("reading txn dir: %v", err)
	}
	for _, e := range entries {
		if e.IsDir() {
			t.Errorf("leftover transaction directory %q", e.Name())
		}
	}
	if err := filepath.WalkDir(s.Dir, func(p string, d fs.DirEntry, err error) error {
		if err == nil && !d.IsDir() && strings.HasPrefix(d.Name(), ".tmp-") {
			t.Errorf("leftover temporary file %q", p)
		}
		return nil
	}); err != nil {
		t.Fatalf("walking knowledge dir: %v", err)
	}
}

func TestConcurrentPublishInProcess(t *testing.T) {
	s := newStore(t)
	const n = 8
	errCh := make(chan error, n)
	var wg sync.WaitGroup
	for i := range n {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			_, err := s.Publish([]Change{
				{ID: fmt.Sprintf("concurrent/%02d/a", i), Data: []byte("a")},
				{ID: fmt.Sprintf("concurrent/%02d/b", i), Data: []byte("b")},
			})
			errCh <- err
		}(i)
	}
	wg.Wait()
	close(errCh)
	for err := range errCh {
		if err != nil {
			t.Errorf("concurrent publish: %v", err)
		}
	}
	files, _, err := s.Files()
	if err != nil {
		t.Fatalf("Files: %v", err)
	}
	if len(files) != 2*n {
		t.Errorf("Files = %d, want %d", len(files), 2*n)
	}
	for i := range n {
		for _, suffix := range []string{"a", "b"} {
			id := fmt.Sprintf("concurrent/%02d/%s", i, suffix)
			if data, err := s.Read(id); err != nil || string(data) != suffix {
				t.Errorf("%q = %q, %v", id, data, err)
			}
		}
	}
}
