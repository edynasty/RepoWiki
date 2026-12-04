package gitx

import (
	"reflect"
	"testing"
)

func TestNULParsersPreserveControlCharsCrossPlatform(t *testing.T) {
	t.Run("splitZ", func(t *testing.T) {
		raw := "README.md\x00with space.txt\x00line\nbreak.txt\x00tab\tname.txt\x00unicode-é.txt\x00"
		want := []string{"README.md", "with space.txt", "line\nbreak.txt", "tab\tname.txt", "unicode-é.txt"}
		if got := splitZ(raw); !reflect.DeepEqual(got, want) {
			t.Fatalf("splitZ() = %#v, want %#v", got, want)
		}
	})

	t.Run("parseNameStatus", func(t *testing.T) {
		raw := "A\x00line\nbreak.txt\x00R100\x00old\nname.txt\x00new\tname.txt\x00M\x00unicode-é.txt\x00"
		want := []Change{
			{Status: 'A', Path: "line\nbreak.txt"},
			{Status: 'R', OldPath: "old\nname.txt", Path: "new\tname.txt"},
			{Status: 'M', Path: "unicode-é.txt"},
		}
		if got := parseNameStatus(raw); !reflect.DeepEqual(got, want) {
			t.Fatalf("parseNameStatus() = %#v, want %#v", got, want)
		}
	})

	t.Run("parsePorcelainStatus", func(t *testing.T) {
		raw := " M modified.txt\x00 D deleted.txt\x00?? line\nbreak.txt\x00?? tab\tname.txt\x00A  staged file.txt\x00UU conflict.txt\x00"
		want := []Change{
			{Status: 'M', Path: "modified.txt"},
			{Status: 'D', Path: "deleted.txt"},
			{Status: '?', Path: "line\nbreak.txt"},
			{Status: '?', Path: "tab\tname.txt"},
			{Status: 'A', Path: "staged file.txt"},
			{Status: 'U', Path: "conflict.txt"},
		}
		if got := parsePorcelainStatus(raw); !reflect.DeepEqual(got, want) {
			t.Fatalf("parsePorcelainStatus() = %#v, want %#v", got, want)
		}
	})
}
