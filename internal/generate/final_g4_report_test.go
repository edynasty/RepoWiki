package generate

// G4 reporting layer for the real dual-binary offline A/B attribution run.
//
// Everything a run can observe is recorded truthfully here, including
// failures, skipped/NOT_RUN cases, subprocess exit codes, missing or invalid
// JSON results, raw per-arm CLI stdout/stderr, and the reasons each check
// produced. JSON and Markdown are rendered from the same in-memory dataset so
// the two artifacts cannot drift apart.
//
// Metric boundary: sim_64tok_* values come from a deterministic local
// 64-token (256-byte) prefix-block KV simulator. They are NOT provider
// tokenization, KV-cache behavior, cache-hit rates, or billing.

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"testing"
	"time"
)

const (
	g4Schema          = "repoWiki.phase2.dualBinAB/2"
	g4Harness         = "TestPhase2DualBinaryAB"
	g4SimMetricLabel  = "sim_64tok_* = local 64-token (256-byte) prefix-block KV simulation; not provider tokenization, KV cache behavior, or billing"
	g4BaselinePrefix  = "529e8df"
	g4CasePass        = "PASS"
	g4CaseFail        = "FAIL"
	g4CaseHistorical  = "HISTORICAL_FAIL"
	g4CaseNotRun      = "NOT_RUN"
	g4CaseSkip        = "SKIP"
	g4CheckPass       = "pass"
	g4CheckFail       = "fail"
	g4CheckHistorical = "historical_fail"
	g4CheckUnmeasured = "unmeasured"
	g4KindCorrect     = "correctness"
	g4KindBenefit     = "benefit"
)

// g4Issue mirrors knowledge.Issue without importing the package into reports.
type g4Issue struct {
	Code     string `json:"code"`
	Severity string `json:"severity,omitempty"`
	Field    string `json:"field,omitempty"`
	Message  string `json:"message,omitempty"`
}

func (i g4Issue) String() string {
	if i.Field != "" {
		return i.Code + " (" + i.Field + "): " + i.Message
	}
	return i.Code + ": " + i.Message
}

// g4RunReport is the subset of `rwiki --json generate|update` this harness
// asserts on. Decoding is strict: a partial or non-object body is an error.
type g4RunReport struct {
	Run       string `json:"run"`
	Operation string `json:"operation"`
	Executor  string `json:"executor"`
	Stopped   string `json:"stopped,omitempty"`
	Planned   int    `json:"planned"`
	Published int    `json:"published"`
	Unchanged int    `json:"unchanged,omitempty"`
	Rejected  int    `json:"rejected,omitempty"`
	Failed    int    `json:"failed"`
	Skipped   int    `json:"skipped,omitempty"`
	Usage     struct {
		EpochResets       int `json:"epochResets,omitempty"`
		Requests          int `json:"requests,omitempty"`
		HTTPAttempts      int `json:"httpAttempts,omitempty"`
		PromptTokens      int `json:"promptTokens,omitempty"`
		CompletionTokens  int `json:"completionTokens,omitempty"`
		CachedTokens      int `json:"cachedTokens,omitempty"`
		UncachedInput     int `json:"uncachedInputTokens,omitempty"`
		ObservedModelReqs int `json:"observedModelRequests,omitempty"`
	} `json:"usage"`
	Tasks []struct {
		ID        string    `json:"id"`
		Action    string    `json:"action"`
		Status    string    `json:"status"`
		Attempts  int       `json:"attempts,omitempty"`
		Error     string    `json:"error,omitempty"`
		ErrorCode string    `json:"errorCode,omitempty"`
		Issues    []g4Issue `json:"issues,omitempty"`
	} `json:"tasks"`
}

// g4DecodeRun classifies a generate/update CLI result without hiding decode
// failures. state is one of ok, empty_output, invalid_json, missing_task.
func g4DecodeRun(exitCode int, stdout string) (g4RunReport, string, string) {
	var rep g4RunReport
	if exitCode < 0 {
		return rep, "subprocess_error", "the CLI process did not exit normally"
	}
	if strings.TrimSpace(stdout) == "" {
		return rep, "empty_output", "the CLI wrote no JSON report to stdout"
	}
	if err := json.Unmarshal([]byte(stdout), &rep); err != nil {
		return rep, "invalid_json", err.Error()
	}
	if len(rep.Tasks) == 0 {
		return rep, "missing_task", "the JSON report has no task record"
	}
	return rep, "ok", ""
}

// g4VerifyReport is the strict verify result. `stale` is an ARRAY of entry
// states; the authoritative count is counts.stale. Decoding the array into an
// int (the pre-G4 bug) fails the whole decode, so both fields are read and
// cross-checked.
type g4VerifyReport struct {
	ExitCode       int       `json:"exit_code"`
	Stdout         string    `json:"stdout,omitempty"`
	Stderr         string    `json:"stderr,omitempty"`
	State          string    `json:"result_state"`
	DecodeError    string    `json:"decode_error,omitempty"`
	Checked        int       `json:"checked"`
	Errors         int       `json:"errors"`
	Warnings       int       `json:"warnings"`
	CountsStale    int       `json:"counts_stale"`
	StaleEntries   int       `json:"stale_entries"`
	UnknownEntries int       `json:"unknown_entries"`
	TotalEntries   int       `json:"total_entries"`
	FreshEntries   int       `json:"fresh_entries"`
	Issues         []g4Issue `json:"issues,omitempty"`
	StrictPass     bool      `json:"strict_pass"`
}

type g4VerifyWire struct {
	Checked  int `json:"checked"`
	Errors   int `json:"errors"`
	Warnings int `json:"warnings"`
	Counts   struct {
		Total   int `json:"total"`
		Fresh   int `json:"fresh"`
		Stale   int `json:"stale"`
		Unknown int `json:"unknown"`
		Invalid int `json:"invalid"`
	} `json:"counts"`
	Stale   []json.RawMessage `json:"stale"`
	Unknown []json.RawMessage `json:"unknown"`
	Issues  []g4Issue         `json:"issues"`
}

// g4DecodeVerify reads one `rwiki --json verify --strict` result. It never
// silently drops a decode error.
func g4DecodeVerify(exitCode int, stdout, stderr string) g4VerifyReport {
	v := g4VerifyReport{ExitCode: exitCode, Stdout: stdout, Stderr: stderr}
	if exitCode < 0 {
		v.State = "subprocess_error"
		v.DecodeError = "the CLI process did not exit normally"
		return v
	}
	if strings.TrimSpace(stdout) == "" {
		v.State = "empty_output"
		v.DecodeError = "the CLI wrote no JSON verify result to stdout"
		return v
	}
	var wire g4VerifyWire
	if err := json.Unmarshal([]byte(stdout), &wire); err != nil {
		v.State = "invalid_json"
		v.DecodeError = err.Error()
		return v
	}
	v.State = "ok"
	v.Checked, v.Errors, v.Warnings = wire.Checked, wire.Errors, wire.Warnings
	v.CountsStale = wire.Counts.Stale
	v.StaleEntries = len(wire.Stale)
	v.UnknownEntries = len(wire.Unknown)
	v.TotalEntries, v.FreshEntries = wire.Counts.Total, wire.Counts.Fresh
	v.Issues = wire.Issues
	if v.CountsStale != v.StaleEntries {
		v.DecodeError = fmt.Sprintf("verify counts.stale=%d but the stale array has %d entries", v.CountsStale, v.StaleEntries)
		v.State = "inconsistent"
	}
	v.StrictPass = exitCode == 0 && v.Errors == 0 && v.CountsStale == 0 && v.State == "ok"
	return v
}

// g4Arm is one planned arm's complete, unaggregated result record.
type g4Arm struct {
	Arm  string   `json:"arm"`
	Bin  string   `json:"bin"`
	SHA  string   `json:"sha256"`
	Args []string `json:"cli_args"`
	Home string   `json:"home"`
	Repo string   `json:"repo"`

	ExitCode    int     `json:"exit_code"`
	Signal      string  `json:"signal,omitempty"`
	LaunchError string  `json:"launch_error,omitempty"`
	Stdout      string  `json:"stdout"`
	Stderr      string  `json:"stderr"`
	Seconds     float64 `json:"seconds"`

	ResultState string    `json:"result_state"`
	DecodeError string    `json:"decode_error,omitempty"`
	Status      string    `json:"task_status,omitempty"`
	Action      string    `json:"task_action,omitempty"`
	Attempts    int       `json:"attempts"`
	Repairs     int       `json:"repairs"`
	Stopped     string    `json:"stopped,omitempty"`
	Planned     int       `json:"planned"`
	Published   int       `json:"published"`
	Unchanged   int       `json:"unchanged"`
	Rejected    int       `json:"rejected"`
	Failed      int       `json:"failed"`
	Skipped     int       `json:"skipped"`
	TaskError   string    `json:"task_error,omitempty"`
	TaskIssues  []g4Issue `json:"task_issues,omitempty"`

	Persisted     bool   `json:"persisted"`
	PersistedPath string `json:"persisted_path,omitempty"`

	HTTPRequests    int `json:"http_requests"`
	WireReqBytes    int `json:"wire_req_bytes"`
	WireRespBytes   int `json:"wire_resp_bytes"`
	ToolResultBytes int `json:"tool_result_bytes"`

	SimInputTokens    int     `json:"sim_64tok_input_tokens"`
	SimCachedTokens   int     `json:"sim_64tok_cached_tokens"`
	SimUncachedTokens int     `json:"sim_64tok_uncached_tokens"`
	SimOutputTokens   int     `json:"sim_64tok_output_tokens"`
	SimHotInputTokens int     `json:"sim_64tok_hot_input_tokens"`
	SimHotCached      int     `json:"sim_64tok_hot_cached_tokens"`
	SimHotHitPct      float64 `json:"sim_64tok_hot_hit_pct"`

	EpochResets        int    `json:"epoch_resets"`
	FinalRequestBytes  int    `json:"final_request_bytes"`
	FinalRequestSHA256 string `json:"final_request_sha256,omitempty"`
	// FinalRequest and PersistedEntry are the raw artifacts written to
	// trace/<case>/<arm>/ so citations and fixture facts can be validated
	// independently of any summary this harness prints.
	FinalRequest   string `json:"final_request,omitempty"`
	PersistedEntry string `json:"persisted_entry,omitempty"`
	// FinalVisible records, for each requested path, the complete line ranges
	// delivered by read_file in the request that produced the last reply.
	FinalVisible map[string][]g4Range `json:"final_visible,omitempty"`

	Verify g4VerifyReport `json:"verify"`
}

// g4Range is an inclusive delivered line interval.
type g4Range struct {
	From int `json:"from"`
	To   int `json:"to"`
}

// g4Covers reports whether ranges fully cover [from,to].
func g4Covers(ranges []g4Range, from, to int) bool {
	next := from
	for _, r := range ranges {
		if r.From <= next && r.To >= next {
			next = r.To + 1
			if next > to {
				return true
			}
		}
	}
	return next > to
}

// g4Check is one assertion with its own verdict and reason.
type g4Check struct {
	Name    string `json:"name"`
	Kind    string `json:"kind"`
	Arm     string `json:"arm,omitempty"`
	Verdict string `json:"verdict"`
	Reason  string `json:"reason,omitempty"`
}

type g4Case struct {
	ID            string    `json:"id"`
	ScenarioID    string    `json:"scenario_id"`
	Name          string    `json:"name"`
	Mechanism     string    `json:"mechanism"`
	Note          string    `json:"note,omitempty"`
	ContextTokens int       `json:"context_tokens,omitempty"`
	Status        string    `json:"status"`
	Reason        string    `json:"reason,omitempty"`
	Seconds       float64   `json:"seconds"`
	Checks        []g4Check `json:"checks,omitempty"`
	ArmA          *g4Arm    `json:"arm_a,omitempty"`
	ArmB          *g4Arm    `json:"arm_b,omitempty"`
}

type g4Scenario struct {
	ID        string   `json:"id"`
	Name      string   `json:"name"`
	Mechanism string   `json:"mechanism"`
	Note      string   `json:"note,omitempty"`
	Cases     []g4Case `json:"cases"`
}

// g4CasePlan is the planned shape of one case; the reporter uses it to report
// planned-but-missing records instead of silently omitting them.
type g4CasePlan struct {
	ScenarioID    string
	ScenarioName  string
	Mechanism     string
	ScenarioNote  string
	CaseID        string
	Name          string
	Note          string
	ContextTokens int
}

// g4Summary separates the planned matrix from what actually executed, and
// keeps baseline historical failures apart from candidate passes.
type g4Summary struct {
	PlannedScenarios         int `json:"planned_scenarios"`
	ExecutedScenarios        int `json:"executed_scenarios"`
	PlannedCases             int `json:"planned_cases"`
	ExecutedCases            int `json:"executed_cases"`
	Cases                    int `json:"cases"`
	Pass                     int `json:"candidate_pass"`
	Fail                     int `json:"candidate_fail"`
	HistoricalFail           int `json:"baseline_historical_fail_cases"`
	BaselineHistoricalChecks int `json:"baseline_historical_fail_checks"`
	NotRun                   int `json:"not_run"`
	Skip                     int `json:"skip"`
	ArmRuns                  int `json:"arm_runs"`
	AbnormalArms             int `json:"abnormal_arms"`
	MissingRecords           int `json:"missing_records"`
	BenefitChecks            int `json:"benefit_checks"`
	BenefitPass              int `json:"benefit_pass"`
	BenefitFail              int `json:"benefit_fail"`
	BenefitUnmeasured        int `json:"benefit_unmeasured"`
}

type g4Report struct {
	Schema         string       `json:"schema"`
	Generated      time.Time    `json:"generated"`
	Harness        string       `json:"harness"`
	MetricBoundary string       `json:"metric_boundary"`
	Identity       g4Identity   `json:"identity"`
	Preflight      string       `json:"preflight"`
	Scenarios      []g4Scenario `json:"scenarios"`
	Summary        g4Summary    `json:"summary"`
}

func g4NewReport(id g4Identity, preflight string) *g4Report {
	return &g4Report{
		Schema:         g4Schema,
		Generated:      time.Now().UTC(),
		Harness:        g4Harness,
		MetricBoundary: g4SimMetricLabel,
		Identity:       id,
		Preflight:      preflight,
	}
}

// g4Attach assembles the dataset from plans plus whatever results exist. Plans
// with no result become NOT_RUN records with an explicit reason.
func (r *g4Report) g4Attach(plans []g4CasePlan, results map[string]*g4Case) {
	byID := map[string]*g4Case{}
	for id, c := range results {
		if c != nil {
			byID[id] = c
		}
	}
	order := make([]string, 0, len(plans))
	seen := map[string]bool{}
	for _, p := range plans {
		if !seen[p.ScenarioID] {
			seen[p.ScenarioID] = true
			order = append(order, p.ScenarioID)
			r.Scenarios = append(r.Scenarios, g4Scenario{ID: p.ScenarioID, Name: p.ScenarioName, Mechanism: p.Mechanism, Note: p.ScenarioNote})
		}
		idx := len(r.Scenarios) - 1
		c, ok := byID[p.CaseID]
		if !ok || c == nil {
			c = &g4Case{ID: p.CaseID, ScenarioID: p.ScenarioID, Name: p.Name, Mechanism: p.Mechanism,
				Note: p.Note, ContextTokens: p.ContextTokens, Status: g4CaseNotRun,
				Reason: "no result record: the runner did not report this planned case"}
			r.Summary.MissingRecords++
		}
		if c.ScenarioID == "" {
			c.ScenarioID = p.ScenarioID
		}
		if c.Name == "" {
			c.Name = p.Name
		}
		if c.Mechanism == "" {
			c.Mechanism = p.Mechanism
		}
		r.Scenarios[idx].Cases = append(r.Scenarios[idx].Cases, *c)
	}
	// Any result the plans did not mention is still recorded, never dropped.
	var extra []string
	for id := range byID {
		found := false
		for _, p := range plans {
			if p.CaseID == id {
				found = true
				break
			}
		}
		if !found {
			extra = append(extra, id)
		}
	}
	sort.Strings(extra)
	for _, id := range extra {
		c := *byID[id]
		r.Scenarios = append(r.Scenarios, g4Scenario{ID: c.ScenarioID, Name: "unplanned", Cases: []g4Case{c}})
	}
	r.Summary = g4Summarize(r.Scenarios)
}

func g4Summarize(scenarios []g4Scenario) g4Summary {
	var s g4Summary
	s.PlannedScenarios = len(scenarios)
	for _, sc := range scenarios {
		scExecuted := false
		for _, c := range sc.Cases {
			s.Cases++
			s.PlannedCases++
			executed := c.ArmA != nil && c.ArmB != nil
			if executed {
				s.ExecutedCases++
				scExecuted = true
			}
			if strings.HasPrefix(c.Reason, "no result record:") {
				s.MissingRecords++
			}
			switch c.Status {
			case g4CasePass:
				s.Pass++
			case g4CaseFail:
				s.Fail++
			case g4CaseHistorical:
				s.HistoricalFail++
			case g4CaseSkip:
				s.Skip++
			default:
				s.NotRun++
			}
			for _, arm := range []*g4Arm{c.ArmA, c.ArmB} {
				if arm == nil {
					continue
				}
				s.ArmRuns++
				if arm.LaunchError != "" || arm.Signal != "" || arm.ResultState == "launch_error" ||
					arm.ResultState == "invalid_json" || arm.ResultState == "empty_output" ||
					arm.ResultState == "subprocess_error" || arm.ResultState == "missing_task" {
					s.AbnormalArms++
				}
			}
			for _, ck := range c.Checks {
				if ck.Verdict == g4CheckHistorical {
					s.BaselineHistoricalChecks++
				}
				if ck.Kind != g4KindBenefit {
					continue
				}
				s.BenefitChecks++
				switch ck.Verdict {
				case g4CheckPass:
					s.BenefitPass++
				case g4CheckFail:
					s.BenefitFail++
				default:
					s.BenefitUnmeasured++
				}
			}
		}
		if scExecuted {
			s.ExecutedScenarios++
		}
	}
	return s
}

// g4Settle derives a case status from its checks. Any failed correctness or
// benefit check is FAIL; a known historical baseline defect alone is
// HISTORICAL_FAIL (never PASS); no checks means NOT_RUN rather than a pass.
func (c *g4Case) g4Settle() {
	if c.Status == g4CaseSkip {
		return
	}
	status := g4CasePass
	for _, ck := range c.Checks {
		switch ck.Verdict {
		case g4CheckFail:
			status = g4CaseFail
		case g4CheckHistorical:
			if status != g4CaseFail {
				status = g4CaseHistorical
			}
		}
	}
	if len(c.Checks) == 0 && status == g4CasePass {
		status = g4CaseNotRun
		if c.Reason == "" {
			c.Reason = "case did not complete: no checks ran"
		}
	}
	c.Status = status
	if c.Reason == "" {
		var problems []string
		for _, ck := range c.Checks {
			if ck.Verdict == g4CheckFail || ck.Verdict == g4CheckHistorical {
				problems = append(problems, ck.Name+": "+ck.Reason)
			}
		}
		c.Reason = strings.Join(problems, "; ")
	}
}

func g4CheckAdd(c *g4Case, kind, name, arm string, violated string, historical bool) {
	ck := g4Check{Kind: kind, Name: name, Arm: arm, Verdict: g4CheckPass}
	if violated != "" {
		ck.Verdict = g4CheckFail
		if historical {
			ck.Verdict = g4CheckHistorical
		}
		ck.Reason = violated
	}
	c.Checks = append(c.Checks, ck)
}

func g4Unmeasured(c *g4Case, kind, name, arm, reason string) {
	c.Checks = append(c.Checks, g4Check{Kind: kind, Name: name, Arm: arm, Verdict: g4CheckUnmeasured, Reason: reason})
}

// ---- identity ----

type g4ArmIdentity struct {
	Slot           string `json:"slot"`
	Bin            string `json:"bin"`
	SHA256         string `json:"sha256"`
	DeclaredSHA256 string `json:"declared_sha256,omitempty"`
	SHAVerified    bool   `json:"sha_verified"`
	Commit         string `json:"commit,omitempty"`
	Tree           string `json:"tree,omitempty"`
	DeclaredCommit string `json:"declared_commit,omitempty"`
	DeclaredTree   string `json:"declared_tree,omitempty"`
	Source         string `json:"source,omitempty"`
	CommitVerified bool   `json:"commit_verified"`
	TreeVerified   bool   `json:"tree_verified"`
	SourceClean    bool   `json:"source_clean"`
	CleanChecked   bool   `json:"clean_checked"`
	// Archive is optional caller-side evidence (a frozen source archive). Its
	// digest is recorded but never substitutes for a verified commit/tree.
	Archive    string `json:"archive,omitempty"`
	ArchiveSHA string `json:"archive_sha256,omitempty"`
	Note       string `json:"note,omitempty"`
}

// g4KnownBaseline reports the frozen 529e8df baseline only when the commit and
// tree were verified against an actual source checkout. A caller declaration
// alone never counts.
func (a g4ArmIdentity) g4KnownBaseline() bool {
	return a.CommitVerified && a.TreeVerified && strings.HasPrefix(a.Commit, g4BaselinePrefix)
}

type g4Identity struct {
	Mode        string `json:"mode"`
	SameBinary  bool   `json:"same_binary"`
	Attribution string `json:"attribution"`
	Reason      string `json:"reason,omitempty"`
	// Binding records that this harness compares two caller-supplied
	// executables; it does not rebuild them from the source checkouts. Commit
	// and tree are verified provenance inputs, not a cryptographic binding
	// between the executable and the source.
	Binding string        `json:"binary_source_binding"`
	ArmA    g4ArmIdentity `json:"arm_a"`
	ArmB    g4ArmIdentity `json:"arm_b"`
}

type g4ArmSpec struct {
	Slot    string
	Bin     string
	SHA256  string
	Commit  string
	Tree    string
	Source  string
	Archive string
}

// g4SourceDirty reports uncommitted changes in a source checkout. A dirty
// checkout cannot back a measured attribution claim.
func g4SourceDirty(source string) (bool, error) {
	cmd := exec.Command("git", "-C", source, "status", "--porcelain")
	out, err := cmd.Output()
	if err != nil {
		return false, fmt.Errorf("git -C %s status --porcelain: %w", source, err)
	}
	return strings.TrimSpace(string(out)) != "", nil
}

func g4SHA256File(path string) (string, error) {
	f, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer f.Close()
	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return "", err
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}

func g4GitRev(source, rev string) (string, error) {
	cmd := exec.Command("git", "-C", source, "rev-parse", rev)
	out, err := cmd.Output()
	if err != nil {
		return "", fmt.Errorf("git -C %s rev-parse %s: %w", source, rev, err)
	}
	return strings.TrimSpace(string(out)), nil
}

func g4RevMatches(observed, declared string) bool {
	observed, declared = strings.ToLower(strings.TrimSpace(observed)), strings.ToLower(strings.TrimSpace(declared))
	if observed == "" || declared == "" {
		return false
	}
	if observed == declared {
		return true
	}
	// Accept unambiguous prefixes of at least 7 hex characters.
	if len(declared) >= 7 && strings.HasPrefix(observed, declared) {
		return true
	}
	if len(observed) >= 7 && strings.HasPrefix(declared, observed) {
		return true
	}
	return false
}

// g4BuildIdentity hashes both binaries, checks caller-declared digests, and
// verifies source commit/tree where a source checkout is available. Missing
// declarations are recorded as unverified, never assumed.
func g4BuildIdentity(a, b g4ArmSpec) (g4Identity, error) {
	id := g4Identity{Mode: "preflight_failed"}
	var errs []string
	build := func(spec g4ArmSpec, target *g4ArmIdentity) {
		target.Slot, target.Bin = spec.Slot, spec.Bin
		info, err := os.Stat(spec.Bin)
		if err != nil {
			errs = append(errs, fmt.Sprintf("arm %s binary %s: %v", spec.Slot, spec.Bin, err))
			return
		}
		if info.IsDir() {
			errs = append(errs, fmt.Sprintf("arm %s binary %s is a directory", spec.Slot, spec.Bin))
			return
		}
		sum, err := g4SHA256File(spec.Bin)
		if err != nil {
			errs = append(errs, fmt.Sprintf("arm %s binary %s: %v", spec.Slot, spec.Bin, err))
			return
		}
		target.SHA256 = sum
		target.DeclaredSHA256 = strings.ToLower(strings.TrimSpace(spec.SHA256))
		switch {
		case target.DeclaredSHA256 == "":
			target.Note = "caller supplied no SHA256; computed digest recorded but not declared"
		case target.DeclaredSHA256 != sum:
			errs = append(errs, fmt.Sprintf("arm %s declared SHA256 %s does not match computed %s", spec.Slot, target.DeclaredSHA256, sum))
		default:
			target.SHAVerified = true
		}
		target.DeclaredCommit = strings.TrimSpace(spec.Commit)
		target.DeclaredTree = strings.TrimSpace(spec.Tree)
		target.Source = strings.TrimSpace(spec.Source)
		target.Archive = strings.TrimSpace(spec.Archive)
		if target.Archive != "" {
			if sum, err := g4SHA256File(target.Archive); err == nil {
				target.ArchiveSHA = sum
			} else {
				errs = append(errs, fmt.Sprintf("arm %s archive %s: %v", spec.Slot, target.Archive, err))
			}
		}
		if target.Source != "" {
			if rev, err := g4GitRev(target.Source, "HEAD"); err == nil {
				target.Commit = rev
			} else {
				errs = append(errs, fmt.Sprintf("arm %s source %s: %v", spec.Slot, target.Source, err))
			}
			if rev, err := g4GitRev(target.Source, "HEAD^{tree}"); err == nil {
				target.Tree = rev
			}
			if target.DeclaredCommit != "" && target.Commit != "" && !g4RevMatches(target.Commit, target.DeclaredCommit) {
				errs = append(errs, fmt.Sprintf("arm %s declared commit %s does not match source HEAD %s", spec.Slot, target.DeclaredCommit, target.Commit))
			}
			if target.DeclaredTree != "" && target.Tree != "" && !g4RevMatches(target.Tree, target.DeclaredTree) {
				errs = append(errs, fmt.Sprintf("arm %s declared tree %s does not match source tree %s", spec.Slot, target.DeclaredTree, target.Tree))
			}
			target.CleanChecked = true
			if dirty, err := g4SourceDirty(target.Source); err != nil {
				errs = append(errs, fmt.Sprintf("arm %s source %s: %v", spec.Slot, target.Source, err))
			} else if dirty {
				target.Note += " source checkout has uncommitted changes; identity cannot back a measured claim"
			} else {
				target.SourceClean = true
			}
		}
		if target.Commit != "" && (target.DeclaredCommit == "" || g4RevMatches(target.Commit, target.DeclaredCommit)) {
			target.CommitVerified = true
		}
		if target.Tree != "" && (target.DeclaredTree == "" || g4RevMatches(target.Tree, target.DeclaredTree)) {
			target.TreeVerified = true
		}
	}
	build(a, &id.ArmA)
	build(b, &id.ArmB)
	if len(errs) > 0 {
		return id, errors.New(strings.Join(errs, "; "))
	}
	id.Binding = "unbound: the harness compares caller-supplied executables against caller-supplied source checkouts; it does not rebuild one from the other, so binary-to-source provenance must be recorded separately"
	id.SameBinary = id.ArmA.SHA256 != "" && id.ArmA.SHA256 == id.ArmB.SHA256
	verified := func(a g4ArmIdentity) bool {
		return a.SHAVerified && a.CommitVerified && a.TreeVerified && a.SourceClean
	}
	sameCommit := verified(id.ArmA) && verified(id.ArmB) && id.ArmA.Commit != "" && g4RevMatches(id.ArmA.Commit, id.ArmB.Commit)
	sameTree := verified(id.ArmA) && verified(id.ArmB) && id.ArmA.Tree != "" && g4RevMatches(id.ArmA.Tree, id.ArmB.Tree)
	switch {
	case id.SameBinary:
		id.Mode, id.Attribution = "same_binary_control", "control"
		id.Reason = "both arm paths hash to the same executable; only correctness and replay parity are measured"
	case sameCommit || sameTree:
		id.Mode, id.Attribution = "same_source_control", "control"
		id.Reason = "the verified source identity of both arms is the same commit or tree; no version-specific benefit can be measured"
	case verified(id.ArmA) && verified(id.ArmB) && id.ArmA.Commit != "" && id.ArmB.Commit != "":
		id.Mode, id.Attribution = "distinct_measured", "measured"
		id.Reason = "declared SHA-256 verified and distinct commits AND trees verified in clean checkouts; version-specific deltas are attributable (build provenance recorded separately)"
	default:
		id.Mode, id.Attribution = "distinct_unverified", "unverified"
		id.Reason = "binaries differ but SHA-256/commit/tree/source-cleanliness identity was not fully verified; version-specific benefit claims are unmeasured"
	}
	return id, nil
}

func (id g4Identity) g4Control() bool { return id.Attribution == "control" }

// ---- rendering ----

func g4Pct(a, b int) float64 {
	if a == 0 {
		return 0
	}
	return 100.0 * float64(b-a) / float64(a)
}

func g4FmtInt(n int) string {
	s := fmt.Sprint(n)
	if len(s) <= 3 {
		return s
	}
	var b strings.Builder
	neg := strings.HasPrefix(s, "-")
	s = strings.TrimPrefix(s, "-")
	for i, r := range s {
		if i > 0 && (len(s)-i)%3 == 0 {
			b.WriteByte(',')
		}
		b.WriteRune(r)
	}
	if neg {
		return "-" + b.String()
	}
	return b.String()
}

func g4FmtDelta(a, b int) string {
	return fmt.Sprintf("%s→%s (%+d / %+.1f%%)", g4FmtInt(a), g4FmtInt(b), b-a, g4Pct(a, b))
}

func g4MdCell(s string) string {
	s = strings.ReplaceAll(s, "|", "\\|")
	s = strings.ReplaceAll(s, "\r", "")
	s = strings.ReplaceAll(s, "\n", " ")
	if s == "" {
		return "—"
	}
	return s
}

func (r *g4Report) g4Markdown() string {
	var b strings.Builder
	title := "Real Dual-Binary Offline A/B Attribution"
	switch r.Identity.Mode {
	case "same_binary_control":
		title = "Same-Binary Control Run (no version-specific benefit measured)"
	case "same_source_control":
		title = "Same-Source Rebuild Control Run (no version-specific benefit measured)"
	case "distinct_unverified":
		title = "Distinct-Binary Run (arm source identity unverified)"
	case "preflight_failed":
		title = "Dual-Binary A/B Run Not Executed (preflight failed)"
	}
	fmt.Fprintf(&b, "# %s\n\n", title)
	fmt.Fprintf(&b, "_Harness `%s` · schema `%s` · generated %s_\n\n", r.Harness, r.Schema, r.Generated.Format(time.RFC3339))
	fmt.Fprintf(&b, "> **Metric boundary:** %s\n\n", r.MetricBoundary)
	fmt.Fprintf(&b, "**Mode:** `%s` (attribution: `%s`). %s\n\n", r.Identity.Mode, r.Identity.Attribution, g4MdCell(r.Identity.Reason))
	if r.Identity.Binding != "" {
		fmt.Fprintf(&b, "**Binary/source binding:** %s\n\n", g4MdCell(r.Identity.Binding))
	}
	if r.Preflight != "" {
		fmt.Fprintf(&b, "**Preflight:** %s\n\n", g4MdCell(r.Preflight))
	}
	b.WriteString("| Arm | Binary | SHA-256 | Declared SHA-256 | Commit | Tree | Source verified |\n")
	b.WriteString("|---|---|---|---|---|---|---|\n")
	for _, a := range []g4ArmIdentity{r.Identity.ArmA, r.Identity.ArmB} {
		verified := "no"
		if a.CommitVerified || a.TreeVerified {
			verified = "yes"
		}
		fmt.Fprintf(&b, "| %s | `%s` | `%s` | `%s` | `%s` | `%s` | %s |\n",
			g4MdCell(a.Slot), g4MdCell(a.Bin), g4MdCell(a.SHA256), g4MdCell(a.DeclaredSHA256),
			g4MdCell(a.Commit), g4MdCell(a.Tree), verified)
	}
	b.WriteString("\n")
	b.WriteString("| Case | Scenario | Status | A exit/status | B exit/status | HTTP A→B | Repairs A→B | Tool result bytes A→B | Wire req bytes A→B | Sim 64-tok uncached A→B | Sim 64-tok output A→B | Epoch resets A→B | Persisted A/B | Verify strict A/B |\n")
	b.WriteString("|---|---|---|---|---|---:|---:|---:|---:|---:|---:|---:|:---:|:---:|\n")
	var sumReqA, sumReqB, sumRepA, sumRepB, sumToolA, sumToolB, sumWireA, sumWireB, sumUncA, sumUncB, sumOutA, sumOutB, sumEpochA, sumEpochB int
	for _, sc := range r.Scenarios {
		for _, c := range sc.Cases {
			a, bb := c.ArmA, c.ArmB
			if a == nil || bb == nil {
				fmt.Fprintf(&b, "| %s | %s | %s | — | — | — | — | — | — | — | — | — | — | — |\n",
					g4MdCell(c.ID), g4MdCell(c.Name), c.Status)
				continue
			}
			fmt.Fprintf(&b, "| %s | %s | **%s** | %d/%s | %d/%s | %s | %d→%d | %s | %s | %s | %s | %d→%d | %v/%v | %d/%d |\n",
				g4MdCell(c.ID), g4MdCell(c.Name), c.Status,
				a.ExitCode, g4MdCell(a.Status), bb.ExitCode, g4MdCell(bb.Status),
				fmt.Sprintf("%d→%d (%+d)", a.HTTPRequests, bb.HTTPRequests, bb.HTTPRequests-a.HTTPRequests),
				a.Repairs, bb.Repairs,
				g4FmtDelta(a.ToolResultBytes, bb.ToolResultBytes),
				g4FmtDelta(a.WireReqBytes, bb.WireReqBytes),
				g4FmtDelta(a.SimUncachedTokens, bb.SimUncachedTokens),
				g4FmtDelta(a.SimOutputTokens, bb.SimOutputTokens),
				a.EpochResets, bb.EpochResets, a.Persisted, bb.Persisted,
				a.Verify.ExitCode, bb.Verify.ExitCode)
			if a.ResultState == "ok" && bb.ResultState == "ok" {
				sumReqA += a.HTTPRequests
				sumReqB += bb.HTTPRequests
				sumRepA += a.Repairs
				sumRepB += bb.Repairs
				sumToolA += a.ToolResultBytes
				sumToolB += bb.ToolResultBytes
				sumWireA += a.WireReqBytes
				sumWireB += bb.WireReqBytes
				sumUncA += a.SimUncachedTokens
				sumUncB += bb.SimUncachedTokens
				sumOutA += a.SimOutputTokens
				sumOutB += bb.SimOutputTokens
				sumEpochA += a.EpochResets
				sumEpochB += bb.EpochResets
			}
		}
	}
	s := r.Summary
	fmt.Fprintf(&b, "| **Executed %d/%d scenarios · %d/%d cases** | **candidate PASS %d · FAIL %d · baseline HISTORICAL_FAIL %d · NOT_RUN %d · SKIP %d** | | | | **%s** | **%d→%d** | **%s** | **%s** | **%s** | **%s** | **%d→%d** | | |\n\n",
		s.ExecutedScenarios, s.PlannedScenarios, s.ExecutedCases, s.PlannedCases,
		s.Pass, s.Fail, s.HistoricalFail, s.NotRun, s.Skip,
		g4FmtDelta(sumReqA, sumReqB), sumRepA, sumRepB,
		g4FmtDelta(sumToolA, sumToolB), g4FmtDelta(sumWireA, sumWireB),
		g4FmtDelta(sumUncA, sumUncB), g4FmtDelta(sumOutA, sumOutB), sumEpochA, sumEpochB)
	fmt.Fprintf(&b, "Totals cover only cases where both arms returned a decodable report (simulated token columns stay labeled `sim_64tok_*`). Baseline HISTORICAL_FAIL entries are known defects of the frozen 529e8df arm: they are **not** candidate passes and are **not** counted in candidate PASS.\n\n")

	b.WriteString("## Checks and reasons\n\n")
	for _, sc := range r.Scenarios {
		for _, c := range sc.Cases {
			fmt.Fprintf(&b, "### %s — %s\n\n**Status:** `%s`%s\n\n", c.ID, c.Name, c.Status, g4ReasonSuffix(c.Reason))
			if c.Note != "" {
				fmt.Fprintf(&b, "Scenario note: %s\n\n", c.Note)
			}
			for _, ck := range c.Checks {
				fmt.Fprintf(&b, "- `%s` (%s%s): **%s**%s\n", ck.Name, ck.Kind, g4ArmSuffix(ck.Arm), ck.Verdict, g4ReasonSuffix(ck.Reason))
			}
			b.WriteString("\n")
			for _, arm := range []*g4Arm{c.ArmA, c.ArmB} {
				if arm == nil {
					continue
				}
				if arm.LaunchError != "" || arm.ResultState != "ok" || arm.Signal != "" {
					fmt.Fprintf(&b, "Raw arm %s (exit %d, state `%s`):\n\n", arm.Arm, arm.ExitCode, arm.ResultState)
					fmt.Fprintf(&b, "Reason: %s\n\n", g4MdCell(firstNonEmpty(arm.LaunchError, arm.DecodeError, arm.Signal)))
					fmt.Fprintf(&b, "```\nstdout:\n%s\nstderr:\n%s\n```\n\n", arm.Stdout, arm.Stderr)
				}
			}
		}
	}
	return b.String()
}

func g4ReasonSuffix(reason string) string {
	if strings.TrimSpace(reason) == "" {
		return ""
	}
	return " — " + reason
}

func g4ArmSuffix(arm string) string {
	if arm == "" {
		return ""
	}
	return ", arm " + arm
}

func firstNonEmpty(values ...string) string {
	for _, v := range values {
		if strings.TrimSpace(v) != "" {
			return v
		}
	}
	return ""
}

func (r *g4Report) g4Write(dir string) (string, string, error) {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", "", err
	}
	raw, err := json.MarshalIndent(r, "", "  ")
	if err != nil {
		return "", "", err
	}
	raw = append(raw, '\n')
	jsonPath := filepath.Join(dir, "dual_binary_ab_results.json")
	if err := os.WriteFile(jsonPath, raw, 0o644); err != nil {
		return "", "", err
	}
	mdPath := filepath.Join(dir, "dual_binary_ab_table.md")
	if err := os.WriteFile(mdPath, []byte(r.g4Markdown()), 0o644); err != nil {
		return "", "", err
	}
	if err := r.g4WriteTrace(dir); err != nil {
		return "", "", err
	}
	return jsonPath, mdPath, nil
}

// g4WriteTrace persists the raw per-arm evidence (final wire request, published
// entry bytes, CLI stdout/stderr, verify output) so the dataset can be audited
// without trusting this harness's summaries.
func (r *g4Report) g4WriteTrace(dir string) error {
	for _, sc := range r.Scenarios {
		for _, c := range sc.Cases {
			for _, arm := range []*g4Arm{c.ArmA, c.ArmB} {
				if arm == nil {
					continue
				}
				base := filepath.Join(dir, "trace", c.ID, strings.ToLower(arm.Arm))
				files := []struct {
					name string
					data string
				}{
					{"generate.stdout.json", arm.Stdout},
					{"generate.stderr.txt", arm.Stderr},
					{"verify.stdout.json", arm.Verify.Stdout},
					{"verify.stderr.txt", arm.Verify.Stderr},
					{"final_request.json", arm.FinalRequest},
					{"entry.md", arm.PersistedEntry},
				}
				for _, f := range files {
					if f.data == "" {
						continue
					}
					if err := os.MkdirAll(base, 0o755); err != nil {
						return err
					}
					if err := os.WriteFile(filepath.Join(base, f.name), []byte(f.data), 0o644); err != nil {
						return err
					}
				}
			}
		}
	}
	return nil
}

// ---- scoped offline reporter tests (no binaries, no network) ----

func g4FakeArm(role, status string) *g4Arm {
	return &g4Arm{
		Arm: role, Bin: "/fake/" + role, SHA: "sha-" + role,
		ExitCode: 0, Stdout: `{"tasks":[{"id":"modules/mod","status":"` + status + `","attempts":1}],"usage":{"epochResets":0}}`,
		Stderr: "", ResultState: "ok", Status: status, Attempts: 1,
		HTTPRequests: 2, WireReqBytes: 1000, WireRespBytes: 200, ToolResultBytes: 300,
		SimInputTokens: 100, SimCachedTokens: 40, SimUncachedTokens: 60, SimOutputTokens: 10,
		Persisted: status == StatusPublished,
		Verify:    g4VerifyReport{ExitCode: 0, State: "ok", StrictPass: true},
	}
}

func g4Plans() []g4CasePlan {
	return []g4CasePlan{
		{ScenarioID: "S01", ScenarioName: "one", Mechanism: "m1", CaseID: "S01", Name: "one"},
		{ScenarioID: "S02", ScenarioName: "two", Mechanism: "m2", CaseID: "S02", Name: "two"},
	}
}

func g4TestIdentity(mode string) g4Identity {
	id := g4Identity{Mode: mode, Attribution: "measured"}
	id.ArmA.Slot, id.ArmA.SHA256 = "A", "aaaa"
	id.ArmB.Slot, id.ArmB.SHA256 = "B", "bbbb"
	switch mode {
	case "same_binary_control":
		id.Attribution, id.SameBinary = "control", true
		id.ArmB.SHA256 = id.ArmA.SHA256
	case "distinct_unverified":
		id.Attribution = "unverified"
	}
	return id
}

func TestG4ReporterAllSuccessSingleDataset(t *testing.T) {
	dir := t.TempDir()
	rep := g4NewReport(g4TestIdentity("distinct_measured"), "")
	results := map[string]*g4Case{}
	for _, id := range []string{"S01", "S02"} {
		c := &g4Case{ID: id, ScenarioID: id, Name: id, Status: g4CasePass,
			ArmA: g4FakeArm("A", StatusPublished), ArmB: g4FakeArm("B", StatusPublished)}
		g4CheckAdd(c, g4KindCorrect, "published", "both", "", false)
		g4CheckAdd(c, g4KindBenefit, "lower bytes", "B", "", false)
		c.g4Settle()
		results[id] = c
	}
	rep.g4Attach(g4Plans(), results)
	if rep.Summary.Pass != 2 || rep.Summary.Fail != 0 || rep.Summary.NotRun != 0 || rep.Summary.MissingRecords != 0 {
		t.Fatalf("summary = %+v", rep.Summary)
	}
	jsonPath, mdPath, err := rep.g4Write(dir)
	if err != nil {
		t.Fatal(err)
	}
	raw, err := os.ReadFile(jsonPath)
	if err != nil {
		t.Fatal(err)
	}
	var decoded g4Report
	if err := json.Unmarshal(raw, &decoded); err != nil {
		t.Fatalf("dataset JSON does not round-trip: %v", err)
	}
	if decoded.Summary != rep.Summary || len(decoded.Scenarios) != 2 {
		t.Fatalf("JSON dataset diverged from in-memory dataset: %+v", decoded.Summary)
	}
	md, err := os.ReadFile(mdPath)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"candidate PASS 2", "FAIL 0", "sim_64tok", "distinct_measured"} {
		if !strings.Contains(string(md), want) {
			t.Fatalf("markdown missing %q:\n%s", want, md)
		}
	}
}

func TestG4ReporterPartialAndAllFailures(t *testing.T) {
	// Partial: one pass, one fail with a reason; the failure must appear in
	// both artifacts, and totals must not claim a full pass.
	rep := g4NewReport(g4TestIdentity("distinct_measured"), "")
	pass := &g4Case{ID: "S01", ScenarioID: "S01", Name: "one", ArmA: g4FakeArm("A", StatusPublished), ArmB: g4FakeArm("B", StatusPublished)}
	g4CheckAdd(pass, g4KindCorrect, "published", "both", "", false)
	pass.g4Settle()
	bad := &g4Case{ID: "S02", ScenarioID: "S02", Name: "two", ArmA: g4FakeArm("A", StatusPublished), ArmB: g4FakeArm("B", StatusFailed)}
	g4CheckAdd(bad, g4KindCorrect, "published", "B", "B status=failed (want published); issues: source_unread: internal/a.go was not read", false)
	bad.g4Settle()
	rep.g4Attach(g4Plans(), map[string]*g4Case{"S01": pass, "S02": bad})
	if rep.Summary.Pass != 1 || rep.Summary.Fail != 1 {
		t.Fatalf("summary = %+v", rep.Summary)
	}
	if !strings.Contains(rep.g4Markdown(), "candidate PASS 1 · FAIL 1") {
		t.Fatalf("markdown totals lie:\n%s", rep.g4Markdown())
	}
	if !strings.Contains(rep.g4Markdown(), "source_unread") {
		t.Fatal("failure reason missing from markdown")
	}

	// All failures: zero passes, no "all pass" phrasing.
	cases := map[string]*g4Case{}
	for _, p := range g4Plans() {
		c := &g4Case{ID: p.CaseID, ScenarioID: p.ScenarioID, Name: p.Name, ArmA: g4FakeArm("A", StatusFailed), ArmB: g4FakeArm("B", StatusFailed)}
		g4CheckAdd(c, g4KindCorrect, "published", "both", "both arms failed", false)
		c.g4Settle()
		cases[p.CaseID] = c
	}
	allBad := g4NewReport(g4TestIdentity("distinct_measured"), "")
	allBad.g4Attach(g4Plans(), cases)
	if allBad.Summary.Pass != 0 || allBad.Summary.Fail != 2 {
		t.Fatalf("all-failure summary = %+v", allBad.Summary)
	}
	md := allBad.g4Markdown()
	if strings.Contains(md, "All 12 paired runs") || strings.Contains(md, "12/12 PASS") {
		t.Fatalf("all-failure markdown claims success:\n%s", md)
	}
}

func TestG4ReporterPreflightStopMissingRecordAndEarlyStop(t *testing.T) {
	// Preflight failure: every planned case is NOT_RUN with the reason, and the
	// dataset is still written.
	rep := g4NewReport(g4TestIdentity("distinct_measured"), "arm B declared SHA256 does not match computed digest")
	rep.g4Attach(g4Plans(), nil)
	if rep.Summary.NotRun != 2 || rep.Summary.MissingRecords != 2 {
		t.Fatalf("summary = %+v", rep.Summary)
	}
	dir := t.TempDir()
	jsonPath, _, err := rep.g4Write(dir)
	if err != nil {
		t.Fatal(err)
	}
	raw, _ := os.ReadFile(jsonPath)
	if !strings.Contains(string(raw), "preflight") || !strings.Contains(string(raw), "no result record") {
		t.Fatalf("preflight/missing reason not recorded: %s", raw)
	}

	// A runner that crashed between cases: the planned case has no record.
	half := g4NewReport(g4TestIdentity("distinct_measured"), "")
	one := &g4Case{ID: "S01", ScenarioID: "S01", Name: "one", ArmA: g4FakeArm("A", StatusPublished), ArmB: g4FakeArm("B", StatusPublished)}
	g4CheckAdd(one, g4KindCorrect, "published", "both", "", false)
	one.g4Settle()
	half.g4Attach(g4Plans(), map[string]*g4Case{"S01": one})
	if half.Summary.Pass != 1 || half.Summary.NotRun != 1 || half.Summary.MissingRecords != 1 {
		t.Fatalf("missing-record summary = %+v", half.Summary)
	}

	// Early stop inside an arm: the recorded stop reason must reach the report.
	stop := &g4Case{ID: "S02", ScenarioID: "S02", Name: "two", ArmA: g4FakeArm("A", StatusFailed), ArmB: g4FakeArm("B", StatusPlanned)}
	stop.ArmB.Stopped = "budget exhausted"
	stop.ArmB.ResultState = "ok"
	g4CheckAdd(stop, g4KindCorrect, "published", "B", "B status=planned; stopped=budget exhausted", false)
	stop.g4Settle()
	half2 := g4NewReport(g4TestIdentity("distinct_measured"), "")
	half2.g4Attach(g4Plans(), map[string]*g4Case{"S01": one, "S02": stop})
	if half2.Summary.Pass != 1 || half2.Summary.Fail != 1 {
		t.Fatalf("early-stop summary = %+v", half2.Summary)
	}
	if !strings.Contains(half2.g4Markdown(), "budget exhausted") {
		t.Fatal("early-stop reason missing from markdown")
	}
}

func TestG4ReporterSameBinaryControlNoBenefitClaims(t *testing.T) {
	rep := g4NewReport(g4TestIdentity("same_binary_control"), "")
	c := &g4Case{ID: "S02", ScenarioID: "S02", Name: "two", ArmA: g4FakeArm("A", StatusPublished), ArmB: g4FakeArm("B", StatusPublished)}
	g4CheckAdd(c, g4KindCorrect, "published", "both", "", false)
	g4Unmeasured(c, g4KindBenefit, "B lower tool bytes", "B", "same-binary control: version-specific benefit is not measurable")
	c.g4Settle()
	rep.g4Attach(g4Plans()[:1], map[string]*g4Case{"S02": c})
	if rep.Summary.BenefitUnmeasured != 1 || rep.Summary.BenefitPass != 0 {
		t.Fatalf("control benefit accounting = %+v", rep.Summary)
	}
	md := rep.g4Markdown()
	if !strings.Contains(md, "Same-Binary Control Run") || strings.Contains(md, "attributable") {
		t.Fatalf("control markdown claims benefit:\n%s", md)
	}
	if !strings.Contains(md, "unmeasured") {
		t.Fatal("control markdown does not mark benefit as unmeasured")
	}
}

func TestG4ReporterDistinctMeasuredAttribution(t *testing.T) {
	rep := g4NewReport(g4TestIdentity("distinct_measured"), "")
	c := &g4Case{ID: "S02", ScenarioID: "S02", Name: "two", ArmA: g4FakeArm("A", StatusPublished), ArmB: g4FakeArm("B", StatusPublished)}
	g4CheckAdd(c, g4KindCorrect, "published", "both", "", false)
	g4CheckAdd(c, g4KindBenefit, "B lower tool bytes", "B", "", false)
	c.g4Settle()
	rep.g4Attach(g4Plans()[:1], map[string]*g4Case{"S02": c})
	if rep.Summary.BenefitPass != 1 || rep.Summary.BenefitFail != 0 || rep.Summary.BenefitUnmeasured != 0 {
		t.Fatalf("measured benefit accounting = %+v", rep.Summary)
	}
	if !strings.Contains(rep.g4Markdown(), "Real Dual-Binary Offline A/B Attribution") {
		t.Fatal("measured report title wrong")
	}
}

func TestG4ReporterAbnormalSubprocessEvidence(t *testing.T) {
	rep := g4NewReport(g4TestIdentity("distinct_measured"), "")
	a := g4FakeArm("A", "")
	a.ExitCode, a.LaunchError, a.ResultState = -1, "", "launch_error"
	a.Stdout, a.Stderr = "", "fork/exec /fake/A: permission denied"
	b := g4FakeArm("B", "")
	b.ExitCode, b.ResultState, b.DecodeError = 0, "invalid_json", "unexpected end of JSON input"
	b.Stdout = `{"tasks":[{"id":"modules/mod"`
	c := &g4Case{ID: "S01", ScenarioID: "S01", Name: "one", ArmA: a, ArmB: b}
	g4CheckAdd(c, g4KindCorrect, "published", "both", "A launch_error; B invalid_json: unexpected end of JSON input", false)
	c.g4Settle()
	rep.g4Attach(g4Plans()[:1], map[string]*g4Case{"S01": c})
	if rep.Summary.Fail != 1 || rep.Summary.AbnormalArms != 2 {
		t.Fatalf("abnormal summary = %+v", rep.Summary)
	}
	md := rep.g4Markdown()
	for _, want := range []string{"invalid_json", "permission denied", "unexpected end of JSON input"} {
		if !strings.Contains(md, want) {
			t.Fatalf("abnormal evidence %q missing:\n%s", want, md)
		}
	}
	dir := t.TempDir()
	jsonPath, _, err := rep.g4Write(dir)
	if err != nil {
		t.Fatal(err)
	}
	raw, _ := os.ReadFile(jsonPath)
	if !strings.Contains(string(raw), "permission denied") || !strings.Contains(string(raw), "modules/mod") {
		t.Fatalf("raw stdout/stderr missing from dataset: %s", raw)
	}
}

func TestG4VerifyDecodeStaleArrayNotInt(t *testing.T) {
	stdout := `{
	  "checked": 3,
	  "errors": 0,
	  "warnings": 0,
	  "counts": {"total": 3, "fresh": 1, "stale": 2, "unknown": 0, "invalid": 0},
	  "stale": [{"id": "modules/a", "freshness": "stale"}, {"id": "modules/b", "freshness": "stale"}],
	  "unknown": []
	}`
	v := g4DecodeVerify(5, stdout, "")
	if v.State != "ok" {
		t.Fatalf("verify decode state = %q (%s)", v.State, v.DecodeError)
	}
	if v.CountsStale != 2 || v.StaleEntries != 2 || v.Checked != 3 {
		t.Fatalf("stale decoding wrong: %+v", v)
	}
	if v.StrictPass {
		t.Fatal("stale verify must not be a strict pass")
	}
	// A pre-G4-style int field parse of the same body is an error; the harness
	// must surface, not swallow it.
	var legacy struct {
		Stale int `json:"stale"`
	}
	if err := json.Unmarshal([]byte(stdout), &legacy); err == nil {
		t.Fatal("array-into-int decode unexpectedly succeeded; regression fixture is wrong")
	}
	if bad := g4DecodeVerify(0, `{"checked":1,"stale":[`, ""); bad.State != "invalid_json" || bad.DecodeError == "" {
		t.Fatalf("truncated verify body not reported: %+v", bad)
	}
	if empty := g4DecodeVerify(0, "", ""); empty.State != "empty_output" {
		t.Fatalf("empty verify body = %+v", empty)
	}
	// counts.stale disagreeing with the array length is an explicit error.
	inconsistent := g4DecodeVerify(0, `{"checked":1,"counts":{"stale":0},"stale":[{"id":"x"}]}`, "")
	if inconsistent.State != "inconsistent" || inconsistent.DecodeError == "" {
		t.Fatalf("stale count mismatch not surfaced: %+v", inconsistent)
	}
}

func TestG4RunDecodeMissingAndInvalid(t *testing.T) {
	if _, state, _ := g4DecodeRun(0, ""); state != "empty_output" {
		t.Fatalf("empty run body state = %q", state)
	}
	if _, state, _ := g4DecodeRun(0, `{"tasks": [`); state != "invalid_json" {
		t.Fatalf("invalid run body state = %q", state)
	}
	if _, state, reason := g4DecodeRun(0, `{"planned":1,"tasks":[]}`); state != "missing_task" || reason == "" {
		t.Fatalf("missing task state = %q reason=%q", state, reason)
	}
	rep, state, _ := g4DecodeRun(6, `{"stopped":"budget exhausted","tasks":[{"id":"modules/mod","status":"failed","attempts":2,"issues":[{"code":"source_unread","message":"x"}]}],"usage":{"epochResets":3}}`)
	if state != "ok" || rep.Stopped != "budget exhausted" || rep.Tasks[0].Attempts != 2 || rep.Usage.EpochResets != 3 {
		t.Fatalf("run decode = %+v state=%q", rep, state)
	}
}

func TestG4IdentitySameBinaryAndVerifiedDistinct(t *testing.T) {
	dir := t.TempDir()
	binA := filepath.Join(dir, "rwiki-a")
	binB := filepath.Join(dir, "rwiki-b")
	if err := os.WriteFile(binA, []byte("binary-a"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(binB, []byte("binary-b"), 0o755); err != nil {
		t.Fatal(err)
	}
	shaA, err := g4SHA256File(binA)
	if err != nil {
		t.Fatal(err)
	}
	shaB, _ := g4SHA256File(binB)
	id, err := g4BuildIdentity(g4ArmSpec{Slot: "A", Bin: binA, SHA256: shaA}, g4ArmSpec{Slot: "B", Bin: binB, SHA256: shaB})
	if err != nil {
		t.Fatal(err)
	}
	if id.Mode != "distinct_unverified" || id.Attribution != "unverified" || !id.ArmA.SHAVerified {
		t.Fatalf("unverified identity = %+v", id)
	}
	same, err := g4BuildIdentity(g4ArmSpec{Slot: "A", Bin: binA, SHA256: shaA}, g4ArmSpec{Slot: "B", Bin: binA, SHA256: shaA})
	if err != nil {
		t.Fatal(err)
	}
	if !same.SameBinary || same.Mode != "same_binary_control" || same.Attribution != "control" {
		t.Fatalf("same-binary identity = %+v", same)
	}
	if _, err := g4BuildIdentity(g4ArmSpec{Slot: "A", Bin: binA, SHA256: strings.Repeat("0", 64)}, g4ArmSpec{Slot: "B", Bin: binB}); err == nil {
		t.Fatal("declared SHA mismatch was accepted")
	}
	if _, err := g4BuildIdentity(g4ArmSpec{Slot: "A", Bin: filepath.Join(dir, "missing")}, g4ArmSpec{Slot: "B", Bin: binB}); err == nil {
		t.Fatal("missing binary was accepted")
	}

	// Verified distinct source identities: two git checkouts with different
	// commits must yield measured attribution.
	src := filepath.Join(dir, "src")
	if err := os.MkdirAll(src, 0o755); err != nil {
		t.Fatal(err)
	}
	git := func(args ...string) string {
		cmd := exec.Command("git", append([]string{"-C", src}, args...)...)
		cmd.Env = append(os.Environ(), "GIT_AUTHOR_NAME=G4", "GIT_AUTHOR_EMAIL=g4@example.com",
			"GIT_COMMITTER_NAME=G4", "GIT_COMMITTER_EMAIL=g4@example.com")
		out, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
		return strings.TrimSpace(string(out))
	}
	git("init", "-q")
	if err := os.WriteFile(filepath.Join(src, "f.txt"), []byte("one\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	git("add", "f.txt")
	git("commit", "-q", "-m", "one")
	commitA := git("rev-parse", "HEAD")
	treeA := git("rev-parse", "HEAD^{tree}")
	if err := os.WriteFile(filepath.Join(src, "f.txt"), []byte("two\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	git("commit", "-qam", "two")
	commitB := git("rev-parse", "HEAD")
	treeB := git("rev-parse", "HEAD^{tree}")

	// Both arms at the same verified commit is a same-source control.
	verified, err := g4BuildIdentity(
		g4ArmSpec{Slot: "A", Bin: binA, SHA256: shaA, Source: src, Commit: commitB, Tree: treeB},
		g4ArmSpec{Slot: "B", Bin: binB, SHA256: shaB, Source: src, Commit: commitB[:12], Tree: treeB[:12]})
	if err != nil {
		t.Fatal(err)
	}
	if verified.Mode != "same_source_control" || verified.Attribution != "control" || !verified.ArmA.CommitVerified {
		t.Fatalf("same-source identity = %+v", verified)
	}
	if !strings.Contains(verified.Binding, "unbound") {
		t.Fatalf("binary/source binding is not marked unbound: %q", verified.Binding)
	}
	// Distinct trees/commits from two checkouts are the only measured mode.
	srcB := filepath.Join(dir, "src-b")
	if err := os.MkdirAll(filepath.Dir(srcB), 0o755); err != nil {
		t.Fatal(err)
	}
	clone := exec.Command("git", "clone", "-q", src, srcB)
	if out, err := clone.CombinedOutput(); err != nil {
		t.Fatalf("clone: %v\n%s", err, out)
	}
	git("checkout", "-q", commitA) // src now at the older commit, srcB stays at commitB
	measured, err := g4BuildIdentity(
		g4ArmSpec{Slot: "A", Bin: binA, SHA256: shaA, Source: src, Commit: commitA, Tree: treeA},
		g4ArmSpec{Slot: "B", Bin: binB, SHA256: shaB, Source: srcB, Commit: commitB, Tree: treeB})
	if err != nil {
		t.Fatal(err)
	}
	if measured.Mode != "distinct_measured" || measured.Attribution != "measured" {
		t.Fatalf("identity mode = %+v", measured)
	}
	// Same commit but different trees cannot happen in git; equal trees must
	// still be a control even if a caller declares different commits.
	sameTree, err := g4BuildIdentity(
		g4ArmSpec{Slot: "A", Bin: binA, SHA256: shaA, Source: src, Commit: commitA, Tree: treeA},
		g4ArmSpec{Slot: "B", Bin: binB, SHA256: shaB, Source: src, Commit: commitA, Tree: treeA})
	if err != nil {
		t.Fatal(err)
	}
	if sameTree.Mode != "same_source_control" {
		t.Fatalf("equal-tree identity = %+v", sameTree)
	}
	// A caller declaration of 529e8df without verified commit+tree is NOT a
	// known baseline.
	declaredOnly := g4ArmIdentity{DeclaredCommit: g4BaselinePrefix + "0000", DeclaredTree: "x"}
	if declaredOnly.g4KnownBaseline() {
		t.Fatal("declared-only commit was treated as a verified baseline")
	}
	// A declared commit that does not match the checkout is a preflight error.
	if _, err := g4BuildIdentity(
		g4ArmSpec{Slot: "A", Bin: binA, SHA256: shaA, Source: src, Commit: strings.Repeat("a", 40)},
		g4ArmSpec{Slot: "B", Bin: binB, SHA256: shaB}); err == nil {
		t.Fatal("declared commit/source mismatch was accepted")
	}
}

func TestG4ControlParityHelper(t *testing.T) {
	a := g4FakeArm("A", StatusPublished)
	b := g4FakeArm("B", StatusPublished)
	if reason := g4ParityReason(a, b); reason != "" {
		t.Fatalf("identical arms reported divergence: %s", reason)
	}
	b.HTTPRequests++
	if reason := g4ParityReason(a, b); !strings.Contains(reason, "http_requests") {
		t.Fatalf("divergence not detected: %q", reason)
	}
}

func g4ParityReason(a, b *g4Arm) string {
	if a == nil || b == nil {
		return "missing arm record"
	}
	var diffs []string
	add := func(name string, x, y int) {
		if x != y {
			diffs = append(diffs, fmt.Sprintf("%s %d→%d", name, x, y))
		}
	}
	add("exit_code", a.ExitCode, b.ExitCode)
	add("http_requests", a.HTTPRequests, b.HTTPRequests)
	add("wire_req_bytes", a.WireReqBytes, b.WireReqBytes)
	add("wire_resp_bytes", a.WireRespBytes, b.WireRespBytes)
	add("tool_result_bytes", a.ToolResultBytes, b.ToolResultBytes)
	add("sim_uncached_tokens", a.SimUncachedTokens, b.SimUncachedTokens)
	add("sim_output_tokens", a.SimOutputTokens, b.SimOutputTokens)
	add("epoch_resets", a.EpochResets, b.EpochResets)
	add("attempts", a.Attempts, b.Attempts)
	add("published", a.Published, b.Published)
	add("failed", a.Failed, b.Failed)
	if a.Status != b.Status {
		diffs = append(diffs, fmt.Sprintf("task_status %q→%q", a.Status, b.Status))
	}
	if a.ResultState != b.ResultState {
		diffs = append(diffs, fmt.Sprintf("result_state %q→%q", a.ResultState, b.ResultState))
	}
	if strings.Join(diffs, "; ") != "" {
		return "same-binary control diverged: " + strings.Join(diffs, "; ")
	}
	return ""
}
