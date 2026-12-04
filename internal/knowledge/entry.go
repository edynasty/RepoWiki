// Package knowledge defines RepoWiki's knowledge contract: typed entries
// stored as Markdown files with a YAML header, their identity rules and their
// structural validation. The format is RepoWiki's own (see
// docs/KNOWLEDGE_MODEL.md); nothing here depends on a model or an agent.
package knowledge

import (
	"bytes"
	"errors"
	"fmt"
	"regexp"
	"sort"
	"strconv"
	"strings"

	yaml "go.yaml.in/yaml/v3"
)

// SchemaVersion is the entry format version this build writes and reads.
const SchemaVersion = 1

// Kind classifies an entry.
type Kind string

// Entry kinds. The set is closed: an unknown kind is a validation error.
const (
	KindOverview        Kind = "overview"
	KindArchitecture    Kind = "architecture"
	KindModule          Kind = "module"
	KindInterface       Kind = "interface"
	KindWorkflow        Kind = "workflow"
	KindInvariant       Kind = "invariant"
	KindDecision        Kind = "decision"
	KindTesting         Kind = "testing"
	KindTroubleshooting Kind = "troubleshooting"
	KindLesson          Kind = "lesson"
)

// Kinds lists every kind in presentation order with a one-line purpose.
var Kinds = []struct {
	Kind    Kind
	Purpose string
}{
	{KindOverview, "what the project is, its stack and its main parts"},
	{KindArchitecture, "system structure, module boundaries and main data flows"},
	{KindModule, "one module's responsibility, key files and mechanisms"},
	{KindInterface, "a public API, CLI, protocol or cross-module contract"},
	{KindWorkflow, "an important runtime or business flow, step by step"},
	{KindInvariant, "a rule the code must keep true, and where it is enforced"},
	{KindDecision, "a confirmed design decision and its recorded rationale"},
	{KindTesting, "how the project is tested and how to verify a change"},
	{KindTroubleshooting, "a known failure mode and how to diagnose it"},
	{KindLesson, "a verified engineering lesson learned while working here"},
}

// Valid reports whether k is a known kind.
func (k Kind) Valid() bool {
	for _, x := range Kinds {
		if x.Kind == k {
			return true
		}
	}
	return false
}

// Basis says what an entry's claims rest on. It never upgrades by itself:
// only a person (or an agent acting on a person's explicit statement) may mark
// an entry confirmed.
type Basis string

// Basis values.
const (
	// BasisSource: derived from the project's own code and config, with
	// citations a reader can verify.
	BasisSource Basis = "source"
	// BasisDocumented: taken from design docs, ADRs, READMEs or similar
	// project prose. Such text may describe intent or history, not behaviour.
	BasisDocumented Basis = "documented"
	// BasisConfirmed: a maintainer confirmed it (decisions, conventions).
	BasisConfirmed Basis = "confirmed"
	// BasisInferred: synthesised by a model without direct citation support.
	BasisInferred Basis = "inferred"
)

// Valid reports whether b is a known basis.
func (b Basis) Valid() bool {
	switch b {
	case BasisSource, BasisDocumented, BasisConfirmed, BasisInferred:
		return true
	}
	return false
}

// Lines is an inclusive, 1-based line range. The zero value means "whole file".
type Lines struct {
	From, To int
}

// IsZero reports whether no range is set.
func (l Lines) IsZero() bool { return l.From == 0 && l.To == 0 }

// String renders "12" or "12-40".
func (l Lines) String() string {
	if l.IsZero() {
		return ""
	}
	if l.From == l.To {
		return strconv.Itoa(l.From)
	}
	return fmt.Sprintf("%d-%d", l.From, l.To)
}

// ParseLines parses "12" or "12-40".
func ParseLines(s string) (Lines, error) {
	s = strings.TrimSpace(strings.TrimPrefix(s, "L"))
	if s == "" {
		return Lines{}, nil
	}
	a, b, ok := strings.Cut(s, "-")
	from, err := strconv.Atoi(strings.TrimPrefix(strings.TrimSpace(a), "L"))
	if err != nil {
		return Lines{}, fmt.Errorf("invalid line range %q", s)
	}
	to := from
	if ok {
		to, err = strconv.Atoi(strings.TrimPrefix(strings.TrimSpace(b), "L"))
		if err != nil {
			return Lines{}, fmt.Errorf("invalid line range %q", s)
		}
	}
	if from < 1 || to < from {
		return Lines{}, fmt.Errorf("invalid line range %q", s)
	}
	return Lines{From: from, To: to}, nil
}

// MarshalYAML renders the range as a string.
func (l Lines) MarshalYAML() (any, error) { return l.String(), nil }

// UnmarshalYAML accepts 12, "12" or "12-40".
func (l *Lines) UnmarshalYAML(n *yaml.Node) error {
	v, err := ParseLines(n.Value)
	if err != nil {
		return err
	}
	*l = v
	return nil
}

// MarshalJSON renders the range as a string.
func (l Lines) MarshalJSON() ([]byte, error) { return []byte(strconv.Quote(l.String())), nil }

// UnmarshalJSON accepts "12", "12-40" or 12.
func (l *Lines) UnmarshalJSON(data []byte) error {
	v, err := ParseLines(strings.Trim(string(data), `"`))
	if err != nil {
		return err
	}
	*l = v
	return nil
}

// Source is one piece of evidence. Exactly one of Path, URL or Note is set.
// Hash and Anchor are written by RepoWiki, never trusted from a submitter.
type Source struct {
	Path   string `yaml:"path,omitempty" json:"path,omitempty"`
	Lines  Lines  `yaml:"lines,omitempty" json:"lines,omitzero"`
	Hash   string `yaml:"hash,omitempty" json:"hash,omitempty"`
	Anchor string `yaml:"anchor,omitempty" json:"anchor,omitempty"`
	URL    string `yaml:"url,omitempty" json:"url,omitempty"`
	Note   string `yaml:"note,omitempty" json:"note,omitempty"`
}

// Ref renders "path", "path:12-40", the URL or the note.
func (s Source) Ref() string {
	switch {
	case s.Path != "" && !s.Lines.IsZero():
		return s.Path + ":" + s.Lines.String()
	case s.Path != "":
		return s.Path
	case s.URL != "":
		return s.URL
	default:
		return s.Note
	}
}

// Origin records who produced the current version of an entry.
type Origin struct {
	// By is "embedded:<model>", "agent:<name>" or "human".
	By string `yaml:"by" json:"by"`
	// Run is the generation run that wrote it, if any.
	Run string `yaml:"run,omitempty" json:"run,omitempty"`
	// Commit is HEAD when the entry was written, used to diff its sources later.
	Commit string `yaml:"commit,omitempty" json:"commit,omitempty"`
	// At is an RFC 3339 timestamp.
	At string `yaml:"at,omitempty" json:"at,omitempty"`
}

// ScopeState records the file membership of an entry's scope when it was
// written, so added or removed files can be detected later.
type ScopeState struct {
	Files int    `yaml:"files" json:"files"`
	Hash  string `yaml:"hash" json:"hash"`
}

// Entry is one knowledge entry: a YAML header plus a Markdown body.
type Entry struct {
	Schema  int      `yaml:"schema" json:"schema"`
	ID      string   `yaml:"id" json:"id"`
	Kind    Kind     `yaml:"kind" json:"kind"`
	Title   string   `yaml:"title" json:"title"`
	Summary string   `yaml:"summary" json:"summary"`
	Tags    []string `yaml:"tags,omitempty" json:"tags,omitempty"`
	// Scope lists the path globs the entry is responsible for. It drives
	// coverage and "files were added or removed here" drift detection.
	Scope   []string `yaml:"scope,omitempty" json:"scope,omitempty"`
	Sources []Source `yaml:"sources,omitempty" json:"sources,omitempty"`
	Related []string `yaml:"related,omitempty" json:"related,omitempty"`
	Basis   Basis    `yaml:"basis" json:"basis"`
	// Managed entries may be rewritten by RepoWiki when they go stale.
	// Unmanaged entries (curated by people) are only ever flagged.
	Managed    bool        `yaml:"managed" json:"managed"`
	Origin     *Origin     `yaml:"origin,omitempty" json:"origin,omitempty"`
	ScopeState *ScopeState `yaml:"scope_state,omitempty" json:"scopeState,omitempty"`

	Body string `yaml:"-" json:"body,omitempty"`
}

// ErrNoHeader reports a file without a YAML header.
var ErrNoHeader = errors.New("missing YAML header (the file must start with ---)")

// Parse reads an entry file.
func Parse(data []byte) (*Entry, error) {
	data = bytes.TrimPrefix(data, []byte("\xef\xbb\xbf"))
	// CRLF, and stray CRs before a line feed, become LF, so a rendered entry
	// parses back to the same text.
	for bytes.Contains(data, []byte("\r\n")) {
		data = bytes.ReplaceAll(data, []byte("\r\n"), []byte("\n"))
	}
	if !bytes.HasPrefix(data, []byte("---\n")) {
		return nil, ErrNoHeader
	}
	rest := data[4:]
	end := bytes.Index(rest, []byte("\n---\n"))
	var header, body []byte
	switch {
	case end >= 0:
		header, body = rest[:end], rest[end+5:]
	case bytes.HasSuffix(rest, []byte("\n---")):
		header, body = rest[:len(rest)-4], nil
	default:
		return nil, errors.New("unterminated YAML header (missing closing ---)")
	}
	var e Entry
	dec := yaml.NewDecoder(bytes.NewReader(header))
	dec.KnownFields(true)
	if err := dec.Decode(&e); err != nil {
		return nil, fmt.Errorf("invalid YAML header: %s%s", fileLines(err.Error()), yamlHint(err, header))
	}
	e.Body = strings.TrimLeft(string(body), "\n")
	return &e, nil
}

var (
	yamlColonError = regexp.MustCompile(`^yaml: line (\d+): mapping values are not allowed`)
	yamlLine       = regexp.MustCompile(`\bline (\d+):`)
)

// fileLines renumbers the "line N:" references of a YAML error, which count
// from the first header line, as lines of the entry file (the opening --- is
// file line 1), so one message never mixes two numberings.
func fileLines(msg string) string {
	return yamlLine.ReplaceAllStringFunc(msg, func(s string) string {
		n, _ := strconv.Atoi(yamlLine.FindStringSubmatch(s)[1])
		return fmt.Sprintf("file line %d:", n+1)
	})
}

// yamlHint explains the most common header mistake, an unquoted value that
// contains ": ", naming the field to quote.
func yamlHint(err error, header []byte) string {
	m := yamlColonError.FindStringSubmatch(err.Error())
	if m == nil {
		return ""
	}
	n, _ := strconv.Atoi(m[1])
	field := "title"
	if lines := strings.Split(string(header), "\n"); n >= 1 && n <= len(lines) {
		if k, _, ok := strings.Cut(strings.TrimSpace(lines[n-1]), ":"); ok && k != "" && !strings.ContainsAny(k, " \t") {
			field = k
		}
	}
	return fmt.Sprintf(`; quote values that contain ": ", for example %s: "Decision: use Go"`, field)
}

// Render writes the canonical file form. Field order is fixed so a rewrite of
// an unchanged entry is byte-identical.
func Render(e *Entry) ([]byte, error) {
	c := *e
	if c.Schema == 0 {
		c.Schema = SchemaVersion
	}
	var buf bytes.Buffer
	buf.WriteString("---\n")
	enc := yaml.NewEncoder(&buf)
	enc.SetIndent(2)
	if err := enc.Encode(&c); err != nil {
		return nil, err
	}
	if err := enc.Close(); err != nil {
		return nil, err
	}
	buf.WriteString("---\n\n")
	body := strings.TrimSpace(c.Body)
	if body != "" {
		buf.WriteString(body)
		buf.WriteString("\n")
	}
	return buf.Bytes(), nil
}

// idPattern: lowercase segments of [a-z0-9] joined by '-', '_' or '.', separated by '/'.
var idPattern = regexp.MustCompile(`^[a-z0-9]+(?:[-_.][a-z0-9]+)*(?:/[a-z0-9]+(?:[-_.][a-z0-9]+)*)*$`)

// MaxIDLength bounds an entry id.
const MaxIDLength = 120

// ValidID reports whether id is a well-formed entry id.
func ValidID(id string) bool {
	return len(id) <= MaxIDLength && idPattern.MatchString(id)
}

// FileName maps an id to its path inside the knowledge directory.
func FileName(id string) string { return id + ".md" }

// IDFromFile maps a knowledge-directory-relative path back to an id.
func IDFromFile(rel string) (string, bool) {
	if !strings.HasSuffix(rel, ".md") {
		return "", false
	}
	id := strings.TrimSuffix(rel, ".md")
	return id, ValidID(id)
}

// Slugify turns a title or path into an id segment.
func Slugify(s string) string {
	var b strings.Builder
	dash := false
	for _, r := range strings.ToLower(s) {
		switch {
		case r >= 'a' && r <= 'z', r >= '0' && r <= '9':
			b.WriteRune(r)
			dash = false
		default:
			if b.Len() > 0 && !dash {
				b.WriteByte('-')
				dash = true
			}
		}
	}
	out := strings.Trim(b.String(), "-")
	if len(out) > 60 {
		out = strings.Trim(out[:60], "-")
	}
	return out
}

// SourcePaths returns the distinct file paths an entry cites, sorted.
func (e *Entry) SourcePaths() []string {
	seen := map[string]bool{}
	var out []string
	for _, s := range e.Sources {
		if s.Path != "" && !seen[s.Path] {
			seen[s.Path] = true
			out = append(out, s.Path)
		}
	}
	sort.Strings(out)
	return out
}
