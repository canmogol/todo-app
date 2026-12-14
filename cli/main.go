// Command todo is the project's command-line program. The commands live in internal/cli; this file only connects them
// to the process: arguments, the environment, standard streams and the exit code.
package main

import (
	_ "embed"
	"os"
	"strings"

	"to-do/cli/internal/cli"
)

// version is the one place the version lives (VERSION); a release tag must match it.
//
//go:embed VERSION
var version string

// name is the program's name, as the help and --version print it (D-010).
const name = "todo"

func main() {
	os.Exit(cli.Run(name, strings.TrimSpace(version), os.Args[1:], os.Getenv, os.Stdout, os.Stderr))
}
