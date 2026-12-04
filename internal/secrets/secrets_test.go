package secrets

import (
	"strings"
	"testing"
)

// testSecrets builds token-shaped strings by concatenation so scanning tools
// never see a literal credential pattern in this file.
func testSecrets() map[string]string {
	randA := strings.Repeat("a1B2c3D4e5F6g7H8", 3) // 48 chars
	return map[string]string{
		"private-key": "-----BEGIN " + "RSA PRIVATE KEY-----",
		"aws-access":  "AKIA" + "IOSFODNN7EXAMPL7",
		"github":      "ghp_" + randA,
		"gitlab":      "glpat-" + "aB3dE6gH9jK2mN5pQ8sT",
		"slack":       "xoxb-" + "1234567890-abcdefghij",
		"openai":      "sk-" + "proj-" + "a1B2c3D4e5F6g7H8i9J0k1L2",
		"google":      "AIza" + strings.Repeat("a1B2c3D4e5F6g7H8i9J0k1L2mN5pQ8sT", 2)[:35],
		"stripe":      "sk_" + "live_" + "4eC39HqLyjWDarjtT1zdp7dc",
		"jwt":         "eyJ" + "hbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9" + "." + "eyJ" + "zdWIiOiIxMjM0NTY3ODkwIn0" + "." + "abc123def456ghi",
		"url-cred":    "https://user:" + "Zx9Qw8Er7Ty6" + "@db.example.com/path",
		"assigned":    `api_key = "` + "Kj8Hn2Mp5Qr9Tx4Z" + `"`,
	}
}

func TestScanFindsCredentials(t *testing.T) {
	s := testSecrets()
	cases := []struct {
		name string
		text string
		rule string
	}{
		{"private key", "intro\n" + s["private-key"] + "\nbody", "private-key"},
		{"aws key", "key=" + s["aws-access"], "aws-access-key"},
		{"github token", "token " + s["github"], "github-token"},
		{"gitlab token", s["gitlab"], "gitlab-token"},
		{"slack token", s["slack"], "slack-token"},
		{"openai key", s["openai"], "openai-style-key"},
		{"google key", s["google"], "google-api-key"},
		{"stripe key", s["stripe"], "stripe-key"},
		{"jwt", s["jwt"], "jwt"},
		{"url credentials", s["url-cred"], "url-credentials"},
		{"assigned secret", s["assigned"], "assigned-secret"},
	}
	for _, c := range cases {
		findings := Scan(c.text)
		found := false
		for _, f := range findings {
			if f.Rule == c.rule {
				found = true
				break
			}
		}
		if !found {
			t.Errorf("%s: rule %q not found in %+v", c.name, c.rule, findings)
		}
	}
}

func TestScanLineNumbersAndRedaction(t *testing.T) {
	s := testSecrets()
	text := "first line\nsecond line\n" + s["github"] + "\n"
	findings := Scan(text)
	if len(findings) != 1 {
		t.Fatalf("findings = %+v, want one", findings)
	}
	f := findings[0]
	if f.Line != 3 {
		t.Errorf("Line = %d, want 3", f.Line)
	}
	if strings.Contains(f.Redacted, s["github"]) {
		t.Errorf("Redacted %q contains the whole token", f.Redacted)
	}
	if !strings.HasPrefix(f.Redacted, "ghp_") || !strings.HasSuffix(f.Redacted, "********") {
		t.Errorf("Redacted = %q, want first 4 chars plus stars", f.Redacted)
	}
	if got := redact("abc"); got != "****" {
		t.Errorf("redact(short) = %q, want ****", got)
	}
	if got := redact("abcdef"); !strings.HasPrefix(got, "abcd") || strings.Count(got, "*") != 8 {
		t.Errorf("redact(long) = %q", got)
	}
}

func TestScanNoFalsePositives(t *testing.T) {
	cases := []string{
		"",
		"just some prose about passwords in general",
		"password: hunter2",
		"api_key: changeme",
		"password = your-password-here",
		"token: sk-learn-is-not-a-key",
		"https://example.com:8080/path",
		"https://user:short@example.com",
		"fingerprint: 01:23:45:67:89:ab",
		"the glpat- prefix marks gitlab tokens",
		"AWS access keys start with AKIA followed by 16 characters",
		"eyJ is the start of a JWT header",
		"```\n-----BEGIN PGP PUBLIC KEY BLOCK-----\n```",
	}
	for _, text := range cases {
		if findings := Scan(text); len(findings) != 0 {
			t.Errorf("Scan(%q) = %+v, want no findings", text, findings)
		}
	}
}

func TestEntropyAndLooksRandom(t *testing.T) {
	if looksRandom("short") {
		t.Error("short value considered random")
	}
	if looksRandom("allletternodigits") {
		t.Error("value without digits considered random")
	}
	if looksRandom("1234567890123456") {
		t.Error("digits-only value considered random")
	}
	if !looksRandom("Kj8Hn2Mp5Qr9Tx4Z") {
		t.Error("a mixed, high-entropy value was rejected")
	}
	if got := entropy("aaaa"); got != 0 {
		t.Errorf("entropy(aaaa) = %v, want 0", got)
	}
	if got := entropy("abcd"); got != 2 {
		t.Errorf("entropy(abcd) = %v, want 2", got)
	}
}
