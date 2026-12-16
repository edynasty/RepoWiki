package fsx

import (
	"path"
	"strings"
)

// Reason codes returned by Policy.Excluded. They are part of the CLI contract
// (they appear in JSON output and validation issues).
const (
	ReasonSecret    = "secret"     // looks like a credential or private key
	ReasonInternal  = "internal"   // VCS metadata or RepoWiki's own state
	ReasonGenerated = "generated"  // dependency, build or cache output
	ReasonIgnored   = "ignored"    // excluded by an ignore file (.gitignore, .rwikiignore, .repowikiignore, .ignore, .rgignore, etc.)
	ReasonConfig    = "configured" // excluded by the project configuration
	ReasonSymlink   = "symlink"    // goes through a symbolic link (see Root)
)

// DefaultSecretPatterns never leave the machine: no tool reads them, discovery
// skips them and a knowledge entry may not cite them. The list errs on the side
// of excluding; projects can only add to it, never remove from it. Matching
// ignores case, because on case-insensitive file systems (macOS, Windows)
// ".ENV" opens ".env".
var DefaultSecretPatterns = []string{
	".env", ".env.*", "*.env", ".envrc",
	"*.pem", "*.key", "*.p12", "*.pfx", "*.jks", "*.keystore", "*.kdbx", "*.ppk",
	"*.p8", "*.der", "*.crt", "*.cer", "*.keytab", "*.ovpn",
	"id_rsa*", "id_dsa*", "id_ecdsa*", "id_ed25519*",
	".netrc", "_netrc", ".npmrc", ".pypirc", ".git-credentials", ".htpasswd", ".pgpass",
	"credentials", "credentials.json", "credentials.yaml", "credentials.yml",
	"secrets.json", "secrets.yaml", "secrets.yml", "secrets.toml", "*.secrets",
	"**/.codex/auth.json", "**/.omp/agent/auth.json", "**/.claude/.credentials.json", "**/.gemini/oauth_creds.json",
	"*.tfstate", "*.tfstate.*", "*.tfvars",
	".aws/", ".ssh/", ".gnupg/", "**/.docker/config.json", "**/.kube/config", "kubeconfig",
	"service-account*.json", "*-service-account*.json",
}

// secretAllow lists names that match a secret pattern but are conventionally
// templates without real values.
var secretAllow = []string{".env.example", ".env.sample", ".env.template", ".env.dist", "*.example.env"}

// DefaultGeneratedDirs are dependency, build and cache directories. They are
// excluded from discovery and from model reads.
var DefaultGeneratedDirs = []string{
	"node_modules", "bower_components", "vendor", "third_party",
	"dist", "build", "out", "target", "bin", "obj",
	".venv", "venv", "__pycache__", ".pytest_cache", ".mypy_cache", ".ruff_cache", ".tox",
	".next", ".nuxt", ".svelte-kit", ".turbo", ".parcel-cache", ".cache",
	".gradle", ".terraform", ".serverless", "coverage", ".nyc_output",
	"Pods", "DerivedData", ".dart_tool", ".idea", ".vscode",
}

// Policy decides which repository paths RepoWiki may read. It is enforced in
// code on every read, listing and citation, not by prompts.
type Policy struct {
	// Exclude holds additional project patterns (glob / gitignore syntax).
	Exclude []string
	// Include re-admits generated or ignored paths a project wants indexed
	// (for example a committed "vendor/" it owns). It never re-admits secrets
	// or internal paths.
	Include []string
	// IgnoreFiles names optional ignore files enabled in .rwiki/config.yaml
	// (for example .cursorignore, .aiderignore, .dockerignore, or a custom
	// project-relative path).
	IgnoreFiles []string

	// ignore holds the compiled Universal Ignore Policy Engine when loaded for
	// a project directory via LoadIgnore / Root.Open.
	ignore *ignoreEngine
}

// LoadIgnore compiles all auto-discovered and configured ignore files for the
// project root and attaches them to a cloned Policy. The receiver is not
// mutated so callers can share base configs safely.
func (p *Policy) LoadIgnore(opts IgnoreOptions) *Policy {
	cp := &Policy{}
	if p != nil {
		cp.Exclude = append([]string(nil), p.Exclude...)
		cp.Include = append([]string(nil), p.Include...)
		cp.IgnoreFiles = append([]string(nil), p.IgnoreFiles...)
	}
	if len(opts.IgnoreFiles) == 0 && len(cp.IgnoreFiles) > 0 {
		opts.IgnoreFiles = cp.IgnoreFiles
	}
	cp.ignore = buildIgnoreEngine(cp, opts)
	return cp
}

// ActiveIgnoreSources returns the ignore files and config sources active in
// this policy.
func (p *Policy) ActiveIgnoreSources() []string {
	if p == nil || p.ignore == nil {
		return nil
	}
	return append([]string(nil), p.ignore.activeSources...)
}

// RefusedIgnoreSources returns sanitized refusal records for any Git-configured
// ignore source rejected by security hard limits or file-type/size bounds.
func (p *Policy) RefusedIgnoreSources() []RefusedIgnoreSource {
	if p == nil || p.ignore == nil {
		return nil
	}
	return append([]RefusedIgnoreSource(nil), p.ignore.refusedSources...)
}

// Excluded reports whether rel (slash-separated, cleaned) is off limits and why.
// Security hard limits (internal metadata and built-in secrets) are checked
// first, ignoring case, and can NEVER be overridden by any ignore negation or
// include pattern.
func (p *Policy) Excluded(rel string) (bool, string) {
	if rel == "" || rel == "." {
		return false, ""
	}
	lower := strings.ToLower(rel)
	if reason, _, _ := hardLimit(lower); reason != "" {
		return true, reason
	}
	if p != nil && p.ignore != nil {
		excl, rsn, matched, _, _ := p.ignore.evaluate(rel, false, p, false)
		if !excl && matched == nil && len(p.Exclude) > 0 && matchAnyFold(p.Exclude, lower) {
			return true, ReasonConfig
		}
		return excl, rsn
	}
	ex := p.ExplainPath(rel, false)
	return !ex.Allowed, ex.Reason
}

// ExplainPath evaluates rel (already cleaned, slash-separated) and returns the
// full decision, matched rule, and source attribution.
func (p *Policy) ExplainPath(rel string, isDir bool) PathExplanation {
	out := PathExplanation{Path: rel, Allowed: true, IsDir: isDir}
	if p != nil && p.ignore != nil {
		out.ActiveSources = append([]string(nil), p.ignore.activeSources...)
		out.RefusedSources = append([]RefusedIgnoreSource(nil), p.ignore.refusedSources...)
		if p.ignore.inGit && !isDir {
			out.GitTracked = p.ignore.tracked[rel]
		}
	}
	if rel == "" || rel == "." {
		return out
	}

	// Phase 1: Security hard limits (never overridable).
	lower := strings.ToLower(rel)
	if reason, rule, note := hardLimit(lower); reason != "" {
		out.Allowed = false
		out.Reason = reason
		out.HardLimit = true
		out.MatchedRule = rule
		out.Note = note
		return out
	}

	// Phase 2: Layered ignore & config rules.
	if p != nil && p.ignore != nil {
		excl, rsn, matched, parentExcl, note := p.ignore.evaluate(rel, isDir, p, true)
		out.Allowed = !excl
		out.Reason = rsn
		out.MatchedRule = matched
		out.ParentExcluded = parentExcl
		out.Note = note
		// Also honor legacy case-insensitive config exclude (e.g. "SECRET_DIR/*"
		// against "secret_dir/a.txt") if not already excluded or re-included by
		// a higher-priority rule.
		if out.Allowed && matched == nil && matchAnyFold(p.Exclude, lower) {
			out.Allowed = false
			out.Reason = ReasonConfig
			out.MatchedRule = &RuleMatch{
				Tier:    TierConfig.String(),
				Source:  ".rwiki/config.yaml (exclude)",
				Pattern: matchedFoldPattern(p.Exclude, lower),
				BaseDir: ".",
			}
		}
		return out
	}

	// Standalone Policy fallback (without a loaded project directory).
	if p != nil && matchAnyFold(p.Exclude, lower) {
		out.Allowed = false
		out.Reason = ReasonConfig
		out.MatchedRule = &RuleMatch{
			Tier:    TierConfig.String(),
			Source:  ".rwiki/config.yaml (exclude)",
			Pattern: matchedFoldPattern(p.Exclude, lower),
			BaseDir: ".",
		}
		return out
	}
	segs := strings.Split(rel, "/")
	checkSegs := segs
	if !isDir {
		checkSegs = segs[:len(segs)-1]
	}
	for _, s := range checkSegs {
		for _, d := range DefaultGeneratedDirs {
			if s == d {
				if p != nil && MatchAny(p.Include, rel) {
					out.Allowed = true
					out.MatchedRule = &RuleMatch{
						Tier:    TierConfig.String(),
						Source:  ".rwiki/config.yaml (include)",
						Pattern: "include",
						Negated: true,
						BaseDir: ".",
					}
					return out
				}
				out.Allowed = false
				out.Reason = ReasonGenerated
				out.MatchedRule = &RuleMatch{
					Tier:    TierGenerated.String(),
					Source:  "built-in (DefaultGeneratedDirs)",
					Pattern: d + "/",
					DirOnly: true,
					BaseDir: ".",
				}
				return out
			}
		}
	}
	return out
}

// matchAnyFold matches lower (an already lower-cased path) against patterns
// ignoring case.
func matchAnyFold(patterns []string, lower string) bool {
	return matchedFoldPattern(patterns, lower) != ""
}

func matchedFoldPattern(patterns []string, lower string) string {
	for _, p := range patterns {
		if strings.HasPrefix(p, "!") {
			continue
		}
		if g, err := CompileGlob(strings.ToLower(p)); err == nil && g.Match(lower) {
			return p
		}
	}
	return ""
}

// ExcludedDir reports whether a directory should not be descended into.
func (p *Policy) ExcludedDir(rel string) bool {
	lower := strings.ToLower(rel)
	base := path.Base(rel)
	if isInternalSegment(path.Base(lower)) {
		return true
	}
	if MatchAny([]string{".aws/", ".ssh/", ".gnupg/"}, lower) {
		return true
	}
	if p != nil && p.ignore != nil {
		return p.ignore.shouldPruneDir(rel, p)
	}
	if p != nil && matchesDirPattern(p.Exclude, lower) {
		return true
	}
	for _, d := range DefaultGeneratedDirs {
		if base == d {
			return p == nil || !hasIncludeUnder(p.Include, rel)
		}
	}
	return false
}

// matchesDirPattern reports whether an explicit directory pattern (one ending
// in '/') covers dir. File patterns never prune a walk: they are applied to
// each file instead, which keeps pruning conservative.
func matchesDirPattern(patterns []string, lowerDir string) bool {
	for _, p := range patterns {
		if strings.HasPrefix(p, "!") || !strings.HasSuffix(p, "/") {
			continue
		}
		if g, err := CompileGlob(strings.ToLower(p)); err == nil && g.Match(lowerDir) {
			return true
		}
	}
	return false
}

func hasIncludeUnder(include []string, dir string) bool {
	for _, inc := range include {
		inc = strings.TrimPrefix(inc, "!")
		inc = strings.TrimPrefix(inc, "/")
		if inc == dir || strings.HasPrefix(inc, dir+"/") || strings.HasPrefix(inc, "**") {
			return true
		}
	}
	return false
}

// normalizeSecurityPath converts a relative, Unix absolute, Windows drive,
// extended-length, or UNC path into a clean, slash-separated, lowercase
// segment path for Phase 1 hard-limit and secret-pattern matching.
// Stripping platform roots and Windows filename aliases (trailing dots/spaces
// and alternate data streams) ensures "**/" secret patterns and internal
// segment checks match identically across platforms without changing gitignore
// rule matching semantics.
func normalizeSecurityPath(p string) string {
	s := strings.ToLower(strings.ReplaceAll(strings.TrimSpace(p), `\`, "/"))
	if rest, ok := strings.CutPrefix(s, "//?/"); ok {
		s = rest
		if unc, ok := strings.CutPrefix(s, "unc/"); ok {
			s = unc
		}
	} else if rest, ok := strings.CutPrefix(s, "//./"); ok {
		s = rest
	}
	s = strings.TrimLeft(s, "/")
	if len(s) >= 2 && s[0] >= 'a' && s[0] <= 'z' && s[1] == ':' {
		s = strings.TrimLeft(s[2:], "/")
	}
	if s == "" {
		return ""
	}
	cleaned := strings.TrimLeft(path.Clean(s), "/")
	if cleaned == "." || cleaned == "" {
		return ""
	}
	segs := strings.Split(cleaned, "/")
	for i, seg := range segs {
		if idx := strings.IndexByte(seg, ':'); idx >= 0 {
			seg = seg[:idx]
		}
		segs[i] = strings.TrimRight(seg, ". ")
	}
	return strings.Join(segs, "/")
}

// hardLimit applies Phase 1's non-overridable decisions to a project-relative
// or absolute OS path. An empty reason means the path passes.
// It is deliberately independent of every soft rule (ignore tiers, includes,
// tracking) so callers that load repository content before a Policy exists
// (ignore-rule discovery) can enforce exactly the same security boundary.
// Path confinement (Clean) and symlink refusal need the filesystem and stay
// with the caller, but this check must run before any untrusted read.
func hardLimit(raw string) (reason string, rule *RuleMatch, note string) {
	norm := normalizeSecurityPath(raw)
	if norm == "" {
		return "", nil, ""
	}
	for _, s := range strings.Split(norm, "/") {
		if isInternalSegment(s) {
			return ReasonInternal, &RuleMatch{
				Tier:    "hard_limit",
				Source:  "built-in (internal metadata)",
				Pattern: s + "/",
				BaseDir: ".",
			}, "security hard limit: internal VCS and RepoWiki directories cannot be overridden by ignore negation or include rules"
		}
	}
	if secPat := matchedSecretPattern(norm); secPat != "" {
		return ReasonSecret, &RuleMatch{
			Tier:    "hard_limit",
			Source:  "built-in (DefaultSecretPatterns)",
			Pattern: secPat,
			BaseDir: ".",
		}, "security hard limit: secret-like paths cannot be overridden by git tracking, ignore negation, or include rules"
	}
	return "", nil, ""
}

// IsSecretPath reports whether rel matches the built-in secret patterns,
// ignoring case and platform path prefixes.
func IsSecretPath(rel string) bool { return isSecret(rel) }

func isSecret(raw string) bool {
	return matchedSecretPattern(raw) != ""
}

func matchedSecretPattern(raw string) string {
	norm := normalizeSecurityPath(raw)
	if norm == "" {
		return ""
	}
	if MatchAny(secretAllow, norm) {
		return ""
	}
	for _, pat := range DefaultSecretPatterns {
		if g, err := CompileGlob(pat); err == nil && g.Match(norm) {
			return pat
		}
	}
	return ""
}
