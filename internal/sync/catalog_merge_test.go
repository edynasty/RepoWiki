package sync_test

import (
	"slices"
	"testing"
	"time"

	"github.com/edynasty/RepoWiki/internal/observe"
	wikisync "github.com/edynasty/RepoWiki/internal/sync"
)

func TestMergeCatalogThreeWayPreservesDeletionsAndAdditions(t *testing.T) {
	t0 := time.Date(2026, 12, 20, 10, 0, 0, 0, time.UTC)
	t1 := t0.Add(1 * time.Hour)
	t2 := t0.Add(2 * time.Hour)

	base := &observe.CatalogPlan{
		SchemaVersion: 1,
		Language:      "zh-CN",
		MaxDepth:      3,
		BuiltDepth:    2,
		Complete:      true,
		Updated:       t0,
		Nodes: []observe.CatalogNode{
			{ID: "order", Title: "订单模块", Kind: "module", Level: 0, Order: 1, Scope: []string{"/order/**"}},
			{ID: "payment", Title: "支付模块", Kind: "module", Level: 0, Order: 2, Scope: []string{"/payment/**"}},
			{ID: "inventory", Title: "库存模块", Kind: "module", Level: 0, Order: 3, Scope: []string{"/inventory/**"}},
		},
	}
	// Developer A deletes inventory
	ours := &observe.CatalogPlan{
		SchemaVersion: 1,
		Language:      "zh-CN",
		MaxDepth:      3,
		BuiltDepth:    2,
		Complete:      true,
		Updated:       t1,
		Nodes: []observe.CatalogNode{
			{ID: "order", Title: "订单模块", Kind: "module", Level: 0, Order: 1, Scope: []string{"/order/**"}},
			{ID: "payment", Title: "支付模块", Kind: "module", Level: 0, Order: 2, Scope: []string{"/payment/**"}},
		},
	}
	// Developer B adds refund (and keeps untouched inventory)
	theirs := &observe.CatalogPlan{
		SchemaVersion: 1,
		Language:      "zh-CN",
		MaxDepth:      3,
		BuiltDepth:    2,
		Complete:      true,
		Updated:       t2,
		Nodes: []observe.CatalogNode{
			{ID: "order", Title: "订单模块", Kind: "module", Level: 0, Order: 1, Scope: []string{"/order/**"}},
			{ID: "payment", Title: "支付模块", Kind: "module", Level: 0, Order: 2, Scope: []string{"/payment/**"}},
			{ID: "inventory", Title: "库存模块", Kind: "module", Level: 0, Order: 3, Scope: []string{"/inventory/**"}},
			{ID: "refund", Title: "退款模块", Kind: "module", Level: 0, Order: 4, Scope: []string{"/refund/**"}},
		},
	}

	merged, err := wikisync.MergeCatalogThreeWay(base, ours, theirs)
	if err != nil {
		t.Fatalf("MergeCatalogThreeWay: %v", err)
	}
	var ids []string
	for _, n := range merged.Nodes {
		ids = append(ids, n.ID)
	}
	want := []string{"order", "payment", "refund"}
	if !slices.Equal(ids, want) {
		t.Fatalf("merged node IDs = %v, want %v (inventory must stay deleted)", ids, want)
	}
	for i, n := range merged.Nodes {
		if n.Order != i+1 {
			t.Errorf("node %s order = %d, want %d", n.ID, n.Order, i+1)
		}
	}
}

func TestMergeCatalogThreeWayFixesOrphanParent(t *testing.T) {
	t0 := time.Date(2026, 12, 20, 10, 0, 0, 0, time.UTC)
	base := &observe.CatalogPlan{
		Language: "zh-CN", Complete: true, Updated: t0,
		Nodes: []observe.CatalogNode{
			{ID: "legacy", Title: "Legacy", Kind: "module", Level: 0, Order: 1},
		},
	}
	ours := &observe.CatalogPlan{
		Language: "zh-CN", Complete: true, Updated: t0.Add(time.Minute),
		Nodes: []observe.CatalogNode{},
	}
	theirs := &observe.CatalogPlan{
		Language: "zh-CN", Complete: true, Updated: t0.Add(2 * time.Minute),
		Nodes: []observe.CatalogNode{
			{ID: "legacy", Title: "Legacy", Kind: "module", Level: 0, Order: 1},
			{ID: "legacy/sub", ParentID: "legacy", Title: "Sub", Kind: "module", Level: 1, Order: 2},
		},
	}
	merged, err := wikisync.MergeCatalogThreeWay(base, ours, theirs)
	if err != nil {
		t.Fatalf("MergeCatalogThreeWay: %v", err)
	}
	if len(merged.Nodes) != 1 || merged.Nodes[0].ID != "legacy/sub" {
		t.Fatalf("unexpected merged nodes: %+v", merged.Nodes)
	}
	if merged.Nodes[0].ParentID != "" || merged.Nodes[0].Level != 0 {
		t.Fatalf("orphan child was not promoted: %+v", merged.Nodes[0])
	}
}
