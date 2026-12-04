// Package export writes a snapshot of a knowledge base for publishing (a
// static site, a wiki) or for other tools. Exports are derived output: the
// entry files in .rwiki/knowledge stay the source of truth, and an export
// records the freshness each entry had when it was taken.
package export

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/edynasty/RepoWiki/internal/engine"
	"github.com/edynasty/RepoWiki/internal/evidence"
	"github.com/edynasty/RepoWiki/internal/knowledge"
)

// MarkerName identifies a directory written by Export.
const MarkerName = "rwiki-export.json"

// Formats.
const (
	FormatMarkdown = "markdown"
	FormatJSON     = "json"
)

// ErrNotEmpty reports a target directory that holds other files.
var ErrNotEmpty = errors.New("target directory is not empty and is not a previous RepoWiki export")

// Entry is one exported entry.
type Entry struct {
	*knowledge.Entry
	Freshness    evidence.State `json:"freshness"`
	StaleSources []string       `json:"staleSources,omitempty"`
}

// Snapshot is the JSON export and the export marker.
type Snapshot struct {
	Format   string             `json:"format"`
	Exported time.Time          `json:"exported"`
	Project  engine.ProjectInfo `json:"project"`
	Counts   map[string]int     `json:"freshness"`
	Entries  []Entry            `json:"entries,omitempty"`
	Invalid  []string           `json:"invalid,omitempty"`
	// Files lists this export's outputs, including the marker.
	Files []string `json:"files,omitempty"`
	// Owned records the exact bytes written at each path. It is an
	// integrity record, not authentication: a forged marker can invent one.
	// Pruning still requires the recorded bytes to be present at a
	// legitimate export path as a regular, non-symlinked file; legacy
	// markers without digests authorise nothing.
	Owned []OwnedFile `json:"owned,omitempty"`
}

// Options controls Export.
type Options struct {
	Dir    string
	Format string
	// Force writes into a non-empty directory that is not an export.
	Force bool
}

// Result reports an export.
type Result struct {
	Dir     string   `json:"dir"`
	Format  string   `json:"format"`
	Entries int      `json:"entries"`
	Files   []string `json:"files"`
	Invalid []string `json:"invalid,omitempty"`
}

// Export writes the knowledge base to o.Dir.
func Export(ctx context.Context, eng *engine.Engine, o Options) (*Result, error) {
	if o.Format == "" {
		o.Format = FormatMarkdown
	}
	if o.Format != FormatMarkdown && o.Format != FormatJSON {
		return nil, fmt.Errorf("unknown export format %q (want markdown or json)", o.Format)
	}
	dir, err := resolve(o.Dir)
	if err != nil {
		return nil, err
	}
	stateDir, err := resolve(eng.P.Dir())
	if err != nil {
		return nil, err
	}
	if within(stateDir, dir) || within(eng.P.Dir(), dir) {
		return nil, fmt.Errorf("refusing to export into %s (inside .rwiki)", dir)
	}
	target, err := openExportRoot(dir)
	if err != nil {
		return nil, err
	}
	defer target.Close()
	previous, validMarker := target.readMarker()
	if !validMarker && !o.Force {
		empty, err := target.empty()
		if err != nil {
			return nil, err
		}
		if !empty {
			return nil, fmt.Errorf("%w: %s (use --force)", ErrNotEmpty, dir)
		}
	}
	items, err := eng.Items()
	if err != nil {
		return nil, err
	}
	// One acceptance policy for the publishing snapshot: an entry is
	// exported only when Verify reports no structural or evidence error for
	// it, and every rejected file (including a file name that is not a valid
	// id) is listed in 'invalid'. Freshness may be stale; that is a
	// snapshot property, not a rejection.
	vr, err := eng.Verify(ctx, nil)
	if err != nil {
		return nil, err
	}
	bad := map[string]bool{}
	var invalid []string
	addInvalid := func(id string) {
		if id == "" || bad[id] {
			return
		}
		bad[id] = true
		invalid = append(invalid, id)
	}
	for _, is := range vr.Issues {
		if is.Severity == knowledge.Error {
			addInvalid(is.ID)
		}
	}
	snap := Snapshot{Format: o.Format, Exported: time.Now().UTC(), Project: eng.Info(ctx), Counts: map[string]int{}}
	for _, it := range items {
		if it.Err != nil || bad[it.ID] {
			addInvalid(it.ID)
			continue
		}
		f := eng.Freshness(ctx, it)
		snap.Entries = append(snap.Entries, Entry{Entry: it.Entry, Freshness: f.State, StaleSources: f.StaleSources()})
		snap.Counts[string(f.State)]++
	}
	snap.Invalid = invalid
	res := &Result{Dir: dir, Format: o.Format, Entries: len(snap.Entries), Invalid: invalid}
	var stamps []OwnedFile
	write := func(rel string, data []byte) error {
		if err := target.writeFile(rel, data); err != nil {
			return err
		}
		res.Files = append(res.Files, rel)
		stamps = append(stamps, stampFile(rel, data))
		return nil
	}
	switch o.Format {
	case FormatJSON:
		data, err := json.MarshalIndent(snap, "", "  ")
		if err != nil {
			return nil, err
		}
		if err := write("knowledge.json", append(data, '\n')); err != nil {
			return nil, err
		}
	case FormatMarkdown:
		for _, e := range snap.Entries {
			if err := write(e.ID+".md", renderPage(e)); err != nil {
				return nil, err
			}
		}
		if err := write("index.md", renderIndex(snap)); err != nil {
			return nil, err
		}
	}
	marker := snap
	marker.Entries = nil
	marker.Files = append(res.Files, MarkerName)
	marker.Owned = stamps
	data, _ := json.MarshalIndent(marker, "", "  ")
	if err := target.writeFile(MarkerName, append(data, '\n')); err != nil {
		return nil, err
	}
	res.Files = marker.Files
	if err := target.prune(res.Files, previous.Owned); err != nil {
		return nil, err
	}
	return res, nil
}

// stampFile records the length and digest used for conservative pruning.
func stampFile(rel string, data []byte) OwnedFile {
	sum := sha256.Sum256(data)
	return OwnedFile{Path: rel, Size: int64(len(data)), SHA256: hex.EncodeToString(sum[:])}
}

// renderPage keeps the entry's header (static site generators read it as
// front matter) and adds the freshness at export time.
func renderPage(e Entry) []byte {
	data, err := knowledge.Render(e.Entry)
	if err != nil {
		return nil
	}
	note := fmt.Sprintf("\n> Freshness when exported: **%s**", e.Freshness)
	if len(e.StaleSources) > 0 {
		note += " (changed: " + strings.Join(e.StaleSources, ", ") + ")"
	}
	note += ". The source files are the authority.\n"
	head, body, ok := splitHeader(data)
	if !ok {
		return data
	}
	return []byte(head + note + body)
}

func splitHeader(data []byte) (head, body string, ok bool) {
	s := string(data)
	if !strings.HasPrefix(s, "---\n") {
		return "", "", false
	}
	end := strings.Index(s[4:], "\n---\n")
	if end < 0 {
		return "", "", false
	}
	cut := 4 + end + 5
	return s[:cut], s[cut:], true
}

var kindOrder = []knowledge.Kind{"overview", "architecture", "module", "interface", "workflow", "invariant", "decision", "testing", "troubleshooting", "lesson"}

func renderIndex(s Snapshot) []byte {
	var b strings.Builder
	fmt.Fprintf(&b, "# %s knowledge\n\n", s.Project.Name)
	fmt.Fprintf(&b, "Exported %s", s.Exported.Format("2006-01-02 15:04 UTC"))
	if s.Project.Head != "" {
		fmt.Fprintf(&b, " at `%s`", s.Project.Head)
	}
	fmt.Fprintf(&b, ". Freshness: %d fresh, %d stale, %d unknown.\n", s.Counts["fresh"], s.Counts["stale"], s.Counts["unknown"])
	byKind := map[knowledge.Kind][]Entry{}
	for _, e := range s.Entries {
		byKind[e.Kind] = append(byKind[e.Kind], e)
	}
	kinds := append([]knowledge.Kind(nil), kindOrder...)
	for k := range byKind {
		if !containsKind(kinds, k) {
			kinds = append(kinds, k)
		}
	}
	for _, k := range kinds {
		list := byKind[k]
		if len(list) == 0 {
			continue
		}
		sort.Slice(list, func(i, j int) bool { return list[i].ID < list[j].ID })
		fmt.Fprintf(&b, "\n## %s\n\n", titleCase(string(k)))
		for _, e := range list {
			mark := ""
			if e.Freshness != evidence.Fresh {
				mark = " _(" + string(e.Freshness) + ")_"
			}
			fmt.Fprintf(&b, "- [%s](%s.md)%s: %s\n", e.Title, e.ID, mark, oneLine(e.Summary))
		}
	}
	return []byte(b.String())
}

func containsKind(list []knowledge.Kind, k knowledge.Kind) bool {
	for _, x := range list {
		if x == k {
			return true
		}
	}
	return false
}

func titleCase(s string) string {
	if s == "" {
		return s
	}
	return strings.ToUpper(s[:1]) + s[1:]
}

func oneLine(s string) string { return strings.Join(strings.Fields(s), " ") }

func within(dir, p string) bool {
	// Conservatively protect the state directory on case-insensitive volumes.
	rel, err := filepath.Rel(strings.ToLower(dir), strings.ToLower(p))
	return err == nil && rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator))
}

// resolve makes p absolute and resolves symlinks in its longest existing
// prefix, so it compares correctly with resolved project paths even when
// the target does not exist yet.
func resolve(p string) (string, error) {
	abs, err := filepath.Abs(p)
	if err != nil {
		return "", err
	}
	var rest []string
	for d := abs; ; d = filepath.Dir(d) {
		if r, err := filepath.EvalSymlinks(d); err == nil {
			return filepath.Join(append([]string{r}, rest...)...), nil
		}
		if filepath.Dir(d) == d {
			return abs, nil
		}
		rest = append([]string{filepath.Base(d)}, rest...)
	}
}
