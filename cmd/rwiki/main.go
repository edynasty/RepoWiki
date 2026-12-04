// Command rwiki is the RepoWiki CLI.
package main

import (
	"os"

	"github.com/edynasty/RepoWiki/internal/cli"
)

func main() {
	os.Exit(cli.Main(os.Args[1:], os.Stdin, os.Stdout, os.Stderr))
}
