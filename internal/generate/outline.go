package generate

import (
	"context"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"regexp"
	"sort"
	"strconv"
	"strings"

	"github.com/edynasty/RepoWiki/internal/evidence"
	"github.com/edynasty/RepoWiki/internal/fsx"
	"github.com/edynasty/RepoWiki/internal/knowledge"
)

const (
	maxOutlineFileBytes = 512 << 10
	// Only annotate files that exceed a single read_file window (maxReadLines)
	// so smaller files that fit in one read add zero prompt overhead.
	minOutlineGoLines   = maxReadLines + 1
	maxSymbolsPerFile   = 14
	maxReadHintsBytes   = 2200
	maxUpdateHintsBytes = 1200
)

// SymbolSpan is a lightweight source declaration located by line range.
type SymbolSpan struct {
	Name      string
	StartLine int
	EndLine   int
	Exported  bool
}

// FileHint summarizes a recommended file's size and (for large Go files) its
// top-level declarations so the model can read cohesive ranges directly.
type FileHint struct {
	Path    string
	Lines   int
	Symbols []SymbolSpan
}

// outlineFileLimit aligns outline/hint file reading with read_file's configured
// per-file byte cap so hints never advertise outlines for files read_file refuses.
func outlineFileLimit(root *fsx.Root) int64 {
	limit := int64(fsx.DefaultMaxReadBytes)
	if root != nil && root.MaxReadBytes > 0 {
		limit = root.MaxReadBytes
	}
	if limit > maxOutlineFileBytes {
		limit = maxOutlineFileBytes
	}
	return limit
}

// sanitizeHintPath neutralizes control characters (including CR/LF/TAB/NUL) in
// repository paths before rendering them into prompt bullets so an untrusted
// filename can never break a prompt line or inject a new bullet/role line.
func sanitizeHintPath(p string) string {
	needsEscape := false
	for _, r := range p {
		if r < 0x20 || r == 0x7f {
			needsEscape = true
			break
		}
	}
	if !needsEscape {
		return p
	}
	var b strings.Builder
	b.Grow(len(p) + 8)
	for _, r := range p {
		switch {
		case r == '\n':
			b.WriteString(`\n`)
		case r == '\r':
			b.WriteString(`\r`)
		case r == '\t':
			b.WriteString(`\t`)
		case r < 0x20 || r == 0x7f:
			fmt.Fprintf(&b, `\x%02x`, r)
		default:
			b.WriteRune(r)
		}
	}
	return b.String()
}

// Format renders one bullet line for TaskPrompt's "Read first:" section.
func (h FileHint) Format() string {
	var b strings.Builder
	b.WriteString("- ")
	b.WriteString(sanitizeHintPath(h.Path))
	if h.Lines > 0 {
		fmt.Fprintf(&b, " (%d lines)", h.Lines)
	}
	if len(h.Symbols) > 0 {
		b.WriteString(" — symbols: ")
		for i, s := range h.Symbols {
			if i > 0 {
				b.WriteString(", ")
			}
			fmt.Fprintf(&b, "%s (%d-%d)", s.Name, s.StartLine, s.EndLine)
		}
	}
	return b.String()
}

// buildReadHints inspects candidate files through root (respecting confinement,
// ignore policy, and read_file's byte ceiling) and returns compact line counts
// plus stdlib go/parser symbol outlines for large source files (>= minOutlineGoLines).
// Small files that fit cleanly in a single read_file call add zero prompt overhead.
// Total rendered bytes across all returned hints are strictly bounded by maxReadHintsBytes.
func buildReadHints(root *fsx.Root, paths []string) []FileHint {
	if root == nil || len(paths) == 0 {
		return nil
	}
	fileLimit := outlineFileLimit(root)
	hints := make([]FileHint, 0, len(paths))
	used := 0
	anyAnnotated := false
	for _, p := range paths {
		// Workpack E2: Never emit excluded or out-of-root paths in ReadHints.
		clean, err := root.Check(p)
		if err != nil {
			continue
		}
		remaining := maxReadHintsBytes - used
		if remaining < 4 {
			break
		}
		hint := FileHint{Path: clean}
		baseLine := hint.Format()
		if len(baseLine)+1 > remaining {
			continue
		}
		data, err := root.ReadFile(clean, fileLimit)
		if err != nil {
			// Skip unreadable files (e.g. escaping symlinks, missing files, or
			// files exceeding read_file's MaxReadBytes cap) so hints never
			// advertise paths read_file cannot serve.
			continue
		}
		if fsx.IsText(data) {
			norm := strings.TrimSuffix(string(fsx.Normalize(data)), "\n")
			lines := 0
			if norm != "" {
				lines = strings.Count(norm, "\n") + 1
			}
			if lines >= minOutlineGoLines {
				withLines := FileHint{Path: clean, Lines: lines}
				withLinesLen := len(withLines.Format()) + 1
				if withLinesLen <= remaining {
					hint.Lines = lines
					anyAnnotated = true
					symOverhead := len(" — symbols: ")
					symBudget := remaining - withLinesLen - symOverhead
					if isLargeGoSource(clean, lines) && symBudget > 16 {
						syms := parseGoSymbols(clean, data)
						hint.Symbols = selectOutlineSymbols(syms, maxSymbolsPerFile, symBudget)
					}
				}
			}
		}
		line := hint.Format()
		if used+len(line)+1 > maxReadHintsBytes {
			// Fall back to line-count-only or bare hint if symbol formatting crossed the ceiling.
			hint.Symbols = nil
			line = hint.Format()
			if used+len(line)+1 > maxReadHintsBytes {
				hint.Lines = 0
				line = hint.Format()
				if used+len(line)+1 > maxReadHintsBytes {
					continue
				}
			}
		}
		used += len(line) + 1
		hints = append(hints, hint)
	}
	if !anyAnnotated {
		return nil
	}
	return hints
}

func isLargeGoSource(p string, lines int) bool {
	return lines >= minOutlineGoLines && strings.HasSuffix(p, ".go") && !strings.HasSuffix(p, "_test.go")
}

// parseGoSymbols extracts top-level types and functions/methods with exact
// 1-based line spans using only the Go standard library.
func parseGoSymbols(filename string, src []byte) []SymbolSpan {
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, filename, src, 0)
	if err != nil || file == nil {
		return nil
	}
	var out []SymbolSpan
	for _, decl := range file.Decls {
		switch d := decl.(type) {
		case *ast.FuncDecl:
			if d.Name == nil {
				continue
			}
			start := fset.Position(d.Pos()).Line
			end := fset.Position(d.End()).Line
			if start <= 0 || end < start {
				continue
			}
			name := "func " + d.Name.Name
			exported := d.Name.IsExported()
			if d.Recv != nil && len(d.Recv.List) > 0 {
				recv := receiverTypeName(d.Recv.List[0].Type)
				if recv != "" {
					name = "func (" + recv + ")." + d.Name.Name
				}
			}
			out = append(out, SymbolSpan{Name: name, StartLine: start, EndLine: end, Exported: exported})
		case *ast.GenDecl:
			if d.Tok != token.TYPE {
				continue
			}
			for _, spec := range d.Specs {
				ts, ok := spec.(*ast.TypeSpec)
				if !ok || ts.Name == nil {
					continue
				}
				start := fset.Position(ts.Pos()).Line
				end := fset.Position(ts.End()).Line
				if start <= 0 || end < start {
					continue
				}
				out = append(out, SymbolSpan{
					Name:      "type " + ts.Name.Name,
					StartLine: start,
					EndLine:   end,
					Exported:  ts.Name.IsExported(),
				})
			}
		}
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].StartLine != out[j].StartLine {
			return out[i].StartLine < out[j].StartLine
		}
		return out[i].Name < out[j].Name
	})
	return out
}

func receiverTypeName(expr ast.Expr) string {
	switch t := expr.(type) {
	case *ast.StarExpr:
		if inner := receiverTypeName(t.X); inner != "" {
			return "*" + inner
		}
	case *ast.Ident:
		return t.Name
	case *ast.IndexExpr:
		return receiverTypeName(t.X)
	case *ast.IndexListExpr:
		return receiverTypeName(t.X)
	}
	return ""
}

// selectOutlineSymbols picks exported declarations first (then largest
// unexported declarations) and returns them sorted by source line order within
// the caller's byte budget.
func selectOutlineSymbols(all []SymbolSpan, limit, maxBytes int) []SymbolSpan {
	if len(all) == 0 || limit <= 0 || maxBytes <= 0 {
		return nil
	}
	ranked := append([]SymbolSpan(nil), all...)
	sort.SliceStable(ranked, func(i, j int) bool {
		if ranked[i].Exported != ranked[j].Exported {
			return ranked[i].Exported
		}
		spanI := ranked[i].EndLine - ranked[i].StartLine
		spanJ := ranked[j].EndLine - ranked[j].StartLine
		if spanI != spanJ {
			return spanI > spanJ
		}
		return ranked[i].StartLine < ranked[j].StartLine
	})
	var picked []SymbolSpan
	used := 0
	for _, s := range ranked {
		if len(picked) >= limit {
			break
		}
		formatted := fmt.Sprintf("%s (%d-%d)", s.Name, s.StartLine, s.EndLine)
		cost := len(formatted)
		if len(picked) > 0 {
			cost += 2 // ", "
		}
		if used+cost > maxBytes {
			continue
		}
		picked = append(picked, s)
		used += cost
	}
	sort.Slice(picked, func(i, j int) bool {
		if picked[i].StartLine != picked[j].StartLine {
			return picked[i].StartLine < picked[j].StartLine
		}
		return picked[i].Name < picked[j].Name
	})
	return picked
}

var (
	diffFileRe       = regexp.MustCompile(`^\+\+\+\s+(.+)$`)
	diffHunkRe       = regexp.MustCompile(`^@@\s+-\d+(?:,\d+)?\s+\+(\d+)(?:,(\d+))?\s+@@`)
	diffRenameFromRe = regexp.MustCompile(`^rename from (.+)$`)
	diffRenameToRe   = regexp.MustCompile(`^rename to (.+)$`)
)

// decodeGitDiffPath unquotes Git C-style quoted paths (including octal UTF-8
// byte sequences such as "b/caf\303\251.go") and strips an optional diff prefix
// ("a/" or "b/") plus leading "./".
func decodeGitDiffPath(raw, prefix string) string {
	s := strings.TrimSpace(raw)
	if s == "" {
		return ""
	}
	if len(s) >= 2 && s[0] == '"' {
		if end := findClosingGitQuote(s); end > 0 {
			s = unquoteGitCString(s[1:end])
		}
	} else if tab := strings.IndexByte(s, '\t'); tab >= 0 {
		// Standard unified diffs may append a tab-delimited timestamp after unquoted paths.
		s = strings.TrimSpace(s[:tab])
	}
	if s == "/dev/null" {
		return "/dev/null"
	}
	if prefix != "" {
		s = strings.TrimPrefix(s, prefix)
	}
	s = strings.TrimPrefix(s, "./")
	return s
}

func findClosingGitQuote(s string) int {
	escaped := false
	for i := 1; i < len(s); i++ {
		if escaped {
			escaped = false
			continue
		}
		if s[i] == '\\' {
			escaped = true
			continue
		}
		if s[i] == '"' {
			return i
		}
	}
	return -1
}

func unquoteGitCString(s string) string {
	out := make([]byte, 0, len(s))
	for i := 0; i < len(s); i++ {
		if s[i] != '\\' || i+1 >= len(s) {
			out = append(out, s[i])
			continue
		}
		i++
		switch s[i] {
		case 'a':
			out = append(out, '\a')
		case 'b':
			out = append(out, '\b')
		case 'f':
			out = append(out, '\f')
		case 'n':
			out = append(out, '\n')
		case 'r':
			out = append(out, '\r')
		case 't':
			out = append(out, '\t')
		case 'v':
			out = append(out, '\v')
		case '\\':
			out = append(out, '\\')
		case '"':
			out = append(out, '"')
		default:
			if s[i] >= '0' && s[i] <= '7' && i+2 < len(s) &&
				s[i+1] >= '0' && s[i+1] <= '7' &&
				s[i+2] >= '0' && s[i+2] <= '7' {
				val := (s[i]-'0')*64 + (s[i+1]-'0')*8 + (s[i+2] - '0')
				out = append(out, val)
				i += 2
			} else {
				out = append(out, '\\', s[i])
			}
		}
	}
	return string(out)
}

type diffHunkState struct {
	active        bool
	file          string
	newStart      int
	newCount      int
	curNewLine    int
	seenBodyLines bool
	pendingDel    bool
	addedLines    []int
	delPoints     []int
}

// buildUpdateHints maps unified diff hunks for stale files to exact enclosing
// Go symbol ranges (or changed line spans / deletion boundaries / pure renames)
// so incremental updates read only the minimal affected source ranges.
func buildUpdateHints(root *fsx.Root, diff string) []string {
	if root == nil || strings.TrimSpace(diff) == "" {
		return nil
	}
	changedByFile := map[string][]lineRange{}
	deletionsByFile := map[string][]int{}
	pureRenames := map[string]string{}
	seenFile := map[string]bool{}
	var fileOrder []string
	registerFile := func(p string) {
		if p == "" || p == "/dev/null" {
			return
		}
		if !seenFile[p] {
			seenFile[p] = true
			fileOrder = append(fileOrder, p)
		}
	}

	curFile := ""
	renameFrom := ""
	renameTo := ""
	var hunk diffHunkState

	flushHunk := func() {
		if !hunk.active || hunk.file == "" {
			hunk = diffHunkState{}
			return
		}
		if hunk.seenBodyLines {
			if hunk.pendingDel {
				hunk.delPoints = append(hunk.delPoints, max(hunk.curNewLine, 1))
			}
			for _, ln := range hunk.addedLines {
				changedByFile[hunk.file] = append(changedByFile[hunk.file], lineRange{From: ln, To: ln})
			}
			if len(hunk.addedLines) == 0 && len(hunk.delPoints) > 0 {
				deletionsByFile[hunk.file] = append(deletionsByFile[hunk.file], hunk.delPoints...)
			}
		} else {
			// Header-only synthetic hunk (no +/-/context lines provided).
			if hunk.newCount == 0 {
				deletionsByFile[hunk.file] = append(deletionsByFile[hunk.file], max(hunk.newStart, 1))
			} else if hunk.newStart > 0 {
				end := hunk.newStart + hunk.newCount - 1
				changedByFile[hunk.file] = append(changedByFile[hunk.file], lineRange{From: hunk.newStart, To: end})
			}
		}
		hunk = diffHunkState{}
	}

	flushRename := func() {
		if renameFrom != "" && renameTo != "" && len(changedByFile[renameTo]) == 0 && len(deletionsByFile[renameTo]) == 0 {
			pureRenames[renameTo] = renameFrom
			registerFile(renameTo)
		}
		renameFrom = ""
		renameTo = ""
	}

	normDiff := strings.ReplaceAll(diff, "\r\n", "\n")
	for _, line := range strings.Split(normDiff, "\n") {
		if strings.HasPrefix(line, "diff --git ") {
			flushHunk()
			flushRename()
			curFile = ""
			continue
		}
		if !hunk.active {
			if m := diffRenameFromRe.FindStringSubmatch(line); m != nil {
				renameFrom = decodeGitDiffPath(m[1], "")
				continue
			}
			if m := diffRenameToRe.FindStringSubmatch(line); m != nil {
				renameTo = decodeGitDiffPath(m[1], "")
				continue
			}
		}
		if strings.HasPrefix(line, "--- ") {
			flushHunk()
			continue
		}
		if m := diffFileRe.FindStringSubmatch(line); m != nil {
			flushHunk()
			p := decodeGitDiffPath(m[1], "b/")
			if p == "" || p == "/dev/null" {
				curFile = ""
				continue
			}
			curFile = p
			registerFile(curFile)
			continue
		}
		if curFile == "" {
			continue
		}
		if m := diffHunkRe.FindStringSubmatch(line); m != nil {
			flushHunk()
			start, err := strconv.Atoi(m[1])
			if err != nil || start < 0 {
				continue
			}
			count := 1
			if m[2] != "" {
				if n, err := strconv.Atoi(m[2]); err == nil {
					count = n
				}
			}
			hunk = diffHunkState{
				active:     true,
				file:       curFile,
				newStart:   start,
				newCount:   count,
				curNewLine: start,
			}
			continue
		}
		if hunk.active {
			switch {
			case strings.HasPrefix(line, "+"):
				hunk.seenBodyLines = true
				hunk.pendingDel = false
				if hunk.curNewLine > 0 {
					hunk.addedLines = append(hunk.addedLines, hunk.curNewLine)
				}
				hunk.curNewLine++
			case strings.HasPrefix(line, "-"):
				hunk.seenBodyLines = true
				hunk.pendingDel = true
			case strings.HasPrefix(line, " "):
				hunk.seenBodyLines = true
				if hunk.pendingDel {
					hunk.delPoints = append(hunk.delPoints, max(hunk.curNewLine, 1))
					hunk.pendingDel = false
				}
				hunk.curNewLine++
			case strings.HasPrefix(line, `\`):
				hunk.seenBodyLines = true
			default:
				flushHunk()
			}
		}
	}
	flushHunk()
	flushRename()

	if len(fileOrder) == 0 {
		return nil
	}
	fileLimit := outlineFileLimit(root)
	var hints []string
	used := 0
	for _, p := range fileOrder {
		ranges := mergeRanges(changedByFile[p])
		dels := uniqueSortedInts(deletionsByFile[p])
		fromRename := pureRenames[p]
		if len(ranges) == 0 && len(dels) == 0 && fromRename == "" {
			continue
		}
		clean, err := root.Check(p)
		if err != nil {
			continue
		}
		data, err := root.ReadFile(clean, fileLimit)
		if err != nil || !fsx.IsText(data) {
			continue
		}
		norm := strings.TrimSuffix(string(fsx.Normalize(data)), "\n")
		totalLines := 0
		if norm != "" {
			totalLines = strings.Count(norm, "\n") + 1
		}
		safeClean := sanitizeHintPath(clean)
		var desc string
		if len(ranges) > 0 {
			if strings.HasSuffix(clean, ".go") {
				syms := parseGoSymbols(clean, data)
				var matched []SymbolSpan
				for _, s := range syms {
					for _, h := range ranges {
						if s.StartLine <= h.To && s.EndLine >= h.From {
							matched = append(matched, s)
							break
						}
					}
				}
				if len(matched) > 0 {
					var parts []string
					for i, s := range matched {
						if i >= 8 {
							break
						}
						parts = append(parts, fmt.Sprintf("%s (%d-%d)", s.Name, s.StartLine, s.EndLine))
					}
					desc = fmt.Sprintf("- %s (%d lines) — changed symbols: %s", safeClean, totalLines, strings.Join(parts, ", "))
				}
			}
			if desc == "" {
				desc = fmt.Sprintf("- %s (%d lines) — changed lines: %s", safeClean, totalLines, formatRanges(ranges))
			}
		} else if len(dels) > 0 {
			delRanges := make([]lineRange, 0, len(dels))
			for _, ln := range dels {
				delRanges = append(delRanges, lineRange{From: ln, To: ln})
			}
			desc = fmt.Sprintf("- %s (%d lines) — deletions near lines: %s", safeClean, totalLines, formatRanges(mergeRanges(delRanges)))
		} else if fromRename != "" {
			desc = fmt.Sprintf("- %s (%d lines) — renamed from %s", safeClean, totalLines, sanitizeHintPath(fromRename))
		}
		// Workpack E: Skip oversized entries without prematurely terminating shorter later hints.
		if used+len(desc)+1 > maxUpdateHintsBytes {
			continue
		}
		hints = append(hints, desc)
		used += len(desc) + 1
	}
	return hints
}

func uniqueSortedInts(in []int) []int {
	if len(in) == 0 {
		return nil
	}
	cp := append([]int(nil), in...)
	sort.Ints(cp)
	out := cp[:0]
	for _, v := range cp {
		if len(out) == 0 || out[len(out)-1] != v {
			out = append(out, v)
		}
	}
	return out
}

type citationKey struct {
	path string
	from int
	to   int
}

type carriedEntry struct {
	hash   string // file hash verified at prepare time
	anchor string // block anchor verified at prepare time (ranged sources)
}

type bodyBlock struct {
	section   string
	startLine int
	endLine   int
	text      string
}

// extractBodyBlocks splits a Markdown body into normalized paragraph/block
// units (preserving fenced code blocks intact) annotated with their enclosing
// heading and 1-based line range.
func extractBodyBlocks(body string) []bodyBlock {
	norm := strings.ReplaceAll(body, "\r\n", "\n")
	norm = strings.ReplaceAll(norm, "\r", "\n")
	lines := strings.Split(norm, "\n")

	var blocks []bodyBlock
	var headings [6]string
	curSection := ""
	inFence := false
	var fChar byte
	var fLen int

	bufStart := -1
	var buf []string
	flush := func(endLine int) {
		if bufStart < 0 {
			return
		}
		text := strings.Join(buf, "\n")
		if strings.TrimSpace(text) != "" {
			blocks = append(blocks, bodyBlock{
				section:   curSection,
				startLine: bufStart,
				endLine:   endLine,
				text:      text,
			})
		}
		bufStart = -1
		buf = buf[:0]
	}

	for i, l := range lines {
		lineNo := i + 1
		if inFence {
			if bufStart < 0 {
				bufStart = lineNo
			}
			buf = append(buf, l)
			if isFenceClose(l, fChar, fLen) {
				inFence = false
			}
			continue
		}
		if ch, n, ok := parseFenceOpen(l); ok {
			if bufStart < 0 {
				bufStart = lineNo
			}
			buf = append(buf, l)
			inFence, fChar, fLen = true, ch, n
			continue
		}
		trimmed := strings.TrimSpace(l)
		if trimmed == "" {
			flush(lineNo - 1)
			continue
		}
		if strings.HasPrefix(trimmed, "#") {
			// Check ATX heading.
			if secs := knowledge.Sections(l); len(secs) == 1 && secs[0].Heading != "" {
				flush(lineNo - 1)
				level := secs[0].Level - 1
				headings[level] = l
				clear(headings[level+1:])
				curSection = strings.Join(headings[:level+1], "\x00")
				blocks = append(blocks, bodyBlock{section: curSection, startLine: lineNo, endLine: lineNo, text: l})
				continue
			}
		}
		if bufStart < 0 {
			bufStart = lineNo
		}
		buf = append(buf, l)
	}
	flush(len(lines))
	return blocks
}

func blockKey(b bodyBlock) string {
	return b.section + "\x00" + b.text
}

// carriedEvidence records verified unchanged citations inherited from the
// existing published entry during refresh/extend tasks.
//
// Security and accuracy invariants (Workpack B):
//   - B1: Inheritance only authorizes citations whose enclosing prose block is
//     byte-identical to the prior published entry and whose sibling citations
//     in that same block all remained unchanged. Deterministic block equality
//     prevents ungrounded prose rewrites from reusing old citations (without
//     claiming to prove general natural-language semantic equivalence).
//   - B2: Every carried path records its prepare-time verified file hash and
//     block anchor so submit-time checks reject post-prepare edits even for
//     paths outside t.Scope or t.Read.
//   - B3: SourceMoved is NEVER auto-inherited because content-only anchor
//     matching cannot distinguish a legitimate line shift from a deleted block
//     matching a pre-existing duplicate; moved citations are surfaced as
//     re-read hints only.
type carriedEvidence struct {
	verified         map[citationKey]carriedEntry
	hashes           map[string]string
	allowedBlocks    map[string][]citationKey
	priorOccurrences map[string]map[citationKey]int
	headerOnly       map[citationKey]bool
	prev             *knowledge.Entry
	prevBlocks       []bodyBlock
	movedHints       []string
}

func (c *carriedEvidence) Contains(path string, lines knowledge.Lines) bool {
	if c == nil || len(c.verified) == 0 {
		return false
	}
	_, ok := c.verified[citationKey{path: path, from: lines.From, to: lines.To}]
	return ok
}

// Hashes returns a copy of all prepare-time verified file hashes for carried
// evidence so engine.Submit enforces TOCTOU consistency on every carried path
// (including paths outside t.Scope / t.Read).
func (c *carriedEvidence) Hashes() map[string]string {
	if c == nil || len(c.hashes) == 0 {
		return nil
	}
	out := make(map[string]string, len(c.hashes))
	for p, h := range c.hashes {
		out[p] = h
	}
	return out
}

// Allows reports whether carried evidence authorizes source s in draft en:
//   - s must match a prepare-time verified SourceOK/SourceInPlace citation,
//   - its stamped hash and, when ranged, anchor must match the prepare snapshot;
//   - every occurrence must be in an unchanged, dependency-clean body block.
//     Header-only evidence can carry only when all fact-bearing text is unchanged.
func (c *carriedEvidence) Allows(en *knowledge.Entry, s knowledge.Source, draftBlocks []bodyBlock, draftCites []knowledge.Citation) bool {
	if c == nil || len(c.verified) == 0 || en == nil || s.Path == "" {
		return false
	}
	k := citationKey{path: s.Path, from: s.Lines.From, to: s.Lines.To}
	ce, ok := c.verified[k]
	if !ok {
		return false
	}
	// In-place relocation is verified at prepare, not at submit: any later
	// edit requires fresh delivery, even when a remaining anchor matches.
	if ce.hash == "" || s.Hash != ce.hash || (!s.Lines.IsZero() && (ce.anchor == "" || s.Anchor != ce.anchor)) {
		return false
	}

	// Every occurrence must be in an unchanged block, with sibling
	// dependencies still on their prepare-time versions at stamping.
	used := make(map[string]int)
	foundInBody := false
	for _, ct := range draftCites {
		if ct.Path != s.Path || ct.Lines.From != s.Lines.From || ct.Lines.To != s.Lines.To {
			continue
		}
		foundInBody = true
		blk, ok := findBlockForLine(draftBlocks, ct.Line)
		if !ok {
			return false
		}
		bk := blockKey(blk)
		used[bk]++
		if used[bk] > c.priorOccurrences[bk][k] {
			return false
		}
		for _, dep := range c.allowedBlocks[bk] {
			if !stampedMatches(en.Sources, dep, c.verified[dep]) {
				return false
			}
		}
	}
	if foundInBody {
		return true
	}
	// Header-only source (not cited in en.Body): allow inheritance only if it
	// was also header-only in prev and neither body nor summary was rewritten.
	if !c.headerOnly[k] {
		return false
	}
	return normalizeProse(en.Body) == normalizeProse(c.prev.Body) && len(changedFactFields(c.prev, en)) == 0
}

func stampedMatches(sources []knowledge.Source, key citationKey, prev carriedEntry) bool {
	for _, s := range sources {
		if s.Path == key.path && s.Lines.From == key.from && s.Lines.To == key.to {
			return prev.hash != "" && s.Hash == prev.hash && s.Anchor == prev.anchor
		}
	}
	return false
}

func findBlockForLine(blocks []bodyBlock, line int) (bodyBlock, bool) {
	for _, b := range blocks {
		if line >= b.startLine && line <= b.endLine {
			return b, true
		}
	}
	return bodyBlock{}, false
}

func normalizeProse(s string) string {
	s = strings.ReplaceAll(s, "\r\n", "\n")
	s = strings.ReplaceAll(s, "\r", "\n")
	return strings.TrimSpace(s)
}

func buildCarriedEvidence(ctx context.Context, root *fsx.Root, prev *knowledge.Entry) *carriedEvidence {
	if root == nil || prev == nil {
		return nil
	}
	checker := &evidence.Checker{Root: root, Inventory: root.Files}
	f := checker.Check(ctx, prev)
	// Map recorded prev.Sources anchors so we preserve verified block anchors.
	prevAnchors := make(map[citationKey]string, len(prev.Sources))
	for _, ps := range prev.Sources {
		if ps.Path != "" {
			prevAnchors[citationKey{path: ps.Path, from: ps.Lines.From, to: ps.Lines.To}] = ps.Anchor
		}
	}

	ce := &carriedEvidence{
		verified:         make(map[citationKey]carriedEntry, len(f.Sources)),
		hashes:           make(map[string]string, len(f.Sources)),
		allowedBlocks:    make(map[string][]citationKey),
		priorOccurrences: make(map[string]map[citationKey]int),
		headerOnly:       make(map[citationKey]bool),
		prev:             prev,
		prevBlocks:       extractBodyBlocks(prev.Body),
	}
	for _, st := range f.Sources {
		if st.Path == "" {
			continue
		}
		k := citationKey{path: st.Path, from: st.Lines.From, to: st.Lines.To}
		switch st.State {
		case evidence.SourceOK, evidence.SourceInPlace:
			curHash, err := checker.SourceHash(st.Path)
			if err != nil || curHash == "" {
				continue
			}
			ce.verified[k] = carriedEntry{
				hash:   curHash,
				anchor: prevAnchors[k],
			}
			ce.hashes[st.Path] = curHash
		case evidence.SourceMoved:
			// B3: Do NOT auto-inherit SourceMoved. Content-only anchor matching
			// cannot prove identity continuity against deleted/duplicated blocks;
			// emit a re-read hint only so the model verifies before citing.
			if !st.Current.IsZero() && len(ce.movedHints) < 12 {
				safeP := sanitizeHintPath(st.Path)
				ce.movedHints = append(ce.movedHints, fmt.Sprintf("- %s:%s may have shifted to %s:%s (re-read to verify before citing)",
					safeP, st.Lines.String(), safeP, st.Current.String()))
			}
		}
	}

	// Map prev body blocks: a block grants inheritance to its citations ONLY if
	// every file citation in that block is verified unchanged (SourceOK /
	// SourceInPlace) so changed sibling dependencies force re-verification.
	prevBlocks := ce.prevBlocks
	prevBodyCites := actualBodyCitations(knowledge.Citations(prev.Body), prev.Sources)
	citesByBlock := make([][]knowledge.Citation, len(prevBlocks))
	bodyCitedKeys := map[citationKey]bool{}
	for _, ct := range prevBodyCites {
		k := citationKey{path: ct.Path, from: ct.Lines.From, to: ct.Lines.To}
		if _, isKnown := prevAnchors[k]; !isKnown && !ct.Explicit {
			continue
		}
		bodyCitedKeys[k] = true
		for idx, blk := range prevBlocks {
			if ct.Line >= blk.startLine && ct.Line <= blk.endLine {
				citesByBlock[idx] = append(citesByBlock[idx], ct)
				break
			}
		}
	}
	for idx, blk := range prevBlocks {
		cites := citesByBlock[idx]
		if len(cites) == 0 {
			continue
		}
		allUnchanged := true
		for _, ct := range cites {
			k := citationKey{path: ct.Path, from: ct.Lines.From, to: ct.Lines.To}
			if _, ok := ce.verified[k]; !ok {
				allUnchanged = false
				break
			}
		}
		if !allUnchanged {
			continue
		}
		bk := blockKey(blk)
		for _, ct := range cites {
			k := citationKey{path: ct.Path, from: ct.Lines.From, to: ct.Lines.To}
			if ce.priorOccurrences[bk] == nil {
				ce.priorOccurrences[bk] = make(map[citationKey]int)
			}
			if ce.priorOccurrences[bk][k] == 0 {
				ce.allowedBlocks[bk] = append(ce.allowedBlocks[bk], k)
			}
			ce.priorOccurrences[bk][k]++
		}
	}
	for k := range ce.verified {
		if !bodyCitedKeys[k] {
			ce.headerOnly[k] = true
		}
	}
	return ce
}
