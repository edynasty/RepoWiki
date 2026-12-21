package merge

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/edynasty/RepoWiki/internal/atomicfs"
	"github.com/edynasty/RepoWiki/internal/gitx"
	"github.com/edynasty/RepoWiki/internal/observe"
	wikisync "github.com/edynasty/RepoWiki/internal/sync"
)

// ManualConflict describes an unmanaged (human-authored) Wiki file conflict
// that must be reviewed/merged semantically and confirmed by the user.
type ManualConflict struct {
	Path    string `json:"path"`
	EntryID string `json:"entryId,omitempty"`
	Base    string `json:"base,omitempty"`
	Ours    string `json:"ours,omitempty"`
	Theirs  string `json:"theirs,omitempty"`
	Current string `json:"current,omitempty"`
}

// ResolveResult summarizes what rwiki merge-resolve handled automatically and
// what requires manual/agent semantic resolution.
type ResolveResult struct {
	Resolved        []string         `json:"resolved"`
	ForceRegenerate []string         `json:"forceRegenerate,omitempty"`
	ManualRequired  []ManualConflict `json:"manualRequired"`
	NeedsUpdate     bool             `json:"needsUpdate"`
}

// ResolveConflicts resolves pre-existing Git conflicts under .rwiki/:
//   - .rwiki/catalog.json: structured 3-way merge using index stages 1, 2, 3.
//   - .rwiki/manifest.json: picks newer timestamp.
//   - .rwiki/knowledge/**/*.md where both sides are managed:true: keeps ours,
//     stages it, and enqueues the entry ID in force-regenerate.json.
//   - managed:false entries: kept untouched and returned in ManualRequired
//     with base/ours/theirs content for Agent semantic merge assistance.
func ResolveConflicts(ctx context.Context, repo *gitx.Repo, stateDir string) (*ResolveResult, error) {
	unmerged, err := repo.UnmergedPaths(ctx, ".rwiki")
	if err != nil {
		return nil, err
	}
	res := &ResolveResult{
		Resolved:       []string{},
		ManualRequired: []ManualConflict{},
	}

	for _, rawPath := range unmerged {
		rel := filepath.ToSlash(rawPath)
		absPath := filepath.Join(repo.Top, filepath.FromSlash(rel))

		switch {
		case strings.HasSuffix(rel, ".rwiki/catalog.json"):
			if err := resolveCatalogConflict(ctx, repo, rel, absPath); err != nil {
				res.ManualRequired = append(res.ManualRequired, buildManualConflict(ctx, repo, rel, absPath))
				continue
			}
			if _, err := repo.Run(ctx, "add", "--", rel); err != nil {
				return nil, err
			}
			res.Resolved = append(res.Resolved, rel)

		case strings.HasSuffix(rel, ".rwiki/manifest.json"):
			if err := resolveManifestConflict(ctx, repo, rel, absPath); err != nil {
				res.ManualRequired = append(res.ManualRequired, buildManualConflict(ctx, repo, rel, absPath))
				continue
			}
			if _, err := repo.Run(ctx, "add", "--", rel); err != nil {
				return nil, err
			}
			res.Resolved = append(res.Resolved, rel)

		case isKnowledgeMarkdown(rel):
			oursBlob, err2 := repo.ShowStageBlob(ctx, 2, rel)
			theirsBlob, err3 := repo.ShowStageBlob(ctx, 3, rel)
			if err2 == nil && err3 == nil && IsManagedMarkdown(oursBlob) && IsManagedMarkdown(theirsBlob) {
				if err := atomicfs.WriteFile(absPath, oursBlob, 0o644); err != nil {
					return nil, err
				}
				if _, err := repo.Run(ctx, "add", "--", rel); err != nil {
					return nil, err
				}
				res.Resolved = append(res.Resolved, rel)
				if id := EntryIDFromRelPath(rel); id != "" {
					if stateDir != "" {
						_ = AddForceRegenerate(stateDir, id, "merge_conflict")
					}
					res.ForceRegenerate = append(res.ForceRegenerate, id)
				}
				res.NeedsUpdate = true
			} else {
				res.ManualRequired = append(res.ManualRequired, buildManualConflict(ctx, repo, rel, absPath))
			}

		default:
			res.ManualRequired = append(res.ManualRequired, buildManualConflict(ctx, repo, rel, absPath))
		}
	}

	if len(res.ForceRegenerate) == 0 && stateDir != "" {
		res.ForceRegenerate = ForceRegenerateIDs(stateDir)
	}
	if len(res.ForceRegenerate) > 0 {
		res.NeedsUpdate = true
	}
	return res, nil
}

// ApplyManualResolution writes user-confirmed resolved content for an unmanaged
// Wiki file under .rwiki/knowledge/ and stages it with git add.
func ApplyManualResolution(ctx context.Context, repo *gitx.Repo, relPath string, content []byte) error {
	norm := strings.TrimPrefix(filepath.ToSlash(filepath.Clean(relPath)), "./")
	if !isKnowledgeMarkdown(norm) || strings.HasPrefix(norm, "..") || strings.Contains(norm, "/../") {
		return fmt.Errorf("refusing to write outside .rwiki/knowledge/*.md: %q", relPath)
	}
	absPath := filepath.Join(repo.Top, filepath.FromSlash(norm))
	if info, err := os.Lstat(absPath); err == nil && info.Mode()&os.ModeSymlink != 0 {
		return fmt.Errorf("refusing to write symbolic link: %s", norm)
	}
	if err := os.MkdirAll(filepath.Dir(absPath), 0o755); err != nil {
		return err
	}
	if err := atomicfs.WriteFile(absPath, content, 0o644); err != nil {
		return err
	}
	_, err := repo.Run(ctx, "add", "--", norm)
	return err
}

func resolveCatalogConflict(ctx context.Context, repo *gitx.Repo, rel, absPath string) error {
	oursBlob, err := repo.ShowStageBlob(ctx, 2, rel)
	if err != nil {
		return err
	}
	theirsBlob, err := repo.ShowStageBlob(ctx, 3, rel)
	if err != nil {
		return err
	}
	var oursCat, theirsCat observe.CatalogPlan
	if err := json.Unmarshal(oursBlob, &oursCat); err != nil {
		return err
	}
	if err := json.Unmarshal(theirsBlob, &theirsCat); err != nil {
		return err
	}
	var baseCat *observe.CatalogPlan
	if baseBlob, bErr := repo.ShowStageBlob(ctx, 1, rel); bErr == nil {
		var tmp observe.CatalogPlan
		if json.Unmarshal(baseBlob, &tmp) == nil {
			baseCat = &tmp
		}
	}
	merged, err := wikisync.MergeCatalogThreeWay(baseCat, &oursCat, &theirsCat)
	if err != nil {
		return err
	}
	data, err := json.MarshalIndent(merged, "", "  ")
	if err != nil {
		return err
	}
	return atomicfs.WriteFile(absPath, append(data, '\n'), 0o644)
}

func resolveManifestConflict(ctx context.Context, repo *gitx.Repo, rel, absPath string) error {
	oursBlob, err := repo.ShowStageBlob(ctx, 2, rel)
	if err != nil {
		return err
	}
	theirsBlob, err := repo.ShowStageBlob(ctx, 3, rel)
	if err != nil {
		return err
	}
	var oursM, theirsM wikisync.Manifest
	if err := json.Unmarshal(oursBlob, &oursM); err != nil {
		return err
	}
	if err := json.Unmarshal(theirsBlob, &theirsM); err != nil {
		return err
	}
	chosen := oursM
	if theirsM.GeneratedAt.After(oursM.GeneratedAt) {
		chosen = theirsM
	}
	return wikisync.WriteManifest(absPath, chosen)
}

func buildManualConflict(ctx context.Context, repo *gitx.Repo, rel, absPath string) ManualConflict {
	mc := ManualConflict{
		Path:    rel,
		EntryID: EntryIDFromRelPath(rel),
	}
	if b, err := repo.ShowStageBlob(ctx, 1, rel); err == nil {
		mc.Base = string(b)
	}
	if b, err := repo.ShowStageBlob(ctx, 2, rel); err == nil {
		mc.Ours = string(b)
	}
	if b, err := repo.ShowStageBlob(ctx, 3, rel); err == nil {
		mc.Theirs = string(b)
	}
	if b, err := os.ReadFile(absPath); err == nil {
		mc.Current = string(b)
	}
	return mc
}
