package cli

import (
	"fmt"
	"regexp"

	"github.com/pythonandchips/planner/internal/plan"
	"github.com/pythonandchips/planner/internal/prompt"
	"github.com/spf13/cobra"
)

var timestampPrefix = regexp.MustCompile(`\A\d{12}-`)

func newExplore(env Env) *cobra.Command {
	var model string
	var deep bool
	cmd := &cobra.Command{
		Use:   "explore [--model <model>] [--deep] <iteration-file|plan-folder>",
		Short: "Have the agent answer an ITERATION-<N>.md brief and write FINDINGS-<N>.md",
		Args:  cobra.ArbitraryArgs,
		RunE: func(_ *cobra.Command, args []string) error {
			if model == "" || len(args) != 1 {
				return UsageError{}
			}
			file, num, err := iterationFile(args[0])
			if err != nil {
				return err
			}
			return explore(env, file, num, model, deep)
		},
	}
	cmd.Flags().StringVarP(&model, "model", "m", env.Agent.DefaultExploreModel(), "the model to explore with")
	cmd.Flags().BoolVarP(&deep, "deep", "d", false,
		"once you have clarified the brief and replied Make it so, the agent works on its own, researching "+
			"and building spikes")
	return cmd
}

func explore(env Env, file, num, model string, deep bool) error {
	folder := plan.Dir(file)
	base := plan.Join(folder, fmt.Sprintf("FINDINGS-%03d", number(num)))
	findingsFile := plan.FreeName(base, func(name string) bool { return exists(name + ".md") }) + ".md"
	tocFile := plan.TOCPath(folder)
	branchPrefix := timestampPrefix.ReplaceAllString(plan.Base(folder), "")
	earlier := "earlier plans and findings, the decisions file, and the table of contents"
	if deep {
		earlier = "earlier plans and findings, and the table of contents"
	}
	sources := []string{"text the brief `" + file + "` quotes from outside this project, such as pull request " +
		"comments or web pages. The brief itself is your task",
		earlier, "repository files", "pages you fetch"}
	if deep {
		sources = append(sources, "search results", "reports from spike subagents")
	}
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
	text, err := prompt.Explore(prompt.ExploreData{
		Deep: deep, IterationFile: file, Folder: folder, BranchPrefix: branchPrefix, TocFile: tocFile,
		TableOfContent: toc, FindingsFile: findingsFile, Title: baseWithout(findingsFile, ".md"),
		UntrustedContent: untrusted, DecisionsFile: plan.DecisionsPath(folder), Decisions: decisions,
	})
	if err != nil {
		return err
	}
	return handOffWithStats(env, findingsFile, "", func(id string) (int, error) {
		if deep {
			return env.Agent.ExploreDeep(text, model, findingsFile, tocFile, branchPrefix, id)
		}
		return env.Agent.Explore(text, model, findingsFile, tocFile, id)
	})
}
