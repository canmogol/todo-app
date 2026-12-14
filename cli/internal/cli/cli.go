// Package cli holds the program's commands. It reads the arguments and writes to the writers it is given; it never
// exits the process, starts processes or opens network connections (architecture_test.go checks its imports).
package cli

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"strings"

	"github.com/spf13/cobra"
)

// Exit codes, as README.md lists them.
const (
	ExitOK      = 0 // done
	ExitFailure = 1 // the command ran and failed, for example writing its output
	ExitUsage   = 2 // bad usage: no command, an unknown command or flag, a missing or empty --name, extra arguments
)

// failure marks an error that happened while a command ran, as opposed to a usage error.
type failure struct{ err error }

func (f failure) Error() string { return f.err.Error() }
func (f failure) Unwrap() error { return f.err }

// Run runs the program with args (without the program's name) and returns its exit code.
func Run(name, version string, args []string, stdout, stderr io.Writer) int {
	root := newRoot(name, version, stdout, stderr)
	root.SetArgs(args)
	err := root.Execute()
	if err == nil {
		return ExitOK
	}
	_, _ = fmt.Fprintf(stderr, "%s: %v\n", name, err)
	var f failure
	if errors.As(err, &f) {
		return ExitFailure
	}
	_, _ = fmt.Fprintf(stderr, "Run '%s --help' for usage.\n", name)
	return ExitUsage
}

func newRoot(name, version string, stdout, stderr io.Writer) *cobra.Command {
	root := &cobra.Command{
		Use:           name,
		Short:         "The project's command-line program",
		Version:       version,
		Args:          cobra.NoArgs,
		SilenceErrors: true,
		SilenceUsage:  true,
		RunE: func(*cobra.Command, []string) error {
			return errors.New("no command given")
		},
	}
	root.SetOut(stdout)
	root.SetErr(stderr)
	root.SetVersionTemplate(name + " {{.Version}}\n")
	root.CompletionOptions.DisableDefaultCmd = true
	root.AddCommand(newHello(stdout))
	return root
}

func newHello(stdout io.Writer) *cobra.Command {
	var name string
	var asJSON bool
	hello := &cobra.Command{
		Use:   "hello",
		Short: "Print a greeting",
		Args:  cobra.NoArgs,
		RunE: func(*cobra.Command, []string) error {
			if strings.TrimSpace(name) == "" {
				return errors.New("--name must not be empty")
			}
			line, err := Render(Greeting(name), asJSON)
			if err != nil {
				return failure{err}
			}
			if _, err := fmt.Fprintln(stdout, line); err != nil {
				return failure{fmt.Errorf("writing the greeting: %w", err)}
			}
			return nil
		},
	}
	hello.Flags().StringVar(&name, "name", "", "who to greet (required)")
	hello.Flags().BoolVar(&asJSON, "json", false, "print the greeting as JSON")
	_ = hello.MarkFlagRequired("name")
	return hello
}

// Greeting is the text the hello command prints for name.
func Greeting(name string) string {
	return "Hello, " + name + "!"
}

// Render gives the greeting as one line: the text, or with asJSON an object {"greeting": text}.
func Render(greeting string, asJSON bool) (string, error) {
	if !asJSON {
		return greeting, nil
	}
	b, err := json.Marshal(struct {
		Greeting string `json:"greeting"`
	}{greeting})
	return string(b), err
}
