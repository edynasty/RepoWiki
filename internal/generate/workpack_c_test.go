package generate

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/edynasty/RepoWiki/internal/engine"
	"github.com/edynasty/RepoWiki/internal/knowledge"
	"github.com/edynasty/RepoWiki/internal/llm"
	"github.com/edynasty/RepoWiki/internal/plan"
	"github.com/edynasty/RepoWiki/internal/store"
	"github.com/edynasty/RepoWiki/internal/testenv"
)

func workpackCDraft(t *testing.T, body string) *knowledge.Entry {
	t.Helper()
	en, err := knowledge.Parse([]byte("---\nid: modules/alpha\nkind: module\ntitle: Alpha\nsummary: Alpha summary.\nscope:\n  - internal/alpha/\nbasis: source\n---\n\n" + body + "\n"))
	if err != nil {
		t.Fatalf("parse draft: %v", err)
	}
	return en
}

// Workpack C (D-01): Patches targeting headings outside target.sections must
// fail closed (applied=true, err!=nil) and never silently hijack unrelated
// sections or fall back to ExtractEntry.
func TestWorkpackCRejectsOutOfScopeSectionPatch(t *testing.T) {
	draft := workpackCDraft(t, "## One\n\nBody one.\n\n## Two\n\nBody two.\n\n## Three\n\nBody three.")
	target := &targetedRepairContext{draft: draft, digest: draftDigest(draft), sections: []string{"Two"}}

	reply := BeginSectionPatchMarker + "\n" +
		"base_digest: " + target.digest + "\n" +
		SectionPatchPrefix + "One" + SectionPatchSuffix + "\n" +
		"## One\n\nHIJACKED one.\n" +
		SectionPatchEndMarker + "\n" +
		EndSectionPatchMarker

	merged, applied, err := applySectionPatch(reply, target)
	if !applied || err == nil || merged != "" {
		t.Fatalf("out-of-scope section patch must fail closed: applied=%v err=%v merged=%q", applied, err, merged)
	}
	if !errors.Is(err, errDraftFormat) {
		t.Fatalf("expected errDraftFormat, got %v", err)
	}

	// Even if a full entry also appears elsewhere in the reply, a malformed/out-of-scope
	// section patch must fail closed rather than falling back to ExtractEntry.
	withFull := reply + "\n" + BeginMarker + "\n---\nid: modules/alpha\nkind: module\ntitle: Alpha\nsummary: S.\nbasis: source\n---\n\n## One\n\nFallback.\n" + EndMarker
	if _, applied2, err2 := applySectionPatch(withFull, target); !applied2 || err2 == nil {
		t.Fatalf("out-of-scope patch with appended full entry must still fail closed: applied=%v err=%v", applied2, err2)
	}
}

// Workpack C (D-02): Strict finite-state parser rejects omitted END SECTION,
// duplicate base_digest, multiple patch blocks, unclosed fences, and heading
// injection/hijacking.
func TestWorkpackCStrictSectionPatchStateMachine(t *testing.T) {
	draft := workpackCDraft(t, "## One\n\nBody one.\n\n## Two\n\nBody two.\n\n## Three\n\nBody three.")
	target := &targetedRepairContext{draft: draft, digest: draftDigest(draft), sections: []string{"One", "Two"}}
	mk := func(body string) string {
		return BeginSectionPatchMarker + "\n" + body + "\n" + EndSectionPatchMarker
	}

	cases := map[string]string{
		"omitted_end_section_before_next_section": mk(
			"base_digest: " + target.digest + "\n" +
				SectionPatchPrefix + "One" + SectionPatchSuffix + "\n## One\n\nFixed one.\n" +
				SectionPatchPrefix + "Two" + SectionPatchSuffix + "\n## Two\n\nFixed two.\n" +
				SectionPatchEndMarker,
		),
		"omitted_end_section_before_end_patch": mk(
			"base_digest: " + target.digest + "\n" +
				SectionPatchPrefix + "One" + SectionPatchSuffix + "\n## One\n\nFixed one.",
		),
		"duplicate_base_digest": mk(
			"base_digest: " + target.digest + "\n" +
				"base_digest: " + target.digest + "\n" +
				SectionPatchPrefix + "One" + SectionPatchSuffix + "\n## One\n\nFixed one.\n" +
				SectionPatchEndMarker,
		),
		"multiple_patch_blocks": mk(
			"base_digest: "+target.digest+"\n"+
				SectionPatchPrefix+"One"+SectionPatchSuffix+"\n## One\n\nFixed one.\n"+
				SectionPatchEndMarker,
		) + "\n" + mk(
			"base_digest: "+target.digest+"\n"+
				SectionPatchPrefix+"Two"+SectionPatchSuffix+"\n## Two\n\nFixed two.\n"+
				SectionPatchEndMarker,
		),
		"unclosed_code_fence": mk(
			"base_digest: " + target.digest + "\n" +
				SectionPatchPrefix + "One" + SectionPatchSuffix + "\n## One\n\n```go\nfunc x() {}\n" +
				SectionPatchEndMarker,
		),
		"injects_same_level_heading": mk(
			"base_digest: " + target.digest + "\n" +
				SectionPatchPrefix + "One" + SectionPatchSuffix + "\n## One\n\nFixed.\n\n## Injected\n\nSneaky.\n" +
				SectionPatchEndMarker,
		),
		"injects_higher_level_heading": mk(
			"base_digest: " + target.digest + "\n" +
				SectionPatchPrefix + "One" + SectionPatchSuffix + "\n## One\n\nFixed.\n\n# Top\n\nSneaky.\n" +
				SectionPatchEndMarker,
		),
		"renames_section_heading": mk(
			"base_digest: " + target.digest + "\n" +
				SectionPatchPrefix + "One" + SectionPatchSuffix + "\n## Renamed\n\nFixed.\n" +
				SectionPatchEndMarker,
		),
		"changes_heading_level": mk(
			"base_digest: " + target.digest + "\n" +
				SectionPatchPrefix + "One" + SectionPatchSuffix + "\n### One\n\nFixed.\n" +
				SectionPatchEndMarker,
		),
	}
	for name, reply := range cases {
		t.Run(name, func(t *testing.T) {
			merged, applied, err := applySectionPatch(reply, target)
			if !applied || err == nil || merged != "" {
				t.Fatalf("%s: expected fail-closed (applied=true, err!=nil), got applied=%v err=%v merged=%q", name, applied, err, merged)
			}
		})
	}

	// Legitimate nested subsection (###) and fenced ## code sample must still succeed.
	validSub := mk(
		"base_digest: " + target.digest + "\n" +
			SectionPatchPrefix + "Two" + SectionPatchSuffix + "\n## Two\n\nUpdated body.\n\n### Details\n\n```md\n## Not A Heading\n```\n" +
			SectionPatchEndMarker,
	)
	merged, applied, err := applySectionPatch(validSub, target)
	if !applied || err != nil {
		t.Fatalf("valid subsection + fenced heading should pass: applied=%v err=%v", applied, err)
	}
	if !strings.Contains(merged, "### Details") || !strings.Contains(merged, "Body one.") || !strings.Contains(merged, "Body three.") {
		t.Fatalf("unexpected merged output:\n%s", merged)
	}
}

// Workpack C (D-03): Outer single-fence wrapped complete section patches are
// recognized cleanly, while prose quoting fenced markers remains ignored.
func TestWorkpackCFencedSectionPatchHandling(t *testing.T) {
	draft := workpackCDraft(t, "## One\n\nBody one.\n\n## Two\n\nBody two.")
	target := &targetedRepairContext{draft: draft, digest: draftDigest(draft), sections: []string{"Two"}}

	inner := BeginSectionPatchMarker + "\nbase_digest: " + target.digest + "\n" +
		SectionPatchPrefix + "Two" + SectionPatchSuffix + "\n## Two\n\nFixed cleanly.\n" +
		SectionPatchEndMarker + "\n" + EndSectionPatchMarker

	// 1. Bare ``` outer fence wrapping the whole reply.
	if merged, applied, err := applySectionPatch("```\n"+inner+"\n```", target); !applied || err != nil || !strings.Contains(merged, "Fixed cleanly.") {
		t.Fatalf("triple-backtick outer fenced patch should apply: applied=%v err=%v", applied, err)
	}

	// 2. Four-backtick outer fence containing an inner ```go code block.
	innerWithCode := BeginSectionPatchMarker + "\nbase_digest: " + target.digest + "\n" +
		SectionPatchPrefix + "Two" + SectionPatchSuffix + "\n## Two\n\n```go\nfunc ok() {}\n```\n" +
		SectionPatchEndMarker + "\n" + EndSectionPatchMarker
	if merged, applied, err := applySectionPatch("````markdown\n"+innerWithCode+"\n````", target); !applied || err != nil || !strings.Contains(merged, "func ok() {}") {
		t.Fatalf("four-backtick outer fenced patch with inner code fence should apply: applied=%v err=%v", applied, err)
	}

	// 3. Prose quoting a fenced patch example followed by a full entry -> ignore fenced example (applied=false, err=nil).
	proseWithExample := "Note: I am sending a full entry instead of a patch like:\n```\n" + inner + "\n```\n\n" +
		BeginMarker + "\n---\nid: modules/alpha\nkind: module\ntitle: Alpha\nsummary: Alpha summary.\nbasis: source\n---\n\n## One\n\nFull.\n" + EndMarker
	if _, applied, err := applySectionPatch(proseWithExample, target); applied || err != nil {
		t.Fatalf("prose-embedded fenced patch example must be ignored: applied=%v err=%v", applied, err)
	}

	// 4. Two separate fenced blocks must NOT be glued into one outer fence.
	splitBlocks := "```\n" + BeginSectionPatchMarker + "\n```\nprose\n```\n" + EndSectionPatchMarker + "\n```"
	if _, applied, err := applySectionPatch(splitBlocks, target); applied || err != nil {
		t.Fatalf("two separate fenced blocks must not be treated as one outer fence: applied=%v err=%v", applied, err)
	}
}

// Workpack C end-to-end: Merged targeted patch still undergoes full unreadSources
// verification and engine.Submit IfMatch concurrency checks.
func TestWorkpackCTargetedPatchStillEnforcesUnreadAndIfMatch(t *testing.T) {
	testenv.Isolate(t)
	dir := sampleProject(t)
	e := testenv.Open(t, dir)
	ctx := context.Background()

	seed := &knowledge.Entry{
		ID: "modules/alpha", Kind: knowledge.KindModule, Title: "Alpha", Summary: "Initial.",
		Scope: []string{"internal/alpha/"}, Basis: knowledge.BasisSource,
		Body: "## Overview\n\nSee `internal/alpha/alpha.go:1-3`.\n\n## Details\n\nSee `internal/alpha/alpha.go:1-3`.\n",
	}
	if _, err := e.Submit(ctx, []*knowledge.Entry{seed}, engine.SubmitOptions{By: "agent"}); err != nil {
		t.Fatal(err)
	}
	rev1 := e.Store.CurrentRevision("modules/alpha")

	// Rejected draft has one bad citation in Details; Overview stays valid.
	draft := workpackCDraft(t, "## Overview\n\nSee `internal/alpha/alpha.go:1-3`.\n\n## Details\n\nBad `internal/missing.go:1-2`.")
	_, target, ok := planTargetedRepair(draft, []knowledge.Issue{{
		Code: knowledge.CodeCitation, Severity: knowledge.Error, Field: "body",
		Message: "line 7: citation internal/missing.go does not resolve (no such file)",
	}})
	if !ok || target == nil {
		t.Fatal("expected targeted repair plan")
	}

	task := plan.Task{ID: "modules/alpha", Kind: knowledge.KindModule, Action: plan.ActionRefresh, Scope: []string{"internal/alpha/"}}
	exec := &ModelExecutor{Client: llm.NewClient(llm.Config{Model: "fixture"}, llm.NewMeter(llm.Budget{}))}
	r := &runner{eng: e, o: Options{Executor: exec}, rep: &Report{}, writes: newRunWrites(e, []plan.Task{task})}

	patch := BeginSectionPatchMarker + "\nbase_digest: " + target.digest + "\n" +
		SectionPatchPrefix + "Details" + SectionPatchSuffix + "\n## Details\n\nSee `internal/alpha/alpha.go:1-3`.\n" +
		SectionPatchEndMarker + "\n" + EndSectionPatchMarker

	// 1. Without reading internal/alpha/alpha.go, unreadSources must reject the merged entry.
	res, _, issues, err := r.submitAttempt(ctx, task, patch, rev1, map[string]string{}, &ReadLog{}, nil, target)
	if err == nil || (res != nil && res.Published) || !hasIssue(issues, CodeSourceUnread) {
		t.Fatalf("merged targeted patch must still enforce unreadSources: res=%+v issues=%+v err=%v", res, issues, err)
	}

	// 2. With read evidence present, a stale IfMatch revision must still fail with ErrConflict.
	log := &ReadLog{}
	alphaData, err := e.Root.ReadFile("internal/alpha/alpha.go", e.Root.MaxReadBytes)
	if err != nil {
		t.Fatal(err)
	}
	log.Note("internal/alpha/alpha.go", alphaData)
	res2, _, _, err2 := r.submitAttempt(ctx, task, patch, "stale-revision", map[string]string{}, log, nil, target)
	if !errors.Is(err2, store.ErrConflict) || (res2 != nil && res2.Published) {
		t.Fatalf("merged targeted patch must still enforce IfMatch: res=%+v err=%v", res2, err2)
	}

	// 3. With both valid read evidence and fresh IfMatch revision, submit succeeds and preserves front matter + Overview verbatim.
	res3, _, issues3, err3 := r.submitAttempt(ctx, task, patch, rev1, map[string]string{}, log, nil, target)
	if err3 != nil || res3 == nil || !res3.Published {
		t.Fatalf("valid targeted patch submit failed: res=%+v issues=%+v err=%v", res3, issues3, err3)
	}
	got, err := e.Item("modules/alpha")
	if err != nil {
		t.Fatal(err)
	}
	if got.Entry.Summary != "Alpha summary." || !strings.Contains(got.Entry.Body, "## Overview\n\nSee `internal/alpha/alpha.go:1-3`.") {
		t.Fatalf("front matter or untouched section was altered: %+v", got.Entry)
	}
}
