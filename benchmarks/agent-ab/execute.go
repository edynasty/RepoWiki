package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

// executeRun performs one matrix cell: fresh fixture copy, setup, condition
// isolation, auth, agent, parsing, check and grading. It always returns a
// record (even on failure) so results are auditable; the error is reserved
// for failures to write the result file.
func executeRun(ctx context.Context, cfg runConfig, t Task, condition string, rep int, ad adapter) (*runRecord, error) {
	start := time.Now()
	runDir, err := os.MkdirTemp(cfg.WorkRoot, "run-")
	if err != nil {
		return nil, err
	}
	p := newEnvPaths(runDir)
	if err := p.ensureDirs(); err != nil {
		os.RemoveAll(runDir)
		return nil, err
	}
	if !cfg.KeepWork {
		defer os.RemoveAll(runDir)
	}

	mode, _ := parseAgentMode(t.Mode)
	parent := cfg.ParentEnv
	if len(parent) == 0 {
		parent = os.Environ()
	}
	realEnv := cfg.RealEnv
	if len(realEnv) == 0 {
		realEnv = parent
	}
	var basePath string
	var removedPathDirs []string
	if condition == conditionA {
		// Shadow every PATH directory that contains rwiki instead of
		// dropping it, so omp/codex/go stay available but the CLI does not.
		var err error
		basePath, removedPathDirs, err = withoutRwiki(parent, runDir)
		if err != nil {
			os.RemoveAll(runDir)
			return nil, err
		}
	} else {
		basePath = envValue(parent, "PATH")
	}
	runPath := p.BinDir + string(os.PathListSeparator) + basePath
	extra := ad.EnvFor(p)
	env, envSummary := buildRunEnv(parent, p, extra, runPath)
	if len(removedPathDirs) > 0 {
		envSummary = append(envSummary, "shadowed PATH dirs (contained rwiki): "+strings.Join(removedPathDirs, ", "))
	}

	rec := &runRecord{
		Task: t.ID, Category: t.Category, Condition: condition, Agent: ad.Name(),
		Model: cfg.Model, Thinking: cfg.Thinking,
		Repetition: rep, Mode: t.Mode, FixtureCommit: cfg.Commit,
		StartedAt: start.UTC().Format(time.RFC3339), Prompt: t.Prompt,
		EnvSummary: envSummary,
		Paths:      runPaths{RunDir: runDir, Workspace: p.Workspace, Home: p.Home, BinDir: p.BinDir, CodexHome: p.CodexHome},
		Answer:     "", Usage: usageRecord{},
	}
	fail := func(err error) (*runRecord, error) {
		rec.Error = err.Error()
		rec.FinishedAt = time.Now().UTC().Format(time.RFC3339)
		rec.WallSeconds = time.Since(start).Seconds()
		if cfg.KeepWork {
			rec.Paths.SkillFiles = findSkillFiles(p.Home)
		}
		if writeErr := writeRecord(cfg, rec); writeErr != nil {
			return rec, writeErr
		}
		return rec, nil
	}

	// 1. Fixture copy at the pinned commit.
	if err := copyFixture(ctx, cfg.RepoRoot, cfg.Commit, p.Workspace); err != nil {
		return fail(err)
	}
	// 2. Task setup.
	if err := applySetup(ctx, t, p, env); err != nil {
		return fail(err)
	}
	// 3. Condition workspace transform (A loses .rwiki before the commit,
	// so git history cannot leak it back).
	if condition == conditionA {
		if err := os.RemoveAll(filepath.Join(p.Workspace, ".rwiki")); err != nil {
			return fail(err)
		}
	}
	// 4. Initial commit.
	if err := commitFixture(ctx, p, env); err != nil {
		return fail(err)
	}
	// 5. Condition tools/skill (B installs the skill into the isolated HOME).
	iso, skill, err := setupCondition(ctx, condition, t, p, env, cfg.RwikiBin, ad.Name())
	rec.Isolation = iso
	rec.SkillInstall = skill
	rec.Paths.SkillFiles = iso.SkillFiles
	if err != nil {
		return fail(err)
	}
	if _, err := os.Stat(filepath.Join(p.Workspace, ".rwiki")); err == nil {
		rec.Isolation.HasRwiki = true
	}

	// 6. Authentication: copy minimum credentials into the isolated dirs.
	authRep, err := applyAuth(ctx, ad.Auth(cfg.RealHome, runDir), p, realEnv, env)
	rec.Auth = authRep
	if err != nil {
		return fail(err)
	}

	// 7. Build argv.
	bin, err := lookupInPathWithEnv(env, envValue(env, "PATH"), ad.Name())
	if err != nil {
		return fail(err)
	}
	inv := invocation{
		Binary: bin, Workspace: p.Workspace, Prompt: t.Prompt,
		Model: cfg.Model, Thinking: cfg.Thinking, Mode: mode,
	}
	if ad.Name() == "codex" {
		inv.LastMessagePath = filepath.Join(runDir, "last-message.txt")
	}
	argv, err := ad.Argv(inv)
	if err != nil {
		return fail(err)
	}
	rec.Argv = argv

	// 8. Run the agent inside the temp copy.
	runCtx, cancel := context.WithTimeout(ctx, cfg.Timeout)
	defer cancel()
	cmd := exec.CommandContext(runCtx, argv[0], argv[1:]...)
	cmd.Dir = p.Workspace
	cmd.Env = env
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	runStart := time.Now()
	err = cmd.Run()
	rec.WallSeconds = time.Since(runStart).Seconds()
	if err != nil {
		var ee *exec.ExitError
		if errors.As(err, &ee) {
			code := ee.ExitCode()
			rec.AgentExitCode = &code
			rec.Error = fmt.Sprintf("agent exited %d", code)
		} else if runCtx.Err() == context.DeadlineExceeded {
			rec.Error = fmt.Sprintf("agent timed out after %s", cfg.Timeout)
		} else {
			rec.Error = "agent failed to start: " + err.Error()
		}
	} else {
		zero := 0
		rec.AgentExitCode = &zero
	}
	rec.StderrTail = tail(stderr.String(), 4000)
	agentExit := -1
	if rec.AgentExitCode != nil {
		agentExit = *rec.AgentExitCode
	}

	// 9. Parse the agent's own JSON output. Unreported fields stay null.
	parsed, parseErr := ad.Parse(stdout.Bytes())
	if parseErr != nil {
		rec.Error = appendErr(rec.Error, "parse: "+parseErr.Error())
	}
	rec.Answer = parsed.answer
	rec.Usage = toUsageRecord(parsed)
	if inv.LastMessagePath != "" {
		if data, ferr := os.ReadFile(inv.LastMessagePath); ferr == nil && strings.TrimSpace(string(data)) != "" {
			rec.Answer = strings.TrimSpace(string(data))
		}
	}

	// 10. Check command (change tasks) or clean-worktree check (question tasks).
	var check *checkResult
	if mode == modeQuestion {
		stCmd := exec.CommandContext(ctx, "git", "-C", p.Workspace, "status", "--porcelain")
		stCmd.Env = env
		if stOut, stErr := stCmd.Output(); stErr == nil && strings.TrimSpace(string(stOut)) != "" {
			rec.Error = appendErr(rec.Error, "question task modified the workspace: "+tail(strings.TrimSpace(string(stOut)), 400))
			dirty := 1
			rec.AgentExitCode = &dirty
			agentExit = 1
		}
	}
	if t.Grading.Check != "" {
		checkCtx, checkCancel := context.WithTimeout(ctx, 10*time.Minute)
		defer checkCancel()
		out, code, cerr := runShell(checkCtx, p.Workspace, t.Grading.Check, env)
		check = &checkResult{Command: t.Grading.Check, ExitCode: code, Output: tail(out, 4000)}
		if cerr != nil {
			check.ExitCode = -1
			check.Output = appendErr(check.Output, cerr.Error())
		}
		rec.Check = check
	}

	// 11. Grade.
	rec.Grade = gradeAnswer(t, rec.Answer, agentExit, check)
	rec.FinishedAt = time.Now().UTC().Format(time.RFC3339)
	if cfg.KeepWork {
		rec.Paths.SkillFiles = findSkillFiles(p.Home)
	}
	if rec.Error != "" && rec.Grade.Passed {
		// Any runtime, isolation, clean-worktree, or parser error must fail the run.
		rec.Grade.Passed = false
		rec.Grade.FailedRules = append(rec.Grade.FailedRules, "agent_error")
	}
	if err := writeRecord(cfg, rec); err != nil {
		return rec, err
	}
	return rec, nil
}

func appendErr(existing, add string) string {
	if existing == "" {
		return add
	}
	return existing + "; " + add
}

func writeRecord(cfg runConfig, rec *runRecord) error {
	name := fmt.Sprintf("%s-%s-%d", rec.Task, rec.Condition, rec.Repetition)
	if len(cfg.Agents) > 1 {
		name += "-" + rec.Agent
	}
	rec.Paths.OutFile = filepath.Join(cfg.OutputDir, name+".json")
	rec.Paths.SkillFiles = rec.Isolation.SkillFiles
	data, err := json.MarshalIndent(rec, "", "  ")
	if err != nil {
		return err
	}
	if err := os.MkdirAll(cfg.OutputDir, 0o755); err != nil {
		return err
	}
	return os.WriteFile(rec.Paths.OutFile, append(data, '\n'), 0o644)
}

// runMatrix executes every task x condition x repetition x agent cell in a
// deterministic order and returns the records it wrote.
func runMatrix(ctx context.Context, cfg runConfig, tasks []Task) ([]*runRecord, error) {
	var records []*runRecord
	for _, t := range tasks {
		for _, cond := range cfg.Conditions {
			for rep := 1; rep <= cfg.Reps; rep++ {
				for _, name := range cfg.Agents {
					ad, err := newAdapter(name)
					if err != nil {
						return records, err
					}
					fmt.Printf("run %s [%s] rep %d agent %s ...\n", t.ID, cond, rep, name)
					rec, err := executeRun(ctx, cfg, t, cond, rep, ad)
					if err != nil {
						return records, err
					}
					records = append(records, rec)
					status := "FAIL"
					if rec.Grade.Passed {
						status = "PASS"
					}
					if rec.Error != "" {
						status += " (" + rec.Error + ")"
					}
					fmt.Printf("  -> %s\n", status)
				}
			}
		}
	}
	summary := filepath.Join(cfg.OutputDir, "summary.md")
	if err := writeSummary(summary, cfg, tasks, records); err != nil {
		return records, err
	}
	return records, nil
}
