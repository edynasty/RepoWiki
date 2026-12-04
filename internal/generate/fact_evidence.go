package generate

import (
	"slices"
	"strings"

	"github.com/edynasty/RepoWiki/internal/fsx"
	"github.com/edynasty/RepoWiki/internal/knowledge"
)

// actualBodyCitations uses the same distinction as Stamp: a bare file
// mention beside ranged citations is not an additional whole-file claim.
func actualBodyCitations(cites []knowledge.Citation, sources []knowledge.Source) []knowledge.Citation {
	ranged := make(map[string]bool)
	for _, s := range sources {
		if s.Path != "" && !s.Lines.IsZero() {
			ranged[s.Path] = true
		}
	}
	out := cites[:0]
	for _, ct := range cites {
		p, err := fsx.Clean(ct.Path)
		if err != nil || p == "." || (!ct.Explicit && ranged[p]) {
			continue
		}
		ct.Path = p
		out = append(out, ct)
	}
	return out
}

func changedFactFields(prev, en *knowledge.Entry) []string {
	var fields []string
	if strings.TrimSpace(prev.Title) != strings.TrimSpace(en.Title) {
		fields = append(fields, "title")
	}
	if strings.TrimSpace(prev.Summary) != strings.TrimSpace(en.Summary) {
		fields = append(fields, "summary")
	}
	if prev.Basis != en.Basis {
		fields = append(fields, "basis")
	}
	if !slices.Equal(prev.Tags, en.Tags) {
		fields = append(fields, "tags")
	}
	if !slices.Equal(prev.Related, en.Related) {
		fields = append(fields, "related")
	}
	if !slices.Equal(prev.Scope, en.Scope) {
		fields = append(fields, "scope")
	}
	// File sources are checked by scope separately. Notes and URLs are not
	// evidence that an embedded executor can observe through read_file.
	external := func(src []knowledge.Source) []knowledge.Source {
		var out []knowledge.Source
		for _, s := range src {
			if s.Path == "" {
				out = append(out, knowledge.Source{URL: s.URL, Note: s.Note})
			}
		}
		return out
	}
	if !slices.Equal(external(prev.Sources), external(en.Sources)) {
		fields = append(fields, "sources")
	}
	return fields
}

// factChanges finds revised content without a citation local to that block.
// With no local source binding, only fresh reads of the retained file sources
// can authorize it; old evidence still applies to unchanged local blocks.
// This proves evidence availability, not that prose accurately interprets it.
func (c *carriedEvidence) factChanges(en *knowledge.Entry, blocks []bodyBlock, cites []knowledge.Citation) []string {
	if c == nil {
		return nil
	}
	fields := changedFactFields(c.prev, en)
	old := make(map[string]int, len(c.prevBlocks))
	for _, blk := range c.prevBlocks {
		old[blockKey(blk)]++
	}
	recorded := make(map[citationKey]bool, len(en.Sources))
	for _, s := range en.Sources {
		if s.Path != "" && s.Hash != "" {
			recorded[citationKey{s.Path, s.Lines.From, s.Lines.To}] = true
		}
	}
	for i, ci := 0, 0; i < len(blocks); i++ {
		blk := blocks[i]
		key := blockKey(blk)
		if old[key] > 0 {
			old[key]--
			continue
		}
		for ci < len(cites) && cites[ci].Line < blk.startLine {
			ci++
		}
		local := false
		for j := ci; j < len(cites) && cites[j].Line <= blk.endLine; j++ {
			ct := cites[j]
			if recorded[citationKey{ct.Path, ct.Lines.From, ct.Lines.To}] {
				local = true
				break
			}
		}
		if !local {
			fields = append(fields, "body")
			break
		}
	}
	return fields
}

func (c *carriedEvidence) changedVersion(key citationKey, hash string) bool {
	if c == nil {
		return false
	}
	old, ok := c.verified[key]
	return ok && old.hash != hash
}
