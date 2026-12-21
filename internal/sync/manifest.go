package sync

import (
	"context"
	"encoding/json"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/edynasty/RepoWiki/internal/atomicfs"
	"github.com/edynasty/RepoWiki/internal/engine"
	"github.com/edynasty/RepoWiki/internal/observe"
)

const (
	ManifestSchemaVersion = 1
	ManifestFileName      = "manifest.json"
)

// ManifestSource records the exact repository code snapshot a Wiki corresponds to.
type ManifestSource struct {
	Branch string `json:"branch,omitempty"`
	Commit string `json:"commit,omitempty"`
	// Tree is a deterministic hash of tracked source files excluding .rwiki/
	// and .gitattributes so Wiki-only commits never trigger redundant updates.
	Tree string `json:"tree,omitempty"`
}

// Manifest tracks the version and code provenance of the Wiki store.
type Manifest struct {
	SchemaVersion  int            `json:"schemaVersion"`
	Source         ManifestSource `json:"source"`
	Language       string         `json:"language,omitempty"`
	GeneratedAt    time.Time      `json:"generatedAt"`
	Pages          int            `json:"pages"`
	CatalogVersion int            `json:"catalogVersion,omitempty"`
}

// ManifestPath returns the canonical manifest path inside a .rwiki store directory.
func ManifestPath(storeDir string) string {
	return filepath.Join(storeDir, ManifestFileName)
}

// ReadManifest loads manifest.json, returning (nil, nil) if it does not exist.
func ReadManifest(path string) (*Manifest, error) {
	data, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var m Manifest
	if err := json.Unmarshal(data, &m); err != nil {
		return nil, err
	}
	return &m, nil
}

// WriteManifest atomically writes manifest.json with readable indentation.
func WriteManifest(path string, m Manifest) error {
	if m.SchemaVersion <= 0 {
		m.SchemaVersion = ManifestSchemaVersion
	}
	if m.GeneratedAt.IsZero() {
		m.GeneratedAt = time.Now().UTC()
	}
	data, err := json.MarshalIndent(m, "", "  ")
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	return atomicfs.WriteFile(path, append(data, '\n'), 0o644)
}

// RefreshManifest recomputes and atomically writes <storeDir>/manifest.json
// from the current engine entries, catalog version, and Git source snapshot.
func RefreshManifest(ctx context.Context, eng *engine.Engine) (*Manifest, error) {
	if eng == nil || eng.P == nil || !eng.P.Initialized {
		return nil, nil
	}
	eng.Reset()
	items, err := eng.Items()
	if err != nil {
		return nil, err
	}
	pages := 0
	for _, it := range items {
		if it.Err == nil && it.Entry != nil {
			pages++
		}
	}
	var src ManifestSource
	if eng.P.Git != nil {
		src.Branch = strings.TrimSpace(eng.P.EffectiveBranch(ctx))
		src.Commit = strings.TrimSpace(eng.P.Git.Head(ctx))
		if src.Commit != "" {
			if tree, tErr := eng.P.Git.SourceTreeHash(ctx, src.Commit, eng.P.RelRoot()); tErr == nil {
				src.Tree = tree
			}
		}
	}
	catVer := 0
	obsStore := observe.NewWorktreeStore(eng.P.Home, filepath.Base(eng.P.StateDir()))
	obsStore.SetPortableDir(eng.P.StoreDir())
	if cat, cErr := obsStore.ReadCatalog(); cErr == nil && cat != nil {
		catVer = cat.CatalogVersion
		if catVer == 0 && len(cat.Nodes) > 0 {
			catVer = 1
		}
	}
	m := Manifest{
		SchemaVersion:  ManifestSchemaVersion,
		Source:         src,
		Language:       eng.P.Config.Language,
		GeneratedAt:    time.Now().UTC(),
		Pages:          pages,
		CatalogVersion: catVer,
	}
	if err := WriteManifest(ManifestPath(eng.P.StoreDir()), m); err != nil {
		return nil, err
	}
	return &m, nil
}
