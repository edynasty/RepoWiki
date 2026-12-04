// Package bench measures the costs that grow with project size: loading and
// indexing the knowledge base, ranking a query, evaluating freshness of every
// entry, and planning. Run with:
//
//	go test -run '^$' -bench . -benchmem ./tests/bench/
//
// Results and their interpretation are recorded in docs/BENCHMARKS.md.
package bench

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/edynasty/RepoWiki/internal/engine"
	"github.com/edynasty/RepoWiki/internal/knowledge"
	"github.com/edynasty/RepoWiki/internal/project"
	"github.com/edynasty/RepoWiki/internal/testenv"
)

var words = strings.Fields(`request handler storage index token cache retry budget session
publish snapshot branch worktree commit plan module entry source evidence freshness anchor
lock journal hook agent model prompt executor search ranking section summary catalog export
config policy secret symlink boundary validation parser schema migration workspace member`)

func word(i int) string { return words[i%len(words)] }

// sourceFile is a 60-line Go file with distinct identifiers.
func sourceFile(pkg string, n int) string {
	var b strings.Builder
	fmt.Fprintf(&b, "package %s\n\n", pkg)
	for i := 0; i < 19; i++ {
		fmt.Fprintf(&b, "// %s%d handles %s for %s.\nfunc %s%d_%d() int { return %d }\n\n", strings.Title(word(n+i)), i, word(n*3+i), word(n+i*7), strings.Title(word(i)), n, i, i)
	}
	return b.String()
}

// project builds a plain directory with files source files in 50
// directories and entries knowledge entries citing three files each.
func setup(b *testing.B, files, entries int) string {
	b.Helper()
	testenv.Isolate(b)
	dir := b.TempDir()
	if r, err := filepath.EvalSymlinks(dir); err == nil {
		dir = r
	}
	m := map[string]string{"go.mod": "module example.com/big\n\ngo 1.22\n"}
	for i := 0; i < files; i++ {
		pkg := fmt.Sprintf("pkg%02d", i%50)
		m[fmt.Sprintf("internal/%s/f%05d.go", pkg, i)] = sourceFile(pkg, i)
	}
	testenv.Write(b, dir, m)
	p, err := project.Discover(context.Background(), dir)
	if err != nil {
		b.Fatal(err)
	}
	if _, err := p.Init(project.InitOptions{}); err != nil {
		b.Fatal(err)
	}
	e, err := engine.OpenProject(p)
	if err != nil {
		b.Fatal(err)
	}
	defer e.Close()
	var es []*knowledge.Entry
	for i := 0; i < entries; i++ {
		var body strings.Builder
		for s := 0; s < 4; s++ {
			fmt.Fprintf(&body, "## %s %s\n\n", strings.Title(word(i+s)), word(i*5+s))
			for w := 0; w < 80; w++ {
				body.WriteString(word(i*13+s*7+w*3) + " ")
			}
			f := (i*3 + s) % files
			fmt.Fprintf(&body, "\n\nSee `internal/pkg%02d/f%05d.go:%d-%d`.\n\n", f%50, f, 3+s*3, 4+s*3)
		}
		es = append(es, &knowledge.Entry{
			ID:      fmt.Sprintf("modules/m%04d", i),
			Kind:    knowledge.KindModule,
			Title:   fmt.Sprintf("%s %s module %d", strings.Title(word(i)), word(i*7), i),
			Summary: fmt.Sprintf("Handles %s and %s for the %s path.", word(i*3), word(i*11), word(i*17)),
			Basis:   knowledge.BasisSource,
			Body:    body.String(),
		})
	}
	if len(es) == 0 {
		return dir
	}
	if _, err := e.Submit(context.Background(), es, engine.SubmitOptions{By: "human"}); err != nil {
		b.Fatal(err)
	}
	return dir
}

func open(b *testing.B, dir string) *engine.Engine {
	e, err := engine.Open(context.Background(), dir)
	if err != nil {
		b.Fatal(err)
	}
	return e
}

var sizes = []struct{ files, entries int }{{1000, 100}, {5000, 1000}}

// BenchmarkLoadIndex: a cold command parses every entry file and builds
// the BM25 index (what each 'rwiki search' process pays once).
func BenchmarkLoadIndex(b *testing.B) {
	for _, s := range sizes {
		b.Run(fmt.Sprintf("entries=%d", s.entries), func(b *testing.B) {
			dir := setup(b, s.files, s.entries)
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				e := open(b, dir)
				if _, err := e.Items(); err != nil {
					b.Fatal(err)
				}
				e.Close()
			}
		})
	}
}

// BenchmarkSearch: one ranked query on a loaded index, including the
// freshness check of the returned hits.
func BenchmarkSearch(b *testing.B) {
	for _, s := range sizes {
		b.Run(fmt.Sprintf("entries=%d", s.entries), func(b *testing.B) {
			dir := setup(b, s.files, s.entries)
			e := open(b, dir)
			defer e.Close()
			ctx := context.Background()
			if _, err := e.Items(); err != nil {
				b.Fatal(err)
			}
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				res, err := e.Search(ctx, engine.SearchOptions{Query: word(i) + " " + word(i*7) + " retry", Limit: 8})
				if err != nil || len(res.Hits) == 0 {
					b.Fatalf("search: %v %d", err, len(res.Hits))
				}
			}
		})
	}
}

// BenchmarkColdSearch: a whole 'rwiki search' minus process start:
// open, load, index, rank, check the hits' freshness.
func BenchmarkColdSearch(b *testing.B) {
	for _, s := range sizes {
		b.Run(fmt.Sprintf("entries=%d", s.entries), func(b *testing.B) {
			dir := setup(b, s.files, s.entries)
			ctx := context.Background()
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				e := open(b, dir)
				if _, err := e.Search(ctx, engine.SearchOptions{Query: "session publish retry", Limit: 8}); err != nil {
					b.Fatal(err)
				}
				e.Close()
			}
		})
	}
}

// BenchmarkStatus: freshness of every entry from a cold engine (reads and
// hashes every cited file once).
func BenchmarkStatus(b *testing.B) {
	for _, s := range sizes {
		b.Run(fmt.Sprintf("entries=%d", s.entries), func(b *testing.B) {
			dir := setup(b, s.files, s.entries)
			ctx := context.Background()
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				e := open(b, dir)
				res, err := e.Status(ctx)
				if err != nil || res.Knowledge.Fresh != s.entries {
					b.Fatalf("status: %v %+v", err, res.Knowledge)
				}
				e.Close()
			}
		})
	}
}

// BenchmarkPlan: module discovery and task planning over the file tree.
func BenchmarkPlan(b *testing.B) {
	for _, s := range sizes {
		b.Run(fmt.Sprintf("files=%d", s.files), func(b *testing.B) {
			dir := setup(b, s.files, 0)
			ctx := context.Background()
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				e := open(b, dir)
				if _, err := e.Plan(ctx, false); err != nil {
					b.Fatal(err)
				}
				e.Close()
			}
		})
	}
}

// BenchmarkIgnoreWalk measures walking a repository with root and nested
// ignore rules (.gitignore, .rwikiignore, and negations) through the
// Universal Ignore Policy Engine.
func BenchmarkIgnoreWalk(b *testing.B) {
	for _, s := range sizes {
		b.Run(fmt.Sprintf("files=%d", s.files), func(b *testing.B) {
			dir := setup(b, s.files, 0)
			testenv.Write(b, dir, map[string]string{
				".gitignore":                  "*.tmp\ninternal/pkg4*/\n",
				".rwikiignore":                "internal/pkg3*/\n!internal/pkg30/f00030.go\n",
				"internal/pkg00/.gitignore":   "*.bak\n",
				"internal/pkg05/.rwikiignore": "*05.go\n",
			})
			ctx := context.Background()
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				p, err := project.Discover(ctx, dir)
				if err != nil {
					b.Fatal(err)
				}
				root, err := p.OpenRoot()
				if err != nil {
					b.Fatal(err)
				}
				files, err := root.Files(ctx)
				root.Close()
				if err != nil || len(files) == 0 {
					b.Fatalf("files: %v count=%d", err, len(files))
				}
			}
		})
	}
}

// BenchmarkKnowledgeSize reports the on-disk size of the knowledge base.
func BenchmarkKnowledgeSize(b *testing.B) {
	for _, s := range sizes {
		b.Run(fmt.Sprintf("entries=%d", s.entries), func(b *testing.B) {
			dir := setup(b, s.files, s.entries)
			var total int64
			filepath.Walk(filepath.Join(dir, ".rwiki", "knowledge"), func(_ string, info os.FileInfo, err error) error {
				if err == nil && !info.IsDir() {
					total += info.Size()
				}
				return nil
			})
			b.ReportMetric(float64(total)/1024, "KiB")
			b.ReportMetric(0, "ns/op")
		})
	}
}
