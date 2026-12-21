package hooks_test

import (
	"context"
	"slices"
	"testing"

	"github.com/edynasty/RepoWiki/internal/hooks"
)

func TestMatchBranchPatterns(t *testing.T) {
	cases := []struct {
		branch   string
		patterns []string
		want     bool
	}{
		{"main", nil, true},
		{"feature/order", nil, true},
		{"", nil, true},
		{"main", []string{"main"}, true},
		{"feature/order", []string{"main"}, false},
		{"master", []string{"main", "master"}, true},
		{"release/v1.2", []string{"main", "release/*"}, true},
		{"feature/release", []string{"main", "release/*"}, false},
		{"", []string{"main"}, false},
		{"", []string{"HEAD"}, true},
	}
	for _, tc := range cases {
		if got := hooks.MatchBranch(tc.branch, tc.patterns); got != tc.want {
			t.Errorf("MatchBranch(%q, %v) = %v, want %v", tc.branch, tc.patterns, got, tc.want)
		}
	}
}

func TestInstallAndInspectBranches(t *testing.T) {
	_, r := openRepo(t)
	ctx := context.Background()

	st, err := hooks.Install(ctx, r, hooks.InstallOptions{
		Mode:        hooks.ModeAuto,
		Project:     ".",
		Binary:      "rwiki",
		Branches:    []string{"main", "release/*"},
		SetBranches: true,
	})
	if err != nil {
		t.Fatalf("Install: %v", err)
	}
	want := []string{"main", "release/*"}
	if !slices.Equal(st.Branches, want) {
		t.Fatalf("Inspect branches = %v, want %v", st.Branches, want)
	}
	if got := hooks.ConfiguredBranches(ctx, r); !slices.Equal(got, want) {
		t.Fatalf("ConfiguredBranches = %v, want %v", got, want)
	}

	// Re-installing without SetBranches preserves existing branch filter.
	st2, err := hooks.Install(ctx, r, hooks.InstallOptions{
		Mode:    hooks.ModeAuto,
		Project: ".",
		Binary:  "rwiki",
	})
	if err != nil {
		t.Fatalf("re-Install: %v", err)
	}
	if !slices.Equal(st2.Branches, want) {
		t.Fatalf("re-Install dropped branches: got %v, want %v", st2.Branches, want)
	}

	// Explicitly clearing branches with SetBranches=true and empty list unsets it.
	st3, err := hooks.Install(ctx, r, hooks.InstallOptions{
		Mode:        hooks.ModeAuto,
		Project:     ".",
		Binary:      "rwiki",
		Branches:    nil,
		SetBranches: true,
	})
	if err != nil {
		t.Fatalf("clear branches Install: %v", err)
	}
	if len(st3.Branches) != 0 {
		t.Fatalf("cleared branches = %v, want empty", st3.Branches)
	}
}
