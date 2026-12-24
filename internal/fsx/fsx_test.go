package fsx

import (
	"context"
	"errors"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"strings"
	"testing"
)

func TestClean(t *testing.T) {
	cases := []struct {
		in, want string
		ok       bool
	}{
		{"", ".", true},
		{".", ".", true},
		{"./", ".", true},
		{"  a/b  ", "a/b", true},
		{"a//b", "a/b", true},
		{"./a/b", "a/b", true},
		{"a/../b", "b", true},
		{"a/", "a", true},
		{"...", "...", !windowsNames},
		{"C:x", "", false},
		{"a\\b", "", false},
		{"/abs/path", "", false},
		{"//root", "", false},
		{"../escape", "", false},
		{"a/../../b", "", false},
		{"..", "", false},
		{"a\x00b", "", false},
		{"C:\\Users\\me", "", false},
	}
	for _, c := range cases {
		got, err := Clean(c.in)
		if c.ok {
			if err != nil {
				t.Errorf("Clean(%q) error = %v, want %q", c.in, err, c.want)
				continue
			}
			if got != c.want {
				t.Errorf("Clean(%q) = %q, want %q", c.in, got, c.want)
			}
			if again, err := Clean(got); err != nil || again != got {
				t.Errorf("Clean is not idempotent for %q: (%q, %v)", got, again, err)
			}
			continue
		}
		if !errors.Is(err, ErrOutside) {
			t.Errorf("Clean(%q) error = %v, want ErrOutside", c.in, err)
		}
	}
}

func TestCleanWindowsAliases(t *testing.T) {
	old := windowsNames
	windowsNames = true
	t.Cleanup(func() { windowsNames = old })
	for _, p := range []string{"...", "a.txt:stream", ".env.", "dir /x", "dir./x", "GIT~1/config", "PROGRA~2/x"} {
		if _, err := Clean(p); !errors.Is(err, ErrOutside) {
			t.Errorf("Clean(%q) on Windows = %v, want ErrOutside", p, err)
		}
	}
	for _, p := range []string{"a/b.txt", "a~b/c", "x~/y", ".env.example"} {
		if _, err := Clean(p); err != nil {
			t.Errorf("Clean(%q) on Windows: %v", p, err)
		}
	}
}

func FuzzClean(f *testing.F) {
	for _, s := range []string{"", ".", "a/b", "../x", "a\\b", "/x", "C:/x", "a/../b", "x\x00y", "a//b"} {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, rel string) {
		got, err := Clean(rel)
		if err == nil {
			if got != "." && (strings.HasPrefix(got, "/") || strings.Contains(got, "\\") || strings.ContainsRune(got, 0)) {
				t.Fatalf("Clean(%q) = %q, which is not a safe relative path", rel, got)
			}
			for _, seg := range strings.Split(got, "/") {
				if seg == ".." {
					t.Fatalf("Clean(%q) = %q, which contains a parent segment", rel, got)
				}
			}
			if again, err2 := Clean(got); err2 != nil || again != got {
				t.Fatalf("Clean(%q) = %q, not idempotent: (%q, %v)", rel, got, again, err2)
			}
		}
	})
}

func TestHashBytesNormalizesLineEndings(t *testing.T) {
	lflf := []byte("line1\nline2\n")
	crlf := []byte("line1\r\nline2\r\n")
	if HashBytes(lflf) != HashBytes(crlf) {
		t.Errorf("CRLF and LF content hash differently: %s vs %s", HashBytes(lflf), HashBytes(crlf))
	}
	if HashBytes(lflf) == HashBytes([]byte("line1\nline2")) {
		t.Error("a trailing newline must change the hash")
	}
	if HashBytes([]byte("a")) == HashBytes([]byte("b")) {
		t.Error("different content hashed equally")
	}
	if h := HashBytes(nil); len(h) != 16 {
		t.Errorf("hash length = %d, want 16 hex digits", len(h))
	}
	if Normalize(crlf)[2] == '\r' {
		t.Error("Normalize left a CR in place")
	}
	if got := Normalize([]byte("plain")); string(got) != "plain" {
		t.Errorf("Normalize changed content: %q", got)
	}
}

func TestIsText(t *testing.T) {
	cases := []struct {
		name string
		data []byte
		want bool
	}{
		{"ascii", []byte("hello\nworld\n"), true},
		{"utf8", []byte("héllo 世界\n"), true},
		{"nul-early", []byte("a\x00b"), false},
		{"invalid-utf8", []byte{0xff, 0xfe, 0xfd}, false},
		{"empty", nil, true},
		{"nul-late", append(make([]byte, 9000), 0), false},
	}
	for _, c := range cases {
		if got := IsText(c.data); got != c.want {
			t.Errorf("IsText(%s) = %v, want %v", c.name, got, c.want)
		}
	}
}

func TestGlobSyntax(t *testing.T) {
	cases := []struct {
		pattern string
		path    string
		want    bool
	}{
		// '*' does not cross '/', a pattern without '/' matches at any depth.
		{"*.pem", "server.pem", true},
		{"*.pem", "keys/server.pem", true},
		{"*.pem", "server.pem.bak", false},
		{"a/*.go", "a/x.go", true},
		{"a/*.go", "a/b/x.go", false},
		{"a/*.go", "b/a/x.go", false},

		// '**' spans whole segments, including none.
		{"**/*.go", "x.go", true},
		{"**/*.go", "a/b/x.go", true},
		{"a/**/b.go", "a/b.go", true},
		{"a/**/b.go", "a/x/y/b.go", true},
		{"a/**", "a", true},
		{"a/**", "a/x/y", true},
		{"**", "anything/at/all", true},

		// '?' is one character, never '/'.
		{"a?.txt", "ab.txt", true},
		{"a?.txt", "a.txt", false},
		{"a?b", "a/b", false},

		// Character classes, including negation.
		{"file[0-9].txt", "file7.txt", true},
		{"file[0-9].txt", "filex.txt", false},
		{"file[!0-9].txt", "filex.txt", true},
		{"file[!0-9].txt", "file7.txt", false},

		// Alternatives.
		{"*.{go,ts}", "main.go", true},
		{"*.{go,ts}", "main.ts", true},
		{"*.{go,ts}", "main.rs", false},
		{"a/{b,c}/x", "a/c/x", true},
		{"a/{b,c}/x", "a/d/x", false},

		// A pattern ending in '/' covers the directory and everything below.
		{"vendor/", "vendor", true},
		{"vendor/", "vendor/lib.go", true},
		{"vendor/", "a/vendor/lib.go", true},
		{"vendor/", "vendors/lib.go", false},

		// A leading '/' anchors at the root.
		{"/x", "x", true},
		{"/x", "a/x", false},
		{"/internal/", "internal/x.go", true},
		{"/internal/", "src/internal/x.go", false},

		// Regexp metacharacters in patterns are literal.
		{"a+b(c)", "a+b(c)", true},
		{"a+b(c)", "aab(c)", false},
		{"x.y", "xzy", false},
	}
	for _, c := range cases {
		g, err := CompileGlob(c.pattern)
		if err != nil {
			t.Errorf("CompileGlob(%q) error: %v", c.pattern, err)
			continue
		}
		if got := g.Match(c.path); got != c.want {
			t.Errorf("glob %q matches %q = %v, want %v", c.pattern, c.path, got, c.want)
		}
	}
}

func TestGlobErrors(t *testing.T) {
	for _, p := range []string{"", "   ", "/", "a\\b", "[abc", "a{b", "a}b", "a{b{c,d},e}"} {
		if _, err := CompileGlob(p); err == nil {
			t.Errorf("CompileGlob(%q) succeeded, want an error", p)
		}
	}
	if _, err := CompileGlob("a\\b"); err == nil {
		t.Error("backslash separator accepted")
	}
	if MatchAny([]string{"[bad", "*.go"}, "main.go") != true {
		t.Error("MatchAny ignored a valid pattern after an invalid one")
	}
	if MatchAny([]string{"[bad"}, "main.go") {
		t.Error("an invalid pattern matched")
	}
	if got := MustGlob("{a,b}/c"); !got.Match("a/c") || got.String() != "{a,b}/c" {
		t.Errorf("MustGlob/Match/String misbehaved: %v %q", got.Match("a/c"), got.String())
	}
	func() {
		defer func() {
			if recover() == nil {
				t.Error("MustGlob did not panic on an invalid pattern")
			}
		}()
		MustGlob("[oops")
	}()
}

func FuzzCompileGlob(f *testing.F) {
	for _, s := range []string{"*.go", "**/*.ts", "a/{b,c}/[0-9]?", "vendor/", "/x", "[!a]", "{a,b", "", "a\\b"} {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, pattern string) {
		g, err := CompileGlob(pattern)
		if err != nil {
			return
		}
		// Matching must never panic or take pathological time on these short
		// inputs.
		for _, p := range []string{"x", "a/b/c.go", "", "/", "../x", strings.Repeat("a/", 8) + "b"} {
			_ = g.Match(p)
		}
	})
}

func TestPolicyExcluded(t *testing.T) {
	p := &Policy{
		Exclude: []string{"docs/", "*.generated.go", "/rootonly.go"},
		Include: []string{"vendor/lib/**"},
	}
	cases := []struct {
		path   string
		excl   bool
		reason string
	}{
		{"", false, ""},
		{".", false, ""},
		{"README.md", false, ""},
		{".gitignore", false, ""},
		{".github/workflows/ci.yml", false, ""},
		{"a/.git/config", true, ReasonInternal},
		{".svn/entries", true, ReasonInternal},
		{".rwiki/knowledge/x.md", true, ReasonInternal},
		{"services/api/.rwiki/knowledge/decisions/a.md", true, ReasonInternal},
		{".repowiki/knowledge/x.md", true, ReasonInternal},
		{"services/api/.repowiki/knowledge/decisions/a.md", true, ReasonInternal},
		// Case is ignored for internal, secret and configured exclusions:
		// on macOS and Windows these names open the excluded files.
		{".Git/config", true, ReasonInternal},
		{".ENV", true, ReasonSecret},
		{"deploy/ID_RSA", true, ReasonSecret},
		{"DOCS/guide.md", true, ReasonConfig},
		{"home/.kube/config", true, ReasonSecret},
		{"a/.docker/config.json", true, ReasonSecret},
		{".envrc", true, ReasonSecret},
		// Generated directories stay case-sensitive.
		{"Build/x.go", false, ""},
		{".env", true, ReasonSecret},
		{"config/.env.local", true, ReasonSecret},
		{"service.env", true, ReasonSecret},
		{".env.example", false, ""},
		{".env.sample", false, ""},
		{"keys/server.pem", true, ReasonSecret},
		{"id_rsa", true, ReasonSecret},
		{"id_rsa.pub", true, ReasonSecret},
		{"src/credentials.json", true, ReasonSecret},
		{"prod.tfstate", true, ReasonSecret},
		{"terraform/prod.tfstate.backup", true, ReasonSecret},
		{"node_modules/x.js", true, ReasonGenerated},
		{"pkg/node_modules/x.js", true, ReasonGenerated},
		{"vendor/x.js", true, ReasonGenerated},
		{"vendor/lib/x.go", false, ""},
		{"vendor/other/x.go", true, ReasonGenerated},
		{"target/classes/A.java", true, ReasonGenerated},
		{"coverage/lcov.info", true, ReasonGenerated},
		{"docs/guide.md", true, ReasonConfig},
		{"sub/docs/guide.md", true, ReasonConfig},
		{"a/foo.generated.go", true, ReasonConfig},
		{"rootonly.go", true, ReasonConfig},
		{"sub/rootonly.go", false, ""},
	}
	for _, c := range cases {
		got, reason := p.Excluded(c.path)
		if got != c.excl || (got && reason != c.reason) {
			t.Errorf("Excluded(%q) = (%v, %q), want (%v, %q)", c.path, got, reason, c.excl, c.reason)
		}
	}
	var nilPolicy *Policy
	if got, _ := nilPolicy.Excluded("node_modules/x.js"); !got {
		t.Error("a nil Policy did not apply the built-in defaults")
	}
	if got, _ := nilPolicy.Excluded(".env"); !got {
		t.Error("a nil Policy did not exclude .env")
	}
}

func TestPolicyExcludedDir(t *testing.T) {
	p := &Policy{Exclude: []string{"docs/", "*.go"}, Include: []string{"vendor/lib/**"}}
	cases := []struct {
		dir  string
		want bool
	}{
		{".git", true},
		{".hg", true},
		{".rwiki", true},
		{"services/api/.rwiki", true},
		{".repowiki", true},
		{"services/api/.repowiki", true},
		{"a/.git", true},
		{"A/.GIT", true},
		{".aws", true},
		{".ssh", true},
		{".gnupg", true},
		{"node_modules", true},
		{"a/node_modules", true},
		// vendor holds an included subtree, so the walk must descend into it
		// and let Excluded drop files that are not included.
		{"vendor", false},
		{"vendor/lib", false},
		{"vendor/other", false},
		{"docs", true},
		{"docs/sub", true},
		{"src", false},
		{"src/foo", false},
		{"templates/*.go", false},
	}
	for _, c := range cases {
		if got := p.ExcludedDir(c.dir); got != c.want {
			t.Errorf("ExcludedDir(%q) = %v, want %v", c.dir, got, c.want)
		}
	}
	if got := IsSecretPath("deploy/prod.key"); !got {
		t.Error("IsSecretPath missed a private key")
	}
	if got := IsSecretPath("docs/readme.md"); got {
		t.Error("IsSecretPath flagged a normal file")
	}
}

// openRoot opens dir confined to its own root and registers cleanup.
func openRoot(t *testing.T, dir string, policy *Policy) *Root {
	t.Helper()
	r, err := Open(dir, policy, nil)
	if err != nil {
		t.Fatalf("Open(%q): %v", dir, err)
	}
	t.Cleanup(func() { r.Close() })
	return r
}

func TestRootReadFile(t *testing.T) {
	dir := t.TempDir()
	write := func(rel, content string) string {
		full := filepath.Join(dir, rel)
		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(full, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
		return full
	}
	write("a.txt", "alpha")
	write("bin.dat", "has\x00nul")
	write("node_modules/x.js", "dep")

	r := openRoot(t, dir, nil)
	if data, err := r.ReadFile("a.txt", 0); err != nil || string(data) != "alpha" {
		t.Fatalf("ReadFile(a.txt) = %q, %v", data, err)
	}
	if _, err := r.ReadFile("./a.txt", 100); err != nil {
		t.Errorf("ReadFile(./a.txt) error: %v", err)
	}
	if _, err := r.ReadFile("a.txt", 3); !errors.Is(err, ErrTooLarge) {
		t.Errorf("ReadFile limit 3 error = %v, want ErrTooLarge", err)
	}
	if _, err := r.ReadFile("a.txt", 5); err != nil {
		t.Errorf("ReadFile at exactly the limit error: %v", err)
	}
	if _, err := r.ReadFile("missing.txt", 0); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("ReadFile(missing) error = %v, want not-exist", err)
	}
	if _, err := r.ReadFile("..", 0); !errors.Is(err, ErrOutside) {
		t.Errorf("ReadFile(..) error = %v, want ErrOutside", err)
	}
	if _, err := r.ReadFile("/etc/passwd", 0); !errors.Is(err, ErrOutside) {
		t.Errorf("ReadFile(/etc/passwd) error = %v, want ErrOutside", err)
	}
	if _, err := r.ReadFile("node_modules/x.js", 0); !errors.Is(err, ErrExcluded) {
		t.Errorf("ReadFile(node_modules) error = %v, want ErrExcluded", err)
	}
	if data, err := r.ReadFile("bin.dat", 0); err != nil || string(data) != "has\x00nul" {
		t.Errorf("ReadFile(bin.dat) = %q, %v", data, err)
	}
	if _, err := r.ReadFile("a.txt", 0); err != nil {
		t.Fatal("unreachable")
	}
	if err := r.Close(); err != nil {
		t.Errorf("Close: %v", err)
	}
}

func TestRootRefusesSymlinks(t *testing.T) {
	base := t.TempDir()
	rootDir := filepath.Join(base, "root")
	outsideDir := filepath.Join(base, "outside")
	for _, d := range []string{rootDir, outsideDir} {
		if err := os.MkdirAll(d, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(filepath.Join(outsideDir, "secret.txt"), []byte("secret"), 0o644); err != nil {
		t.Fatal(err)
	}
	for name, data := range map[string]string{"inner.txt": "inner", ".env": "TOKEN=x"} {
		if err := os.WriteFile(filepath.Join(rootDir, name), []byte(data), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	links := map[string]string{
		"link-file":  filepath.Join(outsideDir, "secret.txt"),
		"link-dir":   outsideDir,
		"chain":      "link-dir",
		"inner-link": "inner.txt",
		// An allowed name pointing at an excluded file inside the root.
		"notes.txt": ".env",
	}
	for name, target := range links {
		if err := os.Symlink(target, filepath.Join(rootDir, name)); err != nil {
			t.Skipf("symlinks unavailable: %v", err)
		}
	}
	r := openRoot(t, rootDir, nil)
	// The policy judges names, so no read may go through a link, whether it
	// leaves the root or not.
	for _, p := range []string{"link-file", "link-dir/secret.txt", "chain/secret.txt", "inner-link", "notes.txt"} {
		if _, err := r.ReadFile(p, 0); !errors.Is(err, ErrExcluded) || !strings.Contains(err.Error(), ReasonSymlink) {
			t.Errorf("ReadFile(%q) error = %v, want ErrExcluded (symlink)", p, err)
		}
		if _, err := r.Stat(p); !errors.Is(err, ErrExcluded) {
			t.Errorf("Stat(%q) error = %v, want ErrExcluded", p, err)
		}
	}
	if _, err := r.ReadDir("link-dir"); !errors.Is(err, ErrExcluded) {
		t.Errorf("ReadDir(link-dir) error = %v, want ErrExcluded", err)
	}
	if _, err := r.ReadFile("inner.txt", 0); err != nil {
		t.Errorf("ReadFile(inner.txt) error: %v", err)
	}
	files, err := r.Files(context.Background())
	if err != nil {
		t.Fatalf("Files: %v", err)
	}
	for _, f := range files {
		if strings.HasPrefix(f, "link") || strings.HasPrefix(f, "chain") || f == "inner-link" || f == "notes.txt" {
			t.Errorf("Files listed a symlink: %q", f)
		}
	}
}

func TestRootStatAndCheck(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "a.txt"), []byte("alpha"), 0o644); err != nil {
		t.Fatal(err)
	}
	r := openRoot(t, dir, &Policy{Exclude: []string{"blocked/**"}})
	info, err := r.Stat("a.txt")
	if err != nil || info.Size() != 5 {
		t.Fatalf("Stat(a.txt) = %v, %v", info, err)
	}
	if _, err := r.Stat("blocked/x"); !errors.Is(err, ErrExcluded) {
		t.Errorf("Stat(blocked/x) error = %v, want ErrExcluded", err)
	}
	if _, err := r.Stat("../a.txt"); !errors.Is(err, ErrOutside) {
		t.Errorf("Stat(../a.txt) error = %v, want ErrOutside", err)
	}
	if _, err := r.Stat("missing.txt"); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("Stat(missing) error = %v, want not-exist", err)
	}
	if c, err := r.Check("./a.txt"); err != nil || c != "a.txt" {
		t.Errorf("Check(./a.txt) = %q, %v", c, err)
	}
}

func TestRootReadText(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "text.txt"), []byte("hello\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "bin.dat"), []byte("a\x00b"), 0o644); err != nil {
		t.Fatal(err)
	}
	r := openRoot(t, dir, nil)
	if got, err := r.ReadText("text.txt"); err != nil || got != "hello\n" {
		t.Fatalf("ReadText = %q, %v", got, err)
	}
	if _, err := r.ReadText("bin.dat"); !errors.Is(err, ErrNotText) {
		t.Errorf("ReadText(binary) error = %v, want ErrNotText", err)
	}
	r.MaxReadBytes = 3
	if _, err := r.ReadText("text.txt"); !errors.Is(err, ErrTooLarge) {
		t.Errorf("ReadText oversize error = %v, want ErrTooLarge", err)
	}
}

func TestRootReadDir(t *testing.T) {
	dir := t.TempDir()
	for _, p := range []string{"a.txt", "b.txt", ".env", "node_modules/dep.js", "sub/c.txt", "sub/.env"} {
		full := filepath.Join(dir, p)
		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(full, []byte("x"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.MkdirAll(filepath.Join(dir, ".git"), 0o755); err != nil {
		t.Fatal(err)
	}
	r := openRoot(t, dir, nil)
	entries, err := r.ReadDir(".")
	if err != nil {
		t.Fatalf("ReadDir(.): %v", err)
	}
	var names []string
	for _, e := range entries {
		names = append(names, e.Name())
	}
	want := []string{"a.txt", "b.txt", "sub"}
	if strings.Join(names, ",") != strings.Join(want, ",") {
		t.Errorf("ReadDir(.) = %v, want %v", names, want)
	}
	sub, err := r.ReadDir("sub")
	if err != nil {
		t.Fatalf("ReadDir(sub): %v", err)
	}
	if len(sub) != 1 || sub[0].Name() != "c.txt" {
		t.Errorf("ReadDir(sub) = %v, want [c.txt]", sub)
	}
	if _, err := r.ReadDir("node_modules"); !errors.Is(err, ErrExcluded) {
		t.Errorf("ReadDir(node_modules) error = %v, want ErrExcluded", err)
	}
	if _, err := r.ReadDir("../"); !errors.Is(err, ErrOutside) {
		t.Errorf("ReadDir(../) error = %v, want ErrOutside", err)
	}
	if _, err := r.ReadDir("missing"); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("ReadDir(missing) error = %v, want not-exist", err)
	}
}

func TestRootFilesWalk(t *testing.T) {
	dir := t.TempDir()
	files := map[string]string{
		"README.md":                 "readme",
		"src/main.go":               "package main",
		"src/a/b.go":                "package a",
		".env":                      "SECRET=1",
		"node_modules/dep/index.js": "dep",
		"vendor/lib.go":             "vendored",
		".git/config":               "gitconfig",
		".repowiki/knowledge/x.md":  "knowledge",
		"dist/app.js":               "built",
		"docs/.env":                 "deep secret",
		"keys/server.pem":           "key",
	}
	for p, c := range files {
		full := filepath.Join(dir, p)
		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(full, []byte(c), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	r := openRoot(t, dir, nil)
	got, err := r.Files(context.Background())
	if err != nil {
		t.Fatalf("Files: %v", err)
	}
	want := []string{"README.md", "src/a/b.go", "src/main.go"}
	if strings.Join(got, ",") != strings.Join(want, ",") {
		t.Errorf("Files = %v, want %v", got, want)
	}
	if _, err := r.HashFile("src/main.go"); err != nil {
		t.Fatalf("HashFile: %v", err)
	}
	if h, err := r.HashFile("src/main.go"); err != nil || h != HashBytes([]byte("package main")) {
		t.Errorf("HashFile = %q, %v", h, err)
	}
	if _, err := r.HashFile(".env"); !errors.Is(err, ErrExcluded) {
		t.Errorf("HashFile(.env) error = %v, want ErrExcluded", err)
	}
}

func TestRootFilesLister(t *testing.T) {
	dir := t.TempDir()
	for _, p := range []string{"a.txt", "b.txt", "node_modules/x.js", ".env"} {
		full := filepath.Join(dir, p)
		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(full, []byte("x"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	lister := func(context.Context) ([]string, error) {
		return []string{"a.txt", "../evil", "node_modules/x.js", ".env", "missing.txt", "b.txt", "."}, nil
	}
	r, err := Open(dir, nil, lister)
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	got, err := r.Files(context.Background())
	if err != nil {
		t.Fatalf("Files: %v", err)
	}
	if strings.Join(got, ",") != "a.txt,b.txt" {
		t.Errorf("Files with lister = %v, want [a.txt b.txt]", got)
	}
	listerErr := func(context.Context) ([]string, error) { return nil, errors.New("boom") }
	r2, err := Open(dir, nil, listerErr)
	if err != nil {
		t.Fatal(err)
	}
	defer r2.Close()
	if _, err := r2.Files(context.Background()); err == nil || !strings.Contains(err.Error(), "boom") {
		t.Errorf("Files did not propagate the lister error: %v", err)
	}
}

func TestFilesWithSize(t *testing.T) {
	dir := t.TempDir()
	want := map[string][]byte{
		"a.txt":     []byte("hello"),
		"sub/b.txt": []byte("world!!"),
	}
	for rel, content := range want {
		full := filepath.Join(dir, rel)
		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(full, content, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(filepath.Join(dir, ".env"), []byte("SECRET=1"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(filepath.Join(dir, "a.txt"), filepath.Join(dir, "link.txt")); err != nil {
		t.Skipf("symlinks unavailable: %v", err)
	}
	r := openRoot(t, dir, nil)
	got, err := r.FilesWithSize(context.Background())
	if err != nil {
		t.Fatalf("FilesWithSize: %v", err)
	}
	if len(got) != 2 {
		t.Fatalf("FilesWithSize = %+v, want 2 entries", got)
	}
	if got[0].Path != "a.txt" || got[0].Size != int64(len(want["a.txt"])) {
		t.Errorf("entry[0] = %+v, want {a.txt %d}", got[0], len(want["a.txt"]))
	}
	if got[1].Path != "sub/b.txt" || got[1].Size != int64(len(want["sub/b.txt"])) {
		t.Errorf("entry[1] = %+v, want {sub/b.txt %d}", got[1], len(want["sub/b.txt"]))
	}
}

func TestRootOpenMissingDir(t *testing.T) {
	if _, err := Open(filepath.Join(t.TempDir(), "nope"), nil, nil); err == nil {
		t.Error("Open accepted a missing directory")
	}
}

func TestRootOpenResolvesSymlinkedDir(t *testing.T) {
	real := t.TempDir()
	if err := os.WriteFile(filepath.Join(real, "a.txt"), []byte("a"), 0o644); err != nil {
		t.Fatal(err)
	}
	linkDir := filepath.Join(t.TempDir(), "link")
	if err := os.Symlink(real, linkDir); err != nil {
		t.Skipf("symlinks unavailable: %v", err)
	}
	r := openRoot(t, linkDir, nil)
	if want, _ := filepath.EvalSymlinks(real); r.Dir != want {
		t.Errorf("Root.Dir = %q, want resolved %q", r.Dir, want)
	}
	if b, err := r.ReadFile("a.txt", 0); err != nil || string(b) != "a" {
		t.Errorf("ReadFile through symlinked root = %q, %v", b, err)
	}
}

func TestGlobPathHelpers(t *testing.T) {
	if got := path.Clean("a//b"); got != "a/b" {
		t.Fatalf("sanity: path.Clean = %q", got)
	}
}

// NEW-04 regression: ReadFile/ReadText/ReadDir/Stat must reject unexpected
// directories and non-directory intermediate path segments before opening.
func TestRootRejectsDirectoryAndNonDirIntermediate(t *testing.T) {
	dir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(dir, "sub"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "a.txt"), []byte("alpha"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "sub", "b.txt"), []byte("beta"), 0o644); err != nil {
		t.Fatal(err)
	}

	r := openRoot(t, dir, nil)

	if _, err := r.ReadFile("sub", 0); err == nil || !strings.Contains(err.Error(), "directory") {
		t.Errorf("ReadFile(sub) error = %v, want directory rejection", err)
	}
	if _, err := r.ReadFile(".", 0); err == nil || !strings.Contains(err.Error(), "directory") {
		t.Errorf("ReadFile(.) error = %v, want directory rejection", err)
	}
	if _, err := r.ReadText("sub"); err == nil {
		t.Error("ReadText(sub) succeeded, want error")
	}
	if _, err := r.ReadFile("a.txt/child.txt", 0); err == nil {
		t.Error("ReadFile(a.txt/child.txt) succeeded, want non-directory parent rejection")
	}
	if _, err := r.Stat("a.txt/child.txt"); err == nil {
		t.Error("Stat(a.txt/child.txt) succeeded, want non-directory parent rejection")
	}
	if _, err := r.ReadDir("a.txt"); err == nil {
		t.Error("ReadDir(a.txt) succeeded, want directory check failure")
	}
	if _, err := r.ReadDir("a.txt/sub"); err == nil {
		t.Error("ReadDir(a.txt/sub) succeeded, want non-directory parent failure")
	}
	if got, err := r.ReadText("sub/b.txt"); err != nil || got != "beta" {
		t.Errorf("ReadText(sub/b.txt) = %q, %v", got, err)
	}
}
