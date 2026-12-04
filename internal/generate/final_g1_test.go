package generate

import (
	"context"
	"fmt"
	"testing"

	"github.com/edynasty/RepoWiki/internal/knowledge"
	"github.com/edynasty/RepoWiki/internal/llm"
	"github.com/edynasty/RepoWiki/internal/plan"
	"github.com/edynasty/RepoWiki/internal/testenv"
)

func TestG1MixedCitationScopesAtPublication(t *testing.T) {
	const id, path = "modules/a", "internal/a/a.go"
	const original = "package a\n\nfunc A() int { return 1 }\nfunc B() int { return 2 }\n"
	for _, tc := range []struct {
		name   string
		parts  []string
		change bool
		link   bool
		want   bool
	}{
		{"only independent ranges", []string{"2-4"}, false, false, true},
		{"mixed partial", []string{"2-4"}, false, true, false},
		{"mixed split coverage", []string{"1-2", "3-4"}, false, true, true},
		{"mixed clipped tail", []string{"1-3"}, false, true, false},
		{"mixed two versions", []string{"1-2", "3-4"}, true, true, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			testenv.Isolate(t)
			dir := testenv.GitProject(t, map[string]string{"go.mod": "module example.com/g1\n\ngo 1.25\n", path: original})
			e := testenv.Open(t, dir)
			log := &ReadLog{}
			for i, part := range tc.parts {
				if tc.change && i == 1 {
					testenv.Write(t, dir, map[string]string{path: "package a\n// updated\nfunc A() int { return 1 }\nfunc B() int { return 2 }\n"})
				}
				var from, to int
				if _, err := fmt.Sscanf(part, "%d-%d", &from, &to); err != nil {
					t.Fatal(err)
				}
				hash, err := e.Root.HashFile(path)
				if err != nil {
					t.Fatal(err)
				}
				log.recordConfirmedDelivery(fmt.Sprint(i), path, hash, []lineRange{{From: from, To: to}}, true, 0, llm.DeliveryConfirmed)
			}
			task := plan.Task{ID: id, Kind: knowledge.KindModule, Action: plan.ActionCreate}
			ex := &ModelExecutor{Client: llm.NewClient(llm.Config{Model: "fixture"}, llm.NewMeter(llm.Budget{}))}
			r := &runner{eng: e, o: Options{Executor: ex}, rep: &Report{}, writes: newRunWrites(e, []plan.Task{task})}
			body := "## Functions\n\n`internal/a/a.go:2-3` and [B](internal/a/a.go#L4).\n\n## Location\n\nFile `internal/a/a.go`.\n"
			if tc.link {
				body += "\n[Full source](internal/a/a.go).\n"
			}
			reply := BeginMarker + "\n---\nid: modules/a\nkind: module\ntitle: A\nsummary: Module A.\nbasis: source\n---\n\n" + body + EndMarker
			res, issues, err := r.submit(context.Background(), task, reply, "", nil, log)
			if !tc.want {
				if err == nil || !hasIssue(issues, CodeSourceUnread) || (res != nil && res.Published) {
					t.Fatalf("want unread rejection: %+v %v %+v", res, err, issues)
				}
				if rev := e.Store.CurrentRevision(id); rev != "" {
					t.Fatalf("rejected draft was persisted: %s", rev)
				}
				return
			}
			if err != nil || res == nil || !res.Published {
				t.Fatalf("want publication: %+v %v %+v", res, err, issues)
			}
			it, err := e.Item(id)
			if err != nil {
				t.Fatal(err)
			}
			got := map[string]bool{}
			for _, s := range it.Entry.Sources {
				got[s.Lines.String()] = true
			}
			if !got["2-3"] || !got["4"] || got[""] != tc.link {
				t.Fatalf("wrong scopes: %+v", it.Entry.Sources)
			}
		})
	}
}
