// Package skills embeds the RepoWiki Agent Skill so the binary can install
// it and print its references (rwiki help <topic>).
package skills

import (
	"embed"
	"io/fs"
)

//go:embed rwiki
var files embed.FS

// Name is the skill name (and directory name).
const Name = "rwiki"

// FS returns the skill directory contents rooted at the skill directory.
func FS() fs.FS {
	sub, err := fs.Sub(files, Name)
	if err != nil {
		panic(err) // the embed pattern guarantees the directory exists
	}
	return sub
}

// Reference returns references/<topic>.md, if present.
func Reference(topic string) ([]byte, bool) {
	data, err := fs.ReadFile(FS(), "references/"+topic+".md")
	return data, err == nil
}
