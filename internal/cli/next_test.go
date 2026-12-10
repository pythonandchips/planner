package cli

import (
	"errors"
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNext(t *testing.T) {
	const folder = "docs/plans/x"
	setup := func(t *testing.T, names ...string) *harness {
		h := newHarness(t)
		mkdir(t, folder)
		for _, name := range names {
			write(t, folder+"/"+name, "")
		}
		return h
	}
	fileExists := func(t *testing.T, path string) {
		t.Helper()
		info, err := os.Stat(path)
		if assert.NoError(t, err) {
			assert.True(t, info.Mode().IsRegular())
		}
	}

	t.Run("creates an empty ITERATION-001.md in a folder with no files", func(t *testing.T) {
		h := setup(t)
		require.Equal(t, 0, h.run("next", folder))

		assertEmptyFile(t, folder+"/ITERATION-001.md")
		assert.Equal(t, "docs/plans/x/ITERATION-001.md\n", h.stdout.String())
	})

	t.Run("creates the next number after the existing iteration files", func(t *testing.T) {
		h := setup(t, "ITERATION-001.md", "ITERATION-002.md")
		require.Equal(t, 0, h.run("next", folder))

		assertEmptyFile(t, folder+"/ITERATION-003.md")
		assert.Equal(t, "docs/plans/x/ITERATION-003.md\n", h.stdout.String())
	})

	t.Run("uses the highest number, not the count", func(t *testing.T) {
		h := setup(t, "ITERATION-001.md", "ITERATION-005.md")
		require.Equal(t, 0, h.run("next", folder))

		fileExists(t, folder+"/ITERATION-006.md")
	})

	t.Run("ignores other kinds of file", func(t *testing.T) {
		h := setup(t, "ITERATION-001.md", "PLAN-001.md", "FINDINGS-004.md", "REVIEW-003.md")
		require.Equal(t, 0, h.run("next", folder))

		fileExists(t, folder+"/ITERATION-002.md")
	})

	t.Run("ignores unpadded and lettered names", func(t *testing.T) {
		h := setup(t, "ITERATION-001.md", "ITERATION-15.md", "ITERATION-002-a.md")
		require.Equal(t, 0, h.run("next", folder))

		fileExists(t, folder+"/ITERATION-002.md")
	})

	t.Run("creates the file even when the latest iteration is empty", func(t *testing.T) {
		h := setup(t, "ITERATION-001.md")
		require.Equal(t, 0, h.run("next", folder))

		fileExists(t, folder+"/ITERATION-002.md")
	})

	t.Run("drops a trailing slash", func(t *testing.T) {
		h := setup(t)
		require.Equal(t, 0, h.run("next", "docs/plans/x/"))

		assert.Equal(t, "docs/plans/x/ITERATION-001.md\n", h.stdout.String())
	})

	t.Run("leaves existing files unchanged", func(t *testing.T) {
		h := setup(t)
		write(t, folder+"/ITERATION-001.md", "brief")
		require.Equal(t, 0, h.run("next", folder))

		content, err := os.ReadFile(folder + "/ITERATION-001.md")
		require.NoError(t, err)
		assert.Equal(t, "brief", string(content))
	})

	t.Run("raises for a missing path", func(t *testing.T) {
		setup(t).assertError("nope is not a directory", "next", "nope")
	})

	t.Run("raises when given a file", func(t *testing.T) {
		h := setup(t, "ITERATION-001.md")
		file := folder + "/ITERATION-001.md"

		h.assertError(file+" is not a directory", "next", file)
	})

	t.Run("raises a usage error with no arguments, three arguments or an option", func(t *testing.T) {
		h := setup(t)
		h.assertUsage(Usage, "next")
		h.assertUsage(Usage, "next", folder, "12", "x")
		h.assertUsage(Usage, "next", "--dir", folder)
		h.assertUsage(Usage, "next", folder, "--issue")
	})

	t.Run("with an issue", func(t *testing.T) {
		const url = "https://github.com/o/r/issues/12"
		withIssue := func(t *testing.T, names ...string) *harness {
			h := setup(t, names...)
			h.gh.issue = map[string]any{"id": "I_1", "number": 12, "title": "Add login", "body": "Users need to log in.",
				"url": url}
			return h
		}

		t.Run("writes the issue to the next iteration file and prints its path", func(t *testing.T) {
			h := withIssue(t, "ITERATION-001.md")
			require.Equal(t, 0, h.run("next", folder, url))

			content, err := os.ReadFile(folder + "/ITERATION-002.md")
			require.NoError(t, err)
			assert.Equal(t, "# Issue #12: Add login\n\nhttps://github.com/o/r/issues/12\n\n> Users need to log in.\n",
				string(content))
			assert.Equal(t, "docs/plans/x/ITERATION-002.md\n", h.stdout.String())
			assert.Empty(t, h.stderr.String())
		})

		t.Run("passes the issue to gh as given", func(t *testing.T) {
			h := withIssue(t)
			require.Equal(t, 0, h.run("next", folder, "12"))

			assert.Equal(t, []string{"issue", "view", "12", "--json", "id,number,title,body,url"}, h.gh.calls[0])
		})

		t.Run("moves the issue's card to In progress and says so on stderr", func(t *testing.T) {
			h := withIssue(t)
			h.gh.graphql = map[string]any{"data": map[string]any{"node": map[string]any{"projectItems": map[string]any{
				"nodes": []any{map[string]any{
					"id": "PVTI_1",
					"project": map[string]any{"id": "P_1", "title": "Roadmap", "field": map[string]any{"id": "F_1",
						"options": []any{map[string]any{"id": "O_1", "name": "Todo"},
							map[string]any{"id": "O_2", "name": "In progress"}}}},
					"fieldValueByName": map[string]any{"name": "Todo"},
				}},
			}}}}
			require.Equal(t, 0, h.run("next", folder, "12"))

			assert.Equal(t, "docs/plans/x/ITERATION-001.md\n", h.stdout.String())
			assert.Equal(t, "Moved #12 to In progress in Roadmap\n", h.stderr.String())
			assert.Contains(t, h.gh.calls[len(h.gh.calls)-1], "option=O_2")
		})

		t.Run("warns and keeps the file when gh cannot move the card", func(t *testing.T) {
			h := withIssue(t)
			h.gh.graphqlErr = errors.New("gh failed: missing scope")
			require.Equal(t, 0, h.run("next", folder, "12"))

			fileExists(t, folder+"/ITERATION-001.md")
			assert.Equal(t, "docs/plans/x/ITERATION-001.md\n", h.stdout.String())
			assert.Equal(t, "Not moved: gh failed: missing scope\n", h.stderr.String())
		})

		t.Run("does not call the plan agent", func(t *testing.T) {
			h := withIssue(t)
			require.Equal(t, 0, h.run("next", folder, "12"))

			assert.Empty(t, h.agent.calls)
		})

		t.Run("raises for a folder that is not a directory, without calling gh", func(t *testing.T) {
			h := withIssue(t)
			h.assertError("nope is not a directory", "next", "nope", "12")

			assert.Empty(t, h.gh.calls)
		})

		t.Run("raises gh's error and writes no file", func(t *testing.T) {
			h := withIssue(t, "ITERATION-001.md")
			h.gh.err = errors.New("gh failed: not found")
			h.assertError("gh failed: not found", "next", folder, "12")

			assert.NoFileExists(t, folder+"/ITERATION-002.md")
			assert.Empty(t, h.stdout.String())
		})
	})
}
