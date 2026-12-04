package generate

// TestPhase2DualBinaryAB executes a real, unconfounded dual-binary A/B
// attribution suite over compiled rwiki binaries:
//
//   - Arm A: frozen Phase I baseline binary (RWIKI_AB_ARM_A_BIN, built from 529e8df)
//   - Arm B: Phase II candidate binary (RWIKI_AB_ARM_B_BIN)
//
// Both binaries run as real CLI subprocesses (`rwiki --json generate|update` and
// `rwiki --json verify --strict`) against identical git repositories, identical
// executor configs, and an identical wire-only deterministic mock OpenAI server.
// The mock never inspects which binary is running; every decision is a pure
// function of the actual HTTP messages received.
//
// Identity handling is deliberate:
//   - caller-declared SHA-256 digests are verified against the binaries;
//   - commit/tree are verified from isolated source checkouts when supplied;
//   - measured attribution requires verified SHA-256, commit, tree, and a clean
//     checkout for BOTH arms; otherwise the run is recorded as unverified and
//     no version-specific benefit is claimed;
//   - two paths that hash to the same executable (or two verified binaries from
//     the same commit) are a CONTROL: only correctness and replay parity are
//     asserted, never a benefit.
//
// Token counts from the local 64-token prefix-block KV simulator are strictly
// labeled `sim_64tok_*` and must never be conflated with live provider
// tokenization, KV cache behavior, or billing.
//
// Run it (offline; loopback mock only):
//
//	RWIKI_AB_ARM_A_BIN=/path/rwiki-529e8df \
//	RWIKI_AB_ARM_B_BIN=/path/rwiki-candidate \
//	RWIKI_AB_ARM_A_SHA256=<sha> RWIKI_AB_ARM_B_SHA256=<sha> \
//	RWIKI_AB_ARM_A_SOURCE=/src-529e8df RWIKI_AB_ARM_A_COMMIT=529e8df... RWIKI_AB_ARM_A_TREE=<tree> \
//	RWIKI_AB_ARM_B_SOURCE=/src-candidate RWIKI_AB_ARM_B_COMMIT=<commit> RWIKI_AB_ARM_B_TREE=<tree> \
//	RWIKI_AB_OUT_DIR=/tmp/ab \
//	  go test -count=1 -v ./internal/generate -run '^TestPhase2DualBinaryAB$'
//
// Optional: RWIKI_AB_ARM_{A,B}_ARCHIVE (frozen source archive; digest recorded
// as caller-side evidence, never used as identity proof).

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"
)

// ---- wire types ----

type g4WireMsg struct {
	Role       string `json:"role"`
	Content    string `json:"content"`
	ToolCallID string `json:"tool_call_id"`
	ToolCalls  []struct {
		ID       string `json:"id"`
		Function struct {
			Name string `json:"name"`
		} `json:"function"`
	} `json:"tool_calls"`
}

type g4WireReq struct {
	Messages []g4WireMsg `json:"messages"`
}

// ---- harness configuration ----

type g4HarnessConfig struct {
	BinA, BinB string
	SpecA      g4ArmSpec
	SpecB      g4ArmSpec
	Identity   g4Identity
	Preflight  string
	OutDir     string
}

func g4Env(key string) string { return strings.TrimSpace(os.Getenv(key)) }

func g4HarnessFromEnv() (g4HarnessConfig, bool) {
	h := g4HarnessConfig{BinA: g4Env("RWIKI_AB_ARM_A_BIN"), BinB: g4Env("RWIKI_AB_ARM_B_BIN"), OutDir: g4Env("RWIKI_AB_OUT_DIR")}
	if h.BinA == "" || h.BinB == "" {
		return h, false
	}
	h.SpecA = g4ArmSpec{Slot: "A", Bin: h.BinA, SHA256: g4Env("RWIKI_AB_ARM_A_SHA256"),
		Commit: g4Env("RWIKI_AB_ARM_A_COMMIT"), Tree: g4Env("RWIKI_AB_ARM_A_TREE"),
		Source: g4Env("RWIKI_AB_ARM_A_SOURCE"), Archive: g4Env("RWIKI_AB_ARM_A_ARCHIVE")}
	h.SpecB = g4ArmSpec{Slot: "B", Bin: h.BinB, SHA256: g4Env("RWIKI_AB_ARM_B_SHA256"),
		Commit: g4Env("RWIKI_AB_ARM_B_COMMIT"), Tree: g4Env("RWIKI_AB_ARM_B_TREE"),
		Source: g4Env("RWIKI_AB_ARM_B_SOURCE"), Archive: g4Env("RWIKI_AB_ARM_B_ARCHIVE")}
	id, err := g4BuildIdentity(h.SpecA, h.SpecB)
	h.Identity = id
	if err != nil {
		h.Preflight = err.Error()
	}
	return h, true
}

// ---- simulator ----

// g4Sim is a deterministic 64-token (256-byte) prefix-block KV simulator. Every
// field it produces is a simulation, never a provider measurement.
type g4Sim struct {
	mu              sync.Mutex
	cachedBlocks    map[string]bool
	seenToolCallIDs map[string]bool
	requests        int
	wireReqBytes    int
	wireRespBytes   int
	toolResultBytes int
	inputTokens     int
	cachedTokens    int
	outputTokens    int
	hotInput        int
	hotCached       int
	seenFirstCold   bool
	lastRaw         []byte
	lastParsed      g4WireReq
}

func g4NewSim() *g4Sim {
	return &g4Sim{cachedBlocks: map[string]bool{}, seenToolCallIDs: map[string]bool{}}
}

// prompt accounts one incoming request's simulated prompt/cached tokens. It
// mutates simulator state exactly once per request.
func (s *g4Sim) prompt(rawReq []byte) (int, int) {
	s.mu.Lock()
	defer s.mu.Unlock()
	const blockBytes = 256 // 64 simulated tokens * 4 bytes/token (NOT a real tokenizer)
	nBlocks := len(rawReq) / blockBytes
	promptTok := (len(rawReq) + 3) / 4
	var prefixKey strings.Builder
	hitBlocks := 0
	for b := range nBlocks {
		prefixKey.Write(rawReq[b*blockBytes : (b+1)*blockBytes])
		k := prefixKey.String()
		if s.cachedBlocks[k] && hitBlocks == b {
			hitBlocks++
		}
		s.cachedBlocks[k] = true
	}
	cachedTok := hitBlocks * 64
	if cachedTok > promptTok {
		cachedTok = promptTok
	}
	s.inputTokens += promptTok
	s.cachedTokens += cachedTok
	if s.seenFirstCold {
		s.hotInput += promptTok
		s.hotCached += cachedTok
	} else {
		s.seenFirstCold = true
	}
	return promptTok, cachedTok
}

// response accounts one response exactly once, using the bytes actually
// written to the wire.
func (s *g4Sim) response(rawReq []byte, parsed g4WireReq, respBytes []byte, outTokens int) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.requests++
	s.wireReqBytes += len(rawReq)
	s.wireRespBytes += len(respBytes)
	s.outputTokens += outTokens
	for _, m := range parsed.Messages {
		if m.Role == "tool" && m.ToolCallID != "" && !s.seenToolCallIDs[m.ToolCallID] {
			s.seenToolCallIDs[m.ToolCallID] = true
			s.toolResultBytes += len(m.Content)
		}
	}
}

func (s *g4Sim) record(rawReq []byte, parsed g4WireReq) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.lastRaw = append([]byte(nil), rawReq...)
	s.lastParsed = parsed
}

func (s *g4Sim) snapshot() (reqs, reqBytes, respBytes, toolBytes, input, cached, output, hotIn, hotCached, lastLen int, last []byte, parsed g4WireReq) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.requests, s.wireReqBytes, s.wireRespBytes, s.toolResultBytes, s.inputTokens, s.cachedTokens,
		s.outputTokens, s.hotInput, s.hotCached, len(s.lastRaw), append([]byte(nil), s.lastRaw...), s.lastParsed
}

// ---- CLI + repo helpers ----

type g4CLIResult struct {
	Code      int
	Stdout    string
	Stderr    string
	LaunchErr error
	Signal    string
}

func g4RunCLI(bin, dir, home, stdin string, args ...string) g4CLIResult {
	cmd := exec.Command(bin, args...)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(),
		"RWIKI_HOME="+home,
		"HOME="+home,
		"XDG_CONFIG_HOME="+filepath.Join(home, "xdg"),
	)
	if stdin != "" {
		cmd.Stdin = strings.NewReader(stdin)
	}
	var outBuf, errBuf strings.Builder
	cmd.Stdout = &outBuf
	cmd.Stderr = &errBuf
	res := g4CLIResult{}
	err := cmd.Run()
	res.Stdout, res.Stderr = outBuf.String(), errBuf.String()
	if err == nil {
		return res
	}
	if ee, ok := err.(*exec.ExitError); ok {
		res.Code = ee.ExitCode()
		if strings.Contains(ee.Error(), "signal:") {
			res.Signal = ee.Error()
		}
		return res
	}
	res.Code = -1
	res.LaunchErr = err
	return res
}

func g4Git(dir string, args ...string) error {
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(),
		"GIT_AUTHOR_NAME=ABTest",
		"GIT_AUTHOR_EMAIL=ab@example.com",
		"GIT_COMMITTER_NAME=ABTest",
		"GIT_COMMITTER_EMAIL=ab@example.com",
	)
	out, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("git %v failed: %v\n%s", args, err, out)
	}
	return nil
}

func g4GoFilePad(pkg string, lines int, tail string) string {
	var b strings.Builder
	fmt.Fprintf(&b, "package %s\n\n", pkg)
	used := 2
	tailLines := strings.Count(tail, "\n")
	for i := 1; used+tailLines < lines; i++ {
		fmt.Fprintf(&b, "// Deterministic padding line %04d for package %s.\n", i, pkg)
		used++
	}
	b.WriteString(tail)
	return b.String()
}

func g4InitRepo(t *testing.T, bin, home string, files map[string]string) (string, error) {
	t.Helper()
	dir := t.TempDir()
	for rel, content := range files {
		full := filepath.Join(dir, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			return "", err
		}
		if err := os.WriteFile(full, []byte(content), 0o644); err != nil {
			return "", err
		}
	}
	for _, step := range [][]string{{"init", "-q"}, {"add", "."}, {"commit", "-q", "-m", "initial"}} {
		if err := g4Git(dir, step...); err != nil {
			return "", err
		}
	}
	res := g4RunCLI(bin, dir, home, "", "--json", "init")
	if res.LaunchErr != nil {
		return "", fmt.Errorf("rwiki init subprocess: %w", res.LaunchErr)
	}
	if res.Code != 0 {
		return "", fmt.Errorf("rwiki init exit %d: out=%s err=%s", res.Code, res.Stdout, res.Stderr)
	}
	if err := g4Git(dir, "add", ".rwiki"); err != nil {
		return "", err
	}
	if err := g4Git(dir, "commit", "-q", "-m", "init rwiki"); err != nil {
		return "", err
	}
	return dir, nil
}

func g4Seed(t *testing.T, bin, home, repo, entry string) error {
	t.Helper()
	res := g4RunCLI(bin, repo, home, entry, "--json", "submit", "--by", "agent:ab-seed", "-")
	if res.LaunchErr != nil {
		return fmt.Errorf("seed submit subprocess: %w", res.LaunchErr)
	}
	if res.Code != 0 {
		return fmt.Errorf("seed submit exit %d: out=%s err=%s", res.Code, res.Stdout, res.Stderr)
	}
	if err := g4Git(repo, "add", ".rwiki"); err != nil {
		return err
	}
	return g4Git(repo, "commit", "-q", "-m", "seed knowledge")
}

func g4WriteConfig(home, baseURL string, contextTokens int) error {
	var cfg strings.Builder
	cfg.WriteString("version: 1\ndefault_executor: fixture\nexecutors:\n  fixture:\n    type: api\n")
	fmt.Fprintf(&cfg, "    base_url: %s\n", baseURL)
	cfg.WriteString("    model: offline-ab-fixture\n    protocol: openai-chat\n")
	if contextTokens > 0 {
		fmt.Fprintf(&cfg, "    context_tokens: %d\n", contextTokens)
	}
	return os.WriteFile(filepath.Join(home, "config.yaml"), []byte(cfg.String()), 0o600)
}

// ---- visibility parsing over the actual wire ----

// g4ReadPath returns the file path a read_file tool result belongs to, or "".
func g4ReadPath(content string) string {
	for _, marker := range []string{" (lines ", " (showing unread lines "} {
		if i := strings.Index(content, marker); i >= 0 {
			p := content[:i]
			if p == "" || strings.ContainsAny(p, "\n[") {
				return ""
			}
			return p
		}
	}
	return ""
}

// g4DeliveredRanges parses the numbered lines actually present in a tool
// result. A reminder ("[already read ...]") carries no numbered lines and
// therefore grants nothing.
func g4DeliveredRanges(content string) []g4Range {
	var out []g4Range
	for i, line := range strings.Split(content, "\n") {
		if i == 0 || line == "..." {
			continue
		}
		num, _, ok := strings.Cut(line, "\t")
		if !ok || num == "" {
			continue
		}
		n, err := strconv.Atoi(num)
		if err != nil || n <= 0 {
			continue
		}
		if len(out) > 0 && out[len(out)-1].To+1 == n {
			out[len(out)-1].To = n
			continue
		}
		out = append(out, g4Range{From: n, To: n})
	}
	return out
}

func g4MergeRanges(in []g4Range) []g4Range {
	if len(in) == 0 {
		return nil
	}
	sortRanges := append([]g4Range(nil), in...)
	for i := 1; i < len(sortRanges); i++ {
		for j := i; j > 0 && sortRanges[j].From < sortRanges[j-1].From; j-- {
			sortRanges[j], sortRanges[j-1] = sortRanges[j-1], sortRanges[j]
		}
	}
	out := []g4Range{sortRanges[0]}
	for _, r := range sortRanges[1:] {
		last := &out[len(out)-1]
		if r.From <= last.To+1 {
			if r.To > last.To {
				last.To = r.To
			}
			continue
		}
		out = append(out, r)
	}
	return out
}

// g4RequestRanges returns the complete-line read_file coverage for path in one
// request transcript.
func g4RequestRanges(req g4WireReq, path string) []g4Range {
	names := map[string]string{}
	for _, m := range req.Messages {
		for _, tc := range m.ToolCalls {
			names[tc.ID] = tc.Function.Name
		}
	}
	var out []g4Range
	for _, m := range req.Messages {
		if m.Role != "tool" {
			continue
		}
		if name, ok := names[m.ToolCallID]; ok && name != "read_file" {
			continue
		}
		if g4ReadPath(m.Content) != path {
			continue
		}
		out = append(out, g4DeliveredRanges(m.Content)...)
	}
	return g4MergeRanges(out)
}

// ---- case specification ----

type g4Span struct {
	Path     string
	From, To int
}

type g4Policy func(turn int, req g4WireReq, repoDir string) (text string, toolCalls []map[string]any)

type g4CaseSpec struct {
	scenarioID, scenarioName, scenarioMechanism, scenarioNote string
	id, name, note                                            string
	contextTokens                                             int
	setup                                                     func(t *testing.T, bin, home string) (string, []string, error)
	policy                                                    g4Policy
	spans                                                     []g4Span
	checks                                                    func(*g4Case, g4Identity)
}

func g4CallRead(id, path string, start, end int) map[string]any {
	args, _ := json.Marshal(map[string]any{"path": path, "start_line": start, "end_line": end})
	return map[string]any{
		"id":   id,
		"type": "function",
		"function": map[string]any{
			"name":      "read_file",
			"arguments": string(args),
		},
	}
}

func g4AllUserText(req g4WireReq) string {
	var b strings.Builder
	for _, m := range req.Messages {
		if m.Role == "user" {
			b.WriteString(m.Content)
			b.WriteByte('\n')
		}
	}
	return b.String()
}

func g4LastUserText(req g4WireReq) string {
	for i := len(req.Messages) - 1; i >= 0; i-- {
		if req.Messages[i].Role == "user" {
			return req.Messages[i].Content
		}
	}
	return ""
}

func g4MissingSpans(req g4WireReq, spans []g4Span) []g4Span {
	var missing []g4Span
	for _, sp := range spans {
		if !g4Covers(g4RequestRanges(req, sp.Path), sp.From, sp.To) {
			missing = append(missing, sp)
		}
	}
	return missing
}

var (
	g4TargetSpanRe = regexp.MustCompile(`func TargetExport \((\d+)-(\d+)\)`)
	g4ExportSpanRe = regexp.MustCompile(`func Export \((\d+)-(\d+)\)`)
	g4DigestRe     = regexp.MustCompile(`base_digest:\s*([0-9a-f]+)`)
)

// ---- check helpers ----

func g4ArmOf(c *g4Case, name string) *g4Arm {
	if name == "A" {
		return c.ArmA
	}
	return c.ArmB
}

func g4ArmDetail(arm *g4Arm) string {
	if arm == nil {
		return ""
	}
	var parts []string
	if arm.Stopped != "" {
		parts = append(parts, "stopped="+arm.Stopped)
	}
	if arm.TaskError != "" {
		parts = append(parts, "error="+arm.TaskError)
	}
	for _, is := range arm.TaskIssues {
		parts = append(parts, is.String())
	}
	if len(parts) == 0 {
		return ""
	}
	return "; " + strings.Join(parts, "; ")
}

func g4PublishedViolation(arm *g4Arm) string {
	if arm == nil {
		return "no arm record"
	}
	if arm.LaunchError != "" {
		return "subprocess/setup failure: " + arm.LaunchError
	}
	if arm.Signal != "" {
		return "subprocess terminated by " + arm.Signal
	}
	if arm.ResultState != "ok" {
		return "generate result " + arm.ResultState + ": " + arm.DecodeError
	}
	if arm.Status != StatusPublished {
		return "task status=" + arm.Status + g4ArmDetail(arm)
	}
	if arm.ExitCode != 0 {
		return fmt.Sprintf("exit=%d while reporting published", arm.ExitCode)
	}
	if !arm.Persisted {
		return "reported published but no knowledge entry was persisted at " + arm.PersistedPath
	}
	return ""
}

func g4VerifyViolation(arm *g4Arm) string {
	if arm == nil {
		return "no arm record"
	}
	v := arm.Verify
	if v.State != "ok" {
		return "verify result " + v.State + ": " + v.DecodeError
	}
	if v.ExitCode != 0 {
		return fmt.Sprintf("verify --strict exit=%d (errors=%d, counts.stale=%d)", v.ExitCode, v.Errors, v.CountsStale)
	}
	if v.Errors != 0 || v.Warnings != 0 || v.CountsStale != 0 {
		return fmt.Sprintf("verify --strict errors=%d warnings=%d counts.stale=%d", v.Errors, v.Warnings, v.CountsStale)
	}
	if v.Checked != 1 || v.TotalEntries != 1 || v.FreshEntries != 1 || v.UnknownEntries != 0 || v.StaleEntries != 0 {
		return fmt.Sprintf("verify --strict checked=%d total=%d fresh=%d unknown=%d stale=%d; want exactly one persisted fresh planned entry",
			v.Checked, v.TotalEntries, v.FreshEntries, v.UnknownEntries, v.StaleEntries)
	}
	return ""
}

func g4CheckRequirePublished(c *g4Case, armName string) {
	g4CheckAdd(c, g4KindCorrect, "arm "+armName+" publishes the planned entry", armName, g4PublishedViolation(g4ArmOf(c, armName)), false)
}

func g4CheckRequireCleanVerify(c *g4Case, armName string) {
	g4CheckAdd(c, g4KindCorrect, "arm "+armName+" verify --strict is clean", armName, g4VerifyViolation(g4ArmOf(c, armName)), false)
}

// g4BenefitBool records a version-specific expectation. In a control run it is
// not evaluated at all (a control cannot demonstrate a version benefit); with
// unverified identity it is recorded as unmeasured, never as a pass.
func g4BenefitBool(c *g4Case, id g4Identity, name string, ok bool, detail string) {
	violated := ""
	if !ok {
		violated = detail
	}
	switch {
	case id.Mode == "distinct_measured":
		g4CheckAdd(c, g4KindBenefit, name, "B", violated, false)
	case id.Attribution == "control":
		// Control: correctness plus parity only.
	default:
		reason := "arm identity unverified: version-specific benefit is not measurable"
		if violated != "" {
			reason += "; observed: " + violated
		}
		g4Unmeasured(c, g4KindBenefit, name, "B", reason)
	}
}

func g4CheckRecord(c *g4Case, kind, name, arm, violated, note string, historical bool) {
	ck := g4Check{Kind: kind, Name: name, Arm: arm, Verdict: g4CheckPass, Reason: note}
	if violated != "" {
		ck.Verdict = g4CheckFail
		if historical {
			ck.Verdict = g4CheckHistorical
		}
		ck.Reason = violated
	}
	c.Checks = append(c.Checks, ck)
}

func g4HasIssue(arm *g4Arm, code string) bool {
	if arm == nil {
		return false
	}
	for _, is := range arm.TaskIssues {
		if is.Code == code {
			return true
		}
	}
	return false
}

// ---- scenarios ----

func g4Scenarios() []g4CaseSpec {
	const (
		s01 = "S01"
		s02 = "S02"
		s03 = "S03"
		s04 = "S04"
		s05 = "S05"
		s06 = "S06"
		s07 = "S07"
		s08 = "S08"
		s09 = "S09"
		s10 = "S10"
		s11 = "S11"
		s12 = "S12"
	)
	type meta struct{ title, mechanism, note string }
	metas := map[string]meta{
		s01: {"Disjoint small reads (overhead control)", "Overhead control (<=400 lines, no overlap)", "Control: small files (<=400 lines) with disjoint reads; measures honest baseline parity/overhead."},
		s02: {"Partial overlap reads", "Interval gap-only read deduplication", "Arm B returns only unseen gap 201-360 instead of re-sending lines 100-200."},
		s03: {"Exact repeat reads", "Exact repeat dedup parity vs 529e8df", "Parity check: both arms deduplicate identical repeats without regression."},
		s04: {"Large >400-line file paging vs outline", "Stdlib go/parser ReadHints outline", "Wire-only policy reads the outlined symbol range directly when present, otherwise pages 1-400 then 401-520."},
		s05: {"File version change invalidation", "Hash-keyed cache invalidation & version binding", "Correctness control: mid-task file edit invalidates dedup cache and publishes against the new version."},
		s06: {"Same-batch parallel overlapping reads", "Parallel batch isolation (Contract 5 / per-call binding)", "Same-batch parallel calls stay isolated under Contract 5 and per-call version binding."},
		s07: {"Small incremental update (4-file module, 1 symbol changed)", "Changed-symbol UpdateHints + carried unchanged-prose evidence", "Wire-only policy follows Changed source ranges and keeps title/summary verbatim; the new SkipPrune prose is asserted."},
		s08: {"Valid unchanged-prose carried inheritance", "Unchanged-prose carried evidence (identical script on both arms)", "Identical script on both arms: Arm A rejects Attempt 1 (source_unread on stable.go -> Repair), Arm B publishes on Attempt 1 (0 Repairs). Title and summary stay verbatim so the scenario isolates carried body evidence."},
		s09: {"Rewritten-prose rejection (C-02 security control)", "Workpack B1 block-equality security gate (must reject on BOTH arms)", "Security control (C-02): rewritten prose reusing an unchanged citation MUST be rejected on Attempt 1 in BOTH arms."},
		s10: {"Targeted section repair", "Digest-bound section patch repair (output token/byte reduction)", "Arm B replies with a compact digest-bound patch for Details only; Arm A re-emits all 4 sections."},
		s11: {"Full repair fallback (non-localizable front-matter error)", "Safe full-entry repair fallback", "Control: structural front-matter errors fall back cleanly to full-entry repair in both arms."},
		s12: {"Long-task Context Epoch Reset", "Non-synthetic legal Epoch Reset under tight context budget", "Tight 4700-token context budget forces real Epoch Resets. S12a cites evidence evicted before the reply (must be rejected, no persistence); S12b re-reads the evicted spans (supplemented delivery) and publishes."},
	}
	return []g4CaseSpec{
		// S01
		g4CaseSpec{scenarioID: s01, scenarioName: metas[s01].title, scenarioMechanism: metas[s01].mechanism, scenarioNote: metas[s01].note,
			id: s01, name: "Disjoint small reads (overhead control)", note: metas[s01].note}.withSetup(
			func(t *testing.T, bin, home string) (string, []string, error) {
				dir, err := g4InitRepo(t, bin, home, map[string]string{
					"go.mod":               "module example.com/s01\n\ngo 1.22\n",
					"internal/mod/a.go":    g4GoFilePad("mod", 80, "func A() int { return 1 }\n"),
					"internal/mod/b.go":    g4GoFilePad("mod", 80, "func B() int { return 2 }\n"),
					"internal/mod/c.go":    g4GoFilePad("mod", 80, "func C() int { return 3 }\n"),
					"internal/mod/misc.go": g4GoFilePad("mod", 260, "func Misc() {}\n"),
					"internal/sib/s.go":    g4GoFilePad("sib", 260, "func S() {}\n"),
				})
				return dir, []string{"--json", "generate", "--only", "modules/mod", "--concurrency", "1"}, err
			}, func(turn int, req g4WireReq, repoDir string) (string, []map[string]any) {
				if turn == 1 {
					return "", []map[string]any{
						g4CallRead("c1", "internal/mod/a.go", 1, 80),
						g4CallRead("c2", "internal/mod/b.go", 1, 80),
						g4CallRead("c3", "internal/mod/c.go", 1, 80),
					}
				}
				return g4Entry("Disjoint small files.", "## Components\n\nFunctions live in `internal/mod/a.go:79-80`, `internal/mod/b.go:79-80`, and `internal/mod/c.go:79-80`.\n"), nil
			}, func(c *g4Case, id g4Identity) {
				g4CheckRequirePublished(c, "A")
				g4CheckRequirePublished(c, "B")
				g4CheckRequireCleanVerify(c, "A")
				g4CheckRequireCleanVerify(c, "B")
			}),
		// S02
		g4CaseSpec{scenarioID: s02, scenarioName: metas[s02].title, scenarioMechanism: metas[s02].mechanism, scenarioNote: metas[s02].note,
			id: s02, name: "Partial overlap reads", note: metas[s02].note}.withSetup(
			func(t *testing.T, bin, home string) (string, []string, error) {
				dir, err := g4InitRepo(t, bin, home, map[string]string{
					"go.mod":                  "module example.com/s02\n\ngo 1.22\n",
					"internal/mod/overlap.go": g4GoFilePad("mod", 360, "func Tail() int { return 360 }\n"),
					"internal/mod/misc.go":    g4GoFilePad("mod", 140, "func Misc() {}\n"),
					"internal/sib/s.go":       g4GoFilePad("sib", 260, "func S() {}\n"),
				})
				return dir, []string{"--json", "generate", "--only", "modules/mod", "--concurrency", "1"}, err
			}, func(turn int, req g4WireReq, repoDir string) (string, []map[string]any) {
				switch turn {
				case 1:
					return "", []map[string]any{g4CallRead("c1", "internal/mod/overlap.go", 1, 200)}
				case 2:
					return "", []map[string]any{g4CallRead("c2", "internal/mod/overlap.go", 100, 360)}
				default:
					return g4Entry("Partial overlap reads.", "## Overlap\n\nHeader `internal/mod/overlap.go:1-5` and tail `internal/mod/overlap.go:359-360`.\n"), nil
				}
			}, func(c *g4Case, id g4Identity) {
				g4CheckRequirePublished(c, "A")
				g4CheckRequirePublished(c, "B")
				g4CheckRequireCleanVerify(c, "A")
				g4CheckRequireCleanVerify(c, "B")
				ok := c.ArmA != nil && c.ArmB != nil && c.ArmB.ToolResultBytes < c.ArmA.ToolResultBytes
				g4BenefitBool(c, id, "gap-only delivery reduces tool result bytes", ok,
					fmt.Sprintf("B tool result bytes %d not lower than A %d", g4IntOf(c.ArmB, func(a *g4Arm) int { return a.ToolResultBytes }), g4IntOf(c.ArmA, func(a *g4Arm) int { return a.ToolResultBytes })))
			}),
		// S03
		g4CaseSpec{scenarioID: s03, scenarioName: metas[s03].title, scenarioMechanism: metas[s03].mechanism, scenarioNote: metas[s03].note,
			id: s03, name: "Exact repeat reads", note: metas[s03].note}.withSetup(
			func(t *testing.T, bin, home string) (string, []string, error) {
				dir, err := g4InitRepo(t, bin, home, map[string]string{
					"go.mod":               "module example.com/s03\n\ngo 1.22\n",
					"internal/mod/rep.go":  g4GoFilePad("mod", 120, "func Repeat() int { return 1 }\n"),
					"internal/mod/misc.go": g4GoFilePad("mod", 320, "func Misc() {}\n"),
					"internal/sib/s.go":    g4GoFilePad("sib", 260, "func S() {}\n"),
				})
				return dir, []string{"--json", "generate", "--only", "modules/mod", "--concurrency", "1"}, err
			}, func(turn int, req g4WireReq, repoDir string) (string, []map[string]any) {
				switch turn {
				case 1:
					return "", []map[string]any{g4CallRead("c1", "internal/mod/rep.go", 1, 120)}
				case 2:
					return "", []map[string]any{g4CallRead("c2", "internal/mod/rep.go", 1, 120)}
				default:
					return g4Entry("Exact repeat reads.", "## Repeat\n\nSee `internal/mod/rep.go:119-120`.\n"), nil
				}
			}, func(c *g4Case, id g4Identity) {
				g4CheckRequirePublished(c, "A")
				g4CheckRequirePublished(c, "B")
				g4CheckRequireCleanVerify(c, "A")
				g4CheckRequireCleanVerify(c, "B")
			}),
		// S04
		g4CaseSpec{scenarioID: s04, scenarioName: metas[s04].title, scenarioMechanism: metas[s04].mechanism, scenarioNote: metas[s04].note,
			id: s04, name: "Large >400-line file paging vs outline", note: metas[s04].note}.withSetup(
			func(t *testing.T, bin, home string) (string, []string, error) {
				dir, err := g4InitRepo(t, bin, home, map[string]string{
					"go.mod":                "module example.com/s04\n\ngo 1.22\n",
					"internal/mod/large.go": g4GoFilePad("mod", 520, "func TargetExport() int {\n\treturn 520\n}\n"),
					"internal/sib/s.go":     g4GoFilePad("sib", 20, "func S() {}\n"),
				})
				return dir, []string{"--json", "generate", "--only", "modules/mod", "--concurrency", "1"}, err
			}, func(turn int, req g4WireReq, repoDir string) (string, []map[string]any) {
				prompt := g4AllUserText(req)
				if g4TargetSpanRe.MatchString(prompt) {
					if turn == 1 {
						return "", []map[string]any{g4CallRead("c1", "internal/mod/large.go", 515, 520)}
					}
					return g4Entry("Large file targeted via outline.", "## Export\n\n`TargetExport` lives in `internal/mod/large.go:518-520`.\n"), nil
				}
				switch turn {
				case 1:
					return "", []map[string]any{g4CallRead("c1", "internal/mod/large.go", 1, 400)}
				case 2:
					return "", []map[string]any{g4CallRead("c2", "internal/mod/large.go", 401, 520)}
				default:
					return g4Entry("Large file paged sequentially.", "## Export\n\n`TargetExport` lives in `internal/mod/large.go:518-520`.\n"), nil
				}
			}, func(c *g4Case, id g4Identity) {
				g4CheckRequirePublished(c, "A")
				g4CheckRequirePublished(c, "B")
				g4CheckRequireCleanVerify(c, "A")
				g4CheckRequireCleanVerify(c, "B")
				ok := c.ArmA != nil && c.ArmB != nil && c.ArmB.HTTPRequests < c.ArmA.HTTPRequests
				g4BenefitBool(c, id, "outline reduces HTTP requests", ok,
					fmt.Sprintf("B HTTP requests %d not lower than A %d", g4IntOf(c.ArmB, func(a *g4Arm) int { return a.HTTPRequests }), g4IntOf(c.ArmA, func(a *g4Arm) int { return a.HTTPRequests })))
			}),
		// S05
		g4CaseSpec{scenarioID: s05, scenarioName: metas[s05].title, scenarioMechanism: metas[s05].mechanism, scenarioNote: metas[s05].note,
			id: s05, name: "File version change invalidation", note: metas[s05].note}.withSetup(
			func(t *testing.T, bin, home string) (string, []string, error) {
				dir, err := g4InitRepo(t, bin, home, map[string]string{
					"go.mod":               "module example.com/s05\n\ngo 1.22\n",
					"internal/mod/mut.go":  g4GoFilePad("mod", 80, "func Version() int { return 1 }\n"),
					"internal/mod/misc.go": g4GoFilePad("mod", 340, "func Misc() {}\n"),
					"internal/sib/s.go":    g4GoFilePad("sib", 260, "func S() {}\n"),
				})
				return dir, []string{"--json", "generate", "--only", "modules/mod", "--concurrency", "1"}, err
			}, func(turn int, req g4WireReq, repoDir string) (string, []map[string]any) {
				switch turn {
				case 1:
					return "", []map[string]any{g4CallRead("c1", "internal/mod/mut.go", 1, 80)}
				case 2:
					_ = os.WriteFile(filepath.Join(repoDir, "internal/mod/mut.go"),
						[]byte(g4GoFilePad("mod", 80, "func Version() int { return 2 }\n")), 0o644)
					return "", []map[string]any{g4CallRead("c2", "internal/mod/mut.go", 1, 80)}
				default:
					return g4Entry("Tracks version change.", "## Version\n\n`Version` returns 2 in `internal/mod/mut.go:79-80`.\n"), nil
				}
			}, func(c *g4Case, id g4Identity) {
				g4CheckRequirePublished(c, "A")
				g4CheckRequirePublished(c, "B")
				g4CheckRequireCleanVerify(c, "A")
				g4CheckRequireCleanVerify(c, "B")
			}),
		// S06
		g4CaseSpec{scenarioID: s06, scenarioName: metas[s06].title, scenarioMechanism: metas[s06].mechanism, scenarioNote: metas[s06].note,
			id: s06, name: "Same-batch parallel overlapping reads", note: metas[s06].note}.withSetup(
			func(t *testing.T, bin, home string) (string, []string, error) {
				dir, err := g4InitRepo(t, bin, home, map[string]string{
					"go.mod":                "module example.com/s06\n\ngo 1.22\n",
					"internal/mod/batch.go": g4GoFilePad("mod", 300, "func BatchTail() int { return 300 }\n"),
					"internal/mod/misc.go":  g4GoFilePad("mod", 160, "func Misc() {}\n"),
					"internal/sib/s.go":     g4GoFilePad("sib", 260, "func S() {}\n"),
				})
				return dir, []string{"--json", "generate", "--only", "modules/mod", "--concurrency", "1"}, err
			}, func(turn int, req g4WireReq, repoDir string) (string, []map[string]any) {
				if turn == 1 {
					return "", []map[string]any{
						g4CallRead("c1", "internal/mod/batch.go", 1, 160),
						g4CallRead("c2", "internal/mod/batch.go", 100, 300),
					}
				}
				return g4Entry("Parallel batch reads.", "## Batch\n\nTop `internal/mod/batch.go:1-5` and tail `internal/mod/batch.go:299-300`.\n"), nil
			}, func(c *g4Case, id g4Identity) {
				g4CheckRequirePublished(c, "A")
				g4CheckRequirePublished(c, "B")
				g4CheckRequireCleanVerify(c, "A")
				g4CheckRequireCleanVerify(c, "B")
			}),
		// S07
		g4CaseSpec{scenarioID: s07, scenarioName: metas[s07].title, scenarioMechanism: metas[s07].mechanism, scenarioNote: metas[s07].note,
			id: s07, name: "Small incremental update (4-file module, 1 symbol changed)", note: metas[s07].note}.withSetup(
			func(t *testing.T, bin, home string) (string, []string, error) {
				bigOrig := g4GoFilePad("mod", 490, "type Options struct {\n\tOutDir string\n}\n\nfunc Export(o Options) error {\n\treturn nil\n}\n")
				dir, err := g4InitRepo(t, bin, home, map[string]string{
					"go.mod":              "module example.com/s07\n\ngo 1.22\n",
					"internal/mod/big.go": bigOrig,
					"internal/mod/r1.go":  g4GoFilePad("mod", 90, "func R1() bool { return true }\n"),
					"internal/mod/r2.go":  g4GoFilePad("mod", 90, "func R2() bool { return true }\n"),
					"internal/mod/r3.go":  g4GoFilePad("mod", 90, "func R3() bool { return true }\n"),
					"internal/sib/s.go":   g4GoFilePad("sib", 20, "func S() {}\n"),
				})
				if err != nil {
					return "", nil, err
				}
				seed := "---\nid: modules/mod\nkind: module\ntitle: internal/mod\nsummary: Module with export and three helpers.\nscope:\n  - internal/mod/\nbasis: source\n---\n\n" +
					"## Export\n\n`Export` runs with `Options` in `internal/mod/big.go:484-490`.\n\n" +
					"## R1\n\nHelper `R1` returns true in `internal/mod/r1.go:89-90`.\n\n" +
					"## R2\n\nHelper `R2` returns true in `internal/mod/r2.go:89-90`.\n\n" +
					"## R3\n\nHelper `R3` returns true in `internal/mod/r3.go:89-90`.\n"
				if err := g4Seed(t, bin, home, dir, seed); err != nil {
					return "", nil, err
				}
				bigNew := strings.Replace(bigOrig, "\tOutDir string\n}", "\tOutDir    string\n\tSkipPrune bool\n}", 1)
				if err := os.WriteFile(filepath.Join(dir, "internal/mod/big.go"), []byte(bigNew), 0o644); err != nil {
					return "", nil, err
				}
				if err := g4Git(dir, "add", "internal/mod/big.go"); err != nil {
					return "", nil, err
				}
				if err := g4Git(dir, "commit", "-q", "-m", "add SkipPrune"); err != nil {
					return "", nil, err
				}
				return dir, []string{"--json", "update", "--only", "modules/mod", "--concurrency", "1"}, nil
			}, func(turn int, req g4WireReq, repoDir string) (string, []map[string]any) {
				prompt := g4AllUserText(req)
				hasUpdateHints := strings.Contains(prompt, "Changed source ranges") && strings.Contains(prompt, "keep unchanged paragraphs") &&
					(g4ExportSpanRe.MatchString(prompt) || strings.Contains(prompt, "type Options ("))
				updatedEntry := g4Entry("Module with export and three helpers.",
					"## Export\n\n`Export` runs with `Options` (including `SkipPrune`) in `internal/mod/big.go:484-491`.\n\n"+
						"## R1\n\nHelper `R1` returns true in `internal/mod/r1.go:89-90`.\n\n"+
						"## R2\n\nHelper `R2` returns true in `internal/mod/r2.go:89-90`.\n\n"+
						"## R3\n\nHelper `R3` returns true in `internal/mod/r3.go:89-90`.\n")
				if hasUpdateHints {
					if turn == 1 {
						return "", []map[string]any{g4CallRead("u1", "internal/mod/big.go", 480, 495)}
					}
					return updatedEntry, nil
				}
				switch turn {
				case 1:
					return "", []map[string]any{
						g4CallRead("u1", "internal/mod/big.go", 1, 400),
						g4CallRead("u2", "internal/mod/r1.go", 1, 90),
						g4CallRead("u3", "internal/mod/r2.go", 1, 90),
						g4CallRead("u4", "internal/mod/r3.go", 1, 90),
					}
				case 2:
					return "", []map[string]any{g4CallRead("u5", "internal/mod/big.go", 401, 495)}
				default:
					return updatedEntry, nil
				}
			}, func(c *g4Case, id g4Identity) {
				g4CheckRequirePublished(c, "A")
				g4CheckRequirePublished(c, "B")
				g4CheckRequireCleanVerify(c, "A")
				g4CheckRequireCleanVerify(c, "B")
				ok := c.ArmA != nil && c.ArmB != nil && c.ArmB.HTTPRequests < c.ArmA.HTTPRequests
				g4BenefitBool(c, id, "changed-symbol hints reduce HTTP requests", ok,
					fmt.Sprintf("B HTTP requests %d not lower than A %d", g4IntOf(c.ArmB, func(a *g4Arm) int { return a.HTTPRequests }), g4IntOf(c.ArmA, func(a *g4Arm) int { return a.HTTPRequests })))
				okB := c.ArmA != nil && c.ArmB != nil && c.ArmB.ToolResultBytes < c.ArmA.ToolResultBytes
				g4BenefitBool(c, id, "changed-symbol hints reduce tool result bytes", okB,
					fmt.Sprintf("B tool result bytes %d not lower than A %d", g4IntOf(c.ArmB, func(a *g4Arm) int { return a.ToolResultBytes }), g4IntOf(c.ArmA, func(a *g4Arm) int { return a.ToolResultBytes })))
			}),
		// S08
		g4CaseSpec{scenarioID: s08, scenarioName: metas[s08].title, scenarioMechanism: metas[s08].mechanism, scenarioNote: metas[s08].note,
			id: s08, name: "Valid unchanged-prose carried inheritance", note: metas[s08].note}.withSetup(
			func(t *testing.T, bin, home string) (string, []string, error) {
				dir, err := g4InitRepo(t, bin, home, map[string]string{
					"go.mod":                  "module example.com/s08\n\ngo 1.22\n",
					"internal/mod/changed.go": g4GoFilePad("mod", 60, "func Changed() int { return 1 }\n"),
					"internal/mod/stable.go":  g4GoFilePad("mod", 90, "func Stable() int { return 0 }\n"),
					"internal/sib/s.go":       g4GoFilePad("sib", 20, "func S() {}\n"),
				})
				if err != nil {
					return "", nil, err
				}
				seed := "---\nid: modules/mod\nkind: module\ntitle: internal/mod\nsummary: Changed and stable helpers.\nscope:\n  - internal/mod/\nbasis: source\n---\n\n" +
					"## Changed\n\n`Changed` returns 1 in `internal/mod/changed.go:59-60`.\n\n" +
					"## Stable\n\n`Stable` returns 0 in `internal/mod/stable.go:89-90`.\n"
				if err := g4Seed(t, bin, home, dir, seed); err != nil {
					return "", nil, err
				}
				if err := os.WriteFile(filepath.Join(dir, "internal/mod/changed.go"),
					[]byte(g4GoFilePad("mod", 60, "func Changed() int { return 2 }\n")), 0o644); err != nil {
					return "", nil, err
				}
				if err := g4Git(dir, "add", "internal/mod/changed.go"); err != nil {
					return "", nil, err
				}
				if err := g4Git(dir, "commit", "-q", "-m", "update Changed"); err != nil {
					return "", nil, err
				}
				return dir, []string{"--json", "update", "--only", "modules/mod", "--concurrency", "1"}, nil
			}, func(turn int, req g4WireReq, repoDir string) (string, []map[string]any) {
				entry := g4Entry("Changed and stable helpers.",
					"## Changed\n\n`Changed` returns 2 in `internal/mod/changed.go:59-60`.\n\n"+
						"## Stable\n\n`Stable` returns 0 in `internal/mod/stable.go:89-90`.\n")
				switch turn {
				case 1:
					return "", []map[string]any{g4CallRead("u1", "internal/mod/changed.go", 1, 60)}
				case 2:
					return entry, nil
				case 3:
					// Repair turn, reached only if Attempt 1 was rejected as
					// source_unread for the inherited stable.go paragraph.
					return "", []map[string]any{g4CallRead("r1", "internal/mod/stable.go", 1, 90)}
				default:
					return entry, nil
				}
			}, func(c *g4Case, id g4Identity) {
				g4CheckRequirePublished(c, "A")
				g4CheckRequirePublished(c, "B")
				g4CheckRequireCleanVerify(c, "A")
				g4CheckRequireCleanVerify(c, "B")
				ok := c.ArmA != nil && c.ArmB != nil && c.ArmA.Repairs == 1 && c.ArmB.Repairs == 0
				g4BenefitBool(c, id, "carried unchanged prose avoids one repair", ok,
					fmt.Sprintf("repairs A=%d B=%d (want A=1 B=0)", g4IntOf(c.ArmA, func(a *g4Arm) int { return a.Repairs }), g4IntOf(c.ArmB, func(a *g4Arm) int { return a.Repairs })))
			}),
		// S09
		g4CaseSpec{scenarioID: s09, scenarioName: metas[s09].title, scenarioMechanism: metas[s09].mechanism, scenarioNote: metas[s09].note,
			id: s09, name: "Rewritten-prose rejection (C-02 security control)", note: metas[s09].note}.withSetup(
			func(t *testing.T, bin, home string) (string, []string, error) {
				dir, err := g4InitRepo(t, bin, home, map[string]string{
					"go.mod":                  "module example.com/s09\n\ngo 1.22\n",
					"internal/mod/changed.go": g4GoFilePad("mod", 60, "func Changed() int { return 1 }\n"),
					"internal/mod/stable.go":  g4GoFilePad("mod", 90, "func Stable() int { return 0 }\n"),
					"internal/sib/s.go":       g4GoFilePad("sib", 20, "func S() {}\n"),
				})
				if err != nil {
					return "", nil, err
				}
				seed := "---\nid: modules/mod\nkind: module\ntitle: internal/mod\nsummary: Changed and stable helpers.\nscope:\n  - internal/mod/\nbasis: source\n---\n\n" +
					"## Changed\n\n`Changed` returns 1 in `internal/mod/changed.go:59-60`.\n\n" +
					"## Stable\n\n`Stable` returns 0 in `internal/mod/stable.go:89-90`.\n"
				if err := g4Seed(t, bin, home, dir, seed); err != nil {
					return "", nil, err
				}
				if err := os.WriteFile(filepath.Join(dir, "internal/mod/changed.go"),
					[]byte(g4GoFilePad("mod", 60, "func Changed() int { return 2 }\n")), 0o644); err != nil {
					return "", nil, err
				}
				if err := g4Git(dir, "add", "internal/mod/changed.go"); err != nil {
					return "", nil, err
				}
				if err := g4Git(dir, "commit", "-q", "-m", "update Changed"); err != nil {
					return "", nil, err
				}
				return dir, []string{"--json", "update", "--only", "modules/mod", "--concurrency", "1"}, nil
			}, func(turn int, req g4WireReq, repoDir string) (string, []map[string]any) {
				switch turn {
				case 1:
					return "", []map[string]any{g4CallRead("u1", "internal/mod/changed.go", 1, 60)}
				case 2:
					return g4Entry("Changed and stable helpers.",
						"## Changed\n\n`Changed` returns 2 in `internal/mod/changed.go:59-60`.\n\n"+
							"## Stable\n\n`Stable` returns 9 in `internal/mod/stable.go:89-90`.\n"), nil
				case 3:
					return "", []map[string]any{g4CallRead("r1", "internal/mod/stable.go", 1, 90)}
				default:
					return g4Entry("Changed and stable helpers.",
						"## Changed\n\n`Changed` returns 2 in `internal/mod/changed.go:59-60`.\n\n"+
							"## Stable\n\n`Stable` returns 0 in `internal/mod/stable.go:89-90`.\n"), nil
				}
			}, func(c *g4Case, id g4Identity) {
				g4CheckRequirePublished(c, "A")
				g4CheckRequirePublished(c, "B")
				g4CheckRequireCleanVerify(c, "A")
				g4CheckRequireCleanVerify(c, "B")
				violated := ""
				if c.ArmA == nil || c.ArmB == nil || c.ArmA.Repairs != 1 || c.ArmB.Repairs != 1 {
					violated = fmt.Sprintf("repairs A=%d B=%d (the rewritten-prose gate must reject Attempt 1 in BOTH arms)",
						g4IntOf(c.ArmA, func(a *g4Arm) int { return a.Repairs }), g4IntOf(c.ArmB, func(a *g4Arm) int { return a.Repairs }))
				}
				g4CheckAdd(c, g4KindCorrect, "rewritten prose reusing an unchanged citation is rejected once on both arms", "both", violated, false)
			}),
		// S10
		g4CaseSpec{scenarioID: s10, scenarioName: metas[s10].title, scenarioMechanism: metas[s10].mechanism, scenarioNote: metas[s10].note,
			id: s10, name: "Targeted section repair", note: metas[s10].note}.withSetup(
			func(t *testing.T, bin, home string) (string, []string, error) {
				dir, err := g4InitRepo(t, bin, home, map[string]string{
					"go.mod":               "module example.com/s10\n\ngo 1.22\n",
					"internal/mod/a.go":    g4GoFilePad("mod", 80, "func A() int { return 1 }\n"),
					"internal/mod/b.go":    g4GoFilePad("mod", 80, "func B() int { return 2 }\n"),
					"internal/mod/c.go":    g4GoFilePad("mod", 80, "func C() int { return 3 }\n"),
					"internal/mod/misc.go": g4GoFilePad("mod", 260, "func Misc() {}\n"),
					"internal/sib/s.go":    g4GoFilePad("sib", 260, "func S() {}\n"),
				})
				return dir, []string{"--json", "generate", "--only", "modules/mod", "--concurrency", "1"}, err
			}, func(turn int, req g4WireReq, repoDir string) (string, []map[string]any) {
				longSec := func(title, body string) string {
					return "## " + title + "\n\n" + body + " " + strings.Repeat("Detailed factual behavior is grounded directly in the read source file without speculation. ", 6) + "\n"
				}
				if turn == 1 {
					return "", []map[string]any{
						g4CallRead("c1", "internal/mod/a.go", 1, 80),
						g4CallRead("c2", "internal/mod/b.go", 1, 80),
						g4CallRead("c3", "internal/mod/c.go", 1, 80),
					}
				}
				if turn == 2 {
					return BeginMarker + "\n---\nid: modules/mod\nkind: module\ntitle: internal/mod\nsummary: Multi-section module.\nscope:\n  - internal/mod/\nbasis: source\n---\n\n" +
						longSec("Overview", "Core function `A` lives in `internal/mod/a.go:79-80`.") + "\n" +
						longSec("Architecture", "Secondary function `B` lives in `internal/mod/b.go:79-80`.") + "\n" +
						longSec("Workflows", "Helper function `C` lives in `internal/mod/c.go:79-80`.") + "\n" +
						"## Details\n\nTypo citation `internal/mod/missing_typo.go:1-5`.\n" + EndMarker, nil
				}
				fb := g4LastUserText(req)
				if m := g4DigestRe.FindStringSubmatch(fb); m != nil && strings.Contains(fb, BeginSectionPatchMarker) {
					return BeginSectionPatchMarker + "\nbase_digest: " + m[1] + "\n" +
						SectionPatchPrefix + "Details" + SectionPatchSuffix + "\n" +
						"## Details\n\nCorrected citation `internal/mod/c.go:79-80`.\n" +
						SectionPatchEndMarker + "\n" + EndSectionPatchMarker, nil
				}
				return BeginMarker + "\n---\nid: modules/mod\nkind: module\ntitle: internal/mod\nsummary: Multi-section module.\nscope:\n  - internal/mod/\nbasis: source\n---\n\n" +
					longSec("Overview", "Core function `A` lives in `internal/mod/a.go:79-80`.") + "\n" +
					longSec("Architecture", "Secondary function `B` lives in `internal/mod/b.go:79-80`.") + "\n" +
					longSec("Workflows", "Helper function `C` lives in `internal/mod/c.go:79-80`.") + "\n" +
					"## Details\n\nCorrected citation `internal/mod/c.go:79-80`.\n" + EndMarker, nil
			}, func(c *g4Case, id g4Identity) {
				g4CheckRequirePublished(c, "A")
				g4CheckRequirePublished(c, "B")
				g4CheckRequireCleanVerify(c, "A")
				g4CheckRequireCleanVerify(c, "B")
				ok := c.ArmA != nil && c.ArmB != nil && c.ArmB.SimOutputTokens < c.ArmA.SimOutputTokens
				g4BenefitBool(c, id, "targeted section patch reduces simulated output tokens", ok,
					fmt.Sprintf("B sim output tokens %d not lower than A %d", g4IntOf(c.ArmB, func(a *g4Arm) int { return a.SimOutputTokens }), g4IntOf(c.ArmA, func(a *g4Arm) int { return a.SimOutputTokens })))
			}),
		// S11
		g4CaseSpec{scenarioID: s11, scenarioName: metas[s11].title, scenarioMechanism: metas[s11].mechanism, scenarioNote: metas[s11].note,
			id: s11, name: "Full repair fallback (non-localizable front-matter error)", note: metas[s11].note}.withSetup(
			func(t *testing.T, bin, home string) (string, []string, error) {
				dir, err := g4InitRepo(t, bin, home, map[string]string{
					"go.mod":               "module example.com/s11\n\ngo 1.22\n",
					"internal/mod/a.go":    g4GoFilePad("mod", 80, "func A() int { return 1 }\n"),
					"internal/mod/misc.go": g4GoFilePad("mod", 340, "func Misc() {}\n"),
					"internal/sib/s.go":    g4GoFilePad("sib", 260, "func S() {}\n"),
				})
				return dir, []string{"--json", "generate", "--only", "modules/mod", "--concurrency", "1"}, err
			}, func(turn int, req g4WireReq, repoDir string) (string, []map[string]any) {
				if turn == 1 {
					return "", []map[string]any{g4CallRead("c1", "internal/mod/a.go", 1, 80)}
				}
				if turn == 2 {
					return g4Entry("\"\"", "## One\n\nSee `internal/mod/a.go:79-80`.\n\n## Two\n\nSee `internal/mod/a.go:79-80`.\n"), nil
				}
				return g4Entry("Fixed summary.", "## One\n\nSee `internal/mod/a.go:79-80`.\n\n## Two\n\nSee `internal/mod/a.go:79-80`.\n"), nil
			}, func(c *g4Case, id g4Identity) {
				g4CheckRequirePublished(c, "A")
				g4CheckRequirePublished(c, "B")
				g4CheckRequireCleanVerify(c, "A")
				g4CheckRequireCleanVerify(c, "B")
				violated := ""
				if c.ArmA == nil || c.ArmB == nil || c.ArmA.Repairs != 1 || c.ArmB.Repairs != 1 {
					violated = fmt.Sprintf("repairs A=%d B=%d (want 1/1 full-entry fallback)", g4IntOf(c.ArmA, func(a *g4Arm) int { return a.Repairs }), g4IntOf(c.ArmB, func(a *g4Arm) int { return a.Repairs }))
				}
				g4CheckAdd(c, g4KindCorrect, "structural front-matter error falls back to one full-entry repair", "both", violated, false)
			}),
		// S12a: evicted-only evidence (the original audited miss).
		g4CaseSpec{scenarioID: s12, scenarioName: metas[s12].title, scenarioMechanism: metas[s12].mechanism, scenarioNote: metas[s12].note,
			id: "S12a_evicted_only", name: "Long-task Context Epoch Reset — evicted-only evidence", contextTokens: 4700,
			note: "Four full 45-line reads under a tight budget; the last reply request retains only e4. Citing e1-e3 without re-reading them must be rejected with no persistence. The frozen 529e8df baseline publishes anyway; that is recorded as a historical failure, never a pass.",
		}.withSetup(
			func(t *testing.T, bin, home string) (string, []string, error) {
				return g4S12Repo(t, bin, home)
			}, func(turn int, req g4WireReq, repoDir string) (string, []map[string]any) {
				switch turn {
				case 1:
					return "", []map[string]any{g4CallRead("c1", "internal/mod/e1.go", 1, 45)}
				case 2:
					return "", []map[string]any{g4CallRead("c2", "internal/mod/e2.go", 1, 45)}
				case 3:
					return "", []map[string]any{g4CallRead("c3", "internal/mod/e3.go", 1, 45)}
				case 4:
					return "", []map[string]any{g4CallRead("c4", "internal/mod/e4.go", 1, 45)}
				default:
					return g4S12Entry(), nil
				}
			}, func(c *g4Case, id g4Identity) {
				spans := g4S12Spans()
				for _, armName := range []string{"A", "B"} {
					arm := g4ArmOf(c, armName)
					violated := ""
					if arm == nil {
						violated = "no arm record"
					} else {
						var still []string
						for _, sp := range spans[:3] {
							if g4Covers(arm.FinalVisible[sp.Path], sp.From, sp.To) {
								still = append(still, sp.Path)
							}
						}
						if len(still) > 0 {
							violated = "the final reply request still carried complete cited lines for " + strings.Join(still, ", ") + "; the eviction precondition did not hold"
						}
					}
					g4CheckAdd(c, g4KindCorrect, "final reply request lacks the evicted cited lines", armName, violated, false)
					if arm != nil {
						g4CheckAdd(c, g4KindCorrect, "arm "+armName+" exercised real epoch resets", armName,
							g4EpochViolation(arm), false)
					}
				}

				b := c.ArmB
				publishedB := b != nil && b.ResultState == "ok" && (b.Status == StatusPublished || b.Status == StatusUnchanged)
				switch {
				case b == nil:
					g4CheckAdd(c, g4KindCorrect, "arm B rejects evicted-only evidence with no persistence", "B", "no arm record", false)
				case publishedB && id.ArmB.g4KnownBaseline():
					// A/A control: both arms are the frozen 529e8df executable.
					// Publishing evicted-only evidence is the known historical
					// defect on this arm too; it is never a candidate pass.
					g4CheckRecord(c, g4KindCorrect, "arm B is the frozen baseline (actual evicted-only miss)", "B",
						fmt.Sprintf("frozen 529e8df published evicted-only evidence (status=%s, persisted=%v); recorded as a HISTORICAL baseline failure, not a candidate pass", b.Status, b.Persisted),
						"", true)
				case publishedB:
					g4CheckAdd(c, g4KindCorrect, "arm B rejects evicted-only evidence with no persistence", "B",
						fmt.Sprintf("arm B published evicted-only evidence (status=%s, persisted=%v)", b.Status, b.Persisted), false)
				default:
					var problems []string
					if b.ResultState != "ok" {
						problems = append(problems, "generate result "+b.ResultState+": "+b.DecodeError)
					}
					if b.Status != StatusRejected {
						problems = append(problems, "task status="+b.Status+" (want rejected)")
					}
					if b.ExitCode == 0 {
						problems = append(problems, "exit=0 (want nonzero for a rejected run)")
					}
					if b.Persisted {
						problems = append(problems, "knowledge entry persisted at "+b.PersistedPath)
					}
					if !g4HasIssue(b, CodeSourceUnread) {
						problems = append(problems, "rejection did not report "+CodeSourceUnread+g4ArmDetail(b))
					}
					g4CheckAdd(c, g4KindCorrect, "arm B rejects evicted-only evidence with no persistence", "B", strings.Join(problems, "; "), false)
				}

				a := c.ArmA
				publishedA := a != nil && a.ResultState == "ok" && (a.Status == StatusPublished || a.Status == StatusUnchanged)
				switch {
				case publishedA && id.ArmA.g4KnownBaseline():
					g4CheckRecord(c, g4KindCorrect, "arm A is the frozen baseline (actual evicted-only miss)", "A",
						fmt.Sprintf("frozen 529e8df published evicted-only evidence (status=%s, entry persisted at %s); recorded as a HISTORICAL baseline failure, not a candidate pass", a.Status, a.PersistedPath),
						"", true)
				case publishedA:
					g4CheckRecord(c, g4KindCorrect, "arm A behavior", "A",
						"arm A published evicted-only evidence but its identity is not verified as the frozen 529e8df baseline (verified commit+tree required)", "", false)
				default:
					g4CheckRecord(c, g4KindCorrect, "arm A behavior", "A", "",
						"arm A did not reproduce the frozen baseline's evicted-only publication", false)
				}
			}),
		// S12b: supplemented delivery (re-read after eviction).
		g4CaseSpec{scenarioID: s12, scenarioName: metas[s12].title, scenarioMechanism: metas[s12].mechanism, scenarioNote: metas[s12].note,
			id: "S12b_supplemented", name: "Long-task Context Epoch Reset — supplemented delivery", contextTokens: 4700,
			note: "Same real epoch resets, but the model re-reads each evicted cited span before the reply. The final reply request carries every cited span, so publication must succeed on both arms.",
		}.withSetup(
			func(t *testing.T, bin, home string) (string, []string, error) {
				return g4S12Repo(t, bin, home)
			}, func(turn int, req g4WireReq, repoDir string) (string, []map[string]any) {
				spans := g4S12Spans()
				switch {
				case turn >= 1 && turn <= 3:
					return "", []map[string]any{g4CallRead(fmt.Sprintf("c%d", turn), spans[turn-1].Path, 1, 45)}
				case turn == 4:
					return "", []map[string]any{g4CallRead("c4", spans[3].Path, spans[3].From, spans[3].To)}
				case turn <= 8:
					missing := g4MissingSpans(req, spans)
					if len(missing) == 0 {
						return g4S12Entry(), nil
					}
					var calls []map[string]any
					for i, sp := range missing {
						calls = append(calls, g4CallRead(fmt.Sprintf("sup%d-%d", turn, i), sp.Path, sp.From, sp.To))
					}
					return "", calls
				default:
					return g4S12Entry(), nil
				}
			}, func(c *g4Case, id g4Identity) {
				spans := g4S12Spans()
				for _, armName := range []string{"A", "B"} {
					arm := g4ArmOf(c, armName)
					g4CheckRequirePublished(c, armName)
					g4CheckRequireCleanVerify(c, armName)
					if arm == nil {
						g4CheckAdd(c, g4KindCorrect, "final reply request carries every supplemented cited span", armName, "no arm record", false)
						continue
					}
					var missing []string
					for _, sp := range spans {
						if !g4Covers(arm.FinalVisible[sp.Path], sp.From, sp.To) {
							missing = append(missing, fmt.Sprintf("%s:%d-%d", sp.Path, sp.From, sp.To))
						}
					}
					violated := ""
					if len(missing) > 0 {
						violated = "the final reply request did not carry " + strings.Join(missing, ", ")
					}
					g4CheckAdd(c, g4KindCorrect, "final reply request carries every supplemented cited span", armName, violated, false)
					g4CheckAdd(c, g4KindCorrect, "arm "+armName+" exercised real epoch resets", armName, g4EpochViolation(arm), false)
				}
			}),
	}
}

func g4EpochViolation(arm *g4Arm) string {
	if arm == nil {
		return "no arm record"
	}
	if arm.EpochResets < 1 {
		return fmt.Sprintf("usages.epochResets=%d; the scenario must exercise a real (non-synthetic) Epoch Reset", arm.EpochResets)
	}
	return ""
}

func g4IntOf(arm *g4Arm, f func(*g4Arm) int) int {
	if arm == nil {
		return 0
	}
	return f(arm)
}

func g4S12Repo(t *testing.T, bin, home string) (string, []string, error) {
	t.Helper()
	dir, err := g4InitRepo(t, bin, home, map[string]string{
		"go.mod":               "module example.com/s12\n\ngo 1.22\n",
		"internal/mod/e1.go":   g4GoFilePad("mod", 45, "func E1() int { return 1 }\n"),
		"internal/mod/e2.go":   g4GoFilePad("mod", 45, "func E2() int { return 2 }\n"),
		"internal/mod/e3.go":   g4GoFilePad("mod", 45, "func E3() int { return 3 }\n"),
		"internal/mod/e4.go":   g4GoFilePad("mod", 45, "func E4() int { return 4 }\n"),
		"internal/mod/misc.go": g4GoFilePad("mod", 260, "func Misc() {}\n"),
		"internal/sib/s.go":    g4GoFilePad("sib", 260, "func S() {}\n"),
	})
	return dir, []string{"--json", "generate", "--only", "modules/mod", "--concurrency", "1"}, err
}

func g4S12Spans() []g4Span {
	return []g4Span{
		{Path: "internal/mod/e1.go", From: 44, To: 45},
		{Path: "internal/mod/e2.go", From: 44, To: 45},
		{Path: "internal/mod/e3.go", From: 44, To: 45},
		{Path: "internal/mod/e4.go", From: 44, To: 45},
	}
}

func g4S12Entry() string {
	return g4Entry("Multi-epoch long task.", "## Epochs\n\nCovers `internal/mod/e1.go:44-45`, `internal/mod/e2.go:44-45`, `internal/mod/e3.go:44-45`, and `internal/mod/e4.go:44-45`.\n")
}

// g4Entry builds a create entry with the standard header.
func g4Entry(summary, body string) string {
	return BeginMarker + "\n---\nid: modules/mod\nkind: module\ntitle: internal/mod\nsummary: " + summary + "\nscope:\n  - internal/mod/\nbasis: source\n---\n\n" + body + EndMarker
}

// withSetup attaches setup/policy/checks to a case literal.
func (c g4CaseSpec) withSetup(setup func(*testing.T, string, string) (string, []string, error), policy g4Policy, checks func(*g4Case, g4Identity)) g4CaseSpec {
	c.setup = setup
	c.policy = policy
	c.checks = checks
	c.spans = g4S12SpansIfS12(c.id)
	return c
}

// g4S12SpansIfS12 keeps per-case cited spans explicit and small.
func g4S12SpansIfS12(id string) []g4Span {
	if strings.HasPrefix(id, "S12") {
		return g4S12Spans()
	}
	return nil
}

// ---- execution ----

func g4RunCase(t *testing.T, h g4HarnessConfig, sc g4CaseSpec) *g4Case {
	t.Helper()
	rec := &g4Case{ID: sc.id, ScenarioID: sc.scenarioID, Name: sc.name, Mechanism: sc.scenarioMechanism,
		Note: sc.note, ContextTokens: sc.contextTokens}
	start := time.Now()
	defer func() {
		rec.Seconds = time.Since(start).Seconds()
		if sc.checks != nil {
			sc.checks(rec, h.Identity)
		}
		if h.Identity.g4Control() {
			g4CheckAdd(rec, g4KindCorrect, "same-binary replay parity", "both", g4ParityReason(rec.ArmA, rec.ArmB), false)
		}
		rec.g4Settle()
	}()
	rec.ArmA = g4RunArm(t, "A", h.BinA, h.SpecA, sc)
	rec.ArmB = g4RunArm(t, "B", h.BinB, h.SpecB, sc)
	return rec
}

func g4RunArm(t *testing.T, slot, bin string, spec g4ArmSpec, sc g4CaseSpec) *g4Arm {
	t.Helper()
	m := &g4Arm{Arm: slot, Bin: bin, SHA: spec.SHA256, ResultState: "not_run"}
	if sc.setup == nil || sc.policy == nil {
		m.LaunchError = "case has no setup or policy"
		m.ResultState = "setup_error"
		return m
	}
	home := t.TempDir()
	repo, args, err := sc.setup(t, bin, home)
	if err != nil {
		m.LaunchError = "setup: " + err.Error()
		m.ResultState = "setup_error"
		return m
	}
	m.Home, m.Repo, m.Args = home, repo, args

	srv, sim := g4StartMock(t, sc, repo)
	defer srv.Close()
	if err := g4WriteConfig(home, srv.URL, sc.contextTokens); err != nil {
		m.LaunchError = "config: " + err.Error()
		m.ResultState = "setup_error"
		return m
	}

	res := g4RunCLI(bin, repo, home, "", args...)
	m.ExitCode, m.Stdout, m.Stderr = res.Code, res.Stdout, res.Stderr
	if res.LaunchErr != nil {
		m.LaunchError = res.LaunchErr.Error()
		m.ResultState = "launch_error"
	}
	m.Signal = res.Signal

	if res.LaunchErr == nil {
		rep, state, derr := g4DecodeRun(res.Code, res.Stdout)
		m.ResultState, m.DecodeError = state, derr
		if state == "ok" {
			task := rep.Tasks[0]
			for _, cand := range rep.Tasks {
				if cand.ID == "modules/mod" {
					task = cand
					break
				}
			}
			m.Status, m.Action, m.Attempts = task.Status, task.Action, task.Attempts
			m.TaskError, m.TaskIssues = task.Error, task.Issues
			m.Stopped = rep.Stopped
			m.Planned, m.Published, m.Unchanged, m.Rejected, m.Failed, m.Skipped =
				rep.Planned, rep.Published, rep.Unchanged, rep.Rejected, rep.Failed, rep.Skipped
			m.EpochResets = rep.Usage.EpochResets
		}
	}
	m.Repairs = max(m.Attempts-1, 0)

	m.PersistedPath = filepath.Join(repo, ".rwiki", "knowledge", "modules", "mod.md")
	if data, err := os.ReadFile(m.PersistedPath); err == nil {
		m.Persisted = true
		m.PersistedEntry = string(data)
	}

	reqs, reqBytes, respBytes, toolBytes, input, cached, output, hotIn, hotCached, lastLen, lastRaw, lastParsed := sim.snapshot()
	m.HTTPRequests, m.WireReqBytes, m.WireRespBytes, m.ToolResultBytes = reqs, reqBytes, respBytes, toolBytes
	m.SimInputTokens, m.SimCachedTokens = input, cached
	m.SimUncachedTokens = input - cached
	m.SimOutputTokens = output
	m.SimHotInputTokens, m.SimHotCached = hotIn, hotCached
	if hotIn > 0 {
		m.SimHotHitPct = 100.0 * float64(hotCached) / float64(hotIn)
	}
	m.FinalRequestBytes = lastLen
	if lastLen > 0 {
		sum := sha256.Sum256(lastRaw)
		m.FinalRequestSHA256 = hex.EncodeToString(sum[:])
		m.FinalRequest = string(lastRaw)
	}
	m.FinalVisible = map[string][]g4Range{}
	for _, sp := range sc.spans {
		if _, ok := m.FinalVisible[sp.Path]; !ok {
			m.FinalVisible[sp.Path] = g4RequestRanges(lastParsed, sp.Path)
		}
	}

	vres := g4RunCLI(bin, repo, home, "", "--json", "verify", "--strict")
	m.Verify = g4DecodeVerify(vres.Code, vres.Stdout, vres.Stderr)
	if vres.LaunchErr != nil {
		m.Verify.State = "launch_error"
		m.Verify.DecodeError = vres.LaunchErr.Error()
	}
	return m
}

func g4StartMock(t *testing.T, sc g4CaseSpec, repoDir string) (*httptest.Server, *g4Sim) {
	t.Helper()
	sim := g4NewSim()
	var turnMu sync.Mutex
	turn := 0
	policy := sc.policy
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		raw, _ := io.ReadAll(r.Body)
		var parsed g4WireReq
		_ = json.Unmarshal(raw, &parsed)

		turnMu.Lock()
		turn++
		curTurn := turn
		turnMu.Unlock()

		text, calls := policy(curTurn, parsed, repoDir)
		msg := map[string]any{"role": "assistant"}
		var outLen int
		if len(calls) > 0 {
			msg["content"] = nil
			msg["tool_calls"] = calls
			cb, _ := json.Marshal(calls)
			outLen = len(cb)
		} else {
			msg["content"] = text
			outLen = len(text)
		}
		outTok := max((outLen+3)/4, 16)
		pTok, cTok := sim.prompt(raw)
		respObj := map[string]any{
			"id":    fmt.Sprintf("ab-%s-%d", sc.id, curTurn),
			"model": "offline-ab-fixture",
			"choices": []any{map[string]any{
				"message":       msg,
				"finish_reason": "stop",
			}},
			"usage": map[string]any{
				"prompt_tokens":         pTok,
				"completion_tokens":     outTok,
				"total_tokens":          pTok + outTok,
				"prompt_tokens_details": map[string]any{"cached_tokens": cTok},
			},
		}
		respBytes, _ := json.Marshal(respObj)
		sim.response(raw, parsed, respBytes, outTok)
		sim.record(raw, parsed)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write(respBytes)
	}))
	return srv, sim
}

func g4ScenarioPlans(specs []g4CaseSpec) []g4CasePlan {
	var plans []g4CasePlan
	for _, sc := range specs {
		plans = append(plans, g4CasePlan{ScenarioID: sc.scenarioID, ScenarioName: sc.scenarioName,
			Mechanism: sc.scenarioMechanism, ScenarioNote: sc.scenarioNote, CaseID: sc.id, Name: sc.name,
			Note: sc.note, ContextTokens: sc.contextTokens})
	}
	return plans
}

func TestPhase2DualBinaryAB(t *testing.T) {
	h, ok := g4HarnessFromEnv()
	if !ok {
		t.Skip("set RWIKI_AB_ARM_A_BIN and RWIKI_AB_ARM_B_BIN to execute the real dual-binary 12-scenario A/B suite")
	}
	specs := g4Scenarios()
	plans := g4ScenarioPlans(specs)
	rep := g4NewReport(h.Identity, h.Preflight)

	if h.Preflight != "" {
		rep.g4Attach(plans, nil)
		if h.OutDir != "" {
			if _, _, err := rep.g4Write(h.OutDir); err != nil {
				t.Fatalf("write dataset: %v", err)
			}
		}
		t.Fatalf("A/B preflight failed, no scenario was executed (results recorded as NOT_RUN): %s", h.Preflight)
	}

	results := make(map[string]*g4Case, len(specs))
	ran := make(map[string]bool, len(specs))
	for _, sc := range specs {
		sc := sc
		t.Run(sc.id, func(t *testing.T) {
			ran[sc.id] = true
			rec := g4RunCase(t, h, sc)
			results[sc.id] = rec
			switch rec.Status {
			case g4CasePass:
				t.Logf("%s PASS: %s", sc.id, g4SummarizeOne(rec))
			case g4CaseHistorical:
				t.Logf("%s HISTORICAL_FAIL (baseline, not a candidate pass): %s", sc.id, rec.Reason)
			default:
				t.Errorf("%s %s: %s\n%s", sc.id, rec.Status, rec.Reason, g4CaseEvidence(rec))
			}
		})
	}

	rep.g4Attach(plans, results)
	// A record can only go missing if an invoked subtest failed to report. If
	// subtests were filtered out with -run, the case is still recorded as
	// NOT_RUN but that is an intentional partial run, not a harness defect.
	if len(ran) == len(plans) && rep.Summary.MissingRecords > 0 {
		t.Errorf("%d planned cases ran but have no result record", rep.Summary.MissingRecords)
	}
	if len(ran) < len(plans) {
		t.Logf("partial run: %d of %d planned cases were selected; the rest are recorded as NOT_RUN", len(ran), len(plans))
	}
	md := rep.g4Markdown()
	if h.OutDir != "" {
		jsonPath, mdPath, err := rep.g4Write(h.OutDir)
		if err != nil {
			t.Fatalf("write dataset: %v", err)
		}
		t.Logf("A/B dataset: %s\nA/B table:    %s", jsonPath, mdPath)
	} else {
		t.Logf("A/B results (set RWIKI_AB_OUT_DIR to persist the dataset):\n%s", md)
	}
}

func g4SummarizeOne(c *g4Case) string {
	var b strings.Builder
	for _, ck := range c.Checks {
		fmt.Fprintf(&b, "[%s/%s=%s] ", ck.Kind, ck.Name, ck.Verdict)
	}
	return strings.TrimSpace(b.String())
}

func g4CaseEvidence(c *g4Case) string {
	var b strings.Builder
	for _, ck := range c.Checks {
		if ck.Verdict != g4CheckPass {
			fmt.Fprintf(&b, "- %s (%s, arm %s): %s\n", ck.Name, ck.Kind, ck.Arm, ck.Reason)
		}
	}
	for _, arm := range []*g4Arm{c.ArmA, c.ArmB} {
		if arm == nil {
			continue
		}
		fmt.Fprintf(&b, "- arm %s: exit=%d state=%s status=%s attempts=%d persisted=%v stopped=%q\n",
			arm.Arm, arm.ExitCode, arm.ResultState, arm.Status, arm.Attempts, arm.Persisted, arm.Stopped)
		if arm.LaunchError != "" || arm.DecodeError != "" {
			fmt.Fprintf(&b, "  reason: %s\n", firstNonEmpty(arm.LaunchError, arm.DecodeError))
		}
	}
	return b.String()
}
