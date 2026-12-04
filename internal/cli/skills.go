package cli

import (
	"fmt"
	"strings"
	"unicode/utf8"

	"github.com/pythonandchips/planner/internal/skills"
	"github.com/spf13/cobra"
)

// SkillsUsage is printed to stderr on bad usage of planner skills.
const SkillsUsage = `usage: planner skills list
       planner skills install [--global] [--only <slug>,...]
`

func newSkills(env Env) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "skills <list|install> ...",
		Short: "List the skills planner ships, or install them into .claude/skills",
		Args:  cobra.ArbitraryArgs,
		RunE:  func(*cobra.Command, []string) error { return UsageError{Usage: SkillsUsage} },
	}
	cmd.SetFlagErrorFunc(func(*cobra.Command, error) error { return UsageError{Usage: SkillsUsage} })
	cmd.AddCommand(newSkillsList(env), newSkillsInstall(env))
	return cmd
}

func newSkillsList(env Env) *cobra.Command {
	return &cobra.Command{
		Use:   "list",
		Short: "List the skills planner ships",
		Args:  cobra.ArbitraryArgs,
		RunE: func(_ *cobra.Command, args []string) error {
			if len(args) != 0 {
				return UsageError{Usage: SkillsUsage}
			}
			all, err := skills.All(env.Skills)
			if err != nil {
				return err
			}
			if len(all) == 0 {
				_, err := fmt.Fprintln(env.Stdout, "No skills available.")
				return err
			}
			width := 0
			for _, skill := range all {
				width = max(width, utf8.RuneCountInString(skill.Slug))
			}
			for _, skill := range all {
				pad := strings.Repeat(" ", width-utf8.RuneCountInString(skill.Slug))
				line := strings.TrimRight(skill.Slug+pad+"  "+skill.Description, " \t\n\v\f\r\x00")
				if _, err := fmt.Fprintln(env.Stdout, line); err != nil {
					return err
				}
			}
			return nil
		},
	}
}

func newSkillsInstall(env Env) *cobra.Command {
	var global bool
	var only []string
	cmd := &cobra.Command{
		Use:   "install [--global] [--only <slug>,...]",
		Short: "Copy the skills into .claude/skills, asking before replacing a changed one",
		Args:  cobra.ArbitraryArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			if len(args) != 0 {
				return UsageError{Usage: SkillsUsage}
			}
			dest, shown := skills.Destination(env.Root, env.Home, global)
			installer := skills.Installer{Source: env.Skills, Dest: dest, Shown: shown, Stdin: env.Stdin,
				Stdout: env.Stdout}
			if !cmd.Flags().Changed("only") {
				only = nil
			}
			return installer.Install(only)
		},
	}
	cmd.Flags().BoolVar(&global, "global", false, "install into ~/.claude/skills instead")
	cmd.Flags().StringSliceVar(&only, "only", nil, "install only these skills")
	return cmd
}
