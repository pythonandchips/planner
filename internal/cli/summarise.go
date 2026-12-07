package cli

import (
	"errors"
	"fmt"
	"path/filepath"
	"regexp"

	"github.com/pythonandchips/planner/internal/plan"
	"github.com/pythonandchips/planner/internal/prompt"
	"github.com/spf13/cobra"
)

// summariseSource matches the files that can be summarised. The number is in whichever group matched.
var summariseSource = regexp.MustCompile(`\A(?:PLAN-(\d+)|(?:REVIEW|FINDINGS)-(\d+)(?:-[a-z]+)?)\.md\z`)

const summariseKinds = "PLAN-<N>.md, REVIEW-<N>.md or FINDINGS-<N>.md"

func newSummarise(env Env) *cobra.Command {
	var model, brief string
	cmd := &cobra.Command{
		Use:   "summarise [--model <model>] [--brief <text>|-] <file|plan-folder>",
		Short: "Have the agent summarise a PLAN-<N>.md, REVIEW-<N>.md or FINDINGS-<N>.md as a brief asks",
		Args:  cobra.ArbitraryArgs,
		RunE: func(_ *cobra.Command, args []string) error {
			if model == "" || len(args) != 1 {
				return UsageError{}
			}
			file, err := plan.Latest(args[0], summariseSource, summariseKinds)
			if err != nil {
				return err
			}
			match := summariseSource.FindStringSubmatch(plan.Base(file))
			if match == nil {
				return errors.New(file + " is not a " + summariseKinds + " file")
			}
			num := match[1]
			if num == "" {
				num = match[2]
			}
			if !isFile(file) {
				return errors.New(file + " does not exist")
			}
			brief, err := readOption(brief, env.Stdin)
			if err != nil {
				return err
			}
			return summarise(env, file, num, model, brief)
		},
	}
	cmd.Flags().StringVarP(&model, "model", "m", env.Agent.DefaultSummariseModel(), "the model to summarise with")
	cmd.Flags().StringVarP(&brief, "brief", "b", "",
		"what to summarise and how; - reads it from stdin. Without it you get a short markdown summary")
	return cmd
}

func summarise(env Env, file, num, model, brief string) error {
	folder := plan.Dir(file)
	summaryBase := plan.FreeName(plan.Join(folder, fmt.Sprintf("SUMMARY-%03d", number(num))), summaryTaken)
	tocFile := plan.TOCPath(folder)
	untrusted, err := prompt.Untrusted([]string{"`" + file + "`", "repository files", "pages you fetch"},
		prompt.Report)
	if err != nil {
		return err
	}
	toc, err := prompt.TableOfContent(folder, true)
	if err != nil {
		return err
	}
	text, err := prompt.Summarise(prompt.SummariseData{
		SourceFile: file, Folder: folder, SummaryBase: summaryBase, Brief: brief, TocFile: tocFile,
		TableOfContent: toc, UntrustedContent: untrusted,
	})
	if err != nil {
		return err
	}
	return handOffWithStats(env, "", "", func(id string) (int, error) {
		return env.Agent.Summarise(text, model, summaryBase, tocFile, id)
	})
}

// summaryTaken reports whether a file or folder base exists, or a file base.<ext>.
func summaryTaken(base string) bool {
	if exists(base) {
		return true
	}
	matches, _ := filepath.Glob(base + ".*")
	return len(matches) > 0
}
