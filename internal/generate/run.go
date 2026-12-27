// Package generate runs knowledge tasks through an executor (the embedded
// model executor or an external coding agent) and publishes the validated
// results. The knowledge base is its own checkpoint: every task publishes
// one entry atomically, so an interrupted or failed run is resumed by running
// it again, and planning skips what is already done.
package generate

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"hash"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/edynasty/RepoWiki/internal/engine"
	"github.com/edynasty/RepoWiki/internal/evidence"
	"github.com/edynasty/RepoWiki/internal/flock"
	"github.com/edynasty/RepoWiki/internal/fsx"
	"github.com/edynasty/RepoWiki/internal/gitx"
	"github.com/edynasty/RepoWiki/internal/knowledge"
	"github.com/edynasty/RepoWiki/internal/llm"
	"github.com/edynasty/RepoWiki/internal/observe"
	"github.com/edynasty/RepoWiki/internal/plan"
	"github.com/edynasty/RepoWiki/internal/store"
)

// CodeSourceUnread reports a model that cited a file it did not read in this
// task. Only the embedded executor can check it (an external agent's tools
// are outside RepoWiki).
const CodeSourceUnread = "source_unread"

// Task statuses in a report.
const (
	StatusPublished = "published"
	StatusUnchanged = "unchanged"
	StatusRejected  = "rejected"
	StatusFailed    = "failed"
	StatusSkipped   = "skipped"
	StatusPlanned   = "planned"
)

// Options controls a run.
type Options struct {
	Executor Executor
	// Operation is "generate" or "update" (recorded in the run record).
	Operation string
	// Actions selects task actions to run (nil = all).
	Actions map[string]bool
	// Only restricts the run to these task ids.
	Only []string
	// MaxTasks stops scheduling after this many tasks (0 = all).
	MaxTasks    int
	Concurrency int
	// Repairs is the number of correction rounds after a rejection
	// (default 1).
	Repairs int
	DryRun  bool
	// Strategy selects parallel scheduling: "" / "prefix-affinity" (default),
	// "independent", or "module-group".
	Strategy string
	// ColdStartStaggerTimeout bounds how long sibling workers wait for W1's
	// first HTTP attempt or OMP turn (default 15s). No provider warmth is inferred.
	ColdStartStaggerTimeout time.Duration
	// Observer optionally receives structured runtime events.
	Observer *observe.Bus // belongs to this run and is sealed before final records are written
	// PriceOverrides optionally overrides reference price rates for Cost.
	PriceOverrides map[string]observe.PriceEntry
	// Subscription is the operator's explicit declaration for an Agent CLI.
	Subscription bool
	// PriceRoute is the effective API base URL or an explicitly named Agent route.
	PriceRoute string
	// OverviewFirst schedules the project overview task in the first wave
	// (progressive Qoder-style catalog-then-overview flow) so readers can
	// inspect the overview immediately while modules generate in parallel.
	OverviewFirst bool
	// ProgressiveCatalog enables Qoder-style multi-level LLM catalog planning
	// (Level 1 -> Level 2 -> Level 3 -> ...), streaming each level into
	// progress.json and persisting catalog.json for seamless Pause/Resume.
	ProgressiveCatalog bool
	// CatalogMaxDepth bounds progressive catalog expansion depth (default 3 =>
	// up to 4 levels: L1..L4).
	CatalogMaxDepth int
	// ReplanCatalog forces fresh progressive catalog planning even when a
	// completed catalog.json already exists for this worktree and language.
	ReplanCatalog bool
	// EvolveCatalog incrementally evolves a saved progressive catalog to mount
	// newly added uncovered modules and prune obsolete chapters without wiping
	// untouched existing entries.
	EvolveCatalog bool
	// CreateOnlyEvolved, when true alongside EvolveCatalog, creates ONLY the
	// chapters newly added by catalog evolution instead of backfilling
	// previously ungenerated/paused chapters.
	CreateOnlyEvolved bool
	// ForceIDs forces the named existing entry IDs to be refreshed even when
	// their source file hashes did not change (e.g. post-conflict regeneration).
	ForceIDs []string
	// NoEvolveCatalog keeps a saved progressive catalog frozen during
	// `update --create` instead of automatically evolving it on structural drift.
	NoEvolveCatalog bool
	// ContextTokens, MaxReadLines, and MaxToolBytes bound working context and
	// per-turn new input (run-wide constants so static prompt prefixes stay
	// 100% cacheable across tasks).
	ContextTokens int
	MaxReadLines  int
	MaxToolBytes  int
	// CustomPrompt holds optional operator-provided generation instructions
	// passed via trusted CLI flags (--prompt / --prompt-file) for catalog
	// planning and entry writing.
	CustomPrompt string
	// Progress receives one line per event (may be nil).
	Progress func(string)
}

// TaskReport is the outcome of one task.
type TaskReport struct {
	ID            string            `json:"id"`
	Action        string            `json:"action"`
	Status        string            `json:"status"`
	WorkerID      string            `json:"workerId,omitempty"`
	SessionID     string            `json:"sessionId,omitempty"`
	AffinityGroup string            `json:"affinityGroup,omitempty"`
	Attempts      int               `json:"attempts,omitempty"`
	Issues        []knowledge.Issue `json:"issues,omitempty"`
	Error         string            `json:"error,omitempty"`
	ErrorCode     string            `json:"errorCode,omitempty"`
	HTTPStatus    int               `json:"httpStatus,omitempty"`
	Seconds       float64           `json:"seconds,omitempty"`
}

// Report is a run's outcome.
type Report struct {
	Run       string `json:"run"`
	Operation string `json:"operation"`
	Executor  string `json:"executor"`
	// ProfileSource distinguishes user profile, built-in recommended default,
	// agent-native default, or legacy config.
	ProfileSource string `json:"profileSource,omitempty"`
	// RequestedModel and RequestedReasoningEffort record what RepoWiki
	// explicitly asked the executor to use (empty means native CLI default).
	RequestedModel           string `json:"requestedModel,omitempty"`
	RequestedReasoningEffort string `json:"requestedReasoningEffort,omitempty"`
	// ObservedModel records the model identifier actually returned by the API
	// or CLI JSONL stream, when reported; empty means unreported.
	ObservedModel string       `json:"observedModel,omitempty"`
	Started       time.Time    `json:"started"`
	Seconds       float64      `json:"seconds"`
	DryRun        bool         `json:"dryRun,omitempty"`
	Tasks         []TaskReport `json:"tasks"`
	Stats         llm.Stats    `json:"usage"`
	// BudgetNote explains honest metering limits when MaxTokens cannot be
	// strictly enforced mid-task (external agent CLIs).
	BudgetNote string `json:"budgetNote,omitempty"`
	// CatalogNote records non-fatal catalog evolution warnings (such as
	// evolution failure or an empty patch despite detected structural drift).
	CatalogNote string `json:"catalogNote,omitempty"`
	// Task outcome accounting: Planned == Published + Unchanged + Rejected + Failed + Skipped.
	Planned   int `json:"planned"`
	Published int `json:"published"`
	Unchanged int `json:"unchanged,omitempty"`
	Rejected  int `json:"rejected,omitempty"`
	Failed    int `json:"failed"`
	Skipped   int `json:"skipped,omitempty"`
	// Pending is the total number of planned tasks still remaining in the
	// project after this run completes (recomputed from the knowledge store so
	// partial runs can be resumed cleanly).
	Pending  int            `json:"pending,omitempty"`
	Coverage *plan.Coverage `json:"coverage,omitempty"`
	// Stopped explains why scheduling stopped early (budget, interrupt).
	Stopped string `json:"stopped,omitempty"`
	// Strategy records the active parallel scheduling strategy.
	Strategy string `json:"strategy,omitempty"`
	// Cost summarizes reference / conservative / subscription / unmeasured cost.
	Cost *observe.CostSummary `json:"cost,omitempty"`
	// Breakdown provides Task, Session, Worker, and Request usage snapshots.
	Breakdown        *llm.ScopeBreakdown      `json:"breakdown,omitempty"`
	Evidence         *observe.EvidenceReceipt `json:"evidence,omitempty"`
	TerminalSequence uint64                   `json:"-"`
}

// ErrRunActive reports another generate or update in progress.
var ErrRunActive = errors.New("another generate or update is running for this project")

// Run plans and executes knowledge tasks.
func Run(ctx context.Context, eng *engine.Engine, o Options) (*Report, error) {
	if o.Concurrency <= 0 {
		o.Concurrency = 2
	}
	if o.Repairs < 0 {
		o.Repairs = 0
	} else if o.Repairs == 0 {
		o.Repairs = 1
	}
	strategy := strings.TrimSpace(o.Strategy)
	if strategy == "" {
		strategy = SchedulePrefixAffinity
	}
	rep := &Report{Run: newRunID(), Operation: o.Operation, Started: time.Now().UTC(), DryRun: o.DryRun, Strategy: strategy, Tasks: []TaskReport{}}
	obsStore := observe.NewWorktreeStore(eng.P.Home, filepath.Base(eng.P.StateDir()))
	obsStore.SetPortableDir(eng.P.StoreDir())
	obsStore.SetPortableAuthoritative(eng.P.Config.SyncEnabled())
	if o.Executor != nil {
		rep.Executor = observe.SafeExecutorLabel(o.Executor.Name())
	}
	if !o.DryRun {
		state, err := obsStore.OpenState(true)
		if err != nil {
			return nil, err
		}
		lock, ok, err := flock.TryLockInRoot(state, "run.lock")
		state.Close()
		if err != nil {
			return nil, err
		}
		if !ok {
			return nil, ErrRunActive
		}
		defer lock.Unlock()
		defer func() { _ = lock.File().Truncate(0) }()
		writeHolder(lock, rep)
	}
	var commitShort, branchName string
	if eng.P.Git != nil {
		if h := strings.TrimSpace(eng.P.Git.Head(ctx)); h != "" {
			if len(h) > 7 {
				commitShort = h[:7]
			} else {
				commitShort = h
			}
		}
		branchName = strings.TrimSpace(eng.P.EffectiveBranch(ctx))
	}
	var reqModel, reqEffort, profSource, proto string
	if mp, ok := o.Executor.(MetaProvider); ok {
		meta := mp.Meta()
		reqModel = observe.SafeLabel(meta.RequestedModel)
		reqEffort = observe.SafeLabel(meta.RequestedReasoningEffort)
		profSource = observe.SafeLabel(meta.ProfileSource)
	}
	if me, ok := o.Executor.(*ModelExecutor); ok && me.Client != nil {
		proto = me.Client.Protocol()
	}
	progSnap := observe.ProgressSnapshot{
		RunID:     rep.Run,
		Operation: rep.Operation,
		Stage:     observe.StageInitializing,
		Message:   "正在初始化分析",
		Executor:  rep.Executor,
		Model:     reqModel,
		Language:  eng.P.Config.Language,
		Commit:    commitShort,
		Branch:    branchName,
		Active:    true,
		Started:   rep.Started,
		Tasks:     []observe.ProgressTask{},
	}
	if !o.DryRun {
		_ = obsStore.WriteProgress(progSnap)
	}
	p, err := eng.Plan(ctx, false)
	if err != nil {
		if !o.DryRun {
			now := time.Now().UTC()
			progSnap.Active = false
			progSnap.Stage = observe.StageFailed
			progSnap.Message = err.Error()
			progSnap.Finished = &now
			_ = obsStore.WriteProgress(progSnap)
		}
		return nil, err
	}

	// Build existing entry lookup so progressive catalog planning and resume
	// mark already-published entries accurately.
	existingSet := map[string]bool{}
	existingItems, _ := eng.Items()
	for _, it := range existingItems {
		if it.Err == nil && it.Entry != nil {
			existingSet[it.Entry.ID] = true
		}
	}

	catalogMeta := map[string]observe.CatalogNode{}
	var activeCatalog *observe.CatalogPlan
	var catalogNote string
	allPlanned := append([]plan.Task(nil), p.Tasks...)
	effectiveOnly := append([]string(nil), o.Only...)

	if (o.ProgressiveCatalog || o.EvolveCatalog || o.ReplanCatalog) && !o.DryRun {
		maxDepth := o.CatalogMaxDepth
		if maxDepth <= 0 {
			maxDepth = defaultCatalogMaxDepth
		}
		progSnap.CatalogMaxDepth = maxDepth + 1

		var cat *observe.CatalogPlan
		if !o.ReplanCatalog {
			if saved, readErr := obsStore.ReadCatalog(); readErr == nil && saved != nil && saved.Complete && saved.Language == eng.P.Config.Language && len(saved.Nodes) > 0 {
				cat = saved
			}
		}

		if cat == nil && !o.CreateOnlyEvolved && (o.Operation != "update" || o.Actions[plan.ActionCreate] || o.EvolveCatalog) {
			if completer, ok := o.Executor.(TextCompleter); ok {
				if projectFiles, fErr := eng.ProjectFiles(ctx); fErr == nil && len(projectFiles) > 0 {
					cacheKey := buildPromptCacheKey(eng.P.PromptCacheRoot(), eng.P.Name(), eng.P.Config.Language, rep.Executor, "catalog", o.CustomPrompt)
					plannedCat, cErr := PlanProgressiveCatalog(
						ctx,
						eng,
						projectFiles,
						p,
						completer,
						CatalogPlanOptions{
							MaxDepth:     maxDepth,
							Concurrency:  o.Concurrency,
							Language:     eng.P.Config.Language,
							Commit:       commitShort,
							CacheKey:     cacheKey,
							CustomPrompt: o.CustomPrompt,
						},
						func(depth int, message string, nodes []observe.CatalogNode) {
							progSnap.Stage = observe.StageCatalogPlanning
							progSnap.CatalogDepth = depth
							progSnap.CatalogMaxDepth = maxDepth + 1
							progSnap.CatalogPlanned = len(nodes)
							progSnap.Message = message
							liveTasks := make([]observe.ProgressTask, 0, len(nodes))
							seenLive := make(map[string]bool, len(nodes))
							for _, n := range nodes {
								seenLive[n.ID] = true
								st := "pending"
								act := plan.ActionCreate
								if existingSet[n.ID] {
									st = StatusPublished
									act = "existing"
								}
								liveTasks = append(liveTasks, observe.ProgressTask{
									ID:       n.ID,
									Title:    n.Title,
									Kind:     n.Kind,
									Action:   act,
									Phase:    n.Level + 1,
									ParentID: n.ParentID,
									Level:    n.Level,
									Order:    n.Order,
									Scope:    n.Scope,
									Read:     n.Read,
									Status:   st,
								})
							}
							for _, it := range existingItems {
								if it.Err == nil && it.Entry != nil && !seenLive[it.Entry.ID] {
									liveTasks = append(liveTasks, observe.ProgressTask{
										ID:     it.Entry.ID,
										Title:  it.Entry.Title,
										Kind:   string(it.Entry.Kind),
										Action: "existing",
										Phase:  0,
										Level:  strings.Count(it.Entry.ID, "/"),
										Scope:  it.Entry.Scope,
										Status: StatusPublished,
									})
								}
							}
							progSnap.Tasks = liveTasks
							_ = obsStore.WriteProgress(progSnap)
							if len(nodes) > 0 {
								_ = obsStore.WriteCatalog(observe.CatalogPlan{
									Language:   eng.P.Config.Language,
									Commit:     commitShort,
									MaxDepth:   maxDepth,
									BuiltDepth: depth,
									Complete:   false,
									Nodes:      nodes,
								})
							}
							if o.Progress != nil {
								o.Progress(message)
							}
						},
					)
					if cErr == nil && plannedCat != nil && len(plannedCat.Nodes) > 0 {
						cat = plannedCat
						_ = obsStore.WriteCatalog(*cat)
					} else if ctx.Err() != nil {
						now := time.Now().UTC()
						progSnap.Active = false
						progSnap.Stage = observe.StagePaused
						progSnap.Message = "目录规划已暂停"
						progSnap.Finished = &now
						_ = obsStore.WriteProgress(progSnap)
						return nil, ctx.Err()
					}
				}
			}
		}

		evolvedAdded := map[string]bool{}
		evolvedUpdated := map[string]bool{}
		evolvedRemoved := map[string]bool{}
		evolvedRefreshOverview := false

		// Incremental catalog evolution / single-entry semantic mounting when a
		// saved progressive catalog already exists.
		if cat != nil && len(cat.Nodes) > 0 && !o.ReplanCatalog {
			for _, n := range cat.Nodes {
				catalogMeta[n.ID] = n
			}
			if completer, ok := o.Executor.(TextCompleter); ok {
				if projectFiles, fErr := eng.ProjectFiles(ctx); fErr == nil && len(projectFiles) > 0 {
					drift := DetectCatalogDrift(cat, projectFiles, p)
					cacheKey := buildPromptCacheKey(eng.P.PromptCacheRoot(), eng.P.Name(), eng.P.Config.Language, rep.Executor, "catalog", o.CustomPrompt)

					if len(effectiveOnly) > 0 {
						// Single-entry semantic mounting: if --only targets a
						// baseline module (e.g. modules/mcphub) not yet in
						// catalog.json and genuinely uncovered by existing
						// chapters, mount it into the semantic catalog instead
						// of falling back to raw modules/*.
						modByID := make(map[string]plan.Module, len(p.Modules))
						for _, m := range p.Modules {
							modByID[m.ID] = m
						}
						var mountTargets []plan.Module
						mountSet := map[string]bool{}
						for _, id := range effectiveOnly {
							if _, inCat := catalogMeta[id]; inCat {
								continue
							}
							mod, isMod := modByID[id]
							if !isMod {
								continue
							}
							if _, covered := FindCatalogCoveringNode(cat, projectFiles, mod); covered {
								continue
							}
							mountTargets = append(mountTargets, mod)
							mountSet[id] = true
						}
						if len(mountTargets) > 0 {
							progSnap.Stage = observe.StageCatalogPlanning
							progSnap.Message = "正在将新增模块挂载到现有目录..."
							_ = obsStore.WriteProgress(progSnap)
							if o.Progress != nil {
								o.Progress(progSnap.Message)
							}
							evRes, evErr := EvolveProgressiveCatalog(ctx, eng, cat, projectFiles, p, drift, completer, CatalogEvolutionOptions{
								CatalogPlanOptions: CatalogPlanOptions{
									MaxDepth:     maxDepth,
									Concurrency:  o.Concurrency,
									Language:     eng.P.Config.Language,
									Commit:       commitShort,
									CacheKey:     cacheKey,
									CustomPrompt: o.CustomPrompt,
								},
								TargetModules: mountTargets,
								AllowRemovals: false,
							})
							if evErr == nil && evRes != nil && evRes.Catalog != nil && (len(evRes.AddedIDs) > 0 || len(evRes.UpdatedIDs) > 0) {
								cat = evRes.Catalog
								_ = obsStore.WriteCatalog(*cat)
								remapped := make([]string, 0, len(effectiveOnly)+len(evRes.AddedIDs)+len(evRes.UpdatedIDs))
								seenOnly := map[string]bool{}
								for _, id := range effectiveOnly {
									if !mountSet[id] && !seenOnly[id] {
										seenOnly[id] = true
										remapped = append(remapped, id)
									}
								}
								for _, id := range evRes.AddedIDs {
									if !seenOnly[id] {
										seenOnly[id] = true
										remapped = append(remapped, id)
									}
								}
								for _, id := range evRes.UpdatedIDs {
									evolvedUpdated[id] = true
									if !seenOnly[id] {
										seenOnly[id] = true
										remapped = append(remapped, id)
									}
								}
								effectiveOnly = remapped
							} else if ctx.Err() != nil {
								now := time.Now().UTC()
								progSnap.Active = false
								progSnap.Stage = observe.StagePaused
								progSnap.Message = "目录演进已暂停"
								progSnap.Finished = &now
								_ = obsStore.WriteProgress(progSnap)
								return nil, ctx.Err()
							} else if evErr != nil {
								catalogNote = fmt.Sprintf("目录增量演进失败，继续更新已有章节：%v", evErr)
								progSnap.Message = catalogNote
								_ = obsStore.WriteProgress(progSnap)
								if o.Progress != nil {
									o.Progress(catalogNote)
								}
							} else if evRes != nil {
								catalogNote = "目录增量演进未产生目录变更（模型未返回可挂载的新增/扩展项）"
								progSnap.Message = catalogNote
								_ = obsStore.WriteProgress(progSnap)
								if o.Progress != nil {
									o.Progress(catalogNote)
								}
							}
						}
					} else if drift.HasChanges() && (o.EvolveCatalog || (o.Operation == "update" && o.Actions[plan.ActionCreate] && !o.NoEvolveCatalog)) {
						progSnap.Stage = observe.StageCatalogPlanning
						progSnap.Message = "检测到目录结构变化，正在增量演进目录..."
						_ = obsStore.WriteProgress(progSnap)
						if o.Progress != nil {
							o.Progress(progSnap.Message)
						}
						evRes, evErr := EvolveProgressiveCatalog(ctx, eng, cat, projectFiles, p, drift, completer, CatalogEvolutionOptions{
							CatalogPlanOptions: CatalogPlanOptions{
								MaxDepth:     maxDepth,
								Concurrency:  o.Concurrency,
								Language:     eng.P.Config.Language,
								Commit:       commitShort,
								CacheKey:     cacheKey,
								CustomPrompt: o.CustomPrompt,
							},
							AllowRemovals: true,
						})
						if evErr == nil && evRes != nil && evRes.Catalog != nil && (len(evRes.AddedIDs) > 0 || len(evRes.UpdatedIDs) > 0 || len(evRes.RemovedIDs) > 0) {
							cat = evRes.Catalog
							_ = obsStore.WriteCatalog(*cat)
							for _, id := range evRes.AddedIDs {
								evolvedAdded[id] = true
							}
							for _, id := range evRes.UpdatedIDs {
								evolvedUpdated[id] = true
							}
							for _, id := range evRes.RemovedIDs {
								evolvedRemoved[id] = true
							}
							if evRes.OverviewDirty && existingSet["overview"] {
								evolvedRefreshOverview = true
							}
						} else if ctx.Err() != nil {
							now := time.Now().UTC()
							progSnap.Active = false
							progSnap.Stage = observe.StagePaused
							progSnap.Message = "目录演进已暂停"
							progSnap.Finished = &now
							_ = obsStore.WriteProgress(progSnap)
							return nil, ctx.Err()
						} else if evErr != nil {
							catalogNote = fmt.Sprintf("目录增量演进失败，继续更新已有章节：%v", evErr)
							progSnap.Message = catalogNote
							_ = obsStore.WriteProgress(progSnap)
							if o.Progress != nil {
								o.Progress(catalogNote)
							}
						} else if evRes != nil {
							catalogNote = "目录增量演进未产生目录变更（模型未返回可挂载的新增/扩展项）"
							progSnap.Message = catalogNote
							_ = obsStore.WriteProgress(progSnap)
							if o.Progress != nil {
								o.Progress(catalogNote)
							}
						}
					}
				}
			}
		}

		if cat != nil && len(cat.Nodes) > 0 {
			activeCatalog = cat
			catalogMeta = make(map[string]observe.CatalogNode, len(cat.Nodes))
			for _, n := range cat.Nodes {
				catalogMeta[n.ID] = n
			}
			// When explicit --only targets or --replan-catalog are given, allow
			// regenerating even already-existing nodes from the catalog. Also
			// allow scope-updated nodes and overview (when L0 changed) to run.
			skipExisting := map[string]bool{}
			if len(effectiveOnly) == 0 && !o.ReplanCatalog {
				for id := range existingSet {
					if evolvedUpdated[id] || (evolvedRefreshOverview && id == "overview") {
						continue
					}
					skipExisting[id] = true
				}
			}
			catTasks := CatalogToTasks(cat, skipExisting)
			// When regenerating or extending an entry that already exists on
			// disk, mark it ActionRefresh/ActionExtend so publication uses the
			// current revision instead of failing with a create-conflict.
			filteredCatTasks := make([]plan.Task, 0, len(catTasks))
			for i := range catTasks {
				if existingSet[catTasks[i].ID] {
					if evolvedUpdated[catTasks[i].ID] {
						catTasks[i].Action = plan.ActionExtend
					} else {
						catTasks[i].Action = plan.ActionRefresh
					}
					filteredCatTasks = append(filteredCatTasks, catTasks[i])
					continue
				}
				if o.CreateOnlyEvolved && !evolvedAdded[catTasks[i].ID] {
					continue
				}
				filteredCatTasks = append(filteredCatTasks, catTasks[i])
			}
			catTasks = filteredCatTasks
			// Preserve refresh/extend tasks detected by the baseline planner.
			seenTask := make(map[string]bool, len(catTasks))
			for _, ct := range catTasks {
				seenTask[ct.ID] = true
			}
			for _, bt := range p.Tasks {
				if (bt.Action == plan.ActionRefresh || bt.Action == plan.ActionExtend) && !seenTask[bt.ID] && !evolvedRemoved[bt.ID] {
					catTasks = append(catTasks, bt)
					seenTask[bt.ID] = true
				}
			}
			allPlanned = catTasks
		}
	}

	// Ensure forced-regeneration entry IDs (e.g. from AI-managed merge conflicts)
	// are always scheduled for refresh even if source hashes appear unchanged.
	if len(o.ForceIDs) > 0 {
		seenPlanned := make(map[string]bool, len(allPlanned))
		for _, t := range allPlanned {
			seenPlanned[t.ID] = true
		}
		existingByID := make(map[string]*engine.Item, len(existingItems))
		for _, it := range existingItems {
			if it.Err == nil && it.Entry != nil {
				existingByID[it.Entry.ID] = it
			}
		}
		for _, fid := range o.ForceIDs {
			fid = strings.TrimSpace(fid)
			if fid == "" || seenPlanned[fid] {
				continue
			}
			it, ok := existingByID[fid]
			if !ok {
				continue
			}
			seenPlanned[fid] = true
			allPlanned = append(allPlanned, plan.Task{
				ID:     it.Entry.ID,
				Kind:   it.Entry.Kind,
				Action: plan.ActionRefresh,
				Phase:  1,
				Title:  it.Entry.Title,
				Scope:  it.Entry.Scope,
				Read:   it.Entry.SourcePaths(),
			})
		}
	}

	if o.OverviewFirst {
		for i := range allPlanned {
			if allPlanned[i].ID == "overview" && allPlanned[i].Phase > 0 {
				allPlanned[i].Phase = 0
			}
		}
		sort.SliceStable(allPlanned, func(i, j int) bool { return allPlanned[i].Phase < allPlanned[j].Phase })
	}
	rep.CatalogNote = catalogNote
	selectOpts := o
	selectOpts.Only = effectiveOnly
	tasks := selectTasks(allPlanned, selectOpts)
	rep.Planned = len(tasks)
	if o.DryRun || len(tasks) == 0 {
		for _, t := range tasks {
			rep.Tasks = append(rep.Tasks, TaskReport{ID: t.ID, Action: t.Action, Status: StatusPlanned})
		}
		rep.Pending = len(p.Tasks)
		cov := p.Coverage
		rep.Coverage = &cov
		rep.Seconds = time.Since(rep.Started).Seconds()
		if !o.DryRun && len(tasks) == 0 {
			now := time.Now().UTC()
			progSnap.Active = false
			progSnap.Stage = observe.StageCompleted
			progSnap.Message = "知识库已是最新"
			if catalogNote != "" {
				progSnap.Message = catalogNote
			}
			progSnap.Finished = &now
			_ = obsStore.WriteProgress(progSnap)
		}
		return rep, nil
	}

	bus := o.Observer
	if bus == nil {
		bus = observe.NewBus(observe.BusDefaults{})
	}
	bus.SetDefaults(observe.BusDefaults{
		RunID:           rep.Run,
		Executor:        rep.Executor,
		RequestedModel:  reqModel,
		ReasoningEffort: reqEffort,
		Protocol:        proto,
	})
	ew, ewErr := obsStore.InitRun(observe.RunMeta{
		RunID:                    rep.Run,
		Operation:                rep.Operation,
		Executor:                 rep.Executor,
		ProfileSource:            profSource,
		RequestedModel:           reqModel,
		RequestedReasoningEffort: reqEffort,
		Protocol:                 proto,
		Concurrency:              o.Concurrency,
		Status:                   "running",
		Started:                  rep.Started,
		Planned:                  rep.Planned,
	})
	var recorded <-chan observe.EvidenceReceipt
	if ewErr == nil {
		recorded = bus.Record(ew)
	}

	coldGate := newColdPrefixGate(o.ColdStartStaggerTimeout)
	progTasks := make([]observe.ProgressTask, 0, len(tasks))
	plannedSet := make(map[string]bool, len(tasks))
	for idx, t := range tasks {
		plannedSet[t.ID] = true
		pt := observe.ProgressTask{
			ID:     t.ID,
			Title:  t.Title,
			Kind:   string(t.Kind),
			Action: t.Action,
			Phase:  t.Phase,
			Level:  strings.Count(t.ID, "/"),
			Order:  idx + 1,
			Scope:  t.Scope,
			Read:   t.Read,
			Status: "pending",
		}
		if cm, ok := catalogMeta[t.ID]; ok {
			pt.ParentID = cm.ParentID
			pt.Level = cm.Level
			pt.Order = cm.Order
		}
		progTasks = append(progTasks, pt)
	}
	// Include already-published entries when running a full/resumed generation so
	// the progressive catalog reflects cumulative completion (e.g. 5/24 -> 24/24).
	if len(o.Only) == 0 {
		for _, it := range existingItems {
			if it.Err != nil || it.Entry == nil || plannedSet[it.Entry.ID] {
				continue
			}
			pt := observe.ProgressTask{
				ID:     it.Entry.ID,
				Title:  it.Entry.Title,
				Kind:   string(it.Entry.Kind),
				Action: "existing",
				Phase:  0,
				Level:  strings.Count(it.Entry.ID, "/"),
				Scope:  it.Entry.Scope,
				Status: StatusPublished,
			}
			if cm, ok := catalogMeta[it.Entry.ID]; ok {
				pt.ParentID = cm.ParentID
				pt.Level = cm.Level
				pt.Order = cm.Order
			}
			progTasks = append(progTasks, pt)
		}
	}
	sort.SliceStable(progTasks, func(i, j int) bool {
		if progTasks[i].Order != progTasks[j].Order {
			return progTasks[i].Order < progTasks[j].Order
		}
		return progTasks[i].ID < progTasks[j].ID
	})
	progSnap.Stage = observe.StageCatalogPlanning
	progSnap.CatalogPlanned = len(progTasks)
	progSnap.Message = "目录规划完成，准备生成文档"
	progSnap.Tasks = progTasks
	_ = obsStore.WriteProgress(progSnap)

	r := &runner{
		eng:            eng,
		o:              o,
		rep:            rep,
		writes:         newRunWrites(eng, tasks),
		projectContext: buildStableProjectContext(p, activeCatalog),
		catalogMeta:    catalogMeta,
		bus:            bus,
		coldGate:       coldGate,
		obsStore:       obsStore,
		prog:           progSnap,
	}
	r.promptCacheKey = buildPromptCacheKey(eng.P.PromptCacheRoot(), eng.P.Name(), eng.P.Config.Language, rep.Executor, r.projectContext, o.CustomPrompt)
	if oa, ok := o.Executor.(ObserverAware); ok {
		oa.SetObserver(bus)
		defer oa.SetObserver(nil)
	}
	r.emit(observe.Event{
		Type:   observe.EventRunStarted,
		Status: "running",
		Meta: map[string]any{
			"operation":   rep.Operation,
			"planned":     rep.Planned,
			"concurrency": o.Concurrency,
			"strategy":    strategy,
		},
	})
	r.setProgressStage(observe.StageGenerating, "正在生成文档")
	r.say("run %s: %d tasks with %s", rep.Run, len(tasks), rep.Executor)
	// Phases run in order: later entries (architecture, overview) build on
	// the earlier ones (modules).
	byPhase := map[int][]plan.Task{}
	var phases []int
	for _, t := range tasks {
		if _, ok := byPhase[t.Phase]; !ok {
			phases = append(phases, t.Phase)
		}
		byPhase[t.Phase] = append(byPhase[t.Phase], t)
	}
	sort.Ints(phases)
	for _, ph := range phases {
		if r.stopped() != "" {
			break
		}
		r.runPhaseAffinity(ctx, byPhase[ph], strategy)
	}
	for _, t := range tasks {
		if !r.done(t.ID) {
			rep.Tasks = append(rep.Tasks, TaskReport{ID: t.ID, Action: t.Action, Status: StatusSkipped})
			r.emit(observe.Event{Type: observe.EventTaskSkipped, TaskID: t.ID, Status: StatusSkipped})
			r.updateProgressTask(t.ID, StatusSkipped, "", 0, "")
		}
	}
	rep.Stats = o.Executor.Meter().Stats()
	bd := o.Executor.Meter().Breakdown()
	if len(bd.Tasks) > 0 || len(bd.Sessions) > 0 || len(bd.Workers) > 0 || len(bd.Requests) > 0 {
		rep.Breakdown = &bd
	}
	if mp, ok := o.Executor.(MetaProvider); ok {
		meta := mp.Meta()
		rep.ProfileSource = observe.SafeLabel(meta.ProfileSource)
		rep.RequestedModel = observe.SafeLabel(meta.RequestedModel)
		rep.RequestedReasoningEffort = observe.SafeLabel(meta.RequestedReasoningEffort)
		rep.ObservedModel = observe.SafeLabel(meta.ObservedModel)
	}
	if o.PriceRoute == "" {
		if exec, ok := o.Executor.(*ModelExecutor); ok {
			o.PriceRoute = exec.Client.PriceRoute()
		}
	}
	cost := EstimateRunCost(rep.Stats, bd.Requests, o.PriceRoute, o.Subscription, o.PriceOverrides)
	rep.Cost = &cost
	if b := o.Executor.Meter().Budget(); b.MaxTokens > 0 {
		switch rep.Stats.TokenMetering {
		case llm.MeteringUnmeasured:
			rep.BudgetNote = "token usage is unmeasured for this external agent CLI; max_tokens cannot be enforced (use max_requests or --max-tasks)"
		case llm.MeteringObserved:
			rep.BudgetNote = "token usage is observed post-hoc from the external agent CLI; max_tokens is checked between tasks, not strictly enforced mid-task"
		case llm.MeteringEstimated, llm.MeteringExact:
			if rep.Stats.BudgetUncertain {
				rep.BudgetNote = "provider usage is uncertain; further requests are stopped"
			} else if rep.Stats.Estimated {
				rep.BudgetNote = "incomplete provider usage was charged at least the reserved token allowance; totals are not confirmed billing"
			}
		}
	}
	rep.Seconds = time.Since(rep.Started).Seconds()
	rep.Stopped = r.stopped()
	for _, t := range rep.Tasks {
		switch t.Status {
		case StatusPublished:
			rep.Published++
		case StatusUnchanged:
			rep.Unchanged++
		case StatusRejected:
			rep.Rejected++
		case StatusFailed:
			rep.Failed++
		case StatusSkipped:
			rep.Skipped++
		}
	}
	// Recompute post-run remaining work and module coverage using an uncancelled
	// short-timeout context so interrupted/budget-stopped partial runs still
	// report accurate resumption state.
	eng.Reset()
	planCtx, planCancel := context.WithTimeout(context.WithoutCancel(ctx), 15*time.Second)
	if after, perr := eng.Plan(planCtx, false); perr == nil && after != nil {
		rep.Pending = len(after.Tasks)
		cov := after.Coverage
		rep.Coverage = &cov
	}
	planCancel()

	runEvType := observe.EventRunCompleted
	runStatus := "completed"
	switch {
	case rep.Stopped == "interrupted":
		runEvType = observe.EventRunInterrupted
		runStatus = "interrupted"
	case rep.Stopped != "" || rep.Failed > 0 || rep.Rejected > 0:
		runEvType = observe.EventRunFailed
		runStatus = "failed"
	}
	budSnap := o.Executor.Meter().BudgetSnapshot()
	terminal := bus.Emit(observe.Event{
		Type:          runEvType,
		ObservedModel: rep.ObservedModel,
		Status:        runStatus,
		DurationMs:    int64(rep.Seconds * 1000),
		Budget:        &budSnap,
		Meta: map[string]any{
			"planned":   rep.Planned,
			"published": rep.Published,
			"unchanged": rep.Unchanged,
			"rejected":  rep.Rejected,
			"failed":    rep.Failed,
			"skipped":   rep.Skipped,
			"stopped":   rep.Stopped,
		},
	})
	bus.Close()
	evidence := observe.EvidenceReceipt{Events: "unavailable", EventError: "events_open_failed"}
	if recorded != nil {
		select {
		case evidence = <-recorded:
		default:
			evidence = observe.EvidenceReceipt{Events: "incomplete", EventError: "events_drain_timeout"}
		}
	}
	rep.Evidence = &evidence
	finished := time.Now().UTC()
	finalStage := observe.StageCompleted
	finalMsg := "生成完成"
	if rep.CatalogNote != "" {
		finalMsg = rep.CatalogNote
	}
	switch {
	case rep.Stopped == "interrupted":
		finalStage = observe.StagePaused
		finalMsg = "已暂停，可继续生成剩余页面"
	case rep.Stopped != "" || rep.Failed > 0 || rep.Rejected > 0:
		finalStage = observe.StageFailed
		if rep.Stopped != "" {
			finalMsg = rep.Stopped
		} else {
			finalMsg = fmt.Sprintf("完成 %d 篇，失败 %d 篇", rep.Published+rep.Unchanged, rep.Failed+rep.Rejected)
		}
	}
	r.finishProgress(finalStage, finalMsg, rep.Stopped, rep.ObservedModel, finished)
	if err := obsStore.WriteSummary(rep.Run, rep, &observe.RunMeta{
		RunID:                    rep.Run,
		Operation:                rep.Operation,
		Executor:                 rep.Executor,
		ProfileSource:            rep.ProfileSource,
		RequestedModel:           rep.RequestedModel,
		ObservedModel:            rep.ObservedModel,
		RequestedReasoningEffort: rep.RequestedReasoningEffort,
		Protocol:                 proto,
		Concurrency:              o.Concurrency,
		Status:                   runStatus,
		Started:                  rep.Started,
		Finished:                 &finished,
		Seconds:                  rep.Seconds,
		Planned:                  rep.Planned,
		Published:                rep.Published,
		Unchanged:                rep.Unchanged,
		Rejected:                 rep.Rejected,
		Failed:                   rep.Failed,
		Skipped:                  rep.Skipped,
		Stopped:                  rep.Stopped,
		CacheHitRate:             rep.Stats.OverallCacheHitRate,
		CacheTelemetry:           rep.Stats.CacheTelemetry,
		Cost:                     rep.Cost,
		Evidence:                 rep.Evidence,
	}); err != nil && evidence.RecordsError == "" {
		evidence.RecordsError = "run_records_unavailable"
	}
	rep.TerminalSequence = terminal.Sequence
	return rep, nil
}

func selectTasks(all []plan.Task, o Options) []plan.Task {
	only := map[string]bool{}
	for _, id := range o.Only {
		only[id] = true
	}
	var out []plan.Task
	for _, t := range all {
		if len(only) > 0 && !only[t.ID] {
			continue
		}
		if o.Actions != nil && !o.Actions[t.Action] {
			continue
		}
		out = append(out, t)
		if o.MaxTasks > 0 && len(out) >= o.MaxTasks {
			break
		}
	}
	return out
}

type runner struct {
	eng *engine.Engine
	o   Options
	rep *Report

	engMu sync.Mutex // the engine is not safe for concurrent use
	mu    sync.Mutex
	stop  string
	ids   map[string]bool
	// writes tracks the entry files this run publishes (see RunWrites).
	writes *RunWrites
	// projectContext and promptCacheKey are frozen once per run from
	// deterministic, task-independent project metadata (no run/worker IDs or
	// timestamps) so all tasks share an identical static prompt prefix.
	projectContext string
	promptCacheKey string
	catalogMeta    map[string]observe.CatalogNode
	bus            *observe.Bus
	coldGate       *coldPrefixGate
	obsStore       *observe.Store
	progMu         sync.Mutex
	prog           observe.ProgressSnapshot
	sessionSeq     atomic.Uint64
}

func (r *runner) setProgressStage(stage, message string) {
	if r.obsStore == nil {
		return
	}
	r.progMu.Lock()
	r.prog.Stage = stage
	r.prog.Message = message
	r.syncProgressStatsLocked()
	snap := r.cloneProgressLocked()
	r.progMu.Unlock()
	_ = r.obsStore.WriteProgress(snap)
}

func (r *runner) updateProgressTask(id, status, workerID string, durMs int64, errMsg string) {
	if r.obsStore == nil {
		return
	}
	r.progMu.Lock()
	for i := range r.prog.Tasks {
		if r.prog.Tasks[i].ID == id {
			r.prog.Tasks[i].Status = status
			if workerID != "" {
				r.prog.Tasks[i].WorkerID = workerID
			}
			if durMs > 0 {
				r.prog.Tasks[i].DurationMs = durMs
			}
			if errMsg != "" {
				r.prog.Tasks[i].Error = errMsg
			}
			break
		}
	}
	r.syncProgressStatsLocked()
	snap := r.cloneProgressLocked()
	r.progMu.Unlock()
	_ = r.obsStore.WriteProgress(snap)
}

func (r *runner) finishProgress(stage, message, stopped, observedModel string, finished time.Time) {
	if r.obsStore == nil {
		return
	}
	r.progMu.Lock()
	r.prog.Stage = stage
	r.prog.Message = message
	r.prog.Stopped = stopped
	if observedModel != "" {
		r.prog.Model = observedModel
	}
	r.prog.Active = false
	r.prog.Finished = &finished
	r.syncProgressStatsLocked()
	snap := r.cloneProgressLocked()
	r.progMu.Unlock()
	_ = r.obsStore.WriteProgress(snap)
}

func (r *runner) syncProgressStatsLocked() {
	if r.o.Executor == nil || r.o.Executor.Meter() == nil {
		return
	}
	st := r.o.Executor.Meter().Stats()
	r.prog.InputTokens = st.PromptTokens
	r.prog.CachedTokens = st.CachedTokens
	r.prog.OutputTokens = st.CompletionTokens
	if st.OverallCacheHitRate != nil {
		v := *st.OverallCacheHitRate
		r.prog.CacheHitRate = &v
	}
}

func (r *runner) cloneProgressLocked() observe.ProgressSnapshot {
	snap := r.prog
	snap.Tasks = append([]observe.ProgressTask(nil), r.prog.Tasks...)
	return snap
}

func (r *runner) emit(ev observe.Event) {
	if r.bus != nil {
		r.bus.Emit(ev)
	}
}

func (r *runner) say(format string, args ...any) {
	if r.o.Progress != nil {
		r.o.Progress(fmt.Sprintf(format, args...))
	}
}

func (r *runner) stopped() string {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.stop
}

func (r *runner) setStop(reason string) {
	r.mu.Lock()
	if r.stop == "" {
		r.stop = reason
	}
	r.mu.Unlock()
}

func (r *runner) done(id string) bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.ids[id]
}

func (r *runner) record(tr TaskReport) {
	r.mu.Lock()
	if r.ids == nil {
		r.ids = map[string]bool{}
	}
	r.ids[tr.ID] = true
	r.rep.Tasks = append(r.rep.Tasks, tr)
	r.mu.Unlock()
	line := fmt.Sprintf("%-9s %s", tr.Status, tr.ID)
	if tr.Error != "" {
		line += ": " + tr.Error
	} else if len(tr.Issues) > 0 && tr.Status == StatusRejected {
		line += ": " + tr.Issues[0].String()
	}
	r.say("%s", line)
}

func (r *runner) runTask(ctx context.Context, t plan.Task, workerID string) (tr TaskReport) {
	start := time.Now()
	sessID := fmt.Sprintf("sess-%d", r.sessionSeq.Add(1))
	affGroup := taskAffinityGroup(t)
	tr = TaskReport{ID: t.ID, Action: t.Action, WorkerID: workerID, SessionID: sessID, AffinityGroup: affGroup}
	defer func() {
		tr.Seconds = time.Since(start).Round(time.Millisecond).Seconds()
		durMs := time.Since(start).Milliseconds()
		r.emit(observe.Event{Type: observe.EventSessionCompleted, TaskID: t.ID, WorkerID: workerID, SessionID: sessID, Status: tr.Status, DurationMs: durMs})
		switch tr.Status {
		case StatusPublished, StatusUnchanged:
			r.emit(observe.Event{Type: observe.EventTaskCompleted, TaskID: t.ID, WorkerID: workerID, SessionID: sessID, Status: tr.Status, DurationMs: durMs})
			r.updateProgressTask(t.ID, tr.Status, workerID, durMs, "")
		case StatusRejected:
			r.emit(observe.Event{Type: observe.EventTaskRejected, TaskID: t.ID, WorkerID: workerID, SessionID: sessID, Status: tr.Status, DurationMs: durMs, ErrorCode: tr.ErrorCode})
			r.updateProgressTask(t.ID, tr.Status, workerID, durMs, tr.Error)
		default:
			r.emit(observe.Event{Type: observe.EventTaskFailed, TaskID: t.ID, WorkerID: workerID, SessionID: sessID, Status: tr.Status, DurationMs: durMs, ErrorCode: tr.ErrorCode, HTTPStatus: tr.HTTPStatus, Message: tr.Error})
			r.updateProgressTask(t.ID, tr.Status, workerID, durMs, tr.Error)
		}
	}()

	r.emit(observe.Event{Type: observe.EventTaskStarted, TaskID: t.ID, WorkerID: workerID, SessionID: sessID, Status: "running", Meta: map[string]any{"action": t.Action, "affinity_group": affGroup}})
	r.emit(observe.Event{Type: observe.EventSessionStarted, TaskID: t.ID, WorkerID: workerID, SessionID: sessID, Status: "started"})
	r.updateProgressTask(t.ID, "running", workerID, 0, "")

	req, rev, snapshot := r.prepare(ctx, t)
	log := &ReadLog{}
	sess := r.o.Executor.Begin(req, log)
	taskCtx := llm.WithRequestScope(ctx, llm.RequestScope{
		RunID:        r.rep.Run,
		TaskID:       t.ID,
		SessionID:    sessID,
		WorkerID:     workerID,
		PrefixFamily: r.promptCacheKey,
	})
	if r.coldGate != nil && workerID == "W1" {
		taskCtx = llm.WithAttemptSettled(taskCtx, r.coldGate.Release)
	}
	reply, err := sess.Draft(taskCtx)
	tr.Attempts = 1
	var targetRepair *targetedRepairContext
	for {
		if err != nil {
			return r.fail(tr, err)
		}
		r.emit(observe.Event{Type: observe.EventValidationStarted, TaskID: t.ID, WorkerID: workerID, SessionID: sessID, Status: "validating"})
		res, parsedDraft, issues, serr := r.submitAttempt(ctx, t, reply, rev, snapshot, log, req.carried, targetRepair)
		if serr == nil {
			tr.Issues = reportIssues(issues)
			tr.Status = StatusPublished
			if res != nil && len(res.Items) == 1 && res.Items[0].Action == "unchanged" {
				tr.Status = StatusUnchanged
			}
			r.emit(observe.Event{Type: observe.EventValidationCompleted, TaskID: t.ID, WorkerID: workerID, SessionID: sessID, Status: "passed"})
			r.emit(observe.Event{Type: observe.EventPublicationCompleted, TaskID: t.ID, WorkerID: workerID, SessionID: sessID, Status: tr.Status})
			return tr
		}
		targetedMsg, nextTarget, useTargeted := planTargetedRepair(parsedDraft, issues)
		repairMode := "full_entry"
		if useTargeted {
			repairMode = "targeted_section"
		}
		valMeta := map[string]any{
			"issue_count": len(issues),
			"repair_mode": repairMode,
		}
		if codes := uniqueIssueCodes(issues); len(codes) > 0 {
			valMeta["issue_codes"] = codes
		}
		r.emit(observe.Event{Type: observe.EventValidationCompleted, TaskID: t.ID, WorkerID: workerID, SessionID: sessID, Status: "rejected", ErrorCode: "validation_rejected", Meta: valMeta})
		tr.Issues = reportIssues(issues)
		if errors.Is(serr, store.ErrConflict) {
			tr.Status, tr.Error = StatusFailed, "the entry was changed by someone else during this run; run update again"
			tr.ErrorCode = "publication_conflict"
			return tr
		}
		var ee *engine.Error
		if errors.Is(serr, errDraftFormat) {
			ee = &engine.Error{Code: engine.CodeInvalidInput, Msg: serr.Error()}
		}
		if (ee == nil && !errors.As(serr, &ee)) || (ee.Code != engine.CodeValidation && ee.Code != engine.CodeInvalidInput) {
			return r.fail(tr, serr)
		}
		if tr.Attempts > r.o.Repairs {
			tr.Status = StatusRejected
			tr.ErrorCode = ee.Code
			tr.Error = "the generated entry failed validation"
			if errors.Is(serr, errDraftFormat) {
				tr.Error = serr.Error()
			}
			return tr
		}
		tr.Attempts++
		msg := ee.Msg
		if len(issues) > 0 {
			msg = engine.FormatIssues(issues)
		}
		if useTargeted {
			msg = msg + "\n" + targetedMsg
			targetRepair = nextTarget
		} else {
			targetRepair = nil
		}
		// The previous conversation may contain superseded file contents.
		for _, is := range issues {
			if is.Code == engine.CodeSourceChanged {
				if agent, ok := sess.(*agentSession); ok {
					agent.agy = agyConversation{}
				}
				for p := range snapshot {
					if h, err := r.eng.Root.HashFile(p); err == nil {
						snapshot[p] = h
					}
				}
				break
			}
		}
		reply, err = sess.Repair(taskCtx, msg)
	}
}

func (r *runner) fail(tr TaskReport, err error) TaskReport {
	tr.Status = StatusFailed
	tr.ErrorCode, tr.HTTPStatus, tr.Error = llm.Diagnostic(err)
	var ae *agentFailure
	if errors.As(err, &ae) {
		tr.ErrorCode, tr.Error = ae.code, ae.message
	}
	switch {
	case errors.Is(err, llm.ErrBudget):
		r.setStop("budget exhausted")
	case errors.Is(err, context.Canceled):
		r.setStop("interrupted")
	}
	return tr
}

// Validation feedback can quote model output and repository data. Keep it for
// task-local repair, but publish only the engine's structured issue identities.
func reportIssues(issues []knowledge.Issue) []knowledge.Issue {
	if len(issues) == 0 {
		return nil
	}
	out := make([]knowledge.Issue, len(issues))
	for i, issue := range issues {
		out[i] = knowledge.Issue{Code: issue.Code, Severity: issue.Severity, Field: observe.SafeLabel(issue.Field), Message: strings.ReplaceAll(issue.Code, "_", " ")}
	}
	return out
}

// prepare builds the request and captures what the task starts from: the
// entry revision (for conflict detection) and the hashes of the files in
// scope (to detect sources changing while the executor works). For refresh and
// extend tasks, req.carried also records verified unchanged citations from the
// existing entry.
func (r *runner) prepare(ctx context.Context, t plan.Task) (*Request, string, map[string]string) {
	r.engMu.Lock()
	defer r.engMu.Unlock()
	e := r.eng
	e.Reset()
	readWindow := maxReadLines
	if _, external := r.o.Executor.(*AgentExecutor); external {
		readWindow, _ = agentReadLimits(r.o.MaxReadLines)
	}
	req := &Request{
		Project:        e.P.Name(),
		Language:       e.P.Config.Language,
		Task:           t,
		ReadHints:      buildReadHints(e.Root, t.Read, readWindow),
		IgnoreSummary:  e.Root.Policy.PromptSummary(),
		ProjectContext: r.projectContext,
		PromptCacheKey: r.promptCacheKey,
		CustomPrompt:   r.o.CustomPrompt,
		ContextTokens:  r.o.ContextTokens,
		MaxReadLines:   r.o.MaxReadLines,
		MaxToolBytes:   r.o.MaxToolBytes,
		Writes:         r.writes,
	}
	rev := e.Store.CurrentRevision(t.ID)
	// A create task means "nothing for this id at plan time". Taking the
	// current revision here would accept an entry created after planning
	// (by a concurrent submit or by a sibling task) and overwrite it; the
	// empty revision publishes only when the entry still does not exist.
	if t.Action == plan.ActionCreate {
		rev = ""
	} else {
		// The editable form, not the stored file: folded body citations in
		// the header would survive a rewritten body and be re-stamped at
		// whatever their old lines hold now.
		if cur, err := e.Editable(ctx, t.ID); err == nil {
			req.Current = cur.Entry
		}
		if prevItem, err := e.Item(t.ID); err == nil && prevItem != nil && prevItem.Err == nil && prevItem.Entry != nil {
			req.carried = buildCarriedEvidence(ctx, e.Root, prevItem.Entry)
			if req.carried != nil {
				req.MovedHints = req.carried.movedHints
			}
		}
		if len(t.Stale) > 0 {
			if src, err := e.Sources(ctx, t.ID, engine.SourcesOptions{Diff: true, Budget: 6000}); err == nil {
				// Citation order differs between entries. Canonicalize only the
				// diffs already selected within this task's evidence budget.
				sort.Slice(src.Sources, func(i, j int) bool { return src.Sources[i].Path < src.Sources[j].Path })
				var b strings.Builder
				for _, s := range src.Sources {
					if s.Diff != "" {
						b.WriteString(s.Diff)
					}
				}
				req.Diff = b.String()
				req.UpdateHints = buildUpdateHints(e.Root, req.Diff)
			}
		}
	}
	for _, id := range t.Uses {
		if it, err := e.Item(id); err == nil {
			req.Related = append(req.Related, Related{ID: id, Title: it.Entry.Title, Summary: it.Entry.Summary})
		} else if cm, ok := r.catalogMeta[id]; ok {
			req.Related = append(req.Related, Related{ID: cm.ID, Title: cm.Title, Summary: cm.Brief})
		}
	}
	snapshot := map[string]string{}
	files, _ := e.Root.Files(ctx)
	paths := append([]string{}, t.Read...)
	if len(t.Scope) > 0 {
		paths = append(paths, evidenceScope(files, t.Scope)...)
	}
	for _, p := range paths {
		if len(snapshot) >= 2000 {
			break
		}
		if _, ok := snapshot[p]; ok {
			continue
		}
		if h, err := e.Root.HashFile(p); err == nil {
			snapshot[p] = h
		}
	}
	return req, rev, snapshot
}

func evidenceScope(files, scope []string) []string {
	var out []string
	for _, f := range files {
		if fsx.MatchAny(scope, f) {
			out = append(out, f)
		}
	}
	return out
}

// unreadSources reports resolved sources of an entry whose cited file or line
// range was not actually confirmed visible to the model in this task (unless
// carried over unchanged from an already-verified existing entry during
// refresh/extend). It folds body citations exactly as publication will, so a
// bare code span is not mistaken for a source, and ignores sources whose
// resolution already failed (publication reports those separately).
func unreadSources(ctx context.Context, root *fsx.Root, en *knowledge.Entry, log *ReadLog, carried *carriedEvidence) []knowledge.Issue {
	probe := *en
	probe.Sources = append([]knowledge.Source(nil), en.Sources...)
	checker := &evidence.Checker{Root: root, Inventory: root.Files}
	if issues := knowledge.Issues(checker.Stamp(ctx, &probe)); issues.HasErrors() {
		return issues
	}
	return authorizeEvidence(root, &probe, log, carried)
}

// authorizeEvidence is called on the entry stamped by Submit, so a successful
// check cannot be used to publish a different file version observed later.
func authorizeEvidence(root *fsx.Root, en *knowledge.Entry, log *ReadLog, carried *carriedEvidence) []knowledge.Issue {
	draftBlocks := extractBodyBlocks(en.Body)
	draftCites := actualBodyCitations(knowledge.Citations(en.Body), en.Sources)
	bodyLineByCite := map[citationKey]int{}
	for _, ct := range draftCites {
		k := citationKey{path: ct.Path, from: ct.Lines.From, to: ct.Lines.To}
		if _, ok := bodyLineByCite[k]; !ok {
			bodyLineByCite[k] = ct.Line
		}
	}

	fileTotalLines := func(p, hash string) (int, bool) {
		data, err := root.ReadFile(p, root.MaxReadBytes)
		if err != nil || !fsx.IsText(data) {
			return 0, false
		}
		return strings.Count(strings.TrimSuffix(string(fsx.Normalize(data)), "\n"), "\n") + 1, fsx.HashBytes(data) == hash
	}

	var issues []knowledge.Issue
	factFields := carried.factChanges(en, draftBlocks, draftCites)
	freshRequired := len(factFields) != 0
	fileSources := 0
	for _, s := range en.Sources {
		if s.Path == "" || s.Hash == "" {
			continue
		}
		fileSources++
		key := citationKey{path: s.Path, from: s.Lines.From, to: s.Lines.To}
		if !freshRequired && carried.Allows(en, s, draftBlocks, draftCites) {
			continue
		}
		field, at := "sources", ""
		if freshRequired {
			field = factFields[0]
			if field == "body" {
				field = "sources" // no local citation: do not offer a targeted patch
			}
		} else if ln, ok := bodyLineByCite[key]; ok {
			field, at = "body", fmt.Sprintf("line %d: ", ln)
		}
		want := lineRange{From: s.Lines.From, To: s.Lines.To}
		if s.Lines.IsZero() {
			if n, ok := fileTotalLines(s.Path, s.Hash); ok {
				want = lineRange{From: 1, To: n}
			}
		}
		missing, sawExact := log.missingActiveRanges(s.Path, s.Hash, want)
		if want.From > 0 && sawExact && len(missing) == 0 {
			continue
		}
		code := CodeSourceUnread
		msg := s.Ref() + " was not read in this task's current context; read it with read_file before citing it"
		if s.Lines.IsZero() {
			msg = s.Path + " whole-file citation requires full file coverage; read the remaining lines with read_file or cite an exact read line range"
		}
		if sawExact && len(missing) > 0 && want.From > 0 {
			msg = fmt.Sprintf("%s includes unread lines (%s); %s", s.Ref(), formatRanges(missing), msg)
		}
		if !sawExact && (log.hasOtherReadVersion(s.Path, s.Hash) || carried.changedVersion(key, s.Hash)) {
			code = engine.CodeSourceChanged
			msg = s.Ref() + " changed after it was read or prepared; read this scope again"
		}
		if freshRequired {
			msg = "changed " + strings.Join(factFields, ", ") + " needs current file evidence: " + msg
		}
		issues = append(issues, knowledge.Issue{Code: code, Severity: knowledge.Error, Field: field, Message: at + msg})
	}
	if freshRequired && fileSources == 0 {
		issues = append(issues, knowledge.Issue{Code: CodeSourceUnread, Severity: knowledge.Error, Field: factFields[0],
			Message: "changed " + strings.Join(factFields, ", ") + " needs a file citation with current read_file evidence"})
	}
	return issues
}

var errDraftFormat = errors.New("invalid draft format")

func (r *runner) submit(ctx context.Context, t plan.Task, reply, rev string, snapshot map[string]string, log *ReadLog) (*engine.SubmitResult, []knowledge.Issue, error) {
	res, _, issues, err := r.submitAttempt(ctx, t, reply, rev, snapshot, log, nil, nil)
	return res, issues, err
}

func (r *runner) submitAttempt(ctx context.Context, t plan.Task, reply, rev string, snapshot map[string]string, log *ReadLog, carried *carriedEvidence, target *targetedRepairContext) (*engine.SubmitResult, *knowledge.Entry, []knowledge.Issue, error) {
	text := ""
	if target != nil {
		patched, applied, perr := applySectionPatch(reply, target)
		if perr != nil {
			return nil, nil, nil, perr
		}
		if applied {
			text = patched
		}
	}
	if text == "" {
		extracted, ok := ExtractEntry(reply)
		if !ok {
			return nil, nil, nil, fmt.Errorf("%w: the reply contains no entry between the expected markers", errDraftFormat)
		}
		text = extracted
	}
	en, err := knowledge.Parse([]byte(text))
	if err != nil {
		return nil, nil, nil, fmt.Errorf("%w: the entry does not parse; check the YAML header and Markdown body", errDraftFormat)
	}
	preNormalizeEntry(en)
	// The task fixes identity; executors cannot write elsewhere.
	en.ID, en.Kind = t.ID, t.Kind
	if len(t.Scope) > 0 {
		en.Scope = t.Scope
	}
	if en.Title == "" {
		en.Title = t.Title
	}
	var read map[string]string
	var authorize func(*knowledge.Entry) []knowledge.Issue
	// The embedded executor's reads are observable: every resolved source the
	// entry ends up citing must have been confirmed visible in this task (or
	// carried over unchanged from the prior published entry during
	// refresh/extend). A missing ReadLog fails closed rather than silently
	// bypassing evidence validation.
	if r.o.Executor.VerifiesReads() {
		if log == nil {
			return nil, en, nil, &engine.Error{Code: engine.CodeValidation, Msg: "read log is missing; cannot verify that cited sources were read"}
		}
		authorize = func(stamped *knowledge.Entry) []knowledge.Issue {
			return authorizeEvidence(r.eng.Root, stamped, log, carried)
		}
	} else {
		read = snapshot // external executor reads are not independently observable
	}
	r.engMu.Lock()
	defer r.engMu.Unlock()
	r.eng.Reset()
	// The publication and the record of what it wrote happen under the
	// writes lock, so no fingerprint sees one without the other.
	r.writes.mu.Lock()
	defer r.writes.mu.Unlock()
	publication := *en
	publication.Sources = append([]knowledge.Source(nil), en.Sources...)
	res, err := r.eng.Submit(ctx, []*knowledge.Entry{&publication}, engine.SubmitOptions{
		By: r.o.Executor.By(), Run: r.rep.Run,
		IfMatch: map[string]string{t.ID: rev}, ReadHashes: read, AuthorizeSources: authorize,
	})
	var issues []knowledge.Issue
	if res != nil {
		for _, it := range res.Items {
			issues = append(issues, it.Issues...)
			if err == nil && res.Published && it.Written != (store.EntryState{}) {
				r.writes.expect[filepath.Clean(r.eng.Store.Path(it.ID))] = it.Written
			}
		}
	}
	return res, en, issues, err
}

// RunWrites records the initial physical state and each put this run publishes.
// Concurrent tasks accept a sibling publication only at its expected raw bytes
// and mode. This is a before/after check, not a filesystem sandbox.
type RunWrites struct {
	mu     sync.Mutex
	expect map[string]store.EntryState // clean entry path -> physical state
}

func newRunWrites(eng *engine.Engine, tasks []plan.Task) *RunWrites {
	w := &RunWrites{expect: make(map[string]store.EntryState, len(tasks))}
	for _, t := range tasks {
		if state, err := eng.Store.CurrentEntryState(t.ID); err == nil {
			w.expect[filepath.Clean(eng.Store.Path(t.ID))] = state
		}
	}
	return w
}

// buildStableProjectContext constructs a deterministic, bounded project-wide
// catalog shared across all tasks of a run (zero run/worker/task IDs or
// timestamps) to maximize cross-task static prefix cache reuse. When a
// progressive catalog is active, it emits the semantic catalog chapter IDs
// instead of baseline modules/* IDs so generated entries link real chapters.
func buildStableProjectContext(p *plan.Result, cat *observe.CatalogPlan) string {
	if cat != nil && len(cat.Nodes) > 0 {
		nodes := cloneCatalogNodes(cat.Nodes)
		sort.SliceStable(nodes, func(i, j int) bool {
			if nodes[i].Order != nodes[j].Order {
				return nodes[i].Order < nodes[j].Order
			}
			return nodes[i].ID < nodes[j].ID
		})
		var b strings.Builder
		b.WriteString("Catalog chapters (use these exact IDs for YAML related links):\n")
		limit := min(len(nodes), 64)
		for _, n := range nodes[:limit] {
			scopeNote := ""
			if len(n.Scope) > 0 {
				scopeNote = " (" + strings.Join(n.Scope, ", ") + ")"
			}
			fmt.Fprintf(&b, "- %s: %s [%s]%s\n", n.ID, n.Title, n.Kind, scopeNote)
		}
		if len(nodes) > limit {
			fmt.Fprintf(&b, "- ... (%d more chapters)\n", len(nodes)-limit)
		}
		return strings.TrimRight(b.String(), "\n")
	}
	if p == nil || len(p.Modules) == 0 {
		return ""
	}
	mods := append([]plan.Module(nil), p.Modules...)
	sort.Slice(mods, func(i, j int) bool {
		if mods[i].ID != mods[j].ID {
			return mods[i].ID < mods[j].ID
		}
		return mods[i].Dir < mods[j].Dir
	})
	var b strings.Builder
	b.WriteString("Repository modules:\n")
	limit := min(len(mods), 48)
	for _, m := range mods[:limit] {
		fmt.Fprintf(&b, "- %s (%s, %d files)\n", m.ID, m.Dir, m.Files)
	}
	if len(mods) > limit {
		fmt.Fprintf(&b, "- ... (%d more modules)\n", len(mods)-limit)
	}
	return strings.TrimRight(b.String(), "\n")
}

// buildPromptCacheKey hashes the deterministic static prefix identity into a
// compact, provider-safe cache bucket key (never contains secrets or paths).
func buildPromptCacheKey(root, projectName, language, executor, projectCtx string, extra ...string) string {
	parts := []string{llm.PromptContractVersion, root, projectName, language, executor, projectCtx}
	for _, s := range extra {
		if c := strings.TrimSpace(s); c != "" {
			parts = append(parts, c)
		}
	}
	identity, _ := json.Marshal(parts)
	sum := sha256.Sum256(identity)
	return "rwiki-" + hex.EncodeToString(sum[:24])
}

func newRunID() string {
	var b [3]byte
	_, _ = rand.Read(b[:])
	return time.Now().UTC().Format("20060102T150405Z") + "-" + hex.EncodeToString(b[:])
}

func writeHolder(l *flock.Lock, rep *Report) {
	f := l.File()
	_ = f.Truncate(0)
	_, _ = f.WriteAt([]byte(fmt.Sprintf("pid %d run %s %s started %s\n", os.Getpid(), rep.Run, rep.Operation, rep.Started.Format(time.RFC3339))), 0)
}

// LastRun returns the most recent run record (supports both the modern
// runs/<run-id>/summary.json layout and legacy runs/<run-id>.json files).
func LastRun(eng *engine.Engine) *Report {
	st := observe.NewWorktreeStore(eng.P.Home, filepath.Base(eng.P.StateDir()))
	rec, err := st.Resolve("latest")
	if err != nil {
		return nil
	}
	return ReadRunReport(rec)
}

// ReadRunReport decodes and validates a retained run summary for display.
func ReadRunReport(rec *observe.RunRecord) *Report {
	if rec == nil || len(rec.SummaryBytes) == 0 {
		return nil
	}
	var rep Report
	if json.Unmarshal(rec.SummaryBytes, &rep) != nil || rep.Run != rec.ID {
		return nil
	}
	rep.Executor = observe.SafeExecutorLabel(rep.Executor)
	return &rep
}

// WorkTreeFingerprint identifies the state a read-only task must not change.
// For a git work tree it covers HEAD, every uncommitted path git reports with
// its content, the repository's config and hooks (both the default hooks
// directory and the one core.hooksPath makes git use), and RepoWiki's own
// knowledge and configuration (excluding the transient .rwiki/.txn). For a
// non-git project it hashes every policy-allowed file and its content. This
// detects persistent changes between snapshots; it is not an OS sandbox.
//
// An error is returned, never swallowed: a task whose before or after state
// cannot be taken fails, because an unverifiable tree must not look unchanged.
// Ignored files are not covered (git does not report them and agents write
// their caches there); see docs/AGENT_INTEGRATION.md.
func WorkTreeFingerprint(eng *engine.Engine) func(ctx context.Context, writes *RunWrites) (string, error) {
	if g := eng.P.Git; g != nil {
		return func(ctx context.Context, writes *RunWrites) (string, error) {
			h := sha256.New()
			fmt.Fprintf(h, "head %s", g.Head(ctx))
			changes, err := g.Status(ctx)
			if err != nil {
				return "", err
			}
			for _, c := range changes {
				if repowikiPath(c.Path) {
					continue
				}
				fmt.Fprintf(h, "\n%c %s ", c.Status, c.Path)
				if err := hashTreePath(h, g.Top, c.Path); err != nil {
					return "", err
				}
			}
			if err := hashProjectInternalState(h, eng.P.Dir(), eng.P.StoreDir(), writes); err != nil {
				return "", err
			}
			if err := hashGitMetadata(ctx, h, g); err != nil {
				return "", err
			}
			return hex.EncodeToString(h.Sum(nil)), nil
		}
	}
	return func(ctx context.Context, writes *RunWrites) (string, error) {
		files, err := eng.Root.Files(ctx)
		if err != nil {
			return "", err
		}
		h := sha256.New()
		for _, p := range files {
			if repowikiPath(p) {
				continue
			}
			fmt.Fprintf(h, "\n%s ", p)
			if err := hashTreePath(h, eng.P.Root, p); err != nil {
				return "", err
			}
		}
		if err := hashProjectInternalState(h, eng.P.Dir(), eng.P.StoreDir(), writes); err != nil {
			return "", err
		}
		return hex.EncodeToString(h.Sum(nil)), nil
	}
}

// repowikiPath reports whether a slash-separated work-tree path is inside a
// .rwiki (or legacy .repowiki) directory at any depth.
func repowikiPath(p string) bool {
	p = filepath.ToSlash(p)
	for _, d := range []string{".rwiki", ".repowiki"} {
		if p == d || strings.HasPrefix(p, d+"/") || strings.Contains(p, "/"+d+"/") {
			return true
		}
	}
	return false
}

// hashRawBytes returns the SHA-256 hex digest of data's exact raw bytes without
// line-ending normalization. WorkTreeFingerprint detects physical file changes
// (including LF <-> CRLF mutations in hooks and git metadata), unlike
// fsx.HashBytes which intentionally normalizes CRLF to LF for knowledge
// freshness hashes.
func hashRawBytes(data []byte) string {
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])
}

// hashTreePath adds the content of one work-tree path. A symlink contributes
// its target name, not the linked file's content (which may be outside the
// repository); a missing path is recorded as missing instead of skipped.
func hashTreePath(h hash.Hash, top, rel string) error {
	p := filepath.Join(top, filepath.FromSlash(rel))
	info, err := os.Lstat(p)
	switch {
	case errors.Is(err, fs.ErrNotExist):
		h.Write([]byte("missing"))
		return nil
	case err != nil:
		return err
	}
	if info.Mode()&fs.ModeSymlink != 0 {
		target, err := os.Readlink(p)
		if err != nil {
			return err
		}
		fmt.Fprintf(h, "link %s", target)
		return nil
	}
	if !info.Mode().IsRegular() {
		fmt.Fprintf(h, "mode %v", info.Mode())
		return nil
	}
	data, err := os.ReadFile(p)
	if err != nil {
		return err
	}
	fmt.Fprintf(h, "mode %v %s", info.Mode(), hashRawBytes(data))
	return nil
}

// hashProjectInternalState covers both the worktree's own .rwiki directory and,
// when running from a detached worktree backed by the main repo's store, the
// canonical store directory (where RunWrites tracks sibling publications).
func hashProjectInternalState(h hash.Hash, dir, storeDir string, writes *RunWrites) error {
	if storeDir == "" || filepath.Clean(storeDir) == filepath.Clean(dir) {
		return hashInternalState(h, dir, writes)
	}
	if err := hashInternalState(h, dir, nil); err != nil {
		return err
	}
	h.Write([]byte("\nstore:"))
	return hashInternalState(h, storeDir, writes)
}

// hashInternalState covers .rwiki except the store's transient .txn state.
// Regular files are read through the pinned root with the state size limit.
func hashInternalState(h hash.Hash, dir string, writes *RunWrites) error {
	var expect map[string]store.EntryState
	seen := map[string]bool{}
	if writes != nil {
		writes.mu.Lock()
		defer writes.mu.Unlock()
		expect = writes.expect
	}
	root, exists, err := fsx.OpenRealDir(dir)
	if err != nil {
		return err
	}
	if exists {
		defer root.Close()
		top, err := root.Stat(".")
		if err != nil {
			return err
		}
		var walk func(string, fs.FileInfo) error
		walk = func(rel string, info fs.FileInfo) error {
			name := filepath.FromSlash(rel)
			if info.IsDir() && info.Mode()&(fs.ModeSymlink|fs.ModeIrregular) == 0 {
				f, err := fsx.OpenRootDirReadOnly(root, name)
				if err != nil {
					return err
				}
				opened, err := f.Stat()
				if err != nil || !opened.IsDir() || !os.SameFile(opened, info) {
					f.Close()
					return fmt.Errorf("could not verify .rwiki directory %q", rel)
				}
				names, err := f.Readdirnames(-1)
				f.Close()
				if err != nil {
					return err
				}
				sort.Strings(names)
				for _, child := range names {
					if rel == "." && child == ".txn" {
						continue
					}
					childRel := path.Join(rel, child)
					fi, err := root.Lstat(filepath.FromSlash(childRel))
					if err != nil {
						return err
					}
					if err := walk(childRel, fi); err != nil {
						return err
					}
				}
				return nil
			}
			p := filepath.Join(dir, name)
			want, tracked := expect[p]
			if tracked {
				seen[p] = true
			}
			if info.Mode()&fs.ModeSymlink != 0 {
				target, err := root.Readlink(name)
				if err != nil {
					return err
				}
				fmt.Fprintf(h, "\nrwiki:%q mode %v link %q", rel, info.Mode(), target)
				return nil
			}
			if !info.Mode().IsRegular() || info.Mode()&fs.ModeIrregular != 0 {
				fmt.Fprintf(h, "\nrwiki:%q mode %v", rel, info.Mode())
				return nil
			}
			data, mode, err := fsx.ReadRegularStateInRoot(root, rel, store.MaxEntryBytes)
			if err != nil {
				return err
			}
			state := store.PhysicalEntryState(data, mode)
			if !tracked || state != want {
				fmt.Fprintf(h, "\nrwiki:%q mode %v %x", rel, state.Mode, state.Raw)
			}
			return nil
		}
		if err := walk(".", top); err != nil {
			return err
		}
	}
	var missing []string
	for p, want := range expect {
		if want != (store.EntryState{}) && !seen[p] {
			missing = append(missing, p)
		}
	}
	sort.Strings(missing)
	for _, p := range missing {
		fmt.Fprintf(h, "\nrwiki:%q missing", p)
	}
	return nil
}

// hashGitMetadata covers the files git reads that change what a later command
// does: the repository config, the per-worktree config, and the hooks git
// would run. Hooks can live outside .git when core.hooksPath is set, so the
// effective directory is resolved with git's own semantics and hashed
// together with the repository's default directory. A path that is missing is
// recorded as missing, never skipped, so deleting or creating one still
// changes the fingerprint.
//
// Every entry is hashed with its identity, its file type and permission bits
// and, for regular files, its content. A symlinked config file or hooks
// directory is refused rather than followed; a hooks directory reached
// through symlinked parent components is resolved and its real path included,
// so repointing one changes the fingerprint. An unreadable entry is refused
// too. The check only reads; it never writes, changes or restores anything.
func hashGitMetadata(ctx context.Context, h hash.Hash, g *gitx.Repo) error {
	seen := map[string]bool{}
	for _, dir := range []string{g.CommonDir, g.GitDir} {
		if dir == "" {
			continue
		}
		p := filepath.Join(dir, "config")
		if seen[p] {
			continue
		}
		seen[p] = true
		if err := hashGitFile(h, p); err != nil {
			return err
		}
	}
	// Worktree-specific configuration is read from $GIT_DIR/config.worktree in
	// both a main and a linked worktree.
	if p := filepath.Join(g.GitDir, "config.worktree"); g.GitDir != "" && !seen[p] {
		seen[p] = true
		if err := hashGitFile(h, p); err != nil {
			return err
		}
	}

	effective, err := g.HooksDir(ctx)
	if err != nil {
		return fmt.Errorf("resolve effective hooks directory: %w", err)
	}
	dirs := []string{effective, g.DefaultHooksDir()}
	seenDirs := map[string]bool{}
	for _, dir := range dirs {
		dir = filepath.Clean(dir)
		if dir == "" || seenDirs[dir] {
			continue
		}
		seenDirs[dir] = true
		if err := hashHooksDir(h, dir, g.Top); err != nil {
			return err
		}
	}
	return nil
}

// hashGitFile hashes one git metadata file. A missing file contributes its
// identity as missing; a file of any other type than a regular one fails
// closed because it cannot be read as configuration.
func hashGitFile(h hash.Hash, p string) error {
	info, err := os.Lstat(p)
	switch {
	case errors.Is(err, fs.ErrNotExist):
		fmt.Fprintf(h, "\ngit:file %s missing", p)
		return nil
	case err != nil:
		return err
	}
	fmt.Fprintf(h, "\ngit:file %s ", p)
	if info.Mode()&fs.ModeSymlink != 0 {
		return fmt.Errorf("git metadata %s is a symbolic link; refusing to fingerprint it", p)
	}
	if !info.Mode().IsRegular() {
		return fmt.Errorf("git metadata %s is not a regular file (%v); refusing to fingerprint it", p, info.Mode())
	}
	data, err := os.ReadFile(p)
	if err != nil {
		return err
	}
	fmt.Fprintf(h, "mode %v %s", info.Mode(), hashRawBytes(data))
	return nil
}

// hashHooksDir hashes a directory git may run hooks from. Git looks at the
// direct entries of that directory, so the walk hashes each entry's identity,
// type and permission bits (an executable bit is what makes a hook run) and,
// for regular files, its content. Symlinks and unreadable entries fail closed.
//
// The directory itself may be reached through symlinked parent components
// (/tmp on macOS, a dotfiles manager's path). Those components are resolved
// and their real path is part of the fingerprint, so repointing one changes
// the fingerprint; only a symlink as the hooks directory's own final
// component is refused, because git would execute whatever that one currently
// points at.
//
// A directory that contains the work tree (core.hooksPath ".", "", or an
// ancestor) would make this walk the project or everything above it. That is
// not a hook directory RepoWiki can verify at a sane cost, so the check
// refuses it instead of certifying a partial view.
func hashHooksDir(h hash.Hash, dir, top string) error {
	info, err := os.Lstat(dir)
	switch {
	case errors.Is(err, fs.ErrNotExist):
		fmt.Fprintf(h, "\ngit:hooks %s missing", dir)
		return nil
	case err != nil:
		return err
	}
	fmt.Fprintf(h, "\ngit:hooks %s", dir)
	if info.Mode()&fs.ModeSymlink != 0 {
		return fmt.Errorf("hooks directory %s is a symbolic link; refusing to fingerprint it", dir)
	}
	// Lstat above does not follow a final symlink but does follow the parent
	// components. Resolving the whole path records which real path git uses
	// and fails closed when that cannot be established.
	real, err := filepath.EvalSymlinks(dir)
	if err != nil {
		return fmt.Errorf("resolve hooks directory %s: %w", dir, err)
	}
	if real != dir {
		fmt.Fprintf(h, " -> %s", real)
	}
	if !info.IsDir() {
		// Git finds no hooks in a non-directory, but its identity and content
		// still matter: replacing it with a directory activates what it holds.
		fmt.Fprintf(h, " type %v ", info.Mode())
		if !info.Mode().IsRegular() {
			return fmt.Errorf("hooks path %s is not a regular file or directory (%v); refusing to fingerprint it", real, info.Mode())
		}
		data, err := os.ReadFile(real)
		if err != nil {
			return err
		}
		_, err = h.Write([]byte(hashRawBytes(data)))
		return err
	}
	if containsPath(real, top) {
		return fmt.Errorf("hooks directory %s contains the work tree %s; refusing to fingerprint it as hooks", real, top)
	}
	if isFilesystemRoot(real, runtime.GOOS == "windows") {
		return fmt.Errorf("hooks directory %s is a filesystem root; refusing to fingerprint it as hooks", real)
	}
	return filepath.WalkDir(real, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if p == real {
			return nil
		}
		rel, err := filepath.Rel(real, p)
		if err != nil {
			return err
		}
		rel = filepath.ToSlash(rel)
		info, err := d.Info()
		if err != nil {
			return err
		}
		if info.Mode()&fs.ModeSymlink != 0 {
			return fmt.Errorf("hook entry %s is a symbolic link; refusing to fingerprint it", p)
		}
		fmt.Fprintf(h, "\n%s mode %v ", rel, info.Mode())
		if info.IsDir() {
			// A nested directory is not a hook itself, but its mode and the
			// files below it are still part of the examined state.
			return nil
		}
		if !info.Mode().IsRegular() {
			// A FIFO or device cannot be read without blocking and git cannot
			// run it; leaving it uncertified would make the check look clean.
			return fmt.Errorf("hook entry %s is not a regular file (%v); refusing to fingerprint it", p, info.Mode())
		}
		data, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		_, err = h.Write([]byte(hashRawBytes(data)))
		return err
	})
}

// containsPath reports whether outer is the same as or contains inner. Paths
// are resolved to absolute canonical locations when possible so roots ("/",
// "C:\", "\\server\share"), relative paths, symlinked ancestors, and
// case-insensitive filesystem aliases are handled without prefix bugs.
func containsPath(outer, inner string) bool {
	if abs, err := filepath.Abs(outer); err == nil {
		outer = abs
	}
	if abs, err := filepath.Abs(inner); err == nil {
		inner = abs
	}
	if real, err := filepath.EvalSymlinks(outer); err == nil {
		outer = real
	}
	if real, err := filepath.EvalSymlinks(inner); err == nil {
		inner = real
	}
	if rel, err := filepath.Rel(outer, inner); err == nil {
		if rel == "." || (rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator))) {
			return true
		}
	}
	if pathContains(outer, inner, runtime.GOOS == "windows") {
		return true
	}
	// On macOS, case-insensitive volumes may spell an ancestor differently than
	// git's path string; check directory identity up inner's ancestor chain.
	if runtime.GOOS == "darwin" {
		if outerInfo, err := os.Stat(outer); err == nil {
			for cur := inner; ; cur = filepath.Dir(cur) {
				if curInfo, err := os.Stat(cur); err == nil && os.SameFile(outerInfo, curInfo) {
					return true
				}
				parent := filepath.Dir(cur)
				if parent == cur {
					break
				}
			}
		}
	}
	return false
}

// pathContains performs pure lexical containment matching for Unix or Windows
// (drive-letter, extended-length, and UNC) paths.
func pathContains(outer, inner string, windows bool) bool {
	if windows {
		vo, ro := splitWindowsPath(outer)
		vi, ri := splitWindowsPath(inner)
		if vo != vi {
			return false
		}
		return slashContains(ro, ri)
	}
	return slashContains(outer, inner)
}

func splitWindowsPath(p string) (vol, rest string) {
	s := strings.ToLower(strings.ReplaceAll(p, `\`, "/"))
	if r, ok := strings.CutPrefix(s, "//?/"); ok {
		s = r
		if unc, ok := strings.CutPrefix(s, "unc/"); ok {
			s = "//" + unc
		}
	} else if r, ok := strings.CutPrefix(s, "//./"); ok {
		s = r
	}
	if strings.HasPrefix(s, "//") {
		trimmed := strings.TrimLeft(s, "/")
		parts := strings.SplitN(trimmed, "/", 3)
		if len(parts) >= 2 && parts[0] != "" && parts[1] != "" {
			vol = "//" + parts[0] + "/" + parts[1]
			if len(parts) == 3 && parts[2] != "" {
				return vol, "/" + parts[2]
			}
			return vol, "/"
		}
	}
	if len(s) >= 2 && s[0] >= 'a' && s[0] <= 'z' && s[1] == ':' {
		vol = s[:2]
		rem := s[2:]
		if rem == "" {
			return vol, "."
		}
		return vol, rem
	}
	return "", s
}

func slashContains(outer, inner string) bool {
	outer = path.Clean(outer)
	inner = path.Clean(inner)
	if outer == inner {
		return true
	}
	if outer == "/" {
		return strings.HasPrefix(inner, "/")
	}
	if outer == "." {
		return !strings.HasPrefix(inner, "/") && inner != ".." && !strings.HasPrefix(inner, "../")
	}
	if strings.HasPrefix(outer, "/") != strings.HasPrefix(inner, "/") {
		return false
	}
	return strings.HasPrefix(inner, outer+"/")
}

// isFilesystemRoot reports whether p names a filesystem or volume/share root
// ("/", "C:\", "\\server\share", "\\?\C:\") that must never be walked as a
// Git hooks directory even if the work tree resides on another volume.
func isFilesystemRoot(p string, windows bool) bool {
	if windows {
		vol, rest := splitWindowsPath(p)
		return vol != "" && path.Clean(rest) == "/"
	}
	return path.Clean(p) == "/"
}
