package generate

import (
	"context"
	"encoding/json"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"github.com/edynasty/RepoWiki/internal/engine"
	"github.com/edynasty/RepoWiki/internal/knowledge"
	"github.com/edynasty/RepoWiki/internal/llm"
	"github.com/edynasty/RepoWiki/internal/observe"
	"github.com/edynasty/RepoWiki/internal/plan"
	"github.com/edynasty/RepoWiki/internal/testenv"
)

type fakeCatalogCompleter struct {
	mu      sync.Mutex
	calls   int
	replies func(call int, userPrompt string) string
}

func (f *fakeCatalogCompleter) CompleteText(_ context.Context, _ string, userPrompt string, _ string) (string, error) {
	f.mu.Lock()
	f.calls++
	n := f.calls
	f.mu.Unlock()
	return f.replies(n, userPrompt), nil
}

func TestPlanProgressiveCatalogMultiLevel(t *testing.T) {
	dir := t.TempDir()
	eng, err := engine.Open(context.Background(), dir)
	if err != nil {
		t.Fatalf("engine.Open: %v", err)
	}
	defer eng.Close()

	// Build synthetic multi-level repo file list (backend/auth, backend/order, frontend/web)
	var files []plan.File
	files = append(files, plan.File{Path: "README.md", Size: 1024})
	for _, pkg := range []string{
		"backend/auth/token", "backend/auth/rbac", "backend/auth/oauth",
		"backend/order/service", "backend/order/repo", "backend/order/api",
	} {
		for i := 0; i < 6; i++ {
			files = append(files, plan.File{Path: pkg + "/file" + string(rune('a'+i)) + ".go", Size: 4096})
		}
	}
	for i := 0; i < 4; i++ {
		files = append(files, plan.File{Path: "frontend/web/page" + string(rune('a'+i)) + ".tsx", Size: 2048})
	}

	comp := &fakeCatalogCompleter{
		replies: func(call int, userPrompt string) string {
			if call == 1 {
				// Level 0 (1级目录)
				b, _ := json.Marshal(rawCatalogEnvelope{Nodes: []rawCatalogNode{
					{Slug: "overview", Title: "项目总览与快速开始", Kind: "overview", Read: []string{"README.md"}, Brief: "overview brief", Expandable: false},
					{Slug: "backend-core", Title: "后端核心服务", Kind: "module", Scope: []string{"/backend/"}, Read: []string{"backend/auth/token/filea.go"}, Brief: "backend brief", Expandable: true},
					{Slug: "frontend", Title: "前端应用", Kind: "module", Scope: []string{"/frontend/"}, Read: []string{"frontend/web/pagea.tsx"}, Brief: "frontend brief", Expandable: false},
				}})
				return "```json\n" + string(b) + "\n```"
			}
			// Level 1 (2级目录) under backend-core -> mark auth expandable for Level 2 (3级目录)!
			if containsAll(userPrompt, "Parent ID: backend-core") {
				b, _ := json.Marshal(rawCatalogEnvelope{Nodes: []rawCatalogNode{
					{Slug: "auth", Title: "认证与权限子系统", Kind: "module", Scope: []string{"/backend/auth/"}, Read: []string{"backend/auth/token/filea.go"}, Brief: "auth brief", Expandable: true},
					{Slug: "order", Title: "订单核心子系统", Kind: "module", Scope: []string{"/backend/order/"}, Read: []string{"backend/order/service/filea.go"}, Brief: "order brief", Expandable: false},
				}})
				return string(b)
			}
			// Level 2 (3级目录) under backend-core/auth
			if containsAll(userPrompt, "Parent ID: backend-core/auth") {
				b, _ := json.Marshal(rawCatalogEnvelope{Nodes: []rawCatalogNode{
					{Slug: "token", Title: "Token 签发与校验", Kind: "interface", Scope: []string{"/backend/auth/token/"}, Read: []string{"backend/auth/token/filea.go"}, Brief: "token brief", Expandable: false},
					{Slug: "rbac", Title: "RBAC 权限模型", Kind: "workflow", Scope: []string{"/backend/auth/rbac/"}, Read: []string{"backend/auth/rbac/filea.go"}, Brief: "rbac brief", Expandable: false},
				}})
				return string(b)
			}
			return `{"nodes": []}`
		},
	}

	var seenDepths []int
	var seenCounts []int
	cat, err := PlanProgressiveCatalog(
		context.Background(),
		eng,
		files,
		&plan.Result{},
		comp,
		CatalogPlanOptions{MaxDepth: 3, Concurrency: 2, Language: "zh-CN", Commit: "abc1234"},
		func(depth int, _ string, nodes []observe.CatalogNode) {
			seenDepths = append(seenDepths, depth)
			seenCounts = append(seenCounts, len(nodes))
		},
	)
	if err != nil {
		t.Fatalf("PlanProgressiveCatalog: %v", err)
	}
	if cat.BuiltDepth != 3 {
		t.Fatalf("BuiltDepth = %d, want 3 (L1 -> L2 -> L3)", cat.BuiltDepth)
	}
	if len(cat.Nodes) != 7 {
		t.Fatalf("len(Nodes) = %d, want 7 (3 L0 + 2 L1 + 2 L2), got %+v", len(cat.Nodes), cat.Nodes)
	}
	// Verify progressive growth: 0 -> 3 (L1) -> 5 (L2) -> 7 (L3)
	if len(seenCounts) < 4 || seenCounts[1] != 3 || seenCounts[len(seenCounts)-1] != 7 {
		t.Fatalf("expected progressive counts growing 0 -> 3 -> ... -> 7, got depths=%v counts=%v", seenDepths, seenCounts)
	}

	// Verify CatalogToTasks ordering puts overview first (Phase 0), then L0 (Phase 1), L1 (Phase 2), L2 (Phase 3)
	tasks := CatalogToTasks(cat, map[string]bool{})
	if len(tasks) != 7 {
		t.Fatalf("len(tasks) = %d, want 7", len(tasks))
	}
	if tasks[0].ID != "overview" || tasks[0].Phase != 0 {
		t.Fatalf("tasks[0] = %s (phase %d), want overview (phase 0)", tasks[0].ID, tasks[0].Phase)
	}
}

func TestBuildStableProjectContextPrefersProgressiveCatalog(t *testing.T) {
	base := &plan.Result{
		Modules: []plan.Module{
			{ID: "modules/cmd", Dir: "cmd", Files: 2},
			{ID: "modules/daemon", Dir: "internal/daemon", Files: 10},
		},
	}
	cat := &observe.CatalogPlan{
		Language: "zh-CN",
		Complete: true,
		Nodes: []observe.CatalogNode{
			{ID: "overview", Level: 0, Order: 1, Title: "项目总览与快速开始", Kind: "overview"},
			{ID: "daemon-core", Level: 0, Order: 2, Title: "守护进程与核心引擎", Kind: "module", Scope: []string{"/cmd/", "/internal/daemon/"}},
		},
	}
	got := buildStableProjectContext(base, cat)
	if !containsAll(got, "daemon-core", "守护进程与核心引擎") {
		t.Fatalf("expected catalog chapter IDs in project context, got:\n%s", got)
	}
	if containsStr(got, "modules/cmd") || containsStr(got, "modules/daemon") {
		t.Fatalf("progressive catalog project context must not leak baseline modules/* IDs:\n%s", got)
	}
	// Baseline mode (cat == nil) keeps modules/* output.
	baseCtx := buildStableProjectContext(base, nil)
	if !containsAll(baseCtx, "modules/cmd", "modules/daemon") {
		t.Fatalf("baseline project context missing modules/*:\n%s", baseCtx)
	}
}

func TestDetectCatalogDriftUncoveredAndObsolete(t *testing.T) {
	files := []plan.File{
		{Path: "README.md", Size: 500},
		{Path: "cmd/tool/main.go", Size: 5000},
		{Path: "internal/daemon/server.go", Size: 20000},
		{Path: "internal/mcphub/hub.go", Size: 25000},
		{Path: "desktop/windows/app.go", Size: 25000},
	}
	base := plan.Build(plan.Inputs{Files: files})
	cat := &observe.CatalogPlan{
		Language: "zh-CN",
		Complete: true,
		Nodes: []observe.CatalogNode{
			{ID: "overview", Level: 0, Order: 1, Title: "项目总览", Kind: "overview"},
			{ID: "daemon-core", Level: 0, Order: 2, Title: "守护进程核心", Kind: "workflow", Scope: []string{"/cmd/tool/", "/internal/daemon/"}},
			{ID: "legacy-sync", Level: 0, Order: 3, Title: "旧同步服务", Kind: "module", Scope: []string{"/internal/legacy/"}},
		},
	}

	drift := DetectCatalogDrift(cat, files, base)
	if !drift.HasChanges() {
		t.Fatalf("expected drift changes, got %+v", drift)
	}
	uncoveredIDs := map[string]bool{}
	for _, m := range drift.UncoveredModules {
		uncoveredIDs[m.ID] = true
	}
	if uncoveredIDs["modules/cmd"] || uncoveredIDs["modules/daemon"] {
		t.Fatalf("covered modules reported as uncovered: %+v", drift.UncoveredModules)
	}
	if !uncoveredIDs["modules/mcphub"] || !uncoveredIDs["modules/windows"] {
		t.Fatalf("expected modules/mcphub and modules/windows uncovered, got %+v", drift.UncoveredModules)
	}
	if len(drift.ObsoleteNodes) != 1 || drift.ObsoleteNodes[0] != "legacy-sync" {
		t.Fatalf("obsolete nodes = %v, want [legacy-sync]", drift.ObsoleteNodes)
	}
}

func TestEvolveProgressiveCatalogMinimalPatchAndSafety(t *testing.T) {
	dir := t.TempDir()
	eng, err := engine.Open(context.Background(), dir)
	if err != nil {
		t.Fatalf("engine.Open: %v", err)
	}
	defer eng.Close()

	files := []plan.File{
		{Path: "README.md", Size: 500},
		{Path: "internal/daemon/server.go", Size: 20000},
		{Path: "internal/mcphub/hub.go", Size: 25000},
		{Path: "desktop/windows/app.go", Size: 25000},
	}
	base := plan.Build(plan.Inputs{Files: files})
	existing := &observe.CatalogPlan{
		Language:   "zh-CN",
		MaxDepth:   3,
		BuiltDepth: 1,
		Complete:   true,
		Nodes: []observe.CatalogNode{
			{ID: "overview", Level: 0, Order: 1, Title: "项目总览", Kind: "overview", Uses: []string{"daemon-core", "legacy-sync"}},
			{ID: "daemon-core", Level: 0, Order: 2, Title: "守护进程核心", Kind: "module", Scope: []string{"/internal/daemon/"}, Read: []string{"internal/daemon/server.go"}},
			{ID: "legacy-sync", Level: 0, Order: 3, Title: "旧同步服务", Kind: "module", Scope: []string{"/internal/legacy/"}},
		},
	}
	drift := DetectCatalogDrift(existing, files, base)

	// Model proposes adding mcphub under daemon-core, adding windows as top-level,
	// removing obsolete legacy-sync, AND maliciously trying to remove healthy daemon-core + overview.
	comp := &fakeCatalogCompleter{
		replies: func(_ int, _ string) string {
			return `{
				"add": [
					{"parent_id": "daemon-core", "slug": "mcp-hub", "title": "MCP Hub 工具路由", "kind": "module", "scope": ["/internal/mcphub/"], "read": ["internal/mcphub/hub.go"], "brief": "Document MCP Hub.", "expandable": false},
					{"parent_id": "", "slug": "windows-desktop", "title": "Windows 桌面端", "kind": "module", "scope": ["/desktop/windows/"], "read": ["desktop/windows/app.go"], "brief": "Document Windows client.", "expandable": false}
				],
				"update_scope": [],
				"remove": ["legacy-sync", "daemon-core", "overview"]
			}`
		},
	}

	ev, err := EvolveProgressiveCatalog(context.Background(), eng, existing, files, base, drift, comp, CatalogEvolutionOptions{
		CatalogPlanOptions: CatalogPlanOptions{MaxDepth: 3, Language: "zh-CN", Commit: "def5678"},
		AllowRemovals:      true,
	})
	if err != nil {
		t.Fatalf("EvolveProgressiveCatalog: %v", err)
	}
	// Only obsolete legacy-sync may be removed; healthy daemon-core and overview must survive.
	if len(ev.RemovedIDs) != 1 || ev.RemovedIDs[0] != "legacy-sync" {
		t.Fatalf("RemovedIDs = %v, want [legacy-sync]", ev.RemovedIDs)
	}
	if len(ev.AddedIDs) != 2 {
		t.Fatalf("AddedIDs = %v, want 2 added nodes", ev.AddedIDs)
	}
	if !ev.OverviewDirty {
		t.Fatalf("expected OverviewDirty = true after top-level chapter add/remove")
	}
	nodeByID := map[string]observe.CatalogNode{}
	for _, n := range ev.Catalog.Nodes {
		nodeByID[n.ID] = n
	}
	if _, ok := nodeByID["daemon-core"]; !ok {
		t.Fatalf("healthy daemon-core was erroneously removed")
	}
	if _, ok := nodeByID["legacy-sync"]; ok {
		t.Fatalf("obsolete legacy-sync should have been removed")
	}
	mcpNode, ok := nodeByID["daemon-core/mcp-hub"]
	if !ok || mcpNode.ParentID != "daemon-core" || mcpNode.Level != 1 {
		t.Fatalf("expected daemon-core/mcp-hub at level 1, got %+v", mcpNode)
	}
	winNode, ok := nodeByID["windows-desktop"]
	if !ok || winNode.ParentID != "" || winNode.Level != 0 {
		t.Fatalf("expected windows-desktop at level 0, got %+v", winNode)
	}
	// Order: overview (1) -> daemon-core (2) -> daemon-core/mcp-hub (3) -> windows-desktop (4)
	if mcpNode.Order != 3 || winNode.Order != 4 {
		t.Fatalf("unexpected order: daemon-core=%d mcp-hub=%d windows-desktop=%d", nodeByID["daemon-core"].Order, mcpNode.Order, winNode.Order)
	}
	if !containsAll(strings.Join(nodeByID["overview"].Uses, ","), "daemon-core", "windows-desktop") || containsStr(strings.Join(nodeByID["overview"].Uses, ","), "legacy-sync") {
		t.Fatalf("overview.Uses not recomputed cleanly: %v", nodeByID["overview"].Uses)
	}
}

func TestRunProgressiveSingleEntryMountsIntoSemanticCatalog(t *testing.T) {
	testenv.Isolate(t)
	dir := sampleProject(t)
	e := testenv.Open(t, dir)
	ctx := context.Background()

	// Seed existing progressive catalog covering alpha + cmd, leaving beta uncovered.
	st := observe.NewWorktreeStore(e.P.Home, filepath.Base(e.P.StateDir()))
	if err := st.WriteCatalog(observe.CatalogPlan{
		Language:   "en",
		MaxDepth:   3,
		BuiltDepth: 1,
		Complete:   true,
		Nodes: []observe.CatalogNode{
			{ID: "overview", Level: 0, Order: 1, Title: "Project Overview", Kind: "overview", Read: []string{"README.md"}},
			{ID: "core-services", Level: 0, Order: 2, Title: "Core Services", Kind: "module", Scope: []string{"/cmd/", "/internal/alpha/"}, Read: []string{"internal/alpha/alpha.go"}},
		},
	}); err != nil {
		t.Fatalf("WriteCatalog: %v", err)
	}
	// Pre-publish existing entries so only the newly mounted chapter should be created.
	for _, spec := range []struct{ id, kind, title, src string }{
		{"overview", "overview", "Project Overview", "README.md"},
		{"core-services", "module", "Core Services", "internal/alpha/alpha.go"},
	} {
		en, err := knowledge.Parse([]byte("---\nid: " + spec.id + "\nkind: " + spec.kind + "\ntitle: " + spec.title + "\nsummary: Existing.\nbasis: source\n---\nSee `" + spec.src + ":1-2`.\n"))
		if err != nil {
			t.Fatalf("Parse %s: %v", spec.id, err)
		}
		if _, err := e.Submit(ctx, []*knowledge.Entry{en}, engine.SubmitOptions{}); err != nil {
			t.Fatalf("Submit %s: %v", spec.id, err)
		}
	}

	fm := newFakeModel(t)
	fm.hook = func(_ int, _ string, _ string, msgs []map[string]any) (string, bool) {
		for _, m := range msgs {
			c, _ := m["content"].(string)
			if strings.Contains(c, "Incrementally evolve the existing semantic Wiki catalog") {
				return `{"add":[{"parent_id":"core-services","slug":"beta-engine","title":"Beta Engine","kind":"module","scope":["/internal/beta/"],"read":["internal/beta/beta.go"],"brief":"Document beta.","expandable":false}],"update_scope":[],"remove":[]}`, true
			}
		}
		return "", false
	}

	rep, err := Run(ctx, e, Options{
		Executor:           modelExecutor(t, e, fm.srv.URL, llm.Budget{}),
		Operation:          "generate",
		ProgressiveCatalog: true,
		Only:               []string{"modules/beta"},
	})
	if err != nil {
		t.Fatalf("Run: %v", err)
	}
	got := statuses(rep)
	if got["core-services/beta-engine"] != StatusPublished || len(got) != 1 {
		t.Fatalf("expected only semantic chapter core-services/beta-engine published, got %v", got)
	}
	if e.Store.Exists("modules/beta") {
		t.Fatalf("raw modules/beta entry must not be created in progressive catalog mode")
	}
	updatedCat, err := st.ReadCatalog()
	if err != nil || updatedCat == nil {
		t.Fatalf("ReadCatalog: %v", err)
	}
	found := false
	for _, n := range updatedCat.Nodes {
		if n.ID == "core-services/beta-engine" && n.ParentID == "core-services" {
			found = true
		}
	}
	if !found {
		t.Fatalf("updated catalog missing core-services/beta-engine: %+v", updatedCat.Nodes)
	}
}

func TestRunProgressiveUpdateCreateEvolvesCatalogWithoutRewritingUntouched(t *testing.T) {
	testenv.Isolate(t)
	dir := sampleProject(t)
	e := testenv.Open(t, dir)
	ctx := context.Background()

	st := observe.NewWorktreeStore(e.P.Home, filepath.Base(e.P.StateDir()))
	if err := st.WriteCatalog(observe.CatalogPlan{
		Language:   "en",
		MaxDepth:   3,
		BuiltDepth: 1,
		Complete:   true,
		Nodes: []observe.CatalogNode{
			{ID: "overview", Level: 0, Order: 1, Title: "Project Overview", Kind: "overview", Read: []string{"README.md"}, Uses: []string{"core-services", "legacy-removed"}},
			{ID: "core-services", Level: 0, Order: 2, Title: "Core Services", Kind: "module", Scope: []string{"/cmd/", "/internal/alpha/"}, Read: []string{"internal/alpha/alpha.go"}},
			{ID: "legacy-removed", Level: 0, Order: 3, Title: "Legacy Removed", Kind: "module", Scope: []string{"/internal/deleted/"}},
		},
	}); err != nil {
		t.Fatalf("WriteCatalog: %v", err)
	}
	for _, spec := range []struct{ id, kind, title, src, scope string }{
		{"overview", "overview", "Project Overview", "README.md", ""},
		{"core-services", "module", "Core Services", "internal/alpha/alpha.go", "\nscope:\n  - /cmd/\n  - /internal/alpha/"},
		{"legacy-removed", "module", "Legacy Removed", "README.md", "\nscope:\n  - /internal/deleted/"},
	} {
		en, err := knowledge.Parse([]byte("---\nid: " + spec.id + "\nkind: " + spec.kind + "\ntitle: " + spec.title + "\nsummary: Existing.\nbasis: source" + spec.scope + "\n---\nSee `" + spec.src + ":1-2`.\n"))
		if err != nil {
			t.Fatalf("Parse %s: %v", spec.id, err)
		}
		if _, err := e.Submit(ctx, []*knowledge.Entry{en}, engine.SubmitOptions{}); err != nil {
			t.Fatalf("Submit %s: %v", spec.id, err)
		}
	}

	fm := newFakeModel(t)
	var sawCatalogProjectContext bool
	fm.hook = func(_ int, _ string, _ string, msgs []map[string]any) (string, bool) {
		for _, m := range msgs {
			c, _ := m["content"].(string)
			if strings.Contains(c, "Catalog chapters (use these exact IDs") {
				sawCatalogProjectContext = true
			}
			if strings.Contains(c, "Incrementally evolve the existing semantic Wiki catalog") {
				return `{"add":[{"parent_id":"","slug":"beta-subsystem","title":"Beta Subsystem","kind":"module","scope":["/internal/beta/"],"read":["internal/beta/beta.go"],"brief":"Document beta.","expandable":false}],"update_scope":[],"remove":["legacy-removed"]}`, true
			}
		}
		return "", false
	}

	// First verify --no-evolve-catalog keeps catalog frozen.
	repFrozen, err := Run(ctx, e, Options{
		Executor:           modelExecutor(t, e, fm.srv.URL, llm.Budget{}),
		Operation:          "update",
		Actions:            map[string]bool{plan.ActionCreate: true, plan.ActionRefresh: true, plan.ActionExtend: true},
		ProgressiveCatalog: true,
		NoEvolveCatalog:    true,
	})
	if err != nil {
		t.Fatalf("Run frozen: %v", err)
	}
	if len(repFrozen.Tasks) != 0 {
		t.Fatalf("expected 0 tasks with NoEvolveCatalog, got %+v", repFrozen.Tasks)
	}

	// Now run update --create --progressive-catalog (default auto-evolution).
	rep, err := Run(ctx, e, Options{
		Executor:           modelExecutor(t, e, fm.srv.URL, llm.Budget{}),
		Operation:          "update",
		Actions:            map[string]bool{plan.ActionCreate: true, plan.ActionRefresh: true, plan.ActionExtend: true},
		ProgressiveCatalog: true,
	})
	if err != nil {
		t.Fatalf("Run evolve: %v", err)
	}
	got := statuses(rep)
	if got["beta-subsystem"] != StatusPublished {
		t.Fatalf("expected beta-subsystem published, got %v", got)
	}
	if _, touched := got["core-services"]; touched {
		t.Fatalf("untouched existing core-services must not be rewritten, got %v", got)
	}
	if got["overview"] != StatusPublished && got["overview"] != StatusUnchanged {
		t.Fatalf("expected overview refreshed after top-level catalog change, got %v", got)
	}
	if !sawCatalogProjectContext {
		t.Fatalf("expected tasks to receive semantic Catalog chapters project context")
	}
	updatedCat, err := st.ReadCatalog()
	if err != nil || updatedCat == nil {
		t.Fatalf("ReadCatalog: %v", err)
	}
	for _, n := range updatedCat.Nodes {
		if n.ID == "legacy-removed" {
			t.Fatalf("obsolete legacy-removed should have been pruned from catalog.json")
		}
	}
}

func containsAll(s string, subs ...string) bool {
	for _, sub := range subs {
		if len(sub) > 0 && !containsStr(s, sub) {
			return false
		}
	}
	return true
}

func containsStr(s, sub string) bool {
	for i := 0; i+len(sub) <= len(s); i++ {
		if s[i:i+len(sub)] == sub {
			return true
		}
	}
	return false
}
