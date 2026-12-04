package cli

import (
	"errors"
	"fmt"
	"os"
	"strings"

	"github.com/pythonandchips/planner/internal/plan"
	"github.com/spf13/cobra"
)

func newNext(env Env) *cobra.Command {
	return &cobra.Command{
		Use:   "next <plan-folder>",
		Short: "Create the next empty ITERATION-<NNN>.md in a plan folder and print the file's path",
		Args:  cobra.ArbitraryArgs,
		RunE: func(_ *cobra.Command, args []string) error {
			if len(args) != 1 || strings.HasPrefix(args[0], "-") {
				return UsageError{}
			}
			folder := plan.TrimTrailingSlash(args[0])
			if !isDir(folder) {
				return errors.New(folder + " is not a directory")
			}
			path, err := plan.NextIteration(folder)
			if err != nil {
				return err
			}
			if err := os.WriteFile(path, nil, 0o644); err != nil {
				return err
			}
			_, err = fmt.Fprintln(env.Stdout, path)
			return err
		},
	}
}
