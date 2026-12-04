package fsx

import (
	"fmt"
	"regexp"
	"strings"
	"sync"
)

// Glob is a compiled path pattern.
//
// Syntax (paths are slash-separated and repository-relative):
//
//   - "*" matches any run of characters except '/'
//   - "**" matches any number of whole path segments (including none)
//   - "?" matches one character except '/'
//   - "[abc]" is a character class; "[!abc]" negates it
//   - "{a,b}" lists alternatives (no nesting)
//
// A pattern without '/' matches the base name at any depth ("*.pem" matches
// "a/b/c.pem"). A pattern ending in '/' matches the directory and everything
// below it. A leading '/' anchors the pattern at the root and is otherwise
// ignored.
type Glob struct {
	src string
	re  *regexp.Regexp
}

var globCache sync.Map // string -> *Glob

// CompileGlob compiles pattern, caching the result.
func CompileGlob(pattern string) (*Glob, error) {
	if g, ok := globCache.Load(pattern); ok {
		return g.(*Glob), nil
	}
	expr, err := globToRegexp(pattern)
	if err != nil {
		return nil, err
	}
	re, err := regexp.Compile(expr)
	if err != nil {
		return nil, fmt.Errorf("glob %q: %w", pattern, err)
	}
	g := &Glob{src: pattern, re: re}
	globCache.Store(pattern, g)
	return g, nil
}

// MustGlob compiles a pattern known to be valid.
func MustGlob(pattern string) *Glob {
	g, err := CompileGlob(pattern)
	if err != nil {
		panic(err)
	}
	return g
}

// String returns the source pattern.
func (g *Glob) String() string { return g.src }

// Match reports whether the slash-separated relative path matches.
func (g *Glob) Match(path string) bool { return g.re.MatchString(path) }

// MatchAny reports whether path matches any of the patterns. Invalid patterns
// never match.
func MatchAny(patterns []string, path string) bool {
	for _, p := range patterns {
		g, err := CompileGlob(p)
		if err == nil && g.Match(path) {
			return true
		}
	}
	return false
}

func globToRegexp(pattern string) (string, error) {
	p := strings.TrimSpace(pattern)
	if p == "" {
		return "", fmt.Errorf("empty glob")
	}
	if strings.ContainsRune(p, '\\') {
		return "", fmt.Errorf("glob %q: use '/' as the path separator", pattern)
	}
	dirOnly := strings.HasSuffix(p, "/")
	p = strings.TrimSuffix(p, "/")
	anchored := strings.HasPrefix(p, "/")
	p = strings.TrimPrefix(p, "/")
	p = strings.TrimPrefix(p, "./")
	if p == "" {
		return "", fmt.Errorf("glob %q matches nothing", pattern)
	}
	var b strings.Builder
	b.WriteString("^")
	if !anchored && !strings.Contains(p, "/") {
		b.WriteString("(?:.*/)?")
	}
	inAlt := false
	for i := 0; i < len(p); i++ {
		c := p[i]
		switch c {
		case '*':
			if i+1 < len(p) && p[i+1] == '*' {
				atStart := i == 0 || p[i-1] == '/'
				i++
				if atStart && i+1 < len(p) && p[i+1] == '/' {
					i++
					b.WriteString("(?:[^/]+/)*")
				} else if atStart && i+1 == len(p) {
					b.WriteString(".*")
				} else {
					b.WriteString("[^/]*")
				}
				continue
			}
			b.WriteString("[^/]*")
		case '/':
			// A trailing "**" matches any number of whole segments,
			// including none, so "a/**" also matches "a".
			if i+3 == len(p) && p[i+1] == '*' && p[i+2] == '*' {
				b.WriteString("(?:/.*)?")
				i += 2
				continue
			}
			b.WriteString("/")
		case '?':
			b.WriteString("[^/]")
		case '[':
			j := i + 1
			if j < len(p) && (p[j] == '!' || p[j] == '^') {
				j++
			}
			if j < len(p) && p[j] == ']' {
				j++
			}
			for j < len(p) && p[j] != ']' {
				j++
			}
			if j >= len(p) {
				return "", fmt.Errorf("glob %q: unterminated character class", pattern)
			}
			class := p[i+1 : j]
			if strings.HasPrefix(class, "!") {
				class = "^" + class[1:]
			}
			b.WriteString("[" + strings.ReplaceAll(class, `\`, `\\`) + "]")
			i = j
		case '{':
			if inAlt {
				return "", fmt.Errorf("glob %q: nested alternatives", pattern)
			}
			inAlt = true
			b.WriteString("(?:")
		case '}':
			if !inAlt {
				return "", fmt.Errorf("glob %q: unmatched '}'", pattern)
			}
			inAlt = false
			b.WriteString(")")
		case ',':
			if inAlt {
				b.WriteString("|")
			} else {
				b.WriteString(",")
			}
		default:
			b.WriteString(regexp.QuoteMeta(string(c)))
		}
	}
	if inAlt {
		return "", fmt.Errorf("glob %q: unterminated alternatives", pattern)
	}
	if dirOnly {
		b.WriteString("(?:/.*)?")
	}
	b.WriteString("$")
	return b.String(), nil
}
