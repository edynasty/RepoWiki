package skills

import (
	"io/fs"
	"strings"
	"testing"
)

// TestSkillMaintenancePolicyContract enforces F5 ("eager retrieval, restrained
// generation"): the embedded rwiki skill must encourage progressive retrieval
// while restraining post-edit knowledge writes so routine coding tasks never
// burn extra turns rewriting stale entries.
func TestSkillMaintenancePolicyContract(t *testing.T) {
	read := func(name string) string {
		t.Helper()
		b, err := fs.ReadFile(FS(), name)
		if err != nil {
			t.Fatalf("read embedded skill file %s: %v", name, err)
		}
		return string(b)
	}

	normalize := func(s string) string {
		return strings.ToLower(strings.Join(strings.Fields(s), " "))
	}

	skillMD := read("SKILL.md")
	maintMD := read("references/maintenance.md")
	formatMD := read("references/entry-format.md")

	normSkill := normalize(skillMD)
	normMaint := normalize(maintMD)

	for _, want := range []string{
		"name: rwiki",
		"eager retrieval, restrained generation",
		"missing or stale knowledge never blocks the task",
		"small bug fixes",
		"verify --strict",
		"without explicit user authorization or a pre-configured budget",
		"`lazy` mode",
	} {
		if !strings.Contains(normSkill, want) {
			t.Errorf("SKILL.md missing required policy clause %q", want)
		}
	}

	for _, forbidden := range []string{
		"update each stale entry",
		"even when its text is still true",
	} {
		if strings.Contains(normSkill, forbidden) {
			t.Errorf("SKILL.md regressed to over-eager maintenance wording %q", forbidden)
		}
		if strings.Contains(normMaint, forbidden) {
			t.Errorf("references/maintenance.md regressed to over-eager maintenance wording %q", forbidden)
		}
	}

	for _, want := range []string{
		"eager retrieval, restrained generation",
		"skip kb maintenance",
		"substantive semantic change",
		"require explicit user authorization or a pre-configured budget",
		"lazy mode",
		"missing or stale knowledge never blocks coding work",
	} {
		if !strings.Contains(normMaint, want) {
			t.Errorf("references/maintenance.md missing required policy clause %q", want)
		}
	}

	for _, want := range []string{
		"128 total sources",
		"12–30",
		"inline code spans",
		"template/placeholder",
		".rwikiignore",
	} {
		if !strings.Contains(formatMD, want) {
			t.Errorf("references/entry-format.md missing F3/F4 rule %q", want)
		}
	}
}
