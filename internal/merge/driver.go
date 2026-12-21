package merge

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/edynasty/RepoWiki/internal/atomicfs"
	"github.com/edynasty/RepoWiki/internal/observe"
	wikisync "github.com/edynasty/RepoWiki/internal/sync"
)

// RunMergeDriver executes Git's custom merge driver contract:
//
//	rwiki merge-driver <base> <ours> <theirs> <path>
//
// It writes the merged result in-place to oursPath and returns the process
// exit code (0 = resolved cleanly, non-zero = conflict markers left).
func RunMergeDriver(ctx context.Context, repoRoot, stateDir, basePath, oursPath, theirsPath, relPath string) (int, error) {
	norm := strings.TrimPrefix(filepath.ToSlash(strings.TrimSpace(relPath)), "./")

	switch {
	case strings.HasSuffix(norm, "/.rwiki/catalog.json") || norm == ".rwiki/catalog.json":
		return mergeCatalogFiles(ctx, basePath, oursPath, theirsPath)
	case strings.HasSuffix(norm, "/.rwiki/manifest.json") || norm == ".rwiki/manifest.json":
		return mergeManifestFiles(ctx, basePath, oursPath, theirsPath)
	case isKnowledgeMarkdown(norm):
		return mergeKnowledgeFiles(ctx, stateDir, basePath, oursPath, theirsPath, norm)
	default:
		return runGitMergeFile(ctx, basePath, oursPath, theirsPath)
	}
}

func isKnowledgeMarkdown(norm string) bool {
	if !strings.HasSuffix(norm, ".md") {
		return false
	}
	return strings.HasPrefix(norm, ".rwiki/knowledge/") || strings.Contains(norm, "/.rwiki/knowledge/")
}

// EntryIDFromRelPath extracts the knowledge entry ID from a repo-relative path.
func EntryIDFromRelPath(relPath string) string {
	norm := strings.TrimPrefix(filepath.ToSlash(strings.TrimSpace(relPath)), "./")
	const marker = ".rwiki/knowledge/"
	idx := strings.Index(norm, marker)
	if idx < 0 {
		return ""
	}
	rest := norm[idx+len(marker):]
	if !strings.HasSuffix(rest, ".md") {
		return ""
	}
	return strings.TrimSuffix(rest, ".md")
}

// IsManagedMarkdown inspects YAML frontmatter for `managed: true`.
// Missing or unparseable frontmatter returns false (erring on safety so human
// content is never silently discarded).
func IsManagedMarkdown(data []byte) bool {
	text := string(bytes.ReplaceAll(data, []byte("\r\n"), []byte("\n")))
	if !strings.HasPrefix(text, "---\n") {
		return false
	}
	end := strings.Index(text[4:], "\n---")
	if end < 0 {
		// Still inspect first 16KB in case frontmatter is long.
		header := text[4:]
		if len(header) > 16384 {
			header = header[:16384]
		}
		return parseManagedFromHeader(header)
	}
	return parseManagedFromHeader(text[4 : 4+end])
}

func parseManagedFromHeader(header string) bool {
	for _, line := range strings.Split(header, "\n") {
		trimmed := strings.TrimSpace(line)
		if strings.HasPrefix(trimmed, "managed:") {
			val := strings.TrimSpace(strings.TrimPrefix(trimmed, "managed:"))
			val = strings.Trim(val, `"'`)
			return strings.EqualFold(val, "true")
		}
	}
	return false
}

func mergeKnowledgeFiles(ctx context.Context, stateDir, basePath, oursPath, theirsPath, normRelPath string) (int, error) {
	oursData, err := os.ReadFile(oursPath)
	if err != nil {
		return 1, err
	}
	theirsData, err := os.ReadFile(theirsPath)
	if err != nil {
		return 1, err
	}
	if IsManagedMarkdown(oursData) && IsManagedMarkdown(theirsData) {
		// Keep ours intact (zero conflict markers) and record this entry ID in
		// the force-regenerate queue so post-merge update/sync regenerates it
		// against the final merged code tree.
		if id := EntryIDFromRelPath(normRelPath); id != "" && stateDir != "" {
			_ = AddForceRegenerate(stateDir, id, "merge_conflict")
		}
		return 0, nil
	}
	return runGitMergeFile(ctx, basePath, oursPath, theirsPath)
}

func mergeCatalogFiles(ctx context.Context, basePath, oursPath, theirsPath string) (int, error) {
	oursCat, err1 := parseCatalogFile(oursPath)
	theirsCat, err2 := parseCatalogFile(theirsPath)
	if err1 != nil || err2 != nil {
		return runGitMergeFile(ctx, basePath, oursPath, theirsPath)
	}
	baseCat, _ := parseCatalogFile(basePath)
	merged, err := wikisync.MergeCatalogThreeWay(baseCat, oursCat, theirsCat)
	if err != nil {
		return runGitMergeFile(ctx, basePath, oursPath, theirsPath)
	}
	data, err := json.MarshalIndent(merged, "", "  ")
	if err != nil {
		return 1, err
	}
	if err := atomicfs.WriteFile(oursPath, append(data, '\n'), 0o644); err != nil {
		return 1, err
	}
	return 0, nil
}

func mergeManifestFiles(ctx context.Context, basePath, oursPath, theirsPath string) (int, error) {
	oursM, err1 := wikisync.ReadManifest(oursPath)
	theirsM, err2 := wikisync.ReadManifest(theirsPath)
	if err1 != nil || err2 != nil || oursM == nil || theirsM == nil {
		return runGitMergeFile(ctx, basePath, oursPath, theirsPath)
	}
	chosen := oursM
	if theirsM.GeneratedAt.After(oursM.GeneratedAt) {
		chosen = theirsM
	}
	if err := wikisync.WriteManifest(oursPath, *chosen); err != nil {
		return 1, err
	}
	return 0, nil
}

func parseCatalogFile(path string) (*observe.CatalogPlan, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	if len(bytes.TrimSpace(data)) == 0 {
		return nil, os.ErrNotExist
	}
	var cat observe.CatalogPlan
	if err := json.Unmarshal(data, &cat); err != nil {
		return nil, err
	}
	return &cat, nil
}

func runGitMergeFile(ctx context.Context, basePath, oursPath, theirsPath string) (int, error) {
	cmd := exec.CommandContext(ctx, "git", "merge-file", oursPath, basePath, theirsPath)
	err := cmd.Run()
	if err == nil {
		return 0, nil
	}
	var ee *exec.ExitError
	if errors.As(err, &ee) {
		return ee.ExitCode(), nil
	}
	return 1, err
}
