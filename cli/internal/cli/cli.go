// Package cli holds the program's commands. It reads the arguments and the environment it is given and writes to the
// writers it is given; it reaches the API only through internal/client, and never exits the process, starts processes
// or imports net (architecture_test.go checks it).
package cli

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"strconv"
	"strings"
	"time"
	"unicode"

	"github.com/spf13/cobra"

	"to-do/cli/internal/client"
)

// Exit codes, as README.md lists them.
const (
	ExitOK      = 0 // done
	ExitFailure = 1 // the command ran and failed: the API refused it, couldn't be reached, or output couldn't be written
	ExitUsage   = 2 // bad usage: an unknown command or flag, a missing or extra argument, an empty title, a bad API URL
)

// The API URL settings (spec 004).
const (
	EnvAPIURL     = "TODO_API_URL"
	DefaultAPIURL = "http://127.0.0.1:8080"
	MinTimeout    = time.Second
	MaxTimeout    = 60 * time.Second
)

// failure marks an error that happened while a command ran, as opposed to a usage error.
type failure struct{ err error }

func (f failure) Error() string { return f.err.Error() }
func (f failure) Unwrap() error { return f.err }

// Run runs the program with args (without the program's name) and returns its exit code. getenv reads the
// environment (os.Getenv in main).
func Run(name, version string, args []string, getenv func(string) string, stdout, stderr io.Writer) int {
	out := &recordingWriter{w: stdout}
	root := newRoot(name, version, getenv, out)
	root.SetOut(out)
	root.SetErr(stderr)
	root.SetArgs(args)
	cmd, err := root.ExecuteC()
	if out.err != nil {
		// cobra ignores a failed write of --help and reports one of --version as a usage error; either is exit 1.
		err = failure{fmt.Errorf("writing the output: %w", out.err)}
	}
	if err == nil {
		return ExitOK
	}
	_, _ = fmt.Fprintf(stderr, "%s: %s\n", name, Safe(err.Error()))
	var f failure
	if errors.As(err, &f) {
		return ExitFailure
	}
	if cmd == nil {
		cmd = root
	}
	_, _ = fmt.Fprint(stderr, "\n"+cmd.UsageString())
	return ExitUsage
}

// recordingWriter keeps the first error a write to stdout gave.
type recordingWriter struct {
	w   io.Writer
	err error
}

func (r *recordingWriter) Write(p []byte) (int, error) {
	n, err := r.w.Write(p)
	if err != nil && r.err == nil {
		r.err = err
	}
	return n, err
}

// settings are the global flags.
type settings struct {
	apiURL   string
	insecure bool
	timeout  time.Duration
	asJSON   bool
}

func newRoot(name, version string, getenv func(string) string, stdout io.Writer) *cobra.Command {
	var s settings
	root := &cobra.Command{
		Use:   name,
		Short: "Manage your to-do list from the terminal",
		Long: "Manage your to-do list from the terminal, through the To Do API.\n\n" +
			"The API URL is --api-url, else " + EnvAPIURL + ", else " + DefaultAPIURL + ". Plain http:// is\n" +
			"allowed only to this machine (localhost, 127.0.0.0/8, ::1) unless --insecure is given.\n\n" +
			"Exit codes: 0 done, 1 the API refused the request or couldn't be reached, 2 bad usage.",
		Version:       version,
		Args:          cobra.NoArgs,
		SilenceErrors: true,
		SilenceUsage:  true,
		RunE: func(*cobra.Command, []string) error {
			return errors.New("no command given")
		},
	}
	root.SetVersionTemplate(name + " {{.Version}}\n")
	root.CompletionOptions.DisableDefaultCmd = true
	flags := root.PersistentFlags()
	flags.StringVar(&s.apiURL, "api-url", DefaultAPIURL, "the API's base URL (else "+EnvAPIURL+")")
	flags.BoolVar(&s.insecure, "insecure", false, "allow plain http:// to a host that isn't this machine")
	flags.DurationVar(&s.timeout, "timeout", 5*time.Second, "how long a request may take, 1s to 60s")
	flags.BoolVar(&s.asJSON, "json", false, "print the result as one line of JSON")

	r := runner{name: name, version: version, getenv: getenv, out: stdout, s: &s}
	root.AddCommand(
		&cobra.Command{
			Use:   "add <title>...",
			Short: "Add a to-do; the words are joined by spaces",
			Args:  cobra.MinimumNArgs(1),
			RunE: func(cmd *cobra.Command, args []string) error {
				title := strings.Join(args, " ")
				if strings.TrimSpace(title) == "" {
					return errors.New("the title is empty")
				}
				return r.do(cmd, client.Call{Op: client.OpAdd, Title: title}, func(a client.Answer) (string, any) {
					return "added " + Safe(a.Todo.ID) + ": " + Safe(a.Todo.Title), a.Todo
				})
			},
		},
		&cobra.Command{
			Use:   "list",
			Short: "List the to-dos, in the order they were added",
			Args:  cobra.NoArgs,
			RunE: func(cmd *cobra.Command, _ []string) error {
				return r.do(cmd, client.Call{Op: client.OpList}, func(a client.Answer) (string, any) {
					return ListText(a.Todos), struct {
						Todos []client.Todo `json:"todos"`
					}{a.Todos}
				})
			},
		},
		r.setDone("done", "Mark a to-do done", true, "done"),
		r.setDone("undo", "Mark a to-do not done", false, "open"),
		&cobra.Command{
			Use:   "rm <id>",
			Short: "Remove a to-do",
			Args:  cobra.ExactArgs(1),
			RunE: func(cmd *cobra.Command, args []string) error {
				id, err := idArg(args)
				if err != nil {
					return err
				}
				return r.do(cmd, client.Call{Op: client.OpRemove, ID: id}, func(client.Answer) (string, any) {
					return "removed " + Safe(id), struct {
						Removed string `json:"removed"`
					}{id}
				})
			},
		},
	)
	return root
}

type runner struct {
	name, version string
	getenv        func(string) string
	out           io.Writer
	s             *settings
}

func (r runner) setDone(use, short string, done bool, word string) *cobra.Command {
	return &cobra.Command{
		Use:   use + " <id>",
		Short: short,
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			id, err := idArg(args)
			if err != nil {
				return err
			}
			return r.do(cmd, client.Call{Op: client.OpSetDone, ID: id, Done: done}, func(a client.Answer) (string, any) {
				return word + " " + Safe(a.Todo.ID) + ": " + Safe(a.Todo.Title), a.Todo
			})
		},
	}
}

func idArg(args []string) (string, error) {
	if strings.TrimSpace(args[0]) == "" {
		return "", errors.New("the id is empty")
	}
	return args[0], nil
}

// apiURL is --api-url when given, else TODO_API_URL when set and not empty, else the default.
func (r runner) apiURL(cmd *cobra.Command) (raw, from string) {
	if cmd.Flags().Changed("api-url") {
		return r.s.apiURL, "--api-url"
	}
	if v := r.getenv(EnvAPIURL); v != "" {
		return v, EnvAPIURL
	}
	return DefaultAPIURL, "the default"
}

// do checks the settings (usage errors), sends the call, and prints the answer as text or JSON.
func (r runner) do(cmd *cobra.Command, call client.Call, show func(client.Answer) (string, any)) error {
	if r.s.timeout < MinTimeout || r.s.timeout > MaxTimeout {
		return fmt.Errorf("--timeout %s is outside 1s to 60s", r.s.timeout)
	}
	raw, from := r.apiURL(cmd)
	base, err := client.ParseBaseURL(raw, r.s.insecure)
	if err != nil {
		return fmt.Errorf("%w (from %s)", err, from)
	}
	answer, err := client.New(base, r.s.timeout, r.name+"/"+r.version).Do(context.Background(), call)
	if err != nil {
		return failure{err}
	}
	text, value := show(answer)
	if r.s.asJSON {
		var b strings.Builder
		enc := json.NewEncoder(&b)
		enc.SetEscapeHTML(false)
		if err := enc.Encode(value); err != nil {
			return failure{err}
		}
		text = strings.TrimSuffix(b.String(), "\n")
	}
	if _, err := fmt.Fprintln(r.out, text); err != nil {
		return failure{fmt.Errorf("writing the output: %w", err)}
	}
	return nil
}

// ListText is list's text output: one line per to-do, "[ ] id  title" or "[x] id  title", or "no to-dos".
func ListText(todos []client.Todo) string {
	if len(todos) == 0 {
		return "no to-dos"
	}
	lines := make([]string, len(todos))
	for i, t := range todos {
		mark := "[ ]"
		if t.Done {
			mark = "[x]"
		}
		lines[i] = mark + " " + Safe(t.ID) + "  " + Safe(t.Title)
	}
	return strings.Join(lines, "\n")
}

// Safe makes text from the API or an error safe for one terminal line: control characters (ESC included), format
// characters (the bidirectional controls among them) and line or paragraph separators become backslash-u escapes, so
// a title can't move the cursor, change colours, start a new line or reorder the line.
func Safe(s string) string {
	var b strings.Builder
	for _, r := range s {
		if unicode.IsControl(r) || unicode.Is(unicode.Cf, r) || unicode.Is(unicode.Zl, r) || unicode.Is(unicode.Zp, r) {
			hex := strconv.FormatInt(int64(r), 16)
			if r > 0xFFFF {
				b.WriteString(`\U` + strings.Repeat("0", 8-len(hex)) + hex)
			} else {
				b.WriteString(`\u` + strings.Repeat("0", 4-len(hex)) + hex)
			}
			continue
		}
		b.WriteRune(r)
	}
	return b.String()
}
