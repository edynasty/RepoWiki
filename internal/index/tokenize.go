// Package index ranks knowledge entries for a query. It is an in-memory
// BM25F index built from the entry files on each invocation: knowledge
// directories are small (tens to a few thousand entries), the build is
// measured in milliseconds (see docs/BENCHMARKS.md), and having no persistent
// index means nothing to corrupt, migrate or lock between agents.
package index

import (
	"strings"
	"unicode"
	"unicode/utf8"
)

var stopWords = map[string]bool{
	"a": true, "an": true, "and": true, "are": true, "as": true, "at": true, "be": true, "by": true,
	"for": true, "from": true, "how": true, "in": true, "is": true, "it": true, "of": true, "on": true,
	"or": true, "the": true, "this": true, "to": true, "what": true, "when": true, "where": true,
	"which": true, "with": true, "does": true, "do": true, "why": true, "we": true, "i": true,
}

func isCJK(r rune) bool {
	return unicode.Is(unicode.Han, r) || unicode.Is(unicode.Hiragana, r) ||
		unicode.Is(unicode.Katakana, r) || unicode.Is(unicode.Hangul, r)
}

// Tokenize splits text into search terms:
//   - lower-cased runs of letters and digits;
//   - identifiers additionally split at camelCase, snake_case and
//     letter/digit boundaries ("parseHTTPRequest" -> parsehttprequest, parse,
//     http, request);
//   - CJK runs as overlapping character bigrams (a single character stays a
//     unigram), which needs no dictionary and matches any substring of two or
//     more characters.
func Tokenize(text string) []string {
	var out []string
	eachToken(text, func(t string) { out = append(out, t) })
	return out
}

// eachToken calls emit for every term of text (see Tokenize). Terms are
// substrings of text whenever no case folding is needed, so indexing
// allocates little; ASCII, by far the common case in code knowledge, takes a
// fast path that never consults the Unicode tables.
func eachToken(text string, emit func(string)) {
	ws, cs := -1, -1 // start offsets of the current word / CJK run
	flushWord := func(end int) {
		if ws >= 0 {
			emitWord(text[ws:end], emit)
			ws = -1
		}
	}
	flushCJK := func(end int) {
		if cs >= 0 {
			emitCJK(text[cs:end], emit)
			cs = -1
		}
	}
	for i, r := range text {
		if r < utf8.RuneSelf {
			if 'a' <= r && r <= 'z' || 'A' <= r && r <= 'Z' || '0' <= r && r <= '9' || r == '_' {
				flushCJK(i)
				if ws < 0 {
					ws = i
				}
			} else {
				flushWord(i)
				flushCJK(i)
			}
			continue
		}
		switch {
		case isCJK(r):
			flushWord(i)
			if cs < 0 {
				cs = i
			}
		case unicode.IsLetter(r) || unicode.IsDigit(r):
			flushCJK(i)
			if ws < 0 {
				ws = i
			}
		default:
			flushWord(i)
			flushCJK(i)
		}
	}
	flushWord(len(text))
	flushCJK(len(text))
}

func emitWord(w string, emit func(string)) {
	lw := strings.ToLower(w)
	if !stopWords[lw] {
		emit(lw)
	}
	if !needsSplit(w) {
		return
	}
	parts := splitIdent(w)
	if len(parts) > 1 {
		for _, p := range parts {
			p = strings.ToLower(p)
			if len(p) > 1 && !stopWords[p] && p != lw {
				emit(p)
			}
		}
	}
}

// emitCJK emits overlapping character bigrams of a CJK run (a single
// character stays a unigram).
func emitCJK(s string, emit func(string)) {
	count, p0, p1 := 0, 0, 0
	for i := range s {
		switch count {
		case 0:
			p0 = i
		case 1:
			p1 = i
		default:
			emit(s[p0:i])
			p0, p1 = p1, i
		}
		count++
	}
	if count == 1 {
		emit(s)
	} else if count > 1 {
		emit(s[p0:])
	}
}

// needsSplit reports whether splitIdent could split w: it has an
// underscore, an upper-case letter, a letter/digit boundary or non-ASCII
// letters. Plain lower-case words, the bulk of prose, skip the split.
func needsSplit(w string) bool {
	letter, digit := false, false
	for i := 0; i < len(w); i++ {
		c := w[i]
		switch {
		case c >= utf8.RuneSelf, c == '_', 'A' <= c && c <= 'Z':
			return true
		case '0' <= c && c <= '9':
			digit = true
		default:
			letter = true
		}
	}
	return letter && digit
}

// splitIdent splits an identifier at '_', lower-to-upper transitions,
// acronym ends ("HTTPServer" -> HTTP, Server) and letter/digit boundaries.
func splitIdent(s string) []string {
	var parts []string
	start := 0
	runes := []rune(s)
	cls := func(r rune) int {
		switch {
		case unicode.IsUpper(r):
			return 1
		case unicode.IsLower(r):
			return 2
		case unicode.IsDigit(r):
			return 3
		}
		return 0
	}
	cut := func(i int) {
		if i > start {
			parts = append(parts, string(runes[start:i]))
		}
		start = i
	}
	for i := 0; i < len(runes); i++ {
		if runes[i] == '_' {
			cut(i)
			start = i + 1
			continue
		}
		if i == start {
			continue
		}
		prev, cur := cls(runes[i-1]), cls(runes[i])
		switch {
		case prev == 2 && cur == 1:
			cut(i)
		case prev == 1 && cur == 1 && i+1 < len(runes) && cls(runes[i+1]) == 2:
			cut(i)
		case (prev == 3) != (cur == 3) && prev != 0 && cur != 0:
			cut(i)
		}
	}
	cut(len(runes))
	return parts
}

// EstimateTokens approximates a model token count: CJK characters count one
// each, other text one per four bytes. It is used only for output budgets.
func EstimateTokens(s string) int {
	cjk, other := 0, 0
	for _, r := range s {
		if isCJK(r) {
			cjk++
		} else {
			other += utf8.RuneLen(r)
		}
	}
	return cjk + (other+3)/4
}
