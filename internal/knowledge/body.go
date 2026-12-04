package knowledge

import (
	"fmt"
	"net"
	"regexp"
	"strings"
	"unicode"
)

// Section is one heading-delimited part of an entry body.
type Section struct {
	// Anchor is a GitHub-style slug, unique within the body ("" for the
	// preamble before the first heading).
	Anchor  string `json:"anchor"`
	Heading string `json:"heading"`
	Level   int    `json:"level"`
	// StartLine and EndLine are 1-based, inclusive, within the body.
	StartLine int    `json:"startLine"`
	EndLine   int    `json:"endLine"`
	Text      string `json:"-"`
}

var headingRe = regexp.MustCompile(`^(#{1,6})[ \t]+(.+?)[ \t#]*$`)

// Sections splits a body at ATX headings outside fenced code blocks. A
// section runs until the next heading of the same or a higher level.
func Sections(body string) []Section {
	lines := strings.Split(body, "\n")
	type head struct {
		line, level int
		text        string
	}
	var heads []head
	fence := ""
	for i, l := range lines {
		t := strings.TrimSpace(l)
		if f := fenceMarker(t); f != "" {
			switch {
			case fence == "":
				fence = f
			case strings.HasPrefix(t, fence):
				fence = ""
			}
			continue
		}
		if fence != "" {
			continue
		}
		if m := headingRe.FindStringSubmatch(l); m != nil {
			heads = append(heads, head{line: i + 1, level: len(m[1]), text: strings.TrimSpace(m[2])})
		}
	}
	seen := map[string]int{}
	var out []Section
	if len(heads) == 0 || heads[0].line > 1 {
		end := len(lines)
		if len(heads) > 0 {
			end = heads[0].line - 1
		}
		if strings.TrimSpace(strings.Join(lines[:end], "\n")) != "" {
			out = append(out, Section{StartLine: 1, EndLine: end, Text: strings.Join(lines[:end], "\n")})
		}
	}
	for i, h := range heads {
		end := len(lines)
		for _, next := range heads[i+1:] {
			if next.level <= h.level {
				end = next.line - 1
				break
			}
		}
		anchor := Anchor(h.text)
		if n := seen[anchor]; n > 0 {
			seen[anchor] = n + 1
			anchor = fmt.Sprintf("%s-%d", anchor, n)
		} else {
			seen[anchor] = 1
		}
		out = append(out, Section{
			Anchor: anchor, Heading: h.text, Level: h.level,
			StartLine: h.line, EndLine: end,
			Text: strings.Join(lines[h.line-1:end], "\n"),
		})
	}
	return out
}

func fenceMarker(t string) string {
	switch {
	case strings.HasPrefix(t, "```"):
		return "```"
	case strings.HasPrefix(t, "~~~"):
		return "~~~"
	}
	return ""
}

// UnclosedFence returns the body line of a code fence that is never closed,
// or 0. Markdown treats everything after such a fence as code, so later
// headings and citations would silently disappear.
func UnclosedFence(body string) int {
	fence, open := "", 0
	for i, l := range strings.Split(body, "\n") {
		t := strings.TrimSpace(l)
		if f := fenceMarker(t); f != "" {
			switch {
			case fence == "":
				fence, open = f, i+1
			case strings.HasPrefix(t, fence):
				fence = ""
			}
		}
	}
	if fence == "" {
		return 0
	}
	return open
}

// Anchor converts a heading to a GitHub-compatible slug: lower case, letters,
// digits, '-' and '_' kept, spaces become '-', everything else dropped.
func Anchor(heading string) string {
	var b strings.Builder
	for _, r := range strings.ToLower(heading) {
		switch {
		case unicode.IsLetter(r) || unicode.IsDigit(r) || r == '-' || r == '_':
			b.WriteRune(r)
		case r == ' ':
			b.WriteByte('-')
		}
	}
	return b.String()
}

// Citation is a source reference found in a body.
type Citation struct {
	Path  string
	Lines Lines
	// Line is the body line it appears on (1-based).
	Line int
	// Explicit is true when the citation carried a line range or was a
	// Markdown link; such a citation must resolve, a bare code span need not.
	Explicit bool
}

var (
	// path[:12[-40]] where path has a '/' or a '.'.
	citeRe = regexp.MustCompile(`^([\p{L}\p{N}_.@+\-][\p{L}\p{N}_./@+\-]*?)(?::L?(\d+)(?:-L?(\d+))?)?$`)
	linkRe = regexp.MustCompile(`\[[^\]\n]*\]\(([^)\s]+)\)`)
	// path#L12-L40 or path#L12 in a link target.
	linkTargetRe = regexp.MustCompile(`^([^#?]+?)(?:#L(\d+)(?:-L?(\d+))?)?$`)
	// printf-style format verbs (e.g. %s, %d, %02d, %+v) distinguish template
	// strings such as `%s.md` from literal file paths.
	printfVerbRe = regexp.MustCompile(`%[+\-#0-9.]*[vTtbcdoqxXUeEfFgGspw]`)
)

// Citations extracts file references from a body: code spans such as
// `internal/store/store.go:40-88` and relative Markdown links such as
// [store](internal/store/store.go#L40-L88). Fenced code is ignored, Markdown
// link syntax inside inline code spans is treated as literal code rather than
// a link, template placeholders (such as `%s.md` or `<id>.md`) are skipped,
// and bare single-segment dotfiles without a line range (such as
// `.rwikiignore` or `.gitignore`) are treated as ordinary prose unless cited
// explicitly with a line range, link, or header source entry.
// The result may include names that are not files; the caller resolves them.
func Citations(body string) []Citation {
	var out []Citation
	fence := ""
	for i, l := range strings.Split(body, "\n") {
		t := strings.TrimSpace(l)
		if f := fenceMarker(t); f != "" {
			switch {
			case fence == "":
				fence = f
			case strings.HasPrefix(t, fence):
				fence = ""
			}
			continue
		}
		if fence != "" {
			continue
		}
		spans, outside := splitInlineCodeSpans(l)
		for _, m := range linkRe.FindAllStringSubmatch(outside, -1) {
			target := m[1]
			if strings.Contains(target, "://") || strings.HasPrefix(target, "mailto:") || strings.HasPrefix(target, "#") {
				continue
			}
			lm := linkTargetRe.FindStringSubmatch(target)
			if lm == nil {
				continue
			}
			p := strings.TrimPrefix(lm[1], "./")
			if p == "" || isTemplatePath(p) {
				continue
			}
			c := Citation{Path: p, Line: i + 1, Explicit: true}
			c.Lines = rangeOf(lm[2], lm[3])
			out = append(out, c)
		}
		for _, span := range spans {
			cm := citeRe.FindStringSubmatch(strings.TrimSpace(span))
			if cm == nil {
				continue
			}
			p := strings.TrimPrefix(cm[1], "./")
			if !strings.ContainsAny(p, "/.") || strings.HasSuffix(p, ".") || strings.HasPrefix(p, "..") || isTemplatePath(p) {
				continue
			}
			// Skip IP:port (e.g. 127.0.0.1:8080) and network host:port
			// (e.g. nacos.internal:8848, api.example.com:443) code spans so
			// ordinary service endpoints are not misclassified as unresolved
			// source citations.
			if isNetworkHostPort(p, cm[2], cm[3]) {
				continue
			}
			c := Citation{Path: p, Line: i + 1, Lines: rangeOf(cm[2], cm[3])}
			c.Explicit = !c.Lines.IsZero()
			if !c.Explicit && strings.HasPrefix(p, ".") && !strings.Contains(p, "/") {
				continue
			}
			out = append(out, c)
		}
	}
	return out
}

// splitInlineCodeSpans extracts Markdown inline code spans (`...`, “...“)
// from a single line and returns both their inner text and the line with those
// code spans replaced by spaces so link scanning ignores code literals such as
// `[%s](%s.md)`.
func splitInlineCodeSpans(line string) (spans []string, outside string) {
	if !strings.ContainsRune(line, '`') {
		return nil, line
	}
	var out strings.Builder
	out.Grow(len(line))
	n := len(line)
	for i := 0; i < n; {
		if line[i] != '`' {
			out.WriteByte(line[i])
			i++
			continue
		}
		openLen := 0
		for i+openLen < n && line[i+openLen] == '`' {
			openLen++
		}
		closeIdx := findClosingBackticks(line, i+openLen, openLen)
		if closeIdx < 0 {
			out.WriteString(line[i : i+openLen])
			i += openLen
			continue
		}
		content := line[i+openLen : closeIdx]
		if len(content) >= 2 && content[0] == ' ' && content[len(content)-1] == ' ' && strings.Trim(content, " ") != "" {
			content = content[1 : len(content)-1]
		}
		spans = append(spans, content)
		for k := i; k < closeIdx+openLen; k++ {
			out.WriteByte(' ')
		}
		i = closeIdx + openLen
	}
	return spans, out.String()
}

func findClosingBackticks(s string, start, count int) int {
	n := len(s)
	for i := start; i < n; {
		if s[i] != '`' {
			i++
			continue
		}
		run := 0
		for i+run < n && s[i+run] == '`' {
			run++
		}
		if run == count {
			return i
		}
		i += run
	}
	return -1
}

// IsEntryIDLink reports whether target looks like a cross-reference to another
// RepoWiki knowledge entry id (e.g. `modules/fsx`, `architecture`,
// `decisions/0008-rwiki-cli-and-runtime-namespace`) rather than a repository
// source file path. Only extensionless valid entry ids matching RepoWiki's
// standard singleton ids or kind prefixes qualify.
func IsEntryIDLink(target string) bool {
	if !ValidID(target) {
		return false
	}
	base := target
	if i := strings.LastIndexByte(target, '/'); i >= 0 {
		base = target[i+1:]
	}
	if strings.ContainsRune(base, '.') {
		return false
	}
	switch target {
	case "overview", "architecture", "testing":
		return true
	}
	for _, prefix := range []string{
		"modules/", "workflows/", "interfaces/", "invariants/",
		"decisions/", "troubleshooting/", "lessons/",
	} {
		if strings.HasPrefix(target, prefix) && len(target) > len(prefix) {
			return true
		}
	}
	return false
}

// isTemplatePath reports whether p contains format verbs, placeholder
// delimiters, or glob wildcards rather than a literal project path.
func isNetworkHostPort(p, from, to string) bool {
	if from == "" || to != "" || strings.Contains(p, "/") {
		return false
	}
	if net.ParseIP(p) != nil {
		return true
	}
	lower := strings.ToLower(p)
	for _, suffix := range []string{".localhost", ".local", ".internal", ".svc", ".cluster", ".com", ".cn", ".net", ".org"} {
		if strings.HasSuffix(lower, suffix) {
			return true
		}
	}
	return false
}

func isTemplatePath(p string) bool {
	if strings.ContainsAny(p, "*?<>{}$") {
		return true
	}
	return printfVerbRe.MatchString(p)
}

func rangeOf(from, to string) Lines {
	if from == "" {
		return Lines{}
	}
	spec := from
	if to != "" {
		spec += "-" + to
	}
	l, err := ParseLines(spec)
	if err != nil {
		return Lines{}
	}
	return l
}
