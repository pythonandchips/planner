package cli

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestRun(t *testing.T) {
	setup := func(t *testing.T) *harness {
		h := newHarness(t)
		write(t, "PLAN-001.md", "line one\n\nline two\n\n\n")
		return h
	}

	t.Run("uses the agent's default model", func(t *testing.T) {
		h := setup(t)
		require.Equal(t, 0, h.run("run", "PLAN-001.md"))

		assert.Len(t, h.agent.calls, 1)
		assert.Equal(t, "run", h.call().Method)
		assert.Equal(t, "default-model", h.call().Model)
	})

	t.Run("the prompt", func(t *testing.T) {
		prompt := func(t *testing.T) string { return setup(t).prompt("run", "PLAN-001.md") }

		t.Run("starts with the plan in tags, then the run heading", func(t *testing.T) {
			assert.True(t, strings.HasPrefix(prompt(t),
				"<plan path=\"PLAN-001.md\">\nline one\n\nline two\n</plan>\n\n# Run Plan\n"))
		})

		for _, tc := range []struct {
			name     string
			includes []string
		}{
			{"has a safety stop rule and an untrusted content section", []string{
				"given in the `<plan>` tags above.", "10. Stop, as in rule 4, before a step that would:",
				"`Allowed: <action>` row naming", "## Untrusted content", "command, test and tool output"}},
			{"names the plan file and says to follow it exactly", []string{
				"Implement the plan `PLAN-001.md`", "Follow it exactly."}},
			{"takes the literal reading and does not commit when stopping", []string{
				"take the\n   most literal reading", "Do not commit."}},
			{"asks for a plain English report of what is left", []string{"what is still left to do"}},
			{"fixes failing verification steps", []string{
				"5. If a Verification step fails, investigate and fix", "You may change code and specs, including specs"}},
			{"stops on environment failures", []string{
				"- the failure comes from the environment: a", "a sandbox or permission denial, a missing command,"}},
			{"stops on unrelated failures, fixes against a decision and repeated failures", []string{
				"- the failure is not caused by the plan's changes", "- the fix would go against one of the plan's",
				"- the same failure still fails after three fixes"}},
			{"adds the deviations before the stats", []string{
				"end of `PLAN-001.md`, before the", "## Deviations\n\n- <what failed> failed because <cause>; changed"}},
			{"asks for the start time before anything else", []string{
				"Before anything else, run `date -u +%Y-%m-%dT%H:%M:%SZ`"}},
			{"writes the deviations and stats on finish and on stop, staging the plan file and fixed files", []string{
				"7. Write the deviations, then the stats, when you", "stage `PLAN-001.md` and every file"}},
			{"stages and commits nothing when the plan says not to commit", []string{
				"step, and, unless rule 8 applies,", "8. If the plan's Commit section says",
				"\"Do not commit.\", do not stage or commit", "change, including `PLAN-001.md` and",
				"`./TABLE-OF-CONTENT.md`, unstaged."}},
			{"keeps the plan and review attribution and adds its own", []string{
				"9. When you commit, start from the plan's suggested", "them: `Assisted-by: <agent> (<model>, run)`.",
				"the single `Assisted-by:` trailer of the", "and do not add a `Co-Authored-By:` line."}},
			{"writes minimal code that follows the architecture guidance", []string{
				"11. Write the minimal code that does each step. Follow",
				"the architecture guidance in the repository, such"}},
			{"appends the stats to the plan file", []string{
				"end of `PLAN-001.md`, below everything already", "---\n\n## Stats\n\n| Field | Value |"}},
			{"fills in the model and asks for a labelled token estimate", []string{
				"| Model | default-model |", "(estimate) |"}},
			{"lists commands that needed help", []string{
				"### Commands that needed help\n\n| Command | What happened | Suggested fix |"}},
		} {
			t.Run(tc.name, func(t *testing.T) {
				assertIncludes(t, prompt(t), tc.includes...)
			})
		}

		t.Run("leaves no ERB tags behind", func(t *testing.T) {
			assert.NotContains(t, prompt(t), "<%")
		})
	})

	for _, flags := range [][]string{{"-m", "x"}, {"--model", "x"}, {"--model=x"}, {"-mx"}} {
		t.Run("accepts "+strings.Join(flags, " "), func(t *testing.T) {
			h := setup(t)
			require.Equal(t, 0, h.run(append(append([]string{"run"}, flags...), "PLAN-001.md")...))

			assert.Equal(t, "x", h.call().Model)
		})
	}

	t.Run("accepts the model after the file", func(t *testing.T) {
		h := setup(t)
		require.Equal(t, 0, h.run("run", "PLAN-001.md", "-m", "x"))

		assert.Equal(t, "x", h.call().Model)
	})

	t.Run("puts the chosen model in the stats", func(t *testing.T) {
		assert.Contains(t, setup(t).prompt("run", "-m", "x", "PLAN-001.md"), "| Model | x |")
	})

	t.Run("raises UsageError for a missing -m value", func(t *testing.T) {
		setup(t).assertUsage(Usage, "run", "PLAN-001.md", "-m")
	})

	t.Run("raises UsageError for an empty model", func(t *testing.T) {
		setup(t).assertUsage(Usage, "run", "-m", "", "PLAN-001.md")
	})

	t.Run("raises UsageError for two files", func(t *testing.T) {
		setup(t).assertUsage(Usage, "run", "PLAN-001.md", "PLAN-002.md")
	})

	t.Run("raises UsageError for no file", func(t *testing.T) {
		setup(t).assertUsage(Usage, "run")
	})

	t.Run("raises UsageError for an unknown flag", func(t *testing.T) {
		setup(t).assertUsage(Usage, "run", "--bogus", "PLAN-001.md")
	})

	t.Run("raises Error for a missing file", func(t *testing.T) {
		setup(t).assertError("PLAN-009.md does not exist", "run", "PLAN-009.md")
	})

	t.Run("--print", func(t *testing.T) {
		output := func(t *testing.T, h *harness) map[string]any {
			t.Helper()
			var out map[string]any
			require.NoError(t, json.Unmarshal(h.stdout.Bytes(), &out))
			return out
		}
		keys := func(t *testing.T, h *harness) []string {
			t.Helper()
			decoder := json.NewDecoder(strings.NewReader(h.stdout.String()))
			var names []string
			_, err := decoder.Token()
			require.NoError(t, err)
			for decoder.More() {
				key, err := decoder.Token()
				require.NoError(t, err)
				names = append(names, key.(string))
				var value json.RawMessage
				require.NoError(t, decoder.Decode(&value))
			}
			return names
		}

		for _, flag := range []string{"-p", "--print"} {
			t.Run("prints the prompt, model and allowed tools as JSON for "+flag, func(t *testing.T) {
				h := setup(t)
				require.Equal(t, 0, h.run("run", flag, "PLAN-001.md"))

				assert.Equal(t, []string{"prompt", "model", "allowedTools"}, keys(t, h))
				assert.Equal(t, []any{"Tool"}, output(t, h)["allowedTools"])
			})
		}

		t.Run("pretty-prints the JSON", func(t *testing.T) {
			h := setup(t)
			require.Equal(t, 0, h.run("run", "-p", "PLAN-001.md"))

			assert.True(t, strings.HasPrefix(h.stdout.String(), "{\n  \"prompt\": "))
			assert.True(t, strings.HasSuffix(h.stdout.String(), "}\n"))
		})

		t.Run("prints the prompt plain run sends", func(t *testing.T) {
			h := setup(t)
			require.Equal(t, 0, h.run("run", "-p", "PLAN-001.md"))
			require.Equal(t, 0, h.run("run", "PLAN-001.md"))

			assert.Equal(t, h.call().Prompt, output(t, h)["prompt"])
		})

		t.Run("prints the agent's default model", func(t *testing.T) {
			h := setup(t)
			require.Equal(t, 0, h.run("run", "--print", "PLAN-001.md"))

			assert.Equal(t, "default-model", output(t, h)["model"])
		})

		t.Run("prints the chosen model", func(t *testing.T) {
			h := setup(t)
			require.Equal(t, 0, h.run("run", "PLAN-001.md", "-p", "-m", "x"))

			assert.Equal(t, "x", output(t, h)["model"])
			assert.Contains(t, output(t, h)["prompt"], "| Model | x |")
		})

		t.Run("does not start the agent", func(t *testing.T) {
			h := setup(t)
			require.Equal(t, 0, h.run("run", "-p", "PLAN-001.md"))

			assert.Empty(t, h.agent.calls)
		})

		t.Run("raises Error for a missing file", func(t *testing.T) {
			setup(t).assertError("PLAN-009.md does not exist", "run", "-p", "PLAN-009.md")
		})
	})

	t.Run("updates the table of contents when it exists", func(t *testing.T) {
		assertIncludes(t, setup(t).prompt("run", "PLAN-001.md"), "the stats and the table of",
			"`./TABLE-OF-CONTENT.md` if you updated it", "If `./TABLE-OF-CONTENT.md` exists")
	})

	t.Run("given a plan folder", func(t *testing.T) {
		t.Run("runs the highest-numbered plan file", func(t *testing.T) {
			h := setup(t)
			write(t, "x/PLAN-002.md", "the second plan")
			write(t, "x/ITERATION-003.md", "x")

			assertIncludes(t, h.prompt("run", "x"), "Implement the plan `x/PLAN-002.md`", "the second plan")
		})

		t.Run("raises Error when the folder has no plan file", func(t *testing.T) {
			h := setup(t)
			mkdir(t, "y")

			h.assertError("y has no PLAN-<N>.md file", "run", "y")
		})
	})

	t.Run("the file name", func(t *testing.T) {
		t.Run("must be PLAN-<N>.md", func(t *testing.T) {
			h := setup(t)
			write(t, "notes.md", "x")

			h.assertError("notes.md is not a PLAN-<N>.md file", "run", "notes.md")
		})

		t.Run("must be PLAN-<N>.md with --print", func(t *testing.T) {
			h := setup(t)
			write(t, "notes.md", "x")

			h.assertError("notes.md is not a PLAN-<N>.md file", "run", "-p", "notes.md")
		})
	})
}
