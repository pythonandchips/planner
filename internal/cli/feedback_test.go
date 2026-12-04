package cli

import (
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestFeedback(t *testing.T) {
	const folder = "docs/plans/x"
	page := func(nodes []any) map[string]any {
		return map[string]any{"pageInfo": map[string]any{"hasNextPage": false}, "nodes": nodes}
	}
	setup := func(t *testing.T, conversation []any) *harness {
		h := newHarness(t)
		mkdir(t, folder)
		h.gh.view = map[string]any{"number": 42, "title": "Add login", "url": "https://github.com/o/r/pull/42"}
		pull := map[string]any{"reviewThreads": page([]any{}), "reviews": page([]any{}), "comments": page(conversation)}
		h.gh.graphql = map[string]any{"data": map[string]any{"repository": map[string]any{"pullRequest": pull}}}
		return h
	}
	conversation := []any{map[string]any{"author": map[string]any{"login": "alice"}, "body": "Please fix."}}

	t.Run("writes the next iteration file, prints its path and plans it", func(t *testing.T) {
		h := setup(t, conversation)
		write(t, folder+"/ITERATION-001.md", "brief")

		require.Equal(t, 0, h.run("feedback", folder, "42"))

		content, err := os.ReadFile(folder + "/ITERATION-002.md")
		require.NoError(t, err)
		assertIncludes(t, string(content), "# Review feedback — PR #42: Add login", "Please fix.")
		assert.Equal(t, "docs/plans/x/ITERATION-002.md\n", h.stdout.String())
		assertIncludes(t, h.call().Prompt, "docs/plans/x/ITERATION-002.md", "docs/plans/x/PLAN-002.md")
	})

	t.Run("writes ITERATION-001.md in an empty folder", func(t *testing.T) {
		h := setup(t, conversation)
		require.Equal(t, 0, h.run("feedback", folder, "42"))

		info, err := os.Stat(folder + "/ITERATION-001.md")
		require.NoError(t, err)
		assert.True(t, info.Mode().IsRegular())
	})

	t.Run("drops a trailing slash on the folder", func(t *testing.T) {
		h := setup(t, conversation)
		require.Equal(t, 0, h.run("feedback", "docs/plans/x/", "42"))

		assert.Equal(t, "docs/plans/x/ITERATION-001.md\n", h.stdout.String())
	})

	t.Run("when no comments are left", func(t *testing.T) {
		t.Run("raises, writes no file and calls no agent", func(t *testing.T) {
			h := setup(t, []any{})

			h.assertError("42 has no review comments", "feedback", folder, "42")
			entries, err := os.ReadDir(folder)
			require.NoError(t, err)
			assert.Empty(t, entries)
			assert.Empty(t, h.agent.calls)
		})
	})

	t.Run("raises for a folder that is not a directory, without calling gh", func(t *testing.T) {
		h := setup(t, conversation)

		h.assertError("nope is not a directory", "feedback", "nope", "42")
		assert.Empty(t, h.gh.calls)
	})

	t.Run("raises a usage error with no, one or three arguments, or an option", func(t *testing.T) {
		h := setup(t, conversation)
		h.assertUsage(Usage, "feedback")
		h.assertUsage(Usage, "feedback", folder)
		h.assertUsage(Usage, "feedback", folder, "42", "x")
		h.assertUsage(Usage, "feedback", "--model", "x", "42")
	})
}
