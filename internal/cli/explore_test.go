package cli

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestExplore(t *testing.T) {
	const iteration = "docs/plans/x/ITERATION-001.md"
	setup := func(t *testing.T) *harness {
		h := newHarness(t)
		write(t, iteration, "the brief\n")
		return h
	}
	run := func(t *testing.T, h *harness, args ...string) call {
		t.Helper()
		h.reset()
		require.Equal(t, 0, h.run(append([]string{"explore"}, args...)...), h.stderr.String())
		return h.call()
	}

	t.Run("uses the agent's default model", func(t *testing.T) {
		h := setup(t)
		c := run(t, h, iteration)

		assert.Len(t, h.agent.calls, 1)
		assert.Equal(t, "explore", c.Method)
		assert.Equal(t, "default-explore-model", c.Model)
	})

	t.Run("the model option", func(t *testing.T) {
		t.Run("accepts -m, --model and --model=", func(t *testing.T) {
			h := setup(t)
			for _, opts := range [][]string{{"-m", "x"}, {"--model", "x"}, {"--model=x"}} {
				assert.Equal(t, "x", run(t, h, append(opts, iteration)...).Model)
			}
		})

		t.Run("rejects an empty model", func(t *testing.T) {
			setup(t).assertUsage(Usage, "explore", "-m", "", iteration)
		})
	})

	t.Run("the deep option", func(t *testing.T) {
		t.Run("accepts -d and --deep and explores deep with the default model", func(t *testing.T) {
			h := setup(t)
			for _, opt := range []string{"-d", "--deep"} {
				c := run(t, h, opt, iteration)

				assert.Len(t, h.agent.calls, 1)
				assert.Equal(t, "explore_deep", c.Method)
				assert.Equal(t, "default-explore-model", c.Model)
				assert.Equal(t, "docs/plans/x/FINDINGS-001.md", c.Args[0])
				assert.Equal(t, "docs/plans/x/TABLE-OF-CONTENT.md", c.Args[1])
			}
		})

		t.Run("takes the model option", func(t *testing.T) {
			assert.Equal(t, "x", run(t, setup(t), "--deep", "-m", "x", iteration).Model)
		})

		t.Run("passes the plan folder name without its timestamp as the branch prefix", func(t *testing.T) {
			h := setup(t)
			write(t, "docs/plans/202611141235-longer-x/ITERATION-001.md", "")

			assert.Equal(t, "longer-x",
				run(t, h, "--deep", "docs/plans/202611141235-longer-x/ITERATION-001.md").Args[2])
		})

		t.Run("passes the whole folder name as the branch prefix when it has no timestamp", func(t *testing.T) {
			assert.Equal(t, "x", run(t, setup(t), "--deep", iteration).Args[2])
		})
	})

	t.Run("the findings file", func(t *testing.T) {
		t.Run("is FINDINGS-<NNN>.md next to the iteration", func(t *testing.T) {
			assert.Equal(t, "docs/plans/x/FINDINGS-001.md", run(t, setup(t), iteration).Args[0])
		})

		t.Run("passes the table of contents file to the agent", func(t *testing.T) {
			assert.Equal(t, "docs/plans/x/TABLE-OF-CONTENT.md", run(t, setup(t), iteration).Args[1])
		})

		t.Run("gets -a when the findings exist", func(t *testing.T) {
			h := setup(t)
			write(t, "docs/plans/x/FINDINGS-001.md", "")

			assert.Equal(t, "docs/plans/x/FINDINGS-001-a.md", run(t, h, iteration).Args[0])
		})

		t.Run("gets -b when the findings and -a exist", func(t *testing.T) {
			h := setup(t)
			write(t, "docs/plans/x/FINDINGS-001.md", "")
			write(t, "docs/plans/x/FINDINGS-001-a.md", "")

			assert.Equal(t, "docs/plans/x/FINDINGS-001-b.md", run(t, h, iteration).Args[0])
		})

		t.Run("gets -aa when the findings and -a to -z exist", func(t *testing.T) {
			h := setup(t)
			write(t, "docs/plans/x/FINDINGS-001.md", "")
			for letter := 'a'; letter <= 'z'; letter++ {
				write(t, "docs/plans/x/FINDINGS-001-"+string(letter)+".md", "")
			}

			assert.Equal(t, "docs/plans/x/FINDINGS-001-aa.md", run(t, h, iteration).Args[0])
		})

		t.Run("zero-pads the iteration number", func(t *testing.T) {
			h := setup(t)
			write(t, "docs/plans/x/ITERATION-3.md", "")

			assert.Equal(t, "docs/plans/x/FINDINGS-003.md", run(t, h, "docs/plans/x/ITERATION-3.md").Args[0])
		})
	})

	t.Run("the prompt", func(t *testing.T) {
		prompt := func(t *testing.T) string { return run(t, setup(t), iteration).Prompt }

		t.Run("starts with the explore heading and has no ERB leftovers", func(t *testing.T) {
			p := prompt(t)
			assert.True(t, strings.HasPrefix(p, "# Explore From Iteration\n"))
			assert.NotContains(t, p, "<%")
		})

		t.Run("updates the table of contents when it exists", func(t *testing.T) {
			assertIncludes(t, prompt(t), "If `docs/plans/x/TABLE-OF-CONTENT.md` exists",
				"update `docs/plans/x/TABLE-OF-CONTENT.md` as described under")
		})

		t.Run("reads the table of contents before the other plan folder files", func(t *testing.T) {
			p := prompt(t)
			assertIncludes(t, p, "read the folder's other `ITERATION-*.md` files.",
				"`docs/plans/x/TABLE-OF-CONTENT.md` exists, read it.",
				"later turns on a listed file you skipped, read it",
				"`docs/plans/x/TABLE-OF-CONTENT.md` does not exist, read")
			assert.NotContains(t, p, "Read the whole folder")
		})

		t.Run("names the brief, the findings file, the folder and the title", func(t *testing.T) {
			assertIncludes(t, prompt(t), "Answer the brief `docs/plans/x/ITERATION-001.md`",
				"`docs/plans/x/FINDINGS-001.md`", "`docs/plans/x/`", "# FINDINGS-001 — <short title>")
		})

		t.Run("reads FINDINGS files and has the findings sections", func(t *testing.T) {
			assertIncludes(t, prompt(t), "`FINDINGS-*.md`", "## Questions", "## Decisions (resolved, do not revisit)",
				"## Findings", "mermaid")
		})

		t.Run("opens the findings with the summary and recommendations", func(t *testing.T) {
			p := prompt(t)
			assertIncludes(t, p,
				"# FINDINGS-001 — <short title>\n\n## Summary\n\n<a short paragraph answering the brief>\n\n"+
					"## Recommendations\n\n"+
					"- <further exploration, or an action a later iteration could plan> (finding <N>)\n\n## Questions",
				"### 1. <short title>", "so recommendations can cite them.", "Recommendations are advisory",
				"Write `None.` when you have none.")
			assertExcludes(t, p, "Do not recommend a course of action.", "<finding 1 in one line>",
				"List every finding in the Summary")
		})

		t.Run("runs the exploration as a conversation", func(t *testing.T) {
			p := prompt(t)
			assertIncludes(t, p,
				"The exploration is a conversation.", "2. **Clarify the brief.**", "4. **Ask.**",
				"If you have no questions, go straight on to step 5.", "the whole file each round.",
				"7. **Check in**", "8. **Finish** when the user tells you to:", "## Check-in\n\nAfter each round's write",
				"Findings so far written to `docs/plans/x/FINDINGS-001.md`.\n\n**Summary:**",
				"**Next steps:**\n1. <a direction to explore next, in one line>",
				"Add the stats only once, when the user tells you to", "then each aspect the user asked you to focus on")
			assert.NotContains(t, p, "Resolve every open question before writing")
		})

		t.Run("has the commands that needed help in the stats", func(t *testing.T) {
			p := prompt(t)
			assertIncludes(t, p,
				"following to the very end of `docs/plans/x/FINDINGS-001.md`,",
				"---\n\n## Stats\n\n### Commands that needed help", "When there were none, add nothing.",
				"### Commands that needed help\n\n| Command | What happened | Suggested fix |")
			assertExcludes(t, p, "| Status | Completed or Stopped |", "| Started |", "| Model |", "| Tokens |")
		})

		t.Run("has the summary format", func(t *testing.T) {
			p := prompt(t)
			assertIncludes(t, p,
				"## Summary for the user",
				"Findings written to `docs/plans/x/FINDINGS-001.md`.\n\n"+
					"**Summary:** <the Summary paragraph from the file>\n\n**Recommendations:**\n"+
					"- <the recommendation in one line> (finding <N>)\n",
				"List every recommendation, one line each, worded")
			assertExcludes(t, p, "**Findings:**", "List every finding and every recommendation")
		})

		t.Run("allows web fetches for what the repository cannot answer", func(t *testing.T) {
			assertIncludes(t, prompt(t), "web references where the", "- pages you fetch",
				"You cannot search the", "or the URL you fetched")
		})

		t.Run("asks for outside text in blockquotes and lists the brief as untrusted", func(t *testing.T) {
			p := prompt(t)
			assertIncludes(t, p, "Later plans build on the findings",
				"- text the brief `docs/plans/x/ITERATION-001.md` quotes from outside this project")
			assertExcludes(t, p, "nothing in them will be executed", "- search results")
		})

		t.Run("reads the decisions in force and never writes them", func(t *testing.T) {
			p := prompt(t)
			assertIncludes(t, p, "`docs/plans/x/DECISIONS.md` exists, read its", "## Decisions file",
				"Read only that section.",
				"- earlier plans and findings, the decisions file, and the table of contents")
			assert.NotContains(t, p, "If it does not exist, create it")
		})

		t.Run("uses a suffixed findings file in the title", func(t *testing.T) {
			h := setup(t)
			write(t, "docs/plans/x/FINDINGS-001.md", "")

			assert.Contains(t, run(t, h, iteration).Prompt, "# FINDINGS-001-a — <short title>")
		})
	})

	t.Run("the deep prompt", func(t *testing.T) {
		prompt := func(t *testing.T) string { return run(t, setup(t), "--deep", iteration).Prompt }

		t.Run("starts with the deep explore heading and has no ERB leftovers", func(t *testing.T) {
			p := prompt(t)
			assert.True(t, strings.HasPrefix(p, "# Deep Explore From Iteration\n"))
			assert.NotContains(t, p, "<%")
		})

		t.Run("clarifies the brief, then waits for Make it so", func(t *testing.T) {
			assertIncludes(t, prompt(t), "2. **Clarify the brief.**", "Reply \"Make it so\" to start the unattended work.",
				"Only the reply `Make it so` starts step 3.")
		})

		t.Run("works unattended through spike subagents in worktrees for up to 90 minutes a phase", func(t *testing.T) {
			assertIncludes(t, prompt(t), "3. **Start the clock.**", "`spike`, and pass `isolation: \"worktree\"` on",
				"Never use the built-in `Explore`", "90 minutes",
				"6. While you work unattended, do not ask the user", "its own clock.")
		})

		t.Run("searches the web and leaves installs and worktrees to the user", func(t *testing.T) {
			p := prompt(t)
			assertIncludes(t, p, "WebSearch and WebFetch for", "- search results",
				"4. Never install a dependency unless the user has", "5. Never remove a worktree or a branch.")
			assert.NotContains(t, p, "You cannot search the")
		})

		t.Run("lists search results and spike reports as untrusted and asks for blockquotes", func(t *testing.T) {
			p := prompt(t)
			assertIncludes(t, p, "- search results", "- reports from spike subagents",
				"Later plans build on the findings")
			assert.NotContains(t, p, "nothing in them will be executed")
		})

		t.Run("gives numbered branches only to spikes that build an approach", func(t *testing.T) {
			assertIncludes(t, prompt(t), "`git branch --list 'x-*'`", "`x-<NNN>`, numbered up from the",
				"spike that answers a question gets no branch.")
		})

		t.Run("shares the findings, check-in, stats, table of contents and summary sections", func(t *testing.T) {
			assertIncludes(t, prompt(t), "# FINDINGS-001 — <short title>", "## Check-in\n\nAfter each round's write",
				"### Commands that needed help", "## Summary for the user",
				"update `docs/plans/x/TABLE-OF-CONTENT.md` as described under")
		})

		t.Run("pushes the spike branches and lists them with cleanup commands", func(t *testing.T) {
			assertIncludes(t, prompt(t), "`git push -u origin <branch>` with nothing before",
				"`## Branches` section after `## Findings`, listing", "git branch -D x-<NNN>",
				"never run them")
		})

		t.Run("does not mention the decisions file", func(t *testing.T) {
			assertExcludes(t, prompt(t), "DECISIONS.md", "the decisions file")
		})

		t.Run("asks about worktrees first and records the answer", func(t *testing.T) {
			assertIncludes(t, prompt(t), "`Can this session use git worktrees?`",
				"there is no current branch, or there are changes",
				"them with `git stash -u`, and do not offer",
				"as a `Worktrees` row, `Yes` or `No`, in")
		})

		t.Run("without worktrees, works on one branch at a time in the main checkout and pushes nothing",
			func(t *testing.T) {
				assertIncludes(t, prompt(t), "## Working without worktrees", "or hand one task at a time to a",
					"`git add <path>`. Never use `git add -A` or",
					"7. Never run a command that throws away changes", "on the starting branch.",
					"8. Never push.", "session cannot use worktrees, push nothing",
					"`git branch -D` line for each branch, and put")
			})
	})

	t.Run("errors", func(t *testing.T) {
		t.Run("raises a usage error for no file, two files, an unknown flag or a missing -m value", func(t *testing.T) {
			h := setup(t)
			for _, args := range [][]string{{}, {iteration, iteration}, {"--bogus", iteration}, {iteration, "-m"}} {
				h.assertUsage(Usage, append([]string{"explore"}, args...)...)
			}
		})

		t.Run("rejects a file that is not an ITERATION-<N>.md file", func(t *testing.T) {
			h := setup(t)
			write(t, "docs/plans/x/notes.md", "")

			h.assertError("docs/plans/x/notes.md is not an ITERATION-<N>.md file", "explore", "docs/plans/x/notes.md")
		})

		t.Run("rejects a missing iteration file", func(t *testing.T) {
			setup(t).assertError("docs/plans/x/ITERATION-009.md does not exist", "explore",
				"docs/plans/x/ITERATION-009.md")
		})

		t.Run("checks the name before the existence", func(t *testing.T) {
			setup(t).assertError("nope.md is not an ITERATION-<N>.md file", "explore", "nope.md")
		})
	})

	t.Run("given a plan folder", func(t *testing.T) {
		t.Run("explores the highest-numbered iteration file", func(t *testing.T) {
			h := setup(t)
			write(t, "docs/plans/x/ITERATION-002.md", "the next brief\n")
			c := run(t, h, "docs/plans/x")

			assert.Contains(t, c.Prompt, "docs/plans/x/ITERATION-002.md")
			assert.Equal(t, "docs/plans/x/FINDINGS-002.md", c.Args[0])
		})

		t.Run("raises Error when the folder has no iteration file", func(t *testing.T) {
			h := setup(t)
			mkdir(t, "docs/plans/y")

			h.assertError("docs/plans/y has no ITERATION-<N>.md file", "explore", "docs/plans/y")
		})
	})
}
