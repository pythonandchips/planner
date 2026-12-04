package cli

import (
	"errors"
	"fmt"
	"os"
	"strings"

	"github.com/pythonandchips/planner/internal/feedback"
	"github.com/pythonandchips/planner/internal/plan"
	"github.com/spf13/cobra"
)

func newFeedback(env Env) *cobra.Command {
	return &cobra.Command{
		Use: "feedback <plan-folder> <pr>",
		Short: "Write a pull request's open review comments to the next ITERATION-<NNN>.md in a plan folder, " +
			"then plan it",
		Args: cobra.ArbitraryArgs,
		RunE: func(_ *cobra.Command, args []string) error {
			if len(args) != 2 || strings.HasPrefix(args[0], "-") || strings.HasPrefix(args[1], "-") {
				return UsageError{}
			}
			folder := plan.TrimTrailingSlash(args[0])
			pr := args[1]
			if !isDir(folder) {
				return errors.New(folder + " is not a directory")
			}
			pull, err := feedback.Fetch(env.GH, pr)
			if err != nil {
				return err
			}
			if pull.Empty() {
				return errors.New(pr + " has no review comments")
			}
			path, err := plan.NextIteration(folder)
			if err != nil {
				return err
			}
			if err := os.WriteFile(path, []byte(pull.Markdown()), 0o644); err != nil {
				return err
			}
			if _, err := fmt.Fprintln(env.Stdout, path); err != nil {
				return err
			}
			return planIteration(env, path)
		},
	}
}
