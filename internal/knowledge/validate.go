package knowledge

import (
	"fmt"
	"strings"
	"unicode/utf8"

	"github.com/edynasty/RepoWiki/internal/fsx"
	"github.com/edynasty/RepoWiki/internal/secrets"
)

// Severity of a validation issue.
type Severity string

// Severities.
const (
	Error   Severity = "error"
	Warning Severity = "warning"
)

// Issue codes are part of the CLI contract.
const (
	CodeSchema         = "schema_unsupported"
	CodeID             = "id_invalid"
	CodeIDPath         = "id_path_mismatch"
	CodeKind           = "kind_invalid"
	CodeTitle          = "title_invalid"
	CodeSummary        = "summary_invalid"
	CodeBody           = "body_invalid"
	CodeBodyLarge      = "body_too_large"
	CodeBasis          = "basis_invalid"
	CodeDecisionBasis  = "decision_needs_record"
	CodeSourceRequired = "source_required"
	CodeSourceInvalid  = "source_invalid"
	CodeSourceMissing  = "source_missing"
	CodeSourceExcluded = "source_excluded"
	CodeSourceLines    = "source_lines_out_of_range"
	CodeCitation       = "citation_unresolved"
	CodeScope          = "scope_invalid"
	CodeScopeEmpty     = "scope_matches_nothing"
	CodeRelated        = "related_invalid"
	CodeTags           = "tags_invalid"
	CodeConflict       = "merge_conflict_markers"
	CodeSecret         = "secret_detected"
	CodeParse          = "parse_failed"
	CodeDuplicate      = "id_duplicate"
	CodeUnhashed       = "source_unhashed"
)

// Issue is one validation finding.
type Issue struct {
	Code     string   `json:"code"`
	Severity Severity `json:"severity"`
	Field    string   `json:"field,omitempty"`
	Message  string   `json:"message"`
}

func (i Issue) String() string {
	if i.Field != "" {
		return fmt.Sprintf("%s %s (%s): %s", i.Severity, i.Code, i.Field, i.Message)
	}
	return fmt.Sprintf("%s %s: %s", i.Severity, i.Code, i.Message)
}

// Limits on entry size. Entries are meant to be read piecemeal by agents; a
// huge entry defeats progressive loading.
const (
	MaxTitleRunes   = 120
	MaxSummaryRunes = 600
	MaxTags         = 16
	WarnBodyBytes   = 24 << 10
	MaxBodyBytes    = 128 << 10
	MaxSources      = 128
)

// Issues is a list of findings.
type Issues []Issue

// HasErrors reports whether any issue is an error.
func (is Issues) HasErrors() bool {
	for _, i := range is {
		if i.Severity == Error {
			return true
		}
	}
	return false
}

func (is *Issues) add(sev Severity, code, field, format string, args ...any) {
	*is = append(*is, Issue{Code: code, Severity: sev, Field: field, Message: fmt.Sprintf(format, args...)})
}

// ValidateStructure checks everything that does not need the project files.
// wantID is the id implied by the file path ("" to skip that check).
func ValidateStructure(e *Entry, wantID string) Issues {
	var is Issues
	if e.Schema != 0 && e.Schema != SchemaVersion {
		is.add(Error, CodeSchema, "schema", "entry schema %d is not supported (this build reads %d)", e.Schema, SchemaVersion)
	}
	switch {
	case !ValidID(e.ID):
		is.add(Error, CodeID, "id", "%q is not a valid id (lowercase segments of a-z, 0-9, '-', '_' or '.', joined by '/')", e.ID)
	case wantID != "" && e.ID != wantID:
		is.add(Error, CodeIDPath, "id", "id %q does not match its file path (expected %q)", e.ID, wantID)
	}
	if !e.Kind.Valid() {
		is.add(Error, CodeKind, "kind", "unknown kind %q", e.Kind)
	}
	if t := strings.TrimSpace(e.Title); t == "" || utf8.RuneCountInString(t) > MaxTitleRunes || strings.Contains(t, "\n") {
		is.add(Error, CodeTitle, "title", "title must be one line of 1-%d characters", MaxTitleRunes)
	}
	if s := strings.TrimSpace(e.Summary); s == "" || utf8.RuneCountInString(s) > MaxSummaryRunes {
		is.add(Error, CodeSummary, "summary", "summary must be 1-%d characters", MaxSummaryRunes)
	} else if strings.Contains(s, "\n\n") {
		is.add(Warning, CodeSummary, "summary", "summary should be a single paragraph")
	}
	body := strings.TrimSpace(e.Body)
	switch {
	case body == "":
		is.add(Error, CodeBody, "body", "body is empty")
	case len(body) > MaxBodyBytes:
		is.add(Error, CodeBodyLarge, "body", "body is %d bytes (limit %d); split the entry", len(body), MaxBodyBytes)
	case len(body) > WarnBodyBytes:
		is.add(Warning, CodeBodyLarge, "body", "body is %d bytes; entries over %d bytes load poorly in agent context", len(body), WarnBodyBytes)
	}
	if hasConflictMarkers(e.Body) {
		is.add(Error, CodeConflict, "body", "body contains unresolved merge conflict markers")
	}
	if n := UnclosedFence(e.Body); n > 0 {
		is.add(Error, CodeBody, "body", "the code fence opened at body line %d is never closed; everything after it would be hidden from sections and citations", n)
	}
	if !e.Basis.Valid() {
		is.add(Error, CodeBasis, "basis", "basis must be source, documented, confirmed or inferred (got %q)", e.Basis)
	}
	if e.Kind == KindDecision && e.Basis != BasisDocumented && e.Basis != BasisConfirmed {
		is.add(Error, CodeDecisionBasis, "basis",
			"a decision must rest on a record (basis documented, citing an ADR/design doc/commit) or on a maintainer's confirmation (basis confirmed); intent must not be inferred from code")
	}
	paths := 0
	if len(e.Sources) > MaxSources {
		is.add(Error, CodeSourceInvalid, "sources", "too many sources (%d, limit %d)", len(e.Sources), MaxSources)
	}
	for i, s := range e.Sources {
		field := fmt.Sprintf("sources[%d]", i)
		set := 0
		for _, v := range []string{s.Path, s.URL, s.Note} {
			if v != "" {
				set++
			}
		}
		if set != 1 {
			is.add(Error, CodeSourceInvalid, field, "a source sets exactly one of path, url or note")
			continue
		}
		if s.Path != "" {
			c, err := fsx.Clean(s.Path)
			if err != nil || c == "." || c != s.Path {
				is.add(Error, CodeSourceInvalid, field, "path %q must be a clean, repository-relative, slash-separated file path", s.Path)
				continue
			}
			paths++
		} else if !s.Lines.IsZero() {
			is.add(Error, CodeSourceInvalid, field, "lines only apply to a path source")
		}
		if s.URL != "" && !strings.HasPrefix(s.URL, "https://") && !strings.HasPrefix(s.URL, "http://") {
			is.add(Error, CodeSourceInvalid, field, "url must be http(s)")
		}
	}
	switch e.Basis {
	case BasisSource, BasisDocumented:
		if paths == 0 && e.Basis == BasisSource {
			is.add(Error, CodeSourceRequired, "sources", "basis %q needs at least one file source", e.Basis)
		}
		if e.Basis == BasisDocumented && len(e.Sources) == 0 {
			is.add(Error, CodeSourceRequired, "sources", "basis documented needs the document it was taken from")
		}
	case BasisInferred:
		if len(e.Sources) == 0 {
			is.add(Warning, CodeSourceRequired, "sources", "no sources: freshness cannot be tracked and readers cannot verify it")
		}
	}
	for i, g := range e.Scope {
		if _, err := fsx.CompileGlob(g); err != nil {
			is.add(Error, CodeScope, fmt.Sprintf("scope[%d]", i), "%v", err)
		}
	}
	for i, r := range e.Related {
		if !ValidID(r) || r == e.ID {
			is.add(Error, CodeRelated, fmt.Sprintf("related[%d]", i), "%q is not a valid related id", r)
		}
	}
	if len(e.Tags) > MaxTags {
		is.add(Error, CodeTags, "tags", "at most %d tags", MaxTags)
	}
	for i, t := range e.Tags {
		if t == "" || len(t) > 40 || strings.ContainsAny(t, " \t\n,") {
			is.add(Error, CodeTags, fmt.Sprintf("tags[%d]", i), "tag %q must be a short word without spaces or commas", t)
		}
	}
	// Scan the whole entry, not just title/summary/body: a credential can
	// arrive in a source note or URL, a tag, a scope, a related id or the
	// origin, and the rendered file is what a reader or model would receive.
	for _, f := range secrets.Scan(secretText(e)) {
		is.add(Error, CodeSecret, "entry", "possible credential (%s) %s; remove it", f.Rule, f.Redacted)
	}
	return is
}

// secretText joins every field a submitter controls, one per line, so the
// scan sees each value whole (a rendered YAML header may wrap long values
// across lines). RepoWiki-written fields (hashes, anchors, scope_state) are
// computed from file contents and cannot carry a credential.
func secretText(e *Entry) string {
	var b strings.Builder
	for _, v := range []string{e.ID, string(e.Kind), e.Title, e.Summary, e.Body} {
		b.WriteString(v)
		b.WriteByte('\n')
	}
	for _, list := range [][]string{e.Tags, e.Scope, e.Related} {
		for _, v := range list {
			b.WriteString(v)
			b.WriteByte('\n')
		}
	}
	for _, s := range e.Sources {
		for _, v := range []string{s.URL, s.Note, s.Path} {
			b.WriteString(v)
			b.WriteByte('\n')
		}
	}
	if e.Origin != nil {
		for _, v := range []string{e.Origin.By, e.Origin.Run, e.Origin.Commit, e.Origin.At} {
			b.WriteString(v)
			b.WriteByte('\n')
		}
	}
	return b.String()
}

// hasConflictMarkers looks for a git conflict block. A lone "=======" is a
// valid Setext heading underline, so both outer markers are required.
func hasConflictMarkers(body string) bool {
	var open, closed bool
	for _, l := range strings.Split(body, "\n") {
		open = open || strings.HasPrefix(l, "<<<<<<< ")
		closed = closed || strings.HasPrefix(l, ">>>>>>> ")
	}
	return open && closed
}
