package generate

import (
	"context"
	"encoding/json"
	"sync"
	"testing"

	"github.com/edynasty/RepoWiki/internal/engine"
	"github.com/edynasty/RepoWiki/internal/observe"
	"github.com/edynasty/RepoWiki/internal/plan"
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
