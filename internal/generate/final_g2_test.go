package generate

import (
	"context"
	"strings"
	"testing"

	"github.com/edynasty/RepoWiki/internal/engine"
	"github.com/edynasty/RepoWiki/internal/knowledge"
	"github.com/edynasty/RepoWiki/internal/llm"
	"github.com/edynasty/RepoWiki/internal/plan"
	"github.com/edynasty/RepoWiki/internal/testenv"
)

func TestG2FactChangesAtPublication(t *testing.T) {
	const id, a, b = "modules/a", "internal/a/a.go", "internal/a/b.go"
	const body = "## Behavior\n\nA returns one `internal/a/a.go:3-4`.\n\nB returns two `internal/a/b.go:3-4`.\n"
	for _, tc := range []struct {
		name, title, summary, body string
		read                       []string
		want                       string
	}{
		{"unchanged", "A", "A and B.", body, nil, "unchanged"},
		{"formatting only", "A", "A and B.", "\n" + strings.ReplaceAll(body, "\n\n", "\n\n\n"), nil, "updated"},
		{"summary only", "A", "A returns nine.", body, nil, "rejected"},
		{"title only", "A always fails", "A and B.", body, nil, "rejected"},
		{"changed citation-bearing prose", "A", "A and B.", strings.Replace(body, "returns one", "returns nine", 1), nil, "rejected"},
		{"duplicated previously cited block", "A", "A and B.", body + "\nA returns one `internal/a/a.go:3-4`.\n", nil, "rejected"},
		{"added uncited claim", "A", "A and B.", body + "\nA is never called.\n", nil, "rejected"},
		{"deleted original and rearranged facts", "A", "A and B.", "## Behavior\n\nB returns one `internal/a/b.go:3-4`.\n", nil, "rejected"},
		{"legitimate localized change", "A", "A and B.", strings.Replace(body, "A returns one", "A returns 1", 1), []string{a}, "updated"},
		{"changed body and summary, partial evidence", "A", "A returns 1; B returns 2.", strings.Replace(body, "A returns one", "A returns 1", 1), []string{a}, "rejected"},
		{"changed body and summary, fresh evidence", "A", "A returns 1; B returns 2.", strings.Replace(body, "A returns one", "A returns 1", 1), []string{a, b}, "updated"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			testenv.Isolate(t)
			ctx := context.Background()
			dir := testenv.GitProject(t, map[string]string{"go.mod": "module example.com/g2\n\ngo 1.25\n", a: "package a\n\nfunc A() int { return 1 }\n// end\n", b: "package a\n\nfunc B() int { return 2 }\n// end\n"})
			e := testenv.Open(t, dir)
			seed := &knowledge.Entry{ID: id, Kind: knowledge.KindModule, Title: "A", Summary: "A and B.", Basis: knowledge.BasisSource, Body: body}
			if res, err := e.Submit(ctx, []*knowledge.Entry{seed}, engine.SubmitOptions{By: "agent"}); err != nil || !res.Published {
				t.Fatalf("seed: %+v %v", res, err)
			}
			it, err := e.Item(id)
			if err != nil {
				t.Fatal(err)
			}
			carried := buildCarriedEvidence(ctx, e.Root, it.Entry)
			rev := e.Store.CurrentRevision(id)
			log := &ReadLog{}
			for _, p := range tc.read {
				h, err := e.Root.HashFile(p)
				if err != nil {
					t.Fatal(err)
				}
				log.noteVisibleRanges(p, h, []lineRange{{3, 4}}, true)
			}
			task := plan.Task{ID: id, Kind: knowledge.KindModule, Action: plan.ActionRefresh}
			ex := &ModelExecutor{Client: llm.NewClient(llm.Config{Model: "fixture"}, llm.NewMeter(llm.Budget{}))}
			r := &runner{eng: e, o: Options{Executor: ex}, rep: &Report{}, writes: newRunWrites(e, []plan.Task{task})}
			reply := BeginMarker + "\n---\nid: modules/a\nkind: module\ntitle: " + tc.title + "\nsummary: " + tc.summary + "\nbasis: source\n---\n\n" + tc.body + EndMarker
			res, _, issues, err := r.submitAttempt(ctx, task, reply, rev, nil, log, carried, nil)
			if res == nil || len(res.Items) != 1 || res.Items[0].Action != tc.want {
				t.Fatalf("want %s: %+v %v %+v", tc.want, res, err, issues)
			}
			if tc.want == "rejected" {
				if err == nil || !hasIssue(issues, CodeSourceUnread) || e.Store.CurrentRevision(id) != rev {
					t.Fatalf("unauthorized publication: %+v %v %+v", res, err, issues)
				}
			} else if err != nil || res.Published != (tc.want == "updated") {
				t.Fatalf("valid entry: %+v %v", res, err)
			}
		})
	}
}

func TestG2SiblingChangedAfterPrepareNeedsReread(t *testing.T) {
	testenv.Isolate(t)
	ctx := context.Background()
	const id, a, b = "modules/a", "internal/a/a.go", "internal/a/b.go"
	const body = "## Behavior\n\nA (`internal/a/a.go:3`) calls B (`internal/a/b.go:3`).\n"
	dir := testenv.GitProject(t, map[string]string{"go.mod": "module example.com/g2\n\ngo 1.25\n", a: "package a\n\nfunc A() int { return B() }\n", b: "package a\n\nfunc B() int { return 2 }\n"})
	e := testenv.Open(t, dir)
	seed := &knowledge.Entry{ID: id, Kind: knowledge.KindModule, Title: "A", Summary: "A and B.", Basis: knowledge.BasisSource, Body: body}
	if _, err := e.Submit(ctx, []*knowledge.Entry{seed}, engine.SubmitOptions{By: "agent"}); err != nil {
		t.Fatal(err)
	}
	it, err := e.Item(id)
	if err != nil {
		t.Fatal(err)
	}
	carried := buildCarriedEvidence(ctx, e.Root, it.Entry)
	rev := e.Store.CurrentRevision(id)
	testenv.Write(t, dir, map[string]string{b: "package a\n\nfunc B() int { return 3 }\n"})
	log := &ReadLog{}
	read := func(p string) {
		h, err := e.Root.HashFile(p)
		if err != nil {
			t.Fatal(err)
		}
		log.noteVisibleRanges(p, h, []lineRange{{3, 3}}, true)
	}
	read(b)
	task := plan.Task{ID: id, Kind: knowledge.KindModule, Action: plan.ActionRefresh}
	ex := &ModelExecutor{Client: llm.NewClient(llm.Config{Model: "fixture"}, llm.NewMeter(llm.Budget{}))}
	r := &runner{eng: e, o: Options{Executor: ex}, rep: &Report{}, writes: newRunWrites(e, []plan.Task{task})}
	reply := BeginMarker + "\n---\nid: modules/a\nkind: module\ntitle: A\nsummary: A and B.\nbasis: source\n---\n\n" + body + EndMarker
	if res, _, issues, err := r.submitAttempt(ctx, task, reply, rev, nil, log, carried, nil); err == nil || res.Published || !hasIssue(issues, CodeSourceUnread) || e.Store.CurrentRevision(id) != rev {
		t.Fatalf("changed sibling must invalidate inheritance for the block: %+v %v %+v", res, err, issues)
	}
	read(a)
	if res, _, issues, err := r.submitAttempt(ctx, task, reply, rev, nil, log, carried, nil); err != nil || !res.Published {
		t.Fatalf("current delivery of both dependencies should publish: %+v %v %+v", res, err, issues)
	}
}
