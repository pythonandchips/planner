// Package cli dispatches planner's command line to its commands and turns errors into exit codes.
package cli

import (
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/pythonandchips/planner/internal/plan"
	"github.com/spf13/cobra"
)

// Version is planner's version.
const Version = "0.2.0"

// Usage is printed to stderr on bad usage.
const Usage = `usage: planner new [--dir <folder>] <given-name>
       planner next <plan-folder> [<issue>]
       planner plan <iteration-file|plan-folder>
       planner feedback <plan-folder> <pr>
       planner run [--model <model>] [--print] <plan-file|plan-folder>
       planner review [--model <model>] [--lens <text>|-] <file|plan-folder>
       planner explore [--model <model>] [--deep] <iteration-file|plan-folder>
       planner summarise [--model <model>] [--brief <text>|-] <file|plan-folder>
       planner toc [--model <model>] <plan-folder>
       planner skills <list|install> ...
`

// Agent is the coding agent planner hands prompts to. Each hand-off returns the agent's exit code.
type Agent interface {
	Plan(prompt, sessionID string) (int, error)
	Run(prompt, model, sessionID string) (int, error)
	Review(prompt, model, reportFile, sourceFile, tocFile, sessionID string) (int, error)
	Explore(prompt, model, findingsFile, tocFile, sessionID string) (int, error)
	ExploreDeep(prompt, model, findingsFile, tocFile, branchPrefix, sessionID string) (int, error)
	Summarise(prompt, model, summaryBase, tocFile, sessionID string) (int, error)
	TOC(prompt, model, tocFile, sessionID string) (int, error)
	RunTools() []string
	DefaultRunModel() string
	DefaultReviewModel() string
	DefaultExploreModel() string
	DefaultSummariseModel() string
	DefaultTOCModel() string
}

// GHClient runs gh and unmarshals its JSON output into v.
type GHClient interface {
	JSON(v any, args ...string) error
}

// Env is everything a command needs from the outside world, so tests can inject fakes.
type Env struct {
	Root, Home string
	Stdin      io.Reader
	Stdout     io.Writer
	Stderr     io.Writer
	Now        func() time.Time
	Agent      Agent
	Skills     fs.FS
	GH         GHClient
}

// Execute runs planner with args and returns its exit code.
func Execute(env Env, args []string) int {
	if args == nil {
		args = []string{}
	}
	root := newRoot(env)
	root.SetArgs(args)
	err := root.Execute()
	var usage UsageError
	var exit ExitError
	switch {
	case err == nil:
		return 0
	case errors.As(err, &usage):
		text := usage.Usage
		if text == "" {
			text = Usage
		}
		_, _ = io.WriteString(env.Stderr, text)
		return 1
	case errors.As(err, &exit):
		return exit.Code
	default:
		_, _ = fmt.Fprintf(env.Stderr, "[planner] %s\n", err)
		return 1
	}
}

func newRoot(env Env) *cobra.Command {
	root := &cobra.Command{
		Use:           "planner",
		Short:         "planner manages a four-step workflow for working with a coding agent",
		Version:       Version,
		Args:          cobra.ArbitraryArgs,
		SilenceErrors: true,
		SilenceUsage:  true,
		RunE:          func(*cobra.Command, []string) error { return UsageError{} },
	}
	root.SetIn(env.Stdin)
	root.SetOut(env.Stdout)
	root.SetErr(env.Stderr)
	root.Flags().Bool("version", false, "print planner's version")
	root.SetFlagErrorFunc(func(*cobra.Command, error) error { return UsageError{} })
	root.AddCommand(newNew(env), newNext(env), newPlan(env), newFeedback(env), newRun(env), newReview(env),
		newExplore(env), newSummarise(env), newTOC(env), newSkills(env))
	return root
}

// handOff turns the agent's exit code into an error.
func handOff(code int, err error) error {
	if err != nil {
		return err
	}
	if code != 0 {
		return ExitError{Code: code}
	}
	return nil
}

// rubyStrip removes leading and trailing whitespace as Ruby's String#strip does.
func rubyStrip(s string) string { return strings.Trim(s, " \t\n\v\f\r\x00") }

// readOption returns value, read from stdin when it is "-", stripped, or "" when it is blank.
func readOption(value string, stdin io.Reader) (string, error) {
	if value == "-" {
		content, err := io.ReadAll(stdin)
		if err != nil {
			return "", err
		}
		value = string(content)
	}
	return rubyStrip(value), nil
}

// baseWithout is the basename of path without ext, as Ruby's File.basename(path, ext) gives it.
func baseWithout(path, ext string) string {
	base := plan.Base(path)
	if trimmed := strings.TrimSuffix(base, ext); trimmed != "" {
		return trimmed
	}
	return base
}

func isDir(path string) bool {
	info, err := os.Stat(path)
	return err == nil && info.IsDir()
}

func isFile(path string) bool {
	info, err := os.Stat(path)
	return err == nil && info.Mode().IsRegular()
}

func exists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}

// number parses the digits of a file name number as Ruby's to_i does.
func number(digits string) int {
	n, _ := strconv.Atoi(digits)
	return n
}

func itoa(n int) string { return strconv.Itoa(n) }
