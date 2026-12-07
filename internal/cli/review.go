package cli

import (
	"errors"
	"fmt"
	"regexp"

	"github.com/pythonandchips/planner/internal/plan"
	"github.com/pythonandchips/planner/internal/prompt"
	"github.com/spf13/cobra"
)

// reviewSource matches the files that can be reviewed: the plan number is in group 1, the findings number
// in group 2.
var reviewSource = regexp.MustCompile(`\A(?:PLAN-(\d+)|FINDINGS-(\d+)(?:-[a-z]+)?)\.md\z`)

const reviewKinds = "PLAN-<N>.md or FINDINGS-<N>.md"

func newReview(env Env) *cobra.Command {
	var model, lens string
	cmd := &cobra.Command{
		Use:   "review [--model <model>] [--lens <text>|-] <file|plan-folder>",
		Short: "Have the agent review a PLAN-<N>.md or FINDINGS-<N>.md and write REVIEW-<N>.md",
		Args:  cobra.ArbitraryArgs,
		RunE: func(_ *cobra.Command, args []string) error {
			if model == "" || len(args) != 1 {
				return UsageError{}
			}
			file, err := plan.Latest(args[0], reviewSource, reviewKinds)
			if err != nil {
				return err
			}
			match := reviewSource.FindStringSubmatch(plan.Base(file))
			if match == nil {
				return errors.New(file + " is not a " + reviewKinds + " file")
			}
			if !isFile(file) {
				return errors.New(file + " does not exist")
			}
			lens, err := readOption(lens, env.Stdin)
			if err != nil {
				return err
			}
			findings := match[1] == ""
			num := match[1]
			if findings {
				num = match[2]
			}
			return runReview(env, file, num, findings, model, lens)
		},
	}
	cmd.Flags().StringVarP(&model, "model", "m", env.Agent.DefaultReviewModel(), "the model to review with")
	cmd.Flags().StringVarP(&lens, "lens", "l", "",
		"narrow the review, for example to security or performance; - reads it from stdin")
	return cmd
}

func runReview(env Env, file, num string, findings bool, model, lens string) error {
	folder := plan.Dir(file)
	base := plan.Join(folder, fmt.Sprintf("REVIEW-%03d", number(num)))
	reviewFile := plan.FreeName(base, func(name string) bool { return exists(name + ".md") }) + ".md"
	tocFile := plan.TOCPath(folder)
	sources := []string{"`" + file + "`, which you review rather than follow", "repository files"}
	if !findings {
		sources = append(sources, "the decisions file")
	}
	sources = append(sources, "the table of contents")
	untrusted, err := prompt.Untrusted(sources, prompt.Report)
	if err != nil {
		return err
	}
	toc, err := prompt.TableOfContent(folder, true)
	if err != nil {
		return err
	}
	decisions, err := prompt.Decisions(folder, false)
	if err != nil {
		return err
	}
	text, err := prompt.Review(prompt.ReviewData{
		Findings: findings, SourceFile: file, ReviewFile: reviewFile, Lens: lens,
		Title: baseWithout(reviewFile, ".md") + " — " + file, TocFile: tocFile,
		TableOfContent: toc, UntrustedContent: untrusted,
		DecisionsFile: plan.DecisionsPath(folder), Decisions: decisions,
	})
	if err != nil {
		return err
	}
	return handOffWithStats(env, reviewFile, "", func(id string) (int, error) {
		return env.Agent.Review(text, model, reviewFile, file, tocFile, id)
	})
}
