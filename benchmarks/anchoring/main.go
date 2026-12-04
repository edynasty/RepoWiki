// Command anchoring replays a git repository's history to measure how
// RepoWiki's citation freshness behaves as code evolves.
//
// It samples line-range citations in source files at a base commit, stamps
// them exactly as `repowiki submit` does (internal/evidence), and checks them
// against the k-th later commit that modified the file. Three policies are
// compared against git's own line diff:
//
//   - file:   a citation is stale when the file's content hash changed
//   - lines:  stale unless the same lines still hold the same text
//   - anchor: RepoWiki's policy; the cited block may also have moved
//
// The repository is only read (git rev-list, log, ls-tree, cat-file, diff).
//
//	go run ./benchmarks/anchoring -repo /path/to/repo [-depth 500] [-n 150]
package main

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"math/rand/v2"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/edynasty/RepoWiki/internal/evidence"
	"github.com/edynasty/RepoWiki/internal/fsx"
	"github.com/edynasty/RepoWiki/internal/knowledge"
)

var sourceExt = map[string]bool{
	".go": true, ".py": true, ".java": true, ".kt": true, ".scala": true,
	".c": true, ".cc": true, ".cpp": true, ".h": true, ".hpp": true,
	".ts": true, ".tsx": true, ".js": true, ".jsx": true, ".vue": true,
	".rs": true, ".cs": true, ".rb": true, ".php": true, ".swift": true,
}

type change struct {
	commit  string
	deleted bool
}

// cell accumulates the outcome of one (citation size, horizon) pair.
type cell struct {
	N          int `json:"n"`
	Touched    int `json:"gitTouched"`       // git's diff changed or inserted lines inside the block
	FileStale  int `json:"fileStale"`        // policy file
	LinesStale int `json:"linesStale"`       // policy lines
	AnchStale  int `json:"anchorStale"`      // policy anchor
	Moved      int `json:"anchorMoved"`      // anchor found the block at other lines
	Relocated  int `json:"relocated"`        // git: touched; anchor: same text found elsewhere
	FalseStale int `json:"anchorFalseStale"` // git: untouched; anchor: changed
	Missing    int `json:"deleted"`          // file deleted at that commit
}

type report struct {
	Repo      string           `json:"repo"`
	Base      string           `json:"base"`
	Head      string           `json:"head"`
	BaseDate  string           `json:"baseDate"`
	HeadDate  string           `json:"headDate"`
	Commits   int              `json:"windowCommits"`
	Files     int              `json:"sourceFilesAtBase"`
	Modified  int              `json:"sourceFilesModified"`
	Sampled   map[int]int      `json:"filesSampledPerHorizon"`
	Cells     map[string]*cell `json:"cells"`
	CheckNsOp float64          `json:"checkNsPerCitation"`
}

func main() {
	repo := flag.String("repo", ".", "git repository to replay (read only)")
	depth := flag.Int("depth", 2000, "base = this many first-parent commits before HEAD (at most half the history)")
	n := flag.Int("n", 200, "source files to sample per horizon among those modified after the base")
	sizesFlag := flag.String("sizes", "10,30,80", "citation sizes in lines")
	horizonsFlag := flag.String("horizons", "1,5,20", "check against the k-th later commit that modified the file")
	seed := flag.Uint64("seed", 1, "random seed")
	jsonOut := flag.String("json", "", "also write the report as JSON to this file")
	flag.Parse()
	if err := run(*repo, *depth, *n, ints(*sizesFlag), ints(*horizonsFlag), *seed, *jsonOut); err != nil {
		fmt.Fprintln(os.Stderr, "anchoring:", err)
		os.Exit(1)
	}
}

func ints(s string) []int {
	var out []int
	for _, f := range strings.Split(s, ",") {
		v, err := strconv.Atoi(strings.TrimSpace(f))
		if err != nil || v <= 0 {
			fmt.Fprintf(os.Stderr, "anchoring: bad number %q\n", f)
			os.Exit(2)
		}
		out = append(out, v)
	}
	return out
}

func git(repo string, args ...string) (string, error) {
	cmd := exec.Command("git", append([]string{"-C", repo}, args...)...)
	cmd.Env = append(os.Environ(), "GIT_OPTIONAL_LOCKS=0")
	var out, errb bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &errb
	if err := cmd.Run(); err != nil {
		return "", fmt.Errorf("git %s: %v: %s", strings.Join(args, " "), err, strings.TrimSpace(errb.String()))
	}
	return out.String(), nil
}

// blobs reads file versions through one `git cat-file --batch` process.
type blobs struct {
	in  io.WriteCloser
	out *bufio.Reader
	cmd *exec.Cmd
}

func newBlobs(repo string) (*blobs, error) {
	cmd := exec.Command("git", "-C", repo, "cat-file", "--batch")
	cmd.Env = append(os.Environ(), "GIT_OPTIONAL_LOCKS=0")
	in, err := cmd.StdinPipe()
	if err != nil {
		return nil, err
	}
	out, err := cmd.StdoutPipe()
	if err != nil {
		return nil, err
	}
	if err := cmd.Start(); err != nil {
		return nil, err
	}
	return &blobs{in: in, out: bufio.NewReaderSize(out, 1<<20), cmd: cmd}, nil
}

func (b *blobs) get(rev, path string) ([]byte, error) {
	if _, err := fmt.Fprintf(b.in, "%s:%s\n", rev, path); err != nil {
		return nil, err
	}
	header, err := b.out.ReadString('\n')
	if err != nil {
		return nil, err
	}
	f := strings.Fields(header)
	if len(f) != 3 || f[1] != "blob" {
		return nil, fmt.Errorf("%s:%s: %s", rev, path, strings.TrimSpace(header))
	}
	size, err := strconv.Atoi(f[2])
	if err != nil {
		return nil, err
	}
	data := make([]byte, size+1) // content plus the trailing newline
	if _, err := io.ReadFull(b.out, data); err != nil {
		return nil, err
	}
	return data[:size], nil
}

func (b *blobs) close() { b.in.Close(); b.cmd.Wait() }

var hunkRe = regexp.MustCompile(`^@@ -(\d+)(?:,(\d+))? \+\d+(?:,\d+)? @@`)

// gitTouched reports whether git's line diff (ignoring end-of-line
// whitespace, as RepoWiki's normalisation does) changes, deletes or inserts
// lines inside [from, to] of the old version.
func gitTouched(repo, oldRev, newRev, path string, ranges []knowledge.Lines) ([]bool, error) {
	out, err := git(repo, "diff", "-U0", "--no-color", "--ignore-space-at-eol", oldRev+":"+path, newRev+":"+path)
	if err != nil {
		return nil, err
	}
	touched := make([]bool, len(ranges))
	for _, line := range strings.Split(out, "\n") {
		m := hunkRe.FindStringSubmatch(line)
		if m == nil {
			continue
		}
		a, _ := strconv.Atoi(m[1])
		b := 1
		if m[2] != "" {
			b, _ = strconv.Atoi(m[2])
		}
		for i, r := range ranges {
			if b == 0 {
				// Pure insertion after old line a: inside the block when
				// it lands between two of its lines.
				if r.From <= a && a < r.To {
					touched[i] = true
				}
			} else if a <= r.To && a+b-1 >= r.From {
				touched[i] = true
			}
		}
	}
	return touched, nil
}

func run(repo string, depth, n int, sizes, horizons []int, seed uint64, jsonOut string) error {
	ctx := context.Background()
	revs, err := git(repo, "rev-list", "--first-parent", "HEAD")
	if err != nil {
		return err
	}
	list := strings.Fields(revs)
	if len(list) < 2 {
		return fmt.Errorf("%s has too little history", repo)
	}
	// At most half the history, so the base already has the project's shape.
	depth = min(depth, len(list)/2)
	base := list[depth]
	head := list[0]

	// Every later first-parent commit that modified or deleted each file.
	logOut, err := git(repo, "log", "--first-parent", "--reverse", "--no-renames", "--format=>%H", "--name-status", base+"..HEAD")
	if err != nil {
		return err
	}
	changes := map[string][]change{}
	var cur string
	for _, line := range strings.Split(logOut, "\n") {
		switch {
		case strings.HasPrefix(line, ">"):
			cur = line[1:]
		case line == "":
		default:
			f := strings.SplitN(line, "\t", 2)
			if len(f) != 2 {
				continue
			}
			p := f[1]
			if hist := changes[p]; len(hist) > 0 && hist[len(hist)-1].deleted {
				continue // deleted earlier in the window; ignore re-adds
			}
			switch f[0][0] {
			case 'M':
				changes[p] = append(changes[p], change{commit: cur})
			case 'D':
				changes[p] = append(changes[p], change{commit: cur, deleted: true})
			}
		}
	}

	tree, err := git(repo, "ls-tree", "-r", "--name-only", base)
	if err != nil {
		return err
	}
	var files, modified []string
	for _, p := range strings.Split(strings.TrimSpace(tree), "\n") {
		if !sourceExt[strings.ToLower(filepath.Ext(p))] {
			continue
		}
		files = append(files, p)
		if len(changes[p]) > 0 {
			modified = append(modified, p)
		}
	}
	rng := rand.New(rand.NewPCG(seed, seed^0x9e3779b97f4a7c15))

	b, err := newBlobs(repo)
	if err != nil {
		return err
	}
	defer b.close()
	tmp, err := os.MkdirTemp("", "rw-anchoring-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(tmp)
	root, err := fsx.Open(tmp, nil, nil)
	if err != nil {
		return err
	}
	defer root.Close()

	rep := &report{Repo: filepath.Base(absPath(repo)), Base: base[:12], Head: head[:12], Commits: depth,
		Files: len(files), Modified: len(modified), Sampled: map[int]int{}, Cells: map[string]*cell{}}
	rep.BaseDate, _ = git(repo, "show", "-s", "--format=%cs", base)
	rep.HeadDate, _ = git(repo, "show", "-s", "--format=%cs", head)
	rep.BaseDate, rep.HeadDate = strings.TrimSpace(rep.BaseDate), strings.TrimSpace(rep.HeadDate)
	key := func(size, h int) string { return fmt.Sprintf("%d lines @ +%d", size, h) }
	for _, s := range sizes {
		for _, h := range horizons {
			rep.Cells[key(s, h)] = &cell{}
		}
	}

	var checkTime time.Duration
	checks := 0
	// For each horizon h, sample n files that changed at least h times, cite
	// random ranges at the base and check them after the h-th change.
	for _, h := range horizons {
		var cand []string
		for _, p := range modified {
			if len(changes[p]) >= h {
				cand = append(cand, p)
			}
		}
		rng.Shuffle(len(cand), func(i, j int) { cand[i], cand[j] = cand[j], cand[i] })
		for _, p := range cand {
			if rep.Sampled[h] == n {
				break
			}
			old, err := b.get(base, p)
			if err != nil || !fsx.IsText(old) {
				continue
			}
			// Count lines as RepoWiki does: a final newline ends the last line.
			lines := bytes.Count(bytes.TrimSuffix(fsx.Normalize(old), []byte("\n")), []byte("\n")) + 1
			var srcs []knowledge.Source
			for _, s := range sizes {
				if lines < s {
					continue
				}
				from := 1 + rng.IntN(lines-s+1)
				srcs = append(srcs, knowledge.Source{Path: "f", Lines: knowledge.Lines{From: from, To: from + s - 1}})
			}
			if len(srcs) == 0 {
				continue
			}
			rep.Sampled[h]++
			if err := os.WriteFile(filepath.Join(tmp, "f"), old, 0o644); err != nil {
				return err
			}
			e := &knowledge.Entry{Sources: srcs}
			if is := (&evidence.Checker{Root: root}).Stamp(ctx, e); len(is) > 0 {
				return fmt.Errorf("%s: stamp: %v", p, is)
			}
			ranges := make([]knowledge.Lines, len(e.Sources))
			for i, s := range e.Sources {
				ranges[i] = s.Lines
			}
			ch := changes[p][h-1]
			if ch.deleted {
				for _, r := range ranges {
					c := rep.Cells[key(r.To-r.From+1, h)]
					c.N++
					c.Missing++
				}
				continue
			}
			now, err := b.get(ch.commit, p)
			if err != nil {
				return err
			}
			touched, err := gitTouched(repo, base, ch.commit, p, ranges)
			if err != nil {
				return err
			}
			if err := os.WriteFile(filepath.Join(tmp, "f"), now, 0o644); err != nil {
				return err
			}
			t0 := time.Now()
			f := (&evidence.Checker{Root: root}).Check(ctx, e)
			checkTime += time.Since(t0)
			checks += len(e.Sources)
			fileChanged := fsx.HashBytes(old) != fsx.HashBytes(now)
			for i, st := range f.Sources {
				c := rep.Cells[key(ranges[i].To-ranges[i].From+1, h)]
				c.N++
				if touched[i] {
					c.Touched++
				}
				if fileChanged {
					c.FileStale++
				}
				fresh := true
				switch st.State {
				case evidence.SourceOK, evidence.SourceInPlace:
				case evidence.SourceMoved:
					c.Moved++
					c.LinesStale++
				default:
					fresh = false
					c.AnchStale++
					c.LinesStale++
				}
				if touched[i] && fresh {
					c.Relocated++
				}
				if !touched[i] && !fresh {
					c.FalseStale++
				}
			}
		}
	}
	if checks > 0 {
		rep.CheckNsOp = float64(checkTime.Nanoseconds()) / float64(checks)
	}
	printReport(rep, sizes, horizons, key)
	if jsonOut != "" {
		data, _ := json.MarshalIndent(rep, "", " ")
		return os.WriteFile(jsonOut, append(data, '\n'), 0o644)
	}
	return nil
}

func absPath(p string) string {
	if a, err := filepath.Abs(p); err == nil {
		return a
	}
	return p
}

func pct(a, n int) string {
	if n == 0 {
		return "-"
	}
	return fmt.Sprintf("%.0f%%", 100*float64(a)/float64(n))
}

func printReport(r *report, sizes, horizons []int, key func(int, int) string) {
	fmt.Printf("%s: base %s (%s) .. head %s (%s), %d first-parent commits\n", r.Repo, r.Base, r.BaseDate, r.Head, r.HeadDate, r.Commits)
	fmt.Printf("source files at base: %d, modified in the window: %d (%s), files sampled per horizon: %v\n",
		r.Files, r.Modified, pct(r.Modified, r.Files), r.Sampled)
	fmt.Println("| citation | after k-th change | n | git touched | stale: file | stale: lines | stale: anchor | moved | relocated | anchor false stale | deleted |")
	fmt.Println("|---|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|")
	keys := make([]string, 0, len(r.Cells))
	for _, s := range sizes {
		for _, h := range horizons {
			keys = append(keys, key(s, h))
		}
	}
	for _, k := range keys {
		c := r.Cells[k]
		parts := strings.SplitN(k, " @ +", 2)
		fmt.Printf("| %s | %s | %d | %s | %s | %s | %s | %s | %s | %s | %s |\n", parts[0], parts[1], c.N,
			pct(c.Touched, c.N), pct(c.FileStale+c.Missing, c.N), pct(c.LinesStale+c.Missing, c.N), pct(c.AnchStale+c.Missing, c.N),
			pct(c.Moved, c.N), pct(c.Relocated, c.N), pct(c.FalseStale, c.N), pct(c.Missing, c.N))
	}
	fmt.Printf("check cost: %.1f µs per citation (file read, hash, anchor search)\n", r.CheckNsOp/1000)
}
