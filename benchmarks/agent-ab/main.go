package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"time"
)

// runConfig is the resolved configuration of one harness invocation.
type runConfig struct {
	RepoRoot   string
	Commit     string
	TasksDir   string
	RwikiBin   string
	OutputDir  string
	WorkRoot   string
	RealHome   string
	Agents     []string
	Conditions []string
	Model      string
	Thinking   string
	Reps       int
	MaxRuns    int
	YesSpend   bool
	DryRun     bool
	KeepWork   bool
	Timeout    time.Duration
	ParentEnv  []string
	RealEnv    []string
}

func main() {
	var (
		fixtureRepo = flag.String("fixture-repo", ".", "git repository to copy as the fixture")
		commit      = flag.String("commit", "HEAD", "fixture commit (sha, tag, or branch); resolved and recorded")
		tasksDir    = flag.String("tasks-dir", "", "task directory (default: benchmarks/agent-ab/tasks next to this repository)")
		agentsFlag  = flag.String("agents", "omp", "comma-separated adapters: omp, codex, claude (stub), opencode (stub)")
		selectFlag  = flag.String("tasks", "", "comma-separated task ids (default: all)")
		condsFlag   = flag.String("conditions", "A,B", "comma-separated conditions: A (no knowledge) and B (knowledge + skill)")
		modelFlag   = flag.String("model", "", "pin exact model identifier passed to the agent CLI (e.g. local/combo/deepseek-v4.1-flash)")
		thinkFlag   = flag.String("thinking", "", "pin reasoning/thinking effort passed to the agent CLI (e.g. low, medium, high)")
		reps        = flag.Int("reps", 1, "repetitions per task x condition x agent")
		maxRuns     = flag.Int("max-runs", 0, "hard cap on agent runs; must be given for a real run")
		yesSpend    = flag.Bool("yes-spend", false, "authorise real agent runs (consumes model quota)")
		dryRun      = flag.Bool("dry-run", false, "print argv, env and paths for every planned run without starting an agent")
		outFlag     = flag.String("out", "", "results directory (default: <repo>/benchmarks/agent-ab/results/<timestamp>)")
		rwikiBin    = flag.String("rwiki-bin", "", "built rwiki binary for condition B (default: build ./cmd/rwiki from the fixture commit)")
		timeout     = flag.Duration("timeout", 15*time.Minute, "per-agent-run timeout")
	)
	flag.Parse()

	if *reps < 1 {
		fatal(fmt.Errorf("--reps must be >= 1"))
	}
	repo, err := filepath.Abs(*fixtureRepo)
	if err != nil {
		fatal(err)
	}
	src, err := gitOutput(repo, "rev-parse", "--show-toplevel")
	if err != nil {
		src = repo
	}
	sha, err := gitOutput(src, "rev-parse", "--verify", *commit+"^{commit}")
	if err != nil {
		fatal(fmt.Errorf("resolve fixture commit %q in %s: %w", *commit, src, err))
	}
	cfg := runConfig{
		RepoRoot: src, Commit: strings.TrimSpace(sha),
		RwikiBin: *rwikiBin,
		Model:    strings.TrimSpace(*modelFlag), Thinking: strings.TrimSpace(*thinkFlag),
		Reps: *reps, MaxRuns: *maxRuns, YesSpend: *yesSpend, DryRun: *dryRun,
		Timeout: *timeout, ParentEnv: os.Environ(), RealEnv: os.Environ(),
	}
	if cfg.RealHome, err = os.UserHomeDir(); err != nil {
		fatal(err)
	}
	if *tasksDir != "" {
		cfg.TasksDir = *tasksDir
	} else {
		cfg.TasksDir = filepath.Join(src, "benchmarks", "agent-ab", "tasks")
	}
	cfg.Agents = splitList(*agentsFlag)
	cfg.Conditions = splitList(*condsFlag)
	for _, c := range cfg.Conditions {
		if c != conditionA && c != conditionB {
			fatal(fmt.Errorf("unknown condition %q (use A or B)", c))
		}
	}
	allTasks, err := loadTasks(cfg.TasksDir)
	if err != nil {
		fatal(err)
	}
	tasks := filterTasks(allTasks, splitList(*selectFlag))
	if len(tasks) == 0 {
		fatal(fmt.Errorf("no tasks selected"))
	}
	for _, name := range cfg.Agents {
		if _, err := newAdapter(name); err != nil {
			fatal(err)
		}
	}

	planned := len(tasks) * len(cfg.Conditions) * cfg.Reps * len(cfg.Agents)
	fmt.Printf("matrix: %d tasks x %d conditions x %d reps x %d agents = %d planned agent runs\n",
		len(tasks), len(cfg.Conditions), cfg.Reps, len(cfg.Agents), planned)
	fmt.Printf("fixture: %s @ %s\n", cfg.RepoRoot, cfg.Commit)

	if cfg.DryRun {
		if err := printPlannedRuns(cfg, tasks); err != nil {
			fatal(err)
		}
		return
	}
	if !cfg.YesSpend {
		fmt.Fprintf(os.Stderr, "refusing to start real agent runs: %d runs planned and --yes-spend was not given (this spends model quota)\n", planned)
		os.Exit(2)
	}
	if cfg.MaxRuns <= 0 {
		fatal(fmt.Errorf("--max-runs must be given and greater than 0 for a real run (planned %d)", planned))
	}
	if planned > cfg.MaxRuns {
		fatal(fmt.Errorf("planned %d runs exceeds --max-runs %d; narrow the matrix or raise the cap", planned, cfg.MaxRuns))
	}

	cfg.WorkRoot, err = os.MkdirTemp("", "rwiki-agent-ab-")
	if err != nil {
		fatal(err)
	}
	if !cfg.KeepWork {
		defer os.RemoveAll(cfg.WorkRoot)
	}
	timestamp := time.Now().UTC().Format("20060102-150405")
	if *outFlag != "" {
		cfg.OutputDir, err = filepath.Abs(*outFlag)
	} else {
		cfg.OutputDir = filepath.Join(src, "benchmarks", "agent-ab", "results", timestamp)
	}
	if err := os.MkdirAll(cfg.OutputDir, 0o755); err != nil {
		fatal(err)
	}

	ctx := context.Background()
	bin, err := ensureRwikiBinary(ctx, &cfg)
	if err != nil {
		fatal(err)
	}
	cfg.RwikiBin = bin

	records, err := runMatrix(ctx, cfg, tasks)
	if err != nil {
		fatal(err)
	}
	summary := filepath.Join(cfg.OutputDir, "summary.md")
	if err := writeSummary(summary, cfg, tasks, records); err != nil {
		for _, p := range []string{summary} {
			_ = p
		}
		fatal(err)
	}
	fmt.Printf("wrote %d run records and %s\n", len(records), summary)
}

func splitList(s string) []string {
	var out []string
	for _, part := range strings.Split(s, ",") {
		part = strings.TrimSpace(part)
		if part != "" {
			out = append(out, part)
		}
	}
	return out
}

func filterTasks(tasks []Task, ids []string) []Task {
	if len(ids) == 0 {
		return tasks
	}
	want := map[string]bool{}
	for _, id := range ids {
		want[id] = true
	}
	var out []Task
	for _, t := range tasks {
		if want[t.ID] {
			out = append(out, t)
		}
	}
	return out
}

func fatal(err error) {
	fmt.Fprintln(os.Stderr, "agent-ab:", err)
	os.Exit(2)
}

func gitOutput(dir string, args ...string) (string, error) {
	cmd := exec.Command("git", append([]string{"-C", dir}, args...)...)
	out, err := cmd.Output()
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(string(out)), nil
}

// ensureRwikiBinary builds ./cmd/rwiki from the fixture commit when no
// binary was given. The build is a harness setup step, not an agent run.
func ensureRwikiBinary(ctx context.Context, cfg *runConfig) (string, error) {
	if cfg.RwikiBin != "" {
		p, err := filepath.Abs(cfg.RwikiBin)
		if err != nil {
			return "", err
		}
		if _, err := os.Stat(p); err != nil {
			return "", fmt.Errorf("--rwiki-bin: %w", err)
		}
		return p, nil
	}
	src := filepath.Join(cfg.WorkRoot, "rwiki-src")
	if err := os.MkdirAll(src, 0o755); err != nil {
		return "", err
	}
	archive := filepath.Join(cfg.WorkRoot, "rwiki-src.tar")
	cmd := exec.CommandContext(ctx, "git", "-C", cfg.RepoRoot, "archive", "--format=tar", "-o", archive, cfg.Commit)
	if out, err := cmd.CombinedOutput(); err != nil {
		return "", fmt.Errorf("git archive for rwiki build: %v: %s", err, out)
	}
	defer os.Remove(archive)
	if err := extractTar(archive, src); err != nil {
		return "", fmt.Errorf("extract rwiki source: %w", err)
	}
	binName := "rwiki"
	if runtime.GOOS == "windows" {
		binName = "rwiki.exe"
	}
	bin := filepath.Join(cfg.WorkRoot, "rwiki-bin", binName)
	if err := os.MkdirAll(filepath.Dir(bin), 0o755); err != nil {
		return "", err
	}
	build := exec.CommandContext(ctx, "go", "build", "-o", bin, "./cmd/rwiki")
	build.Dir = src
	build.Env = cfg.ParentEnv
	if out, err := build.CombinedOutput(); err != nil {
		return "", fmt.Errorf("build rwiki from %s: %v: %s", cfg.Commit, err, out)
	}
	return bin, nil
}
