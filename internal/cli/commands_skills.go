package cli

import (
	"context"
	"fmt"
	"io"
	"os/exec"
	"strings"

	"github.com/edynasty/RepoWiki/internal/engine"
	"github.com/edynasty/RepoWiki/internal/project"
	"github.com/edynasty/RepoWiki/internal/skillinstall"
)

func cmdSkills(ctx context.Context, env *Env, args []string) error {
	f := newFlags("skills", 1, 1)
	agent := f.String("agent", "", "targets: auto (shared directory + detected agents; default for install and uninstall), all (default for status), or a list of claude, codex, opencode, omp, cursor, agy, gemini")
	inProject := f.Bool("project", "use the project's .agents/skills and .claude/skills instead of the user directories")
	force := f.Bool("force", "replace or remove skill directories RepoWiki did not install or that were edited")
	pos, err := f.Parse(args)
	if err != nil {
		return err
	}
	targets, err := skillTargets(ctx, env, *inProject)
	if err != nil {
		return err
	}
	action := pos[0]
	sel := *agent
	if sel == "" {
		sel = "auto"
		if action == "status" {
			sel = "all"
		}
	}
	if targets, err = skillinstall.Select(targets, sel); err != nil {
		return usagef("skills: %v", err)
	}
	var res []skillinstall.Status
	var opErr error
	switch action {
	case "install":
		res, opErr = skillinstall.Install(targets, Version, *force)
	case "uninstall":
		res, opErr = skillinstall.Uninstall(targets, *force)
	case "status":
		res = skillinstall.Inspect(targets)
	default:
		return usagef("skills: want install, uninstall or status, got %q", action)
	}
	out := map[string]any{"action": action, "skill": "rwiki", "contentHash": skillinstall.ContentHash(), "targets": res}
	if opErr != nil {
		out["error"] = opErr.Error()
	}
	output(env, out, func(w io.Writer) {
		for _, s := range res {
			detected := ""
			if !s.Detected {
				detected = " (agent not detected)"
			}
			extra := ""
			if s.Changed != "" {
				extra = " (" + s.Changed + " edited)"
			}
			fmt.Fprintf(w, "%-12s %-9s %s  [%s]%s%s\n", s.Name, s.State, s.Dir, strings.Join(s.Agents, ", "), detected, extra)
		}
		switch action {
		case "install":
			fmt.Fprintln(w, "Agents list the skill by name and description and load its body when a task needs it; start a new agent session to pick it up.")
		case "status":
			fmt.Fprintln(w, "install: rwiki skills install   (user-wide; --project for this repository only)")
		}
	})
	if opErr != nil {
		if env.JSON {
			return exitError{ExitFailure} // the error is part of the document above
		}
		return &engine.Error{Code: engine.CodeConflict, Msg: opErr.Error()}
	}
	return nil
}

func skillTargets(ctx context.Context, env *Env, inProject bool) ([]skillinstall.Target, error) {
	if inProject {
		p, err := project.Discover(ctx, env.Dir)
		if err != nil {
			return nil, err
		}
		return skillinstall.ProjectTargets(p.Root), nil
	}
	e, err := skillinstall.DefaultEnv(func(name string) bool { _, err := exec.LookPath(name); return err == nil })
	if err != nil {
		return nil, err
	}
	return skillinstall.GlobalTargets(e), nil
}
