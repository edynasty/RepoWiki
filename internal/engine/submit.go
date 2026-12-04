package engine

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/edynasty/RepoWiki/internal/evidence"
	"github.com/edynasty/RepoWiki/internal/knowledge"
	"github.com/edynasty/RepoWiki/internal/store"
)

// SubmitOptions controls Submit.
type SubmitOptions struct {
	// By records the author: "human", "agent:<name>" or "embedded:<model>".
	By string
	// Run links the entries to a generation run.
	Run string
	// Curated marks new entries unmanaged: RepoWiki will flag them when
	// stale but never rewrite them automatically.
	Curated bool
	// Force allows replacing an unmanaged (curated) entry.
	Force bool
	// AllowConfirmed accepts basis "confirmed". Only set it when a maintainer
	// explicitly confirmed the content.
	AllowConfirmed bool
	// DryRun validates and stamps without publishing.
	DryRun bool
	// IfMatch makes publication conditional: for each listed id the entry
	// must still have this revision (store.Revision; "" = absent), so work
	// based on an older version cannot overwrite a newer one.
	IfMatch map[string]string
	// ReadHashes holds the content hash of each file as the author read it.
	// A cited file that changed since is rejected: the entry would claim
	// freshness for content its author never saw.
	ReadHashes map[string]string
	// AuthorizeSources validates executor authorization against the exact
	// stamped source versions that would be published.
	AuthorizeSources func(*knowledge.Entry) []knowledge.Issue
}

// SubmitItem is the outcome for one entry.
type SubmitItem struct {
	ID        string            `json:"id"`
	Action    string            `json:"action"` // created, updated, unchanged, rejected
	Freshness evidence.State    `json:"freshness,omitempty"`
	Sources   int               `json:"sources"`
	Issues    []knowledge.Issue `json:"issues,omitempty"`
	// Written is the expected physical state of a newly published file.
	Written store.EntryState `json:"-"`
}

// SubmitResult reports a submission. Nothing is published unless every
// entry is accepted.
type SubmitResult struct {
	Items       []SubmitItem `json:"items"`
	Published   bool         `json:"published"`
	Publication string       `json:"publication,omitempty"`
}

// ParseSubmission reads entries from a Markdown entry file or JSON (one
// entry object, an array, or {"entries": [...]}).
func ParseSubmission(data []byte) ([]*knowledge.Entry, error) {
	trimmed := bytes.TrimSpace(bytes.TrimPrefix(data, []byte("\xef\xbb\xbf")))
	if len(trimmed) == 0 {
		return nil, &Error{Code: CodeInvalidInput, Msg: "empty submission"}
	}
	if trimmed[0] != '{' && trimmed[0] != '[' {
		e, err := knowledge.Parse(trimmed)
		if err != nil {
			return nil, &Error{Code: CodeInvalidInput, Msg: err.Error(), Hint: "an entry starts with a YAML header between --- lines; see: rwiki help entry"}
		}
		return []*knowledge.Entry{e}, nil
	}
	// Decode exactly one complete JSON value: trailing text after the value
	// is rejected rather than silently ignored. The shape is decided from
	// the value itself, so whitespace and key order do not matter.
	var raw json.RawMessage
	if err := json.Unmarshal(trimmed, &raw); err != nil {
		return nil, &Error{Code: CodeInvalidInput, Msg: "invalid JSON submission: " + err.Error()}
	}
	switch trimmed[0] {
	case '[':
		var list []*knowledge.Entry
		if err := decodeJSON(raw, &list); err != nil {
			return nil, &Error{Code: CodeInvalidInput, Msg: "invalid JSON entries: " + err.Error()}
		}
		if err := requireEntries(list); err != nil {
			return nil, err
		}
		return list, nil
	case '{':
		var keys map[string]json.RawMessage
		if err := json.Unmarshal(raw, &keys); err != nil {
			return nil, &Error{Code: CodeInvalidInput, Msg: "invalid JSON submission: " + err.Error()}
		}
		if _, ok := keys["entries"]; ok {
			var wrapper struct {
				Entries []*knowledge.Entry `json:"entries"`
			}
			if err := decodeJSON(raw, &wrapper); err != nil {
				return nil, &Error{Code: CodeInvalidInput, Msg: "invalid JSON submission: " + err.Error()}
			}
			if err := requireEntries(wrapper.Entries); err != nil {
				return nil, err
			}
			return wrapper.Entries, nil
		}
		var e knowledge.Entry
		if err := decodeJSON(raw, &e); err != nil {
			return nil, &Error{Code: CodeInvalidInput, Msg: "invalid JSON entry: " + err.Error()}
		}
		return []*knowledge.Entry{&e}, nil
	}
	return nil, &Error{Code: CodeInvalidInput, Msg: "invalid JSON submission"}
}

// decodeJSON decodes one object strictly: unknown fields are errors, so a
// misspelled field cannot be published as a silent default.
func decodeJSON(raw json.RawMessage, v any) error {
	d := json.NewDecoder(bytes.NewReader(raw))
	d.DisallowUnknownFields()
	return d.Decode(v)
}

// requireEntries rejects a JSON null element: it decodes to a nil entry,
// which would otherwise be skipped without a trace.
func requireEntries(list []*knowledge.Entry) error {
	for _, e := range list {
		if e == nil {
			return &Error{Code: CodeInvalidInput, Msg: "invalid JSON entries: null is not an entry"}
		}
	}
	return nil
}

// DefaultID derives the conventional id for an entry without one.
func DefaultID(k knowledge.Kind, title string) string {
	slug := knowledge.Slugify(title)
	switch k {
	case knowledge.KindOverview, knowledge.KindArchitecture:
		return string(k)
	case knowledge.KindTesting:
		if slug == "" || slug == "testing" {
			return "testing"
		}
		return "testing/" + slug
	case knowledge.KindTroubleshooting:
		return "troubleshooting/" + slug
	}
	return string(k) + "s/" + slug
}

// Submit validates, stamps and publishes entries as one publication.
func (e *Engine) Submit(ctx context.Context, entries []*knowledge.Entry, o SubmitOptions) (*SubmitResult, error) {
	if err := e.load(); err != nil {
		return nil, err
	}
	if len(entries) == 0 {
		return nil, &Error{Code: CodeInvalidInput, Msg: "no entries in submission"}
	}
	if o.By == "" {
		o.By = "agent"
	}
	head := ""
	if e.P.Git != nil {
		head = e.P.Git.Head(ctx)
	}
	now := time.Now().UTC().Format(time.RFC3339)
	res := &SubmitResult{}
	var changes []store.Change
	seen := map[string]bool{}
	rejected := false
	related := &relatedResolver{e: e, ctx: ctx, extra: func(id string) bool { return idIn(id, entries) }}
	for _, en := range entries {
		if en == nil {
			continue
		}
		normalize(en)
		if en.ID == "" && en.Kind.Valid() && strings.TrimSpace(en.Title) != "" {
			en.ID = DefaultID(en.Kind, en.Title)
		}
		item := SubmitItem{ID: en.ID}
		reject := func(is ...knowledge.Issue) {
			item.Action = "rejected"
			item.Issues = append(item.Issues, is...)
		}
		// Stamp first: it folds body citations into the sources, which the
		// structural rules (for example "basis source needs a file source")
		// must see. It only reads files through the policy-checked root.
		issues := knowledge.Issues(e.checker.Stamp(ctx, en))
		issues = append(issues, knowledge.ValidateStructure(en, "")...)
		if !issues.HasErrors() && o.AuthorizeSources != nil {
			issues = append(issues, o.AuthorizeSources(en)...)
		}
		item.Issues = append(item.Issues, issues...)
		if issues.HasErrors() {
			item.Action = "rejected"
		}
		for _, s := range en.Sources {
			if want, ok := o.ReadHashes[s.Path]; ok && s.Hash != "" && s.Hash != want {
				reject(knowledge.Issue{Code: CodeSourceChanged, Severity: knowledge.Error, Field: "sources",
					Message: s.Path + " changed after it was read; read it again"})
			}
		}
		if seen[en.ID] {
			reject(knowledge.Issue{Code: knowledge.CodeDuplicate, Severity: knowledge.Error, Field: "id", Message: "the submission contains this id twice"})
		}
		seen[en.ID] = true
		if en.Basis == knowledge.BasisConfirmed && !o.AllowConfirmed {
			reject(knowledge.Issue{Code: knowledge.CodeBasis, Severity: knowledge.Error, Field: "basis",
				Message: "basis confirmed needs --confirmed (only when a maintainer explicitly confirmed this content)"})
		}
		var prev *Item
		if p, ok := e.byID[en.ID]; ok && p.Err == nil {
			prev = p
		}
		if prev != nil {
			// A refresh keeps the existing management decision, so the
			// comparison below sees the value that would be published.
			en.Managed = prev.Entry.Managed
		} else {
			// Knowledge a person submits is curated: attribution and the
			// occasional rewriting of knowledge must not be conflated, so
			// --by human protects a new entry exactly as --curated does.
			en.Managed = !o.Curated && o.By != "human"
		}
		same := prev != nil && sameContent(prev.Entry, en)
		if prev != nil && !prev.Entry.Managed && !o.Force && !same {
			// An identical resubmission changes nothing, so it is not a
			// replacement of curated knowledge and needs no --force.
			reject(knowledge.Issue{Code: CodeConflict, Severity: knowledge.Error, Field: "id",
				Message: "entry " + en.ID + " is curated (managed: false); pass --force to replace it"})
		}
		for _, r := range en.Related {
			if !related.known(r) {
				item.Issues = append(item.Issues, knowledge.Issue{Code: knowledge.CodeRelated, Severity: knowledge.Warning, Field: "related", Message: "related entry " + r + " does not exist"})
			}
		}
		if item.Action == "rejected" {
			rejected = true
			res.Items = append(res.Items, item)
			continue
		}
		en.Schema = knowledge.SchemaVersion
		origin := &knowledge.Origin{By: o.By, Run: o.Run, Commit: head, At: now}
		if same {
			item.Action = "unchanged"
		} else if prev != nil {
			item.Action = "updated"
		} else {
			item.Action = "created"
		}
		if item.Action == "unchanged" {
			en.Origin = prev.Entry.Origin
		} else {
			en.Origin = origin
		}
		data, err := knowledge.Render(en)
		if err != nil {
			return nil, err
		}
		if item.Action != "unchanged" && len(data) > store.MaxEntryBytes {
			reject(knowledge.Issue{Code: "entry_too_large", Severity: knowledge.Error, Field: "entry",
				Message: fmt.Sprintf("rendered entry is %d bytes (limit %d); split the entry", len(data), store.MaxEntryBytes)})
			rejected = true
			res.Items = append(res.Items, item)
			continue
		}
		item.Sources = len(en.Sources)
		item.Freshness = e.checker.Check(ctx, en).State
		if item.Action != "unchanged" {
			item.Written = store.PublishedEntryState(data)
		}
		res.Items = append(res.Items, item)
		if item.Action != "unchanged" {
			c := store.Change{ID: en.ID, Data: data}
			if rev, ok := o.IfMatch[en.ID]; ok {
				c.Check = &rev
			}
			changes = append(changes, c)
		}
	}
	if rejected || o.DryRun || len(changes) == 0 {
		if rejected {
			return res, &Error{Code: CodeValidation, Msg: "submission rejected; nothing was published", Hint: "fix the listed issues and submit again"}
		}
		return res, nil
	}
	id, err := e.Store.Publish(changes)
	if err != nil {
		return res, err
	}
	res.Published = true
	res.Publication = id
	e.Reset()
	return res, nil
}

// Delete removes entries in one publication.
func (e *Engine) Delete(ctx context.Context, ids []string, force bool) (string, error) {
	if err := e.load(); err != nil {
		return "", err
	}
	var changes []store.Change
	for _, id := range ids {
		it, ok := e.byID[id]
		if !ok {
			return "", &Error{Code: CodeNotFound, Msg: "no knowledge entry " + id}
		}
		if it.Err == nil && !it.Entry.Managed && !force {
			return "", &Error{Code: CodeConflict, Msg: "entry " + id + " is curated (managed: false)", Hint: "pass --force to delete it"}
		}
		changes = append(changes, store.Change{ID: id})
	}
	pub, err := e.Store.Publish(changes)
	if err == nil {
		e.Reset()
	}
	return pub, err
}

func normalize(en *knowledge.Entry) {
	en.ID = strings.TrimSpace(en.ID)
	en.Title = strings.TrimSpace(en.Title)
	en.Summary = strings.TrimSpace(en.Summary)
	en.Body = strings.TrimSpace(en.Body)
	en.Kind = knowledge.Kind(strings.ToLower(strings.TrimSpace(string(en.Kind))))
	en.Basis = knowledge.Basis(strings.ToLower(strings.TrimSpace(string(en.Basis))))
	if en.Basis == "" {
		en.Basis = knowledge.BasisInferred
	}
	en.Tags = dedupe(en.Tags, strings.ToLower)
	en.Related = dedupe(en.Related, strings.TrimSpace)
	en.Scope = dedupe(en.Scope, strings.TrimSpace)
	// Hashes and anchors are computed here, never accepted from a submitter.
	for i := range en.Sources {
		en.Sources[i].Hash, en.Sources[i].Anchor = "", ""
		en.Sources[i].Path = strings.TrimPrefix(strings.TrimSpace(en.Sources[i].Path), "./")
	}
	en.ScopeState = nil
	en.Origin = nil
}

func dedupe(in []string, f func(string) string) []string {
	seen := map[string]bool{}
	var out []string
	for _, s := range in {
		s = strings.TrimSpace(f(s))
		if s != "" && !seen[s] {
			seen[s] = true
			out = append(out, s)
		}
	}
	return out
}

func idIn(id string, entries []*knowledge.Entry) bool {
	for _, e := range entries {
		if e != nil && e.ID == id {
			return true
		}
	}
	return false
}

// sameContent compares everything except provenance.
func sameContent(a, b *knowledge.Entry) bool {
	ca, cb := *a, *b
	ca.Origin, cb.Origin = nil, nil
	ra, err1 := knowledge.Render(&ca)
	rb, err2 := knowledge.Render(&cb)
	return err1 == nil && err2 == nil && bytes.Equal(ra, rb)
}

// FormatIssues renders issues for messages.
func FormatIssues(is []knowledge.Issue) string {
	var b strings.Builder
	for _, i := range is {
		fmt.Fprintf(&b, "  - %s\n", i)
	}
	return b.String()
}
