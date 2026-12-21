package cli

import (
	"context"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/edynasty/RepoWiki/internal/engine"
	"github.com/edynasty/RepoWiki/internal/gitx"
	"github.com/edynasty/RepoWiki/internal/hooks"
	"github.com/edynasty/RepoWiki/internal/merge"
	"github.com/edynasty/RepoWiki/internal/project"
)

// cmdMergeDriver implements Git's custom merge driver:
//
//	rwiki merge-driver <base> <ours> <theirs> <path>
func cmdMergeDriver(ctx context.Context, env *Env, args []string) error {
	if len(args) < 4 {
		return usagef("merge-driver: want <base> <ours> <theirs> <path>")
	}
	basePath, oursPath, theirsPath, relPath := args[0], args[1], args[2], args[3]
	stateDir := ""
	repoRoot := env.Dir
	if p, err := project.Discover(ctx, env.Dir); err == nil {
		stateDir = p.StateDir()
		repoRoot = p.Root
	}
	code, err := merge.RunMergeDriver(ctx, repoRoot, stateDir, basePath, oursPath, theirsPath, relPath)
	if err != nil {
		return err
	}
	if code != 0 {
		return exitError{code}
	}
	return nil
}

// cmdMergeResolve resolves pre-existing Git merge conflicts under .rwiki/ or
// applies a user-confirmed resolution for a human-authored (managed: false) entry.
func cmdMergeResolve(ctx context.Context, env *Env, args []string) error {
	f := newFlags("merge-resolve", 0, 0)
	applyPath := f.String("apply-path", "", "apply confirmed resolution to this .rwiki/knowledge/*.md path and git add")
	filePath := f.String("file", "", "file containing confirmed resolved Markdown (or '-' for stdin)")
	if _, err := f.Parse(args); err != nil {
		return err
	}
	p, err := project.Discover(ctx, env.Dir)
	if err != nil {
		return err
	}
	if p.Git == nil {
		return &engine.Error{Code: engine.CodeInvalidInput, Msg: "merge-resolve requires a git repository"}
	}

	if *applyPath != "" {
		var content []byte
		if *filePath == "-" || *filePath == "" {
			content, err = io.ReadAll(env.Stdin)
		} else {
			content, err = os.ReadFile(*filePath)
		}
		if err != nil {
			return err
		}
		if err := merge.ApplyManualResolution(ctx, p.Git, *applyPath, content); err != nil {
			return &engine.Error{Code: engine.CodeInvalidInput, Msg: err.Error()}
		}
		out := map[string]any{
			"ok":      true,
			"applied": *applyPath,
			"message": fmt.Sprintf("已写入并暂存人工冲突解决结果：%s", *applyPath),
		}
		output(env, out, func(w io.Writer) { fmt.Fprintln(w, out["message"]) })
		return nil
	}

	res, err := merge.ResolveConflicts(ctx, p.Git, p.StateDir())
	if err != nil {
		return err
	}
	output(env, res, func(w io.Writer) {
		fmt.Fprintf(w, "Auto-resolved Wiki conflicts: %d\n", len(res.Resolved))
		for _, r := range res.Resolved {
			fmt.Fprintf(w, "  resolved: %s\n", r)
		}
		if len(res.ForceRegenerate) > 0 {
			fmt.Fprintf(w, "Queued for regeneration against merged code: %s\n", strings.Join(res.ForceRegenerate, ", "))
		}
		if len(res.ManualRequired) > 0 {
			fmt.Fprintf(w, "Human-authored conflicts requiring semantic merge & confirmation: %d\n", len(res.ManualRequired))
			for _, m := range res.ManualRequired {
				fmt.Fprintf(w, "  manual: %s\n", m.Path)
			}
		}
		if res.NeedsUpdate {
			fmt.Fprintln(w, "Next: finish code merge, then run 'rwiki update --create --evolve-catalog'")
		}
	})
	return nil
}

// cmdGit manages Git merge driver setup and Wiki Git diagnostics.
func cmdGit(ctx context.Context, env *Env, args []string) error {
	if len(args) == 0 {
		return usagef("git: want setup-merge or status")
	}
	sub, rest := args[0], args[1:]
	p, err := project.Discover(ctx, env.Dir)
	if err != nil {
		return err
	}
	if p.Git == nil {
		return &engine.Error{Code: engine.CodeInvalidInput, Msg: gitx.ErrNotRepository.Error()}
	}

	switch sub {
	case "setup-merge":
		f := newFlags("git setup-merge", 0, 0)
		uninstall := f.Bool("uninstall", "remove RepoWiki Git merge driver and .gitattributes block")
		if _, err := f.Parse(rest); err != nil {
			return err
		}
		st, err := merge.SetupMergeDriver(ctx, p.Git, hooks.Binary(), *uninstall)
		if err != nil {
			return err
		}
		st.ForceRegenerate = merge.ForceRegenerateIDs(p.StateDir())
		output(env, st, func(w io.Writer) {
			if *uninstall {
				fmt.Fprintln(w, "Removed RepoWiki Git merge driver and .gitattributes entries.")
			} else {
				fmt.Fprintln(w, "Installed RepoWiki Git merge driver (merge=rwiki) and updated .gitattributes.")
			}
		})
		return nil

	case "status":
		f := newFlags("git status", 0, 0)
		if _, err := f.Parse(rest); err != nil {
			return err
		}
		st, err := merge.InspectStatus(ctx, p.Git, p.StateDir())
		if err != nil {
			return err
		}
		output(env, st, func(w io.Writer) {
			fmt.Fprintf(w, "Branch:        %s\n", st.CurrentBranch)
			fmt.Fprintf(w, "Merge driver:  installed=%v gitattributes=%v\n", st.MergeDriverInstalled, st.GitattributesConfigured)
			fmt.Fprintf(w, "Conflicts:     managed=%d unmanaged=%d metadata=%d\n", len(st.ConflictedManaged), len(st.ConflictedUnmanaged), len(st.ConflictedMetadata))
			if len(st.ForceRegenerate) > 0 {
				fmt.Fprintf(w, "Force refresh: %s\n", strings.Join(st.ForceRegenerate, ", "))
			}
		})
		return nil

	default:
		return usagef("git: unknown subcommand %q (want setup-merge or status)", sub)
	}
}
