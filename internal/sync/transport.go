package sync

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/edynasty/RepoWiki/internal/atomicfs"
	"github.com/edynasty/RepoWiki/internal/engine"
	"github.com/edynasty/RepoWiki/internal/flock"
	"github.com/edynasty/RepoWiki/internal/gitx"
	"github.com/edynasty/RepoWiki/internal/observe"
	"github.com/edynasty/RepoWiki/internal/project"
)

const (
	baselineFileName = "sync-baseline.json"
	syncLockFileName = "sync.lock"
)

// BaselineFile captures the content fingerprint and ownership of a synced file.
type BaselineFile struct {
	SHA256  string `json:"sha256"`
	Managed bool   `json:"managed"`
}

// SyncBaseline records the last mutually reconciled state for 3-way sync.
type SyncBaseline struct {
	TargetKey        string                  `json:"targetKey"`
	LastSyncedCommit string                  `json:"lastSyncedCommit"`
	SyncedAt         time.Time               `json:"syncedAt"`
	Catalog          *observe.CatalogPlan    `json:"catalog,omitempty"`
	Files            map[string]BaselineFile `json:"files"`
}

// PushOptions controls Push.
type PushOptions struct {
	DryRun  bool
	Message string
}

// PushResult describes the outcome of a Wiki push.
type PushResult struct {
	OK              bool     `json:"ok"`
	Mode            string   `json:"mode"`
	Target          string   `json:"target,omitempty"`
	Branch          string   `json:"branch,omitempty"`
	Changed         bool     `json:"changed"`
	DryRun          bool     `json:"dryRun,omitempty"`
	Commit          string   `json:"commit,omitempty"`
	Pages           int      `json:"pages"`
	Added           []string `json:"added,omitempty"`
	Updated         []string `json:"updated,omitempty"`
	Deleted         []string `json:"deleted,omitempty"`
	PreservedRemote []string `json:"preservedRemote,omitempty"`
	Conflicts       []string `json:"conflicts,omitempty"`
	Message         string   `json:"message"`
}

// PullOptions controls Pull.
type PullOptions struct {
	Force  bool
	DryRun bool
}

// PullResult describes the outcome of a Wiki pull.
type PullResult struct {
	OK           bool     `json:"ok"`
	Mode         string   `json:"mode"`
	Target       string   `json:"target,omitempty"`
	Branch       string   `json:"branch,omitempty"`
	Changed      bool     `json:"changed"`
	DryRun       bool     `json:"dryRun,omitempty"`
	RemoteCommit string   `json:"remoteCommit,omitempty"`
	Pages        int      `json:"pages"`
	Added        []string `json:"added,omitempty"`
	Updated      []string `json:"updated,omitempty"`
	Deleted      []string `json:"deleted,omitempty"`
	Conflicts    []string `json:"conflicts,omitempty"`
	Initialized  bool     `json:"initialized,omitempty"`
	Message      string   `json:"message"`
}

func loadBaseline(stateDir string) *SyncBaseline {
	data, err := os.ReadFile(filepath.Join(stateDir, baselineFileName))
	if err != nil {
		return nil
	}
	var b SyncBaseline
	if json.Unmarshal(data, &b) != nil {
		return nil
	}
	if b.Files == nil {
		b.Files = map[string]BaselineFile{}
	}
	return &b
}

func saveBaseline(stateDir string, b *SyncBaseline) error {
	if err := os.MkdirAll(stateDir, 0o700); err != nil {
		return err
	}
	data, err := json.MarshalIndent(b, "", "  ")
	if err != nil {
		return err
	}
	return atomicfs.WriteFile(filepath.Join(stateDir, baselineFileName), append(data, '\n'), 0o600)
}

func acquireSyncLock(stateDir string) (*flock.Lock, error) {
	if err := os.MkdirAll(stateDir, 0o700); err != nil {
		return nil, err
	}
	return flock.Acquire(filepath.Join(stateDir, syncLockFileName), 15*time.Second)
}

// Push synchronizes local Wiki artifacts to the configured Git target.
func Push(ctx context.Context, eng *engine.Engine, opts PushOptions) (*PushResult, error) {
	if eng == nil || eng.P == nil {
		return nil, errors.New("project is not open")
	}
	if err := eng.P.Require(); err != nil {
		return nil, err
	}
	if eng.P.Git == nil {
		return nil, gitx.ErrNotRepository
	}
	cfg := LoadEffectiveConfig(ctx, eng.P)
	switch cfg.Mode {
	case ModeLocal:
		return &PushResult{OK: false, Mode: ModeLocal, Message: "当前项目配置为仅保存在本地，未开启 Git 同步"}, nil
	case ModeInRepo:
		return pushInRepo(ctx, eng, cfg, opts)
	case ModeGitBranch:
		return pushGitBranch(ctx, eng, cfg, opts)
	default:
		return nil, fmt.Errorf("unsupported sync mode %q", cfg.Mode)
	}
}

func pushInRepo(ctx context.Context, eng *engine.Engine, cfg EffectiveConfig, opts PushOptions) (*PushResult, error) {
	lock, err := acquireSyncLock(eng.P.StateDir())
	if err != nil {
		return nil, err
	}
	defer lock.Unlock()

	repo := eng.P.Git
	if repo.MergeInProgress() {
		return &PushResult{OK: false, Mode: ModeInRepo, Message: "仓库正在进行合并或变基，已跳过 Wiki 提交"}, nil
	}
	if staged, err := repo.StagedPaths(ctx); err == nil {
		for _, p := range staged {
			if !isWikiPath(p, eng.P.RelRoot()) {
				return &PushResult{
					OK:      false,
					Mode:    ModeInRepo,
					Message: fmt.Sprintf("暂存区包含非 Wiki 文件 (%s)，为避免误提交代码已中止", p),
				}, nil
			}
		}
	}

	if !opts.DryRun {
		_, _ = RefreshManifest(ctx, eng)
	}

	wikiPaths := existingWikiPaths(eng.P)
	changes, err := repo.Status(ctx)
	if err != nil {
		return nil, err
	}
	var dirtyWiki []string
	for _, ch := range changes {
		if isWikiPath(ch.Path, eng.P.RelRoot()) {
			dirtyWiki = append(dirtyWiki, ch.Path)
		}
	}
	pages := countKnowledgeFiles(eng.P.KnowledgeDir())
	branch := repo.Branch(ctx)
	if len(dirtyWiki) == 0 {
		return &PushResult{
			OK:      true,
			Mode:    ModeInRepo,
			Branch:  branch,
			Changed: false,
			DryRun:  opts.DryRun,
			Pages:   pages,
			Message: "Wiki 已是最新，没有待提交变更",
		}, nil
	}
	if opts.DryRun {
		return &PushResult{
			OK:      true,
			Mode:    ModeInRepo,
			Branch:  branch,
			Changed: true,
			DryRun:  true,
			Pages:   pages,
			Updated: dirtyWiki,
			Message: fmt.Sprintf("预览：将提交并推送 %d 个 Wiki 文件到当前分支 %s", len(dirtyWiki), branch),
		}, nil
	}

	addArgs := append([]string{"add", "--"}, wikiPaths...)
	if _, err := repo.Run(ctx, addArgs...); err != nil {
		return nil, fmt.Errorf("stage wiki files: %w", err)
	}
	msg := strings.TrimSpace(opts.Message)
	if msg == "" {
		msg = "docs(wiki): update RepoWiki knowledge"
	}
	if _, err := repo.Run(ctx, "commit", "-m", msg); err != nil {
		return nil, fmt.Errorf("commit wiki files: %w", err)
	}
	sha := repo.Head(ctx)
	if _, err := repo.Run(ctx, "push"); err != nil {
		if branch != "" {
			if _, err2 := repo.Run(ctx, "push", "-u", cfg.Remote, branch); err2 != nil {
				return &PushResult{
					OK:      false,
					Mode:    ModeInRepo,
					Branch:  branch,
					Changed: true,
					Commit:  sha,
					Pages:   pages,
					Message: fmt.Sprintf("已本地提交 (%s)，但推送失败：%v", shortSHA(sha), err2),
				}, nil
			}
		} else {
			return &PushResult{
				OK:      false,
				Mode:    ModeInRepo,
				Changed: true,
				Commit:  sha,
				Pages:   pages,
				Message: fmt.Sprintf("已本地提交 (%s)，但推送失败：%v", shortSHA(sha), err),
			}, nil
		}
	}
	return &PushResult{
		OK:      true,
		Mode:    ModeInRepo,
		Branch:  branch,
		Changed: true,
		Commit:  sha,
		Pages:   pages,
		Updated: dirtyWiki,
		Message: fmt.Sprintf("已提交并推送 %d 个 Wiki 文件到 %s (%s)", len(dirtyWiki), branch, shortSHA(sha)),
	}, nil
}

func pushGitBranch(ctx context.Context, eng *engine.Engine, cfg EffectiveConfig, opts PushOptions) (*PushResult, error) {
	if err := ValidateTarget(ctx, eng.P, cfg); err != nil {
		return nil, err
	}
	remoteURL, err := resolveRemoteURL(ctx, eng.P.Git, cfg)
	if err != nil {
		return nil, err
	}
	lock, err := acquireSyncLock(eng.P.StateDir())
	if err != nil {
		return nil, err
	}
	defer lock.Unlock()

	origDisable := eng.DisablePreviewOverlay
	eng.DisablePreviewOverlay = true
	eng.Reset()
	defer func() {
		eng.DisablePreviewOverlay = origDisable
		eng.Reset()
	}()

	manifest, _ := RefreshManifest(ctx, eng)
	if manifest == nil {
		manifest = &Manifest{
			SchemaVersion: ManifestSchemaVersion,
			Language:      eng.P.Config.Language,
			GeneratedAt:   time.Now().UTC(),
		}
	}

	tmpDir, err := os.MkdirTemp("", "rwiki-sync-push-*")
	if err != nil {
		return nil, err
	}
	defer os.RemoveAll(tmpDir)

	tKey := targetKeyOf(remoteURL, cfg.Branch)
	baseline := loadBaseline(eng.P.StateDir())
	if baseline != nil && baseline.TargetKey != tKey {
		baseline = nil
	}

	orphan := false
	if _, cloneErr := gitx.RunInDir(ctx, tmpDir, "clone", "--depth", "1", "--branch", cfg.Branch, "--single-branch", "--", remoteURL, tmpDir); cloneErr != nil {
		if _, lsErr := gitx.RunInDir(ctx, tmpDir, "ls-remote", "--heads", "--", remoteURL); lsErr != nil {
			return &PushResult{
				OK:      false,
				Mode:    ModeGitBranch,
				Target:  remoteURL,
				Branch:  cfg.Branch,
				Message: fmt.Sprintf("无法连接远端仓库 %s：%v", remoteURL, lsErr),
			}, nil
		}
		if _, err := gitx.RunInDir(ctx, tmpDir, "init", "-q"); err != nil {
			return nil, err
		}
		if _, err := gitx.RunInDir(ctx, tmpDir, "checkout", "--orphan", cfg.Branch); err != nil {
			return nil, err
		}
		if _, err := gitx.RunInDir(ctx, tmpDir, "remote", "add", "origin", remoteURL); err != nil {
			return nil, err
		}
		orphan = true
	}
	copyGitIdentity(ctx, eng.P.Git, tmpDir)

	var lastRes *PushResult
	for attempt := 0; attempt < 2; attempt++ {
		rec, err := reconcileForPush(eng, cfg, tmpDir, baseline, manifest)
		if err != nil {
			return nil, err
		}
		if len(rec.conflicts) > 0 {
			return &PushResult{
				OK:        false,
				Mode:      ModeGitBranch,
				Target:    remoteURL,
				Branch:    cfg.Branch,
				Pages:     rec.totalPages,
				Conflicts: rec.conflicts,
				Message:   fmt.Sprintf("检测到 %d 篇人工维护文档存在双端冲突，已安全中止推送：%s", len(rec.conflicts), strings.Join(rec.conflicts, ", ")),
			}, nil
		}
		if opts.DryRun {
			return &PushResult{
				OK:              true,
				Mode:            ModeGitBranch,
				Target:          remoteURL,
				Branch:          cfg.Branch,
				Changed:         rec.changed,
				DryRun:          true,
				Pages:           rec.totalPages,
				Added:           rec.added,
				Updated:         rec.updated,
				Deleted:         rec.deleted,
				PreservedRemote: rec.preservedRemote,
				Message:         fmt.Sprintf("预览：将同步 %d 篇章节到分支 %s（新增 %d / 更新 %d / 删除 %d / 保留远端 %d）", rec.totalPages, cfg.Branch, len(rec.added), len(rec.updated), len(rec.deleted), len(rec.preservedRemote)),
			}, nil
		}

		if _, err := gitx.RunInDir(ctx, tmpDir, "add", "-A"); err != nil {
			return nil, err
		}
		stOut, _ := gitx.RunInDir(ctx, tmpDir, "status", "--porcelain")
		if strings.TrimSpace(stOut) == "" && !orphan {
			remoteHead := headInDir(ctx, tmpDir)
			if err := mirrorBackAndSaveBaseline(eng, tmpDir, tKey, remoteHead, rec); err != nil {
				return nil, err
			}
			return &PushResult{
				OK:              true,
				Mode:            ModeGitBranch,
				Target:          remoteURL,
				Branch:          cfg.Branch,
				Changed:         false,
				Commit:          remoteHead,
				Pages:           rec.totalPages,
				PreservedRemote: rec.preservedRemote,
				Message:         fmt.Sprintf("远端分支 %s 已是最新（%d 篇章节）", cfg.Branch, rec.totalPages),
			}, nil
		}

		msg := strings.TrimSpace(opts.Message)
		if msg == "" {
			srcInfo := manifest.Source.Branch
			if manifest.Source.Commit != "" {
				srcInfo += "@" + shortSHA(manifest.Source.Commit)
			}
			msg = fmt.Sprintf("docs(wiki): sync %d pages (%s)", rec.totalPages, strings.TrimSpace(srcInfo))
		}
		if _, err := gitx.RunInDir(ctx, tmpDir, "commit", "-q", "-m", msg); err != nil {
			return nil, fmt.Errorf("commit wiki branch: %w", err)
		}

		if _, pushErr := gitx.RunInDir(ctx, tmpDir, "push", "origin", "HEAD:refs/heads/"+cfg.Branch); pushErr != nil {
			if attempt == 0 && !orphan && isNonFastForwardErr(pushErr) {
				if _, fErr := gitx.RunInDir(ctx, tmpDir, "fetch", "--depth", "1", "origin", cfg.Branch); fErr == nil {
					if _, rErr := gitx.RunInDir(ctx, tmpDir, "reset", "--hard", "FETCH_HEAD"); rErr == nil {
						continue
					}
				}
			}
			return &PushResult{
				OK:      false,
				Mode:    ModeGitBranch,
				Target:  remoteURL,
				Branch:  cfg.Branch,
				Pages:   rec.totalPages,
				Message: fmt.Sprintf("推送到 %s 失败（绝不强制推送）：%v", cfg.Branch, pushErr),
			}, nil
		}

		newHead := headInDir(ctx, tmpDir)
		if err := mirrorBackAndSaveBaseline(eng, tmpDir, tKey, newHead, rec); err != nil {
			return nil, err
		}
		lastRes = &PushResult{
			OK:              true,
			Mode:            ModeGitBranch,
			Target:          remoteURL,
			Branch:          cfg.Branch,
			Changed:         true,
			Commit:          newHead,
			Pages:           rec.totalPages,
			Added:           rec.added,
			Updated:         rec.updated,
			Deleted:         rec.deleted,
			PreservedRemote: rec.preservedRemote,
			Message:         fmt.Sprintf("已推送 %d 篇章节到分支 %s (%s)", rec.totalPages, cfg.Branch, shortSHA(newHead)),
		}
		break
	}
	return lastRes, nil
}

// Pull fetches remote Wiki updates into the open engine's project.
func Pull(ctx context.Context, eng *engine.Engine, opts PullOptions) (*PullResult, error) {
	if eng == nil || eng.P == nil {
		return nil, errors.New("project is not open")
	}
	cfg := LoadEffectiveConfig(ctx, eng.P)
	res, err := PullIntoProject(ctx, eng.P, cfg, opts)
	if err == nil && res != nil && res.OK {
		eng.Reset()
	}
	return res, err
}

// PullIntoProject pulls remote Wiki updates into p, even on a fresh clone where
// .rwiki/config.yaml does not exist yet (it materializes config.yaml automatically).
func PullIntoProject(ctx context.Context, p *project.Project, cfg EffectiveConfig, opts PullOptions) (*PullResult, error) {
	if p == nil || p.Git == nil {
		return nil, gitx.ErrNotRepository
	}
	if cfg.Mode == ModeLocal {
		return &PullResult{OK: false, Mode: ModeLocal, Message: "当前项目未开启 Git 同步"}, nil
	}
	if cfg.Mode == ModeInRepo {
		return pullInRepo(ctx, p, cfg, opts)
	}
	if err := ValidateTarget(ctx, p, cfg); err != nil {
		return nil, err
	}
	remoteURL, err := resolveRemoteURL(ctx, p.Git, cfg)
	if err != nil {
		return nil, err
	}
	lock, err := acquireSyncLock(p.StateDir())
	if err != nil {
		return nil, err
	}
	defer lock.Unlock()

	tmpDir, err := os.MkdirTemp("", "rwiki-sync-pull-*")
	if err != nil {
		return nil, err
	}
	defer os.RemoveAll(tmpDir)

	if _, cloneErr := gitx.RunInDir(ctx, tmpDir, "clone", "--depth", "1", "--branch", cfg.Branch, "--single-branch", "--", remoteURL, tmpDir); cloneErr != nil {
		return &PullResult{
			OK:      false,
			Mode:    ModeGitBranch,
			Target:  remoteURL,
			Branch:  cfg.Branch,
			Message: fmt.Sprintf("远端分支 %s 不存在或无法拉取：%v", cfg.Branch, cloneErr),
		}, nil
	}
	remoteHead := headInDir(ctx, tmpDir)
	tKey := targetKeyOf(remoteURL, cfg.Branch)
	baseline := loadBaseline(p.StateDir())
	if baseline != nil && baseline.TargetKey != tKey {
		baseline = nil
	}

	localFiles, err := scanKnowledgeDir(p.KnowledgeDir())
	if err != nil {
		return nil, err
	}
	remoteFiles, err := scanKnowledgeDir(filepath.Join(tmpDir, "knowledge"))
	if err != nil {
		return nil, err
	}

	var conflicts, added, updated, deleted []string
	allPaths := unionKeys(localFiles, remoteFiles)
	for _, rel := range allPaths {
		lf, hasLocal := localFiles[rel]
		rf, hasRemote := remoteFiles[rel]
		var bf BaselineFile
		hasBase := false
		if baseline != nil {
			bf, hasBase = baseline.Files[rel]
		}

		switch {
		case hasRemote && !hasLocal:
			added = append(added, rel)
		case !hasRemote && hasLocal:
			if hasBase || opts.Force {
				if !opts.Force && !lf.managed && lf.sha != bf.SHA256 {
					conflicts = append(conflicts, rel)
				} else {
					deleted = append(deleted, rel)
				}
			}
		case hasRemote && hasLocal:
			if lf.sha == rf.sha {
				continue
			}
			localChanged := !hasBase || lf.sha != bf.SHA256
			remoteChanged := !hasBase || rf.sha != bf.SHA256
			if localChanged && remoteChanged && (!lf.managed || !rf.managed) && !opts.Force {
				conflicts = append(conflicts, rel)
				continue
			}
			if remoteChanged || opts.Force {
				updated = append(updated, rel)
			}
		}
	}

	if len(conflicts) > 0 {
		return &PullResult{
			OK:           false,
			Mode:         ModeGitBranch,
			Target:       remoteURL,
			Branch:       cfg.Branch,
			RemoteCommit: remoteHead,
			Pages:        len(remoteFiles),
			Conflicts:    conflicts,
			Message:      fmt.Sprintf("检测到 %d 篇人工维护文档存在本地与远端冲突，已中止拉取（可传 --force 覆盖）：%s", len(conflicts), strings.Join(conflicts, ", ")),
		}, nil
	}
	if opts.DryRun {
		return &PullResult{
			OK:           true,
			Mode:         ModeGitBranch,
			Target:       remoteURL,
			Branch:       cfg.Branch,
			Changed:      len(added)+len(updated)+len(deleted) > 0,
			DryRun:       true,
			RemoteCommit: remoteHead,
			Pages:        len(remoteFiles),
			Added:        added,
			Updated:      updated,
			Deleted:      deleted,
			Message:      fmt.Sprintf("预览：将从 %s 拉取（新增 %d / 更新 %d / 删除 %d）", cfg.Branch, len(added), len(updated), len(deleted)),
		}, nil
	}

	if err := os.MkdirAll(p.KnowledgeDir(), 0o755); err != nil {
		return nil, err
	}
	initializedNow := false
	if _, err := os.Stat(p.ConfigPath()); errors.Is(err, fs.ErrNotExist) {
		remoteCfgPath := filepath.Join(tmpDir, "config.yaml")
		if rawCfg, rErr := os.ReadFile(remoteCfgPath); rErr == nil {
			if wErr := atomicfs.WriteFile(p.ConfigPath(), rawCfg, 0o644); wErr != nil {
				return nil, wErr
			}
			initializedNow = true
			p.Initialized = true
			if loaded, lErr := project.LoadConfig(p.ConfigPath()); lErr == nil {
				p.Config = loaded
			}
		} else {
			if _, iErr := p.Init(project.InitOptions{}); iErr == nil {
				initializedNow = true
			}
		}
	}
	gitignorePath := filepath.Join(p.Dir(), ".gitignore")
	if _, err := os.Stat(gitignorePath); errors.Is(err, fs.ErrNotExist) {
		_ = atomicfs.WriteFile(gitignorePath, []byte("# RepoWiki transient files\n.txn/\n.tmp-*\n"), 0o644)
	}

	for _, rel := range append(append([]string{}, added...), updated...) {
		rf := remoteFiles[rel]
		dst := filepath.Join(p.KnowledgeDir(), filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
			return nil, err
		}
		if err := atomicfs.WriteFile(dst, rf.data, 0o644); err != nil {
			return nil, err
		}
	}
	for _, rel := range deleted {
		dst := filepath.Join(p.KnowledgeDir(), filepath.FromSlash(rel))
		_ = os.Remove(dst)
	}

	remoteCat, _ := readCatalogJSON(filepath.Join(tmpDir, "catalog.json"))
	localCat, _ := readCatalogJSON(filepath.Join(p.StoreDir(), "catalog.json"))
	var finalCat *observe.CatalogPlan
	if remoteCat != nil {
		if localCat != nil && baseline != nil && baseline.Catalog != nil && !opts.Force {
			if merged, mErr := MergeCatalogThreeWay(baseline.Catalog, localCat, remoteCat); mErr == nil {
				finalCat = merged
			}
		}
		if finalCat == nil {
			finalCat = remoteCat
		}
		obsStore := observe.NewWorktreeStore(p.Home, filepath.Base(p.StateDir()))
		obsStore.SetPortableDir(p.StoreDir())
		obsStore.SetPortableAuthoritative(true)
		_ = obsStore.WriteCatalog(*finalCat)
	}

	if rm, rErr := ReadManifest(filepath.Join(tmpDir, ManifestFileName)); rErr == nil && rm != nil {
		_ = WriteManifest(ManifestPath(p.StoreDir()), *rm)
	}

	if cfg.ExcludeLocally {
		pattern := "/" + strings.TrimPrefix(strings.Trim(p.RelRoot(), "/")+"/"+project.DirName+"/", "/")
		_ = upsertExcludeBlock(filepath.Join(p.Git.CommonDir, "info", "exclude"), pattern)
	}

	finalFiles, _ := scanKnowledgeDir(p.KnowledgeDir())
	newBase := &SyncBaseline{
		TargetKey:        tKey,
		LastSyncedCommit: remoteHead,
		SyncedAt:         time.Now().UTC(),
		Catalog:          finalCat,
		Files:            toBaselineMap(finalFiles),
	}
	_ = saveBaseline(p.StateDir(), newBase)

	changed := len(added)+len(updated)+len(deleted) > 0 || initializedNow
	return &PullResult{
		OK:           true,
		Mode:         ModeGitBranch,
		Target:       remoteURL,
		Branch:       cfg.Branch,
		Changed:      changed,
		RemoteCommit: remoteHead,
		Pages:        len(finalFiles),
		Added:        added,
		Updated:      updated,
		Deleted:      deleted,
		Initialized:  initializedNow,
		Message:      fmt.Sprintf("已从分支 %s 拉取 %d 篇章节（新增 %d / 更新 %d / 删除 %d）", cfg.Branch, len(finalFiles), len(added), len(updated), len(deleted)),
	}, nil
}

func pullInRepo(ctx context.Context, p *project.Project, cfg EffectiveConfig, opts PullOptions) (*PullResult, error) {
	repo := p.Git
	branch := repo.Branch(ctx)
	if opts.DryRun {
		return &PullResult{
			OK:      true,
			Mode:    ModeInRepo,
			Branch:  branch,
			DryRun:  true,
			Pages:   countKnowledgeFiles(p.KnowledgeDir()),
			Message: fmt.Sprintf("预览：将在当前分支 %s 执行 git pull --ff-only 并刷新目录缓存", branch),
		}, nil
	}
	if _, err := repo.Run(ctx, "pull", "--ff-only"); err != nil {
		return &PullResult{
			OK:      false,
			Mode:    ModeInRepo,
			Branch:  branch,
			Pages:   countKnowledgeFiles(p.KnowledgeDir()),
			Message: fmt.Sprintf("拉取失败（可能存在分叉或本地未提交更改）：%v", err),
		}, nil
	}
	obsStore := observe.NewWorktreeStore(p.Home, filepath.Base(p.StateDir()))
	obsStore.SetPortableDir(p.StoreDir())
	obsStore.SetPortableAuthoritative(true)
	_, _ = obsStore.ReadCatalog()

	return &PullResult{
		OK:           true,
		Mode:         ModeInRepo,
		Branch:       branch,
		Changed:      true,
		RemoteCommit: repo.Head(ctx),
		Pages:        countKnowledgeFiles(p.KnowledgeDir()),
		Message:      fmt.Sprintf("已拉取分支 %s 并同步目录元数据", branch),
	}, nil
}

type scannedFile struct {
	data    []byte
	sha     string
	managed bool
}

type reconcileResult struct {
	changed         bool
	totalPages      int
	added           []string
	updated         []string
	deleted         []string
	preservedRemote []string
	conflicts       []string
	mirrorBack      map[string][]byte
	mergedCatalog   *observe.CatalogPlan
	finalFiles      map[string]scannedFile
}

func reconcileForPush(eng *engine.Engine, cfg EffectiveConfig, tmpDir string, baseline *SyncBaseline, manifest *Manifest) (*reconcileResult, error) {
	localFiles, err := scanKnowledgeDir(eng.P.KnowledgeDir())
	if err != nil {
		return nil, err
	}
	remoteKnowDir := filepath.Join(tmpDir, "knowledge")
	remoteFiles, err := scanKnowledgeDir(remoteKnowDir)
	if err != nil {
		return nil, err
	}

	res := &reconcileResult{
		mirrorBack: map[string][]byte{},
		finalFiles: map[string]scannedFile{},
	}
	allPaths := unionKeys(localFiles, remoteFiles)

	for _, rel := range allPaths {
		lf, hasLocal := localFiles[rel]
		rf, hasRemote := remoteFiles[rel]
		var bf BaselineFile
		hasBase := false
		if baseline != nil {
			bf, hasBase = baseline.Files[rel]
		}

		switch {
		case hasLocal && !hasRemote:
			if hasBase && lf.sha == bf.SHA256 {
				continue
			}
			res.added = append(res.added, rel)
			res.finalFiles[rel] = lf
			res.changed = true

		case !hasLocal && hasRemote:
			if hasBase && rf.sha == bf.SHA256 {
				res.deleted = append(res.deleted, rel)
				res.changed = true
				continue
			}
			res.preservedRemote = append(res.preservedRemote, rel)
			res.finalFiles[rel] = rf
			res.mirrorBack[rel] = rf.data

		case hasLocal && hasRemote:
			if lf.sha == rf.sha {
				res.finalFiles[rel] = lf
				continue
			}
			localChanged := !hasBase || lf.sha != bf.SHA256
			remoteChanged := !hasBase || rf.sha != bf.SHA256
			switch {
			case localChanged && !remoteChanged:
				res.updated = append(res.updated, rel)
				res.finalFiles[rel] = lf
				res.changed = true
			case !localChanged && remoteChanged:
				res.preservedRemote = append(res.preservedRemote, rel)
				res.finalFiles[rel] = rf
				res.mirrorBack[rel] = rf.data
			default:
				if lf.managed && rf.managed {
					res.updated = append(res.updated, rel)
					res.finalFiles[rel] = lf
					res.changed = true
				} else {
					res.conflicts = append(res.conflicts, rel)
				}
			}
		}
	}
	res.totalPages = len(res.finalFiles)
	if len(res.conflicts) > 0 {
		return res, nil
	}

	obsStore := observe.NewWorktreeStore(eng.P.Home, filepath.Base(eng.P.StateDir()))
	obsStore.SetPortableDir(eng.P.StoreDir())
	localCat, _ := obsStore.ReadCatalog()
	remoteCat, _ := readCatalogJSON(filepath.Join(tmpDir, "catalog.json"))
	var baseCat *observe.CatalogPlan
	if baseline != nil {
		baseCat = baseline.Catalog
	}
	if localCat != nil || remoteCat != nil {
		mergedCat, mErr := MergeCatalogThreeWay(baseCat, localCat, remoteCat)
		if mErr == nil {
			res.mergedCatalog = mergedCat
		}
	}

	_ = os.RemoveAll(remoteKnowDir)
	if err := os.MkdirAll(remoteKnowDir, 0o755); err != nil {
		return nil, err
	}
	for rel, sf := range res.finalFiles {
		dst := filepath.Join(remoteKnowDir, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
			return nil, err
		}
		if err := atomicfs.WriteFile(dst, sf.data, 0o644); err != nil {
			return nil, err
		}
	}

	if rawCfg, err := os.ReadFile(eng.P.ConfigPath()); err == nil {
		_ = atomicfs.WriteFile(filepath.Join(tmpDir, "config.yaml"), rawCfg, 0o644)
	}
	if res.mergedCatalog != nil {
		if data, err := json.MarshalIndent(res.mergedCatalog, "", "  "); err == nil {
			_ = atomicfs.WriteFile(filepath.Join(tmpDir, "catalog.json"), append(data, '\n'), 0o644)
		}
	}
	outManifest := *manifest
	outManifest.Pages = res.totalPages
	if res.mergedCatalog != nil && res.mergedCatalog.CatalogVersion > 0 {
		outManifest.CatalogVersion = res.mergedCatalog.CatalogVersion
	}
	_ = WriteManifest(filepath.Join(tmpDir, ManifestFileName), outManifest)

	readme := GenerateWikiREADME(eng.P.Name(), outManifest, res.mergedCatalog, res.finalFiles)
	_ = atomicfs.WriteFile(filepath.Join(tmpDir, "README.md"), []byte(readme), 0o644)
	return res, nil
}

func mirrorBackAndSaveBaseline(eng *engine.Engine, tmpDir, tKey, remoteHead string, rec *reconcileResult) error {
	for rel, data := range rec.mirrorBack {
		dst := filepath.Join(eng.P.KnowledgeDir(), filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
			return err
		}
		if err := atomicfs.WriteFile(dst, data, 0o644); err != nil {
			return err
		}
	}
	if rec.mergedCatalog != nil {
		obsStore := observe.NewWorktreeStore(eng.P.Home, filepath.Base(eng.P.StateDir()))
		obsStore.SetPortableDir(eng.P.StoreDir())
		_ = obsStore.WriteCatalog(*rec.mergedCatalog)
	}
	if rm, err := ReadManifest(filepath.Join(tmpDir, ManifestFileName)); err == nil && rm != nil {
		_ = WriteManifest(ManifestPath(eng.P.StoreDir()), *rm)
	}
	return saveBaseline(eng.P.StateDir(), &SyncBaseline{
		TargetKey:        tKey,
		LastSyncedCommit: remoteHead,
		SyncedAt:         time.Now().UTC(),
		Catalog:          rec.mergedCatalog,
		Files:            toBaselineMap(rec.finalFiles),
	})
}

// GenerateWikiREADME builds a browsable Markdown index for the dedicated Wiki branch
// so developers can read the documentation directly on Codeup / GitLab / Gitee web UI.
func GenerateWikiREADME(projectName string, manifest Manifest, cat *observe.CatalogPlan, files map[string]scannedFile) string {
	var b strings.Builder
	if projectName == "" {
		projectName = "Project"
	}
	fmt.Fprintf(&b, "# %s — RepoWiki\n\n", projectName)
	fmt.Fprintf(&b, "> Generated by RepoWiki")
	if manifest.Source.Branch != "" {
		fmt.Fprintf(&b, " · Source: `%s`", manifest.Source.Branch)
	}
	if manifest.Source.Commit != "" {
		fmt.Fprintf(&b, " @ `%s`", shortSHA(manifest.Source.Commit))
	}
	fmt.Fprintf(&b, " · Pages: %d\n\n", len(files))

	b.WriteString("## 目录 / Catalog\n\n")
	listed := map[string]bool{}
	if cat != nil && len(cat.Nodes) > 0 {
		for _, n := range cat.Nodes {
			rel := n.ID + ".md"
			if _, ok := files[rel]; !ok {
				continue
			}
			listed[rel] = true
			indent := strings.Repeat("  ", max(0, n.Level))
			title := n.Title
			if title == "" {
				title = n.ID
			}
			fmt.Fprintf(&b, "%s- [%s](knowledge/%s)\n", indent, title, rel)
		}
	}
	var extras []string
	for rel := range files {
		if !listed[rel] {
			extras = append(extras, rel)
		}
	}
	sort.Strings(extras)
	for _, rel := range extras {
		id := strings.TrimSuffix(rel, ".md")
		title := extractTitle(files[rel].data)
		if title == "" {
			title = id
		}
		fmt.Fprintf(&b, "- [%s](knowledge/%s)\n", title, rel)
	}
	return b.String()
}

func extractTitle(data []byte) string {
	text := string(bytes.ReplaceAll(data, []byte("\r\n"), []byte("\n")))
	if strings.HasPrefix(text, "---\n") {
		header := text[4:]
		if end := strings.Index(header, "\n---"); end >= 0 {
			header = header[:end]
		}
		for _, line := range strings.Split(header, "\n") {
			trimmed := strings.TrimSpace(line)
			if strings.HasPrefix(trimmed, "title:") {
				return strings.Trim(strings.TrimSpace(strings.TrimPrefix(trimmed, "title:")), `"'`)
			}
		}
	}
	return ""
}

func scanKnowledgeDir(dir string) (map[string]scannedFile, error) {
	out := map[string]scannedFile{}
	info, err := os.Stat(dir)
	if errors.Is(err, fs.ErrNotExist) {
		return out, nil
	}
	if err != nil {
		return nil, err
	}
	if !info.IsDir() {
		return out, nil
	}
	err = filepath.WalkDir(dir, func(p string, d fs.DirEntry, wErr error) error {
		if wErr != nil {
			return wErr
		}
		if d.Type()&fs.ModeSymlink != 0 {
			return nil
		}
		if d.IsDir() {
			if strings.HasPrefix(d.Name(), ".") && p != dir {
				return filepath.SkipDir
			}
			return nil
		}
		if strings.HasPrefix(d.Name(), ".") || !strings.HasSuffix(d.Name(), ".md") {
			return nil
		}
		rel, err := filepath.Rel(dir, p)
		if err != nil {
			return err
		}
		rel = filepath.ToSlash(rel)
		data, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		sum := sha256.Sum256(data)
		out[rel] = scannedFile{
			data:    data,
			sha:     hex.EncodeToString(sum[:]),
			managed: isManagedMarkdownBytes(data),
		}
		return nil
	})
	return out, err
}

func toBaselineMap(files map[string]scannedFile) map[string]BaselineFile {
	out := make(map[string]BaselineFile, len(files))
	for rel, sf := range files {
		out[rel] = BaselineFile{SHA256: sf.sha, Managed: sf.managed}
	}
	return out
}

func unionKeys(a, b map[string]scannedFile) []string {
	seen := map[string]bool{}
	var out []string
	for k := range a {
		if !seen[k] {
			seen[k] = true
			out = append(out, k)
		}
	}
	for k := range b {
		if !seen[k] {
			seen[k] = true
			out = append(out, k)
		}
	}
	sort.Strings(out)
	return out
}

func readCatalogJSON(path string) (*observe.CatalogPlan, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var cat observe.CatalogPlan
	if err := json.Unmarshal(data, &cat); err != nil {
		return nil, err
	}
	return &cat, nil
}

func headInDir(ctx context.Context, dir string) string {
	out, err := gitx.RunInDir(ctx, dir, "rev-parse", "--verify", "-q", "HEAD")
	if err != nil {
		return ""
	}
	return strings.TrimSpace(out)
}

func copyGitIdentity(ctx context.Context, srcRepo *gitx.Repo, dstDir string) {
	name := ""
	email := ""
	if srcRepo != nil {
		name = srcRepo.ConfigGet(ctx, "user.name")
		email = srcRepo.ConfigGet(ctx, "user.email")
	}
	if name == "" {
		name = "RepoWiki Sync"
	}
	if email == "" {
		email = "repowiki@local"
	}
	_, _ = gitx.RunInDir(ctx, dstDir, "config", "user.name", name)
	_, _ = gitx.RunInDir(ctx, dstDir, "config", "user.email", email)
}

func isNonFastForwardErr(err error) bool {
	if err == nil {
		return false
	}
	s := strings.ToLower(err.Error())
	return strings.Contains(s, "non-fast-forward") ||
		strings.Contains(s, "fetch first") ||
		strings.Contains(s, "failed to push some refs") ||
		strings.Contains(s, "rejected")
}

func isWikiPath(p, relRoot string) bool {
	p = strings.TrimPrefix(filepath.ToSlash(p), "./")
	prefix := ".rwiki/"
	if r := strings.Trim(filepath.ToSlash(relRoot), "/"); r != "" && r != "." {
		prefix = r + "/.rwiki/"
	}
	return strings.HasPrefix(p, prefix) || p == ".gitattributes"
}

func existingWikiPaths(p *project.Project) []string {
	prefix := ""
	if r := strings.Trim(filepath.ToSlash(p.RelRoot()), "/"); r != "" && r != "." {
		prefix = r + "/"
	}
	candidates := []string{
		prefix + ".rwiki/knowledge",
		prefix + ".rwiki/catalog.json",
		prefix + ".rwiki/manifest.json",
		prefix + ".rwiki/config.yaml",
		prefix + ".rwiki/.gitignore",
		".gitattributes",
	}
	var out []string
	for _, c := range candidates {
		abs := filepath.Join(p.Git.Top, filepath.FromSlash(c))
		if _, err := os.Stat(abs); err == nil {
			out = append(out, c)
		}
	}
	return out
}

func countKnowledgeFiles(dir string) int {
	files, err := scanKnowledgeDir(dir)
	if err != nil {
		return 0
	}
	return len(files)
}

func shortSHA(sha string) string {
	sha = strings.TrimSpace(sha)
	if len(sha) > 7 {
		return sha[:7]
	}
	return sha
}
