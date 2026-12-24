package generate

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/edynasty/RepoWiki/internal/fsx"
	"github.com/edynasty/RepoWiki/internal/knowledge"
	"github.com/edynasty/RepoWiki/internal/plan"
	"github.com/edynasty/RepoWiki/internal/testenv"
)

func workpackEGoFile(lines int) string {
	var b strings.Builder
	b.WriteString("package demo\n")
	for i := 2; i <= lines-1; i++ {
		fmt.Fprintf(&b, "// pad %d\n", i)
	}
	b.WriteString("func Verify() {}\n")
	return b.String()
}

// Workpack E1 (E-02): buildReadHints enforces maxReadHintsBytes as a hard
// ceiling on the total rendered bytes (path + line count + symbols + newline).
func TestWorkpackEReadHintsHardByteBudget(t *testing.T) {
	dir := t.TempDir()
	files := map[string]string{}
	var many []string
	for i := range 20 {
		p := fmt.Sprintf("d%02d/%s.go", i, strings.Repeat("a", 120))
		files[p] = workpackEGoFile(401)
		many = append(many, p)
	}
	testenv.Write(t, dir, files)
	root, err := fsx.Open(dir, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer root.Close()

	hints := buildReadHints(root, many, maxReadLines)
	if len(hints) == 0 {
		t.Fatal("expected non-empty hints within budget")
	}
	total := 0
	for _, h := range hints {
		total += len(h.Format()) + 1
	}
	if total > maxReadHintsBytes {
		t.Fatalf("ReadHints exceeded hard byte ceiling: %d > %d (%d hints)", total, maxReadHintsBytes, len(hints))
	}
	if len(hints) >= len(many) {
		t.Fatalf("expected budget cap to stop before emitting all 20 oversized paths, got %d hints (%d bytes)", len(hints), total)
	}
}

// Workpack E2 (E-02 readability parity & confinement + E-04 path sanitization).
func TestWorkpackEReadabilityParityConfinementAndSanitization(t *testing.T) {
	outside := t.TempDir()
	if err := os.WriteFile(filepath.Join(outside, "secret.go"), []byte(workpackEGoFile(401)), 0o644); err != nil {
		t.Fatal(err)
	}

	huge := workpackEGoFile(30000)
	if int64(len(huge)) <= fsx.DefaultMaxReadBytes || int64(len(huge)) > maxOutlineFileBytes {
		t.Fatalf("fixture size %d outside 256KiB..512KiB", len(huge))
	}

	dir := t.TempDir()
	files := map[string]string{
		"large.go":     workpackEGoFile(401),
		"huge.go":      huge,
		"ignored.go":   workpackEGoFile(401),
		".rwikiignore": "ignored.go\n",
	}
	if runtime.GOOS != "windows" {
		files["odd\nname.go"] = workpackEGoFile(401)
		files["tab\tname.go"] = workpackEGoFile(401)
	}
	testenv.Write(t, dir, files)
	if err := os.Symlink(filepath.Join(outside, "secret.go"), filepath.Join(dir, "escape.go")); err != nil {
		if runtime.GOOS != "windows" {
			t.Skipf("symlinks unavailable: %v", err)
		}
	}
	root, err := fsx.Open(dir, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer root.Close()

	// 1. Readability parity: huge.go (> MaxReadBytes) is refused by read_file and must NOT be outlined.
	args, _ := json.Marshal(map[string]any{"path": "huge.go", "start_line": 1, "end_line": 400})
	if _, rerr := prepareRead(root, args); rerr == nil {
		t.Fatal("expected prepareRead to reject huge.go above MaxReadBytes")
	}
	if got := buildReadHints(root, []string{"huge.go"}, maxReadLines); len(got) != 0 {
		t.Fatalf("unreadable file huge.go must not be given an outline: %#v", got)
	}
	if got := buildUpdateHints(root, "+++ b/huge.go\n@@ -1,2 +1,2 @@\n"); len(got) != 0 {
		t.Fatalf("unreadable file huge.go must not receive update hints: %#v", got)
	}

	// 2. Confinement: excluded, escaping, and out-of-root paths must be omitted even in mixed lists.
	mixed := buildReadHints(root, []string{"large.go", "ignored.go", "../outside.go", filepath.Join(dir, "large.go"), "escape.go"}, maxReadLines)
	if len(mixed) != 1 || mixed[0].Path != "large.go" {
		t.Fatalf("excluded/out-of-root paths must not appear in ReadHints: %#v", mixed)
	}

	// 3. E-04 path sanitization: newlines/tabs in filenames never split prompt lines.
	var oddHints []FileHint
	if runtime.GOOS != "windows" {
		oddHints = buildReadHints(root, []string{"odd\nname.go", "tab\tname.go"}, maxReadLines)
		if len(oddHints) != 2 {
			t.Fatalf("expected 2 hints for sanitized filenames, got %#v", oddHints)
		}
	} else {
		// Windows NTFS forbids control characters (\n, \t) in on-disk filenames:
		// confirm buildReadHints omits them cleanly without error, and exercise
		// FileHint.Format + TaskPrompt sanitization directly with synthetic paths.
		if got := buildReadHints(root, []string{"odd\nname.go", "tab\tname.go"}, maxReadLines); len(got) != 0 {
			t.Fatalf("expected uncreatable Windows control-char paths to be omitted, got %#v", got)
		}
		oddHints = []FileHint{
			{Path: "odd\nname.go", Lines: 401, Symbols: []SymbolSpan{{Name: "Verify", StartLine: 400, EndLine: 401, Exported: true}}},
			{Path: "tab\tname.go", Lines: 401, Symbols: []SymbolSpan{{Name: "Verify", StartLine: 400, EndLine: 401, Exported: true}}},
		}
	}
	for _, h := range oddHints {
		formatted := h.Format()
		if strings.ContainsAny(formatted, "\n\r\t") {
			t.Fatalf("formatted hint contains raw control characters: %q", formatted)
		}
	}
	prompt := TaskPrompt(&Request{
		Task:      plan.Task{ID: "m/x", Kind: knowledge.KindModule, Read: []string{"odd\nname.go"}, Stale: []string{"odd\nname.go"}},
		ReadHints: oddHints,
	})
	if strings.Contains(prompt, "- odd\nname.go") {
		t.Fatalf("raw newline path leaked into TaskPrompt:\n%s", prompt)
	}
	if !strings.Contains(prompt, `- odd\nname.go (401 lines)`) {
		t.Fatalf("expected escaped newline path in TaskPrompt:\n%s", prompt)
	}
	// Fallback Task.Read without ReadHints must also sanitize.
	fallbackPrompt := TaskPrompt(&Request{
		Task: plan.Task{ID: "m/x", Kind: knowledge.KindModule, Read: []string{"odd\nname.go"}},
	})
	if strings.Contains(fallbackPrompt, "- odd\nname.go") || !strings.Contains(fallbackPrompt, `- odd\nname.go`) {
		t.Fatalf("fallback Read first must sanitize path control chars:\n%s", fallbackPrompt)
	}
}

// Workpack E3 (E-01): Git diff parsing handles C-quoted UTF-8 paths, ignores
// -U3 context lines when mapping symbols, distinguishes pure deletions, handles
// pure renames, and skips oversized hints without prematurely stopping.
func TestWorkpackEGitDiffParsingAndUpdateHintBudget(t *testing.T) {
	twoFuncs := "package demo\n\nfunc Alpha() {\n\t_ = 1\n\t_ = 2\n}\n\nfunc Beta() {\n\t_ = 3\n\t_ = 4\n}\n"
	dir := t.TempDir()
	testenv.Write(t, dir, map[string]string{
		"café.go":     workpackEGoFile(401),
		"ctx.go":      twoFuncs,
		"del.go":      twoFuncs,
		"pure_new.go": twoFuncs,
		"long_first/" + strings.Repeat("x", 90) + ".go": "package p\n\nfunc " + strings.Repeat("A", 1100) + "() {}\n",
		"short.go": "package p\n\nfunc Small() {}\n",
	})
	root, err := fsx.Open(dir, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer root.Close()

	// 1. Git C-style octal-quoted UTF-8 path (+++ "b/caf\303\251.go").
	quotedDiff := "diff --git \"a/caf\\303\\251.go\" \"b/caf\\303\\251.go\"\n" +
		"--- \"a/caf\\303\\251.go\"\n" +
		"+++ \"b/caf\\303\\251.go\"\n" +
		"@@ -399,3 +399,3 @@\n" +
		" // pad 399\n" +
		" // pad 400\n" +
		"-func Old() {}\n" +
		"+func Verify() {}\n"
	gotQuoted := strings.Join(buildUpdateHints(root, quotedDiff), "\n")
	if !strings.Contains(gotQuoted, "café.go") || !strings.Contains(gotQuoted, "func Verify (401-401)") {
		t.Fatalf("git-quoted UTF-8 path was not decoded and mapped: %q", gotQuoted)
	}

	// 2. Real unified diff with -U3 context touching Alpha line 6 while only Beta line 9 changed.
	ctxDiff := "diff --git a/ctx.go b/ctx.go\n" +
		"--- a/ctx.go\n" +
		"+++ b/ctx.go\n" +
		"@@ -6,6 +6,6 @@\n" +
		" }\n" +
		" \n" +
		" func Beta() {\n" +
		"-\t_ = 30\n" +
		"+\t_ = 3\n" +
		" \t_ = 4\n" +
		" }\n"
	gotCtx := strings.Join(buildUpdateHints(root, ctxDiff), "\n")
	if !strings.Contains(gotCtx, "func Beta (8-11)") {
		t.Fatalf("expected changed func Beta in update hint: %q", gotCtx)
	}
	if strings.Contains(gotCtx, "func Alpha") {
		t.Fatalf("-U3 context overlap falsely blamed unchanged func Alpha: %q", gotCtx)
	}

	// 3. Pure deletion hunk (real '-' lines with no '+') reports deletion boundary without blaming Alpha.
	delDiff := "diff --git a/del.go b/del.go\n" +
		"--- a/del.go\n" +
		"+++ b/del.go\n" +
		"@@ -6,3 +6,2 @@\n" +
		" }\n" +
		"-// removed comment\n" +
		" \n"
	gotDel := strings.Join(buildUpdateHints(root, delDiff), "\n")
	if !strings.Contains(gotDel, "deletions near lines:") || strings.Contains(gotDel, "func Alpha") {
		t.Fatalf("pure deletion hunk should report deletion boundary, not blame unchanged Alpha: %q", gotDel)
	}
	// Header-only +6,0 deletion hunk likewise must not blame Alpha.
	gotDelHeader := strings.Join(buildUpdateHints(root, "+++ b/del.go\n@@ -7 +6,0 @@\n"), "\n")
	if !strings.Contains(gotDelHeader, "deletions near lines: 6") || strings.Contains(gotDelHeader, "func Alpha") {
		t.Fatalf("header-only count=0 deletion hunk falsely blamed Alpha: %q", gotDelHeader)
	}

	// 4. Pure rename without hunks emits a concise rename hint.
	pureRename := "diff --git a/pure_old.go b/pure_new.go\nsimilarity index 100%\nrename from pure_old.go\nrename to pure_new.go\n"
	gotRename := strings.Join(buildUpdateHints(root, pureRename), "\n")
	if !strings.Contains(gotRename, "pure_new.go") || !strings.Contains(gotRename, "renamed from pure_old.go") {
		t.Fatalf("pure rename without hunks should emit rename hint: %q", gotRename)
	}

	// 5. Oversized first hint skips (continue) instead of breaking, so short.go still fits.
	budgetDiff := fmt.Sprintf("+++ b/long_first/%s.go\n@@ -3 +3 @@\n+func %s() {}\n+++ b/short.go\n@@ -3 +3 @@\n+func Small() {}\n",
		strings.Repeat("x", 90), strings.Repeat("A", 1100))
	gotBudget := strings.Join(buildUpdateHints(root, budgetDiff), "\n")
	if !strings.Contains(gotBudget, "short.go") || !strings.Contains(gotBudget, "func Small") {
		t.Fatalf("oversized earlier hint prematurely blocked shorter later hint: %q", gotBudget)
	}
}
