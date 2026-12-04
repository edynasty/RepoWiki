package index

import (
	"math"
	"sort"
	"strings"

	"github.com/edynasty/RepoWiki/internal/knowledge"
)

// Field weights for BM25F. Titles, ids and tags name a topic; summaries and
// headings describe it; bodies mention many things in passing.
const (
	wID       = 3.0
	wTitle    = 4.0
	wTags     = 3.0
	wSummary  = 2.0
	wHeadings = 2.0
	wPaths    = 1.5
	wBody     = 1.0

	k1 = 1.2
	b  = 0.75
)

// Doc is one indexed entry.
type Doc struct {
	Entry    *knowledge.Entry
	Sections []knowledge.Section
}

type docStats struct {
	doc    *Doc
	tf     map[string]float64
	length float64
}

// Index is an immutable BM25F index.
type Index struct {
	docs   []docStats
	df     map[string]int
	avgLen float64
}

// Build indexes docs.
func Build(docs []*Doc) *Index {
	ix := &Index{df: map[string]int{}}
	total := 0.0
	for _, d := range docs {
		e := d.Entry
		st := docStats{doc: d, tf: map[string]float64{}}
		add := func(text string, w float64) {
			eachToken(text, func(t string) {
				st.tf[t] += w
				st.length += w
			})
		}
		add(strings.ReplaceAll(e.ID, "/", " "), wID)
		add(e.Title, wTitle)
		add(strings.Join(e.Tags, " "), wTags)
		add(e.Summary, wSummary)
		var heads []string
		for _, s := range d.Sections {
			if s.Heading != "" {
				heads = append(heads, s.Heading)
			}
		}
		add(strings.Join(heads, " "), wHeadings)
		add(strings.Join(append(e.SourcePaths(), e.Scope...), " "), wPaths)
		add(e.Body, wBody)
		for t := range st.tf {
			ix.df[t]++
		}
		total += st.length
		ix.docs = append(ix.docs, st)
	}
	if len(docs) > 0 {
		ix.avgLen = total / float64(len(docs))
	}
	return ix
}

// Len returns the number of indexed entries.
func (ix *Index) Len() int { return len(ix.docs) }

// SectionHit is a section that matched the query.
type SectionHit struct {
	Anchor  string  `json:"anchor"`
	Heading string  `json:"heading"`
	Line    int     `json:"line"`
	Snippet string  `json:"snippet"`
	Score   float64 `json:"-"`
}

// Hit is a ranked entry.
type Hit struct {
	Doc      *Doc
	Score    float64
	Matched  int
	Sections []SectionHit
}

// QueryTerms tokenizes a query, dropping duplicates.
func QueryTerms(q string) []string {
	seen := map[string]bool{}
	var out []string
	for _, t := range Tokenize(q) {
		if !seen[t] {
			seen[t] = true
			out = append(out, t)
		}
	}
	return out
}

// Search ranks the entries that contain at least one query term and pass
// keep (nil keeps all). An empty query ranks nothing.
func (ix *Index) Search(query string, keep func(*Doc) bool) []Hit {
	terms := QueryTerms(query)
	if len(terms) == 0 {
		return nil
	}
	n := float64(len(ix.docs))
	idf := make([]float64, len(terms))
	for i, t := range terms {
		df := float64(ix.df[t])
		idf[i] = math.Log(1 + (n-df+0.5)/(df+0.5))
	}
	var hits []Hit
	for i := range ix.docs {
		st := &ix.docs[i]
		if keep != nil && !keep(st.doc) {
			continue
		}
		score, matched := 0.0, 0
		norm := k1 * (1 - b + b*st.length/math.Max(ix.avgLen, 1))
		for j, t := range terms {
			tf := st.tf[t]
			if tf == 0 {
				continue
			}
			matched++
			score += idf[j] * tf * (k1 + 1) / (tf + norm)
		}
		if matched == 0 {
			continue
		}
		// Prefer entries that cover more of the query.
		score *= 0.5 + 0.5*float64(matched)/float64(len(terms))
		hits = append(hits, Hit{Doc: st.doc, Score: score, Matched: matched})
	}
	sort.SliceStable(hits, func(i, j int) bool {
		if hits[i].Score != hits[j].Score {
			return hits[i].Score > hits[j].Score
		}
		return hits[i].Doc.Entry.ID < hits[j].Doc.Entry.ID
	})
	return hits
}

// MatchSections returns up to max sections of h's entry that contain query
// terms, best first, each with its best-matching line as a snippet.
func MatchSections(d *Doc, query string, max int) []SectionHit {
	terms := QueryTerms(query)
	if len(terms) == 0 || max <= 0 {
		return nil
	}
	want := map[string]bool{}
	for _, t := range terms {
		want[t] = true
	}
	var out []SectionHit
	// A section's text includes its subsections, which have entries of their
	// own. Matching only the lines the section owns keeps a parent from
	// reporting a subsection's content a second time.
	for i, s := range d.Sections {
		lines := strings.Split(ownText(d.Sections, i), "\n")
		best, bestLine, total := 0, 0, 0.0
		for i, l := range lines {
			c := 0
			for _, t := range Tokenize(l) {
				if want[t] {
					c++
				}
			}
			if i == 0 && s.Heading != "" {
				total += 2 * float64(c)
			} else {
				total += float64(c)
			}
			if c > best {
				best, bestLine = c, i
			}
		}
		if total == 0 {
			continue
		}
		snippet := strings.TrimSpace(lines[bestLine])
		snippet = strings.TrimLeft(snippet, "#>-*| ")
		out = append(out, SectionHit{
			Anchor: s.Anchor, Heading: s.Heading,
			Line:    s.StartLine + bestLine,
			Snippet: clip(snippet, 160),
			Score:   total / math.Sqrt(float64(len(lines))+1),
		})
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].Score > out[j].Score })
	if len(out) > max {
		out = out[:max]
	}
	return out
}

// ownText returns the lines a section owns: its heading and body up to the
// next section's start. A section's Text also covers its subsections, so
// without this a query matching a subsection would also match every ancestor.
func ownText(secs []knowledge.Section, i int) string {
	s := secs[i]
	if i+1 < len(secs) && secs[i+1].StartLine <= s.EndLine {
		n := secs[i+1].StartLine - s.StartLine
		if lines := strings.Split(s.Text, "\n"); n < len(lines) {
			return strings.Join(lines[:n], "\n")
		}
	}
	return s.Text
}

func clip(s string, n int) string {
	if len(s) <= n {
		return s
	}
	cut := n
	for cut > 0 && (s[cut]&0xC0) == 0x80 {
		cut--
	}
	return s[:cut] + "…"
}
