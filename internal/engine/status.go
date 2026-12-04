package engine

import (
	"context"
	"strings"

	"github.com/edynasty/RepoWiki/internal/evidence"
	"github.com/edynasty/RepoWiki/internal/knowledge"
)

// StatusResult is the knowledge health report.
type StatusResult struct {
	Project   ProjectInfo   `json:"project"`
	Knowledge Counts        `json:"knowledge"`
	Stale     []EntryState  `json:"stale,omitempty"`
	Unknown   []string      `json:"unknown,omitempty"`
	Invalid   []VerifyIssue `json:"invalid,omitempty"`
	// Uncommitted lists entries made stale by uncommitted work-tree changes
	// (the "agent finished but did not commit" case).
	Uncommitted []string     `json:"uncommitted,omitempty"`
	Dirty       int          `json:"dirtyFiles,omitempty"`
	Plan        *PlanSummary `json:"plan,omitempty"`
	Hooks       any          `json:"hooks,omitempty"`
	Pending     int          `json:"pendingEvents,omitempty"`
	Next        []string     `json:"next,omitempty"`
}

// PlanSummary counts outstanding knowledge work.
type PlanSummary struct {
	Missing int `json:"missing"`
	Stale   int `json:"stale"`
	Drifted int `json:"drifted"`
}

// Status reports freshness of every entry and what needs attention.
func (e *Engine) Status(ctx context.Context) (*StatusResult, error) {
	res := &StatusResult{Project: e.Info(ctx)}
	if !e.P.Initialized {
		res.Next = []string{"rwiki init"}
		return res, nil
	}
	if err := e.load(); err != nil {
		return nil, err
	}
	res.Knowledge = e.counts(ctx)
	dirty := map[string]bool{}
	if e.P.Git != nil {
		if changes, err := e.P.Git.Status(ctx); err == nil {
			prefix := e.P.RelRoot()
			if prefix != "" {
				prefix += "/"
			}
			for _, c := range changes {
				if p, ok := strings.CutPrefix(c.Path, prefix); ok && !strings.HasPrefix(p, ".rwiki/") {
					dirty[p] = true
				}
			}
			res.Dirty = len(dirty)
		}
	}
	for _, f := range e.invalid {
		res.Invalid = append(res.Invalid, VerifyIssue{ID: f, Issue: issue("id_invalid", "file name is not a valid entry id")})
	}
	for _, it := range e.items {
		if it.Err != nil {
			res.Invalid = append(res.Invalid, VerifyIssue{ID: it.ID, Issue: issue("parse_failed", it.Err.Error())})
			continue
		}
		f := e.Freshness(ctx, it)
		switch f.State {
		case evidence.Stale:
			res.Stale = append(res.Stale, EntryState{ID: it.ID, Title: it.Entry.Title, Freshness: f.State, Managed: it.Entry.Managed, StaleSources: f.StaleSources(), Drift: f.Drift})
			for _, s := range f.StaleSources() {
				if dirty[strings.SplitN(s, ":", 2)[0]] {
					res.Uncommitted = append(res.Uncommitted, it.ID)
					break
				}
			}
		case evidence.Unknown:
			res.Unknown = append(res.Unknown, it.ID)
		}
	}
	switch {
	case res.Knowledge.Total == 0:
		res.Next = append(res.Next, "rwiki generate   (or let your agent write entries: rwiki plan, then rwiki submit)")
	case len(res.Stale) > 0:
		res.Next = append(res.Next, "rwiki update     (or see 'rwiki sources <id> --diff', edit 'rwiki read <id> --editable' and submit it)")
	}
	if len(res.Invalid) > 0 {
		res.Next = append(res.Next, "rwiki verify")
	}
	return res, nil
}

func issue(code, msg string) knowledge.Issue {
	return knowledge.Issue{Code: code, Severity: knowledge.Error, Message: msg}
}
