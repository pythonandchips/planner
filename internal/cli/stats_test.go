package cli

import (
	"os"
	"path/filepath"
	"regexp"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const transcript = `{"type":"user"}
{"type":"cost-state","totalCostUSD":0.349,"modelUsage":{` +
	`"claude-sonnet-5-5":{"inputTokens":7000,"outputTokens":5000,"cacheReadInputTokens":500000,"cacheCreationInputTokens":60000},` +
	`"claude-haiku-5-5":{"inputTokens":620,"outputTokens":405,"cacheReadInputTokens":6842,"cacheCreationInputTokens":1769}}}
`

const usageRows = "| Model | claude-haiku-5-5, claude-sonnet-5-5 |\n" +
	"| Input tokens | 7,620 |\n" +
	"| Output tokens | 5,405 |\n" +
	"| Cache read tokens | 506,842 |\n" +
	"| Cache write tokens | 61,769 |\n" +
	"| Cost | $0.35 |\n"

// writingAgent is a fakeAgent that writes the review or findings file it is handed, as claude would.
type writingAgent struct{ *fakeAgent }

func (a writingAgent) Review(prompt, model, reportFile, sourceFile, tocFile, sessionID string) (int, error) {
	if err := os.WriteFile(reportFile, []byte("review\n"), 0o644); err != nil {
		return 0, err
	}
	return a.fakeAgent.Review(prompt, model, reportFile, sourceFile, tocFile, sessionID)
}

func (a writingAgent) Explore(prompt, model, findingsFile, tocFile, sessionID string) (int, error) {
	if err := os.WriteFile(findingsFile, []byte("findings\n"), 0o644); err != nil {
		return 0, err
	}
	return a.fakeAgent.Explore(prompt, model, findingsFile, tocFile, sessionID)
}

func statsHarness(t *testing.T) *harness {
	t.Helper()
	h := newHarness(t)
	h.agent.transcript = transcript
	return h
}

func read(t *testing.T, path string) string {
	t.Helper()
	content, err := os.ReadFile(path)
	require.NoError(t, err)
	return string(content)
}

func TestStats(t *testing.T) {
	t.Run("plan appends the stats heading, the Completed status and the usage to the iteration", func(t *testing.T) {
		h := statsHarness(t)
		write(t, "ITERATION-001.md", "brief\n")

		require.Equal(t, 0, h.run("plan", "ITERATION-001.md"), h.stderr.String())

		content := read(t, "ITERATION-001.md")
		assert.Contains(t, content, "brief\n\n---\n\n## Stats\n\n| Field | Value |\n| --- | --- |\n"+
			"| Status | Completed |\n\n### Usage\n\n| Field | Value |\n| --- | --- |\n| Started | ")
		assert.Contains(t, content, "| Elapsed | 0m 0s |\n"+usageRows+"| Exit code | 0 |\n")
		assert.Empty(t, h.stderr.String())
	})

	t.Run("run appends only the usage when the plan has a stats heading", func(t *testing.T) {
		h := statsHarness(t)
		write(t, "PLAN-001.md", "plan\n\n## Stats\n\n| Status | Completed |")

		require.Equal(t, 0, h.run("run", "PLAN-001.md"), h.stderr.String())

		content := read(t, "PLAN-001.md")
		assert.Contains(t, content, "| Status | Completed |\n\n### Usage\n\n| Field | Value |")
		assert.Len(t, regexp.MustCompile(`## Stats`).FindAllString(content, -1), 1)
		assert.NotContains(t, content, "\n---\n\n")
	})

	t.Run("run adds the stats heading with no status table when the plan has none", func(t *testing.T) {
		h := statsHarness(t)
		write(t, "PLAN-001.md", "plan\n")

		require.Equal(t, 0, h.run("run", "PLAN-001.md"), h.stderr.String())

		assert.Contains(t, read(t, "PLAN-001.md"), "plan\n\n---\n\n## Stats\n\n### Usage\n\n| Field | Value |")
	})

	t.Run("review appends the usage to the review file", func(t *testing.T) {
		h := statsHarness(t)
		h.env.Agent = writingAgent{h.agent}
		write(t, "PLAN-001.md", "plan\n")

		require.Equal(t, 0, h.run("review", "PLAN-001.md"), h.stderr.String())

		assert.Contains(t, read(t, "REVIEW-001.md"), "review\n\n---\n\n## Stats\n\n### Usage\n\n"+
			"| Field | Value |")
		assert.Equal(t, "plan\n", read(t, "PLAN-001.md"))
	})

	t.Run("explore appends the usage to the findings file", func(t *testing.T) {
		h := statsHarness(t)
		h.env.Agent = writingAgent{h.agent}
		write(t, "ITERATION-001.md", "brief\n")

		require.Equal(t, 0, h.run("explore", "ITERATION-001.md"), h.stderr.String())

		assert.Contains(t, read(t, "FINDINGS-001.md"), "findings\n\n---\n\n## Stats\n\n### Usage\n\n"+
			"| Field | Value |")
		assert.Equal(t, "brief\n", read(t, "ITERATION-001.md"))
	})

	t.Run("explore with no findings file written appends nothing and does not create it", func(t *testing.T) {
		h := statsHarness(t)
		write(t, "ITERATION-001.md", "brief\n")

		require.Equal(t, 0, h.run("explore", "ITERATION-001.md"), h.stderr.String())

		assert.NoFileExists(t, "FINDINGS-001.md")
		assert.Equal(t, "brief\n", read(t, "ITERATION-001.md"))
	})

	t.Run("a non-zero exit code still appends, records the code and is planner's exit code", func(t *testing.T) {
		h := statsHarness(t)
		h.agent.code = 3
		write(t, "PLAN-001.md", "plan\n")

		assert.Equal(t, 3, h.run("run", "PLAN-001.md"))

		assert.Contains(t, read(t, "PLAN-001.md"), "| Exit code | 3 |\n")
	})

	t.Run("summarise prints the usage to stderr", func(t *testing.T) {
		h := statsHarness(t)
		write(t, "PLAN-001.md", "plan\n")

		require.Equal(t, 0, h.run("summarise", "PLAN-001.md"), h.stderr.String())

		assert.Contains(t, h.stderr.String(), "\n### Usage\n\n| Field | Value |\n| --- | --- |\n| Started | ")
		assert.Contains(t, h.stderr.String(), usageRows)
	})

	t.Run("toc prints the usage to stderr", func(t *testing.T) {
		h := statsHarness(t)
		mkdir(t, "docs/plans/x")

		require.Equal(t, 0, h.run("toc", "docs/plans/x"), h.stderr.String())

		assert.Contains(t, h.stderr.String(), "\n### Usage\n\n| Field | Value |\n| --- | --- |\n| Started | ")
		assert.Contains(t, h.stderr.String(), usageRows)
	})

	t.Run("with no transcript, writes unknown usage and warns", func(t *testing.T) {
		h := newHarness(t)
		write(t, "PLAN-001.md", "plan\n")

		require.Equal(t, 0, h.run("run", "PLAN-001.md"))

		assert.Contains(t, read(t, "PLAN-001.md"), "| Model | unknown |")
		assert.Contains(t, h.stderr.String(), "[planner] no usage found for session ")
	})

	t.Run("hands the agent a v4 UUID session ID that names the transcript", func(t *testing.T) {
		h := statsHarness(t)
		write(t, "PLAN-001.md", "plan\n")

		require.Equal(t, 0, h.run("run", "PLAN-001.md"))

		require.Len(t, h.agent.sessionIDs, 1)
		id := h.agent.sessionIDs[0]
		assert.Regexp(t, `^[0-9a-f]{8}-[0-9a-f]{4}-4[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$`, id)
		assert.FileExists(t, filepath.Join(h.env.Home, ".claude", "projects", "-repo", id+".jsonl"))
		assert.Contains(t, read(t, "PLAN-001.md"), usageRows)
	})
}
