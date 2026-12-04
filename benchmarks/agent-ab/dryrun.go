package main

import (
	"fmt"
	"path/filepath"
	"strings"
)

// printPlannedRuns prints every planned matrix cell without creating a
// fixture or starting an agent. Paths use a <run-temp> placeholder.
func printPlannedRuns(cfg runConfig, tasks []Task) error {
	parent := cfg.ParentEnv
	if len(parent) == 0 {
		parent = []string{}
	}
	basePath, removed := sanitizePath(parent)
	root := "<run-temp>"
	runPath := root + "/bin" + string(filepath.ListSeparator) + basePath
	for i, t := range tasks {
		for _, cond := range cfg.Conditions {
			for rep := 1; rep <= cfg.Reps; rep++ {
				for _, name := range cfg.Agents {
					ad, err := newAdapter(name)
					if err != nil {
						return err
					}
					mode, _ := parseAgentMode(t.Mode)
					inv := invocation{
						Binary: name, Workspace: root + "/workspace", Prompt: t.Prompt,
						Model: cfg.Model, Thinking: cfg.Thinking, Mode: mode,
					}
					if name == "codex" {
						inv.LastMessagePath = root + "/last-message.txt"
					}
					if b, err := lookupInPathWithEnv(parent, basePath, name); err == nil {
						inv.Binary = b
					}
					argv, argvErr := ad.Argv(inv)
					fmt.Printf("\n[%d] task=%s category=%s condition=%s rep=%d agent=%s mode=%s",
						i+1, t.ID, t.Category, cond, rep, name, t.Mode)
					if cfg.Model != "" {
						fmt.Printf(" model=%s", cfg.Model)
					}
					if cfg.Thinking != "" {
						fmt.Printf(" thinking=%s", cfg.Thinking)
					}
					fmt.Println()
					fmt.Printf("  workspace: %s/workspace\n", root)
					fmt.Printf("  HOME: %s/home\n", root)
					fmt.Printf("  XDG: %s/xdg-config %s/xdg-state %s/xdg-cache\n", root, root, root)
					if name == "codex" {
						fmt.Printf("  CODEX_HOME: %s/codex-home (auth.json + config.toml copied)\n", root)
					}
					fmt.Printf("  PATH: %s\n", runPath)
					if len(removed) > 0 {
						fmt.Printf("  PATH removed (contained rwiki): %s\n", strings.Join(removed, ", "))
					}
					if argvErr != nil {
						fmt.Printf("  argv: ERROR: %v\n", argvErr)
					} else {
						fmt.Printf("  argv: %s\n", strings.Join(argv, " "))
					}
					if cond == conditionB {
						bin := cfg.RwikiBin
						if bin == "" {
							bin = "<rwiki-bin>"
						}
						fmt.Printf("  skill install: %s skills install --agent %s (isolated HOME)\n", bin, name)
					} else if cond == conditionA {
						fmt.Printf("  isolation: .rwiki removed before the fixture commit; rwiki not on PATH; no skill\n")
					}
					plan := ad.Auth(cfg.RealHome, root)
					for _, f := range plan.Files {
						fmt.Printf("  auth copy: %s -> %s (read-only template)\n", f.Src, strings.Replace(f.Dst, root, "<run-temp>", 1))
					}
					for _, c := range plan.Commands {
						fmt.Printf("  auth cmd: %s\n", strings.Join(c.Argv, " "))
					}
					for _, n := range plan.Notes {
						fmt.Printf("  auth note: %s\n", n)
					}
				}
			}
		}
	}
	return nil
}
