package gitx

import (
	"strings"
	"testing"
)

func TestSplitZ(t *testing.T) {
	cases := []struct {
		in   string
		want []string
	}{
		{"", nil},
		{"\x00", nil},
		{"\x00\x00", nil},
		{"a\x00", []string{"a"}},
		{"a\x00b\x00", []string{"a", "b"}},
		{"a\x00b", []string{"a", "b"}},
		{"with space\x00line\nbreak\x00unicode-é\x00", []string{"with space", "line\nbreak", "unicode-é"}},
	}
	for _, c := range cases {
		got := splitZ(c.in)
		if strings.Join(got, "|") != strings.Join(c.want, "|") {
			t.Errorf("splitZ(%q) = %q, want %q", c.in, got, c.want)
		}
	}
}

func TestParseNameStatus(t *testing.T) {
	out := strings.Join([]string{
		"M", "modified.txt",
		"A", "added.txt",
		"D", "deleted.txt",
		"T", "typed.txt",
		"R100", "old name.txt", "new name-é.txt",
		"C075", "copy-from.txt", "copy-to.txt",
	}, "\x00") + "\x00"
	changes := parseNameStatus(out)
	want := []Change{
		{Status: 'M', Path: "modified.txt"},
		{Status: 'A', Path: "added.txt"},
		{Status: 'D', Path: "deleted.txt"},
		{Status: 'T', Path: "typed.txt"},
		{Status: 'R', OldPath: "old name.txt", Path: "new name-é.txt"},
		{Status: 'C', OldPath: "copy-from.txt", Path: "copy-to.txt"},
	}
	if len(changes) != len(want) {
		t.Fatalf("changes = %+v, want %d", changes, len(want))
	}
	for i := range want {
		if changes[i] != want[i] {
			t.Errorf("change %d = %+v, want %+v", i, changes[i], want[i])
		}
	}
	// A truncated record ends parsing instead of panicking.
	if got := parseNameStatus("M\x00"); len(got) != 0 {
		t.Errorf("truncated status = %+v, want none", got)
	}
	if got := parseNameStatus("R100\x00old\x00"); len(got) != 0 {
		t.Errorf("truncated rename = %+v, want none", got)
	}
	if got := parseNameStatus("\x00\x00"); len(got) != 0 {
		t.Errorf("empty segments = %+v, want none", got)
	}
}

func TestParseNameStatusRootAndEmpty(t *testing.T) {
	if got := parseNameStatus(""); got != nil {
		t.Errorf("empty output = %+v", got)
	}
}
