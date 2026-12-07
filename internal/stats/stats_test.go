package stats

import (
	"os"
	"path/filepath"
	"regexp"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func writeTranscript(t *testing.T, home, id, content string) {
	t.Helper()
	dir := filepath.Join(home, ".claude", "projects", "-repo")
	require.NoError(t, os.MkdirAll(dir, 0o755))
	require.NoError(t, os.WriteFile(filepath.Join(dir, id+".jsonl"), []byte(content), 0o644))
}

func TestNewSessionID(t *testing.T) {
	t.Run("returns a v4 UUID", func(t *testing.T) {
		id, err := NewSessionID()
		require.NoError(t, err)

		assert.Regexp(t, regexp.MustCompile(`^[0-9a-f]{8}-[0-9a-f]{4}-4[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$`), id)
	})
}

func TestFind(t *testing.T) {
	t.Run("uses the last cost-state line, sums tokens across models and sorts the models", func(t *testing.T) {
		home := t.TempDir()
		writeTranscript(t, home, "sid", `{"type":"cost-state","totalCostUSD":9,"modelUsage":{"x":{"inputTokens":1}}}
not json
{"type":"user"}
{"type":"cost-state","totalCostUSD":1.5,"modelUsage":{"sonnet":{"inputTokens":10,"outputTokens":20,"cacheReadInputTokens":30,"cacheCreationInputTokens":40},"haiku":{"inputTokens":1,"outputTokens":2,"cacheReadInputTokens":3,"cacheCreationInputTokens":4}}}
`)

		usage, found := Find(home, "sid")

		assert.True(t, found)
		assert.Equal(t, Usage{Models: []string{"haiku", "sonnet"}, InputTokens: 11, OutputTokens: 22,
			CacheReadTokens: 33, CacheWriteTokens: 44, CostUSD: 1.5}, usage)
	})

	t.Run("returns false with no transcript", func(t *testing.T) {
		_, found := Find(t.TempDir(), "sid")

		assert.False(t, found)
	})

	t.Run("returns false with no cost-state line", func(t *testing.T) {
		home := t.TempDir()
		writeTranscript(t, home, "sid", "{\"type\":\"user\"}\n")

		_, found := Find(home, "sid")

		assert.False(t, found)
	})
}

func TestTable(t *testing.T) {
	started := time.Date(2026, 12, 7, 20, 35, 6, 0, time.FixedZone("CET", 3600))
	finished := started.Add(17*time.Minute + 29*time.Second + 500*time.Millisecond)

	t.Run("formats times, elapsed, tokens with commas and cost", func(t *testing.T) {
		usage := Usage{Models: []string{"a", "b"}, InputTokens: 7620, OutputTokens: 5, CacheReadTokens: 506842,
			CacheWriteTokens: 1234567, CostUSD: 0.349}

		assert.Equal(t, "| Field | Value |\n| --- | --- |\n"+
			"| Started | 2026-12-07T19:35:06Z |\n"+
			"| Finished | 2026-12-07T19:52:35Z |\n"+
			"| Elapsed | 17m 29s |\n"+
			"| Model | a, b |\n"+
			"| Input tokens | 7,620 |\n"+
			"| Output tokens | 5 |\n"+
			"| Cache read tokens | 506,842 |\n"+
			"| Cache write tokens | 1,234,567 |\n"+
			"| Cost | $0.35 |\n"+
			"| Exit code | 0 |\n", Table(started, finished, usage, true, 0))
	})

	t.Run("writes unknown for the usage rows when not found", func(t *testing.T) {
		table := Table(started, finished, Usage{}, false, 2)

		for _, row := range []string{"| Model | unknown |", "| Input tokens | unknown |", "| Output tokens | unknown |",
			"| Cache read tokens | unknown |", "| Cache write tokens | unknown |", "| Cost | unknown |",
			"| Exit code | 2 |"} {
			assert.Contains(t, table, row)
		}
	})
}
