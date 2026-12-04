package export_test

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"github.com/edynasty/RepoWiki/internal/export"
	"github.com/edynasty/RepoWiki/internal/testenv"
)

func link(t *testing.T, target, name string) {
	t.Helper()
	if err := os.Symlink(target, name); err != nil {
		t.Skipf("symlinks unavailable: %v", err)
	}
}

func TestExportConfinesOutput(t *testing.T) {
	ctx := context.Background()
	dir := project(t)
	eng := testenv.Open(t, dir)
	t.Run("target alias and state boundary", func(t *testing.T) {
		base := t.TempDir()
		out := filepath.Join(base, "out")
		testenv.Write(t, out, map[string]string{"keep.txt": "keep"})
		alias := filepath.Join(base, "alias")
		link(t, out, alias)
		if r, err := export.Export(ctx, eng, export.Options{Dir: alias, Format: export.FormatJSON, Force: true}); err != nil || len(r.Files) != 2 {
			t.Fatalf("export through explicitly selected alias: %v, %v", r, err)
		}
		state := filepath.Join(base, "state")
		link(t, filepath.Join(dir, ".rwiki"), state)
		if _, err := export.Export(ctx, eng, export.Options{Dir: filepath.Join(state, "out"), Force: true}); err == nil {
			t.Fatal("export accepted a resolved target inside project state")
		}
	})
	for _, rel := range []string{"modules", "modules/x.md", "knowledge.json", export.MarkerName} {
		t.Run(rel, func(t *testing.T) {
			base := t.TempDir()
			out, neighbor := filepath.Join(base, "out"), filepath.Join(base, "outside")
			const sentinel = "unchanged\n"
			testenv.Write(t, neighbor, map[string]string{"x.md": sentinel})
			dest := filepath.Join(out, filepath.FromSlash(rel))
			if err := os.MkdirAll(filepath.Dir(dest), 0o755); err != nil {
				t.Fatal(err)
			}
			target := filepath.Join(neighbor, "x.md")
			if rel == "modules" {
				target = neighbor
			}
			link(t, target, dest)
			opts := export.Options{Dir: out, Force: true}
			if rel == "knowledge.json" {
				opts.Format = export.FormatJSON
			}
			if _, err := export.Export(ctx, eng, opts); err == nil {
				t.Fatal("export accepted a linked output")
			}
			if got, err := os.ReadFile(filepath.Join(neighbor, "x.md")); err != nil || string(got) != sentinel {
				t.Fatalf("neighbor changed: %q, %v", got, err)
			}
		})
	}
}

func TestExportPrunesOnlyUnchangedOutputs(t *testing.T) {
	for _, mode := range []string{"unchanged", "edited", "legacy", "linked-parent"} {
		t.Run(mode, func(t *testing.T) {
			ctx := context.Background()
			out, dir := t.TempDir(), project(t)
			if _, err := export.Export(ctx, testenv.Open(t, dir), export.Options{Dir: out}); err != nil {
				t.Fatal(err)
			}
			page := filepath.Join(out, "modules", "x.md")
			want, err := os.ReadFile(page)
			if err != nil {
				t.Fatal(err)
			}
			switch mode {
			case "edited":
				want = []byte("edited")
				testenv.Write(t, out, map[string]string{"modules/x.md": string(want)})
			case "legacy":
				testenv.Write(t, out, map[string]string{export.MarkerName: `{"format":"markdown","files":["modules/x.md","rwiki-export.json"]}`})
			case "linked-parent":
				neighbor := t.TempDir()
				testenv.Write(t, neighbor, map[string]string{"x.md": string(want)})
				parent := filepath.Dir(page)
				if err := os.Rename(parent, filepath.Join(out, "original")); err != nil {
					t.Fatal(err)
				}
				link(t, neighbor, parent)
				page = filepath.Join(neighbor, "x.md")
			}
			if _, err := export.Export(ctx, testenv.Open(t, dir), export.Options{Dir: out, Format: export.FormatJSON}); err != nil {
				t.Fatal(err)
			}
			got, err := os.ReadFile(page)
			if mode == "unchanged" {
				if !errors.Is(err, os.ErrNotExist) {
					t.Fatalf("obsolete page not pruned: %v", err)
				}
			} else if err != nil || string(got) != string(want) {
				t.Fatalf("pruned or changed ineligible output: %q, %v", got, err)
			}
		})
	}
}

func TestExportDoesNotPruneUnsafeManifestPaths(t *testing.T) {
	base := t.TempDir()
	out, neighbor := filepath.Join(base, "out"), filepath.Join(base, "outside")
	const text = "keep this\n"
	testenv.Write(t, out, map[string]string{"notes.txt": text})
	testenv.Write(t, neighbor, map[string]string{"keep.md": text})
	foreign := filepath.Join(neighbor, "keep.md")
	marker := export.Snapshot{Format: export.FormatMarkdown, Files: []string{export.MarkerName}}
	for _, name := range []string{"../outside/keep.md", filepath.ToSlash(foreign), "notes.txt"} {
		marker.Files = append(marker.Files, name)
		marker.Owned = append(marker.Owned, export.OwnedFile{
			Path: name, Size: int64(len(text)), SHA256: fmt.Sprintf("%x", sha256.Sum256([]byte(text))),
		})
	}
	data, err := json.Marshal(marker)
	if err != nil {
		t.Fatal(err)
	}
	testenv.Write(t, out, map[string]string{export.MarkerName: string(data)})
	eng := testenv.Open(t, project(t))
	if _, err := export.Export(context.Background(), eng, export.Options{Dir: out, Format: export.FormatJSON}); err != nil {
		t.Fatal(err)
	}
	for _, file := range []string{foreign, filepath.Join(out, "notes.txt")} {
		if got, err := os.ReadFile(file); err != nil || string(got) != text {
			t.Fatalf("ineligible file %q changed: %q, %v", file, got, err)
		}
	}
}
