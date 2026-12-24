package sync

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/edynasty/RepoWiki/internal/engine"
	"github.com/edynasty/RepoWiki/internal/evidence"
	"github.com/edynasty/RepoWiki/internal/flock"
	"github.com/edynasty/RepoWiki/internal/fsx"
	"github.com/edynasty/RepoWiki/internal/generate"
	"github.com/edynasty/RepoWiki/internal/gitx"
	"github.com/edynasty/RepoWiki/internal/hooks"
	"github.com/edynasty/RepoWiki/internal/observe"
	"github.com/edynasty/RepoWiki/internal/plan"
	"github.com/edynasty/RepoWiki/internal/project"
)

// Sync status constants.
const (
	StatusSynced         = "synced"
	StatusOutdated       = "outdated"
	StatusUpdating       = "updating"
	StatusBranchDiverged = "branch_diverged"
	StatusLocalModified  = "local_modified"
	StatusRemoteAhead    = "remote_ahead"
	StatusConflict       = "conflict"
	StatusUninitialized  = "uninitialized"
	StatusLocalOnly      = "local_only"
)

// StatusOptions controls InspectStatus.
type StatusOptions struct {
	// CheckRemote queries remote refs via `git ls-remote` (slower, network).
	CheckRemote bool
	// Fast skips the full-repository plan and module-drift scan for fast UI status checks.
	Fast bool
}

// StatusReport is the complete machine- and human-readable output of `rwiki sync status`.
type StatusReport struct {
	Config            EffectiveConfig `json:"config"`
	RepoName          string          `json:"repoName"`
	RemoteURL         string          `json:"remoteUrl,omitempty"`
	RemoteHost        string          `json:"remoteHost,omitempty"`
	Remotes           []string        `json:"remotes,omitempty"`
	WikiStorage       string          `json:"wikiStorage"`
	WikiRemote        string          `json:"wikiRemote,omitempty"`
	SourceBranch      string          `json:"sourceBranch"`
	SourceCommit      string          `json:"sourceCommit,omitempty"`
	SourceTree        string          `json:"sourceTree,omitempty"`
	CurrentBranch     string          `json:"currentBranch"`
	CurrentCommit     string          `json:"currentCommit,omitempty"`
	OnSourceBranch    bool            `json:"onSourceBranch"`
	Status            string          `json:"status"`
	Pages             int             `json:"pages"`
	CatalogVersion    int             `json:"catalogVersion,omitempty"`
	GeneratedAt       *time.Time      `json:"generatedAt,omitempty"`
	BehindCommits     int             `json:"behindCommits"`
	DivergedCommits   int             `json:"divergedCommits"`
	AffectedPages     int             `json:"affectedPages"`
	AffectedEntries   []string        `json:"affectedEntries,omitempty"`
	ChangedFiles      []string        `json:"changedFiles,omitempty"`
	NewModules        int             `json:"newModules"`
	ForceRegenerate   []string        `json:"forceRegenerate,omitempty"`
	LocalModified     []string        `json:"localModified,omitempty"`
	Conflicts         []string        `json:"conflicts,omitempty"`
	RemoteHead        string          `json:"remoteHead,omitempty"`
	LastSyncedCommit  string          `json:"lastSyncedCommit,omitempty"`
	RemoteAhead       bool            `json:"remoteAhead"`
	PreviewEntries    []string        `json:"previewEntries,omitempty"`
	MergeDriverActive bool            `json:"mergeDriverActive"`
	TrackedWikiFiles  int             `json:"trackedWikiFiles"`
}

// TestResult reports connectivity and target validation from `rwiki sync test`.
type TestResult struct {
	OK           bool   `json:"ok"`
	Mode         string `json:"mode"`
	Target       string `json:"target,omitempty"`
	Branch       string `json:"branch,omitempty"`
	BranchExists bool   `json:"branchExists"`
	RemoteCommit string `json:"remoteCommit,omitempty"`
	Message      string `json:"message"`
}

// HistoryCommit is one Wiki revision returned by `rwiki sync history`.
type HistoryCommit struct {
	SHA      string `json:"sha"`
	ShortSHA string `json:"shortSha"`
	Date     string `json:"date"`
	Author   string `json:"author"`
	Message  string `json:"message"`
}

// HistoryResult is the output of `rwiki sync history`.
type HistoryResult struct {
	Mode    string          `json:"mode"`
	Branch  string          `json:"branch,omitempty"`
	Commits []HistoryCommit `json:"commits"`
}

// InspectStatus computes comprehensive Wiki version, branch divergence,
// affected chapters, and remote sync state.
func InspectStatus(ctx context.Context, eng *engine.Engine, opts StatusOptions) (*StatusReport, error) {
	if eng == nil || eng.P == nil {
		return nil, errors.New("project is not open")
	}
	p := eng.P
	cfg := LoadEffectiveConfig(ctx, p)
	rep := &StatusReport{
		Config:       cfg,
		RepoName:     p.Name(),
		WikiStorage:  cfg.Mode,
		SourceBranch: cfg.SourceBranch,
	}

	if p.Git != nil {
		rep.CurrentBranch = p.EffectiveBranch(ctx)
		rep.CurrentCommit = shortSHA(p.Git.Head(ctx))
		rep.Remotes, _ = p.Git.RemoteNames(ctx)
		if cfg.TargetType == TargetExternalRepo && cfg.RemoteURL != "" {
			rep.RemoteURL = cfg.RemoteURL
		} else {
			rep.RemoteURL = p.Git.RemoteURLByName(ctx, cfg.Remote)
		}
		rep.RemoteHost = extractHost(rep.RemoteURL)
		if cfg.Mode == ModeGitBranch {
			if cfg.TargetType == TargetExternalRepo {
				rep.WikiRemote = fmt.Sprintf("%s (%s)", cfg.RemoteURL, cfg.Branch)
			} else {
				rep.WikiRemote = fmt.Sprintf("%s/%s", cfg.Remote, cfg.Branch)
			}
		} else if cfg.Mode == ModeInRepo {
			rep.WikiRemote = fmt.Sprintf("%s/%s", cfg.Remote, rep.CurrentBranch)
		}
		rep.OnSourceBranch = rep.CurrentBranch == cfg.SourceBranch || hooks.MatchBranch(rep.CurrentBranch, cfg.HookBranches)

		if out, err := p.Git.Run(ctx, "config", "--local", "--get", "merge.rwiki.driver"); err == nil && strings.Contains(out, "merge-driver") {
			rep.MergeDriverActive = true
		}
		if tracked, err := p.Git.TrackedFiles(ctx, p.Root); err == nil {
			for _, f := range tracked {
				if strings.HasPrefix(filepath.ToSlash(f), ".rwiki/") {
					rep.TrackedWikiFiles++
				}
			}
		}
		if unmerged, err := p.Git.UnmergedPaths(ctx, ".rwiki"); err == nil {
			rep.Conflicts = unmerged
		}
	}

	rep.ForceRegenerate = readForceRegenerateIDs(p.StateDir())
	rep.PreviewEntries = ListPreviewEntries(p.StateDir(), rep.CurrentBranch)

	if !p.Initialized {
		rep.Status = StatusUninitialized
		return rep, nil
	}

	manifest, _ := ReadManifest(ManifestPath(p.StoreDir()))
	if manifest != nil {
		if manifest.Source.Branch != "" {
			rep.SourceBranch = manifest.Source.Branch
		}
		rep.SourceCommit = shortSHA(manifest.Source.Commit)
		rep.SourceTree = manifest.Source.Tree
		rep.Pages = manifest.Pages
		rep.CatalogVersion = manifest.CatalogVersion
		t := manifest.GeneratedAt
		rep.GeneratedAt = &t
	}
	actualPages := countKnowledgeFiles(p.KnowledgeDir())
	if actualPages > 0 || rep.Pages == 0 {
		rep.Pages = actualPages
	}

	updating := isUpdaterRunning(p)

	baseline := loadBaseline(p.StateDir())
	if baseline != nil {
		rep.LastSyncedCommit = shortSHA(baseline.LastSyncedCommit)
	}
	if cfg.Mode == ModeGitBranch {
		rep.LocalModified = detectLocalModifiedSinceBaseline(p.KnowledgeDir(), baseline)
	} else if p.Git != nil {
		if changes, err := p.Git.Status(ctx); err == nil {
			for _, ch := range changes {
				if isWikiPath(ch.Path, p.RelRoot()) {
					rep.LocalModified = append(rep.LocalModified, ch.Path)
				}
			}
		}
	}

	if p.Git != nil {
		fullHead := p.Git.Head(ctx)
		sourceRef := cfg.SourceBranch
		sourceSHA := p.Git.ResolveRef(ctx, sourceRef)
		if sourceSHA == "" {
			sourceSHA = p.Git.ResolveRef(ctx, cfg.Remote+"/"+sourceRef)
		}

		if !rep.OnSourceBranch && sourceSHA != "" && fullHead != "" {
			if n, err := p.Git.RevListCount(ctx, sourceSHA+".."+fullHead); err == nil {
				rep.DivergedCommits = n
			}
			if diffChanges, err := p.Git.DiffNames(ctx, sourceSHA, fullHead); err == nil {
				rep.ChangedFiles, rep.AffectedEntries = computeAffectedEntries(eng, diffChanges, p.RelRoot())
				rep.AffectedPages = len(rep.AffectedEntries)
			}
		}

		manifestCommit := ""
		if manifest != nil {
			manifestCommit = manifest.Source.Commit
		}
		if manifestCommit != "" && p.Git.CommitExists(ctx, manifestCommit) {
			targetSHA := sourceSHA
			if targetSHA == "" || rep.OnSourceBranch {
				targetSHA = fullHead
			}
			if targetSHA != "" && targetSHA != manifestCommit {
				curTree, _ := p.Git.SourceTreeHash(ctx, targetSHA, p.RelRoot())
				if manifest.Source.Tree == "" || curTree != manifest.Source.Tree {
					if n, err := p.Git.RevListCount(ctx, manifestCommit+".."+targetSHA); err == nil {
						rep.BehindCommits = n
					}
					if rep.OnSourceBranch {
						if diffChanges, err := p.Git.DiffNames(ctx, manifestCommit, targetSHA); err == nil {
							rep.ChangedFiles, rep.AffectedEntries = computeAffectedEntries(eng, diffChanges, p.RelRoot())
							rep.AffectedPages = len(rep.AffectedEntries)
						}
					}
				}
			}
		}
	}

	if !opts.Fast {
		if planRes, err := eng.Plan(ctx, false); err == nil && planRes != nil {
			obsStore := observe.NewWorktreeStore(p.Home, filepath.Base(p.StateDir()))
			obsStore.SetPortableDir(p.StoreDir())
			obsStore.SetPortableAuthoritative(p.Config.SyncEnabled())
			if cat, cErr := obsStore.ReadCatalog(); cErr == nil && cat != nil && cat.Complete && len(cat.Nodes) > 0 {
				if files, fErr := eng.ProjectFiles(ctx); fErr == nil {
					drift := generate.DetectCatalogDrift(cat, files, planRes)
					rep.NewModules = len(drift.UncoveredModules)
				}
			} else {
				missing := 0
				for _, t := range planRes.Tasks {
					if t.Action == plan.ActionCreate {
						missing++
					}
				}
				rep.NewModules = missing
			}
			if rep.OnSourceBranch && rep.AffectedPages == 0 {
				stale := 0
				for _, t := range planRes.Tasks {
					if t.Action == plan.ActionRefresh || t.Action == plan.ActionExtend {
						stale++
						rep.AffectedEntries = append(rep.AffectedEntries, t.ID)
					}
				}
				rep.AffectedPages = stale
			}
		}
	} else if rep.OnSourceBranch && rep.AffectedPages == 0 {
		if items, iErr := eng.Items(); iErr == nil {
			for _, it := range items {
				if it.Err != nil || it.Entry == nil || !it.Entry.Managed {
					continue
				}
				if f := eng.FreshnessSources(it); f.State == evidence.Stale {
					rep.AffectedEntries = append(rep.AffectedEntries, it.ID)
				}
			}
			rep.AffectedPages = len(rep.AffectedEntries)
		}
	}

	if opts.CheckRemote && cfg.Mode == ModeGitBranch && p.Git != nil {
		if remoteURL, rErr := resolveRemoteURL(ctx, p.Git, cfg); rErr == nil {
			if sha, exists, lErr := lsRemoteBranch(ctx, p.Root, remoteURL, cfg.Branch); lErr == nil && exists {
				rep.RemoteHead = shortSHA(sha)
				if baseline == nil || baseline.LastSyncedCommit != sha {
					rep.RemoteAhead = true
				}
			}
		}
	}

	switch {
	case len(rep.Conflicts) > 0:
		rep.Status = StatusConflict
	case updating:
		rep.Status = StatusUpdating
	case cfg.Mode == ModeLocal:
		if rep.BehindCommits > 0 || rep.AffectedPages > 0 || rep.NewModules > 0 || len(rep.ForceRegenerate) > 0 {
			rep.Status = StatusOutdated
		} else {
			rep.Status = StatusLocalOnly
		}
	case rep.RemoteAhead:
		rep.Status = StatusRemoteAhead
	case !rep.OnSourceBranch && (rep.DivergedCommits > 0 || rep.AffectedPages > 0):
		rep.Status = StatusBranchDiverged
	case rep.BehindCommits > 0 || rep.NewModules > 0 || len(rep.ForceRegenerate) > 0 || (rep.OnSourceBranch && rep.AffectedPages > 0):
		rep.Status = StatusOutdated
	case len(rep.LocalModified) > 0:
		rep.Status = StatusLocalModified
	default:
		rep.Status = StatusSynced
	}
	return rep, nil
}

// TestConnection verifies target configuration and remote Git reachability.
func TestConnection(ctx context.Context, p *project.Project, cfg EffectiveConfig) (*TestResult, error) {
	if p == nil || p.Git == nil {
		return &TestResult{OK: false, Mode: cfg.Mode, Message: "当前目录不是 Git 仓库"}, nil
	}
	cfg = normalizeEffectiveConfig(ctx, p, cfg)
	if err := ValidateConfig(ctx, p, cfg); err != nil {
		return &TestResult{OK: false, Mode: cfg.Mode, Branch: cfg.Branch, Message: err.Error()}, nil
	}
	if cfg.Mode == ModeLocal {
		return &TestResult{OK: true, Mode: ModeLocal, Message: "仅本地存储模式无需远端连接"}, nil
	}
	if cfg.Mode == ModeInRepo {
		remoteURL := p.Git.RemoteURLByName(ctx, cfg.Remote)
		if remoteURL == "" {
			return &TestResult{OK: false, Mode: ModeInRepo, Message: fmt.Sprintf("未找到远端 %q", cfg.Remote)}, nil
		}
		if _, err := gitx.RunInDir(ctx, p.Root, "ls-remote", "--heads", "--", remoteURL); err != nil {
			return &TestResult{OK: false, Mode: ModeInRepo, Target: remoteURL, Message: fmt.Sprintf("连接远端失败：%v", err)}, nil
		}
		return &TestResult{OK: true, Mode: ModeInRepo, Target: remoteURL, Branch: p.Git.Branch(ctx), BranchExists: true, Message: "连接远端成功"}, nil
	}

	remoteURL, err := resolveRemoteURL(ctx, p.Git, cfg)
	if err != nil {
		return &TestResult{OK: false, Mode: ModeGitBranch, Branch: cfg.Branch, Message: err.Error()}, nil
	}
	sha, exists, err := lsRemoteBranch(ctx, p.Root, remoteURL, cfg.Branch)
	if err != nil {
		return &TestResult{OK: false, Mode: ModeGitBranch, Target: remoteURL, Branch: cfg.Branch, Message: fmt.Sprintf("连接远端失败：%v", err)}, nil
	}
	msg := fmt.Sprintf("连接成功：远端分支 %s 已存在 (%s)", cfg.Branch, shortSHA(sha))
	if !exists {
		msg = fmt.Sprintf("连接成功：远端分支 %s 尚未创建，首次推送时将自动创建独立分支", cfg.Branch)
	}
	return &TestResult{
		OK:           true,
		Mode:         ModeGitBranch,
		Target:       remoteURL,
		Branch:       cfg.Branch,
		BranchExists: exists,
		RemoteCommit: shortSHA(sha),
		Message:      msg,
	}, nil
}

// History returns recent commits from the Wiki storage (dedicated branch or .rwiki/ history).
func History(ctx context.Context, eng *engine.Engine, limit int) (*HistoryResult, error) {
	if eng == nil || eng.P == nil || eng.P.Git == nil {
		return nil, gitx.ErrNotRepository
	}
	if limit <= 0 || limit > 100 {
		limit = 20
	}
	cfg := LoadEffectiveConfig(ctx, eng.P)
	res := &HistoryResult{Mode: cfg.Mode, Commits: []HistoryCommit{}}

	if cfg.Mode == ModeGitBranch {
		res.Branch = cfg.Branch
		remoteURL, err := resolveRemoteURL(ctx, eng.P.Git, cfg)
		if err != nil {
			return nil, err
		}
		tmpDir, err := os.MkdirTemp("", "rwiki-sync-hist-*")
		if err != nil {
			return nil, err
		}
		defer os.RemoveAll(tmpDir)

		if _, err := gitx.RunInDir(ctx, tmpDir, "clone", "--bare", fmt.Sprintf("--depth=%d", limit), "--branch", cfg.Branch, "--single-branch", "--", remoteURL, tmpDir); err != nil {
			return res, nil
		}
		out, err := gitx.RunInDir(ctx, tmpDir, "log", fmt.Sprintf("-n%d", limit), "--format=%H%x1f%h%x1f%aI%x1f%an%x1f%s")
		if err != nil {
			return res, nil
		}
		res.Commits = parseGitLog(out)
		return res, nil
	}

	res.Branch = eng.P.Git.Branch(ctx)
	wikiPath := ".rwiki"
	if rel := eng.P.RelRoot(); rel != "" {
		wikiPath = rel + "/.rwiki"
	}
	out, err := eng.P.Git.Run(ctx, "log", fmt.Sprintf("-n%d", limit), "--format=%H%x1f%h%x1f%aI%x1f%an%x1f%s", "--", wikiPath)
	if err != nil {
		return res, nil
	}
	res.Commits = parseGitLog(out)
	return res, nil
}

// ListPreviewEntries returns entry IDs currently stored in the local preview overlay for branch.
func ListPreviewEntries(stateDir, branch string) []string {
	dir := project.PreviewKnowledgeDir(stateDir, branch)
	if dir == "" {
		return nil
	}
	files, err := scanKnowledgeDir(dir)
	if err != nil || len(files) == 0 {
		return nil
	}
	var ids []string
	for rel := range files {
		ids = append(ids, strings.TrimSuffix(rel, ".md"))
	}
	sort.Strings(ids)
	return ids
}

// CleanPreview removes the local incremental preview overlay for branch.
func CleanPreview(stateDir, branch string) error {
	dir := project.PreviewDir(stateDir, branch)
	if dir == "" {
		return nil
	}
	return os.RemoveAll(dir)
}

func lsRemoteBranch(ctx context.Context, cwd, remoteURL, branch string) (sha string, exists bool, err error) {
	out, err := gitx.RunInDir(ctx, cwd, "ls-remote", "--heads", "--", remoteURL)
	if err != nil {
		return "", false, err
	}
	wantRef := "refs/heads/" + branch
	for _, line := range strings.Split(out, "\n") {
		fields := strings.Fields(line)
		if len(fields) >= 2 && fields[1] == wantRef {
			return fields[0], true, nil
		}
	}
	return "", false, nil
}

func parseGitLog(out string) []HistoryCommit {
	var commits []HistoryCommit
	for _, line := range strings.Split(strings.TrimSpace(out), "\n") {
		if line == "" {
			continue
		}
		parts := strings.Split(line, "\x1f")
		if len(parts) < 5 {
			continue
		}
		commits = append(commits, HistoryCommit{
			SHA:      parts[0],
			ShortSHA: parts[1],
			Date:     parts[2],
			Author:   parts[3],
			Message:  parts[4],
		})
	}
	return commits
}

func computeAffectedEntries(eng *engine.Engine, changes []gitx.Change, relRoot string) ([]string, []string) {
	prefix := ""
	if r := strings.Trim(filepath.ToSlash(relRoot), "/"); r != "" && r != "." {
		prefix = r + "/"
	}
	var changedFiles []string
	for _, ch := range changes {
		p := filepath.ToSlash(ch.Path)
		if isWikiPath(p, relRoot) {
			continue
		}
		if prefix != "" {
			if !strings.HasPrefix(p, prefix) {
				continue
			}
			p = strings.TrimPrefix(p, prefix)
		}
		changedFiles = append(changedFiles, p)
	}
	sort.Strings(changedFiles)
	if len(changedFiles) == 0 {
		return nil, nil
	}

	items, err := eng.Items()
	if err != nil {
		return changedFiles, nil
	}
	affected := map[string]bool{}
	for _, it := range items {
		if it.Err != nil || it.Entry == nil {
			continue
		}
		srcSet := map[string]bool{}
		for _, sp := range it.Entry.SourcePaths() {
			srcSet[sp] = true
		}
		matched := false
		for _, cf := range changedFiles {
			if srcSet[cf] {
				matched = true
				break
			}
			if len(it.Entry.Scope) > 0 && fsx.MatchAny(it.Entry.Scope, cf) {
				matched = true
				break
			}
		}
		if matched {
			affected[it.ID] = true
		}
	}
	var ids []string
	for id := range affected {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	return changedFiles, ids
}

func detectLocalModifiedSinceBaseline(knowDir string, baseline *SyncBaseline) []string {
	files, err := scanKnowledgeDir(knowDir)
	if err != nil {
		return nil
	}
	if baseline == nil {
		if len(files) == 0 {
			return nil
		}
		var out []string
		for k := range files {
			out = append(out, k)
		}
		sort.Strings(out)
		return out
	}
	var mod []string
	for rel, sf := range files {
		if bf, ok := baseline.Files[rel]; !ok || bf.SHA256 != sf.sha {
			mod = append(mod, rel)
		}
	}
	for rel := range baseline.Files {
		if _, ok := files[rel]; !ok {
			mod = append(mod, rel)
		}
	}
	sort.Strings(mod)
	return mod
}

func readForceRegenerateIDs(stateDir string) []string {
	data, err := os.ReadFile(filepath.Join(stateDir, "force-regenerate.json"))
	if errors.Is(err, fs.ErrNotExist) || err != nil {
		return nil
	}
	var q struct {
		Entries []struct {
			ID string `json:"id"`
		} `json:"entries"`
	}
	if json.Unmarshal(data, &q) != nil {
		return nil
	}
	var ids []string
	seen := map[string]bool{}
	for _, e := range q.Entries {
		id := strings.TrimSpace(e.ID)
		if id != "" && !seen[id] {
			seen[id] = true
			ids = append(ids, id)
		}
	}
	sort.Strings(ids)
	return ids
}

func isUpdaterRunning(p *project.Project) bool {
	j := hooks.Journal{Dir: p.StateDir()}
	if l, ok, err := flock.TryLock(j.AutoLockPath()); err == nil {
		if ok {
			l.Unlock()
		} else {
			return true
		}
	}
	obsStore := observe.NewWorktreeStore(p.Home, filepath.Base(p.StateDir()))
	return obsStore.ActiveID() != ""
}

func extractHost(rawURL string) string {
	u := strings.TrimSpace(rawURL)
	if u == "" {
		return ""
	}
	if strings.Contains(u, "://") {
		rest := u[strings.Index(u, "://")+3:]
		host, _, _ := strings.Cut(rest, "/")
		if _, afterAt, ok := strings.Cut(host, "@"); ok {
			host = afterAt
		}
		return host
	}
	if _, afterAt, ok := strings.Cut(u, "@"); ok {
		host, _, _ := strings.Cut(afterAt, ":")
		return host
	}
	return ""
}
