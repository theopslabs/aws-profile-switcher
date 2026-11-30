// Command awsp-bin is the AWS profile switcher. It is normally invoked through
// the `awsp` shell function installed by `awsp-bin init <shell>`.
package main

import (
	"os"

	"github.com/theopslabs/aws-profile-switcher/cmd"
)

// Set by -ldflags at build time (see Makefile and .goreleaser.yaml).
var (
	version = "dev"
	commit  = "none"
	date    = "unknown"
)

func main() {
	os.Exit(cmd.Execute(cmd.BuildInfo{Version: version, Commit: commit, Date: date}))
}
