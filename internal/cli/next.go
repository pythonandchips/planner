package cli

import (
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/pythonandchips/planner/internal/next"
	"github.com/pythonandchips/planner/internal/plan"
	"github.com/spf13/cobra"
)

func newNext(env Env) *cobra.Command {
	return &cobra.Command{
		Use: "next <plan-folder> [<issue>]",
		Short: "Create the next ITERATION-<NNN>.md in a plan folder, from a GitHub issue when one is given, " +
			"and print the file's path",
		Args: cobra.ArbitraryArgs,
		RunE: func(_ *cobra.Command, args []string) error {
			isOption := func(arg string) bool { return strings.HasPrefix(arg, "-") }
			if len(args) < 1 || len(args) > 2 || slices.ContainsFunc(args, isOption) {
				return UsageError{}
			}
			folder := plan.TrimTrailingSlash(args[0])
			if !isDir(folder) {
				return errors.New(folder + " is not a directory")
			}
			content := ""
			if len(args) == 2 {
				issue, err := next.Fetch(env.GH, args[1])
				if err != nil {
					return err
				}
				content = issue.Markdown()
			}
			path, err := next.Create(folder, content)
			if err != nil {
				return err
			}
			_, err = fmt.Fprintln(env.Stdout, path)
			return err
		},
	}
}
