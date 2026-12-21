package merge

import (
	"context"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/edynasty/RepoWiki/internal/atomicfs"
	"github.com/edynasty/RepoWiki/internal/gitx"
)

const (
	attrBeginMarker = "# >>> rwiki >>>"
	attrEndMarker   = "# <<< rwiki <<<"

	driverNameKey = "merge.rwiki.name"
	driverCmdKey  = "merge.rwiki.driver"
)

// Status describes the repository's Git merge driver setup and current Wiki conflict state.
type Status struct {
	MergeDriverInstalled    bool     `json:"mergeDriverInstalled"`
	GitattributesConfigured bool     `json:"gitattributesConfigured"`
	CurrentBranch           string   `json:"currentBranch"`
	MergeInProgress         bool     `json:"mergeInProgress"`
	ConflictedManaged       []string `json:"conflictedManaged,omitempty"`
	ConflictedUnmanaged     []string `json:"conflictedUnmanaged,omitempty"`
	ConflictedMetadata      []string `json:"conflictedMetadata,omitempty"`
	ForceRegenerate         []string `json:"forceRegenerate,omitempty"`
	DirtyWikiFiles          []string `json:"dirtyWikiFiles,omitempty"`
}

func renderGitattributesBlock() string {
	return attrBeginMarker + "\n" +
		".rwiki/knowledge/**/*.md merge=rwiki\n" +
		".rwiki/catalog.json merge=rwiki\n" +
		".rwiki/manifest.json merge=rwiki\n" +
		attrEndMarker + "\n"
}

func quoteDriverBinary(binary string) string {
	b := filepath.ToSlash(strings.TrimSpace(binary))
	if b == "" {
		return "rwiki"
	}
	if strings.ContainsAny(b, " \t'\"\\") {
		return "'" + strings.ReplaceAll(b, "'", `'\''`) + "'"
	}
	return b
}

// SetupMergeDriver installs or removes the local Git merge driver configuration
// and the marked .gitattributes block.
func SetupMergeDriver(ctx context.Context, repo *gitx.Repo, binary string, uninstall bool) (*Status, error) {
	attrPath := filepath.Join(repo.Top, ".gitattributes")
	if uninstall {
		if _, err := repo.Run(ctx, "config", "--local", "--unset", driverNameKey); err != nil {
			// Ignore unset of missing key.
			_ = err
		}
		if _, err := repo.Run(ctx, "config", "--local", "--unset", driverCmdKey); err != nil {
			_ = err
		}
		if err := removeGitattributesBlock(attrPath); err != nil {
			return nil, err
		}
		return InspectStatus(ctx, repo, "")
	}

	driverCmd := quoteDriverBinary(binary) + " merge-driver %O %A %B %P"
	if _, err := repo.Run(ctx, "config", "--local", driverNameKey, "RepoWiki managed knowledge merge driver"); err != nil {
		return nil, err
	}
	if _, err := repo.Run(ctx, "config", "--local", driverCmdKey, driverCmd); err != nil {
		return nil, err
	}
	if err := upsertGitattributesBlock(attrPath, renderGitattributesBlock()); err != nil {
		return nil, err
	}
	return InspectStatus(ctx, repo, "")
}

// InspectStatus reports merge driver configuration, Wiki conflicts, and dirty Wiki files.
func InspectStatus(ctx context.Context, repo *gitx.Repo, stateDir string) (*Status, error) {
	st := &Status{
		CurrentBranch:   repo.Branch(ctx),
		MergeInProgress: repo.MergeInProgress(),
		ForceRegenerate: ForceRegenerateIDs(stateDir),
	}

	if out, err := repo.Run(ctx, "config", "--local", "--get", driverCmdKey); err == nil && strings.Contains(out, "merge-driver") {
		st.MergeDriverInstalled = true
	}

	attrPath := filepath.Join(repo.Top, ".gitattributes")
	if data, err := os.ReadFile(attrPath); err == nil {
		content := string(data)
		st.GitattributesConfigured = strings.Contains(content, attrBeginMarker) && strings.Contains(content, "merge=rwiki")
	}

	if unmerged, err := repo.UnmergedPaths(ctx, ".rwiki"); err == nil {
		for _, p := range unmerged {
			norm := filepath.ToSlash(p)
			switch {
			case strings.HasSuffix(norm, ".rwiki/catalog.json"), strings.HasSuffix(norm, ".rwiki/manifest.json"):
				st.ConflictedMetadata = append(st.ConflictedMetadata, norm)
			case isKnowledgeMarkdown(norm):
				oursBlob, err1 := repo.ShowStageBlob(ctx, 2, norm)
				theirsBlob, err2 := repo.ShowStageBlob(ctx, 3, norm)
				if err1 == nil && err2 == nil && IsManagedMarkdown(oursBlob) && IsManagedMarkdown(theirsBlob) {
					st.ConflictedManaged = append(st.ConflictedManaged, norm)
				} else {
					st.ConflictedUnmanaged = append(st.ConflictedUnmanaged, norm)
				}
			}
		}
	}

	if changes, err := repo.Status(ctx); err == nil {
		for _, ch := range changes {
			p := filepath.ToSlash(ch.Path)
			if strings.HasPrefix(p, ".rwiki/") || strings.Contains(p, "/.rwiki/") {
				st.DirtyWikiFiles = append(st.DirtyWikiFiles, p)
			}
		}
	}
	sort.Strings(st.ConflictedManaged)
	sort.Strings(st.ConflictedUnmanaged)
	sort.Strings(st.ConflictedMetadata)
	sort.Strings(st.DirtyWikiFiles)
	return st, nil
}

func upsertGitattributesBlock(attrPath, block string) error {
	data, err := os.ReadFile(attrPath)
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	content := string(data)
	if i := strings.Index(content, attrBeginMarker); i >= 0 {
		if j := strings.Index(content[i:], attrEndMarker); j >= 0 {
			end := i + j + len(attrEndMarker)
			if end < len(content) && content[end] == '\n' {
				end++
			}
			content = content[:i] + block + content[end:]
			return atomicfs.WriteFile(attrPath, []byte(content), 0o644)
		}
	}
	if len(content) > 0 && !strings.HasSuffix(content, "\n") {
		content += "\n"
	}
	content += block
	return atomicfs.WriteFile(attrPath, []byte(content), 0o644)
}

func removeGitattributesBlock(attrPath string) error {
	data, err := os.ReadFile(attrPath)
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	content := string(data)
	i := strings.Index(content, attrBeginMarker)
	if i < 0 {
		return nil
	}
	j := strings.Index(content[i:], attrEndMarker)
	if j < 0 {
		return nil
	}
	end := i + j + len(attrEndMarker)
	if end < len(content) && content[end] == '\n' {
		end++
	}
	rest := content[:i] + content[end:]
	if strings.TrimSpace(rest) == "" {
		return os.Remove(attrPath)
	}
	return atomicfs.WriteFile(attrPath, []byte(rest), 0o644)
}
