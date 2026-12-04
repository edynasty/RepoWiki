package generate

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"regexp"
	"sort"
	"strconv"
	"strings"

	"github.com/edynasty/RepoWiki/internal/knowledge"
	"github.com/edynasty/RepoWiki/internal/observe"
)

// Section patch markers enable targeted local repair of specific body sections
// while keeping YAML front matter and untouched sections byte-identical.
const (
	BeginSectionPatchMarker = "=== BEGIN RWIKI SECTION PATCH ==="
	EndSectionPatchMarker   = "=== END RWIKI SECTION PATCH ==="
	SectionPatchPrefix      = "=== SECTION: "
	SectionPatchSuffix      = " ==="
	SectionPatchEndMarker   = "=== END SECTION ==="
)

// preNormalizeEntry performs lossless, semantically-unique normalization on a
// parsed draft before validation and submission:
//   - strips leading "./" and whitespace from header source paths,
//   - deduplicates exact duplicate header source records (preserving order).
//
// It never invents evidence, alters prose, or weakens validation rules.
func preNormalizeEntry(en *knowledge.Entry) {
	if en == nil || len(en.Sources) == 0 {
		return
	}
	type sourceKey struct {
		path string
		from int
		to   int
		url  string
		note string
	}
	seen := make(map[sourceKey]bool, len(en.Sources))
	out := make([]knowledge.Source, 0, len(en.Sources))
	for _, s := range en.Sources {
		s.Path = strings.TrimPrefix(strings.TrimSpace(s.Path), "./")
		s.URL = strings.TrimSpace(s.URL)
		s.Note = strings.TrimSpace(s.Note)
		k := sourceKey{path: s.Path, from: s.Lines.From, to: s.Lines.To, url: s.URL, note: s.Note}
		if seen[k] {
			continue
		}
		seen[k] = true
		out = append(out, s)
	}
	en.Sources = out
}

// uniqueIssueCodes returns sorted, sanitized validation issue codes for
// structured observability without leaking repository or model text.
func uniqueIssueCodes(issues []knowledge.Issue) []string {
	if len(issues) == 0 {
		return nil
	}
	seen := make(map[string]bool, len(issues))
	out := make([]string, 0, len(issues))
	for _, is := range issues {
		code := observe.SafeLabel(is.Code)
		if code == "" || seen[code] {
			continue
		}
		seen[code] = true
		out = append(out, code)
	}
	sort.Strings(out)
	return out
}

// draftDigest computes a deterministic 16-hex digest over the draft's canonical
// text to bind targeted section patches to the exact rejected draft.
func draftDigest(en *knowledge.Entry) string {
	if en == nil {
		return ""
	}
	data, err := knowledge.Render(en)
	if err != nil {
		return ""
	}
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:8])
}

var bodyLinePrefixRe = regexp.MustCompile(`^line (\d+): `)

// targetedRepairContext holds a rejected draft snapshot eligible for targeted
// section-level repair.
type targetedRepairContext struct {
	draft    *knowledge.Entry
	digest   string
	sections []string
}

// planTargetedRepair inspects a rejected draft and its blocking issues. When
// every blocking error is strictly localized to a proper subset of named
// Markdown body sections, it returns a targeted section-patch feedback string
// and context; otherwise ok is false and the caller uses normal full-entry repair.
func planTargetedRepair(draft *knowledge.Entry, issues []knowledge.Issue) (string, *targetedRepairContext, bool) {
	if draft == nil || len(issues) == 0 {
		return "", nil, false
	}
	secs := knowledge.Sections(draft.Body)
	if len(secs) < 2 {
		return "", nil, false
	}
	// Require unique non-empty headings among named sections so patch targets
	// can never be ambiguous.
	headingCount := map[string]int{}
	for _, s := range secs {
		if s.Heading != "" {
			headingCount[s.Heading]++
		}
	}
	bodyCites := knowledge.Citations(draft.Body)

	affectedOrder := []string{}
	affectedSet := map[string]bool{}
	addSectionByLine := func(line int) bool {
		for _, s := range secs {
			if line >= s.StartLine && line <= s.EndLine {
				if s.Heading == "" || headingCount[s.Heading] != 1 {
					return false
				}
				if !affectedSet[s.Heading] {
					affectedSet[s.Heading] = true
					affectedOrder = append(affectedOrder, s.Heading)
				}
				return true
			}
		}
		return false
	}

	blocking := 0
	for _, is := range issues {
		if is.Severity != knowledge.Error {
			continue
		}
		blocking++
		switch is.Code {
		case CodeSourceUnread, knowledge.CodeCitation, knowledge.CodeSourceLines, knowledge.CodeSourceMissing, knowledge.CodeSourceExcluded:
			// Must map either via explicit body line prefix ("line N: ...") or
			// via matching body citations for the offending path.
			if m := bodyLinePrefixRe.FindStringSubmatch(is.Message); m != nil {
				n, err := strconv.Atoi(m[1])
				if err != nil || !addSectionByLine(n) {
					return "", nil, false
				}
				continue
			}
			// Check whether the offending source appears only in body citations
			// (not exclusively in YAML front matter).
			path := extractLeadingPath(is.Message)
			if path == "" || isHeaderOnlySource(draft, path) {
				return "", nil, false
			}
			matched := false
			for _, ct := range bodyCites {
				if ct.Path == path {
					if !addSectionByLine(ct.Line) {
						return "", nil, false
					}
					matched = true
				}
			}
			if !matched {
				return "", nil, false
			}
		default:
			// Structural, front-matter, secret, size, or conflict errors always
			// fall back to full-entry repair.
			return "", nil, false
		}
	}
	if blocking == 0 || len(affectedOrder) == 0 || len(affectedOrder) >= len(secs) {
		return "", nil, false
	}
	digest := draftDigest(draft)
	if digest == "" {
		return "", nil, false
	}
	var b strings.Builder
	b.WriteString("Targeted repair available: only these body section(s) need changes: ")
	b.WriteString(strings.Join(affectedOrder, ", "))
	b.WriteString(".\nTo keep all other sections untouched, you may reply with ONLY the corrected section(s) in this exact format:\n")
	b.WriteString(BeginSectionPatchMarker + "\n")
	b.WriteString("base_digest: " + digest + "\n")
	for _, h := range affectedOrder {
		b.WriteString(SectionPatchPrefix + h + SectionPatchSuffix + "\n")
		b.WriteString("<heading line and corrected section body>\n")
		b.WriteString(SectionPatchEndMarker + "\n")
	}
	b.WriteString(EndSectionPatchMarker + "\n")
	b.WriteString("Alternatively, you may still reply with the complete corrected entry between " + BeginMarker + " and " + EndMarker + ".")
	return b.String(), &targetedRepairContext{draft: draft, digest: digest, sections: affectedOrder}, true
}

func extractLeadingPath(msg string) string {
	// Handles messages like:
	// - "internal/foo.go:10-20 includes unread lines ..."
	// - "internal/foo.go was not read in this task; ..."
	// - "internal/foo.go does not exist ..."
	fields := strings.Fields(msg)
	if len(fields) == 0 {
		return ""
	}
	tok := strings.TrimPrefix(fields[0], "./")
	if i := strings.IndexByte(tok, ':'); i > 0 {
		tok = tok[:i]
	}
	if strings.ContainsAny(tok, "/.") {
		return tok
	}
	return ""
}

func isHeaderOnlySource(draft *knowledge.Entry, path string) bool {
	for _, s := range draft.Sources {
		if strings.TrimPrefix(strings.TrimSpace(s.Path), "./") == path {
			return true
		}
	}
	return false
}

var patchHeadingRe = regexp.MustCompile(`^(#{1,6})[ \t]+(.+?)[ \t#]*$`)

// applySectionPatch detects a targeted section patch block in reply, verifies
// its base_digest against target.digest and enforces the planned target.sections
// whitelist, parses with a strict finite-state machine, splices ONLY the patched
// section(s) into a copy of target.draft (preserving YAML front matter and
// untouched sections verbatim), and returns the merged full entry Markdown.
//
// If reply does not contain a top-level BeginSectionPatchMarker (or a single
// outer-fenced complete section patch), applied is false and the caller falls
// back to ExtractEntry(reply). Any malformed or out-of-scope patch fails closed
// with applied=true and err!=nil so the caller never silently falls back.
func applySectionPatch(reply string, target *targetedRepairContext) (merged string, applied bool, err error) {
	if target == nil || target.draft == nil {
		return "", false, nil
	}
	s := strings.ReplaceAll(reply, "\r\n", "\n")
	s = strings.ReplaceAll(s, "\r", "\n")
	lines := strings.Split(s, "\n")

	lines, _ = unwrapOuterSectionPatchFence(lines)

	startIdx, endIdx, blockErr := findSectionPatchBlock(lines)
	if blockErr != nil {
		return "", true, blockErr
	}
	if startIdx < 0 {
		return "", false, nil
	}

	var gotDigest string
	seenDigest := false
	patches := map[string]string{}
	var patchOrder []string

	i := startIdx + 1
	for i < endIdx {
		trimmed := strings.TrimSpace(lines[i])
		if trimmed == "" {
			i++
			continue
		}
		if strings.HasPrefix(trimmed, "base_digest:") {
			if seenDigest {
				return "", true, fmt.Errorf("%w: duplicate base_digest in section patch", errDraftFormat)
			}
			seenDigest = true
			gotDigest = strings.TrimSpace(strings.TrimPrefix(trimmed, "base_digest:"))
			i++
			continue
		}
		if strings.HasPrefix(trimmed, SectionPatchPrefix) && strings.HasSuffix(trimmed, SectionPatchSuffix) {
			heading := strings.TrimSpace(strings.TrimSuffix(strings.TrimPrefix(trimmed, SectionPatchPrefix), SectionPatchSuffix))
			if heading == "" {
				return "", true, fmt.Errorf("%w: empty section heading in patch", errDraftFormat)
			}
			secEnd, secErr := findSectionPatchEnd(lines, i+1, endIdx, heading)
			if secErr != nil {
				return "", true, secErr
			}
			if _, dup := patches[heading]; dup {
				return "", true, fmt.Errorf("%w: duplicate section patch for %q", errDraftFormat, heading)
			}
			patches[heading] = strings.TrimSpace(strings.Join(lines[i+1:secEnd], "\n"))
			patchOrder = append(patchOrder, heading)
			i = secEnd + 1
			continue
		}
		return "", true, fmt.Errorf("%w: unexpected line in section patch: %q", errDraftFormat, trimmed)
	}

	if !seenDigest || gotDigest != target.digest {
		return "", true, fmt.Errorf("%w: section patch base_digest mismatch (got %q, expected %q)", errDraftFormat, gotDigest, target.digest)
	}
	if len(patchOrder) == 0 {
		return "", true, fmt.Errorf("%w: section patch contains no sections", errDraftFormat)
	}

	// Workpack C (D-01): Enforce planned target.sections whitelist strictly so
	// a patch can never modify an unplanned section.
	allowed := make(map[string]bool, len(target.sections))
	for _, h := range target.sections {
		if h != "" {
			allowed[h] = true
		}
	}

	// Verify all headings are planned and map uniquely to existing sections in target.draft.Body.
	secs := knowledge.Sections(target.draft.Body)
	byHeading := map[string]knowledge.Section{}
	counts := map[string]int{}
	for _, sec := range secs {
		if sec.Heading != "" {
			counts[sec.Heading]++
			byHeading[sec.Heading] = sec
		}
	}
	type replacement struct {
		startLine int
		endLine   int
		text      string
	}
	var reps []replacement
	for _, h := range patchOrder {
		if !allowed[h] {
			return "", true, fmt.Errorf("%w: section %q is outside planned repair sections", errDraftFormat, h)
		}
		if counts[h] != 1 {
			return "", true, fmt.Errorf("%w: section %q is missing or ambiguous in rejected draft", errDraftFormat, h)
		}
		sec := byHeading[h]
		bodyText := patches[h]
		if bodyText == "" {
			return "", true, fmt.Errorf("%w: section patch for %q is empty", errDraftFormat, h)
		}
		if knowledge.UnclosedFence(bodyText) != 0 || hasUnclosedFence(bodyText) {
			return "", true, fmt.Errorf("%w: section patch for %q contains an unclosed code fence", errDraftFormat, h)
		}
		// Validate heading match or prepend the exact original heading if omitted.
		firstLine := strings.SplitN(bodyText, "\n", 2)[0]
		if m := patchHeadingRe.FindStringSubmatch(firstLine); m != nil {
			if len(m[1]) != sec.Level || strings.TrimSpace(m[2]) != sec.Heading {
				return "", true, fmt.Errorf("%w: section patch heading mismatch for %q", errDraftFormat, h)
			}
		} else if strings.HasPrefix(strings.TrimSpace(firstLine), "#") {
			return "", true, fmt.Errorf("%w: malformed heading in section patch for %q", errDraftFormat, h)
		} else {
			bodyText = strings.Repeat("#", sec.Level) + " " + sec.Heading + "\n\n" + bodyText
		}
		// Reject any injected same-level or higher-level heading outside fences
		// that would split or hijack neighboring sections.
		repSecs := knowledge.Sections(bodyText)
		if len(repSecs) == 0 || repSecs[0].StartLine != 1 || repSecs[0].Level != sec.Level || repSecs[0].Heading != sec.Heading {
			return "", true, fmt.Errorf("%w: section patch for %q altered its section heading", errDraftFormat, h)
		}
		for k := 1; k < len(repSecs); k++ {
			if repSecs[k].Level <= sec.Level {
				return "", true, fmt.Errorf("%w: section patch for %q injects same- or higher-level heading %q", errDraftFormat, h, repSecs[k].Heading)
			}
		}
		reps = append(reps, replacement{startLine: sec.StartLine, endLine: sec.EndLine, text: bodyText})
	}
	// Reject overlapping replacements (e.g. patching both a parent ## and child ###).
	sort.Slice(reps, func(i, j int) bool { return reps[i].startLine < reps[j].startLine })
	for k := 1; k < len(reps); k++ {
		if reps[k].startLine <= reps[k-1].endLine {
			return "", true, fmt.Errorf("%w: overlapping section patches are not allowed", errDraftFormat)
		}
	}

	// Splice replacements from bottom to top so line numbers stay exact.
	bodyLines := strings.Split(target.draft.Body, "\n")
	for k := len(reps) - 1; k >= 0; k-- {
		r := reps[k]
		repLines := strings.Split(r.text, "\n")
		// Preserve trailing blank line separation when original section had one.
		if r.endLine < len(bodyLines) && len(repLines) > 0 && strings.TrimSpace(repLines[len(repLines)-1]) != "" {
			repLines = append(repLines, "")
		}
		next := make([]string, 0, len(bodyLines)-(r.endLine-r.startLine+1)+len(repLines))
		next = append(next, bodyLines[:r.startLine-1]...)
		next = append(next, repLines...)
		next = append(next, bodyLines[r.endLine:]...)
		bodyLines = next
	}

	cp := *target.draft
	cp.Body = strings.TrimSpace(strings.Join(bodyLines, "\n"))
	cp.Sources = append([]knowledge.Source(nil), target.draft.Sources...)
	cp.ScopeState = nil
	cp.Origin = nil
	rendered, err := knowledge.Render(&cp)
	if err != nil {
		return "", true, errors.Join(errDraftFormat, err)
	}
	return string(rendered), true, nil
}

// unwrapOuterSectionPatchFence safely unwraps a reply that is wrapped in ONE
// outer Markdown code fence whose entire inner body is a complete section patch
// block (BEGIN ... SECTION ... END). Replies with prose outside the fence or
// fenced marker examples without a section block are left untouched so fenced
// examples in prose remain ignored.
func unwrapOuterSectionPatchFence(lines []string) ([]string, bool) {
	first, last := 0, len(lines)-1
	for first <= last && strings.TrimSpace(lines[first]) == "" {
		first++
	}
	for last >= first && strings.TrimSpace(lines[last]) == "" {
		last--
	}
	if last-first < 3 {
		return lines, false
	}
	ch, fLen, ok := parseFenceOpen(lines[first])
	if !ok || !isFenceClose(lines[last], ch, fLen) {
		return lines, false
	}
	inner := lines[first+1 : last]
	inFirst, inLast := 0, len(inner)-1
	for inFirst <= inLast && strings.TrimSpace(inner[inFirst]) == "" {
		inFirst++
	}
	for inLast >= inFirst && strings.TrimSpace(inner[inLast]) == "" {
		inLast--
	}
	if inFirst >= inLast ||
		strings.TrimSpace(inner[inFirst]) != BeginSectionPatchMarker ||
		strings.TrimSpace(inner[inLast]) != EndSectionPatchMarker {
		return lines, false
	}
	hasSection := false
	nestedFence := false
	var nCh byte
	var nLen int
	for _, l := range inner[inFirst+1 : inLast] {
		if nestedFence {
			if isFenceClose(l, nCh, nLen) {
				nestedFence = false
			}
			continue
		}
		if isFenceClose(l, ch, fLen) {
			// Outer fence closed prematurely (e.g. two separate fenced blocks).
			return lines, false
		}
		if oc, ol, isOpen := parseFenceOpen(l); isOpen {
			// Require unambiguous nesting (different fence char, shorter fence,
			// or non-empty info string) so a bare closing fence is never misread.
			trimmed := strings.TrimSpace(l)
			info := strings.TrimSpace(trimmed[ol:])
			if oc == ch && ol >= fLen && info == "" {
				return lines, false
			}
			nestedFence, nCh, nLen = true, oc, ol
			continue
		}
		t := strings.TrimSpace(l)
		if strings.HasPrefix(t, SectionPatchPrefix) && strings.HasSuffix(t, SectionPatchSuffix) {
			hasSection = true
		}
	}
	if nestedFence || !hasSection {
		return lines, false
	}
	return inner[inFirst : inLast+1], true
}

func findSectionPatchBlock(lines []string) (startIdx, endIdx int, err error) {
	startIdx, endIdx = -1, -1
	var begins, ends []int
	inFence := false
	var fChar byte
	var fLen int
	for i, l := range lines {
		if inFence {
			if isFenceClose(l, fChar, fLen) {
				inFence = false
			}
			continue
		}
		if ch, n, ok := parseFenceOpen(l); ok {
			inFence, fChar, fLen = true, ch, n
			continue
		}
		switch strings.TrimSpace(l) {
		case BeginSectionPatchMarker:
			begins = append(begins, i)
		case EndSectionPatchMarker:
			ends = append(ends, i)
		}
	}
	if len(begins) == 0 {
		return -1, -1, nil
	}
	if len(begins) > 1 || len(ends) > 1 {
		return -1, -1, fmt.Errorf("%w: multiple section patch blocks are not allowed", errDraftFormat)
	}
	if len(ends) == 0 || ends[0] < begins[0] {
		return -1, -1, fmt.Errorf("%w: section patch was truncated before %s", errDraftFormat, EndSectionPatchMarker)
	}
	return begins[0], ends[0], nil
}

func findSectionPatchEnd(lines []string, from, limit int, heading string) (int, error) {
	inFence := false
	var fChar byte
	var fLen int
	for i := from; i < limit; i++ {
		if inFence {
			if isFenceClose(lines[i], fChar, fLen) {
				inFence = false
			}
			continue
		}
		if ch, n, ok := parseFenceOpen(lines[i]); ok {
			inFence, fChar, fLen = true, ch, n
			continue
		}
		t := strings.TrimSpace(lines[i])
		if t == SectionPatchEndMarker {
			return i, nil
		}
		// Workpack C (D-02): Fail closed immediately if another patch sentinel
		// appears outside a code fence before === END SECTION ===.
		if t == BeginSectionPatchMarker || t == EndSectionPatchMarker ||
			(strings.HasPrefix(t, SectionPatchPrefix) && strings.HasSuffix(t, SectionPatchSuffix)) {
			return -1, fmt.Errorf("%w: section patch for %q missing %s before %q", errDraftFormat, heading, SectionPatchEndMarker, t)
		}
	}
	if inFence {
		return -1, fmt.Errorf("%w: section patch for %q contains an unclosed code fence", errDraftFormat, heading)
	}
	return -1, fmt.Errorf("%w: section patch for %q missing %s", errDraftFormat, heading, SectionPatchEndMarker)
}

func hasUnclosedFence(text string) bool {
	inFence := false
	var fChar byte
	var fLen int
	for _, l := range strings.Split(text, "\n") {
		if inFence {
			if isFenceClose(l, fChar, fLen) {
				inFence = false
			}
			continue
		}
		if ch, n, ok := parseFenceOpen(l); ok {
			inFence, fChar, fLen = true, ch, n
		}
	}
	return inFence
}
