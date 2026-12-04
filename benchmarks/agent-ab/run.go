package main

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
)

// envPaths are every directory a run may write. None is under the user's
// real HOME; the agent and the RepoWiki binary only see these.
type envPaths struct {
	Root      string
	Workspace string
	Home      string
	Config    string
	State     string
	Cache     string
	Tmp       string
	CodexHome string
	BinDir    string
}

func newEnvPaths(root string) envPaths {
	return envPaths{
		Root:      root,
		Workspace: filepath.Join(root, "workspace"),
		Home:      filepath.Join(root, "home"),
		Config:    filepath.Join(root, "xdg-config"),
		State:     filepath.Join(root, "xdg-state"),
		Cache:     filepath.Join(root, "xdg-cache"),
		Tmp:       filepath.Join(root, "tmp"),
		CodexHome: filepath.Join(root, "codex-home"),
		BinDir:    filepath.Join(root, "bin"),
	}
}

func (p envPaths) ensureDirs() error {
	for _, d := range []string{p.Root, p.Workspace, p.Home, p.Config, p.State, p.Cache, p.Tmp, p.CodexHome, p.BinDir} {
		if err := os.MkdirAll(d, 0o755); err != nil {
			return err
		}
	}
	return nil
}

// parentKey strips the environment variables a run overrides, then adds the
// isolated values. All other parent variables (provider API keys, locale,
// shell) pass through unchanged.
var replacedEnv = map[string]bool{
	"HOME": true, "PATH": true, "TMPDIR": true, "PWD": true, "OLDPWD": true,
	"XDG_CONFIG_HOME": true, "XDG_STATE_HOME": true, "XDG_CACHE_HOME": true,
	"XDG_DATA_HOME": true, "CODEX_HOME": true,
	"RWIKI_HOME": true, "RWIKI_CONFIG": true,
	"REPOWIKI_HOME": true, "REPOWIKI_CONFIG": true,
	"OMP_PROFILE": true, "PI_PROFILE": true,
	"CLAUDE_CONFIG_DIR": true,
}

func envKeyEqual(a, b string) bool {
	if runtime.GOOS == "windows" {
		return strings.EqualFold(a, b)
	}
	return a == b
}

func isReplacedEnvKey(k string) bool {
	if runtime.GOOS == "windows" {
		u := strings.ToUpper(k)
		if u == "USERPROFILE" || u == "APPDATA" || u == "LOCALAPPDATA" || u == "TMP" || u == "TEMP" {
			return true
		}
		return replacedEnv[u]
	}
	return replacedEnv[k]
}

func hasExtraEnvKey(extra map[string]string, k string) bool {
	if _, ok := extra[k]; ok {
		return true
	}
	if runtime.GOOS == "windows" {
		for ek := range extra {
			if strings.EqualFold(ek, k) {
				return true
			}
		}
	}
	return false
}

func buildRunEnv(parent []string, p envPaths, extra map[string]string, path string) (env []string, summary []string) {
	seen := map[string]bool{}
	for _, kv := range parent {
		k, _, _ := strings.Cut(kv, "=")
		if isReplacedEnvKey(k) {
			continue
		}
		if hasExtraEnvKey(extra, k) {
			continue
		}
		env = append(env, kv)
		seen[k] = true
	}
	add := func(k, v string) {
		if v == "" {
			return
		}
		env = append(env, k+"="+v)
		summary = append(summary, k+"="+v)
	}
	add("HOME", p.Home)
	if runtime.GOOS == "windows" {
		add("USERPROFILE", p.Home)
		add("APPDATA", p.Config)
		add("LOCALAPPDATA", p.Cache)
		add("TMP", p.Tmp)
		add("TEMP", p.Tmp)
	}
	add("XDG_CONFIG_HOME", p.Config)
	add("XDG_STATE_HOME", p.State)
	add("XDG_CACHE_HOME", p.Cache)
	add("XDG_DATA_HOME", filepath.Join(p.Home, ".local", "share"))
	add("TMPDIR", p.Tmp)
	add("RWIKI_HOME", filepath.Join(p.State, "rwiki"))
	add("PATH", path)
	for k, v := range extra {
		add(k, v)
	}
	summary = append(summary, fmt.Sprintf("passed-through env entries: %d", len(env)))
	return env, summary
}

// windowsPathExts resolves the effective Windows executable extension list from
// env (falling back to Windows' standard default when unset). CreateProcessW
// always resolves extensionless names to .exe even when PATHEXT omits .EXE, so
// .exe is always included alongside any declared PATHEXT entries.
func windowsPathExts(env []string) []string {
	raw := envValue(env, "PATHEXT")
	if strings.TrimSpace(raw) == "" {
		return []string{".com", ".exe", ".bat", ".cmd"}
	}
	seen := map[string]bool{}
	var exts []string
	for _, part := range strings.Split(raw, ";") {
		ext := strings.ToLower(strings.TrimSpace(part))
		if ext == "" {
			continue
		}
		if !strings.HasPrefix(ext, ".") {
			ext = "." + ext
		}
		if !seen[ext] {
			seen[ext] = true
			exts = append(exts, ext)
		}
	}
	if len(exts) == 0 {
		return []string{".com", ".exe", ".bat", ".cmd"}
	}
	if !seen[".exe"] {
		exts = append(exts, ".exe")
	}
	return exts
}

// sanitizePath reports PATH entries that contain an `rwiki` executable. It
// is used by --dry-run (where no file system is created).
func sanitizePath(parent []string) (string, []string) {
	path := envValue(parent, "PATH")
	exts := windowsPathExts(parent)
	var kept, removed []string
	for _, dir := range filepath.SplitList(path) {
		if dir == "" {
			continue
		}
		if _, err := findExecutableWithExts(dir, "rwiki", exts, runtime.GOOS == "windows"); err == nil {
			removed = append(removed, dir)
			continue
		}
		kept = append(kept, dir)
	}
	return strings.Join(kept, string(os.PathListSeparator)), removed
}

// withoutRwiki builds a PATH with the same tool set minus any rwiki
// binary. Directories that contain one are shadowed by a temp directory that
// symlinks every other entry, so removing rwiki does not also remove the
// agent CLI or Go toolchain that lives in the same directory.
func withoutRwiki(parent []string, shadowRoot string) (string, []string, error) {
	path := envValue(parent, "PATH")
	exts := windowsPathExts(parent)
	isWin := runtime.GOOS == "windows"
	var kept, shadowed []string
	for i, dir := range filepath.SplitList(path) {
		if dir == "" {
			continue
		}
		if _, err := findExecutableWithExts(dir, "rwiki", exts, isWin); err != nil {
			kept = append(kept, dir)
			continue
		}
		shadow := filepath.Join(shadowRoot, "path-shadow", fmt.Sprintf("%d", i))
		if err := os.MkdirAll(shadow, 0o755); err != nil {
			return "", nil, err
		}
		entries, err := os.ReadDir(dir)
		if err != nil {
			return "", nil, err
		}
		for _, e := range entries {
			if isRwikiExecutableName(e.Name(), exts, isWin) || e.IsDir() {
				continue
			}
			target := filepath.Join(dir, e.Name())
			link := filepath.Join(shadow, e.Name())
			if err := os.Symlink(target, link); err != nil && !os.IsExist(err) {
				if !isWin {
					return "", nil, err
				}
				if cerr := copyFile(target, link, 0o755); cerr != nil {
					return "", nil, cerr
				}
			}
		}
		kept = append(kept, shadow)
		shadowed = append(shadowed, dir)
	}
	return strings.Join(kept, string(os.PathListSeparator)), shadowed, nil
}

func isRwikiExecutableName(name string, exts []string, isWin bool) bool {
	if !isWin {
		return name == "rwiki"
	}
	lower := strings.ToLower(name)
	if lower == "rwiki" {
		return true
	}
	for _, ext := range exts {
		if lower == "rwiki"+ext {
			return true
		}
	}
	return false
}

func findExecutable(dir, name string) (string, error) {
	return findExecutableWithExts(dir, name, windowsPathExts(os.Environ()), runtime.GOOS == "windows")
}

func findExecutableWithExts(dir, name string, exts []string, isWin bool) (string, error) {
	if isWin {
		candidates := []string{name}
		if filepath.Ext(name) == "" {
			for _, ext := range exts {
				candidates = append(candidates, name+ext)
			}
		}
		for _, cand := range candidates {
			p := filepath.Join(dir, cand)
			info, err := os.Stat(p)
			if err == nil && !info.IsDir() {
				return p, nil
			}
		}
		return "", fmt.Errorf("%s not found in %s", name, dir)
	}
	p := filepath.Join(dir, name)
	info, err := os.Stat(p)
	if err != nil {
		return "", err
	}
	if info.IsDir() || info.Mode()&0o111 == 0 {
		return "", fmt.Errorf("%s is not executable", p)
	}
	return p, nil
}

// lookupInPath resolves name against the child's PATH using absolute
// directories (exec.LookPath would use the harness process PATH instead).
func lookupInPath(path, name string) (string, error) {
	return lookupInPathWithEnv(os.Environ(), path, name)
}

func lookupInPathWithEnv(env []string, path, name string) (string, error) {
	exts := windowsPathExts(env)
	isWin := runtime.GOOS == "windows"
	for _, dir := range filepath.SplitList(path) {
		if dir == "" {
			continue
		}
		if p, err := findExecutableWithExts(dir, name, exts, isWin); err == nil {
			return p, nil
		}
	}
	return "", fmt.Errorf("%q not found on the run PATH", name)
}

func envValue(parent []string, key string) string {
	for _, kv := range parent {
		k, v, ok := strings.Cut(kv, "=")
		if ok && envKeyEqual(k, key) {
			return v
		}
	}
	return ""
}

// copyFixture extracts the pinned commit with `git archive` (no worktree
// sharing, no writes to the source repository) and creates a fresh one-commit
// git repository. Setup is applied before the commit, so condition A can
// delete .repowiki without leaving it recoverable from git history.
func copyFixture(ctx context.Context, repo, commit, dest string) error {
	if err := os.MkdirAll(dest, 0o755); err != nil {
		return err
	}
	archive := filepath.Join(filepath.Dir(dest), "fixture.tar")
	cmd := exec.CommandContext(ctx, "git", "-C", repo, "archive", "--format=tar", "-o", archive, commit)
	if out, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("git archive %s: %v: %s", commit, err, out)
	}
	defer os.Remove(archive)
	if err := extractTar(archive, dest); err != nil {
		return fmt.Errorf("extract fixture tar: %w", err)
	}
	return nil
}

func runShell(ctx context.Context, dir, script string, env []string) (string, int, error) {
	cmd := exec.CommandContext(ctx, "bash", "-c", script)
	cmd.Dir = dir
	cmd.Env = env
	var buf bytes.Buffer
	cmd.Stdout = &buf
	cmd.Stderr = &buf
	err := cmd.Run()
	code := 0
	if err != nil {
		var ee *exec.ExitError
		if errors.As(err, &ee) {
			code = ee.ExitCode()
		} else {
			return buf.String(), -1, err
		}
	}
	return buf.String(), code, nil
}

// applySetup runs the task's shell steps and patch, then commits everything
// so the already-prepared state is the fixture's initial commit.
func applySetup(ctx context.Context, t Task, p envPaths, env []string) error {
	for i, script := range t.Setup.Commands {
		out, code, err := runShell(ctx, p.Workspace, script, env)
		if err != nil {
			return fmt.Errorf("setup command %d: %v", i+1, err)
		}
		if code != 0 {
			return fmt.Errorf("setup command %d exited %d: %s", i+1, code, tail(out, 2000))
		}
	}
	if strings.TrimSpace(t.Setup.Patch) != "" {
		patchPath := filepath.Join(p.Root, "setup.patch")
		if err := os.WriteFile(patchPath, []byte(t.Setup.Patch), 0o644); err != nil {
			return err
		}
		cmd := exec.CommandContext(ctx, "git", "-C", p.Workspace, "apply", "--whitespace=nowarn", patchPath)
		cmd.Env = env
		if out, err := cmd.CombinedOutput(); err != nil {
			return fmt.Errorf("git apply setup.patch: %v: %s", err, tail(string(out), 2000))
		}
	}
	return nil
}

func commitFixture(ctx context.Context, p envPaths, env []string) error {
	initCmd := exec.CommandContext(ctx, "git", "-C", p.Workspace, "init", "-q")
	initCmd.Env = env
	if out, err := initCmd.CombinedOutput(); err != nil {
		return fmt.Errorf("git init: %v: %s", err, out)
	}
	addCmd := exec.CommandContext(ctx, "git", "-C", p.Workspace, "add", "-A")
	addCmd.Env = env
	if out, err := addCmd.CombinedOutput(); err != nil {
		return fmt.Errorf("git add: %v: %s", err, out)
	}
	commitCmd := exec.CommandContext(ctx, "git", "-C", p.Workspace,
		"-c", "user.name=AB Harness", "-c", "user.email=ab-harness@example.invalid",
		"commit", "-q", "-m", "agent-ab fixture")
	commitCmd.Env = append(env,
		"GIT_AUTHOR_NAME=AB Harness", "GIT_AUTHOR_EMAIL=ab-harness@example.invalid",
		"GIT_COMMITTER_NAME=AB Harness", "GIT_COMMITTER_EMAIL=ab-harness@example.invalid")
	if out, err := commitCmd.CombinedOutput(); err != nil {
		return fmt.Errorf("git commit: %v: %s", err, out)
	}
	return nil
}

// setupCondition enforces A (no knowledge, no CLI, no skill) and B (knowledge
// present, CLI on PATH, skill installed) on the prepared fixture.
func setupCondition(ctx context.Context, condition string, t Task, p envPaths, env []string, rwikiBin, agentName string) (isolationReport, skillReport, error) {
	iso := isolationReport{}
	skill := skillReport{}
	if condition == conditionA {
		if err := os.RemoveAll(filepath.Join(p.Workspace, ".rwiki")); err != nil {
			return iso, skill, err
		}
		// A run must also not inherit a skill from the isolated HOME (fresh
		// directory anyway) or the project.
		for _, d := range []string{filepath.Join(p.Home, ".agents", "skills"), filepath.Join(p.Home, ".codex", "skills")} {
			_ = os.RemoveAll(d)
		}
		iso.RwikiOnPath = pathHasRwikiWithEnv(env, envValue(env, "PATH"), "rwiki")
		iso.SkillFiles = findSkillFiles(p.Home)
		return iso, skill, nil
	}

	if rwikiBin == "" {
		return iso, skill, fmt.Errorf("condition B needs a built rwiki binary")
	}
	// Put exactly one rwiki CLI on PATH.
	data, err := os.ReadFile(rwikiBin)
	if err != nil {
		return iso, skill, err
	}
	dstName := "rwiki"
	if runtime.GOOS == "windows" {
		if ext := filepath.Ext(rwikiBin); ext != "" {
			dstName += ext
		} else {
			dstName += ".exe"
		}
	}
	dstBin := filepath.Join(p.BinDir, dstName)
	if err := os.WriteFile(dstBin, data, 0o755); err != nil {
		return iso, skill, err
	}
	iso.RwikiOnPath = pathHasRwikiWithEnv(env, envValue(env, "PATH"), "rwiki")
	argv := []string{dstBin, "skills", "install", "--agent", agentName}
	cmd := exec.CommandContext(ctx, argv[0], argv[1:]...)
	cmd.Dir = p.Workspace
	cmd.Env = env
	out, err := cmd.CombinedOutput()
	skill.Command = argv
	skill.Output = tail(string(out), 2000)
	if err != nil {
		skill.Error = err.Error()
		return iso, skill, fmt.Errorf("rwiki skills install --agent %s: %v: %s", agentName, err, out)
	}
	skill.SkillFiles = findSkillFiles(p.Home)
	iso.SkillFiles = skill.SkillFiles
	if len(skill.SkillFiles) == 0 {
		return iso, skill, fmt.Errorf("condition B installed no SKILL.md under the isolated HOME (looked in ~/.agents/skills, ~/.codex/skills, ~/.claude/skills, ~/.omp/skills)")
	}
	return iso, skill, nil
}

func pathHasRwiki(path, name string) bool {
	return pathHasRwikiWithEnv(os.Environ(), path, name)
}

func pathHasRwikiWithEnv(env []string, path, name string) bool {
	exts := windowsPathExts(env)
	isWin := runtime.GOOS == "windows"
	for _, dir := range filepath.SplitList(path) {
		if _, err := findExecutableWithExts(dir, name, exts, isWin); err == nil {
			return true
		}
	}
	return false
}

func findSkillFiles(home string) []string {
	var files []string
	for _, base := range []string{".agents/skills", ".agent/skills", ".codex/skills", ".claude/skills", ".omp/skills", ".gemini/config/skills"} {
		root := filepath.Join(home, base)
		_ = filepath.WalkDir(root, func(p string, d os.DirEntry, err error) error {
			if err != nil {
				return nil
			}
			if !d.IsDir() && d.Name() == "SKILL.md" {
				files = append(files, p)
			}
			return nil
		})
	}
	sort.Strings(files)
	return files
}

// ---- authentication ----

type authStepReport struct {
	Label  string `json:"label"`
	Status string `json:"status"`
	Output string `json:"output,omitempty"`
}

type authReport struct {
	Files []string         `json:"files,omitempty"`
	Steps []authStepReport `json:"steps,omitempty"`
	Notes []string         `json:"notes,omitempty"`
}

func applyAuth(ctx context.Context, plan authPlan, p envPaths, realEnv, isolatedEnv []string) (authReport, error) {
	rep := authReport{Notes: plan.Notes}
	if plan.Err != nil {
		return rep, plan.Err
	}
	for _, f := range plan.Files {
		if err := copyFile(f.Src, f.Dst, f.Mode); err != nil {
			rep.Steps = append(rep.Steps, authStepReport{Label: "copy " + f.Src, Status: "failed", Output: err.Error()})
			return rep, err
		}
		// Record only the destination relative to the run root: the source
		// path names the user's real config.
		rel, _ := filepath.Rel(p.Root, f.Dst)
		rep.Files = append(rep.Files, rel)
	}
	for _, c := range plan.Commands {
		step, err := runAuthCommand(ctx, c, p, realEnv, isolatedEnv)
		rep.Steps = append(rep.Steps, step)
		if err != nil {
			return rep, fmt.Errorf("%s: %w", c.Label, err)
		}
	}
	return rep, nil
}

func runAuthCommand(ctx context.Context, c authCommand, p envPaths, realEnv, isolatedEnv []string) (authStepReport, error) {
	step := authStepReport{Label: c.Label}
	env := isolatedEnv
	path := envValue(isolatedEnv, "PATH")
	if c.RealEnv {
		env = realEnv
		path = envValue(realEnv, "PATH")
	}
	bin, err := lookupInPathWithEnv(env, path, c.Argv[0])
	if err != nil {
		step.Status = "failed"
		step.Output = err.Error()
		return step, err
	}
	argv := append([]string{bin}, c.Argv[1:]...)
	cmd := exec.CommandContext(ctx, argv[0], argv[1:]...)
	cmd.Dir = p.Root
	cmd.Env = env
	if c.StdoutTo != "" {
		var stdout, stderr bytes.Buffer
		cmd.Stdout = &stdout
		cmd.Stderr = &stderr
		err = cmd.Run()
		if err != nil {
			step.Status = "failed"
			step.Output = tail(stderr.String(), 1000)
			return step, err
		}
		if werr := os.WriteFile(c.StdoutTo, stdout.Bytes(), 0o600); werr != nil {
			step.Status = "failed"
			step.Output = werr.Error()
			return step, werr
		}
		step.Status = "ok"
		step.Output = "(stdout redirected to temp file; redacted)"
		return step, nil
	}
	out, err := cmd.CombinedOutput()
	step.Output = tail(string(out), 1000)
	if err != nil {
		step.Status = "failed"
		return step, err
	}
	step.Status = "ok"
	return step, nil
}

func copyFile(src, dst string, mode os.FileMode) error {
	data, err := os.ReadFile(src)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(dst), 0o700); err != nil {
		return err
	}
	if err := os.WriteFile(dst, data, mode); err != nil {
		return err
	}
	return os.Chmod(dst, mode)
}

// ---- records ----

type isolationReport struct {
	HasRwiki    bool     `json:"has_rwiki_dir"`
	RwikiOnPath bool     `json:"rwiki_on_path"`
	SkillFiles  []string `json:"skill_files,omitempty"`
}

type skillReport struct {
	Command    []string `json:"command,omitempty"`
	Output     string   `json:"output,omitempty"`
	SkillFiles []string `json:"skill_files,omitempty"`
	Error      string   `json:"error,omitempty"`
}

type usageRecord struct {
	InputTokens  *int64   `json:"input_tokens"`
	OutputTokens *int64   `json:"output_tokens"`
	CachedTokens *int64   `json:"cached_tokens"`
	TotalTokens  *int64   `json:"total_tokens"`
	Requests     *int64   `json:"requests"`
	ToolCalls    *int64   `json:"tool_calls"`
	FilesRead    []string `json:"files_read"`
	RwikiCalls   []string `json:"rwiki_calls,omitempty"`
	SkillReads   []string `json:"skill_reads,omitempty"`
}

type checkResult struct {
	Command  string `json:"command"`
	ExitCode int    `json:"exit_code"`
	Output   string `json:"output,omitempty"`
}

type runPaths struct {
	RunDir     string   `json:"run_dir"`
	Workspace  string   `json:"workspace"`
	Home       string   `json:"home"`
	BinDir     string   `json:"bin_dir"`
	CodexHome  string   `json:"codex_home,omitempty"`
	OutFile    string   `json:"result_file"`
	SkillFiles []string `json:"skill_files,omitempty"`
}

type runRecord struct {
	Task          string          `json:"task"`
	Category      string          `json:"category"`
	Condition     string          `json:"condition"`
	Agent         string          `json:"agent"`
	Model         string          `json:"model,omitempty"`
	Thinking      string          `json:"thinking,omitempty"`
	Repetition    int             `json:"repetition"`
	Mode          string          `json:"mode"`
	FixtureCommit string          `json:"fixture_commit"`
	StartedAt     string          `json:"started_at"`
	FinishedAt    string          `json:"finished_at"`
	WallSeconds   float64         `json:"wall_seconds"`
	AgentExitCode *int            `json:"agent_exit_code"`
	Error         string          `json:"error,omitempty"`
	Prompt        string          `json:"prompt"`
	Argv          []string        `json:"argv"`
	EnvSummary    []string        `json:"env_summary"`
	Paths         runPaths        `json:"paths"`
	Isolation     isolationReport `json:"isolation"`
	Auth          authReport      `json:"auth"`
	SkillInstall  skillReport     `json:"skill_install"`
	Answer        string          `json:"answer"`
	Usage         usageRecord     `json:"usage"`
	Grade         gradeResult     `json:"grade"`
	Check         *checkResult    `json:"check,omitempty"`
	StderrTail    string          `json:"stderr_tail,omitempty"`
}

func toUsageRecord(o agentOutput) usageRecord {
	u := usageRecord{
		InputTokens:  o.input,
		OutputTokens: o.output,
		CachedTokens: o.cached,
		Requests:     o.requests,
		ToolCalls:    o.toolCalls,
	}
	if o.filesRead != nil {
		u.FilesRead = *o.filesRead
	}
	if o.rwikiCalls != nil {
		u.RwikiCalls = *o.rwikiCalls
	}
	if o.skillReads != nil {
		u.SkillReads = *o.skillReads
	}
	var total int64
	var any bool
	for _, v := range []*int64{o.input, o.output, o.cached} {
		if v != nil {
			total += *v
			any = true
		}
	}
	if any {
		u.TotalTokens = &total
	}
	return u
}

func tail(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return "..." + s[len(s)-n:]
}
