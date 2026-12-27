package generate

import (
	"context"
	"encoding/json"
	"fmt"
	"path"
	"sort"
	"strings"
	"sync"

	"github.com/edynasty/RepoWiki/internal/engine"
	"github.com/edynasty/RepoWiki/internal/fsx"
	"github.com/edynasty/RepoWiki/internal/knowledge"
	"github.com/edynasty/RepoWiki/internal/observe"
	"github.com/edynasty/RepoWiki/internal/plan"
)

const (
	defaultCatalogMaxDepth           = 3 // levels 0..3 => up to 4 levels (1级/2级/3级/4级目录)
	defaultCatalogMaxEntries         = 48
	defaultCatalogEvolveMaxAdditions = 12
	maxCatalogReadBytes              = 128 << 10 // avoid auto-selecting massive SQL dumps as Read-first files
)

// CatalogPlanOptions controls progressive multi-level Wiki catalog planning.
type CatalogPlanOptions struct {
	MaxDepth     int
	MaxEntries   int
	Concurrency  int
	Language     string
	Commit       string
	CacheKey     string
	CustomPrompt string
}

type rawCatalogNode struct {
	Slug       string   `json:"slug"`
	Title      string   `json:"title"`
	Kind       string   `json:"kind"`
	Scope      []string `json:"scope"`
	Read       []string `json:"read"`
	Uses       []string `json:"uses"`
	Brief      string   `json:"brief"`
	Expandable bool     `json:"expandable"`
}

type rawCatalogEnvelope struct {
	Nodes []rawCatalogNode `json:"nodes"`
}

// PlanProgressiveCatalog builds a Qoder-style multi-level Wiki catalog
// progressively: Level 0 (1级目录) first, then expanding expandable chapters
// iteratively into Level 1 (2级目录), Level 2 (3级目录), up to MaxDepth.
// onUpdate is invoked immediately after Level 0 and after every parent
// expansion so UI clients see the directory tree grow level by level.
func PlanProgressiveCatalog(
	ctx context.Context,
	eng *engine.Engine,
	files []plan.File,
	base *plan.Result,
	completer TextCompleter,
	opts CatalogPlanOptions,
	onUpdate func(depth int, message string, nodes []observe.CatalogNode),
) (*observe.CatalogPlan, error) {
	if completer == nil {
		return nil, fmt.Errorf("executor does not support text completion for catalog planning")
	}
	maxDepth := opts.MaxDepth
	if maxDepth <= 0 {
		maxDepth = defaultCatalogMaxDepth
	}
	if maxDepth > 4 {
		maxDepth = 4
	}
	maxEntries := opts.MaxEntries
	if maxEntries <= 0 {
		maxEntries = defaultCatalogMaxEntries
	}
	conc := opts.Concurrency
	if conc <= 0 {
		conc = 3
	}
	if conc > 4 {
		conc = 4
	}
	lang := strings.TrimSpace(opts.Language)
	if lang == "" {
		lang = "en"
	}

	fileIndex := make(map[string]bool, len(files))
	for _, f := range files {
		fileIndex[f.Path] = true
	}

	repoDigest := buildRepoDigest(eng.Root, files, base)
	sysPrompt := buildCatalogSystemPrompt(lang, eng.P.Name(), repoDigest, opts.CustomPrompt)
	cacheKey := opts.CacheKey
	if cacheKey != "" {
		cacheKey += ":catalog"
	}

	if onUpdate != nil {
		onUpdate(1, "正在生成第 1 级目录...", nil)
	}

	// ---- Step 1: Level 0 (一级目录) ----
	rawL0, err := completer.CompleteText(ctx, sysPrompt, buildLevel0Prompt(lang, base), cacheKey)
	if err != nil {
		return nil, fmt.Errorf("level 0 catalog planning failed: %w", err)
	}
	parsedL0, err := parseCatalogNodes(rawL0)
	if err != nil || len(parsedL0) == 0 {
		return nil, fmt.Errorf("level 0 catalog returned no valid nodes: %w", err)
	}

	usedIDs := map[string]bool{}
	var allNodes []observe.CatalogNode
	orderSeq := 0
	for _, rn := range parsedL0 {
		node, ok := sanitizeCatalogNode(rn, "", 0, &orderSeq, usedIDs, fileIndex, files)
		if !ok {
			continue
		}
		allNodes = append(allNodes, node)
		if len(allNodes) >= 12 {
			break
		}
	}
	if len(allNodes) == 0 {
		return nil, fmt.Errorf("level 0 catalog produced no usable entries")
	}
	// Guarantee an overview root node exists at the top of L0.
	if !usedIDs["overview"] {
		ov := observe.CatalogNode{
			ID:    "overview",
			Level: 0,
			Order: 0,
			Title: localizedOverviewTitle(lang),
			Kind:  string(knowledge.KindOverview),
			Read:  fallbackReadFiles(files, nil, 8),
			Brief: "Explain what the project is and does, its architecture highlights, technology stack, top-level directory layout, and how to build, run, and test it.",
			Uses:  collectIDs(allNodes),
		}
		for i := range allNodes {
			allNodes[i].Order++
		}
		orderSeq++
		allNodes = append([]observe.CatalogNode{ov}, allNodes...)
		usedIDs["overview"] = true
	}

	builtDepth := 1
	if onUpdate != nil {
		onUpdate(1, fmt.Sprintf("已生成第 1 级目录（%d 个顶层章节）", len(allNodes)), cloneCatalogNodes(allNodes))
	}

	// ---- Step 2: Progressive expansion Level 1 -> Level 2 -> ... -> maxDepth ----
	var mu sync.Mutex
	for level := 1; level <= maxDepth; level++ {
		if ctx.Err() != nil {
			break
		}
		mu.Lock()
		if len(allNodes) >= maxEntries {
			mu.Unlock()
			break
		}
		var parents []observe.CatalogNode
		for _, n := range allNodes {
			if n.Level != level-1 || !n.Expandable || n.ID == "overview" {
				continue
			}
			if shouldExpandNode(n, level, files) {
				parents = append(parents, n)
			}
		}
		mu.Unlock()
		if len(parents) == 0 {
			break
		}

		displayLevel := level + 1
		if onUpdate != nil {
			mu.Lock()
			snap := cloneCatalogNodes(allNodes)
			mu.Unlock()
			onUpdate(displayLevel, fmt.Sprintf("正在生成第 %d 级目录（展开 %d 个章节）...", displayLevel, len(parents)), snap)
		}

		// Expand parents concurrently with bounded worker pool.
		sem := make(chan struct{}, conc)
		var wg sync.WaitGroup
		expandedDone := 0
		addedAtLevel := 0

		for _, parent := range parents {
			if ctx.Err() != nil {
				break
			}
			wg.Add(1)
			go func(p observe.CatalogNode) {
				defer wg.Done()
				select {
				case sem <- struct{}{}:
					defer func() { <-sem }()
				case <-ctx.Done():
					return
				}

				scopeDigest := buildScopeDigest(files, p.Scope, 75)
				if strings.TrimSpace(scopeDigest) == "" {
					return
				}
				mu.Lock()
				remaining := maxEntries - len(allNodes)
				existingList := collectIDs(allNodes)
				mu.Unlock()
				if remaining <= 0 {
					return
				}
				maxChildren := min(6, remaining)
				prompt := buildChildLevelPrompt(lang, p, level, maxDepth, maxChildren, scopeDigest, existingList)
				raw, err := completer.CompleteText(ctx, sysPrompt, prompt, cacheKey)
				if err != nil {
					return
				}
				parsed, err := parseCatalogNodes(raw)
				if err != nil || len(parsed) == 0 {
					return
				}

				mu.Lock()
				var children []observe.CatalogNode
				for _, rn := range parsed {
					if len(allNodes)+len(children) >= maxEntries {
						break
					}
					ch, ok := sanitizeCatalogNode(rn, p.ID, level, &orderSeq, usedIDs, fileIndex, files)
					if !ok {
						continue
					}
					if len(ch.Scope) == 0 {
						ch.Scope = append([]string(nil), p.Scope...)
					}
					if len(ch.Read) == 0 {
						ch.Read = fallbackReadFiles(files, ch.Scope, 8)
					}
					if level >= maxDepth {
						ch.Expandable = false
					}
					children = append(children, ch)
				}
				expandedDone++
				if len(children) > 0 {
					allNodes = append(allNodes, children...)
					addedAtLevel += len(children)
					builtDepth = displayLevel
				}
				snap := cloneCatalogNodes(allNodes)
				doneCount := expandedDone
				mu.Unlock()

				if onUpdate != nil {
					onUpdate(
						displayLevel,
						fmt.Sprintf("正在生成第 %d 级目录（已完成 %d/%d 个章节，共 %d 篇）", displayLevel, doneCount, len(parents), len(snap)),
						snap,
					)
				}
			}(parent)
		}
		wg.Wait()
		if addedAtLevel == 0 {
			break
		}
	}

	// Recompute overview Uses so it knows about top-level chapters.
	var l0Others []string
	for _, n := range allNodes {
		if n.Level == 0 && n.ID != "overview" {
			l0Others = append(l0Others, n.ID)
		}
	}
	for i := range allNodes {
		if allNodes[i].ID == "overview" {
			allNodes[i].Uses = l0Others
			break
		}
	}

	return &observe.CatalogPlan{
		Language:   lang,
		Commit:     opts.Commit,
		MaxDepth:   maxDepth,
		BuiltDepth: builtDepth,
		Complete:   true,
		Nodes:      allNodes,
	}, nil
}

// CatalogToTasks converts a persisted hierarchical CatalogPlan into executable
// plan.Task items, skipping IDs already present in existing unless selected via
// refresh/extend. Ordering puts overview at Phase 0, L0 at Phase 1, L1 at
// Phase 2, and L2+ at Phase 3.
func CatalogToTasks(cat *observe.CatalogPlan, existing map[string]bool) []plan.Task {
	if cat == nil || len(cat.Nodes) == 0 {
		return nil
	}
	var l0Chapters []string
	childrenByParent := map[string][]string{}
	for _, n := range cat.Nodes {
		if n.Level == 0 && n.ID != "overview" && n.ID != "architecture" {
			l0Chapters = append(l0Chapters, n.ID)
		}
		if n.ParentID != "" {
			childrenByParent[n.ParentID] = append(childrenByParent[n.ParentID], n.ID)
		}
	}
	out := make([]plan.Task, 0, len(cat.Nodes))
	for _, n := range cat.Nodes {
		if existing[n.ID] {
			continue
		}
		phase := n.Level + 1
		if n.ID == "overview" {
			phase = 0
		} else if phase > 3 {
			phase = 3
		}
		brief := strings.TrimSpace(n.Brief)
		if brief == "" {
			brief = fmt.Sprintf("Document %s concisely: its responsibility, key source files and mechanisms, interfaces/interactions with sibling sections, configuration, and pitfalls.", n.Title)
		}
		var taskScope []string
		if n.ID != "overview" {
			taskScope = sanitizeScopes(n.Scope)
		}
		uses := append([]string(nil), n.Uses...)
		if len(uses) == 0 {
			switch {
			case n.ID == "architecture":
				uses = append([]string(nil), l0Chapters...)
			case len(childrenByParent[n.ID]) > 0:
				uses = append([]string(nil), childrenByParent[n.ID]...)
			case n.ParentID != "":
				uses = []string{n.ParentID}
			}
		}
		out = append(out, plan.Task{
			ID:     n.ID,
			Kind:   knowledge.Kind(n.Kind),
			Action: plan.ActionCreate,
			Title:  n.Title,
			Scope:  taskScope,
			Read:   n.Read,
			Uses:   uses,
			Brief:  brief,
			Phase:  phase,
		})
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].Phase < out[j].Phase })
	return out
}

func isCatalogCoveringNode(n observe.CatalogNode) bool {
	return len(n.Scope) > 0 &&
		n.ID != "overview" &&
		n.ID != "architecture"
}

func fileInPlanModule(m plan.Module, p string) bool {
	if m.Shallow {
		return path.Dir(p) == m.Dir || (m.Dir == "" && !strings.Contains(p, "/"))
	}
	if m.Dir == "" {
		return true
	}
	return p == m.Dir || strings.HasPrefix(p, m.Dir+"/")
}

// DetectCatalogDrift compares a persisted progressive catalog against the
// repository's current files and baseline modules without invoking any LLM.
func DetectCatalogDrift(cat *observe.CatalogPlan, files []plan.File, base *plan.Result) observe.CatalogDrift {
	var drift observe.CatalogDrift
	if cat == nil || len(cat.Nodes) == 0 {
		return drift
	}
	var allScopes []string
	for _, n := range cat.Nodes {
		if isCatalogCoveringNode(n) {
			allScopes = append(allScopes, n.Scope...)
		}
	}
	for _, f := range files {
		if !plan.IsCode(f.Path) || plan.IsTest(f.Path) {
			continue
		}
		drift.TotalCodeFiles++
		if len(allScopes) == 0 || !fsx.MatchAny(allScopes, f.Path) {
			drift.UncoveredFiles++
		}
	}
	if drift.TotalCodeFiles > 0 {
		drift.UncoveredPercent = drift.UncoveredFiles * 100 / drift.TotalCodeFiles
	}
	if base != nil {
		for _, m := range base.Modules {
			if isModuleCoveredByScopes(m, files, allScopes) {
				continue
			}
			drift.UncoveredModules = append(drift.UncoveredModules, observe.CatalogDriftModule{
				ID:    m.ID,
				Dir:   m.Dir,
				Scope: m.Scope,
				Files: m.Files,
				Bytes: m.Bytes,
			})
		}
	}
	for _, n := range cat.Nodes {
		if !isCatalogCoveringNode(n) {
			continue
		}
		matched := false
		for _, f := range files {
			if fsx.MatchAny(n.Scope, f.Path) {
				matched = true
				break
			}
		}
		if !matched {
			drift.ObsoleteNodes = append(drift.ObsoleteNodes, n.ID)
		}
	}
	return drift
}

func isModuleCoveredByScopes(m plan.Module, files []plan.File, scopes []string) bool {
	if len(scopes) == 0 {
		return false
	}
	codeCount := 0
	for _, f := range files {
		if !fileInPlanModule(m, f.Path) || !plan.IsCode(f.Path) || plan.IsTest(f.Path) {
			continue
		}
		codeCount++
		if !fsx.MatchAny(scopes, f.Path) {
			return false
		}
	}
	if codeCount > 0 {
		return true
	}
	probe := m.Dir + "/x.go"
	if m.Dir == "" {
		probe = "x.go"
	}
	return fsx.MatchAny(scopes, probe)
}

// FindCatalogCoveringNode reports whether a baseline module is already covered
// by the persisted progressive catalog and returns the best representative node.
func FindCatalogCoveringNode(cat *observe.CatalogPlan, files []plan.File, mod plan.Module) (observe.CatalogNode, bool) {
	if cat == nil || len(cat.Nodes) == 0 {
		return observe.CatalogNode{}, false
	}
	var allScopes []string
	for _, n := range cat.Nodes {
		if isCatalogCoveringNode(n) {
			allScopes = append(allScopes, n.Scope...)
		}
	}
	if !isModuleCoveredByScopes(mod, files, allScopes) {
		return observe.CatalogNode{}, false
	}
	var best observe.CatalogNode
	bestHits := -1
	for _, n := range cat.Nodes {
		if !isCatalogCoveringNode(n) {
			continue
		}
		hits := 0
		for _, f := range files {
			if fileInPlanModule(mod, f.Path) && plan.IsCode(f.Path) && !plan.IsTest(f.Path) && fsx.MatchAny(n.Scope, f.Path) {
				hits++
			}
		}
		if hits > bestHits || (hits == bestHits && hits > 0 && n.Level < best.Level) {
			bestHits = hits
			best = n
		}
	}
	if bestHits > 0 {
		return best, true
	}
	probe := mod.Dir + "/x.go"
	if mod.Dir == "" {
		probe = "x.go"
	}
	for _, n := range cat.Nodes {
		if isCatalogCoveringNode(n) && fsx.MatchAny(n.Scope, probe) {
			return n, true
		}
	}
	return observe.CatalogNode{}, false
}

// CatalogEvolutionOptions controls incremental evolution of an existing
// progressive catalog.
type CatalogEvolutionOptions struct {
	CatalogPlanOptions
	// TargetModules restricts evolution to mounting these specific uncovered
	// modules (used for single-entry --only modules/<name> generation).
	TargetModules []plan.Module
	// AllowRemovals controls whether obsolete nodes (0 matching files) may be
	// pruned from catalog.json.
	AllowRemovals bool
}

// CatalogEvolutionResult reports the minimal diff applied to a CatalogPlan.
type CatalogEvolutionResult struct {
	Catalog       *observe.CatalogPlan
	AddedIDs      []string
	UpdatedIDs    []string
	RemovedIDs    []string
	OverviewDirty bool
}

type rawCatalogAddNode struct {
	ParentID   string   `json:"parent_id"`
	Slug       string   `json:"slug"`
	Title      string   `json:"title"`
	Kind       string   `json:"kind"`
	Scope      []string `json:"scope"`
	Read       []string `json:"read"`
	Uses       []string `json:"uses"`
	Brief      string   `json:"brief"`
	Expandable bool     `json:"expandable"`
}

type rawCatalogScopeUpdate struct {
	ID    string   `json:"id"`
	Scope []string `json:"scope"`
	Read  []string `json:"read"`
	Brief string   `json:"brief"`
}

type rawCatalogPatch struct {
	Add         []rawCatalogAddNode     `json:"add"`
	UpdateScope []rawCatalogScopeUpdate `json:"update_scope"`
	Remove      []string                `json:"remove"`
}

// EvolveProgressiveCatalog asks the completer for a minimal JSON patch that
// mounts uncovered modules into the existing semantic catalog (preserving
// healthy chapters, language, and naming style) and prunes verified obsolete
// chapters when AllowRemovals is set.
func EvolveProgressiveCatalog(
	ctx context.Context,
	eng *engine.Engine,
	existing *observe.CatalogPlan,
	files []plan.File,
	base *plan.Result,
	drift observe.CatalogDrift,
	completer TextCompleter,
	opts CatalogEvolutionOptions,
) (*CatalogEvolutionResult, error) {
	if existing == nil || len(existing.Nodes) == 0 {
		return nil, fmt.Errorf("cannot evolve an empty catalog")
	}
	if completer == nil {
		return nil, fmt.Errorf("executor does not support text completion for catalog evolution")
	}
	maxDepth := opts.MaxDepth
	if maxDepth <= 0 {
		maxDepth = existing.MaxDepth
	}
	if maxDepth <= 0 {
		maxDepth = defaultCatalogMaxDepth
	}
	if maxDepth > 4 {
		maxDepth = 4
	}
	lang := strings.TrimSpace(opts.Language)
	if lang == "" {
		lang = strings.TrimSpace(existing.Language)
	}
	if lang == "" {
		lang = "en"
	}

	targetMods := opts.TargetModules
	if len(targetMods) == 0 && len(drift.UncoveredModules) > 0 {
		for _, dm := range drift.UncoveredModules {
			targetMods = append(targetMods, plan.Module{
				ID:    dm.ID,
				Dir:   dm.Dir,
				Scope: dm.Scope,
				Files: dm.Files,
				Bytes: dm.Bytes,
			})
		}
	}
	obsoleteSet := map[string]bool{}
	var removable []string
	if opts.AllowRemovals {
		for _, id := range drift.ObsoleteNodes {
			if id != "overview" && id != "architecture" {
				obsoleteSet[id] = true
				removable = append(removable, id)
			}
		}
	}
	if len(targetMods) == 0 && len(removable) == 0 {
		return &CatalogEvolutionResult{Catalog: cloneCatalogPlan(existing)}, nil
	}

	fileIndex := make(map[string]bool, len(files))
	for _, f := range files {
		fileIndex[f.Path] = true
	}

	repoDigest := buildRepoDigest(eng.Root, files, base)
	sysPrompt := buildCatalogSystemPrompt(lang, eng.P.Name(), repoDigest, opts.CustomPrompt)
	userPrompt := buildCatalogEvolutionPrompt(lang, existing, targetMods, removable, files, maxDepth)
	cacheKey := opts.CacheKey
	if cacheKey != "" {
		cacheKey += ":catalog-evolve"
	}

	raw, err := completer.CompleteText(ctx, sysPrompt, userPrompt, cacheKey)
	if err != nil {
		return nil, fmt.Errorf("catalog evolution failed: %w", err)
	}
	patch, err := parseCatalogPatch(raw)
	if err != nil {
		return nil, fmt.Errorf("catalog evolution returned invalid patch: %w", err)
	}

	nodes := cloneCatalogNodes(existing.Nodes)
	oldL0 := topLevelNonOverviewIDs(nodes)

	// 1. Safe removals: only verified obsolete nodes (0 matching files), never
	// overview/architecture, and never a parent that still has non-removed children.
	requestedRemove := map[string]bool{}
	for _, id := range patch.Remove {
		id = strings.TrimSpace(id)
		if obsoleteSet[id] {
			requestedRemove[id] = true
		}
	}
	if len(requestedRemove) > 0 {
		hasLiveChild := map[string]bool{}
		for _, n := range nodes {
			if !requestedRemove[n.ID] && n.ParentID != "" {
				hasLiveChild[n.ParentID] = true
			}
		}
		var kept []observe.CatalogNode
		var removed []string
		for _, n := range nodes {
			if requestedRemove[n.ID] && !hasLiveChild[n.ID] {
				removed = append(removed, n.ID)
				continue
			}
			kept = append(kept, n)
		}
		nodes = kept
		patch.Remove = removed
	} else {
		patch.Remove = nil
	}

	nodeIdx := make(map[string]int, len(nodes))
	usedIDs := make(map[string]bool, len(nodes))
	maxOrder := 0
	for i, n := range nodes {
		nodeIdx[n.ID] = i
		usedIDs[n.ID] = true
		if n.Order > maxOrder {
			maxOrder = n.Order
		}
	}

	// 2. Scope updates on existing non-overview nodes.
	var updatedIDs []string
	updatedSet := map[string]bool{}
	for _, upd := range patch.UpdateScope {
		id := strings.TrimSpace(upd.ID)
		if id == "" || id == "overview" {
			continue
		}
		idx, ok := nodeIdx[id]
		if !ok {
			continue
		}
		newScopes := sanitizeScopes(upd.Scope)
		if len(newScopes) == 0 {
			continue
		}
		mergedScopes := mergeUniqueStrings(nodes[idx].Scope, newScopes)
		nodes[idx].Scope = mergedScopes
		if len(upd.Read) > 0 {
			nodes[idx].Read = validateReadFiles(mergeUniqueStrings(nodes[idx].Read, upd.Read), fileIndex, files, mergedScopes)
		} else if len(nodes[idx].Read) == 0 {
			nodes[idx].Read = fallbackReadFiles(files, mergedScopes, 8)
		}
		if b := strings.TrimSpace(upd.Brief); b != "" {
			nodes[idx].Brief = b
		}
		if !updatedSet[id] {
			updatedSet[id] = true
			updatedIDs = append(updatedIDs, id)
		}
	}

	// Compute effective entry ceiling after removals: when the caller did not
	// set an explicit MaxEntries cap, incremental evolution must still have
	// headroom above existing full-size catalogs (e.g. already at 48/48) so
	// newly discovered modules are not silently dropped.
	maxEntries := opts.MaxEntries
	if maxEntries <= 0 {
		maxEntries = defaultCatalogMaxEntries
		if len(targetMods) > 0 {
			addBudget := max(defaultCatalogEvolveMaxAdditions, len(targetMods)*4)
			if needed := len(nodes) + addBudget; needed > maxEntries {
				maxEntries = needed
			}
		}
	}

	// 3. Additions: mount under existing parent or as a new top-level chapter.
	var addedNodes []observe.CatalogNode
	cappedAdds := 0
	orderSeq := maxOrder
	for i, add := range patch.Add {
		if len(nodes)+len(addedNodes) >= maxEntries {
			cappedAdds = len(patch.Add) - i
			break
		}
		parentID := strings.TrimSpace(add.ParentID)
		level := 0
		if parentID != "" {
			if pIdx, ok := nodeIdx[parentID]; ok && nodes[pIdx].Level+1 <= maxDepth {
				level = nodes[pIdx].Level + 1
			} else {
				parentID = ""
				level = 0
			}
		}
		rn := rawCatalogNode{
			Slug:       add.Slug,
			Title:      add.Title,
			Kind:       add.Kind,
			Scope:      add.Scope,
			Read:       add.Read,
			Uses:       add.Uses,
			Brief:      add.Brief,
			Expandable: add.Expandable,
		}
		ch, ok := sanitizeCatalogNode(rn, parentID, level, &orderSeq, usedIDs, fileIndex, files)
		if !ok {
			continue
		}
		if level >= maxDepth {
			ch.Expandable = false
		}
		addedNodes = append(addedNodes, ch)
	}
	if len(patch.Add) > 0 && len(addedNodes) == 0 && len(updatedIDs) == 0 && len(patch.Remove) == 0 {
		if cappedAdds > 0 {
			return nil, fmt.Errorf("catalog evolution reached entry limit (%d/%d); could not mount %d proposed chapter(s)", len(nodes), maxEntries, cappedAdds)
		}
		return nil, fmt.Errorf("catalog evolution proposed %d chapter(s) but none were valid", len(patch.Add))
	}

	// Optional 1-level child expansion for large newly added expandable subsystems.
	var expandedChildren []observe.CatalogNode
	for _, parent := range addedNodes {
		if ctx.Err() != nil {
			break
		}
		if !parent.Expandable || parent.Level >= maxDepth || len(nodes)+len(addedNodes)+len(expandedChildren) >= maxEntries {
			continue
		}
		nextLevel := parent.Level + 1
		if !shouldExpandNode(parent, nextLevel, files) {
			continue
		}
		scopeDigest := buildScopeDigest(files, parent.Scope, 75)
		if strings.TrimSpace(scopeDigest) == "" {
			continue
		}
		remaining := maxEntries - (len(nodes) + len(addedNodes) + len(expandedChildren))
		if remaining <= 0 {
			break
		}
		existingIDs := collectIDs(append(append([]observe.CatalogNode(nil), nodes...), addedNodes...))
		prompt := buildChildLevelPrompt(lang, parent, nextLevel, maxDepth, min(6, remaining), scopeDigest, existingIDs)
		childRaw, childErr := completer.CompleteText(ctx, sysPrompt, prompt, cacheKey)
		if childErr != nil {
			continue
		}
		parsedChildren, pErr := parseCatalogNodes(childRaw)
		if pErr != nil || len(parsedChildren) == 0 {
			continue
		}
		for _, rn := range parsedChildren {
			if len(nodes)+len(addedNodes)+len(expandedChildren) >= maxEntries {
				break
			}
			ch, ok := sanitizeCatalogNode(rn, parent.ID, nextLevel, &orderSeq, usedIDs, fileIndex, files)
			if !ok {
				continue
			}
			if len(ch.Scope) == 0 {
				ch.Scope = append([]string(nil), parent.Scope...)
			}
			if len(ch.Read) == 0 {
				ch.Read = fallbackReadFiles(files, ch.Scope, 8)
			}
			ch.Expandable = false
			expandedChildren = append(expandedChildren, ch)
		}
	}

	allAdded := append(addedNodes, expandedChildren...)
	addedIDs := make([]string, 0, len(allAdded))
	for _, n := range allAdded {
		addedIDs = append(addedIDs, n.ID)
		nodes = insertCatalogNodeOrdered(nodes, n)
	}

	// Renumber orders sequentially and recompute BuiltDepth & overview.Uses.
	builtDepth := 1
	for i := range nodes {
		nodes[i].Order = i + 1
		if nodes[i].Level+1 > builtDepth {
			builtDepth = nodes[i].Level + 1
		}
	}
	newL0 := topLevelNonOverviewIDs(nodes)
	for i := range nodes {
		if nodes[i].ID == "overview" {
			nodes[i].Uses = newL0
			break
		}
	}
	overviewDirty := !stringSlicesEqual(oldL0, newL0)

	outCat := &observe.CatalogPlan{
		Language:   lang,
		Commit:     opts.Commit,
		MaxDepth:   maxDepth,
		BuiltDepth: builtDepth,
		Complete:   true,
		Nodes:      nodes,
	}
	return &CatalogEvolutionResult{
		Catalog:       outCat,
		AddedIDs:      addedIDs,
		UpdatedIDs:    updatedIDs,
		RemovedIDs:    patch.Remove,
		OverviewDirty: overviewDirty,
	}, nil
}

func cloneCatalogPlan(in *observe.CatalogPlan) *observe.CatalogPlan {
	if in == nil {
		return nil
	}
	cp := *in
	cp.Nodes = cloneCatalogNodes(in.Nodes)
	return &cp
}

func topLevelNonOverviewIDs(nodes []observe.CatalogNode) []string {
	var out []string
	for _, n := range nodes {
		if n.Level == 0 && n.ID != "overview" {
			out = append(out, n.ID)
		}
	}
	return out
}

func stringSlicesEqual(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

func mergeUniqueStrings(base, extra []string) []string {
	seen := make(map[string]bool, len(base)+len(extra))
	var out []string
	for _, s := range base {
		if s != "" && !seen[s] {
			seen[s] = true
			out = append(out, s)
		}
	}
	for _, s := range extra {
		if s != "" && !seen[s] {
			seen[s] = true
			out = append(out, s)
		}
	}
	return out
}

// insertCatalogNodeOrdered inserts n immediately after its parent's existing
// subtree (or at the end for top-level chapters).
func insertCatalogNodeOrdered(nodes []observe.CatalogNode, n observe.CatalogNode) []observe.CatalogNode {
	if n.ParentID == "" {
		return append(nodes, n)
	}
	parentIdx := -1
	for i, existing := range nodes {
		if existing.ID == n.ParentID {
			parentIdx = i
			break
		}
	}
	if parentIdx < 0 {
		return append(nodes, n)
	}
	prefix := n.ParentID + "/"
	insertAt := parentIdx + 1
	for insertAt < len(nodes) {
		if nodes[insertAt].ParentID == n.ParentID || strings.HasPrefix(nodes[insertAt].ID, prefix) {
			insertAt++
			continue
		}
		break
	}
	out := make([]observe.CatalogNode, 0, len(nodes)+1)
	out = append(out, nodes[:insertAt]...)
	out = append(out, n)
	out = append(out, nodes[insertAt:]...)
	return out
}

func buildCatalogEvolutionPrompt(
	lang string,
	existing *observe.CatalogPlan,
	targetMods []plan.Module,
	removable []string,
	files []plan.File,
	maxDepth int,
) string {
	var b strings.Builder
	b.WriteString("TASK: Incrementally evolve the existing semantic Wiki catalog with a MINIMAL diff.\n")
	b.WriteString("Keep all healthy existing chapter IDs, hierarchy, language, and naming style intact.\n")
	b.WriteString("NEVER invent raw `modules/<dir>` IDs; use clean semantic kebab-case slugs and localized titles matching the catalog.\n\n")

	b.WriteString("## Existing Catalog Chapters\n")
	for _, n := range existing.Nodes {
		scopeStr := ""
		if len(n.Scope) > 0 {
			scopeStr = " scope=[" + strings.Join(n.Scope, ", ") + "]"
		}
		parentStr := ""
		if n.ParentID != "" {
			parentStr = " parent=" + n.ParentID
		}
		fmt.Fprintf(&b, "- %s (L%d%s, kind=%s): %s%s\n", n.ID, n.Level, parentStr, n.Kind, n.Title, scopeStr)
	}

	if len(targetMods) > 0 {
		b.WriteString("\n## Uncovered New Code Modules to Integrate\n")
		for _, m := range targetMods {
			fmt.Fprintf(&b, "### %s (dir: %s, %d files, %d KB)\n", m.ID, m.Dir, m.Files, m.Bytes/1024)
			scopes := m.Scope
			if len(scopes) == 0 && m.Dir != "" {
				scopes = []string{"/" + strings.Trim(m.Dir, "/") + "/"}
			}
			if digest := buildScopeDigest(files, scopes, 20); digest != "" {
				b.WriteString(digest)
			}
		}
	}

	if len(removable) > 0 {
		b.WriteString("\n## Obsolete Chapters (0 matching files left in repository)\n")
		for _, id := range removable {
			b.WriteString("- " + id + "\n")
		}
	}

	b.WriteString("\nINSTRUCTIONS:\n")
	b.WriteString("1. For each uncovered module, either:\n")
	b.WriteString("   - Add a semantic child chapter under the best-fitting existing parent (`parent_id: \"<existing-id>\"`, keeping level <= " + fmt.Sprint(maxDepth) + "), OR\n")
	b.WriteString("   - Add a new top-level semantic chapter (`parent_id: \"\"`) if it is a major standalone subsystem/platform, OR\n")
	b.WriteString("   - Extend an existing chapter's scope via `update_scope` if it naturally belongs inside that chapter.\n")
	b.WriteString("2. Only list IDs from the Obsolete Chapters section in `remove` (empty array if none).\n")
	b.WriteString("3. Output ONLY strict JSON matching:\n")
	b.WriteString(`{"add": [{"parent_id": "", "slug": "...", "title": "...", "kind": "module", "scope": ["/.../"], "read": ["..."], "brief": "...", "expandable": false}], "update_scope": [{"id": "...", "scope": ["/.../"], "read": ["..."], "brief": "..."}], "remove": []}`)
	b.WriteString("\nLanguage: " + lang + ".")
	return b.String()
}

func parseCatalogPatch(raw string) (*rawCatalogPatch, error) {
	cleaned := strings.TrimSpace(raw)
	if cleaned == "" {
		return nil, fmt.Errorf("empty catalog evolution response")
	}
	if idx := strings.Index(cleaned, "```"); idx >= 0 {
		rest := cleaned[idx+3:]
		if nl := strings.IndexByte(rest, '\n'); nl >= 0 {
			rest = rest[nl+1:]
		}
		if end := strings.Index(rest, "```"); end >= 0 {
			cleaned = strings.TrimSpace(rest[:end])
		}
	}
	objStart := strings.IndexByte(cleaned, '{')
	objEnd := strings.LastIndexByte(cleaned, '}')
	if objStart < 0 || objEnd <= objStart {
		return nil, fmt.Errorf("could not locate JSON object in catalog evolution reply")
	}
	var patch rawCatalogPatch
	if err := json.Unmarshal([]byte(cleaned[objStart:objEnd+1]), &patch); err != nil {
		return nil, err
	}
	return &patch, nil
}

func cloneCatalogNodes(in []observe.CatalogNode) []observe.CatalogNode {
	out := make([]observe.CatalogNode, len(in))
	copy(out, in)
	return out
}

func collectIDs(nodes []observe.CatalogNode) []string {
	out := make([]string, 0, len(nodes))
	for _, n := range nodes {
		out = append(out, n.ID)
	}
	return out
}

func localizedOverviewTitle(lang string) string {
	if strings.HasPrefix(strings.ToLower(lang), "zh") {
		return "项目总览与快速开始"
	}
	return "Project Overview & Getting Started"
}

func shouldExpandNode(n observe.CatalogNode, targetLevel int, files []plan.File) bool {
	if len(n.Scope) == 0 {
		return false
	}
	codeFiles, subdirs := scopeStats(files, n.Scope)
	switch targetLevel {
	case 1:
		return codeFiles >= 6 || subdirs >= 2
	case 2:
		return codeFiles >= 18 && subdirs >= 2
	default:
		return codeFiles >= 45 && subdirs >= 2
	}
}

func scopeStats(files []plan.File, scopes []string) (codeFiles int, subdirs int) {
	dirs := map[string]bool{}
	for _, f := range files {
		if !fsx.MatchAny(scopes, f.Path) {
			continue
		}
		if plan.IsTest(f.Path) {
			continue
		}
		if plan.IsCode(f.Path) || plan.IsManifest(f.Path) {
			codeFiles++
		}
		d := path.Dir(f.Path)
		if d != "." {
			dirs[d] = true
		}
	}
	return codeFiles, len(dirs)
}

func buildCatalogSystemPrompt(lang, projectName, repoDigest, customPrompt string) string {
	var b strings.Builder
	b.WriteString("You are the RepoWiki Hierarchical Catalog Architect.\n")
	b.WriteString("Your job is to design a clean, developer-friendly, multi-level documentation catalog (similar to Qoder Repo Wiki) for the repository below.\n")
	b.WriteString("RULES:\n")
	b.WriteString("1. Respond with STRICT JSON ONLY matching the schema requested by the task. Use only the supplied digest, no tools. Do NOT wrap in prose or invent files.\n")
	b.WriteString("2. Write every `title` and `brief` in language: " + lang + ".\n")
	b.WriteString("   - For zh-CN, write concise, idiomatic Chinese chapter titles (e.g., \"项目总览与快速开始\", \"系统架构总览\", \"后端微服务架构\", \"前端应用\", \"部署与运维\"), NOT raw directory paths.\n")
	b.WriteString("3. `slug` must be lowercase ASCII kebab-case (matching ^[a-z0-9]+(?:-[a-z0-9]+)*$, 2-32 chars, no slashes).\n")
	b.WriteString("4. `kind` must be one of: overview, architecture, module, interface, workflow, decision, testing, troubleshooting.\n")
	b.WriteString("5. `scope` is an array of repository directory prefixes with leading/trailing slashes (e.g. [\"/backend/pm-common-core/\"]).\n")
	b.WriteString("6. `read` lists 3-8 real, high-signal source/config/README file paths (avoid giant SQL dumps or generated assets).\n")
	b.WriteString("7. `brief` is a focused 2-4 sentence writing prompt telling the doc writer exactly what mechanisms, flows, APIs, and configs to cover.\n")
	b.WriteString("8. Set `expandable: true` ONLY when a chapter covers a substantial subsystem with multiple distinct sub-modules/packages that deserve child pages.\n\n")
	if c := strings.TrimSpace(customPrompt); c != "" {
		b.WriteString("ADDITIONAL USER GENERATION INSTRUCTIONS (prioritize these when choosing chapters, depth, emphasis, and briefs while keeping strict JSON output):\n")
		b.WriteString(c)
		b.WriteString("\n\n")
	}
	b.WriteString("REPOSITORY: " + projectName + "\n")
	b.WriteString(repoDigest)
	return b.String()
}

func buildLevel0Prompt(lang string, base *plan.Result) string {
	var b strings.Builder
	b.WriteString("TASK: Plan the Level 1 (top-level / 一级目录) Wiki chapters for this repository.\n")
	b.WriteString("Design 4 to 9 logical top-level chapters in natural reading order:\n")
	b.WriteString("- Start with slug `overview` (kind: overview, expandable: false) covering project purpose, stack, layout, and quickstart.\n")
	b.WriteString("- Include slug `architecture` (kind: architecture, expandable: false) if the repo has multiple cooperating subsystems.\n")
	b.WriteString("- Group major subsystems / domains / apps / infrastructure / deployment / testing into cohesive chapters.\n")
	b.WriteString("- Mark large multi-package chapters as `expandable: true` with accurate `scope` prefixes so Level 2 child chapters can be expanded under them.\n")
	if base != nil && len(base.Modules) > 0 {
		b.WriteString("\nBaseline discovered code directories (use these to ensure full coverage):\n")
		for i, m := range base.Modules {
			if i >= 30 {
				break
			}
			fmt.Fprintf(&b, "- %s (%d files, %d KB)\n", m.Dir, m.Files, m.Bytes/1024)
		}
	}
	b.WriteString("\nOutput ONLY valid JSON: {\"nodes\": [{\"slug\":..., \"title\":..., \"kind\":..., \"scope\":[...], \"read\":[...], \"brief\":..., \"expandable\": true|false}]}. Language: " + lang + ".")
	return b.String()
}

func buildChildLevelPrompt(lang string, parent observe.CatalogNode, level, maxDepth, maxChildren int, scopeDigest string, existingIDs []string) string {
	var b strings.Builder
	fmt.Fprintf(&b, "TASK: Expand Level %d child chapters (第 %d 级目录) under parent chapter:\n", level+1, level+1)
	fmt.Fprintf(&b, "- Parent ID: %s\n- Parent Title: %s\n- Parent Scope: %s\n- Parent Brief: %s\n",
		parent.ID, parent.Title, strings.Join(parent.Scope, ", "), parent.Brief)
	fmt.Fprintf(&b, "\nDesign 2 to %d focused child chapters that partition this parent's scope cleanly without overlapping each other.\n", maxChildren)
	if level >= maxDepth {
		b.WriteString("Set `expandable: false` for every child (maximum depth reached).\n")
	} else {
		b.WriteString("Set `expandable: true` ONLY if a child itself contains a large, multi-package subtree worth further breakdown.\n")
	}
	if len(existingIDs) > 0 {
		b.WriteString("Avoid duplicating existing chapter IDs: " + strings.Join(existingIDs, ", ") + "\n")
	}
	b.WriteString("\nScoped directory & file digest:\n")
	b.WriteString(scopeDigest)
	b.WriteString("\nOutput ONLY valid JSON: {\"nodes\": [{\"slug\":..., \"title\":..., \"kind\":..., \"scope\":[...], \"read\":[...], \"brief\":..., \"expandable\": true|false}]}. Language: " + lang + ".")
	return b.String()
}

func buildRepoDigest(root *fsx.Root, files []plan.File, base *plan.Result) string {
	var b strings.Builder
	b.WriteString("## Directory Summary (top 2 levels)\n")
	type bucket struct {
		files int
		bytes int64
		notes []string
	}
	buckets := map[string]*bucket{}
	for _, f := range files {
		if plan.IsTest(f.Path) {
			continue
		}
		segs := strings.Split(f.Path, "/")
		key := "."
		if len(segs) == 2 {
			key = segs[0]
		} else if len(segs) >= 3 {
			key = segs[0] + "/" + segs[1]
		}
		bk := buckets[key]
		if bk == nil {
			bk = &bucket{}
			buckets[key] = bk
		}
		bk.files++
		bk.bytes += f.Size
		baseName := strings.ToLower(path.Base(f.Path))
		if (baseName == "readme.md" || plan.IsManifest(f.Path)) && len(bk.notes) < 2 {
			bk.notes = append(bk.notes, f.Path)
		}
	}
	keys := make([]string, 0, len(buckets))
	for k := range buckets {
		keys = append(keys, k)
	}
	sort.Slice(keys, func(i, j int) bool {
		if buckets[keys[i]].bytes != buckets[keys[j]].bytes {
			return buckets[keys[i]].bytes > buckets[keys[j]].bytes
		}
		return keys[i] < keys[j]
	})
	limit := min(len(keys), 65)
	for _, k := range keys[:limit] {
		bk := buckets[k]
		line := fmt.Sprintf("- %s/ (%d files, %d KB)", k, bk.files, bk.bytes/1024)
		if k == "." {
			line = fmt.Sprintf("- <root> (%d files, %d KB)", bk.files, bk.bytes/1024)
		}
		if len(bk.notes) > 0 {
			line += " [" + strings.Join(bk.notes, ", ") + "]"
		}
		b.WriteString(line + "\n")
	}

	// Include concise excerpts of root README and up to 2 root manifests.
	var keyFiles []string
	for _, f := range files {
		if strings.Contains(f.Path, "/") {
			continue
		}
		l := strings.ToLower(f.Path)
		if strings.HasPrefix(l, "readme") || plan.IsManifest(f.Path) {
			keyFiles = append(keyFiles, f.Path)
		}
	}
	sort.Strings(keyFiles)
	shown := 0
	for _, p := range keyFiles {
		if shown >= 3 {
			break
		}
		data, err := root.ReadFile(p, 4096)
		if err != nil || len(data) == 0 {
			continue
		}
		excerpt := trimLines(string(data), 35, 1600)
		b.WriteString("\n### Excerpt: " + p + "\n")
		b.WriteString(excerpt + "\n")
		shown++
	}
	return b.String()
}

func buildScopeDigest(files []plan.File, scopes []string, maxLines int) string {
	type dirInfo struct {
		count int
		bytes int64
		reps  []string
	}
	dirs := map[string]*dirInfo{}
	var matched []plan.File
	for _, f := range files {
		if !fsx.MatchAny(scopes, f.Path) || plan.IsTest(f.Path) {
			continue
		}
		matched = append(matched, f)
		d := path.Dir(f.Path)
		di := dirs[d]
		if di == nil {
			di = &dirInfo{}
			dirs[d] = di
		}
		di.count++
		di.bytes += f.Size
		if len(di.reps) < 3 && f.Size <= maxCatalogReadBytes && (plan.IsCode(f.Path) || plan.IsManifest(f.Path) || strings.EqualFold(path.Base(f.Path), "readme.md")) {
			di.reps = append(di.reps, f.Path)
		}
	}
	if len(matched) == 0 {
		return ""
	}
	keys := make([]string, 0, len(dirs))
	for k := range dirs {
		keys = append(keys, k)
	}
	sort.Slice(keys, func(i, j int) bool {
		if dirs[keys[i]].bytes != dirs[keys[j]].bytes {
			return dirs[keys[i]].bytes > dirs[keys[j]].bytes
		}
		return keys[i] < keys[j]
	})
	var b strings.Builder
	lines := 0
	for _, k := range keys {
		if lines >= maxLines {
			break
		}
		di := dirs[k]
		fmt.Fprintf(&b, "- %s/ (%d files, %d KB)", k, di.count, di.bytes/1024)
		if len(di.reps) > 0 {
			b.WriteString(": " + strings.Join(di.reps, ", "))
		}
		b.WriteByte('\n')
		lines++
	}
	return b.String()
}

func trimLines(s string, maxLines, maxChars int) string {
	if len(s) > maxChars {
		s = s[:maxChars]
	}
	lines := strings.Split(s, "\n")
	if len(lines) > maxLines {
		lines = lines[:maxLines]
	}
	return strings.TrimSpace(strings.Join(lines, "\n"))
}

func parseCatalogNodes(raw string) ([]rawCatalogNode, error) {
	cleaned := strings.TrimSpace(raw)
	if cleaned == "" {
		return nil, fmt.Errorf("empty catalog response")
	}
	// Strip markdown fences if present.
	if idx := strings.Index(cleaned, "```"); idx >= 0 {
		rest := cleaned[idx+3:]
		if nl := strings.IndexByte(rest, '\n'); nl >= 0 {
			rest = rest[nl+1:]
		}
		if end := strings.Index(rest, "```"); end >= 0 {
			cleaned = strings.TrimSpace(rest[:end])
		}
	}
	// Try object envelope {"nodes": [...]}.
	if objStart := strings.IndexByte(cleaned, '{'); objStart >= 0 {
		if objEnd := strings.LastIndexByte(cleaned, '}'); objEnd > objStart {
			var env rawCatalogEnvelope
			if err := json.Unmarshal([]byte(cleaned[objStart:objEnd+1]), &env); err == nil && len(env.Nodes) > 0 {
				return env.Nodes, nil
			}
		}
	}
	// Fallback: bare JSON array [...].
	if arrStart := strings.IndexByte(cleaned, '['); arrStart >= 0 {
		if arrEnd := strings.LastIndexByte(cleaned, ']'); arrEnd > arrStart {
			var list []rawCatalogNode
			if err := json.Unmarshal([]byte(cleaned[arrStart:arrEnd+1]), &list); err == nil && len(list) > 0 {
				return list, nil
			}
		}
	}
	return nil, fmt.Errorf("could not parse catalog JSON")
}

func sanitizeCatalogNode(
	rn rawCatalogNode,
	parentID string,
	level int,
	orderSeq *int,
	usedIDs map[string]bool,
	fileIndex map[string]bool,
	allFiles []plan.File,
) (observe.CatalogNode, bool) {
	title := strings.TrimSpace(rn.Title)
	if title == "" {
		return observe.CatalogNode{}, false
	}
	seg := knowledge.Slugify(rn.Slug)
	if seg == "" {
		seg = knowledge.Slugify(title)
	}
	if seg == "" {
		seg = fmt.Sprintf("section-%d", *orderSeq+1)
	}
	if len(seg) > 36 {
		seg = strings.Trim(seg[:36], "-")
	}
	id := seg
	if parentID != "" {
		id = parentID + "/" + seg
	}
	if !knowledge.ValidID(id) {
		id = fmt.Sprintf("sec-%d", *orderSeq+1)
		if parentID != "" {
			id = parentID + "/" + id
		}
	}
	if !knowledge.ValidID(id) {
		return observe.CatalogNode{}, false
	}
	if usedIDs[id] {
		for n := 2; n < 50; n++ {
			cand := fmt.Sprintf("%s-%d", id, n)
			if knowledge.ValidID(cand) && !usedIDs[cand] {
				id = cand
				break
			}
		}
		if usedIDs[id] {
			return observe.CatalogNode{}, false
		}
	}
	usedIDs[id] = true

	kind := sanitizeCatalogKind(rn.Kind, id)
	var scopes []string
	if id != "overview" {
		scopes = sanitizeScopes(rn.Scope)
	}
	reads := validateReadFiles(rn.Read, fileIndex, allFiles, scopes)

	*orderSeq++
	return observe.CatalogNode{
		ID:         id,
		ParentID:   parentID,
		Level:      level,
		Order:      *orderSeq,
		Title:      title,
		Kind:       string(kind),
		Scope:      scopes,
		Read:       reads,
		Uses:       rn.Uses,
		Brief:      strings.TrimSpace(rn.Brief),
		Expandable: rn.Expandable && len(scopes) > 0,
	}, true
}

func sanitizeCatalogKind(raw, id string) knowledge.Kind {
	if id == "overview" {
		return knowledge.KindOverview
	}
	if id == "architecture" {
		return knowledge.KindArchitecture
	}
	k := knowledge.Kind(strings.ToLower(strings.TrimSpace(raw)))
	if k.Valid() {
		return k
	}
	return knowledge.KindModule
}

func sanitizeScopes(raw []string) []string {
	seen := map[string]bool{}
	var out []string
	for _, s := range raw {
		s = strings.TrimSpace(s)
		if s == "" || s == "/" || s == "." || s == "./" {
			continue
		}
		if !strings.HasPrefix(s, "/") && !strings.HasPrefix(s, "*") {
			s = "/" + s
		}
		if !strings.ContainsAny(s, "*?") && !strings.HasSuffix(s, "/") && !strings.Contains(path.Base(s), ".") {
			s += "/"
		}
		if _, err := fsx.CompileGlob(s); err != nil {
			continue
		}
		if !seen[s] {
			seen[s] = true
			out = append(out, s)
		}
	}
	return out
}

func validateReadFiles(proposed []string, fileIndex map[string]bool, allFiles []plan.File, scopes []string) []string {
	seen := map[string]bool{}
	var out []string
	for _, p := range proposed {
		p = strings.TrimPrefix(strings.TrimSpace(p), "/")
		if p == "" || seen[p] || !fileIndex[p] {
			continue
		}
		seen[p] = true
		out = append(out, p)
		if len(out) >= 10 {
			break
		}
	}
	if len(out) < 2 {
		for _, fb := range fallbackReadFiles(allFiles, scopes, 8) {
			if !seen[fb] {
				seen[fb] = true
				out = append(out, fb)
				if len(out) >= 8 {
					break
				}
			}
		}
	}
	return out
}

func fallbackReadFiles(files []plan.File, scopes []string, limit int) []string {
	type cand struct {
		path  string
		score int
	}
	var cs []cand
	for _, f := range files {
		if plan.IsTest(f.Path) || f.Size > maxCatalogReadBytes {
			continue
		}
		if len(scopes) > 0 && !fsx.MatchAny(scopes, f.Path) {
			continue
		}
		base := strings.ToLower(path.Base(f.Path))
		score := 0
		switch {
		case base == "readme.md":
			score = 100
		case plan.IsManifest(f.Path):
			score = 80
		case plan.IsCode(f.Path):
			if strings.HasSuffix(base, ".sql") {
				score = 5
			} else {
				score = 40 - strings.Count(f.Path, "/")*3
			}
		default:
			continue
		}
		cs = append(cs, cand{f.Path, score})
	}
	sort.SliceStable(cs, func(i, j int) bool {
		if cs[i].score != cs[j].score {
			return cs[i].score > cs[j].score
		}
		return cs[i].path < cs[j].path
	})
	out := make([]string, 0, min(limit, len(cs)))
	for i := 0; i < len(cs) && i < limit; i++ {
		out = append(out, cs[i].path)
	}
	return out
}
