package fsx

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"
)

func writeFiles(t *testing.T, root string, files map[string]string) {
	t.Helper()
	for rel, content := range files {
		full := filepath.Join(root, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(full, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
}

func TestUniversalIgnoreSyntaxAndNestedRules(t *testing.T) {
	dir := t.TempDir()
	writeFiles(t, dir, map[string]string{
		".gitignore": "" +
			"# comment line\n" +
			"*.log\n" +
			"!important.log\n" +
			"/rootonly.txt\n" +
			"nested/dir/\n" +
			"**/gen/*.go\n" +
			`\#hash.txt` + "\n" +
			`\!bang.txt` + "\n" +
			"trail.txt   \n" +
			"build_only/\n",
		"sub/.gitignore": "" +
			"!sub.log\n" +
			"local.tmp\n",
		"app.log":                "log",
		"important.log":          "keep",
		"rootonly.txt":           "ignored at root",
		"sub/rootonly.txt":       "allowed in sub",
		"sub/sub.log":            "re-included in sub",
		"sub/local.tmp":          "ignored in sub",
		"local.tmp":              "allowed at root",
		"nested/dir/a.go":        "ignored dir",
		"a/b/gen/x.go":           "globstar ignored",
		"#hash.txt":              "escaped hash ignored",
		"!bang.txt":              "escaped bang ignored",
		"trail.txt":              "unescaped trailing spaces stripped",
		"build_only":             "file not dir -> allowed",
		"src/main.go":            "package main\n",
		"sub/other.log":          "ignored by root *.log",
		"nested/dir/keep/sub.go": "ancestor excluded",
	})

	r, err := Open(dir, &Policy{}, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()

	// Verify escaped trailing space preservation directly (Clean trims outer whitespace).
	if rule, ok := parseSingleRule(`space.txt\ `, TierGitignore, ".gitignore", 1, "", "", 0, 0); !ok || !rule.matches("space.txt ", false) || rule.matches("space.txt", false) {
		t.Errorf("escaped trailing space rule = %+v, ok=%v", rule, ok)
	}

	cases := []struct {
		path    string
		allowed bool
		tier    string
	}{
		{"src/main.go", true, ""},
		{"app.log", false, "gitignore"},
		{"important.log", true, "gitignore"},
		{"rootonly.txt", false, "gitignore"},
		{"sub/rootonly.txt", true, ""},
		{"sub/sub.log", true, "gitignore"},
		{"sub/other.log", false, "gitignore"},
		{"sub/local.tmp", false, "gitignore"},
		{"local.tmp", true, ""},
		{"nested/dir/a.go", false, "gitignore"},
		{"nested/dir/keep/sub.go", false, "gitignore"},
		{"a/b/gen/x.go", false, "gitignore"},
		{"#hash.txt", false, "gitignore"},
		{"!bang.txt", false, "gitignore"},
		{"trail.txt", false, "gitignore"},
		{"build_only", true, ""},
	}
	for _, tc := range cases {
		ex := r.Explain(tc.path)
		if ex.Allowed != tc.allowed {
			t.Errorf("Explain(%q): allowed=%v, want %v (reason=%q rule=%+v note=%q)", tc.path, ex.Allowed, tc.allowed, ex.Reason, ex.MatchedRule, ex.Note)
		}
		if tc.tier != "" {
			if ex.MatchedRule == nil || ex.MatchedRule.Tier != tc.tier {
				t.Errorf("Explain(%q): matched tier=%+v, want %q", tc.path, ex.MatchedRule, tc.tier)
			}
		}
	}

	files, err := r.Files(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"src/main.go", "important.log", "sub/rootonly.txt", "sub/sub.log", "local.tmp", "build_only"} {
		if !slices.Contains(files, want) {
			t.Errorf("Files() missing %q (got %v)", want, files)
		}
	}
	for _, forbid := range []string{"app.log", "rootonly.txt", "sub/local.tmp", "nested/dir/a.go", "a/b/gen/x.go", "#hash.txt", "!bang.txt"} {
		if slices.Contains(files, forbid) {
			t.Errorf("Files() unexpectedly included %q", forbid)
		}
	}
}

func TestUniversalIgnorePrecedenceAndOptionalFiles(t *testing.T) {
	dir := t.TempDir()
	globalIgnore := filepath.Join(t.TempDir(), "global-ignore")
	if err := os.WriteFile(globalIgnore, []byte("*.global\n*.override\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	gitCommon := filepath.Join(t.TempDir(), "git-common")
	writeFiles(t, gitCommon, map[string]string{
		"info/exclude": "*.local\n!keep.global\n",
	})
	writeFiles(t, dir, map[string]string{
		".gitignore":       "*.git\n!from-git.override\n",
		".cursorignore":    "*.cursor\n!re-cursor.git\n",
		"custom/my.ign":    "*.custom\n",
		".ignore":          "*.dotign\n!re-dotign.cursor\n",
		".rgignore":        "*.rg\n!re-rg.dotign\n",
		".repowikiignore":  "*.rwold\n!re-rwold.rg\n",
		".rwikiignore":     "*.rwiki\n!re-rwiki.rwold\n",
		"a.global":         "x",
		"keep.global":      "x",
		"a.local":          "x",
		"a.git":            "x",
		"re-cursor.git":    "x",
		"a.cursor":         "x",
		"re-dotign.cursor": "x",
		"a.custom":         "x",
		"a.dotign":         "x",
		"re-rg.dotign":     "x",
		"a.rg":             "x",
		"re-rwold.rg":      "x",
		"a.rwold":          "x",
		"re-rwiki.rwold":   "x",
		"a.rwiki":          "x",
		"cfg-excl.txt":     "x",
		"cfg-inc.rwiki":    "x",
	})

	pol := (&Policy{
		Exclude:     []string{"cfg-excl.txt"},
		Include:     []string{"cfg-inc.rwiki"},
		IgnoreFiles: []string{".cursorignore", "custom/my.ign"},
	}).LoadIgnore(IgnoreOptions{
		ProjectRoot:     dir,
		GitCommonDir:    gitCommon,
		GitGlobalIgnore: globalIgnore,
	})
	r, err := Open(dir, pol, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()

	checks := []struct {
		path    string
		allowed bool
		tier    string
	}{
		{"a.global", false, "git_global"},
		{"keep.global", true, "git_local"},
		{"a.local", false, "git_local"},
		{"a.git", false, "gitignore"},
		{"re-cursor.git", true, "ignore_file"},
		{"a.cursor", false, "ignore_file"},
		{"re-dotign.cursor", true, "dot_ignore"},
		{"a.custom", false, "ignore_file"},
		{"a.dotign", false, "dot_ignore"},
		{"re-rg.dotign", true, "rgignore"},
		{"a.rg", false, "rgignore"},
		{"re-rwold.rg", true, "repowikiignore"},
		{"a.rwold", false, "repowikiignore"},
		{"re-rwiki.rwold", true, "rwikiignore"},
		{"a.rwiki", false, "rwikiignore"},
		{"cfg-excl.txt", false, "configured"},
		{"cfg-inc.rwiki", true, "configured"},
	}
	for _, tc := range checks {
		ex := r.Explain(tc.path)
		if ex.Allowed != tc.allowed {
			t.Errorf("Explain(%q): allowed=%v want %v (rule=%+v)", tc.path, ex.Allowed, tc.allowed, ex.MatchedRule)
		}
		if ex.MatchedRule == nil || ex.MatchedRule.Tier != tc.tier {
			t.Errorf("Explain(%q): tier=%+v want %q", tc.path, ex.MatchedRule, tc.tier)
		}
	}
}

func TestGitTrackedVsKnowledgeExclusionAndSecurityHardLimits(t *testing.T) {
	dir := t.TempDir()
	writeFiles(t, dir, map[string]string{
		".gitignore":               "*.gen\n.env\n",
		".repowikiignore":          "tracked-but-excluded.gen\n!.env\n!.rwiki/config.yaml\n",
		".rwikiignore":             "!.env\n!id_rsa\n",
		"tracked-ok.gen":           "tracked and only gitignored -> allowed",
		"untracked.gen":            "untracked and gitignored -> excluded",
		"tracked-but-excluded.gen": "tracked but in .repowikiignore -> excluded",
		".env":                     "SECRET=1",
		"id_rsa":                   "PRIVATE KEY",
	})
	pol := (&Policy{
		Include: []string{".env", "id_rsa", ".git/config", ".rwiki/config.yaml"},
	}).LoadIgnore(IgnoreOptions{
		ProjectRoot:  dir,
		GitTop:       dir,
		TrackedFiles: []string{"tracked-ok.gen", "tracked-but-excluded.gen", ".env", "id_rsa"},
	})
	r, err := Open(dir, pol, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()

	// Tracked file matching .gitignore stays readable (Git tracking semantics), with explanatory note.
	if ex := r.Explain("tracked-ok.gen"); !ex.Allowed || !ex.GitTracked || ex.Note == "" {
		t.Errorf("tracked-ok.gen explain = %+v, want allowed+gitTracked+note", ex)
	}
	// Untracked file matching .gitignore is excluded.
	if ex := r.Explain("untracked.gen"); ex.Allowed || ex.Reason != ReasonIgnored {
		t.Errorf("untracked.gen explain = %+v, want excluded/ignored", ex)
	}
	// Tracked file matching .repowikiignore is STILL excluded (RepoWiki knowledge exclusion semantics).
	if ex := r.Explain("tracked-but-excluded.gen"); ex.Allowed || ex.Reason != ReasonIgnored || !ex.GitTracked {
		t.Errorf("tracked-but-excluded.gen explain = %+v, want excluded/ignored/gitTracked", ex)
	}
	// Security hard limits CANNOT be overridden by tracking, ! negation, or config include.
	for _, secretPath := range []string{".env", ".ENV", "id_rsa"} {
		if ex := r.Explain(secretPath); ex.Allowed || !ex.HardLimit || ex.Reason != ReasonSecret {
			t.Errorf("%q explain = %+v, want hardLimit/secret", secretPath, ex)
		}
	}
	for _, intPath := range []string{".git/config", ".rwiki/config.yaml", ".repowiki/config.yaml"} {
		if ex := r.Explain(intPath); ex.Allowed || !ex.HardLimit || ex.Reason != ReasonInternal {
			t.Errorf("%q explain = %+v, want hardLimit/internal", intPath, ex)
		}
	}
}

func TestMonorepoParentIgnoreInheritance(t *testing.T) {
	mono := t.TempDir()
	proj := filepath.Join(mono, "services", "api")
	writeFiles(t, mono, map[string]string{
		".gitignore":                    "*.parent-ignored\nservices/api/targeted.txt\n",
		"services/.repowikiignore":      "api/svc-ignored.txt\n",
		"services/api/keep.go":          "package api\n",
		"services/api/a.parent-ignored": "x",
		"services/api/targeted.txt":     "x",
		"services/api/svc-ignored.txt":  "x",
	})
	pol := (&Policy{}).LoadIgnore(IgnoreOptions{
		ProjectRoot: proj,
		GitTop:      mono,
	})
	r, err := Open(proj, pol, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()

	if ex := r.Explain("keep.go"); !ex.Allowed {
		t.Errorf("keep.go = %+v, want allowed", ex)
	}
	for _, p := range []string{"a.parent-ignored", "targeted.txt", "svc-ignored.txt"} {
		if ex := r.Explain(p); ex.Allowed {
			t.Errorf("%q = %+v, want excluded via parent monorepo ignore", p, ex)
		}
	}
}

// RC-02 defensive contract: project-controlled rule files (explicit
// ignore_files entries, discovered nested files, and inherited Monorepo
// ancestor files) are repository content and must pass the Phase 1 hard
// limits before any read, so hard-limited content can never be parsed into
// policy attribution or prompt diagnostics.
func TestIgnoreFileLoadingEnforcesHardLimits(t *testing.T) {
	dir := t.TempDir()
	const deniedRule = "rc02-denied-rule"
	writeFiles(t, dir, map[string]string{
		".env":                 deniedRule + "\n",
		"credentials":          deniedRule + "\n",
		".git/info/exclude":    deniedRule + "\n",
		".rwiki/local":         deniedRule + "\n",
		".ssh/id_ed25519":      deniedRule + "\n",
		".codex/auth.json":     deniedRule + "\n",
		".omp/agent/auth.json": deniedRule + "\n",
		"src/main.go":          "package main\n",
	})

	pol := (&Policy{
		Include:     []string{"**"},
		IgnoreFiles: []string{".env", "credentials", ".git/info/exclude", ".rwiki/local", ".ssh/id_ed25519", ".codex/auth.json", ".omp/agent/auth.json", "../outside.rules", filepath.Join(dir, ".env"), `C:\outside.rules`},
	}).LoadIgnore(IgnoreOptions{ProjectRoot: dir})
	r, err := Open(dir, pol, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()

	if srcs := pol.ActiveIgnoreSources(); !slices.Equal(srcs, []string{".rwiki/config.yaml"}) {
		t.Fatalf("hard-limited ignore files became active sources: %v", srcs)
	}
	if ex := r.Explain(deniedRule); !ex.Allowed || ex.MatchedRule != nil && strings.Contains(ex.MatchedRule.Pattern, deniedRule) {
		t.Fatalf("a rule from a hard-limited ignore file was applied: %+v", ex)
	}
	if sum := pol.PromptSummary(); strings.Contains(sum, deniedRule) {
		t.Errorf("denied rule text leaked into prompt summary: %q", sum)
	}

	// Positive invariant: an ordinary project-controlled ignore file still loads.
	writeFiles(t, dir, map[string]string{"sub/.gitignore": "nested-ignored.txt\n"})
	pol2 := (&Policy{}).LoadIgnore(IgnoreOptions{ProjectRoot: dir})
	if srcs := pol2.ActiveIgnoreSources(); !slices.Contains(srcs, "sub/.gitignore") {
		t.Fatalf("ordinary nested .gitignore was not loaded: %v", srcs)
	}
	if excluded, reason := pol2.Excluded("sub/nested-ignored.txt"); !excluded {
		t.Errorf("ordinary nested .gitignore rule did not apply (reason %q)", reason)
	}
}

// RC-02 defensive contract for inherited Monorepo ancestor rule files: they
// are project-controlled, so an ancestor link or credential-named rule file
// must never be read, while a regular ancestor rule file still applies.
func TestIgnoreFileLoadingRejectsAncestorLinksAndCredentialNames(t *testing.T) {
	const deniedRule = "rc02-denied-ancestor-rule"
	mono := t.TempDir()
	proj := filepath.Join(mono, "services", "api")
	outside := t.TempDir()
	writeFiles(t, outside, map[string]string{"rules.ignore": deniedRule + "\n"})
	writeFiles(t, mono, map[string]string{
		"services/.repowikiignore": "regular-ancestor-ignored\n",
		"services/.env":            deniedRule + "\n",
		"services/api/.env":        deniedRule + "\n",
		"services/api/keep.go":     "package api\n",
	})
	if runtime.GOOS != "windows" {
		if err := os.Symlink(filepath.Join(outside, "rules.ignore"), filepath.Join(mono, ".gitignore")); err != nil {
			t.Fatal(err)
		}
	}

	pol := (&Policy{IgnoreFiles: []string{".env"}}).LoadIgnore(IgnoreOptions{ProjectRoot: proj, GitTop: mono})
	r, err := Open(proj, pol, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()

	if ex := r.Explain("regular-ancestor-ignored"); ex.Allowed || ex.MatchedRule == nil || ex.MatchedRule.Tier != "repowikiignore" {
		t.Fatalf("regular ancestor .repowikiignore did not apply: %+v", ex)
	}
	if ex := r.Explain("otherwise-allowed.txt"); !ex.Allowed {
		t.Fatalf("a rule from a rejected ancestor ignore file was applied: %+v", ex)
	} else if rendered := fmt.Sprintf("%+v", ex); strings.Contains(rendered, deniedRule) {
		t.Errorf("denied rule text leaked into attribution: %s", rendered)
	}
	for _, src := range pol.ActiveIgnoreSources() {
		if strings.HasSuffix(src, ".env") || strings.HasSuffix(src, ".gitignore") {
			t.Errorf("rejected ancestor/project ignore file became an active source: %q", src)
		}
	}
}

// RC-02 defensive contract for Git-designated ignore files: Git configuration
// chooses those paths (fixed Git metadata or the user's core.excludesFile),
// so they stay trusted, but reads remain regular, bounded, identity-checked,
// and a resolved credential-like target is refused.
func TestIgnoreRuleFileReadsAreBoundedAndGitDesignatedTrusted(t *testing.T) {
	dir := t.TempDir()
	big := strings.Repeat("x", maxIgnoreRuleFileBytes+1)
	if err := os.WriteFile(filepath.Join(dir, ".cursorignore"), []byte(big), 0o644); err != nil {
		t.Fatal(err)
	}
	writeFiles(t, dir, map[string]string{"real.txt": "x"})

	pol := (&Policy{IgnoreFiles: []string{".cursorignore"}}).LoadIgnore(IgnoreOptions{ProjectRoot: dir})
	if srcs := pol.ActiveIgnoreSources(); len(srcs) != 0 {
		t.Fatalf("oversized project ignore file became an active source: %v", srcs)
	}

	// Git-designated files (outside the project, or inside the Git directory)
	// remain trusted and their rules apply. The fixed metadata file lives
	// inside a ".git" directory, which proves it gets the internal-metadata
	// exception an arbitrary core.excludesFile does not get.
	global := filepath.Join(t.TempDir(), "git-ignore")
	if err := os.WriteFile(global, []byte("trusted.global-rule\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	gitCommon := filepath.Join(t.TempDir(), ".git")
	writeFiles(t, gitCommon, map[string]string{"info/exclude": "trusted.local-rule\n"})
	trusted := (&Policy{}).LoadIgnore(IgnoreOptions{ProjectRoot: dir, GitCommonDir: gitCommon, GitGlobalIgnore: global})
	for _, rule := range []string{"trusted.global-rule", "trusted.local-rule"} {
		if excluded, reason := trusted.Excluded(rule); !excluded {
			t.Errorf("Git-designated rule %q did not apply (reason %q)", rule, reason)
		}
	}
	for _, src := range trusted.ActiveIgnoreSources() {
		if src != global && src != ".git/info/exclude" {
			t.Errorf("unexpected active Git-designated source %q", src)
		}
	}

	// The same fixed file designated as an arbitrary core.excludesFile does
	// not receive the fixed-metadata exception.
	refusedInGit := (&Policy{}).LoadIgnore(IgnoreOptions{ProjectRoot: dir, GitGlobalIgnore: filepath.Join(gitCommon, "info", "exclude")})
	if srcs := refusedInGit.ActiveIgnoreSources(); len(srcs) != 0 {
		t.Fatalf("internal-metadata core.excludesFile became an active source: %v", srcs)
	}

	// An oversized Git-designated file is refused, not loaded unbounded.
	bigGlobal := filepath.Join(t.TempDir(), "big-ignore")
	if err := os.WriteFile(bigGlobal, []byte(big), 0o644); err != nil {
		t.Fatal(err)
	}
	bounded := (&Policy{}).LoadIgnore(IgnoreOptions{ProjectRoot: dir, GitGlobalIgnore: bigGlobal})
	if srcs := bounded.ActiveIgnoreSources(); len(srcs) != 0 {
		t.Fatalf("oversized Git-designated ignore file became an active source: %v", srcs)
	}

	// A credential-named designated path is refused so no rule text from it
	// can reach attribution.
	cred := filepath.Join(t.TempDir(), "credentials")
	if err := os.WriteFile(cred, []byte("credential-sentinel\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	refused := (&Policy{}).LoadIgnore(IgnoreOptions{ProjectRoot: dir, GitGlobalIgnore: cred})
	if srcs := refused.ActiveIgnoreSources(); len(srcs) != 0 {
		t.Fatalf("credential-named Git-designated file became an active source: %v", srcs)
	}
	if excluded, _ := refused.Excluded("credential-sentinel"); excluded {
		t.Errorf("credential-named Git-designated file content was applied as a rule")
	}

	// A symlinked core.excludesFile is allowed as Git allows it, but the
	// resolved target decides: a normal target applies, a credential-like
	// target is refused.
	if runtime.GOOS != "windows" {
		target := filepath.Join(t.TempDir(), "resolved-ignore")
		if err := os.WriteFile(target, []byte("trusted.symlink-rule\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		link := filepath.Join(t.TempDir(), "git-ignore-link")
		if err := os.Symlink(target, link); err != nil {
			t.Fatal(err)
		}
		symPol := (&Policy{}).LoadIgnore(IgnoreOptions{ProjectRoot: dir, GitGlobalIgnore: link})
		if excluded, reason := symPol.Excluded("trusted.symlink-rule"); !excluded {
			t.Errorf("symlinked core.excludesFile rule did not apply (reason %q)", reason)
		}

		credTarget := filepath.Join(t.TempDir(), "credentials")
		if err := os.WriteFile(credTarget, []byte("credential-symlink-sentinel\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		credLink := filepath.Join(t.TempDir(), "git-ignore-cred-link")
		if err := os.Symlink(credTarget, credLink); err != nil {
			t.Fatal(err)
		}
		credPol := (&Policy{}).LoadIgnore(IgnoreOptions{ProjectRoot: dir, GitGlobalIgnore: credLink})
		if srcs := credPol.ActiveIgnoreSources(); len(srcs) != 0 {
			t.Fatalf("credential-target symlinked core.excludesFile became an active source: %v", srcs)
		}
		if excluded, _ := credPol.Excluded("credential-symlink-sentinel"); excluded {
			t.Errorf("credential-target symlinked core.excludesFile content was applied as a rule")
		}
	}
}

// NEW-01 / RC-02 regression: Git-designated ignore loaders receive absolute
// OS paths (Unix leading "/", Windows drive/UNC/extended-length paths, or
// symlinks whose raw OR resolved path names a restricted target). All 6 "**/"
// credential patterns must be enforced on both core.excludesFile and
// <git-common-dir>/info/exclude without breaking ordinary git ignore files.
func TestGitDesignatedIgnoreEnforcesMultiSegmentSecretPaths(t *testing.T) {
	const sentinel = "rc02-multi-segment-secret-sentinel"
	proj := t.TempDir()
	writeFiles(t, proj, map[string]string{
		"src/app.go": "package app\n",
		sentinel:     "allowed file\n",
	})

	secretRelPaths := []string{
		".codex/auth.json",
		".omp/agent/auth.json",
		".claude/.credentials.json",
		".gemini/oauth_creds.json",
		".docker/config.json",
		".kube/config",
	}

	for _, rel := range secretRelPaths {
		t.Run("core.excludesFile/"+rel, func(t *testing.T) {
			home := t.TempDir()
			full := filepath.Join(home, filepath.FromSlash(rel))
			if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(full, []byte(sentinel+"\n"), 0o600); err != nil {
				t.Fatal(err)
			}
			pol := (&Policy{}).LoadIgnore(IgnoreOptions{
				ProjectRoot:     proj,
				GitGlobalIgnore: full,
			})
			if srcs := pol.ActiveIgnoreSources(); len(srcs) != 0 {
				t.Fatalf("restricted core.excludesFile %s became active source: %v", rel, srcs)
			}
			if ex := pol.ExplainPath(sentinel, false); !ex.Allowed || (ex.MatchedRule != nil && strings.Contains(ex.MatchedRule.Pattern, sentinel)) {
				t.Fatalf("restricted core.excludesFile %s leaked into rule matching: %+v", rel, ex)
			}
			if sum := pol.PromptSummary(); strings.Contains(sum, sentinel) || strings.Contains(sum, filepath.Base(rel)) {
				t.Fatalf("restricted core.excludesFile %s leaked into PromptSummary: %q", rel, sum)
			}
		})

		if runtime.GOOS != "windows" {
			t.Run("info_exclude_symlink/"+rel, func(t *testing.T) {
				home := t.TempDir()
				full := filepath.Join(home, filepath.FromSlash(rel))
				if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(full, []byte(sentinel+"\n"), 0o600); err != nil {
					t.Fatal(err)
				}
				gitCommon := filepath.Join(t.TempDir(), ".git")
				if err := os.MkdirAll(filepath.Join(gitCommon, "info"), 0o755); err != nil {
					t.Fatal(err)
				}
				if err := os.Symlink(full, filepath.Join(gitCommon, "info", "exclude")); err != nil {
					t.Skipf("symlinks unavailable: %v", err)
				}
				pol := (&Policy{}).LoadIgnore(IgnoreOptions{
					ProjectRoot:  proj,
					GitCommonDir: gitCommon,
				})
				if srcs := pol.ActiveIgnoreSources(); len(srcs) != 0 {
					t.Fatalf("symlinked info/exclude -> %s became active source: %v", rel, srcs)
				}
				if ex := pol.ExplainPath(sentinel, false); !ex.Allowed {
					t.Fatalf("symlinked info/exclude -> %s applied rule: %+v", rel, ex)
				}
			})
		}
	}

	if runtime.GOOS != "windows" {
		t.Run("secret-named symlink pointing to innocent target refused", func(t *testing.T) {
			home := t.TempDir()
			innocent := filepath.Join(home, "plain.txt")
			if err := os.WriteFile(innocent, []byte(sentinel+"\n"), 0o600); err != nil {
				t.Fatal(err)
			}
			secretLink := filepath.Join(home, ".codex", "auth.json")
			if err := os.MkdirAll(filepath.Dir(secretLink), 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.Symlink(innocent, secretLink); err != nil {
				t.Skipf("symlinks unavailable: %v", err)
			}
			pol := (&Policy{}).LoadIgnore(IgnoreOptions{
				ProjectRoot:     proj,
				GitGlobalIgnore: secretLink,
			})
			if srcs := pol.ActiveIgnoreSources(); len(srcs) != 0 {
				t.Fatalf("secret-named symlink became active source: %v", srcs)
			}
			if ex := pol.ExplainPath(sentinel, false); !ex.Allowed {
				t.Fatalf("secret-named symlink rule applied: %+v", ex)
			}
		})

		t.Run("info_exclude symlink to internal git/rwiki file refused", func(t *testing.T) {
			other := t.TempDir()
			writeFiles(t, other, map[string]string{
				".rwiki/local": sentinel + "\n",
				".git/config":  sentinel + "\n",
			})
			for _, rel := range []string{".rwiki/local", ".git/config"} {
				gitCommon := filepath.Join(t.TempDir(), ".git")
				if err := os.MkdirAll(filepath.Join(gitCommon, "info"), 0o755); err != nil {
					t.Fatal(err)
				}
				if err := os.Symlink(filepath.Join(other, filepath.FromSlash(rel)), filepath.Join(gitCommon, "info", "exclude")); err != nil {
					t.Skipf("symlinks unavailable: %v", err)
				}
				pol := (&Policy{}).LoadIgnore(IgnoreOptions{
					ProjectRoot:  proj,
					GitCommonDir: gitCommon,
				})
				if srcs := pol.ActiveIgnoreSources(); len(srcs) != 0 {
					t.Fatalf("info/exclude symlink to %s became active source: %v", rel, srcs)
				}
			}
		})
	}
}

func TestSecurityPathNormalizationCrossPlatform(t *testing.T) {
	mustDenySecret := []string{
		"/Users/alice/.codex/auth.json",
		"/.codex/auth.json",
		"/home/bob/.omp/agent/auth.json",
		"/home/bob/.claude/.credentials.json",
		"/home/bob/.gemini/oauth_creds.json",
		"/root/.docker/config.json",
		"/Users/alice/.kube/config",
		`C:\Users\alice\.codex\auth.json`,
		`c:/Users/alice/.omp/agent/auth.json`,
		`C:\.kube\config`,
		`\\?\C:\Users\alice\.claude\.credentials.json`,
		`\\server\share\.docker\config.json`,
		`//server/share/.gemini/oauth_creds.json`,
		`\\?\UNC\server\share\.codex\auth.json`,
		`C:\Users\alice\.env.`,
		`C:\Users\alice\.env `,
		`C:\Users\alice\.codex\auth.json:stream`,
		`/Users/alice/dir/../.codex/auth.json`,
		`/Users/alice/.SSH/id_ed25519`,
	}
	for _, p := range mustDenySecret {
		if reason, _, _ := hardLimit(p); reason != ReasonSecret {
			t.Errorf("hardLimit(%q) reason = %q, want %q", p, reason, ReasonSecret)
		}
		if !IsSecretPath(p) {
			t.Errorf("IsSecretPath(%q) = false, want true", p)
		}
	}

	mustDenyInternal := []string{
		"/Users/alice/repo/.git/config",
		`C:\Users\alice\repo\.GIT\info\exclude`,
		`\\server\share\repo\.rwiki\config.yaml`,
		`\\?\C:\repo\.repowiki\knowledge\a.md`,
		`C:\repo\.git.\config`,
	}
	for _, p := range mustDenyInternal {
		if reason, _, _ := hardLimit(p); reason != ReasonInternal {
			t.Errorf("hardLimit(%q) reason = %q, want %q", p, reason, ReasonInternal)
		}
	}

	mustAllow := []string{
		"/Users/alice/.config/git/ignore",
		`C:\Users\alice\.config\git\ignore`,
		`\\server\share\team\global.ignore`,
		`\\?\C:\Users\alice\dotfiles\gitignore_global`,
		"src/main.go",
		".env.example",
		"/Users/alice/repo/.env.example",
	}
	for _, p := range mustAllow {
		if reason, _, _ := hardLimit(p); reason != "" {
			t.Errorf("hardLimit(%q) reason = %q, want allowed", p, reason)
		}
	}
}

func BenchmarkIgnoreEngineExplain(b *testing.B) {
	dir := b.TempDir()
	var buf []byte
	for i := 0; i < 100; i++ {
		buf = append(buf, []byte("*.tmp\n**/generated/*.go\n!important.tmp\nbuild/\n")...)
	}
	if err := os.WriteFile(filepath.Join(dir, ".gitignore"), buf, 0o644); err != nil {
		b.Fatal(err)
	}
	r, err := Open(dir, &Policy{}, nil)
	if err != nil {
		b.Fatal(err)
	}
	defer r.Close()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = r.Explain("internal/pkg/service/handler.go")
	}
}
