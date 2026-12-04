package generate

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"sync"

	"github.com/edynasty/RepoWiki/internal/fsx"
	"github.com/edynasty/RepoWiki/internal/llm"
)

// lineRange is an inclusive 1-based line interval [From, To].
type lineRange struct {
	From int
	To   int
}

func (r lineRange) String() string {
	if r.From == r.To {
		return strconv.Itoa(r.From)
	}
	return fmt.Sprintf("%d-%d", r.From, r.To)
}

func mergeRanges(in []lineRange) []lineRange {
	if len(in) == 0 {
		return nil
	}
	cp := append([]lineRange(nil), in...)
	sort.Slice(cp, func(i, j int) bool {
		if cp[i].From != cp[j].From {
			return cp[i].From < cp[j].From
		}
		return cp[i].To < cp[j].To
	})
	out := make([]lineRange, 0, len(cp))
	for _, r := range cp {
		if r.From <= 0 || r.To < r.From {
			continue
		}
		if len(out) == 0 || r.From > out[len(out)-1].To+1 {
			out = append(out, r)
		} else if r.To > out[len(out)-1].To {
			out[len(out)-1].To = r.To
		}
	}
	return out
}

func uncoveredRanges(want lineRange, covered []lineRange) []lineRange {
	if want.From <= 0 || want.To < want.From {
		return nil
	}
	merged := mergeRanges(covered)
	cur := want.From
	var gaps []lineRange
	for _, c := range merged {
		if c.To < cur {
			continue
		}
		if c.From > want.To {
			break
		}
		if c.From > cur {
			gaps = append(gaps, lineRange{From: cur, To: min(c.From-1, want.To)})
		}
		if c.To+1 > cur {
			cur = c.To + 1
		}
		if cur > want.To {
			break
		}
	}
	if cur <= want.To {
		gaps = append(gaps, lineRange{From: cur, To: want.To})
	}
	return gaps
}

func formatRanges(rs []lineRange) string {
	parts := make([]string, len(rs))
	for i, r := range rs {
		parts[i] = r.String()
	}
	return strings.Join(parts, ",")
}

type versionedEvidence struct {
	hash     string
	readFile bool
	ranges   []lineRange
	epochs   map[int]bool
}

// ToolEvidenceRecord captures the per-call provenance of one tool delivery.
type ToolEvidenceRecord struct {
	CallID string
	Path   string
	Hash   string
	Ranges []lineRange
	Status llm.DeliveryStatus
	Epoch  int
}

// ReadLog belongs to one task. It retains historical observations and
// confirmed deliveries for diagnostics; active contains only complete lines
// visible in the request that produced the current draft or repair reply.
type ReadLog struct {
	mu        sync.Mutex
	hashes    map[string]string
	byVersion map[string]map[string]*versionedEvidence
	records   []ToolEvidenceRecord
	active    map[string][]lineRange // path + NUL + hash; nil for direct tool fixtures
}

func (l *ReadLog) setActiveReadStates(states []string) {
	if l == nil {
		return
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	l.active = make(map[string][]lineRange)
	for _, state := range states {
		path, rest, ok := strings.Cut(state, "\x00")
		hash, ranges, valid := strings.Cut(rest, "\x00")
		if !ok || !valid || path == "" || hash == "" {
			continue
		}
		key := path + "\x00" + hash
		l.active[key] = appendReadRanges(l.active[key], ranges)
	}
	for key, ranges := range l.active {
		l.active[key] = mergeRanges(ranges)
	}
}

func (l *ReadLog) missingActiveRanges(p, hash string, want lineRange) ([]lineRange, bool) {
	if l == nil {
		return []lineRange{want}, false
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.active == nil {
		return l.missingDeliveredRanges(p, hash, want)
	}
	ranges := l.active[p+"\x00"+hash]
	if len(ranges) == 0 {
		return []lineRange{want}, false
	}
	return uncoveredRanges(want, ranges), true
}

// Note records a full-file read (used by tests and whole-file helpers). The
// latest read of a file wins for TOCTOU while keeping version-isolated ranges.
func (l *ReadLog) Note(p string, data []byte) {
	if l == nil {
		return
	}
	hash := fsx.HashBytes(data)
	l.noteHash(p, hash)
	norm := strings.TrimSuffix(string(fsx.Normalize(data)), "\n")
	if norm == "" {
		l.noteVisibleRanges(p, hash, nil, true)
		return
	}
	lines := strings.Split(norm, "\n")
	l.noteVisibleRanges(p, hash, []lineRange{{From: 1, To: len(lines)}}, true)
}

func (l *ReadLog) noteHash(p, hash string) {
	if l == nil || p == "" || hash == "" {
		return
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.hashes == nil {
		l.hashes = map[string]string{}
	}
	l.hashes[p] = hash
}

func (l *ReadLog) noteVisibleRanges(p, hash string, ranges []lineRange, fromReadFile bool) {
	l.recordConfirmedDelivery("", p, hash, ranges, fromReadFile, 0, llm.DeliveryConfirmed)
}

func (l *ReadLog) recordConfirmedDelivery(callID, p, hash string, ranges []lineRange, fromReadFile bool, epoch int, status llm.DeliveryStatus) {
	if l == nil || p == "" || hash == "" {
		return
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	merged := mergeRanges(ranges)
	l.records = append(l.records, ToolEvidenceRecord{
		CallID: callID,
		Path:   p,
		Hash:   hash,
		Ranges: append([]lineRange(nil), merged...),
		Status: status,
		Epoch:  epoch,
	})
	// Only confirmed deliveries of complete lines (or explicit empty-file reads)
	// may grant visible evidence or advance the delivered TOCTOU hash.
	if status != llm.DeliveryConfirmed {
		return
	}
	if !fromReadFile {
		return
	}
	if l.hashes == nil {
		l.hashes = map[string]string{}
	}
	l.hashes[p] = hash
	if l.byVersion == nil {
		l.byVersion = map[string]map[string]*versionedEvidence{}
	}
	perFile := l.byVersion[p]
	if perFile == nil {
		perFile = map[string]*versionedEvidence{}
		l.byVersion[p] = perFile
	}
	v := perFile[hash]
	if v == nil {
		v = &versionedEvidence{hash: hash, epochs: map[int]bool{}}
		perFile[hash] = v
	}
	v.readFile = true
	v.epochs[epoch] = true
	if len(merged) > 0 {
		v.ranges = mergeRanges(append(v.ranges, merged...))
	}
}

// Records returns a copy of the per-call delivery audit trail.
func (l *ReadLog) Records() []ToolEvidenceRecord {
	if l == nil {
		return nil
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	out := make([]ToolEvidenceRecord, len(l.records))
	for i, r := range l.records {
		r.Ranges = append([]lineRange(nil), r.Ranges...)
		out[i] = r
	}
	return out
}

// HasReadFile reports whether at least one intact read_file output was
// confirmed delivered for path at the exact requested hash.
func (l *ReadLog) HasReadFile(p, hash string) bool {
	if l == nil || p == "" {
		return false
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	perFile := l.byVersion[p]
	if len(perFile) == 0 {
		return false
	}
	if hash != "" {
		v := perFile[hash]
		return v != nil && v.readFile
	}
	for _, v := range perFile {
		if v.readFile {
			return true
		}
	}
	return false
}

// CoversVersion reports whether path at exact hash has confirmed complete-line
// read_file coverage for the entire interval want.
func (l *ReadLog) CoversVersion(p, hash string, want lineRange) bool {
	miss, saw := l.MissingRanges(p, hash, want)
	return saw && len(miss) == 0
}

// MissingRanges returns the sub-intervals of want that were NOT delivered
// intact to the model for path at the exact requested hash. Ranges delivered
// for a different file version never satisfy want.
func (l *ReadLog) MissingRanges(p, hash string, want lineRange) ([]lineRange, bool) {
	if l == nil || p == "" || hash == "" {
		return []lineRange{want}, false
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.missingDeliveredRanges(p, hash, want)
}

func (l *ReadLog) missingDeliveredRanges(p, hash string, want lineRange) ([]lineRange, bool) {
	perFile := l.byVersion[p]
	if perFile == nil {
		return []lineRange{want}, false
	}
	v := perFile[hash]
	if v == nil || !v.readFile || len(v.ranges) == 0 {
		return []lineRange{want}, false
	}
	return uncoveredRanges(want, v.ranges), true
}

// hasOtherReadVersion is diagnostic only; it never grants citation authority.
func (l *ReadLog) hasOtherReadVersion(path, hash string) bool {
	if l == nil {
		return false
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	for version := range l.byVersion[path] {
		if version != hash {
			return true
		}
	}
	return false
}

// Hashes returns a copy of the recorded hashes.
func (l *ReadLog) Hashes() map[string]string {
	if l == nil {
		return map[string]string{}
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	out := make(map[string]string, len(l.hashes))
	for k, v := range l.hashes {
		out[k] = v
	}
	return out
}

func encodeReadState(path, hash string, ranges []lineRange) string {
	merged := mergeRanges(ranges)
	if path == "" || hash == "" || len(merged) == 0 {
		return ""
	}
	return path + "\x00" + hash + "\x00" + formatRanges(merged)
}

func decodeVisibleReadRanges(visible []string, path, hash string) []lineRange {
	prefix := path + "\x00" + hash + "\x00"
	var out []lineRange
	for _, st := range visible {
		if !strings.HasPrefix(st, prefix) {
			continue
		}
		out = appendReadRanges(out, strings.TrimPrefix(st, prefix))
	}
	return mergeRanges(out)
}

func appendReadRanges(out []lineRange, spec string) []lineRange {
	for _, part := range strings.Split(spec, ",") {
		if a, b, ok := strings.Cut(part, "-"); ok {
			from, err1 := strconv.Atoi(a)
			to, err2 := strconv.Atoi(b)
			if err1 == nil && err2 == nil && from > 0 && to >= from {
				out = append(out, lineRange{From: from, To: to})
			}
		} else if n, err := strconv.Atoi(part); err == nil && n > 0 {
			out = append(out, lineRange{From: n, To: n})
		}
	}
	return out
}

// parseDeliveredReadRanges extracts the exact intact 1-based line numbers from
// a read_file wire output (dropping any partial tail line when truncated).
func parseDeliveredReadRanges(delivered string, truncated bool) []lineRange {
	return parseVerifiedReadRanges(delivered, truncated, nil)
}

// parseVerifiedReadRanges extracts complete 1-based line numbers from a
// read_file wire output. When origLines is non-nil (the exact lines read at
// tool execution time), every line's delivered text must match origLines[n-1]
// byte-for-byte so column, UTF-8, CRLF, or mid-line truncation can never be
// mistaken for a complete line.
func parseVerifiedReadRanges(delivered string, truncated bool, origLines []string) []lineRange {
	if delivered == "" || strings.HasPrefix(delivered, "[already read ") || strings.HasPrefix(delivered, "error: ") {
		return nil
	}
	body := delivered
	if truncated {
		const marker = "\n[output truncated; narrow the request]"
		body = strings.TrimSuffix(body, marker)
	}
	if body == "" {
		return nil
	}
	endsWithNewline := strings.HasSuffix(body, "\n")
	lines := strings.Split(body, "\n")
	if truncated && !endsWithNewline && len(lines) > 0 {
		// clipUTF8 may have cut the last line mid-content; exclude it so
		// neither dedup nor evidence visibility assumes that line was seen.
		lines = lines[:len(lines)-1]
	}
	var out []lineRange
	for i := 1; i < len(lines); i++ {
		line := strings.TrimSuffix(lines[i], "\r")
		tab := strings.IndexByte(line, '\t')
		if tab <= 0 {
			continue
		}
		n, err := strconv.Atoi(line[:tab])
		if err != nil || n <= 0 {
			continue
		}
		if len(origLines) > 0 {
			if n > len(origLines) || line[tab+1:] != origLines[n-1] {
				continue
			}
		}
		out = append(out, lineRange{From: n, To: n})
	}
	return mergeRanges(out)
}

// parseDeliveredSearchMatches extracts intact (path, line) pairs from a
// search_code wire output (dropping any partial tail line when truncated).
func parseDeliveredSearchMatches(delivered string, truncated bool) map[string][]lineRange {
	if delivered == "" || delivered == "no matches" || strings.HasPrefix(delivered, "error: ") {
		return nil
	}
	body := delivered
	if truncated {
		const marker = "\n[output truncated; narrow the request]"
		body = strings.TrimSuffix(body, marker)
	}
	endsWithNewline := strings.HasSuffix(body, "\n")
	lines := strings.Split(body, "\n")
	if truncated && !endsWithNewline && len(lines) > 0 {
		lines = lines[:len(lines)-1]
	}
	out := map[string][]lineRange{}
	for _, l := range lines {
		if l == "" || strings.HasPrefix(l, "[") {
			continue
		}
		// Format emitted by search_code: "<path>:<line>: <text>"
		idx := strings.Index(l, ": ")
		if idx <= 0 {
			continue
		}
		head := l[:idx]
		colon := strings.LastIndexByte(head, ':')
		if colon <= 0 {
			continue
		}
		p := head[:colon]
		n, err := strconv.Atoi(head[colon+1:])
		if err != nil || n <= 0 {
			continue
		}
		out[p] = append(out[p], lineRange{From: n, To: n})
	}
	for p, rs := range out {
		out[p] = mergeRanges(rs)
	}
	return out
}

// KnowledgeReader returns the body of an existing entry for the
// read_knowledge tool.
type KnowledgeReader func(ctx context.Context, id string) (string, error)

const (
	maxListed       = 400
	maxMatches      = 80
	maxReadLines    = 400
	maxSearchedFile = 1 << 20
)

// fileRead is a validated read_file request: the confined path, the text
// lines, the exact line range after the per-call cap, and the file version.
type fileRead struct {
	path     string
	lines    []string
	from, to int
	capped   bool
	hash     string
}

// ToolOptions configures read-only tool limits for the embedded executor.
type ToolOptions struct {
	// MaxReadLines caps the number of lines returned by a single read_file
	// call (default 400 when <= 0). Lower values (e.g. 150) keep per-turn new
	// input bounded so prompt cache hit rates stay high.
	MaxReadLines int
}

// prepareRead validates a request and captures its source version using the
// default per-call line cap.
func prepareRead(root *fsx.Root, raw json.RawMessage) (*fileRead, error) {
	return prepareReadWithLimit(root, raw, maxReadLines)
}

func prepareReadWithLimit(root *fsx.Root, raw json.RawMessage, lineLimit int) (*fileRead, error) {
	if lineLimit <= 0 {
		lineLimit = maxReadLines
	}
	var a struct {
		Path      string `json:"path"`
		StartLine int    `json:"start_line"`
		EndLine   int    `json:"end_line"`
	}
	if err := json.Unmarshal(raw, &a); err != nil {
		return nil, err
	}
	p, err := root.Check(a.Path)
	if err != nil {
		return nil, err
	}
	data, err := root.ReadFile(p, root.MaxReadBytes)
	if err != nil {
		return nil, err
	}
	if !fsx.IsText(data) {
		return nil, fmt.Errorf("%s is not a text file", p)
	}
	lines := strings.Split(strings.TrimSuffix(string(fsx.Normalize(data)), "\n"), "\n")
	from := max(a.StartLine, 1)
	to := a.EndLine
	if to <= 0 || to > len(lines) {
		to = len(lines)
	}
	truncated := false
	if from <= len(lines) && to-from+1 > lineLimit {
		to = from + lineLimit - 1
		truncated = true
	}
	return &fileRead{path: p, lines: lines, from: from, to: to, capped: truncated, hash: fsx.HashBytes(data)}, nil
}

// Tools returns the read-only tools of the embedded executor using default limits.
func Tools(root *fsx.Root, log *ReadLog, knowledge KnowledgeReader) []llm.Tool {
	return ToolsWithOptions(root, log, knowledge, ToolOptions{})
}

// ToolsWithOptions returns the read-only tools of the embedded executor. Every
// file access goes through root, which confines paths to the project and applies
// the exclusion policy; the tools cannot write, execute or reach the network.
func ToolsWithOptions(root *fsx.Root, log *ReadLog, knowledge KnowledgeReader, opts ToolOptions) []llm.Tool {
	lineLimit := opts.MaxReadLines
	if lineLimit <= 0 {
		lineLimit = maxReadLines
	}
	var filesOnce sync.Once
	var files []string
	var filesErr error
	list := func(ctx context.Context) ([]string, error) {
		filesOnce.Do(func() { files, filesErr = root.Files(ctx) })
		return files, filesErr
	}
	type pendingRead struct {
		callID string
		path   string
		hash   string
		lines  []string
		rawOut string
	}
	var pendingMu sync.Mutex
	pendingByCall := map[string]*pendingRead{}
	var pendingList []*pendingRead
	recordPendingRead := func(pr *pendingRead) {
		pendingMu.Lock()
		defer pendingMu.Unlock()
		if pr.callID != "" {
			pendingByCall[pr.callID] = pr
		}
		pendingList = append(pendingList, pr)
	}
	resolvePendingRead := func(callID, path, state, delivered string, truncated bool) *pendingRead {
		pendingMu.Lock()
		defer pendingMu.Unlock()
		if callID != "" {
			return pendingByCall[callID]
		}
		if state != "" {
			parts := strings.SplitN(state, "\x00", 3)
			if len(parts) >= 2 {
				stPath, stHash := parts[0], parts[1]
				for i := len(pendingList) - 1; i >= 0; i-- {
					pr := pendingList[i]
					if pr.path == stPath && pr.hash == stHash {
						return pr
					}
				}
			}
		}
		// Legacy direct-call matching (when called without Client.Run/CallID):
		// match strictly against the exact generated rawOut prefix so concurrent
		// or mid-batch reads of two versions of the same path never cross-bind.
		prefix := delivered
		if truncated {
			prefix = strings.TrimSuffix(prefix, "\n[output truncated; narrow the request]")
		}
		if prefix == "" || strings.HasPrefix(prefix, "[already read ") || strings.HasPrefix(prefix, "error: ") {
			return nil
		}
		for _, pr := range pendingList {
			if path != "" && pr.path != path {
				continue
			}
			if strings.HasPrefix(pr.rawOut, prefix) {
				return pr
			}
		}
		return nil
	}
	readPathFromArgs := func(raw json.RawMessage) string {
		var a struct {
			Path string `json:"path"`
		}
		if json.Unmarshal(raw, &a) != nil {
			return ""
		}
		p, err := root.Check(a.Path)
		if err != nil {
			return ""
		}
		return p
	}
	renderReadRanges := func(fr *fileRead, ranges []lineRange, partialNote bool) string {
		var b strings.Builder
		if partialNote {
			fmt.Fprintf(&b, "%s (showing unread lines %s of requested %d-%d, %d lines total; other lines in this range are already visible above, unchanged)\n",
				fr.path, formatRanges(ranges), fr.from, fr.to, len(fr.lines))
		} else {
			fmt.Fprintf(&b, "%s (lines %d-%d of %d)\n", fr.path, fr.from, fr.to, len(fr.lines))
		}
		for idx, r := range ranges {
			if idx > 0 {
				b.WriteString("...\n")
			}
			for i := r.From; i <= r.To; i++ {
				b.WriteString(strconv.Itoa(i))
				b.WriteString("\t")
				b.WriteString(fr.lines[i-1])
				b.WriteByte('\n')
			}
		}
		if fr.capped {
			fmt.Fprintf(&b, "[continues; read from line %d]\n", fr.to+1)
		}
		return b.String()
	}
	tools := []llm.Tool{
		{
			Name:        "list_files",
			Description: "List project files whose path matches a glob (\"internal/store/**\", \"**/*.go\", \"cmd/*\"). Returns one path per line with its size; at most 400.",
			Parameters:  `{"type":"object","properties":{"glob":{"type":"string","description":"path glob; ** spans directories"}},"required":["glob"]}`,
			Run: func(ctx context.Context, raw json.RawMessage) (string, error) {
				var a struct{ Glob string }
				if err := json.Unmarshal(raw, &a); err != nil {
					return "", err
				}
				g, err := fsx.CompileGlob(a.Glob)
				if err != nil {
					return "", err
				}
				all, err := list(ctx)
				if err != nil {
					return "", err
				}
				var b strings.Builder
				n := 0
				for _, p := range all {
					if !g.Match(p) {
						continue
					}
					n++
					if n <= maxListed {
						size := int64(-1)
						if info, err := root.Stat(p); err == nil {
							size = info.Size()
						}
						fmt.Fprintf(&b, "%s  %s\n", p, humanSize(size))
					}
				}
				if n == 0 {
					return "no files match " + a.Glob, nil
				}
				if n > maxListed {
					fmt.Fprintf(&b, "[%d more; use a narrower glob]\n", n-maxListed)
				}
				return b.String(), nil
			},
		},
		{
			Name:        "read_file",
			Description: fmt.Sprintf("Read a project text file with line numbers. Reads at most %d lines per call; pass start_line/end_line for other parts.", lineLimit),
			Parameters:  `{"type":"object","properties":{"path":{"type":"string"},"start_line":{"type":"integer","minimum":1},"end_line":{"type":"integer","minimum":1}},"required":["path"]}`,
			Versioned: func(ctx context.Context, raw json.RawMessage, previous string) (string, string, error) {
				fr, err := prepareReadWithLimit(root, raw, lineLimit)
				if err != nil {
					return "", "", err
				}
				if fr.from > fr.to {
					return fmt.Sprintf("%s has no lines in the requested range (%d total)", fr.path, len(fr.lines)), "", nil
				}
				if previous == fr.hash {
					return fmt.Sprintf("[already read %s (lines %d-%d of %d, unchanged) earlier in this task; refer to that output instead of re-reading]", fr.path, fr.from, fr.to, len(fr.lines)), fr.hash, nil
				}
				out := renderReadRanges(fr, []lineRange{{From: fr.from, To: fr.to}}, false)
				recordPendingRead(&pendingRead{
					callID: llm.ToolCallIDFrom(ctx),
					path:   fr.path,
					hash:   fr.hash,
					lines:  fr.lines,
					rawOut: out,
				})
				if !llm.HasDeliveryTracking(ctx) {
					log.recordConfirmedDelivery(llm.ToolCallIDFrom(ctx), fr.path, fr.hash, []lineRange{{From: fr.from, To: fr.to}}, true, 0, llm.DeliveryConfirmed)
				}
				if fr.capped {
					return out, "", nil // Versioned legacy path preserves exact-call cap semantics
				}
				return out, fr.hash, nil
			},
			ContextAware: func(ctx context.Context, raw json.RawMessage, visible []string) (string, string, error) {
				fr, err := prepareReadWithLimit(root, raw, lineLimit)
				if err != nil {
					return "", "", err
				}
				if fr.from > fr.to {
					return fmt.Sprintf("%s has no lines in the requested range (%d total)", fr.path, len(fr.lines)), "", nil
				}
				want := lineRange{From: fr.from, To: fr.to}
				covered := decodeVisibleReadRanges(visible, fr.path, fr.hash)
				gaps := uncoveredRanges(want, covered)
				if len(gaps) == 0 {
					return fmt.Sprintf("[already read %s (lines %d-%d of %d, unchanged) earlier in this task; refer to that output instead of re-reading]", fr.path, fr.from, fr.to, len(fr.lines)), "", nil
				}
				partial := len(gaps) != 1 || gaps[0] != want
				out := renderReadRanges(fr, gaps, partial)
				recordPendingRead(&pendingRead{
					callID: llm.ToolCallIDFrom(ctx),
					path:   fr.path,
					hash:   fr.hash,
					lines:  fr.lines,
					rawOut: out,
				})
				if !llm.HasDeliveryTracking(ctx) {
					log.recordConfirmedDelivery(llm.ToolCallIDFrom(ctx), fr.path, fr.hash, gaps, true, 0, llm.DeliveryConfirmed)
				}
				return out, encodeReadState(fr.path, fr.hash, gaps), nil
			},
			RecomputeState: func(d llm.ToolDelivery) string {
				p := readPathFromArgs(d.Args)
				pr := resolvePendingRead(d.CallID, p, d.State, d.Delivered, d.Truncated)
				if pr == nil {
					return ""
				}
				ranges := parseVerifiedReadRanges(d.Delivered, d.Truncated, pr.lines)
				return encodeReadState(pr.path, pr.hash, ranges)
			},
			StateFromDelivered: func(raw json.RawMessage, delivered string, truncated bool) string {
				p := readPathFromArgs(raw)
				pr := resolvePendingRead("", p, "", delivered, truncated)
				if pr == nil {
					return ""
				}
				ranges := parseVerifiedReadRanges(delivered, truncated, pr.lines)
				return encodeReadState(pr.path, pr.hash, ranges)
			},
			OnDelivery: func(d llm.ToolDelivery) {
				if log == nil {
					return
				}
				p := readPathFromArgs(d.Args)
				pr := resolvePendingRead(d.CallID, p, d.State, d.Delivered, d.Truncated)
				if pr == nil {
					return
				}
				ranges := parseVerifiedReadRanges(d.Delivered, d.Truncated, pr.lines)
				if len(ranges) == 0 {
					// Record non-granting delivery audit event without advancing
					// TOCTOU hash or visible evidence when zero complete lines survived.
					if d.Status != llm.DeliveryConfirmed {
						log.recordConfirmedDelivery(d.CallID, pr.path, pr.hash, nil, true, d.Epoch, d.Status)
					}
					return
				}
				log.recordConfirmedDelivery(d.CallID, pr.path, pr.hash, ranges, true, d.Epoch, d.Status)
			},
			OnDelivered: func(raw json.RawMessage, delivered string, truncated bool) {
				if log == nil {
					return
				}
				p := readPathFromArgs(raw)
				pr := resolvePendingRead("", p, "", delivered, truncated)
				if pr == nil {
					return
				}
				ranges := parseVerifiedReadRanges(delivered, truncated, pr.lines)
				if len(ranges) == 0 {
					return
				}
				log.recordConfirmedDelivery("", pr.path, pr.hash, ranges, true, 0, llm.DeliveryConfirmed)
			},
		},
		{
			Name:        "search_code",
			Description: "Search project text files for a regular expression (RE2 syntax). Optional glob limits the files. Returns path:line: text for at most 80 matches.",
			Parameters:  `{"type":"object","properties":{"pattern":{"type":"string"},"glob":{"type":"string"},"ignore_case":{"type":"boolean"}},"required":["pattern"]}`,
			Run: func(ctx context.Context, raw json.RawMessage) (string, error) {
				var a struct {
					Pattern    string `json:"pattern"`
					Glob       string `json:"glob"`
					IgnoreCase bool   `json:"ignore_case"`
				}
				if err := json.Unmarshal(raw, &a); err != nil {
					return "", err
				}
				expr := a.Pattern
				if a.IgnoreCase {
					expr = "(?i)" + expr
				}
				re, err := regexp.Compile(expr)
				if err != nil {
					return "", err
				}
				var g *fsx.Glob
				if a.Glob != "" {
					if g, err = fsx.CompileGlob(a.Glob); err != nil {
						return "", err
					}
				}
				all, err := list(ctx)
				if err != nil {
					return "", err
				}
				var b strings.Builder
				n := 0
				for _, p := range all {
					if ctx.Err() != nil {
						return "", ctx.Err()
					}
					if g != nil && !g.Match(p) {
						continue
					}
					data, err := root.ReadFile(p, maxSearchedFile)
					if err != nil || !fsx.IsText(data) {
						continue
					}
					var fileHash string
					for i, line := range strings.Split(string(data), "\n") {
						if !re.MatchString(line) {
							continue
						}
						if n < maxMatches {
							if fileHash == "" {
								fileHash = fsx.HashBytes(data)
								// search_code is a localization summary only: record the
								// file snapshot hash for TOCTOU tracking without granting
								// whole-line or whole-file citation authority.
								log.noteHash(p, fileHash)
							}
						}
						n++
						if n <= maxMatches {
							fmt.Fprintf(&b, "%s:%d: %s\n", p, i+1, clipLine(strings.TrimRight(line, "\r"), 240))
						}
					}
				}
				if n == 0 {
					return "no matches", nil
				}
				if n > maxMatches {
					fmt.Fprintf(&b, "[%d more matches; narrow the pattern or glob]\n", n-maxMatches)
				}
				return b.String(), nil
			},
		},
	}
	if knowledge != nil {
		tools = append(tools, llm.Tool{
			Name:        "read_knowledge",
			Description: "Read an existing knowledge entry of this project by id (for example a module entry to build on).",
			Parameters:  `{"type":"object","properties":{"id":{"type":"string"}},"required":["id"]}`,
			Run: func(ctx context.Context, raw json.RawMessage) (string, error) {
				var a struct{ ID string }
				if err := json.Unmarshal(raw, &a); err != nil {
					return "", err
				}
				if a.ID == "" {
					return "", errors.New("id is required")
				}
				return knowledge(ctx, a.ID)
			},
		})
	}
	return tools
}

func humanSize(n int64) string {
	switch {
	case n < 0:
		return "?"
	case n < 1024:
		return strconv.FormatInt(n, 10) + " B"
	case n < 1<<20:
		return strconv.FormatInt(n>>10, 10) + " KB"
	}
	return strconv.FormatInt(n>>20, 10) + " MB"
}

func clipLine(s string, n int) string {
	if len(s) <= n {
		return s
	}
	cut := n
	for cut > 0 && (s[cut]&0xC0) == 0x80 {
		cut--
	}
	return s[:cut] + "…"
}
