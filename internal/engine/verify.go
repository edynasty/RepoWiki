package engine

import (
	"context"

	"github.com/edynasty/RepoWiki/internal/evidence"
	"github.com/edynasty/RepoWiki/internal/knowledge"
)

// VerifyIssue is an issue tied to an entry.
type VerifyIssue struct {
	ID string `json:"id"`
	knowledge.Issue
}

// EntryState is an entry with its freshness, for status-like lists.
type EntryState struct {
	ID           string          `json:"id"`
	Title        string          `json:"title,omitempty"`
	Freshness    evidence.State  `json:"freshness"`
	Managed      bool            `json:"managed"`
	StaleSources []string        `json:"staleSources,omitempty"`
	Drift        *evidence.Drift `json:"drift,omitempty"`
}

// VerifyResult reports structural and evidence problems.
type VerifyResult struct {
	Checked  int           `json:"checked"`
	Errors   int           `json:"errors"`
	Warnings int           `json:"warnings"`
	Counts   Counts        `json:"counts"`
	Stale    []EntryState  `json:"stale,omitempty"`
	Unknown  []EntryState  `json:"unknown,omitempty"`
	Issues   []VerifyIssue `json:"issues,omitempty"`
}

// Verify checks every entry (or the given ids): the file parses, the header
// is valid, every cited path exists and is allowed, line ranges are inside
// their files, body citations resolve, and related ids exist. Freshness is
// reported separately: stale knowledge is expected after code changes and is
// not an integrity error.
func (e *Engine) Verify(ctx context.Context, ids []string) (*VerifyResult, error) {
	if err := e.load(); err != nil {
		return nil, err
	}
	want := map[string]bool{}
	for _, id := range ids {
		if _, ok := e.byID[id]; !ok {
			return nil, &Error{Code: CodeNotFound, Msg: "no knowledge entry " + id}
		}
		want[id] = true
	}
	res := &VerifyResult{}
	related := &relatedResolver{e: e, ctx: ctx}
	add := func(id string, is knowledge.Issue) {
		res.Issues = append(res.Issues, VerifyIssue{ID: id, Issue: is})
		if is.Severity == knowledge.Error {
			res.Errors++
		} else {
			res.Warnings++
		}
	}
	if len(want) == 0 {
		for _, f := range e.invalid {
			add(f, knowledge.Issue{Code: knowledge.CodeIDPath, Severity: knowledge.Error, Message: "file name is not a valid entry id"})
		}
	}
	for _, it := range e.items {
		if len(want) > 0 && !want[it.ID] {
			continue
		}
		res.Checked++
		if it.Err != nil {
			add(it.ID, knowledge.Issue{Code: knowledge.CodeParse, Severity: knowledge.Error, Message: it.Err.Error()})
			continue
		}
		for _, is := range knowledge.ValidateStructure(it.Entry, it.ID) {
			add(it.ID, is)
		}
		// Verification is stateless: it resolves references through the same
		// freshness rules retrieval uses (a relocated block counts at its
		// anchor-found lines) and reports integrity issues only. Evidence
		// that resolved once and has since changed or disappeared is
		// staleness below, not an error, for header sources and folded body
		// citations alike.
		for _, is := range e.checker.Resolve(it.Entry) {
			add(it.ID, is)
		}
		for _, s := range it.Entry.Sources {
			if s.Path != "" && s.Hash == "" {
				add(it.ID, knowledge.Issue{Code: knowledge.CodeUnhashed, Severity: knowledge.Warning, Field: "sources",
					Message: s.Ref() + " has no recorded version, so its freshness is unknown; resubmit the entry"})
			}
		}
		for _, r := range it.Entry.Related {
			if !related.known(r) {
				add(it.ID, knowledge.Issue{Code: knowledge.CodeRelated, Severity: knowledge.Warning, Field: "related", Message: "related entry " + r + " does not exist"})
			}
		}
		f := e.Freshness(ctx, it)
		st := EntryState{ID: it.ID, Title: it.Entry.Title, Freshness: f.State, Managed: it.Entry.Managed, StaleSources: f.StaleSources(), Drift: f.Drift}
		switch f.State {
		case evidence.Stale:
			res.Stale = append(res.Stale, st)
		case evidence.Unknown:
			res.Unknown = append(res.Unknown, st)
		}
	}
	res.Counts = e.counts(ctx)
	return res, nil
}
