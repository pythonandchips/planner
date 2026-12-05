package next

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// fakeGH returns canned gh JSON or an error and records the arguments it was called with.
type fakeGH struct {
	data  any
	err   error
	calls [][]string
}

func (g *fakeGH) JSON(v any, args ...string) error {
	g.calls = append(g.calls, args)
	if g.err != nil {
		return g.err
	}
	encoded, err := json.Marshal(g.data)
	if err != nil {
		return err
	}
	return json.Unmarshal(encoded, v)
}

const url = "https://github.com/o/r/issues/12"

func TestFetch(t *testing.T) {
	t.Run("asks gh for the issue's number, title, body and URL", func(t *testing.T) {
		gh := &fakeGH{data: map[string]any{"number": 12, "title": "Add login", "body": "Users need to log in.",
			"url": url}}

		issue, err := Fetch(gh, url)

		require.NoError(t, err)
		assert.Equal(t, [][]string{{"issue", "view", url, "--json", "number,title,body,url"}}, gh.calls)
		assert.Equal(t, Issue{Number: 12, Title: "Add login", Body: "Users need to log in.", URL: url}, issue)
	})

	t.Run("returns gh's error", func(t *testing.T) {
		failure := errors.New("gh failed: not found")

		_, err := Fetch(&fakeGH{err: failure}, "12")

		assert.Equal(t, failure, err)
	})
}

func TestMarkdown(t *testing.T) {
	t.Run("quotes the body under the heading and URL", func(t *testing.T) {
		issue := Issue{Number: 12, Title: "Add login", URL: url, Body: "Users need to log in.\r\n\r\nUse OAuth.  \n"}

		assert.Equal(t, "# Issue #12: Add login\n\nhttps://github.com/o/r/issues/12\n\n"+
			"> Users need to log in.\n>\n> Use OAuth.\n", issue.Markdown())
	})

	t.Run("writes only the heading and URL when the body is blank", func(t *testing.T) {
		issue := Issue{Number: 12, Title: "Add login", URL: url, Body: "  \n\t"}

		assert.Equal(t, "# Issue #12: Add login\n\nhttps://github.com/o/r/issues/12\n", issue.Markdown())
	})
}

func TestCreate(t *testing.T) {
	t.Run("writes the content to the next iteration file and returns its path", func(t *testing.T) {
		dir := t.TempDir()
		require.NoError(t, os.WriteFile(filepath.Join(dir, "ITERATION-001.md"), nil, 0o644))

		path, err := Create(dir, "brief\n")

		require.NoError(t, err)
		assert.Equal(t, dir+"/ITERATION-002.md", path)
		content, err := os.ReadFile(path)
		require.NoError(t, err)
		assert.Equal(t, "brief\n", string(content))
	})

	t.Run("writes an empty file when the content is empty", func(t *testing.T) {
		path, err := Create(t.TempDir(), "")

		require.NoError(t, err)
		content, err := os.ReadFile(path)
		require.NoError(t, err)
		assert.Empty(t, content)
	})
}
