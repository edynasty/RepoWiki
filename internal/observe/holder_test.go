package observe

import (
	"fmt"
	"strings"
	"testing"

	"github.com/edynasty/RepoWiki/internal/flock"
)

func TestMalformedLockedHolderCannotBindRun(t *testing.T) {
	const id = "20261203T010203Z-holder"
	for _, op := range []string{"generate", "update", "auto-update"} {
		t.Run(op, func(t *testing.T) {
			st := NewStore(t.TempDir())
			events, err := st.InitRun(RunMeta{RunID: id, Operation: op})
			if err != nil {
				t.Fatal(err)
			}
			if err := events.Close(); err != nil {
				t.Fatal(err)
			}
			state, err := st.OpenState(false)
			if err != nil {
				t.Fatal(err)
			}
			defer state.Close()
			lock, ok, err := flock.TryLockInRoot(state, "run.lock")
			if err != nil || !ok {
				t.Fatalf("acquire fixture OS lock: %t, %v", ok, err)
			}
			defer lock.Unlock()
			valid := fmt.Sprintf("pid 4242 run %s %s started 2026-12-03T01:02:03Z\n", id, op)
			for _, tc := range []struct{ name, text string }{
				{"valid", valid},
				{"empty", strings.Replace(valid, "4242", "", 1)},
				{"non-decimal", strings.Replace(valid, "4242", "4x42", 1)},
				{"non-ascii", strings.Replace(valid, "4242", "４２４２", 1)},
				{"positive-sign", strings.Replace(valid, "4242", "+1", 1)},
				{"negative", strings.Replace(valid, "4242", "-1", 1)},
				{"zero", strings.Replace(valid, "4242", "0", 1)},
				{"padding-zero", strings.Replace(valid, "4242", "04242", 1)},
				{"leading-space", strings.Replace(valid, "4242", " 4242", 1)},
				{"trailing-space", strings.Replace(valid, "4242", "4242 ", 1)},
				{"tab", strings.Replace(valid, " 4242", "\t4242", 1)},
				{"overflow", strings.Replace(valid, "4242", strings.Repeat("9", 32), 1)},
				{"unknown-operation", strings.Replace(valid, " "+op+" ", " bogus ", 1)},
				{"invalid-run-id", strings.Replace(valid, id, "../"+id, 1)},
				{"invalid-time", strings.Replace(valid, "2026-12-03T01:02:03Z", "yesterday", 1)},
				{"truncated", strings.TrimSuffix(valid, "Z\n")},
				{"missing-newline", strings.TrimSuffix(valid, "\n")},
				{"extra-fields", strings.TrimSuffix(valid, "\n") + " extra\n"},
				{"oversized", valid + strings.Repeat(" ", 256)},
			} {
				t.Run(tc.name, func(t *testing.T) {
					f := lock.File()
					if err := f.Truncate(0); err != nil {
						t.Fatal(err)
					}
					if _, err := f.WriteAt([]byte(tc.text), 0); err != nil {
						t.Fatal(err)
					}
					wantID, desc, status := "", "run active", "interrupted"
					if tc.name == "valid" {
						wantID, desc, status = id, "run "+id+" "+op+" started 2026-12-03T01:02:03Z", "running"
					}
					if got := st.ActiveID(); got != wantID {
						t.Errorf("bound run %q, want %q", got, wantID)
					}
					if got := st.ActiveDescription(); got != desc {
						t.Errorf("description %q, want %q", got, desc)
					}
					list, err := st.List()
					if err != nil || len(list) != 1 || list[0].Meta.Status != status {
						t.Fatalf("list = %+v, %v; wanted %s", list, err, status)
					}
				})
			}
		})
	}
}
