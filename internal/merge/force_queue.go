package merge

import (
	"encoding/json"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/edynasty/RepoWiki/internal/atomicfs"
)

const forceQueueFile = "force-regenerate.json"

// ForceEntry records one AI-managed knowledge entry that must be regenerated
// against the merged code tree even if its source hashes appear unchanged.
type ForceEntry struct {
	ID         string    `json:"id"`
	Reason     string    `json:"reason,omitempty"`
	RecordedAt time.Time `json:"recordedAt"`
}

// ForceQueue is the persisted force-regeneration queue in StateDir().
type ForceQueue struct {
	Entries []ForceEntry `json:"entries"`
}

// LoadForceQueue reads the pending force-regenerate entries for stateDir.
func LoadForceQueue(stateDir string) (*ForceQueue, error) {
	if strings.TrimSpace(stateDir) == "" {
		return &ForceQueue{}, nil
	}
	data, err := os.ReadFile(filepath.Join(stateDir, forceQueueFile))
	if errors.Is(err, fs.ErrNotExist) {
		return &ForceQueue{}, nil
	}
	if err != nil {
		return nil, err
	}
	var q ForceQueue
	if err := json.Unmarshal(data, &q); err != nil {
		return &ForceQueue{}, nil
	}
	return &q, nil
}

// ForceRegenerateIDs returns the sorted list of entry IDs queued for forced regeneration.
func ForceRegenerateIDs(stateDir string) []string {
	q, err := LoadForceQueue(stateDir)
	if err != nil || len(q.Entries) == 0 {
		return nil
	}
	seen := map[string]bool{}
	var ids []string
	for _, e := range q.Entries {
		id := strings.TrimSpace(e.ID)
		if id == "" || seen[id] {
			continue
		}
		seen[id] = true
		ids = append(ids, id)
	}
	sort.Strings(ids)
	return ids
}

// AddForceRegenerate appends or updates an entry ID in the force-regenerate queue.
func AddForceRegenerate(stateDir, id, reason string) error {
	id = strings.TrimSpace(id)
	if strings.TrimSpace(stateDir) == "" || id == "" {
		return nil
	}
	q, _ := LoadForceQueue(stateDir)
	now := time.Now().UTC()
	updated := false
	for i := range q.Entries {
		if q.Entries[i].ID == id {
			q.Entries[i].Reason = reason
			q.Entries[i].RecordedAt = now
			updated = true
			break
		}
	}
	if !updated {
		q.Entries = append(q.Entries, ForceEntry{
			ID:         id,
			Reason:     reason,
			RecordedAt: now,
		})
	}
	return saveForceQueue(stateDir, q)
}

// RemoveForceRegenerate removes completed IDs from the force-regenerate queue.
func RemoveForceRegenerate(stateDir string, ids []string) error {
	if strings.TrimSpace(stateDir) == "" || len(ids) == 0 {
		return nil
	}
	drop := make(map[string]bool, len(ids))
	for _, id := range ids {
		drop[strings.TrimSpace(id)] = true
	}
	q, _ := LoadForceQueue(stateDir)
	kept := make([]ForceEntry, 0, len(q.Entries))
	for _, e := range q.Entries {
		if !drop[strings.TrimSpace(e.ID)] {
			kept = append(kept, e)
		}
	}
	q.Entries = kept
	return saveForceQueue(stateDir, q)
}

func saveForceQueue(stateDir string, q *ForceQueue) error {
	if err := os.MkdirAll(stateDir, 0o700); err != nil {
		return err
	}
	data, err := json.MarshalIndent(q, "", "  ")
	if err != nil {
		return err
	}
	return atomicfs.WriteFile(filepath.Join(stateDir, forceQueueFile), append(data, '\n'), 0o600)
}
