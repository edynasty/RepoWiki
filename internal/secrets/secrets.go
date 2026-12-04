// Package secrets finds credentials in text so they never enter a knowledge
// entry or leave the machine in a prompt. Detection is deliberately simple and
// biased towards flagging: a false positive costs a rewrite, a false negative
// can leak a key.
package secrets

import (
	"math"
	"regexp"
	"strings"
)

// Finding is one suspected credential.
type Finding struct {
	Rule string `json:"rule"`
	Line int    `json:"line"`
	// Redacted shows only the first characters of the match.
	Redacted string `json:"redacted"`
}

type rule struct {
	name    string
	re      *regexp.Regexp
	group   int  // capture group holding the secret value (0 = whole match)
	entropy bool // require a high-entropy value
}

var rules = []rule{
	{name: "private-key", re: regexp.MustCompile(`-----BEGIN (?:[A-Z]+ )?PRIVATE KEY(?: BLOCK)?-----`)},
	{name: "aws-access-key", re: regexp.MustCompile(`\b(?:AKIA|ASIA|AGPA|AIDA|AROA|ANPA)[0-9A-Z]{16}\b`)},
	{name: "github-token", re: regexp.MustCompile(`\b(?:gh[pousr]_[A-Za-z0-9]{36,}|github_pat_[A-Za-z0-9_]{60,})\b`)},
	{name: "gitlab-token", re: regexp.MustCompile(`\bglpat-[A-Za-z0-9_-]{20,}\b`)},
	{name: "slack-token", re: regexp.MustCompile(`\bxox[abposr]-[A-Za-z0-9-]{10,}\b`)},
	{name: "openai-style-key", re: regexp.MustCompile(`\bsk-(?:proj-|ant-|or-v1-)?[A-Za-z0-9_-]{24,}\b`)},
	{name: "google-api-key", re: regexp.MustCompile(`\bAIza[0-9A-Za-z_-]{35}\b`)},
	{name: "stripe-key", re: regexp.MustCompile(`\b(?:sk|rk)_live_[A-Za-z0-9]{20,}\b`)},
	{name: "jwt", re: regexp.MustCompile(`\beyJ[A-Za-z0-9_-]{10,}\.eyJ[A-Za-z0-9_-]{10,}\.[A-Za-z0-9_-]{10,}`)},
	{name: "url-credentials", re: regexp.MustCompile(`[a-zA-Z][a-zA-Z0-9+.-]*://[^\s:/@]+:([^\s:/@]{6,})@`), group: 1, entropy: true},
	{
		name:    "assigned-secret",
		re:      regexp.MustCompile(`(?i)\b(?:api[_-]?key|secret(?:[_-]?key)?|access[_-]?token|auth[_-]?token|password|passwd|client[_-]?secret)\b\s*[:=]\s*["']?([^\s"'<>{}$]{12,})`),
		group:   1,
		entropy: true,
	},
}

// Scan returns suspected credentials in text.
func Scan(text string) []Finding {
	var out []Finding
	lines := strings.Split(text, "\n")
	for i, line := range lines {
		for _, r := range rules {
			for _, m := range r.re.FindAllStringSubmatch(line, -1) {
				value := m[0]
				if r.group > 0 && r.group < len(m) {
					value = m[r.group]
				}
				if r.entropy && !looksRandom(value) {
					continue
				}
				out = append(out, Finding{Rule: r.name, Line: i + 1, Redacted: redact(value)})
			}
		}
	}
	return out
}

// looksRandom filters placeholders such as "your-password-here": a value must
// mix letters and digits and have high character entropy.
func looksRandom(s string) bool {
	if len(s) < 12 {
		return false
	}
	var letters, digits int
	for _, r := range s {
		switch {
		case r >= '0' && r <= '9':
			digits++
		case (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z'):
			letters++
		}
	}
	if letters == 0 || digits == 0 {
		return false
	}
	return entropy(s) >= 3.3
}

func entropy(s string) float64 {
	counts := map[rune]int{}
	n := 0
	for _, r := range s {
		counts[r]++
		n++
	}
	var h float64
	for _, c := range counts {
		p := float64(c) / float64(n)
		h -= p * math.Log2(p)
	}
	return h
}

func redact(s string) string {
	if len(s) <= 4 {
		return "****"
	}
	return s[:4] + strings.Repeat("*", 8)
}
