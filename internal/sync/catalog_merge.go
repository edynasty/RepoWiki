package sync

import (
	"fmt"
	"reflect"
	"slices"
	"sort"
	"strings"
	"time"

	"github.com/edynasty/RepoWiki/internal/observe"
)

// MergeCatalogThreeWay performs a structured three-way merge of CatalogPlan
// snapshots given a common ancestor (base, which may be nil on initial merge),
// ours, and theirs.
//
// Semantics:
//   - A node deleted by one side and untouched by the other stays deleted.
//   - A node deleted by one side but modified by the other is kept (the
//     modified side wins so new edits are not silently discarded).
//   - Nodes added on either side are included and deduplicated by ID.
//   - Nodes modified on both sides take scalar metadata from the newer plan
//     (tie -> ours) and merge Scope/Read/Uses lists cleanly.
//   - Orphaned ParentIDs (whose parent was deleted) are promoted safely, and
//     Order is renormalized monotonically.
func MergeCatalogThreeWay(base, ours, theirs *observe.CatalogPlan) (*observe.CatalogPlan, error) {
	if ours == nil && theirs == nil {
		return nil, fmt.Errorf("cannot merge two nil catalogs")
	}
	if ours == nil {
		cp := cloneCatalog(theirs)
		normalizeCatalogNodes(cp)
		return cp, nil
	}
	if theirs == nil {
		cp := cloneCatalog(ours)
		normalizeCatalogNodes(cp)
		return cp, nil
	}

	baseMap := indexNodes(base)
	oursMap := indexNodes(ours)
	theirsMap := indexNodes(theirs)

	// Collect candidate IDs in stable deterministic order (ours first, then theirs).
	var allIDs []string
	seen := map[string]bool{}
	for _, n := range ours.Nodes {
		if n.ID != "" && !seen[n.ID] {
			seen[n.ID] = true
			allIDs = append(allIDs, n.ID)
		}
	}
	for _, n := range theirs.Nodes {
		if n.ID != "" && !seen[n.ID] {
			seen[n.ID] = true
			allIDs = append(allIDs, n.ID)
		}
	}

	theirsNewer := theirs.Updated.After(ours.Updated)
	var merged []observe.CatalogNode

	for _, id := range allIDs {
		bn, inBase := baseMap[id]
		on, inOurs := oursMap[id]
		tn, inTheirs := theirsMap[id]

		switch {
		case inOurs && inTheirs:
			if inBase {
				oursChanged := !catalogNodeEqual(bn, on)
				theirsChanged := !catalogNodeEqual(bn, tn)
				switch {
				case !oursChanged && theirsChanged:
					merged = append(merged, cloneNode(tn))
				case oursChanged && !theirsChanged:
					merged = append(merged, cloneNode(on))
				case !oursChanged && !theirsChanged:
					merged = append(merged, cloneNode(on))
				default:
					merged = append(merged, mergeNodePair(on, tn, theirsNewer))
				}
			} else {
				merged = append(merged, mergeNodePair(on, tn, theirsNewer))
			}

		case inOurs && !inTheirs:
			if inBase {
				// Deleted in theirs: keep only if ours actually modified it.
				if !catalogNodeEqual(bn, on) {
					merged = append(merged, cloneNode(on))
				}
			} else {
				// Newly added in ours.
				merged = append(merged, cloneNode(on))
			}

		case !inOurs && inTheirs:
			if inBase {
				// Deleted in ours: keep only if theirs actually modified it.
				if !catalogNodeEqual(bn, tn) {
					merged = append(merged, cloneNode(tn))
				}
			} else {
				// Newly added in theirs.
				merged = append(merged, cloneNode(tn))
			}
		}
	}

	res := &observe.CatalogPlan{
		SchemaVersion:  max(ours.SchemaVersion, theirs.SchemaVersion),
		Language:       ours.Language,
		Commit:         ours.Commit,
		MaxDepth:       max(ours.MaxDepth, theirs.MaxDepth),
		BuiltDepth:     max(ours.BuiltDepth, theirs.BuiltDepth),
		Complete:       ours.Complete || theirs.Complete,
		CatalogVersion: max(ours.CatalogVersion, theirs.CatalogVersion) + 1,
		Updated:        ours.Updated,
		Nodes:          merged,
	}
	if res.SchemaVersion == 0 {
		res.SchemaVersion = observe.SchemaVersion
	}
	if res.Language == "" {
		res.Language = theirs.Language
	}
	if theirsNewer {
		if theirs.Language != "" {
			res.Language = theirs.Language
		}
		if theirs.Commit != "" {
			res.Commit = theirs.Commit
		}
		res.Updated = theirs.Updated
	}
	if res.Updated.IsZero() {
		res.Updated = time.Now().UTC()
	}

	normalizeCatalogNodes(res)
	return res, nil
}

func indexNodes(cat *observe.CatalogPlan) map[string]observe.CatalogNode {
	m := map[string]observe.CatalogNode{}
	if cat == nil {
		return m
	}
	for _, n := range cat.Nodes {
		if n.ID != "" {
			m[n.ID] = n
		}
	}
	return m
}

func catalogNodeEqual(a, b observe.CatalogNode) bool {
	return a.ID == b.ID &&
		a.ParentID == b.ParentID &&
		a.Level == b.Level &&
		a.Title == b.Title &&
		a.Kind == b.Kind &&
		a.Brief == b.Brief &&
		a.Expandable == b.Expandable &&
		reflect.DeepEqual(sortedCopy(a.Scope), sortedCopy(b.Scope)) &&
		reflect.DeepEqual(sortedCopy(a.Read), sortedCopy(b.Read)) &&
		reflect.DeepEqual(sortedCopy(a.Uses), sortedCopy(b.Uses))
}

func mergeNodePair(ours, theirs observe.CatalogNode, theirsNewer bool) observe.CatalogNode {
	primary, secondary := ours, theirs
	if theirsNewer {
		primary, secondary = theirs, ours
	}
	out := cloneNode(primary)
	if out.Title == "" {
		out.Title = secondary.Title
	}
	if out.Kind == "" {
		out.Kind = secondary.Kind
	}
	if out.Brief == "" {
		out.Brief = secondary.Brief
	}
	out.Scope = unionStrings(primary.Scope, secondary.Scope)
	out.Read = unionStrings(primary.Read, secondary.Read)
	out.Uses = unionStrings(primary.Uses, secondary.Uses)
	out.Expandable = primary.Expandable || secondary.Expandable
	return out
}

func normalizeCatalogNodes(cat *observe.CatalogPlan) {
	if cat == nil {
		return
	}
	present := make(map[string]bool, len(cat.Nodes))
	dedup := make([]observe.CatalogNode, 0, len(cat.Nodes))
	for _, n := range cat.Nodes {
		id := strings.TrimSpace(n.ID)
		if id == "" || present[id] {
			continue
		}
		present[id] = true
		n.ID = id
		dedup = append(dedup, n)
	}
	// Repair dangling or cyclic parent pointers.
	byID := make(map[string]int, len(dedup))
	for i, n := range dedup {
		byID[n.ID] = i
	}
	for i := range dedup {
		pid := strings.TrimSpace(dedup[i].ParentID)
		if pid == "" {
			continue
		}
		if pid == dedup[i].ID || !present[pid] || hasParentCycle(dedup, byID, dedup[i].ID) {
			dedup[i].ParentID = ""
			dedup[i].Level = 0
		}
	}
	// Recompute Level from parent chain and normalize Order monotonically.
	for i := range dedup {
		level := 0
		cur := dedup[i].ParentID
		for cur != "" && level < 10 {
			level++
			idx, ok := byID[cur]
			if !ok {
				break
			}
			cur = dedup[idx].ParentID
		}
		dedup[i].Level = level
	}
	sort.SliceStable(dedup, func(i, j int) bool {
		oi, oj := dedup[i].Order, dedup[j].Order
		if oi <= 0 {
			oi = 1_000_000 + i
		}
		if oj <= 0 {
			oj = 1_000_000 + j
		}
		if oi != oj {
			return oi < oj
		}
		return dedup[i].ID < dedup[j].ID
	})
	for i := range dedup {
		dedup[i].Order = i + 1
	}
	cat.Nodes = dedup
}

func hasParentCycle(nodes []observe.CatalogNode, byID map[string]int, startID string) bool {
	seen := map[string]bool{startID: true}
	cur := nodes[byID[startID]].ParentID
	for cur != "" {
		if seen[cur] {
			return true
		}
		seen[cur] = true
		idx, ok := byID[cur]
		if !ok {
			return false
		}
		cur = nodes[idx].ParentID
	}
	return false
}

func cloneCatalog(cat *observe.CatalogPlan) *observe.CatalogPlan {
	if cat == nil {
		return nil
	}
	cp := *cat
	cp.Nodes = make([]observe.CatalogNode, len(cat.Nodes))
	for i, n := range cat.Nodes {
		cp.Nodes[i] = cloneNode(n)
	}
	return &cp
}

func cloneNode(n observe.CatalogNode) observe.CatalogNode {
	n.Scope = slices.Clone(n.Scope)
	n.Read = slices.Clone(n.Read)
	n.Uses = slices.Clone(n.Uses)
	return n
}

func sortedCopy(in []string) []string {
	if len(in) == 0 {
		return nil
	}
	cp := slices.Clone(in)
	sort.Strings(cp)
	return cp
}

func unionStrings(a, b []string) []string {
	if len(a) == 0 && len(b) == 0 {
		return nil
	}
	seen := map[string]bool{}
	var out []string
	for _, list := range [][]string{a, b} {
		for _, item := range list {
			s := strings.TrimSpace(item)
			if s == "" || seen[s] {
				continue
			}
			seen[s] = true
			out = append(out, s)
		}
	}
	return out
}
